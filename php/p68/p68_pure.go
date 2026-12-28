//go:build !arm64 && !amd64

package p68

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p67"
	"unsafe"
)

func Fn208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dX, b, dY, dZ, d0, aR, d1, d2, d3, l, d4, d5, d6, d7, d8, d9 int32
	var aS, ea, eb, ec, ed, c, ee, O, aT, aU, ef, eg, eh, ei, ej, ek int32
	var el, P, em, en, eo, ep, eq, er, es, et, aV, eu, d, E, ev, Q int32
	var r, ew, ex, ey, ez, e, eA, R, aW, aX, eB, eC, eD, eE, eF, eG int32
	var eH, aY, eI, eJ, eK, eL, eM, aZ, eN, eO, eP, eQ, eR, S, eS, eT int32
	var eU, a0, eV, F, eW, eX, eY, eZ, e0, f, e1, T, a1, a2, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, g, fn, U, a3, a4, fo, fp, fq, fr, fs, ft, fu, V int32
	var fv, fw, fx, fy, fz, fA, W, fB, fC, fD, fE, fF, fG, G, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, h, fV, X, a5 int32
	var a6, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var a7, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, a8, gu, a9, ba, bb, bc, gv, gw, gx, gy, gz, gA, n int32
	var bd, be, s, t, bf, gB, gC, gD, gE, gF, gG, gH, gI, gJ, i, gK int32
	var Y, bg, bh, gL, gM, gN, gO, gP, gQ, gR, bi, gS, gT, gU, gV, gW int32
	var bj, gX, gY, gZ, g0, g1, Z, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var bk, u, aa, bl, hb, hc, hd, ab, ac, H, he, bm, p, bn, bo, k int32
	var bp, bq, br, hf, q, bs, I, ad, ae, hg, hh, hi, hj, j, hk, af int32
	var bt, bu, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, bv, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, ag, J int32
	var bw int32
	var ah, ai, bx, by, bz, bA, bB, aj, bC, bD, bE, v, hM, hN, bF, hO int64
	var ak, hP, hQ, bG, bH, bI, bJ, bK, bL, bM, hR, bN, bO, K, hS, L int64
	var al, bP, bQ, bR, bS, bT, am, bU, bV, bW, w, hT, hU, bX, hV, an int64
	var hW, hX, bY, bZ, b0, b1, b2, b3, b4, hY, b5, ao, ap, b6, b7, b8 int64
	var b9, ca, aq, cb, cc, cd, x, hZ, h0, ce, h1, ar, h2, h3, cf, cg int64
	var ch, ci, cj, ck, cl, h4, as, at, cm, cn, co, cp, cq, au, cr, cs int64
	var ct, y, h5, h6, cu, h7, av, h8, h9, cv, cw, cx, cy, cz, cA, cB int64
	var ia, aw, ax, cC, cD, cE, cF, cG, ay, cH, cI, cJ, z, ib, ic, cK int64
	var id, az, ie, ig, cL, cM, cN, cO, cP, cQ, cR, ih, N, ii, cS, ij int64
	var ik, aA, aB, cT, cU, cV, cW, cX, aC, cY, cZ, c0, A, il, im, c1 int64
	var in, aD, io, ip, c2, c3, c4, c5, c6, c7, c8, iq, c9, ir, aE, da int64
	var db, aF, dc, dd, de, B, is, df, it, iu, aG, dg, iv, iw, dh, di int64
	var dj, dk, dl, dm, ix, dn, do, iy, dp, dq, dr, aH, ds, dt, du, C int64
	var iz, dv, iA, iB, aI, dw, iC, iD, dx, dy, dz, dA, dB, dC, iE, dD int64
	var dE, iF, dF, iG, o, iH, aJ, iI, iJ, iK, dG, iL, iM, aK, iN, iO int64
	var iP, aL, iQ, iR, iS, iT, aM, iU, aN, aO, dH, dI, dJ, dK, dL, aP int64
	var dM, dN, dO, D, iV, iW, dP, iX, aQ, iY, iZ, dQ, dR, dS, dT, dU int64
	var dV, dW, i0, i1 int64
	_, _, _, _, _, _ = fg, fP, gg, gz, g9, hI
	dX = m.G0
	b = dX - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2147483647
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 160
	if dZ == 8 {
		goto h
	}
	aR = 0
i:
	d1 = Fn9561(m, dY, aR, 8709057, b)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == -1 {
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	l = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l-24))))
	if d4 == 0 {
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l-20)))
	if d7 != 3 {
		goto k
	}
	d8 = Fn11253(m)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d8
	aS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aS == -2147483648 {
		goto l
	}
	d = l - 16
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int64)(unsafe.Add(a, uint32(E)+56))
	if bN != 0 {
		goto m
	}
	fR = Fn11253(m)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9572(m, b+168, 8509480, 2, fT)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	aw = int64(*(*int32)(unsafe.Add(a, uint32(b)+164)))
	h = Fn319(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(h)+176)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = X
	ax = 86400
	cC = base.I64_div_s(aw, ax)
	cD = aw - cC*ax
	cE = cD >> 63
	cF = cE&ax + cD
	a5 = base.I32_wrap_i64(cF)
	a6 = 60
	fW = base.I32_rem_u_s(a5, a6)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = base.I64_extend_i32_u(fW)
	fX = base.I32_div_u_s(a5, int32(3600))
	cG = base.I64_extend_i32_u(fX)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cG
	fY = base.I32_div_s(base.I32_wrap_i64(cG*4294963696+cF), a6)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = base.I64_extend_i32_s(fY)
	ay = cC + cE
	cH = ay + 719468
	if ay < -719468 {
		goto n
	}
	cI = cH
o:
	cJ = base.I64_div_s(cI, int64(146097))
	z = cJ*-146097 + cH
	ib = base.I64_div_u_s(z, int64(36524))
	ic = base.I64_div_u_s(z, int64(146096))
	cK = 1460
	id = base.I64_div_u_s(z, cK)
	az = z + ib - (ic + id)
	ie = base.I64_div_u_s(az, cK)
	ig = base.I64_div_u_s(az, int64(36500))
	cL = base.I64_div_u_s(az, int64(365))
	cM = z - ie + ig + cL*-365
	cN = cM*5 + 2
	if uint64(cN) < 1530 {
		goto p
	}
	cO = -9
q:
	cP = 153
	cQ = base.I64_div_u_s(cN, cP)
	cR = cO + cQ
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cR
	ih = base.I64_div_u_s(cQ*cP+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cM - ih + 1
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(base.B2i32(cR < 3)) + (cL + cJ*400)
	fZ = Fn120(m, 9062993, 13, h, 0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	Fn320(m, h)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, fZ)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+88))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	Fn9572(m, b+168, 8480698, 6, f5)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+88))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(f9 != 0))
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	gb = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	gc = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	Fn9577(m, b+168, 8619672, 4, gb+gd)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	gg = Fn11300(m, gf, b+168)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
c:
	u = l - 16
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)+140))
	if bl == 0 {
		goto b
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bl)+36))
	if hb == 0 {
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	hd = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	aE = *(*int64)(unsafe.Add(a, uint32(hc+hd<<3-8)))
	ab = b + 152
	da = 86400
	db = base.I64_div_s(aE, da)
	aF = (aE-db*da)>>63 + db
	dc = aF + 719468
	if aF < -719468 {
		goto r
	}
	dd = dc
s:
	de = base.I64_div_s(dd, int64(146097))
	B = de*-146097 + dc
	is = base.I64_div_u_s(B, int64(36524))
	df = 1460
	it = base.I64_div_u_s(B, df)
	iu = base.I64_div_u_s(B, int64(146096))
	aG = is + B - (it + iu)
	dg = base.I64_div_u_s(aG, int64(365))
	*(*int64)(unsafe.Add(a, uint32(ab))) = dg + de*400
	iv = base.I64_div_u_s(aG, df)
	iw = base.I64_div_u_s(aG, int64(36500))
	dh = B - iv + iw + dg*-365
	di = 5
	dj = 2
	dk = dh*di + dj
	dl = 153
	dm = base.I64_div_u_s(dk, dl)
	ix = base.I64_div_u_s(dm*dl+dj, di)
	*(*int64)(unsafe.Add(a, uint32(b+128))) = dh - ix + 1
	if uint64(dk) < 1530 {
		goto t
	}
	dn = -9
u:
	do = dn + dm
	*(*int64)(unsafe.Add(a, uint32(b+136))) = do
	iy = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = iy + base.I64_extend_i32_u(base.B2i32(do < 3))
	dp = int64(*(*int32)(unsafe.Add(a, uint32(b)+160)))
	ac = b + 144
	dq = 86400
	dr = base.I64_div_s(dp, dq)
	aH = (dp-dr*dq)>>63 + dr
	ds = aH + 719468
	if aH < -719468 {
		goto v
	}
	dt = ds
w:
	du = base.I64_div_s(dt, int64(146097))
	C = du*-146097 + ds
	iz = base.I64_div_u_s(C, int64(36524))
	dv = 1460
	iA = base.I64_div_u_s(C, dv)
	iB = base.I64_div_u_s(C, int64(146096))
	aI = iz + C - (iA + iB)
	dw = base.I64_div_u_s(aI, int64(365))
	*(*int64)(unsafe.Add(a, uint32(ac))) = dw + du*400
	iC = base.I64_div_u_s(aI, dv)
	iD = base.I64_div_u_s(aI, int64(36500))
	dx = C - iC + iD + dw*-365
	dy = 5
	dz = 2
	dA = dx*dy + dz
	dB = 153
	dC = base.I64_div_u_s(dA, dB)
	iE = base.I64_div_u_s(dC*dB+dz, dy)
	*(*int64)(unsafe.Add(a, uint32(b+128))) = dx - iE + 1
	if uint64(dA) < 1530 {
		goto x
	}
	dD = -9
y:
	dE = dD + dC
	*(*int64)(unsafe.Add(a, uint32(b+136))) = dE
	iF = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = iF + base.I64_extend_i32_u(base.B2i32(dE < 3))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	iG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if iG < dF {
		goto b
	}
	o = dF
z:
	H = b + 24
	base.MemoryFill(m, H, int32(0), int32(104))
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	p = H + bm<<3
	bn = p + 56
	bo = p + 8
	k = *(*int32)(unsafe.Add(a, uint32(he)+140))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+32))
	iH = Fn316(m, bp, o)
	a = m.M
	aJ = o - 1
	iI = base.I64_div_s(aJ, int64(4))
	iJ = base.I64_div_s(aJ, int64(-100))
	iK = base.I64_div_s(aJ, int64(400))
	dG = (o*365+iI+iJ+iK)*86400 - 62167132800
	iL = int64(*(*int32)(unsafe.Add(a, uint32(bp)+16)))
	iM = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aK = iH + dG + iL - iM
	bq = *(*int32)(unsafe.Add(a, uint32(k)+36))
	iN = Fn316(m, bq, o)
	a = m.M
	iO = int64(*(*int32)(unsafe.Add(a, uint32(bq)+16)))
	iP = *(*int64)(unsafe.Add(a, uint32(k)+24))
	aL = iN + dG + iO - iP
	if aK < aL {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(bo))) = aL
	*(*int64)(unsafe.Add(a, uint32(p+16))) = aK
	iS = int64(*(*int32)(unsafe.Add(a, uint32(k)+44)))
	*(*int64)(unsafe.Add(a, uint32(p+64))) = iS
	iT = int64(*(*int32)(unsafe.Add(a, uint32(k)+40)))
	*(*int64)(unsafe.Add(a, uint32(bn))) = iT
B:
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 2
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if br != 0 {
		goto C
	}
D:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if o < i1 {
		o = o + 1
		goto z
	}
b:
	m.G0 = b + 192
	return
h:
	aR = l0 + 16
	goto i
a:
	return
j:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn146(m, d5)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	gv = *(*int32)(unsafe.Add(a, uint32(bb)))
	gw = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	Fn9577(m, b+168, 8619672, 4, gv+gw)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l1)))
	gz = Fn11300(m, gy, b+168)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	n = l - 16
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	ii = *(*int64)(unsafe.Add(a, uint32(bd)+56))
	if uint64(ii) <= uint64(N) {
		goto c
	}
	be = base.I32_wrap_i64(N)
	s = be << 3
	t = be
	bf = bd
	cS = N
E:
	gB = *(*int32)(unsafe.Add(a, uint32(bf)+80))
	ij = *(*int64)(unsafe.Add(a, uint32(gB+s)))
	ik = int64(*(*int32)(unsafe.Add(a, uint32(b)+160)))
	if ik <= ij {
		goto b
	}
	gC = Fn11253(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gC
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+80))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+s)))
	Fn9572(m, b+168, 8509480, 2, gG)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+80))
	aA = *(*int64)(unsafe.Add(a, uint32(gJ+s)))
	i = Fn319(m)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(i)+212)) = Y
	*(*int64)(unsafe.Add(a, uint32(i)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(i)+176)) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = Y
	aB = 86400
	cT = base.I64_div_s(aA, aB)
	cU = aA - cT*aB
	cV = cU >> 63
	cW = cV&aB + cU
	bg = base.I32_wrap_i64(cW)
	bh = 60
	gL = base.I32_rem_u_s(bg, bh)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = base.I64_extend_i32_u(gL)
	gM = base.I32_div_u_s(bg, int32(3600))
	cX = base.I64_extend_i32_u(gM)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cX
	gN = base.I32_div_s(base.I32_wrap_i64(cX*4294963696+cW), bh)
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = base.I64_extend_i32_s(gN)
	aC = cT + cV
	cY = aC + 719468
	if aC < -719468 {
		goto F
	}
	cZ = cY
G:
	c0 = base.I64_div_s(cZ, int64(146097))
	A = c0*-146097 + cY
	il = base.I64_div_u_s(A, int64(36524))
	im = base.I64_div_u_s(A, int64(146096))
	c1 = 1460
	in = base.I64_div_u_s(A, c1)
	aD = A + il - (im + in)
	io = base.I64_div_u_s(aD, c1)
	ip = base.I64_div_u_s(aD, int64(36500))
	c2 = base.I64_div_u_s(aD, int64(365))
	c3 = A - io + ip + c2*-365
	c4 = c3*5 + 2
	if uint64(c4) < 1530 {
		goto H
	}
	c5 = -9
I:
	c6 = 153
	c7 = base.I64_div_u_s(c4, c6)
	c8 = c5 + c7
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = c8
	iq = base.I64_div_u_s(c7*c6+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = c3 - iq + 1
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(base.B2i32(c8 < 3)) + (c2 + c0*400)
	gO = Fn120(m, 9062993, 13, i, 0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	Fn320(m, i)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, gO)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	gS = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	gT = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT+t))))
	gV = *(*int32)(unsafe.Add(a, uint32(gS+gU*20)))
	Fn9572(m, b+168, 8480698, 6, gV)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	gX = *(*int32)(unsafe.Add(a, uint32(bj)+88))
	gY = *(*int32)(unsafe.Add(a, uint32(bj)+84))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+t))))
	g0 = *(*int32)(unsafe.Add(a, uint32(gX+gZ*20)+4))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(g0 != 0))
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	g3 = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	g4 = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4+t))))
	g6 = *(*int32)(unsafe.Add(a, uint32(g3+g5*20)+8))
	Fn9577(m, b+168, 8619672, 4, g2+g6)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g9 = Fn11300(m, g8, b+168)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	c9 = cS + 1
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	ir = *(*int64)(unsafe.Add(a, uint32(bk)+56))
	if uint64(c9) < uint64(ir) {
		s = s + 8
		t = t + 1
		bf = bk
		cS = c9
		goto E
	}
	goto c
e:
	bb = a9
	bc = ba
	N = 0
	goto d
l:
	ea = Fn11253(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	ec = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9572(m, b+168, 8509480, 2, ec)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ah = int64(*(*int32)(unsafe.Add(a, uint32(b)+164)))
	c = Fn319(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	ai = 86400
	bx = base.I64_div_s(ah, ai)
	by = ah - bx*ai
	bz = by >> 63
	bA = bz&ai + by
	aT = base.I32_wrap_i64(bA)
	aU = 60
	ef = base.I32_rem_u_s(aT, aU)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(ef)
	eg = base.I32_div_u_s(aT, int32(3600))
	bB = base.I64_extend_i32_u(eg)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bB
	eh = base.I32_div_s(base.I32_wrap_i64(bB*4294963696+bA), aU)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(eh)
	aj = bx + bz
	bC = aj + 719468
	if aj < -719468 {
		goto J
	}
	bD = bC
K:
	bE = base.I64_div_s(bD, int64(146097))
	v = bE*-146097 + bC
	hM = base.I64_div_u_s(v, int64(36524))
	hN = base.I64_div_u_s(v, int64(146096))
	bF = 1460
	hO = base.I64_div_u_s(v, bF)
	ak = v + hM - (hN + hO)
	hP = base.I64_div_u_s(ak, bF)
	hQ = base.I64_div_u_s(ak, int64(36500))
	bG = base.I64_div_u_s(ak, int64(365))
	bH = v - hP + hQ + bG*-365
	bI = bH*5 + 2
	if uint64(bI) < 1530 {
		goto L
	}
	bJ = -9
M:
	bK = 153
	bL = base.I64_div_u_s(bI, bK)
	bM = bJ + bL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bM
	hR = base.I64_div_u_s(bL*bK+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH - hR + 1
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(base.B2i32(bM < 3)) + (bG + bE*400)
	ei = Fn120(m, 9062993, 13, c, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn320(m, c)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, ei)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	P = l - 16
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+88))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	Fn9572(m, b+168, 8480698, 6, eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+88))
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(es != 0))
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	eu = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	a9 = aV + 92
	ba = eu
	goto e
J:
	bD = aj + 573372
	goto K
L:
	bJ = 3
	goto M
N:
	gi = Fn121(m, 9062993, 13, L, 0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, gi)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+88))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	Fn9572(m, b+168, 8480698, 6, gn)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+88))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(gs != 0))
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	gu = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	a9 = a8 + 92
	ba = gu
	goto e
m:
	bO = base.I64_extend_i32_s(aS)
	ev = *(*int32)(unsafe.Add(a, uint32(E)+80))
	Q = ev
	r = -1
	K = 0
O:
	hS = *(*int64)(unsafe.Add(a, uint32(Q)))
	if bO < hS {
		goto P
	}
	b5 = K + 1
	if bN != b5 {
		Q = Q + 8
		r = r + 1
		K = b5
		goto O
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+140))
	if a0 == 0 {
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	if eV == 0 {
		goto f
	}
	F = Fn310(m, bO, E)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn11253(m)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eX
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9572(m, b+168, 8509480, 2, eZ)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ao = int64(*(*int32)(unsafe.Add(a, uint32(b)+164)))
	f = Fn319(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = T
	ap = 86400
	b6 = base.I64_div_s(ao, ap)
	b7 = ao - b6*ap
	b8 = b7 >> 63
	b9 = b8&ap + b7
	a1 = base.I32_wrap_i64(b9)
	a2 = 60
	e2 = base.I32_rem_u_s(a1, a2)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = base.I64_extend_i32_u(e2)
	e3 = base.I32_div_u_s(a1, int32(3600))
	ca = base.I64_extend_i32_u(e3)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ca
	e4 = base.I32_div_s(base.I32_wrap_i64(ca*4294963696+b9), a2)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = base.I64_extend_i32_s(e4)
	aq = b6 + b8
	cb = aq + 719468
	if aq < -719468 {
		goto Q
	}
	cc = cb
R:
	cd = base.I64_div_s(cc, int64(146097))
	x = cd*-146097 + cb
	hZ = base.I64_div_u_s(x, int64(36524))
	h0 = base.I64_div_u_s(x, int64(146096))
	ce = 1460
	h1 = base.I64_div_u_s(x, ce)
	ar = x + hZ - (h0 + h1)
	h2 = base.I64_div_u_s(ar, ce)
	h3 = base.I64_div_u_s(ar, int64(36500))
	cf = base.I64_div_u_s(ar, int64(365))
	cg = x - h2 + h3 + cf*-365
	ch = cg*5 + 2
	if uint64(ch) < 1530 {
		goto S
	}
	ci = -9
T:
	cj = 153
	ck = base.I64_div_u_s(ch, cj)
	cl = ci + ck
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cl
	h4 = base.I64_div_u_s(ck*cj+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cg - h4 + 1
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(base.B2i32(cl < 3)) + (cf + cd*400)
	e5 = Fn120(m, 9062993, 13, f, 0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	Fn320(m, f)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, e5)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn9572(m, b+168, 8480698, 6, e9)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(fb != 0))
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn9577(m, b+168, 8619672, 4, fd)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l1)))
	fg = Fn11300(m, ff, b+168)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Fn328(m, F)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto c
P:
	ew = Fn11253(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9572(m, b+168, 8509480, 2, ey)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	L = int64(*(*int32)(unsafe.Add(a, uint32(b)+164)))
	if K == 0 {
		goto N
	}
	e = Fn319(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = R
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = R
	al = 86400
	bP = base.I64_div_s(L, al)
	bQ = L - bP*al
	bR = bQ >> 63
	bS = bR&al + bQ
	aW = base.I32_wrap_i64(bS)
	aX = 60
	eB = base.I32_rem_u_s(aW, aX)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(eB)
	eC = base.I32_div_u_s(aW, int32(3600))
	bT = base.I64_extend_i32_u(eC)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bT
	eD = base.I32_div_s(base.I32_wrap_i64(bT*4294963696+bS), aX)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_s(eD)
	am = bP + bR
	bU = am + 719468
	if am < -719468 {
		goto U
	}
	bV = bU
V:
	bW = base.I64_div_s(bV, int64(146097))
	w = bW*-146097 + bU
	hT = base.I64_div_u_s(w, int64(36524))
	hU = base.I64_div_u_s(w, int64(146096))
	bX = 1460
	hV = base.I64_div_u_s(w, bX)
	an = w + hT - (hU + hV)
	hW = base.I64_div_u_s(an, bX)
	hX = base.I64_div_u_s(an, int64(36500))
	bY = base.I64_div_u_s(an, int64(365))
	bZ = w - hW + hX + bY*-365
	b0 = bZ*5 + 2
	if uint64(b0) < 1530 {
		goto W
	}
	b1 = -9
X:
	b2 = 153
	b3 = base.I64_div_u_s(b0, b2)
	b4 = b1 + b3
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b4
	hY = base.I64_div_u_s(b3*b2+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bZ - hY + 1
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(base.B2i32(b4 < 3)) + (bY + bW*400)
	eE = Fn120(m, 9062993, 13, e, 0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn320(m, e)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, eE)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	eI = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	eJ = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ+r))))
	eL = *(*int32)(unsafe.Add(a, uint32(eI+eK*20)))
	Fn9572(m, b+168, 8480698, 6, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	eN = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	eO = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO+r))))
	eQ = *(*int32)(unsafe.Add(a, uint32(eN+eP*20)+4))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(eQ != 0))
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	eS = *(*int32)(unsafe.Add(a, uint32(S)+88))
	eT = *(*int32)(unsafe.Add(a, uint32(S)+84))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+r))))
	bb = S + 92
	bc = eS + eU*20
	N = K
	goto d
U:
	bV = am + 573372
	goto V
W:
	b1 = 3
	goto X
f:
	fj = Fn11253(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fj
	fl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9572(m, b+168, 8509480, 2, fl)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	as = int64(*(*int32)(unsafe.Add(a, uint32(b)+164)))
	g = Fn319(m)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(g)+176)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = U
	at = 86400
	cm = base.I64_div_s(as, at)
	cn = as - cm*at
	co = cn >> 63
	cp = co&at + cn
	a3 = base.I32_wrap_i64(cp)
	a4 = 60
	fo = base.I32_rem_u_s(a3, a4)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = base.I64_extend_i32_u(fo)
	fp = base.I32_div_u_s(a3, int32(3600))
	cq = base.I64_extend_i32_u(fp)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cq
	fq = base.I32_div_s(base.I32_wrap_i64(cq*4294963696+cp), a4)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = base.I64_extend_i32_s(fq)
	au = cm + co
	cr = au + 719468
	if au < -719468 {
		goto Y
	}
	cs = cr
Z:
	ct = base.I64_div_s(cs, int64(146097))
	y = ct*-146097 + cr
	h5 = base.I64_div_u_s(y, int64(36524))
	h6 = base.I64_div_u_s(y, int64(146096))
	cu = 1460
	h7 = base.I64_div_u_s(y, cu)
	av = y + h5 - (h6 + h7)
	h8 = base.I64_div_u_s(av, cu)
	h9 = base.I64_div_u_s(av, int64(36500))
	cv = base.I64_div_u_s(av, int64(365))
	cw = y - h8 + h9 + cv*-365
	cx = cw*5 + 2
	if uint64(cx) < 1530 {
		goto aa
	}
	cy = -9
ab:
	cz = 153
	cA = base.I64_div_u_s(cx, cz)
	cB = cy + cA
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cB
	ia = base.I64_div_u_s(cA*cz+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cw - ia + 1
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(base.B2i32(cB < 3)) + (cv + ct*400)
	fr = Fn120(m, 9062993, 13, g, 0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn320(m, g)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, fr)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	fv = *(*int32)(unsafe.Add(a, uint32(V)+88))
	fw = *(*int32)(unsafe.Add(a, uint32(V)+84))
	fx = *(*int32)(unsafe.Add(a, uint32(V)+56))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fw+fx-1))))
	fz = *(*int32)(unsafe.Add(a, uint32(fv+fy*20)))
	Fn9572(m, b+168, 8480698, 6, fz)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	fB = *(*int32)(unsafe.Add(a, uint32(W)+88))
	fC = *(*int32)(unsafe.Add(a, uint32(W)+84))
	fD = *(*int32)(unsafe.Add(a, uint32(W)+56))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fC+fD-1))))
	fF = *(*int32)(unsafe.Add(a, uint32(fB+fE*20)+4))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(fF != 0))
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	fH = *(*int32)(unsafe.Add(a, uint32(G)+92))
	fI = *(*int32)(unsafe.Add(a, uint32(G)+88))
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+84))
	fK = *(*int32)(unsafe.Add(a, uint32(G)+56))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fJ+fK-1))))
	fM = *(*int32)(unsafe.Add(a, uint32(fI+fL*20)+8))
	Fn9577(m, b+168, 8619672, 4, fH+fM)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l1)))
	fP = Fn11300(m, fO, b+168)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto c
Q:
	cc = aq + 573372
	goto R
S:
	ci = 3
	goto T
Y:
	cs = au + 573372
	goto Z
aa:
	cy = 3
	goto ab
n:
	cI = ay + 573372
	goto o
p:
	cO = 3
	goto q
F:
	cZ = aC + 573372
	goto G
H:
	c5 = 3
	goto I
r:
	dd = aF + 573372
	goto s
t:
	dn = 3
	goto u
v:
	dt = aH + 573372
	goto w
x:
	dD = 3
	goto y
A:
	*(*int64)(unsafe.Add(a, uint32(bo))) = aK
	*(*int64)(unsafe.Add(a, uint32(p+16))) = aL
	iQ = int64(*(*int32)(unsafe.Add(a, uint32(k)+44)))
	*(*int64)(unsafe.Add(a, uint32(bn))) = iQ
	iR = int64(*(*int32)(unsafe.Add(a, uint32(k)+40)))
	*(*int64)(unsafe.Add(a, uint32(p+64))) = iR
	goto B
C:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	q = b + 80
	bs = 0
	I = hf
	ad = br
ac:
	ae = q - 48
	aM = *(*int64)(unsafe.Add(a, uint32(ae)))
	if aM <= aE {
		ag = I
		J = ad
		goto g
	}
	if aM < base.I64_extend_i32_s(I) {
		ag = I
		J = ad
		goto g
	}
	iU = int64(*(*int32)(unsafe.Add(a, uint32(b)+160)))
	if iU < aM {
		goto b
	}
	hg = Fn11253(m)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hg
	hi = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn9572(m, b+168, 8509480, 2, hi)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(ae)))
	j = Fn319(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(j)+212)) = af
	*(*int64)(unsafe.Add(a, uint32(j)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(j)+176)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = af
	aO = 86400
	dH = base.I64_div_s(aN, aO)
	dI = aN - dH*aO
	dJ = dI >> 63
	dK = dJ&aO + dI
	bt = base.I32_wrap_i64(dK)
	bu = 60
	hl = base.I32_rem_u_s(bt, bu)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(hl)
	hm = base.I32_div_u_s(bt, int32(3600))
	dL = base.I64_extend_i32_u(hm)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dL
	hn = base.I32_div_s(base.I32_wrap_i64(dL*4294963696+dK), bu)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_s(hn)
	aP = dH + dJ
	dM = aP + 719468
	if aP < -719468 {
		goto ad
	}
	dN = dM
ae:
	dO = base.I64_div_s(dN, int64(146097))
	D = dO*-146097 + dM
	iV = base.I64_div_u_s(D, int64(36524))
	iW = base.I64_div_u_s(D, int64(146096))
	dP = 1460
	iX = base.I64_div_u_s(D, dP)
	aQ = D + iV - (iW + iX)
	iY = base.I64_div_u_s(aQ, dP)
	iZ = base.I64_div_u_s(aQ, int64(36500))
	dQ = base.I64_div_u_s(aQ, int64(365))
	dR = D - iY + iZ + dQ*-365
	dS = dR*5 + 2
	if uint64(dS) < 1530 {
		goto af
	}
	dT = -9
ag:
	dU = 153
	dV = base.I64_div_u_s(dS, dU)
	dW = dT + dV
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dW
	i0 = base.I64_div_u_s(dV*dU+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dR - i0 + 1
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(base.B2i32(dW < 3)) + (dQ + dO*400)
	ho = Fn120(m, 9062993, 13, j, 0)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn320(m, j)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn9576(m, b+168, 8820486, 4, ho)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+88))
	hu = *(*int32)(unsafe.Add(a, uint32(q)))
	hv = *(*int32)(unsafe.Add(a, uint32(ht+hu*20)))
	Fn9572(m, b+168, 8480698, 6, hv)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(u)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+88))
	hz = *(*int32)(unsafe.Add(a, uint32(q)))
	hA = *(*int32)(unsafe.Add(a, uint32(hy+hz*20)+4))
	Fn9574(m, b+168, 8445875, 5, base.B2i32(hA != 0))
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	hC = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	hD = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	hE = *(*int32)(unsafe.Add(a, uint32(q)))
	hF = *(*int32)(unsafe.Add(a, uint32(hD+hE*20)+8))
	Fn9577(m, b+168, 8619672, 4, hC+hF)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l1)))
	hI = Fn11300(m, hH, b+168)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ag = hL
	J = hK
g:
	bw = bs + 1
	if uint32(bw) < uint32(J) {
		q = q + 8
		bs = bw
		I = ag
		ad = J
		goto ac
	}
	goto D
ad:
	dN = aP + 573372
	goto ae
af:
	dT = 3
	goto ag
}
func Fn1869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, fK, u, fL, b1, fM, X, fN, Y, o, fO, fP, Z, fQ, b2, fR int32
	var aU, aV, b3, b4, b5, aa, b6, ab, b7, fS, aW, fT, fU, fV, aX, fW int32
	var fX, fY, aY, fZ, f0, f1, f2, b8, f3, f4, f5, b, C, b9, ca, aZ int32
	var cb, cc, cd, ce, a0, ac, cf, cg, ch, a1, ad, ci, cj, a2, ck, cl int32
	var ae, n, p, af, f6, f7, f8, f9, cm, cn, ga, gb, gc, f, g, gd int32
	var ge, gf, gg, d, gh, gi, gj, gk, ag, gl, gm, co, cp, gn, a3, cq int32
	var a4, a5, gp, cr, gq, cs, gr, D, ct, cu, cv, cw, cx, cy, gs, cz int32
	var cA, cB, v, a6, a7, ah, a8, gt, gu, cC, gv, cD, gw, cE, gx, cF int32
	var cG, cH, cI, cJ, a9, cK, cL, cM, ai, cN, cO, cP, gy, cQ, ba, cR int32
	var cS, cT, aj, cU, E, cV, ak, gz, cW, gA, cX, gB, gC, cY, cZ, F int32
	var gD, c0, bb, c1, c2, gE, gF, c3, c4, c5, gG, bc, c6, al, bd, be int32
	var c7, gH, gI, gJ, am, gK, gL, gM, gN, c8, c9, da, db, gO, dc, bf int32
	var dd, gP, gQ, gR, gS, e, gT, gU, gV, gW, an, gX, gY, de, df, gZ int32
	var bg, dg, bh, bi, g0, dh, g1, di, g2, G, dj, dk, dl, dm, dn, do int32
	var g3, dp, dq, dr, w, bj, bk, ao, bl, g4, g5, ds, g6, dt, g7, du int32
	var g8, dv, dw, dx, dy, dz, bm, dA, dB, dC, ap, dD, dE, dF, g9, dG int32
	var bn, dH, dI, dJ, aq, dK, H, dL, ar, ha, dM, hb, dN, hc, hd, dO int32
	var dP, I, he, dQ, bo, dR, dS, hf, hg, dT, dU, dV, hh, bp, dW, as int32
	var at, dX, hi, hj, hk, au, hl, hm, hn, ho, dY, dZ, d0, hp, d1, bq int32
	var d2, hq, hr, hs, ht, hu, hv, c, hw, hx, hy, hz, av, hA, hB, d3 int32
	var d4, hC, br, d5, bs, bt, hD, d6, hE, d7, hF, J, d8, d9, ea, eb int32
	var ec, ed, hG, ee, ef, eg, x, bu, bv, aw, bw, hH, hI, eh, hJ, ei int32
	var hK, ej, hL, ek, el, em, en, eo, bx, ep, eq, er, ax, es, et, eu int32
	var hM, ev, by, ew, ex, ey, ay, ez, K, eA, az, hN, eB, hO, eC, hP int32
	var hQ, eD, eE, L, hR, eF, bz, eG, eH, hS, hT, eI, eJ, eK, hU, eL int32
	var bA, aA, eM, bB, bC, eN, hV, hW, hX, hY, aB, hZ, h0, h1, h2, eO int32
	var eP, eQ, eR, h3, bD, eS, eT, eU, h4, h5, j, eV, eW, y, eX, h6 int32
	var h7, eY, h8, h9, N, bE, ia, ib, O, bF, ic, aC, aD, P, id, eZ int32
	var ie, ig, e0, ih, aE, ii, bG, e1, bH, bI, bJ, ij, e2, ik, il, Q int32
	var e3, e4, e5, im, e6, in, k, e7, e8, io, e9, ip, iq, R, bK, ir int32
	var is, S, bL, it, z, iu, aF, aG, aH, iv, fa, iw, ix, aI, bM, fb int32
	var bN, fc, fd, iy, T, iz, iA, fe, ff, fg, bO, iB, aJ, l, iC, iD int32
	var iE, iF int32
	var iG, bP, bQ, A, aK, fh, fi, U, fj, fk, fl, fm, h, iH, aL, aM float64
	var iI, iJ, iK, iL, q, iM, aN, aO, iN, iO, iP, iQ, r, fn, fo, fp float64
	var i, iR, aP, aQ, iS, iT, iU, iV, s, iW, aR, aS, iX, iY, iZ, i0 float64
	var t, fq, fr, fs, ft, fu, fv, fw float64
	var bR float32
	var V, bS, B, fx, fy, fz, fA, bT, fB, fC, fD, bU, bV, bW, fE, fF int64
	var bX, bY, aT, bZ, fG, b0, fH, fI, i1, fJ, i2 int64
	_, _, _, _ = gb, h8, iu, iD
	W = 0
	fK = m.G0
	u = fK - 16
	m.G0 = u
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fL != 3 {
		goto E
	}
	Y = l0 + 48
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fO == 8 {
		goto F
	}
	aW = o
G:
	if aW == 0 {
		goto H
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	Fn9525(m, 3, 1, fU+16, 0, Y)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
c:
	m.G0 = u + 16
	return
E:
	b1 = 3
	Fn9524(m, b1, b1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	X = 0
	Fn9525(m, 1, X, X, X, X)
	a = m.M
	fN = m.ExcPending
	if fN == 0 {
		goto c
	}
a:
	return
l:
	aX = l0 - -64
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if fW == 5 {
		goto I
	}
	bP = Fn9551(m, aX, 2)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if base.F64_eq(bP, bP) != 0 {
		bQ = bP
		goto p
	}
	Fn9525(m, 9, 2, 0, 20, aX)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto c
F:
	if o == 0 {
		goto l
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	if Z == o {
		goto l
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if fQ&1 != 0 {
		goto J
	}
	b5 = Z
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = base.B2i32(aa == o)
	if aa == o {
		ab = b6
		goto m
	}
	if aa != 0 {
		b5 = aa
		goto K
	}
	ab = b6
m:
	b7 = ab
L:
	if b7 != 0 {
		goto l
	}
	fS = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = fS
	goto G
J:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+272))
	if b2 == 0 {
		goto M
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)+288))
	aU = fR
	aV = b2 - 1
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b4 = base.B2i32(b3 == o)
	if b3 == o {
		ab = b4
		goto m
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV - 1
		goto N
	}
	ab = b4
	goto m
M:
	b7 = 0
	goto L
H:
	Fn9525(m, 9, 1, 0, 18, Y)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto c
p:
	aY = l0 + 80
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if fZ == 4 {
		goto O
	}
	f1 = Fn9548(m, aY, u+12, 3)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 != 0 {
		goto q
	}
	b8 = 0
	Fn9525(m, 9, 3, b8, b8, aY)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto c
I:
	iG = *(*float64)(unsafe.Add(a, uint32(aX)))
	bQ = iG
	goto p
q:
	if base.F64_gt(base.F64_abs(bQ), float64(2.1474836e+07)) != 0 {
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	b = *(*int32)(unsafe.Add(a, uint32(f5-8)))
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = 0
	bR = base.F32_demote_f64(bQ)
	A = base.F64_convert_i32_s(base.I32_trunc_sat_f32_s(base.F32_floor(base.F32_mul(bR, float32(100)))))
	aK = float64(36000)
	V = base.I64_reinterpret_f64(aK)
	bS = V << 1
	if bS == 0 {
		goto r
	}
	if base.F64_ne(aK, aK) != 0 {
		goto r
	}
	B = base.I64_reinterpret_f64(A)
	ca = 2047
	aZ = base.I32_wrap_i64(int64(uint64(B)>>52)) & ca
	if aZ != ca {
		goto Q
	}
r:
	fh = base.F64_mul(A, aK)
	U = base.F64_div(fh, fh)
h:
	if b == 0 {
		aJ = b9
		goto i
	}
	if C < 0 {
		aJ = b9
		goto i
	}
	n = base.I32_trunc_sat_f64_s(U)
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if p != 0 {
		goto R
	}
	if uint32(C) <= 255 {
		goto S
	}
	cm = C
T:
	cn = Fn2132(m, b)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = Fn2139(m, cn)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	f = cn
	g = cm
U:
	if n < 0 {
		goto V
	}
	if 17999 < n {
		goto W
	}
	if n == 0 {
		goto X
	}
	if n != 9000 {
		goto n
	}
Y:
	if p == 0 {
		goto Z
	}
aa:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn2107(m, gf, gg)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if d != 0 {
		goto ab
	}
ac:
	l = d
b:
	if l == 0 {
		goto ad
	}
	iC = *(*int32)(unsafe.Add(a, _consts[1]))
	iD = Fn9569(m, l1, iC)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(iF-8))) = l
	goto c
O:
	f0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f0
	goto q
P:
	*(*int64)(unsafe.Add(a, uint32(u))) = 92233722580455916
	Fn9533(m, 2, 8957673, u)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto c
Q:
	fx = B << 1
	if uint64(fx) <= uint64(bS) {
		goto ae
	}
	cb = base.I32_wrap_i64(int64(uint64(V)>>52)) & 2047
	if aZ == 0 {
		goto af
	}
	ac = aZ
	bT = B&4503599627370495 | 4503599627370496
ag:
	if cb == 0 {
		goto ah
	}
	ad = cb
	bU = V&4503599627370495 | 4503599627370496
ai:
	if ad < ac {
		goto aj
	}
	bX = bT
	a2 = ac
ak:
	bY = bX - bU
	if bY < 0 {
		aT = bX
		goto s
	}
	if bY != 0 {
		aT = bY
		goto s
	}
	U = base.F64_mul(A, float64(0))
	goto h
ae:
	if bS == fx {
		goto al
	}
	fi = A
am:
	U = fi
	goto h
al:
	fi = base.F64_mul(A, float64(0))
	goto am
af:
	cc = 0
	fy = B << 12
	if 0 <= fy {
		goto an
	}
	a0 = cc
ao:
	ac = a0
	bT = B << (uint(base.I64_extend_i32_u(1-a0)) % 64)
	goto ag
an:
	fz = fy
	cd = cc
ap:
	ce = cd - 1
	fA = fz << 1
	if 0 <= fA {
		fz = fA
		cd = ce
		goto ap
	}
	a0 = ce
	goto ao
ah:
	cf = 0
	fB = V << 12
	if 0 <= fB {
		goto aq
	}
	a1 = cf
ar:
	ad = a1
	bU = V << (uint(base.I64_extend_i32_u(1-a1)) % 64)
	goto ai
aq:
	fC = fB
	cg = cf
as:
	ch = cg - 1
	fD = fC << 1
	if 0 <= fD {
		fC = fD
		cg = ch
		goto as
	}
	a1 = ch
	goto ar
aj:
	bV = bT
	ci = ac
at:
	bW = bV - bU
	if bW < 0 {
		fE = bV
		goto t
	}
	if bW != 0 {
		fE = bW
		goto t
	}
	U = base.F64_mul(A, float64(0))
	goto h
au:
	bX = fF
	a2 = ad
	goto ak
t:
	fF = fE << 1
	cj = ci - 1
	if ad < cj {
		bV = fF
		ci = cj
		goto at
	}
	goto au
s:
	if uint64(aT) <= 4503599627370495 {
		goto av
	}
	b0 = aT
	ae = a2
aw:
	if 0 < ae {
		goto ax
	}
	fH = int64(uint64(b0) >> (uint(base.I64_extend_i32_u(1-ae)) % 64))
ay:
	U = base.F64_reinterpret_i64(fH | B&int64(-9223372036854775807-1))
	goto h
av:
	bZ = aT
	ck = a2
az:
	cl = ck - 1
	fG = bZ << 1
	if uint64(bZ) < 2251799813685248 {
		bZ = fG
		ck = cl
		goto az
	}
	b0 = fG
	ae = cl
	goto aw
ax:
	fH = b0 - 4503599627370496 | base.I64_extend_i32_u(ae)<<52
	goto ay
i:
	l = aJ
	goto b
R:
	f = b
	g = C
	goto U
S:
	af = b + C<<2
	f6 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+1040))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+2064))
	cm = f6<<16 + f7<<24 + f8<<8 + f9
	goto T
n:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if uint32(eU-31) <= 4294967265 {
		goto aA
	}
	if eU == 16 {
		goto aB
	}
	e6 = 0
	in = m.G0
	k = in - 80
	m.G0 = k
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e8 = 2
	io = base.I32_div_s(e7, e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ip = base.I32_div_s(e9, e8)
	fp = base.F64_promote_f32(bR)
	i = base.F64_mul(base.F64_div(fp, float64(180)), float64(3.141592653589793))
	iq = m.G0
	R = iq - 16
	m.G0 = R
	bK = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(bK) <= 1072243195 {
		goto aC
	}
	if 2146435072 <= uint32(bK) {
		goto aD
	}
	ir = Fn27828(m, i, R)
	a = m.M
	aP = *(*float64)(unsafe.Add(a, uint32(R)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(R)))
	switch ir&3 - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
	}
	iS = Fn27829(m, aQ, aP, 1)
	a = m.M
	s = iS
d:
	m.G0 = R + 16
	is = m.G0
	S = is - 16
	m.G0 = S
	bL = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(bL) <= 1072243195 {
		goto aH
	}
	if 2146435072 <= uint32(bL) {
		t = base.F64_sub(i, i)
		goto e
	}
	it = Fn27828(m, i, S)
	a = m.M
	aR = *(*float64)(unsafe.Add(a, uint32(S)+8))
	aS = *(*float64)(unsafe.Add(a, uint32(S)))
	switch it&3 - 1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	default:
	}
	iX = Fn27827(m, aS, aR)
	a = m.M
	t = iX
e:
	m.G0 = S + 16
	if g < 0 {
		bO = e6
		goto u
	}
	z = k + 16
	fJ = 0
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = fJ
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = fJ
	fq = base.F64_div(base.F64_mul(fp, float64(3.141592653589793)), float64(180))
	fr = Fn27830(m, fq)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = fr
	fs = Fn27852(m, fq)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = fs
	*(*float64)(unsafe.Add(a, uint32(z))) = fr
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = base.F64_neg(fs)
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = 0
	i2 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = i2
	iu = Fn1999(m, k - -64, k+16, k)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = Fn2107(m, aF, aG)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if aH == 0 {
		bO = e6
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[5]))) = 1
	if aG == 0 {
		goto v
	}
	if aF == 0 {
		goto v
	}
	fa = -2
	iw = base.I32_div_s(aF, fa)
	ix = base.I32_div_s(aG, fa)
	aI = W
aL:
	ft = base.F64_convert_i32_s(aI + ix)
	bM = iw
	fb = aF
	bN = 0
aM:
	fu = base.F64_convert_i32_s(bM)
	fv = base.F64_add(base.F64_add(base.F64_mul(t, ft), base.F64_mul(s, fu)), base.F64_convert_i32_s(ip))
	fc = base.I32_trunc_sat_f64_s(base.F64_floor(fv))
	if fc < -1 {
		T = g
		goto j
	}
	fw = base.F64_add(base.F64_sub(base.F64_mul(t, fu), base.F64_mul(s, ft)), base.F64_convert_i32_s(io))
	fd = base.I32_trunc_sat_f64_s(base.F64_floor(fw))
	if fd < -1 {
		T = g
		goto j
	}
	if e9 <= fc {
		T = g
		goto j
	}
	if e7 <= fd {
		T = g
		goto j
	}
	iy = Fn2000(m, f, fw, fv, g, 0)
	a = m.M
	T = iy
j:
	iz = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[6])))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+aI<<2)))
	*(*int32)(unsafe.Add(a, uint32(iA+bN))) = T
	fe = 1
	ff = fb - fe
	if ff != 0 {
		bM = bM + fe
		fb = ff
		bN = bN + 4
		goto aM
	}
	fg = aI + 1
	if fg != aG {
		aI = fg
		goto aL
	}
v:
	bO = aH
u:
	m.G0 = k + 80
	if p == 0 {
		goto aN
	}
aO:
	aJ = bO
	goto i
w:
	if p == 0 {
		goto aP
	}
aQ:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn2107(m, hu, hv)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if c != 0 {
		goto aR
	}
aS:
	l = c
	goto b
X:
	if p == 0 {
		aJ = f
		goto i
	}
	hq = Fn2132(m, b)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	l = hq
	goto b
x:
	if p == 0 {
		goto aT
	}
aU:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn2107(m, gR, gS)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if e != 0 {
		goto aV
	}
aW:
	l = e
	goto b
W:
	if n == 18000 {
		goto w
	}
	if n != 27000 {
		goto n
	}
	goto x
V:
	if n == -27000 {
		goto Y
	}
	if n == -18000 {
		goto w
	}
	if n == -9000 {
		goto x
	}
	goto n
Z:
	Fn2108(m, f)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto aa
ab:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = 4294967296
	gj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = gj
	gk = m.G0
	ag = gk - 1024
	m.G0 = ag
	gl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if gl != 0 {
		goto y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if gm != 0 {
		goto y
	}
	base.MemoryFill(m, ag, int32(255), int32(1024))
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < co {
		goto aX
	}
aY:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < cS {
		goto aZ
	}
	F = cS
a0:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F < gD {
		goto a1
	}
	c3 = F
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c3
y:
	m.G0 = ag + 1024
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < c4 {
		goto a3
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = gi
	goto ac
aX:
	cp = 6200
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = gn
	cq = co
	a4 = 0
a5:
	if 0 < a3 {
		goto a6
	}
	cQ = a3
	ba = cq
a7:
	cR = a4 + 1
	if cR < ba {
		a3 = cQ
		cq = ba
		a4 = cR
		goto a5
	}
	goto aY
a6:
	a5 = 0
a8:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = 2
	gq = *(*int32)(unsafe.Add(a, uint32(gp+a4<<(uint(cr)%32))))
	cs = gq + a5
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	D = gr << (uint(cr) % 32)
	ct = ag + D
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cu == -1 {
		goto a9
	}
	cN = cu
ba:
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(cN)
	cO = a5 + 1
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cO < cP {
		a5 = cO
		goto a8
	}
	gy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cQ = cP
	ba = gy
	goto a7
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(D+(d+cp))))
	cw = *(*int32)(unsafe.Add(a, uint32(D+(d+2064))))
	cx = *(*int32)(unsafe.Add(a, uint32(D+(d+1040))))
	cy = *(*int32)(unsafe.Add(a, uint32(D+(d+16))))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if gs == 0 {
		goto bb
	}
	ai = cx<<8 + cy<<16 + cw + cv<<24
z:
	*(*int32)(unsafe.Add(a, uint32(ct))) = ai
	cN = ai
	goto ba
bb:
	cz = -1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cA <= 0 {
		ai = cz
		goto z
	}
	cB = 0
	v = b + cp
	a6 = cB
	a7 = cz
	ah = cB
	a8 = 1
bc:
	gt = *(*int32)(unsafe.Add(a, uint32(v-3112)))
	if gt == 0 {
		goto bd
	}
	a9 = a7
	cK = ah
	cL = a8
be:
	cM = a6 + 1
	if cA != cM {
		v = v + 4
		a6 = cM
		a7 = a9
		ah = cK
		a8 = cL
		goto bc
	}
	ai = a9
	goto z
bd:
	gu = *(*int32)(unsafe.Add(a, uint32(v-5160)))
	cC = gu - cx
	gv = *(*int32)(unsafe.Add(a, uint32(v-6184)))
	cD = gv - cy
	gw = *(*int32)(unsafe.Add(a, uint32(v-4136)))
	cE = gw - cw
	gx = *(*int32)(unsafe.Add(a, uint32(v)))
	cF = gx - cv
	cG = cC*cC + cD*cD + cE*cE + cF*cF
	cH = a8 | base.B2i32(cG < ah)
	if cH != 0 {
		goto bf
	}
	cI = ah
bg:
	if cH != 0 {
		goto bh
	}
	cJ = a7
bi:
	a9 = cJ
	cK = cI
	cL = 0
	goto be
bf:
	cI = cG
	goto bg
bh:
	cJ = a6
	goto bi
aZ:
	cT = 0
	aj = cT
	cU = cT
bj:
	E = d + aj
	cV = 16
	ak = b + aj
	gz = *(*int32)(unsafe.Add(a, uint32(ak+cV)))
	*(*int32)(unsafe.Add(a, uint32(E+cV))) = gz
	cW = 2064
	gA = *(*int32)(unsafe.Add(a, uint32(ak+cW)))
	*(*int32)(unsafe.Add(a, uint32(E+cW))) = gA
	cX = 1040
	gB = *(*int32)(unsafe.Add(a, uint32(ak+cX)))
	*(*int32)(unsafe.Add(a, uint32(E+cX))) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(E+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = gC
	cY = cU + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cY < cZ {
		aj = aj + 4
		cU = cY
		goto bj
	}
	F = cZ
	goto a0
a1:
	c0 = F
	bb = F<<2 + d + 3088
bk:
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = c1
	c2 = c0 + c1
	gE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c2 < gE {
		c0 = c2
		bb = bb + 4
		goto bk
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = gF
	goto a2
a3:
	if ge != 0 {
		goto bl
	}
	c5 = 1343
bm:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bc = gG
	c6 = c4
	al = W
bn:
	if 0 < bc {
		goto bo
	}
	dc = bc
	bf = c6
bp:
	dd = al + 1
	if dd < bf {
		bc = dc
		c6 = bf
		al = dd
		goto bn
	}
	goto a4
bl:
	c5 = 1342
	goto bm
bo:
	bd = 0
	be = -1
bq:
	c7 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, b, bd, al)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if gJ != 0 {
		goto br
	}
	am = c7 << 2
	gK = *(*int32)(unsafe.Add(a, uint32(b+1040+am)))
	gL = *(*int32)(unsafe.Add(a, uint32(am+(b+16))))
	gM = *(*int32)(unsafe.Add(a, uint32(am+(b+2064))))
	gN = *(*int32)(unsafe.Add(a, uint32(am+(b+6200))))
	c8 = gK<<8 + gL<<16 + gM + gN<<24
bs:
	Fn2115(m, d, al, be+gI, c8)
	a = m.M
	c9 = 1
	da = bd + c9
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if da < db {
		bd = da
		be = be - c9
		goto bq
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dc = db
	bf = gO
	goto bp
br:
	c8 = c7
	goto bs
aT:
	Fn2108(m, f)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto aU
aV:
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = 4294967296
	gV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = gV
	gW = m.G0
	an = gW - 1024
	m.G0 = an
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if gX != 0 {
		goto A
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if gY != 0 {
		goto A
	}
	base.MemoryFill(m, an, int32(255), int32(1024))
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < de {
		goto bt
	}
bu:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < dI {
		goto bv
	}
	I = dI
bw:
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I < he {
		goto bx
	}
	dT = I
by:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dT
A:
	m.G0 = an + 1024
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < dU {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = gU
	goto aW
bt:
	df = 6200
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = gZ
	dg = de
	bh = 0
bB:
	if 0 < bg {
		goto bC
	}
	dG = bg
	bn = dg
bD:
	dH = bh + 1
	if dH < bn {
		bg = dG
		dg = bn
		bh = dH
		goto bB
	}
	goto bu
bC:
	bi = 0
bE:
	g0 = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = 2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0+bh<<(uint(dh)%32))))
	di = g1 + bi
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	G = g2 << (uint(dh) % 32)
	dj = an + G
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == -1 {
		goto bF
	}
	dD = dk
bG:
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dD)
	dE = bi + 1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dE < dF {
		bi = dE
		goto bE
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dG = dF
	bn = g9
	goto bD
bF:
	dl = *(*int32)(unsafe.Add(a, uint32(G+(e+df))))
	dm = *(*int32)(unsafe.Add(a, uint32(G+(e+2064))))
	dn = *(*int32)(unsafe.Add(a, uint32(G+(e+1040))))
	do = *(*int32)(unsafe.Add(a, uint32(G+(e+16))))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if g3 == 0 {
		goto bH
	}
	ap = dn<<8 + do<<16 + dm + dl<<24
B:
	*(*int32)(unsafe.Add(a, uint32(dj))) = ap
	dD = ap
	goto bG
bH:
	dp = -1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dq <= 0 {
		ap = dp
		goto B
	}
	dr = 0
	w = b + df
	bj = dr
	bk = dp
	ao = dr
	bl = 1
bI:
	g4 = *(*int32)(unsafe.Add(a, uint32(w-3112)))
	if g4 == 0 {
		goto bJ
	}
	bm = bk
	dA = ao
	dB = bl
bK:
	dC = bj + 1
	if dq != dC {
		w = w + 4
		bj = dC
		bk = bm
		ao = dA
		bl = dB
		goto bI
	}
	ap = bm
	goto B
bJ:
	g5 = *(*int32)(unsafe.Add(a, uint32(w-5160)))
	ds = g5 - dn
	g6 = *(*int32)(unsafe.Add(a, uint32(w-6184)))
	dt = g6 - do
	g7 = *(*int32)(unsafe.Add(a, uint32(w-4136)))
	du = g7 - dm
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	dv = g8 - dl
	dw = ds*ds + dt*dt + du*du + dv*dv
	dx = bl | base.B2i32(dw < ao)
	if dx != 0 {
		goto bL
	}
	dy = ao
bM:
	if dx != 0 {
		goto bN
	}
	dz = bk
bO:
	bm = dz
	dA = dy
	dB = 0
	goto bK
bL:
	dy = dw
	goto bM
bN:
	dz = bj
	goto bO
bv:
	dJ = 0
	aq = dJ
	dK = dJ
bP:
	H = e + aq
	dL = 16
	ar = b + aq
	ha = *(*int32)(unsafe.Add(a, uint32(ar+dL)))
	*(*int32)(unsafe.Add(a, uint32(H+dL))) = ha
	dM = 2064
	hb = *(*int32)(unsafe.Add(a, uint32(ar+dM)))
	*(*int32)(unsafe.Add(a, uint32(H+dM))) = hb
	dN = 1040
	hc = *(*int32)(unsafe.Add(a, uint32(ar+dN)))
	*(*int32)(unsafe.Add(a, uint32(H+dN))) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(H+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = hd
	dO = dK + 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dO < dP {
		aq = aq + 4
		dK = dO
		goto bP
	}
	I = dP
	goto bw
bx:
	dQ = I
	bo = I<<2 + e + 3088
bQ:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dR
	dS = dQ + dR
	hf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dS < hf {
		dQ = dS
		bo = bo + 4
		goto bQ
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = hg
	goto by
bz:
	if gQ != 0 {
		goto bR
	}
	dV = 1343
bS:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = hh
	dW = dU
	as = W
bT:
	if 0 < bp {
		goto bU
	}
	d1 = bp
	bq = dW
bV:
	d2 = as + 1
	if d2 < bq {
		bp = d1
		dW = bq
		as = d2
		goto bT
	}
	goto bA
bR:
	dV = 1342
	goto bS
bU:
	at = 0
bW:
	dX = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, b, at, as)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if hk != 0 {
		goto bX
	}
	au = dX << 2
	hl = *(*int32)(unsafe.Add(a, uint32(b+1040+au)))
	hm = *(*int32)(unsafe.Add(a, uint32(au+(b+16))))
	hn = *(*int32)(unsafe.Add(a, uint32(au+(b+2064))))
	ho = *(*int32)(unsafe.Add(a, uint32(au+(b+6200))))
	dY = hl<<8 + hm<<16 + hn + ho<<24
bY:
	Fn2115(m, e, hj+(as^-1), at, dY)
	a = m.M
	dZ = at + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dZ < d0 {
		at = dZ
		goto bW
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d1 = d0
	bq = hp
	goto bV
bX:
	dY = dX
	goto bY
aP:
	Fn2108(m, f)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto aQ
aR:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = 4294967296
	hy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = hy
	hz = m.G0
	av = hz - 1024
	m.G0 = av
	hA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if hA != 0 {
		goto C
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if hB != 0 {
		goto C
	}
	base.MemoryFill(m, av, int32(255), int32(1024))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < d3 {
		goto bZ
	}
b0:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ex {
		goto b1
	}
	L = ex
b2:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L < hR {
		goto b3
	}
	eI = L
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eI
C:
	m.G0 = av + 1024
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < eJ {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = hx
	goto aS
bZ:
	d4 = 6200
	hC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = hC
	d5 = d3
	bs = 0
b7:
	if 0 < br {
		goto b8
	}
	ev = br
	by = d5
b9:
	ew = bs + 1
	if ew < by {
		br = ev
		d5 = by
		bs = ew
		goto b7
	}
	goto b0
b8:
	bt = 0
ca:
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	d6 = 2
	hE = *(*int32)(unsafe.Add(a, uint32(hD+bs<<(uint(d6)%32))))
	d7 = hE + bt
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	J = hF << (uint(d6) % 32)
	d8 = av + J
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d9 == -1 {
		goto cb
	}
	es = d9
cc:
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(es)
	et = bt + 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if et < eu {
		bt = et
		goto ca
	}
	hM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ev = eu
	by = hM
	goto b9
cb:
	ea = *(*int32)(unsafe.Add(a, uint32(J+(c+d4))))
	eb = *(*int32)(unsafe.Add(a, uint32(J+(c+2064))))
	ec = *(*int32)(unsafe.Add(a, uint32(J+(c+1040))))
	ed = *(*int32)(unsafe.Add(a, uint32(J+(c+16))))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if hG == 0 {
		goto cd
	}
	ax = ec<<8 + ed<<16 + eb + ea<<24
D:
	*(*int32)(unsafe.Add(a, uint32(d8))) = ax
	es = ax
	goto cc
cd:
	ee = -1
	ef = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ef <= 0 {
		ax = ee
		goto D
	}
	eg = 0
	x = b + d4
	bu = eg
	bv = ee
	aw = eg
	bw = 1
ce:
	hH = *(*int32)(unsafe.Add(a, uint32(x-3112)))
	if hH == 0 {
		goto cf
	}
	bx = bv
	ep = aw
	eq = bw
cg:
	er = bu + 1
	if ef != er {
		x = x + 4
		bu = er
		bv = bx
		aw = ep
		bw = eq
		goto ce
	}
	ax = bx
	goto D
cf:
	hI = *(*int32)(unsafe.Add(a, uint32(x-5160)))
	eh = hI - ec
	hJ = *(*int32)(unsafe.Add(a, uint32(x-6184)))
	ei = hJ - ed
	hK = *(*int32)(unsafe.Add(a, uint32(x-4136)))
	ej = hK - eb
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	ek = hL - ea
	el = eh*eh + ei*ei + ej*ej + ek*ek
	em = bw | base.B2i32(el < aw)
	if em != 0 {
		goto ch
	}
	en = aw
ci:
	if em != 0 {
		goto cj
	}
	eo = bv
ck:
	bx = eo
	ep = en
	eq = 0
	goto cg
ch:
	en = el
	goto ci
cj:
	eo = bu
	goto ck
b1:
	ey = 0
	ay = ey
	ez = ey
cl:
	K = c + ay
	eA = 16
	az = b + ay
	hN = *(*int32)(unsafe.Add(a, uint32(az+eA)))
	*(*int32)(unsafe.Add(a, uint32(K+eA))) = hN
	eB = 2064
	hO = *(*int32)(unsafe.Add(a, uint32(az+eB)))
	*(*int32)(unsafe.Add(a, uint32(K+eB))) = hO
	eC = 1040
	hP = *(*int32)(unsafe.Add(a, uint32(az+eC)))
	*(*int32)(unsafe.Add(a, uint32(K+eC))) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(K+3088))) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))) = hQ
	eD = ez + 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eD < eE {
		ay = ay + 4
		ez = eD
		goto cl
	}
	L = eE
	goto b2
b3:
	eF = L
	bz = L<<2 + c + 3088
cm:
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eG
	eH = eF + eG
	hS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eH < hS {
		eF = eH
		bz = bz + 4
		goto cm
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eI = hT
	goto b4
b5:
	if ht != 0 {
		goto cn
	}
	eK = 1343
co:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eL = eJ
	bA = hU
	aA = W
cp:
	if 0 < bA {
		goto cq
	}
	bD = eL
	eS = bA
cr:
	eT = aA + 1
	if eT < bD {
		eL = bD
		bA = eS
		aA = eT
		goto cp
	}
	goto b6
cn:
	eK = 1342
	goto co
cq:
	eM = -1
	bB = eM
	bC = 0
cs:
	eN = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, b, bC, aA)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if hY != 0 {
		goto ct
	}
	aB = eN << 2
	hZ = *(*int32)(unsafe.Add(a, uint32(b+1040+aB)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aB+(b+16))))
	h1 = *(*int32)(unsafe.Add(a, uint32(aB+(b+2064))))
	h2 = *(*int32)(unsafe.Add(a, uint32(aB+(b+6200))))
	eO = hZ<<8 + h0<<16 + h1 + h2<<24
cu:
	Fn2115(m, c, bB+hW, hX+(aA^eM), eO)
	a = m.M
	eP = 1
	eQ = bC + eP
	eR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eQ < eR {
		bB = bB - eP
		bC = eQ
		goto cs
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = h3
	eS = eR
	goto cr
ct:
	eO = eN
	goto cu
aA:
	if p != 0 {
		l = 0
		goto b
	}
	Fn2108(m, f)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	l = 0
	goto b
aB:
	h5 = m.G0
	j = h5 - 80
	m.G0 = j
	eV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = j + 16
	fj = base.F64_promote_f32(bR)
	fI = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = fI
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = fI
	fk = base.F64_div(base.F64_mul(fj, float64(3.141592653589793)), float64(180))
	fl = Fn27830(m, fk)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = fl
	fm = Fn27852(m, fk)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = fm
	*(*float64)(unsafe.Add(a, uint32(y))) = fl
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_neg(fm)
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = 0
	i1 = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = i1
	eX = 2
	h6 = base.I32_div_s(eW, eX)
	h7 = base.I32_div_s(eV, eX)
	eY = 16
	h8 = Fn1999(m, j - -64, j+eY, j)
	a = m.M
	h = base.F64_mul(base.F64_div(fj, float64(180)), float64(3.141592653589793))
	h9 = m.G0
	N = h9 - eY
	m.G0 = N
	bE = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(bE) <= 1072243195 {
		goto cv
	}
	if 2146435072 <= uint32(bE) {
		goto cw
	}
	ia = Fn27828(m, h, N)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(N)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(N)))
	switch ia&3 - 1 {
	case 0:
		goto cx
	case 1:
		goto cy
	case 2:
		goto cz
	default:
	}
	iI = Fn27829(m, aM, aL, 1)
	a = m.M
	q = iI
f:
	m.G0 = N + 16
	ib = m.G0
	O = ib - 16
	m.G0 = O
	bF = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(bF) <= 1072243195 {
		goto cA
	}
	if 2146435072 <= uint32(bF) {
		r = base.F64_sub(h, h)
		goto g
	}
	ic = Fn27828(m, h, O)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(O)+8))
	aO = *(*float64)(unsafe.Add(a, uint32(O)))
	switch ic&3 - 1 {
	case 0:
		goto cB
	case 1:
		goto cC
	case 2:
		goto cD
	default:
	}
	iN = Fn27827(m, aO, aN)
	a = m.M
	r = iN
g:
	m.G0 = O + 16
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	P = Fn2107(m, aC, aD)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if P == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))) = 1
	if aD == 0 {
		goto o
	}
	if aC == 0 {
		goto o
	}
	eZ = -2
	ie = base.I32_div_s(aC, eZ)
	ig = base.I32_div_s(aD, eZ)
	e0 = 1
	ih = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[6])))
	aE = 0
cE:
	fn = base.F64_convert_i32_s(aE + ig)
	ii = *(*int32)(unsafe.Add(a, uint32(ih+aE<<2)))
	bG = ie
	e1 = aC
	bH = ii
cF:
	fo = base.F64_convert_i32_s(bG)
	bI = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_add(base.F64_add(base.F64_mul(r, fn), base.F64_mul(q, fo)), base.F64_convert_i32_s(h7)), float64(0.5))))
	if bI <= 0 {
		Q = g
		goto k
	}
	if eV-e0 <= bI {
		Q = g
		goto k
	}
	bJ = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_add(base.F64_add(base.F64_sub(base.F64_mul(r, fo), base.F64_mul(q, fn)), base.F64_convert_i32_s(h6)), float64(0.5))))
	if bJ <= 0 {
		Q = g
		goto k
	}
	if eW-e0 <= bJ {
		Q = g
		goto k
	}
	ij = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	e2 = 2
	ik = *(*int32)(unsafe.Add(a, uint32(ij+bI<<(uint(e2)%32))))
	il = *(*int32)(unsafe.Add(a, uint32(ik+bJ<<(uint(e2)%32))))
	Q = il
k:
	*(*int32)(unsafe.Add(a, uint32(bH))) = Q
	e3 = 1
	e4 = e1 - e3
	if e4 != 0 {
		bG = bG + e3
		e1 = e4
		bH = bH + 4
		goto cF
	}
	e5 = aE + 1
	if e5 != aD {
		aE = e5
		goto cE
	}
o:
	m.G0 = j + 80
	if p != 0 {
		l = P
		goto b
	}
	Fn2108(m, f)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	l = P
	goto b
cv:
	if uint32(bE) < 1045430272 {
		q = h
		goto f
	}
	iH = Fn27829(m, h, float64(0), 0)
	a = m.M
	q = iH
	goto f
cw:
	q = base.F64_sub(h, h)
	goto f
cz:
	iL = Fn27827(m, aM, aL)
	a = m.M
	q = base.F64_neg(iL)
	goto f
cy:
	iK = Fn27829(m, aM, aL, 1)
	a = m.M
	q = base.F64_neg(iK)
	goto f
cx:
	iJ = Fn27827(m, aM, aL)
	a = m.M
	q = iJ
	goto f
cA:
	if uint32(bF) < 1044816030 {
		r = float64(1)
		goto g
	}
	iM = Fn27827(m, h, float64(0))
	a = m.M
	r = iM
	goto g
cD:
	iQ = Fn27829(m, aO, aN, 1)
	a = m.M
	r = iQ
	goto g
cC:
	iP = Fn27827(m, aO, aN)
	a = m.M
	r = base.F64_neg(iP)
	goto g
cB:
	iO = Fn27829(m, aO, aN, 1)
	a = m.M
	r = base.F64_neg(iO)
	goto g
aC:
	if uint32(bK) < 1045430272 {
		s = i
		goto d
	}
	iR = Fn27829(m, i, float64(0), 0)
	a = m.M
	s = iR
	goto d
aD:
	s = base.F64_sub(i, i)
	goto d
aG:
	iV = Fn27827(m, aQ, aP)
	a = m.M
	s = base.F64_neg(iV)
	goto d
aF:
	iU = Fn27829(m, aQ, aP, 1)
	a = m.M
	s = base.F64_neg(iU)
	goto d
aE:
	iT = Fn27827(m, aQ, aP)
	a = m.M
	s = iT
	goto d
aH:
	if uint32(bL) < 1044816030 {
		t = float64(1)
		goto e
	}
	iW = Fn27827(m, i, float64(0))
	a = m.M
	t = iW
	goto e
aK:
	i0 = Fn27829(m, aS, aR, 1)
	a = m.M
	t = i0
	goto e
aJ:
	iZ = Fn27827(m, aS, aR)
	a = m.M
	t = base.F64_neg(iZ)
	goto e
aI:
	iY = Fn27829(m, aS, aR, 1)
	a = m.M
	t = base.F64_neg(iY)
	goto e
aN:
	Fn2108(m, f)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto aO
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, bT, f, aT, aU, W, aV, k, aW, aX, l, aY, n, bU, t, aZ int32
	var u, X, v, w, x, Y, Z, a0, o, a1, a2, a3, y, aa, a4, p int32
	var a5, a6, a7, z, ab, a8, q, a9, ba, bb, ac, ad, bc, bd, A, be int32
	var bf, G, H, I, J, bV, K, bW, bg, bX, L, ae, af, N, bY, B int32
	var ag, O, bh, ah, e, ai, bZ, aj, ak, P, Q, R, b0, bi, al, bj int32
	var bk, bl, bm, bn, bo, g, am, C, an, ao, ap, aq, ar, S, b1, as int32
	var bp, b2, at, bq, b3, br, bs, b4, bt, au, bu, bv, h, av, D, aw int32
	var ax, ay, az, aA, T, b5, aB, bw, b6, aC, bx, b7, by, bz, b8, bA int32
	var aD, bB, bC, i, aE, r, aF, E, aG, aH, aI, b9, aJ, bD, ca, aK int32
	var bE, cb, bF, bG, cc, bH, bI, bJ, j, aL, s, aM, F, aN, aO, aP int32
	var cd, aQ, bK, ce, aR, bL, cf, bM, bN, cg, bO, bP, b, aS, ch, d int32
	var ci, c, cj, ck, cl, cm, cn, co, cp, bQ, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, bR, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, bS int32
	var U int64
	V = 0
	bT = m.G0
	f = bT - 1408
	m.G0 = f
	aT = 3
	aU = l4 << (uint(aT) % 32)
	W = -32
	aV = 4
	k = aU&W | aV
	aW = 2
	aX = l3 << (uint(aW) % 32)
	l = aX&W | aW
	aY = l2 << (uint(aT) % 32)
	n = aY&W | aV
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t <= V {
		B = V
		goto a
	}
	aZ = 28
	u = aU | aZ
	X = 1
	v = aX | 30
	w = aY | aZ
	x = l0 + 2064
	Y = 2147483647
	Z = f + 384
	a0 = t
e:
	o = *(*int32)(unsafe.Add(a, uint32(x-2048)))
	if o < n {
		goto f
	}
	if w < o {
		goto g
	}
	if (n+w)>>(uint(X)%32) < o {
		goto h
	}
	a3 = w
i:
	y = 0
	aa = a3
b:
	a4 = (o - aa) << 1
	p = *(*int32)(unsafe.Add(a, uint32(x-1024)))
	if p < l {
		goto j
	}
	if v < p {
		goto k
	}
	if (l+v)>>(uint(X)%32) < p {
		goto l
	}
	a7 = v
m:
	z = y
	ab = a7
c:
	a8 = (p - ab) * 3
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	if q < k {
		goto n
	}
	if u < q {
		goto o
	}
	if (k+u)>>(uint(X)%32) < q {
		goto p
	}
	bb = u
q:
	ac = z
	ad = bb
d:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	bc = q - ad
	bd = a8*a8 + a4*a4 + bc*bc
	if bd < Y {
		goto r
	}
	A = Y
s:
	be = 4
	bf = a0 - 1
	if bf != 0 {
		x = x + be
		Y = A
		Z = Z + be
		a0 = bf
		goto e
	}
	G = 0
	if t != 1 {
		goto t
	}
	af = G
	N = G
u:
	bY = *(*int32)(unsafe.Add(a, uint32(f+384+af<<2)))
	if A < bY {
		B = N
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f+128+N))) = uint8(af)
	B = N + 1
a:
	ag = V
v:
	O = f + 384 + ag
	U = 9223372034707292159
	*(*int64)(unsafe.Add(a, uint32(O))) = U
	*(*int64)(unsafe.Add(a, uint32(O+24))) = U
	*(*int64)(unsafe.Add(a, uint32(O+16))) = U
	*(*int64)(unsafe.Add(a, uint32(O+8))) = U
	bh = ag + 32
	if bh != 512 {
		ag = bh
		goto v
	}
	if 0 < B {
		goto w
	}
x:
	b = f
	aS = 0
y:
	ch = *(*int32)(unsafe.Add(a, uint32(aS+(bU+l2&1073741820<<2))))
	d = ch + l3&-8<<6 + l4&-4<<1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = 1
	cj = ci + c
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	cl = ck + c
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cl)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	cn = cm + c
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	cp = co + c
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cp)
	bQ = 4
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b+bQ))))
	cr = cq + c
	*(*uint16)(unsafe.Add(a, uint32(d - -64))) = uint16(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	ct = cs + c
	*(*uint16)(unsafe.Add(a, uint32(d+66))) = uint16(ct)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	cv = cu + c
	*(*uint16)(unsafe.Add(a, uint32(d+68))) = uint16(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	cx = cw + c
	*(*uint16)(unsafe.Add(a, uint32(d+70))) = uint16(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	cz = cy + c
	*(*uint16)(unsafe.Add(a, uint32(d+128))) = uint16(cz)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	cB = cA + c
	*(*uint16)(unsafe.Add(a, uint32(d+130))) = uint16(cB)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	cD = cC + c
	*(*uint16)(unsafe.Add(a, uint32(d+132))) = uint16(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	cF = cE + c
	*(*uint16)(unsafe.Add(a, uint32(d+134))) = uint16(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	cH = cG + c
	*(*uint16)(unsafe.Add(a, uint32(d+192))) = uint16(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	cJ = cI + c
	*(*uint16)(unsafe.Add(a, uint32(d+194))) = uint16(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	cL = cK + c
	*(*uint16)(unsafe.Add(a, uint32(d+196))) = uint16(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	cN = cM + c
	*(*uint16)(unsafe.Add(a, uint32(d+198))) = uint16(cN)
	bR = 16
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b+bR))))
	cP = cO + c
	*(*uint16)(unsafe.Add(a, uint32(d+256))) = uint16(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	cR = cQ + c
	*(*uint16)(unsafe.Add(a, uint32(d+258))) = uint16(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	cT = cS + c
	*(*uint16)(unsafe.Add(a, uint32(d+260))) = uint16(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b+19))))
	cV = cU + c
	*(*uint16)(unsafe.Add(a, uint32(d+262))) = uint16(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	cX = cW + c
	*(*uint16)(unsafe.Add(a, uint32(d+320))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	cZ = cY + c
	*(*uint16)(unsafe.Add(a, uint32(d+322))) = uint16(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	c1 = c0 + c
	*(*uint16)(unsafe.Add(a, uint32(d+324))) = uint16(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+23))))
	c3 = c2 + c
	*(*uint16)(unsafe.Add(a, uint32(d+326))) = uint16(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	c5 = c4 + c
	*(*uint16)(unsafe.Add(a, uint32(d+384))) = uint16(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+25))))
	c7 = c6 + c
	*(*uint16)(unsafe.Add(a, uint32(d+386))) = uint16(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+26))))
	c9 = c8 + c
	*(*uint16)(unsafe.Add(a, uint32(d+388))) = uint16(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b+27))))
	db = da + c
	*(*uint16)(unsafe.Add(a, uint32(d+390))) = uint16(db)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b+28))))
	dd = dc + c
	*(*uint16)(unsafe.Add(a, uint32(d+448))) = uint16(dd)
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b+29))))
	df = de + c
	*(*uint16)(unsafe.Add(a, uint32(d+450))) = uint16(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b+30))))
	dh = dg + c
	*(*uint16)(unsafe.Add(a, uint32(d+452))) = uint16(dh)
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b+31))))
	dj = di + c
	*(*uint16)(unsafe.Add(a, uint32(d+454))) = uint16(dj)
	bS = aS + bQ
	if bS != bR {
		b = b + 32
		aS = bS
		goto y
	}
	m.G0 = f + 1408
	return
f:
	a1 = (o - n) << 1
	y = a1 * a1
	aa = w
	goto b
g:
	a2 = (o - w) << 1
	y = a2 * a2
	aa = n
	goto b
h:
	a3 = n
	goto i
j:
	a5 = (p - l) * 3
	z = a5*a5 + y
	ab = v
	goto c
k:
	a6 = (p - v) * 3
	z = a6*a6 + y
	ab = l
	goto c
l:
	a7 = l
	goto m
n:
	a9 = q - k
	ac = a9*a9 + z
	ad = u
	goto d
o:
	ba = q - u
	ac = ba*ba + z
	ad = k
	goto d
p:
	bb = k
	goto q
r:
	A = bd
	goto s
t:
	H = f + 384
	I = G
	J = G
z:
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if bV <= A {
		goto A
	}
	K = J
B:
	bW = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if bW <= A {
		goto C
	}
	L = K
D:
	ae = I + 2
	if t&2147483646 != ae {
		H = H + 8
		I = ae
		J = L
		goto z
	}
	if t&1 == 0 {
		B = L
		goto a
	}
	af = ae
	N = L
	goto u
A:
	*(*uint8)(unsafe.Add(a, uint32(f+128+J))) = uint8(I)
	K = J + 1
	goto B
C:
	bg = 1
	bX = I + bg
	*(*uint8)(unsafe.Add(a, uint32(f+128+K))) = uint8(bX)
	L = K + bg
	goto D
w:
	ah = 0
E:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f+128+ah))))
	ai = e << 2
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+2064+ai)))
	aj = k - bZ
	ak = aj << 4
	P = ak + 320
	Q = ak + 192
	R = ak - -64
	b0 = *(*int32)(unsafe.Add(a, uint32(ai+(l0+16))))
	bi = n - b0
	al = bi << 6
	bj = *(*int32)(unsafe.Add(a, uint32(ai+(l0+1040))))
	bk = l - bj
	bl = bk*72 + 144
	bm = bk * 3
	bn = bi << 1
	bo = bm*bm + bn*bn + aj*aj
	am = f + 384
	an = bo
	ap = bl
	ar = 0
	g = am
	C = an
	ao = ap
	aq = ar
F:
	S = aq + f
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if C < b1 {
		goto G
	}
H:
	as = C + R
	bp = g + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if as < b2 {
		goto I
	}
J:
	at = as + Q
	bq = g + 8
	b3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if at < b3 {
		goto K
	}
L:
	br = P + at
	bs = g + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if br < b4 {
		goto M
	}
N:
	bt = g + 16
	au = aq + 4
	if au != 32 {
		am = bt
		an = C + ao
		ap = ao + 288
		ar = au
		g = am
		C = an
		ao = ap
		aq = ar
		goto F
	}
	bu = au + f
	bv = al + 256 + bo
	av = bt
	aw = bv
	ay = 0
	aA = bl
	h = av
	D = aw
	ax = ay
	az = aA
O:
	T = ax + bu
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if D < b5 {
		goto P
	}
Q:
	aB = D + R
	bw = h + 4
	b6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if aB < b6 {
		goto R
	}
S:
	aC = aB + Q
	bx = h + 8
	b7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if aC < b7 {
		goto T
	}
U:
	by = P + aC
	bz = h + 12
	b8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if by < b8 {
		goto V
	}
W:
	bA = h + 16
	aD = ax + 4
	if aD != 32 {
		av = bA
		aw = D + az
		ay = aD
		aA = az + 288
		h = av
		D = aw
		ax = ay
		az = aA
		goto O
	}
	bB = int32(uint32(l3)>>3)*2304 - bj*72
	bC = bv + al + 768
	aE = bA
	aF = aD + bu
	aG = bC
	aI = 288
	i = aE
	r = aF
	E = aG
	aH = aI
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if E < b9 {
		goto Y
	}
Z:
	aJ = E + R
	bD = i + 4
	ca = *(*int32)(unsafe.Add(a, uint32(bD)))
	if aJ < ca {
		goto aa
	}
ab:
	aK = aJ + Q
	bE = i + 8
	cb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if aK < cb {
		goto ac
	}
ad:
	bF = aK + P
	bG = i + 12
	cc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bF < cc {
		goto ae
	}
af:
	bH = r + 4
	bI = i + 16
	bJ = aH + 288
	if bJ != 2592 {
		aE = bI
		aF = bH
		aG = E + (bB + aH)
		aI = bJ
		i = aE
		r = aF
		E = aG
		aH = aI
		goto X
	}
	aL = bI
	aM = bH
	aN = bC + al + 1280
	aP = 288
	j = aL
	s = aM
	F = aN
	aO = aP
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if F < cd {
		goto ah
	}
ai:
	aQ = F + R
	bK = j + 4
	ce = *(*int32)(unsafe.Add(a, uint32(bK)))
	if aQ < ce {
		goto aj
	}
ak:
	aR = aQ + Q
	bL = j + 8
	cf = *(*int32)(unsafe.Add(a, uint32(bL)))
	if aR < cf {
		goto al
	}
am:
	bM = aR + P
	bN = j + 12
	cg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bM < cg {
		goto an
	}
ao:
	bO = aO + 288
	if bO != 2592 {
		aL = j + 16
		aM = s + 4
		aN = F + (bB + aO)
		aP = bO
		j = aL
		s = aM
		F = aN
		aO = aP
		goto ag
	}
	bP = ah + 1
	if bP != B {
		ah = bP
		goto E
	}
	goto x
G:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bp))) = as
	*(*uint8)(unsafe.Add(a, uint32(S+1))) = uint8(e)
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(bq))) = at
	*(*uint8)(unsafe.Add(a, uint32(S+2))) = uint8(e)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(bs))) = br
	*(*uint8)(unsafe.Add(a, uint32(S+3))) = uint8(e)
	goto N
P:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(bw))) = aB
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(e)
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(bx))) = aC
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(e)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(e)
	goto W
Y:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(bD))) = aJ
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(r+2))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(bE))) = aK
	goto ad
ae:
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	goto af
ah:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	goto ai
aj:
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(bK))) = aQ
	goto ak
al:
	*(*uint8)(unsafe.Add(a, uint32(s+2))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(bL))) = aR
	goto am
an:
	*(*uint8)(unsafe.Add(a, uint32(s+3))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM
	goto ao
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, J, aH, aI, aJ, aK, aL, aM, Z, ct, cu, aN, aO, aP, aQ, H int32
	var K, e, f, d, c, b, aR, cv, L, aS, aT, g, cw, aU, n, s int32
	var aV, aW, aX, aY, aZ, cx, a0, aa, a1, a2, a3, a4, t, i, j, a5 int32
	var ab, ac, ad, ae, a6, af, a7, ag, ah, a8, a9, ba, o, k, l, bb int32
	var ai, aj, bc, ak, bd, al, am, be, bf, bg, bh, an, ao, bi, ap, bj int32
	var aq, ar, bk, bl, bm, B, C, D, as, w, h, N, O, cy, cz, bn int32
	var bo, bp, P, cA, Q, R, bq, br, bs, bt, bu, bv, at, cB, cC, bw int32
	var bx, x, cD, au, by, bz, bA, bB, bC, bD, av, cE, cF, bE, bF, S int32
	var bG, cG, cH, aw, bH, cI, ax, bI, bJ, bK, bL, bM, bN, ay, cJ, cK int32
	var bO, bP, T, bQ, cL, cM, az, bR, cN, cO, U, V, bS, bT, bU, bV int32
	var bW, bX, aA, cP, cQ, bY, bZ, u, p, v, b0, cR, aB, b1, b2, b3 int32
	var b4, b5, b6, aC, cS, cT, b7, b8, W, b9, cU, cV, aD, ca, cb, cc int32
	var cd, ce, cf, aE, cW, cX, cg, ch, X, aF, ci, cY, E, y, z, A int32
	var F, G, cZ, cj, ck, cl, cm, cn, co, cp, aG, c0, c1, cq, cr, Y int32
	var cs, c2, c3, q, r int32
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(I-J) < uint32(l1) {
		goto s
	}
	if l1 == 0 {
		F = J
		G = I
		goto t
	}
	aP = J
	aQ = I
u:
	H = l0
	K = l1
	e = aP
	f = aQ
v:
	d = H + 4
	c = K - 1
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(b) <= 1119 {
		goto w
	}
	if uint32(b+-8192) <= 4351 {
		L = b<<1 + 22071008
		goto i
	}
	if uint32(b-19968) <= 20991 {
		L = b<<1 + 22056160
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(b) < uint32(aR) {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(cv) <= uint32(b) {
		goto l
	}
	L = (b-aR)<<1 + 22138080
i:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aS != 0 {
		g = aS
		goto j
	}
l:
	aT = 0
	if b <= 65339 {
		goto x
	}
	switch b - 65504 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	if b != 65340 {
		g = aT
		goto j
	}
	u = 8512
	p = c
	v = d
e:
	b0 = f - e
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cR != 128 {
		goto B
	}
	aD = p + 2
	if uint32(aD) <= uint32(b0) {
		X = e
		aF = f
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cb = 1
	cc = f - ca - 16
	cd = int32(uint32(cc) >> (uint(cb) % 32))
	if uint32(aD) < uint32(cd) {
		goto C
	}
	ce = aD
D:
	cf = ce + cc
	aE = Fn9502(m, ca, cb, cf, 17)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	if aE == 0 {
		q = e
		r = f
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aE
	cg = 16
	ch = aE + cg
	X = ch + (e - cX) - cg
	aF = cf + ch
m:
	ci = 8
	cY = u<<(uint(ci)%32) | int32(uint32(u&65280)>>(uint(ci)%32))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(cY)
	E = v
	y = p
	z = X + 2
	A = aF
h:
	if y != 0 {
		H = E
		K = y
		e = z
		f = A
		goto v
	}
	F = z
	G = A
t:
	if l3 == 0 {
		q = F
		r = G
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cZ == 0 {
		q = F
		r = G
		goto c
	}
	if uint32(G-F) <= 2 {
		goto E
	}
	Y = F
	cs = G
F:
	c2 = 66
	*(*uint8)(unsafe.Add(a, uint32(Y)+2)) = uint8(c2)
	c3 = 10267
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(c3)
	q = Y + 3
	r = cs
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	return
s:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aI = 1
	aJ = I - aH - 16
	aK = int32(uint32(aJ) >> (uint(aI) % 32))
	if uint32(l1) < uint32(aK) {
		goto G
	}
	aL = l1
H:
	aM = aL + aJ
	Z = Fn9502(m, aH, aI, aM, 17)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if Z == 0 {
		q = J
		r = I
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Z
	aN = 16
	aO = Z + aN
	aP = aO + (J - cu) - aN
	aQ = aO + aM
	goto u
G:
	aL = aK
	goto H
b:
	return
I:
	u = 8541
	p = c
	v = d
	goto e
n:
	if 4294925919 < uint32(as-41377) {
		x = as
		goto k
	}
	N = 22138544
	O = 1
J:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if cy == b {
		goto K
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(N+2))))
	if b == cz {
		bo = O
		goto o
	}
	bn = O + 2
	if bn != 95 {
		N = N + 4
		O = bn
		goto J
	}
	bp = 0
L:
	if b != 0 {
		goto M
	}
	P = 0
N:
	if b == 0 {
		x = P
		goto k
	}
	if P != 0 {
		x = P
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3932(m, b, 2742, l2)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(Q-R) {
		E = w
		y = h
		z = R
		A = Q
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	br = 1
	bs = Q - bq - 16
	bt = int32(uint32(bs) >> (uint(br) % 32))
	if uint32(h) < uint32(bt) {
		goto O
	}
	bu = h
P:
	bv = bu + bs
	at = Fn9502(m, bq, br, bv, 17)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if at == 0 {
		q = R
		r = Q
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = at
	bw = 16
	bx = at + bw
	E = w
	y = h
	z = bx + (R - cC) - bw
	A = bx + bv
	goto h
f:
	as = B
	w = D
	h = C
	goto n
Q:
	if 1565 < uint32(b-1042477) {
		B = t
		C = i
		D = j
		goto f
	}
	bh = b - 983040
	an = 0
	ao = 13
R:
	bi = an + ao
	ap = int32(uint32(bi) >> 1)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi&-2)+uint32(_consts[11]))))
	if bh < bj {
		goto S
	}
	if uint32(bh) <= uint32(bj) {
		goto T
	}
	aq = ap + 1
	ar = ao
U:
	if aq <= ar {
		an = aq
		ao = ar
		goto R
	}
	B = t
	C = i
	D = j
	goto f
a:
	bb = b - 65536
	ai = 0
	aj = 507
V:
	bc = ai + aj
	ak = int32(uint32(bc) >> 1)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc&-2)+uint32(_consts[12]))))
	if bb < bd {
		goto W
	}
	if uint32(bb) <= uint32(bd) {
		goto X
	}
	al = ak + 1
	am = aj
Y:
	if al <= am {
		ai = al
		aj = am
		goto V
	}
	B = o
	C = k
	D = l
	goto f
Z:
	if 1724 < uint32(b-126980) {
		goto Q
	}
	o = t
	k = i
	l = j
	goto a
p:
	ad = 0
	ae = 111
aa:
	a6 = ad + ae
	af = int32(uint32(a6) >> 1)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6&-2)+uint32(_consts[13]))))
	if b < a7 {
		goto ab
	}
	if uint32(b) <= uint32(a7) {
		goto ac
	}
	ag = af + 1
	ah = ae
ad:
	if ag <= ah {
		ad = ag
		ae = ah
		goto aa
	}
	B = a5
	C = ab
	D = ac
	goto f
j:
	cw = base.B2i32(b == 35)
	if cw == 0 {
		goto ae
	}
	if c != 0 {
		goto q
	}
	as = g
	w = d
	h = 0
	goto n
w:
	L = b<<1 + 22085152
	goto i
af:
	if b == 65293 {
		goto I
	}
	g = aT
	goto j
x:
	if b == 165 {
		goto ag
	}
	if b != 8741 {
		goto af
	}
	a5 = 8514
	ab = c
	ac = d
	goto p
ag:
	u = 8559
	p = c
	v = d
	goto e
A:
	u = 8780
	p = c
	v = d
	goto e
z:
	u = 8562
	p = c
	v = d
	goto e
y:
	u = 8561
	p = c
	v = d
	goto e
g:
	switch b - 169 {
	case 0:
		u = 30549
		p = i
		v = j
		goto e
	default:
	case 5:
		goto ah
	}
	if 4759 < uint32(b-8194) {
		goto Z
	}
	a5 = t
	ab = i
	ac = j
	goto p
q:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx != 8419 {
		t = g
		i = c
		j = d
		goto g
	}
	if b == 48 {
		goto ai
	}
	a0 = b + 10101
aj:
	if b == 35 {
		goto ak
	}
	aa = a0
al:
	a1 = 65535
	a2 = 94
	a3 = base.I32_div_u_s(aa&a1, a2)
	a4 = 8
	t = a3<<(uint(a4)%32) + (aa-a3*a2+2849)&a1
	i = K - 2
	j = H + a4
	goto g
r:
	if c == 0 {
		t = g
		i = c
		j = d
		goto g
	}
	aU = b - 127464
	if 18 < uint32(aU) {
		t = g
		i = c
		j = d
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if 19 < uint32(n-127463) {
		t = g
		i = c
		j = d
		goto g
	}
	switch aU {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	default:
		t = g
		i = c
		j = d
		goto g
	case 6:
		goto ar
	case 7:
		goto as
	case 8:
		goto at
	case 15:
		goto au
	case 18:
		goto av
	}
ae:
	if c == 0 {
		goto r
	}
	if 10 <= uint32(b-48) {
		goto r
	}
	goto q
d:
	aV = 2
	aW = 8
	aX = *(*int32)(unsafe.Add(a, uint32(s<<(uint(aV)%32))+uint32(_consts[14])))
	aY = 94
	aZ = base.I32_div_u_s(aX, aY)
	t = aX - aZ*aY + aZ<<(uint(aW)%32) + 2849
	i = K - aV
	j = H + aW
	goto g
av:
	if n != 127480 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 9
	goto d
au:
	if n != 127482 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 8
	goto d
at:
	if n != 127479 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 7
	goto d
as:
	if n != 127477 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 6
	goto d
ar:
	if n != 127481 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 5
	goto d
aq:
	if n != 127463 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 4
	goto d
ap:
	if n != 127479 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 3
	goto d
ao:
	if n != 127480 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 2
	goto d
an:
	if n != 127466 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 1
	goto d
am:
	if n != 127475 {
		o = g
		k = c
		l = d
		goto a
	}
	s = 0
	goto d
ai:
	a0 = 10288
	goto aj
ak:
	aa = 9660
	goto al
ah:
	u = 30550
	p = i
	v = j
	goto e
ac:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[15]))))
	a9 = 94
	ba = base.I32_div_u_s(a8, a9)
	B = ba<<8 + (a8-ba*a9+2849)&65535
	C = ab
	D = ac
	goto f
ab:
	ag = ad
	ah = af - 1
	goto ad
X:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[16]))))
	bf = 94
	bg = base.I32_div_u_s(be, bf)
	B = bg<<8 + (be-bg*bf+2849)&65535
	C = k
	D = l
	goto f
W:
	al = ai
	am = ak - 1
	goto Y
T:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[17]))))
	bl = 94
	bm = base.I32_div_u_s(bk, bl)
	B = bm<<8 + (bk-bm*bl+2849)&65535
	C = i
	D = j
	goto f
S:
	aq = an
	ar = ap - 1
	goto U
k:
	if uint32(x) <= 127 {
		goto aw
	}
	if uint32(x-161) <= 62 {
		goto ax
	}
	if uint32(x) <= 32382 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3932(m, b, 2742, l2)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(U-V) {
		E = w
		y = h
		z = V
		A = U
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bT = 1
	bU = U - bS - 16
	bV = int32(uint32(bU) >> (uint(bT) % 32))
	if uint32(h) < uint32(bV) {
		goto az
	}
	bW = h
aA:
	bX = bW + bU
	aA = Fn9502(m, bS, bT, bX, 17)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	if aA == 0 {
		q = V
		r = U
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aA
	bY = 16
	bZ = aA + bY
	E = w
	y = h
	z = bZ + (V - cQ) - bY
	A = bZ + bX
	goto h
o:
	bp = bo + 11553
	goto L
K:
	bo = O - 1
	goto o
M:
	P = bp
	goto N
O:
	bu = bt
	goto P
aw:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cD != 0 {
		goto aB
	}
	aw = e
	bH = f
aC:
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(x)
	E = w
	y = h
	z = aw + 1
	A = bH
	goto h
aB:
	au = h + 4
	if uint32(f-e) < uint32(au) {
		goto aD
	}
	S = e
	bG = f
aE:
	cG = 66
	*(*uint8)(unsafe.Add(a, uint32(S)+2)) = uint8(cG)
	cH = 10267
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	aw = S + 3
	bH = bG
	goto aC
aD:
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bz = 1
	bA = f - by - 16
	bB = int32(uint32(bA) >> (uint(bz) % 32))
	if uint32(au) < uint32(bB) {
		goto aF
	}
	bC = au
aG:
	bD = bC + bA
	av = Fn9502(m, by, bz, bD, 17)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	if av == 0 {
		q = e
		r = f
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = av
	bE = 16
	bF = av + bE
	S = bF + (e - cF) - bE
	bG = bF + bD
	goto aE
aF:
	bC = bB
	goto aG
ax:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cI != 32 {
		goto aH
	}
	az = e
	bR = f
aI:
	cN = x & 127
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(cN)
	E = w
	y = h
	z = az + 1
	A = bR
	goto h
aH:
	ax = h + 4
	if uint32(f-e) < uint32(ax) {
		goto aJ
	}
	T = e
	bQ = f
aK:
	cL = 73
	*(*uint8)(unsafe.Add(a, uint32(T)+2)) = uint8(cL)
	cM = 10267
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 32
	az = T + 3
	bR = bQ
	goto aI
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bJ = 1
	bK = f - bI - 16
	bL = int32(uint32(bK) >> (uint(bJ) % 32))
	if uint32(ax) < uint32(bL) {
		goto aL
	}
	bM = ax
aM:
	bN = bM + bK
	ay = Fn9502(m, bI, bJ, bN, 17)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	if ay == 0 {
		q = e
		r = f
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ay
	bO = 16
	bP = ay + bO
	T = bP + (e - cK) - bO
	bQ = bP + bN
	goto aK
aL:
	bM = bL
	goto aM
ay:
	u = x
	p = h
	v = w
	goto e
az:
	bW = bV
	goto aA
B:
	aB = p + 5
	if uint32(b0) < uint32(aB) {
		goto aN
	}
	W = e
	b9 = f
aO:
	cU = 66
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(cU)
	cV = 9243
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 128
	X = W + 3
	aF = b9
	goto m
aN:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b2 = 1
	b3 = f - b1 - 16
	b4 = int32(uint32(b3) >> (uint(b2) % 32))
	if uint32(aB) < uint32(b4) {
		goto aP
	}
	b5 = aB
aQ:
	b6 = b5 + b3
	aC = Fn9502(m, b1, b2, b6, 17)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	if aC == 0 {
		q = e
		r = f
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aC
	b7 = 16
	b8 = aC + b7
	W = b8 + (e - cT) - b7
	b9 = b6 + b8
	goto aO
aP:
	b5 = b4
	goto aQ
C:
	ce = cd
	goto D
E:
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ck = 1
	cl = 3
	cm = G - cj - 16
	cn = int32(uint32(cm) >> (uint(ck) % 32))
	if uint32(cn) <= uint32(cl) {
		goto aR
	}
	co = cn
aS:
	cp = co + cm
	aG = Fn9502(m, cj, ck, cp, 17)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	if aG == 0 {
		q = F
		r = G
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aG
	cq = 16
	cr = aG + cq
	Y = cr + (F - c1) - cq
	cs = cr + cp
	goto F
aR:
	co = cl
	goto aS
}
func Fn4266(m *base.Module, l0 int32) {
	a := m.M
	var bG, b, bH, bI, bJ, bK, c, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, L, bX, g, N, bY, bZ, b0, b1, O, b2, b3, b4, b5 int32
	var P, b6, b7, b8, Q, R, S, T, U, e, b9, V, ca, cb, W, X int32
	var cc, cd, ce, cf, B, I, cg, ch, Y, J, ci, h, Z, cj, ck, cl int32
	var aa, ab, cm, cn, co, ac, ad, ae, af, ag, i, cp, d, ah, cq, cr int32
	var ai, cs, ct, aj, cu, v, ak, cv, al, am, an, cw, cx, ao, cy, cz int32
	var ap, aq, ar, as, f, cA, at, cB, cC, au, av, cD, cE, cF, cG, w int32
	var cH, cI, cJ, aw, K, ax, cK, j, ay, cL, cM, cN, az, aA, cO, cP int32
	var cQ, aB, aC, aD, cR, x, aE, cS, aF, aG, cT, cU, C, cV, cW, aH int32
	var cX, cY, aI, aJ, aK, aL, aM, aN, cZ, y, aO, c0, aP, aQ, c1, c2 int32
	var k, aR, c3, c4, c5, c6, aS, c7, c8, aT, aU, aV, aW, aX, c9, z int32
	var aY, da, aZ, D, db, dc, dd, de, a0, a1, df, dg, a2, a3, E, l int32
	var dh, a4, di, dj, a5, n, dk, a6, a7, dl, dm, dn, a8, a9, do, dp int32
	var ba, bb, bc, dq, A, bd, dr, o, be, bf, ds, dt, bg, du, dv, bh int32
	var dw, dx, bi, dy, dz, bj, bk, F, p, dA, bl, dB, dC, bm, q, dD int32
	var bn, bo, dE, dF, dG, bp, bq, dH, dI, br, G, r, dJ, bs, dK, dL int32
	var bt, s, dM, bu, bv, dN, dO, dP, bw, bx, dQ, dR, by, H, t, dS int32
	var bz, dT, dU, bA, u, dV, bB, bC, dW, dX, dY, bD, bE, dZ, d0, bF int32
	var d1, d2, d3, d4 int64
	_ = bH
	bG = m.G0
	b = bG - 32
	m.G0 = b
	bH = 25641172
	bI = *(*int32)(unsafe.Add(a, _consts[18]))
	bJ = m.T0[l0].(func(*base.Module, int32) int32)(m, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = bJ
	c = -1024
z:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	bM = m.T0[l0].(func(*base.Module, int32) int32)(m, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = bM
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	bP = m.T0[l0].(func(*base.Module, int32) int32)(m, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = bP
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	bS = m.T0[l0].(func(*base.Module, int32) int32)(m, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = bS
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	bV = m.T0[l0].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = bV
	L = c + 16
	if L != 0 {
		c = L
		goto z
	}
	bX = *(*int32)(unsafe.Add(a, _consts[23]))
	g = 8
	N = bX
A:
	bY = *(*int32)(unsafe.Add(a, uint32(g+N-8)))
	bZ = m.T0[l0].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[23]))
	O = b1 + g
	*(*int32)(unsafe.Add(a, uint32(O-8))) = bZ
	b2 = *(*int32)(unsafe.Add(a, uint32(O-4)))
	b3 = m.T0[l0].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[23]))
	P = b5 + g
	*(*int32)(unsafe.Add(a, uint32(P-4))) = b3
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	b7 = m.T0[l0].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(Q+g))) = b7
	R = g + 12
	if R != 392 {
		g = R
		N = Q
		goto A
	}
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if T != 0 {
		goto B
	}
C:
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if af != 0 {
		goto D
	}
E:
	aM = *(*int32)(unsafe.Add(a, _consts[26]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if aN != 0 {
		goto F
	}
G:
	aW = *(*int32)(unsafe.Add(a, _consts[27]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if aX != 0 {
		goto H
	}
I:
	E = *(*int32)(unsafe.Add(a, _consts[28]))
	if E == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	if E&1 != 0 {
		goto J
	}
	a5 = l
K:
	if E&536870911 == 1 {
		goto d
	}
	n = a5
L:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if dk == 0 {
		goto e
	}
	a6 = n + 20
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 0 {
		goto e
	}
	dl = m.T0[l0].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dl
e:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(n+32))))
	if dn == 0 {
		goto f
	}
	a8 = n + 44
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == 0 {
		goto f
	}
	do = m.T0[l0].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = do
f:
	ba = n + 48
	if ba != l+E*24 {
		n = ba
		goto L
	}
d:
	bb = *(*int32)(unsafe.Add(a, _consts[30]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if bc != 0 {
		goto M
	}
N:
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	if F == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	if F&1 != 0 {
		goto O
	}
	bm = p
P:
	if F&536870911 == 1 {
		goto g
	}
	q = bm
Q:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if dD == 0 {
		goto h
	}
	bn = q + 20
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo == 0 {
		goto h
	}
	dE = m.T0[l0].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dE
h:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(q+32))))
	if dG == 0 {
		goto i
	}
	bp = q + 44
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if bq == 0 {
		goto i
	}
	dH = m.T0[l0].(func(*base.Module, int32) int32)(m, bq)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dH
i:
	br = q + 48
	if br != p+F*24 {
		q = br
		goto Q
	}
g:
	G = *(*int32)(unsafe.Add(a, _consts[33]))
	if G == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[34]))
	if G&1 != 0 {
		goto R
	}
	bt = r
S:
	if G&536870911 == 1 {
		goto j
	}
	s = bt
T:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if dM == 0 {
		goto k
	}
	bu = s + 20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto k
	}
	dN = m.T0[l0].(func(*base.Module, int32) int32)(m, bv)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dN
k:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(s+32))))
	if dP == 0 {
		goto l
	}
	bw = s + 44
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx == 0 {
		goto l
	}
	dQ = m.T0[l0].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dQ
l:
	by = s + 48
	if by != r+G*24 {
		s = by
		goto T
	}
j:
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	if H == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, _consts[36]))
	if H&1 != 0 {
		goto U
	}
	bA = t
V:
	if H&536870911 == 1 {
		goto m
	}
	u = bA
W:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if dV == 0 {
		goto n
	}
	bB = u + 20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 0 {
		goto n
	}
	dW = m.T0[l0].(func(*base.Module, int32) int32)(m, bC)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dW
n:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(u+32))))
	if dY == 0 {
		goto o
	}
	bD = u + 44
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE == 0 {
		goto o
	}
	dZ = m.T0[l0].(func(*base.Module, int32) int32)(m, bE)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dZ
o:
	bF = u + 48
	if bF != t+H*24 {
		u = bF
		goto W
	}
m:
	m.G0 = b + 32
	return
a:
	return
B:
	U = *(*int32)(unsafe.Add(a, uint32(S)+16))
	e = U
X:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if b9 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if V != 0 {
		goto Y
	}
Z:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X != 0 {
		goto aa
	}
	B = W
ab:
	I = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if I == 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if ch&64 != 0 {
		goto ac
	}
	Y = 1
ad:
	J = cg + Y
	if J == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(I-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d1
	Fn4272(m, l0, b+24)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if J == 1 {
		goto b
	}
	h = I
	Z = J - 1
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	ck = m.T0[l0].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	aa = h + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		goto af
	}
ag:
	d2 = *(*int64)(unsafe.Add(a, uint32(h+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	Fn4272(m, l0, b+16)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ac = Z - 1
	if ac != 0 {
		h = h + 20
		Z = ac
		goto ae
	}
b:
	ad = e + 24
	if ad != U+T*24 {
		e = ad
		goto X
	}
	goto C
Y:
	ca = m.T0[l0].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ca
	goto Z
aa:
	cc = m.T0[l0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = cc
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	B = cf
	goto ab
ac:
	Y = 2
	goto ad
af:
	cm = m.T0[l0].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	goto ag
D:
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	i = ag
ah:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if cp == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ah != 0 {
		goto ai
	}
aj:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai != 0 {
		goto ak
	}
al:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aj != 0 {
		goto am
	}
an:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if ar != 0 {
		goto ao
	}
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if aD == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+148))
	x = cR
	aE = aD * 24
aq:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if cS == 0 {
		goto q
	}
	aF = x + 20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 0 {
		goto ar
	}
as:
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if cV != 6 {
		goto q
	}
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	aH = m.T0[l0].(func(*base.Module, int32) int32)(m, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	cY = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if cY&64 != 0 {
		goto at
	}
	aI = 262
au:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aI
q:
	aJ = 24
	aK = aE - aJ
	if aK != 0 {
		x = x + aJ
		aE = aK
		goto aq
	}
p:
	aL = i + 24
	if aL != ag+af*24 {
		i = aL
		goto ah
	}
	goto E
ai:
	cq = m.T0[l0].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cq
	goto aj
ak:
	cs = m.T0[l0].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cs
	goto al
am:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+104))
	v = cu
	ak = aj * 24
av:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if cv == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	am = v + 20
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto aw
	}
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if ao == 0 {
		goto r
	}
	cy = m.T0[l0].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cy
r:
	ap = 24
	aq = ak - ap
	if aq != 0 {
		v = v + ap
		ak = aq
		goto av
	}
	goto an
aw:
	cw = m.T0[l0].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cw
	goto ax
ao:
	as = *(*int32)(unsafe.Add(a, uint32(d)+60))
	f = as
ay:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if cA == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if at != 0 {
		goto az
	}
aA:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if av != 0 {
		goto aB
	}
	w = au
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cH != d {
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if cJ&64 != 0 {
		goto aD
	}
	aw = 1
aE:
	K = cI + aw
	if K == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+28))
	d3 = *(*int64)(unsafe.Add(a, uint32(ax-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d3
	Fn4272(m, l0, b+8)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if K == 1 {
		goto c
	}
	j = ax
	ay = K - 1
aF:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = m.T0[l0].(func(*base.Module, int32) int32)(m, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	az = j + 12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto aG
	}
aH:
	d4 = *(*int64)(unsafe.Add(a, uint32(j+4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = d4
	Fn4272(m, l0, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aB = ay - 1
	if aB != 0 {
		j = j + 20
		ay = aB
		goto aF
	}
c:
	aC = f + 24
	if aC != as+ar*24 {
		f = aC
		goto ay
	}
	goto ap
az:
	cB = m.T0[l0].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cB
	goto aA
aB:
	cD = m.T0[l0].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = cD
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	w = cG
	goto aC
aD:
	aw = 2
	goto aE
aG:
	cO = m.T0[l0].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cO
	goto aH
ar:
	cT = m.T0[l0].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT
	goto as
at:
	aI = 6
	goto au
F:
	cZ = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	y = cZ
	aO = aN * 24
aI:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if c0 == 0 {
		goto s
	}
	aP = y + 20
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ != 0 {
		goto aJ
	}
aK:
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aR != 0 {
		goto aL
	}
aM:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c5 != 6 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = m.T0[l0].(func(*base.Module, int32) int32)(m, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	c8 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if c8&64 != 0 {
		goto aN
	}
	aT = 262
aO:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aT
s:
	aU = 24
	aV = aO - aU
	if aV != 0 {
		y = y + aU
		aO = aV
		goto aI
	}
	goto G
aJ:
	c1 = m.T0[l0].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c1
	goto aK
aL:
	c3 = m.T0[l0].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c3
	goto aM
aN:
	aT = 6
	goto aO
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	z = c9
	aY = aX * 24
aP:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if da == 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	D = *(*int32)(unsafe.Add(a, uint32(aZ)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if db&64 == 0 {
		goto aQ
	}
aR:
	dd = m.T0[l0].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dd
	a0 = z + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 0 {
		goto t
	}
	df = m.T0[l0].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = df
t:
	a2 = 24
	a3 = aY - a2
	if a3 != 0 {
		z = z + a2
		aY = a3
		goto aP
	}
	goto I
aQ:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dc + 1
	goto aR
J:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if dh == 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if a4 == 0 {
		goto u
	}
	di = m.T0[l0].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = di
u:
	a5 = l + 24
	goto K
M:
	dq = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	A = dq
	bd = bc * 24
aS:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	if dr == 0 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	be = A + 20
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf != 0 {
		goto aT
	}
aU:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if bg != 0 {
		goto aV
	}
aW:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bh != 0 {
		goto aX
	}
aY:
	bi = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bi == 0 {
		goto v
	}
	dy = m.T0[l0].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = dy
v:
	bj = 24
	bk = bd - bj
	if bk != 0 {
		A = A + bj
		bd = bk
		goto aS
	}
	goto N
aT:
	ds = m.T0[l0].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ds
	goto aU
aV:
	du = m.T0[l0].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	goto aW
aX:
	dw = m.T0[l0].(func(*base.Module, int32) int32)(m, bh)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dw
	goto aY
O:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if dA == 0 {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bl == 0 {
		goto w
	}
	dB = m.T0[l0].(func(*base.Module, int32) int32)(m, bl)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dB
w:
	bm = p + 24
	goto P
R:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if dJ == 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bs == 0 {
		goto x
	}
	dK = m.T0[l0].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = dK
x:
	bt = r + 24
	goto S
U:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if dS == 0 {
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bz == 0 {
		goto y
	}
	dT = m.T0[l0].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = dT
y:
	bA = t + 24
	goto V
}
func Fn7655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, bj, b, an, bk, K, bl, bm, ao, ap, bn, L, A, aq, N, bo int32
	var ar, as, bp, at, B, bq, br, au, O, bs, bt, av, bu, bv, P, Q int32
	var R, S, T, U, V, bw, W, bx, by, bz, c, bA, bB, bC, bD, bE int32
	var bF, aw, C, ax, bG, bH, bI, bJ, ay, az, g, bK, t, X, bL, D int32
	var bM, bN, bO, aA, bP, Y, bQ, bR, bS, E, f, aB, d, u, l, bT int32
	var bU, bV, bW, F, bX, bY, bZ, aC, aD, b0, aE, b1, aF, i, v, G int32
	var Z, aG, aa, b2, b3, aH, j, H, b4, b5, b6, ab, aI, e, n, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, aJ, cf, aK, aL, cg, aM, ch, aN, aO int32
	var ac, ci, cj, ck, cl, aP, cm, aQ, cn, o, ad, co, cp, ae, aR, cq int32
	var aS, aT, cr, cs, aU, ct, p, aV, cu, cv, w, af, cw, cx, cy, cz int32
	var cA, k, aW, cB, cC, cD, cE, cF, cG, aX, I, cH, cI, q, cJ, cK int32
	var cL, ag, aY, aZ, a0, a1, ah, a2, x, cM, cN, cO, cP, cQ, ai, a3 int32
	var a4, aj, a5, a6, a7, cR, a8, cS, r, ak, cT, cU, al, a9, cV, ba int32
	var cW, cX, bb, cY, cZ, bc, bd, be, c0, bf, c1, J, c2, c3, c4, bg int32
	var c5, bh, y, c6, c7, z, c8, c9, s, da, bi, db, dc, am, dd, de int32
	var df int32
	var dg, dh, di, dj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bN, bR, bT, bY, b2, b5, b9, cc, ck, co, cy, cD, cJ, cO, cT
	_, _ = c2, dd
	h = 0
	bj = m.G0
	b = bj - 192
	m.G0 = b
	dg = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+181)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = di
	dj = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	base.MemoryFill(m, b+8, h, int32(144))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an&-2 != 2 {
		goto u
	}
	K = l0 + 48
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bl == 6 {
		goto v
	}
	ao = 1
	ap = Fn9542(m, K, ao)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ap != 0 {
		L = ap
		goto j
	}
	P = K
	Q = 4
	R = ao
k:
	S = P
	T = Q
	U = R
	V = 9
l:
	Fn9525(m, V, U, 0, T, S)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
h:
	W = au + 16
	bx = Fn8907(m, W)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto w
	}
	if 4294966241 <= uint32(N) {
		goto x
	}
	c = Fn27895(m, W, 8990680)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if c == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bC <= 1 {
		goto z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Y = Fn27892(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if Y == -1 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(Y)
	bR = Fn8985(m, b+191, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	E = 0
	if bP != 0 {
		l = E
		goto e
	}
	f = E
	aB = Y
	d = E
	u = E
B:
	if aB == 255 {
		goto C
	}
	l = f
e:
	bT = Fn27885(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if l != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	Fn9524(m, 2, 3)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		S = h
		T = h
		U = h
		V = 1
		goto l
	}
a:
	return
j:
	A = l0 - -64
	aq = 16
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bo != 6 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if at != 0 {
		B = at
		goto m
	}
	au = 0
G:
	if an == 2 {
		goto h
	}
	O = l0 + 80
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bs == 4 {
		goto H
	}
	av = 3
	bu = Fn9548(m, O, b+156, av)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto h
	}
	P = O
	Q = 0
	R = av
	goto k
v:
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bm
	goto j
m:
	bq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	br = Fn27955(m, B+16)
	a = m.M
	if bq == br {
		au = B
		goto G
	}
	S = A
	T = aq
	U = 2
	V = 9
	goto l
F:
	ar = 2
	as = Fn9542(m, A, ar)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if as == 0 {
		P = A
		Q = aq
		R = ar
		goto k
	}
	B = as
	goto m
H:
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	Fn9533(m, 1, 8843647, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	Fn8924(m, 0, 2, 8566672, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	F = Fn27892(m, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if F == -1 {
		goto c
	}
	if 0 < bW {
		goto I
	}
J:
	if u == 0 {
		goto K
	}
	if uint32(d) <= uint32(u) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(F)
	aC = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = aC
L:
	if F != 216 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aE = Fn27892(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aE == -1 {
		goto d
	}
	aF = b0
	i = aD
	v = N
	G = aE
	Z = h
M:
	aG = 0
	aa = base.B2i32(aF <= aG)
	if aa == aG {
		goto N
	}
O:
	if i != 0 {
		goto P
	}
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if G != 255 {
		goto R
	}
	aI = aH
S:
	e = aI
i:
	n = Fn27892(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if n != 255 {
		goto T
	}
	cb = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(cb)
	if aa == 0 {
		goto U
	}
V:
	if i == 0 {
		goto i
	}
	if uint32(d) <= uint32(e) {
		goto i
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+191)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ce)
	e = e + 1
	goto i
z:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bD < 0 {
		goto W
	}
	bF = Fn27882(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bF == 0 {
		C = aw
		goto n
	}
	Fn27883(m, c)
	a = m.M
	C = aw
n:
	if C < 0 {
		goto X
	}
	ax = C
Y:
	bG = Fn12035(m, ax, b+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto Z
	}
	ay = N + 1054
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = Fn9488(m, 1, ay, az&-8+24)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	t = ay + az
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	X = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	if t != 0 {
		goto aa
	}
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	D = Fn27892(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if D == -1 {
		l = g
		goto e
	}
	if 0 < bL {
		goto ac
	}
ad:
	if t == 0 {
		l = g
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(D)
	aA = g + 17
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	f = g
	aB = D
	d = X + t
	u = aA
	goto B
W:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	C = bE
	goto n
X:
	*(*int32)(unsafe.Add(a, _consts[41])) = 8
	ax = -1
	goto Y
Z:
	bI = Fn27885(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aa:
	base.MemoryFill(m, X, int32(0), t)
	goto ab
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(D)
	bN = Fn8985(m, b+191, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto ad
A:
	l = 0
	goto e
D:
	Fn9438(m, l)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto E
c:
	dd = Fn27885(m, c)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if f != 0 {
		goto ae
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(F)
	bY = Fn8985(m, b+191, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto J
K:
	aD = 0
	goto L
d:
	c2 = Fn27885(m, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c4 <= 1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	goto d
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(G)
	b2 = Fn8985(m, b+191, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto O
P:
	if uint32(d) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(G)
	goto Q
f:
	goto ag
R:
	j = aH
ah:
	H = Fn27892(m, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if H == -1 {
		J = j
		goto f
	}
	if aa == 0 {
		goto ai
	}
aj:
	if i != 0 {
		goto ak
	}
	ab = j
al:
	if H != 255 {
		j = ab
		goto ah
	}
	aI = ab
	goto S
ai:
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(H)
	b5 = Fn8985(m, b+191, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aj
ak:
	if uint32(d) <= uint32(j) {
		J = j
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H)
	ab = j + 1
	goto al
p:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bf = Fn27892(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if bf != -1 {
		aF = c0
		i = bc
		v = bd
		G = bf
		Z = be
		goto M
	}
	goto d
am:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cX != 0 {
		goto an
	}
	bb = 0
ao:
	Fn7656(m, c, cW, bb, d)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bc = cZ
	bd = v
	be = Z
	goto p
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a8 = Fn27892(m, c)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if a8 == -1 {
		goto d
	}
	r = a7
	ak = a8
aq:
	if base.B2i32(cR <= 0) == 0 {
		goto ar
	}
as:
	if a7 != 0 {
		goto at
	}
	al = r
au:
	a9 = Fn27892(m, c)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if a9 != -1 {
		r = al
		ak = a9
		goto aq
	}
	ba = al
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ba
	goto d
aw:
	if Z == 0 {
		goto ax
	}
	a5 = aK
	a6 = v
ay:
	bc = a5
	bd = a6
	be = 1
	goto p
q:
	aL = Fn27892(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aL == -1 {
		goto g
	}
	aM = Fn27892(m, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aM == -1 {
		goto g
	}
	aN = aL << 8 & 65280
	aO = aM & 255
	if aN|aO == 2 {
		goto g
	}
	ac = aN + aO - 3
az:
	ci = Fn27892(m, c)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == -1 {
		goto g
	}
	if ac != 0 {
		ac = ac - 1
		goto az
	}
g:
	ck = Fn27892(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aQ = Fn27892(m, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aQ == -1 {
		goto d
	}
	o = aP
	ad = aQ
aA:
	if base.B2i32(cm <= 0) == 0 {
		goto aB
	}
aC:
	if aP != 0 {
		goto aD
	}
	ae = o
aE:
	aR = Fn27892(m, c)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aR != -1 {
		o = ae
		ad = aR
		goto aA
	}
	aS = ae
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	goto d
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	goto q
r:
	switch n - 218 {
	case 0:
		goto ap
	default:
		goto am
	case 6, 7:
		goto aw
	case 19:
		goto q
	}
aH:
	if uint32(d) <= uint32(e) {
		goto c
	}
	aJ = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+191)))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cf)
	aK = aJ
	goto r
T:
	if n == -1 {
		J = e
		goto f
	}
	if n == 217 {
		J = e
		goto f
	}
	if n == 237 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(n)
	if 0 < b8 {
		goto aI
	}
aJ:
	if e != 0 {
		goto aH
	}
	aK = 0
	goto r
aI:
	b9 = Fn8985(m, b+191, 1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto aJ
U:
	cc = Fn8985(m, b+191, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto V
aB:
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(ad)
	co = Fn8985(m, b+191, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto aC
aD:
	if uint32(d) <= uint32(o) {
		aS = o
		goto aF
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ad)
	ae = o + 1
	goto aE
ax:
	aT = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cs != 0 {
		goto aK
	}
	aU = aT
aL:
	Fn7656(m, c, cr, aU, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	p = v&1 + v
	aV = p + 28
	*(*uint8)(unsafe.Add(a, uint32(b)+163)) = uint8(aV)
	cu = int32(uint32(aV) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = cv
	af = aT
aM:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b+160+af))))
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(cx)
	if 0 < cw {
		goto aN
	}
aO:
	if w != 0 {
		goto aP
	}
	k = 0
aQ:
	aW = af + 1
	if aW != 28 {
		w = k
		af = aW
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cC = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(cC)
	if 0 < cB {
		goto aR
	}
aS:
	if k != 0 {
		goto aT
	}
	I = 0
aU:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cI = m.G0
	q = cI - 16
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(p)
	if 0 < cH {
		goto aV
	}
aW:
	if I == 0 {
		goto aX
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(d) <= uint32(ag) {
		a0 = -1
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aY)
	aZ = aY
aZ:
	a0 = aZ & 255
aY:
	m.G0 = q + 16
	if a0 < 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p != 0 {
		goto a0
	}
	aj = a1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	a5 = aj
	a6 = p
	goto ay
aK:
	aU = b + 152
	goto aL
aN:
	cy = Fn8985(m, b+191, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto aO
aP:
	if uint32(d) <= uint32(w) {
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+191)))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cA)
	k = w + 1
	goto aQ
aR:
	cD = Fn8985(m, b+191, 1)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aS
aT:
	if uint32(d) <= uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+191)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cG != 0 {
		goto a2
	}
	aX = 0
a3:
	I = aX
	goto aU
a2:
	aX = b + 152
	goto a3
aV:
	cJ = Fn8985(m, q+15, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aW
aX:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	aZ = cL
	goto aZ
a0:
	ah = L + 16
	a2 = p
	x = a1
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(cN)
	if 0 < cM {
		goto a5
	}
a6:
	if x != 0 {
		goto a7
	}
	ai = 0
a8:
	a3 = 1
	a4 = a2 - a3
	if a4 != 0 {
		ah = ah + a3
		a2 = a4
		x = ai
		goto a4
	}
	aj = ai
	goto a1
a5:
	cO = Fn8985(m, b+191, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto a6
a7:
	if uint32(d) <= uint32(x) {
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+191)))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cQ)
	ai = x + 1
	goto a8
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+191)) = uint8(ak)
	cT = Fn8985(m, b+191, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto as
at:
	if uint32(d) <= uint32(r) {
		ba = r
		goto av
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ak)
	al = r + 1
	goto au
an:
	bb = b + 152
	goto ao
af:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(c5)
	bh = f + 16
	y = bg - bh
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c6&64 != 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c7 != 1 {
		goto s
	}
	z = Fn9490(m, f, 1, y, 24)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c9 & -513
	am = z
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto b
s:
	s = Fn9485(m, y&-8+24)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	bi = y + 1
	if bi != 0 {
		goto a9
	}
ba:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if db&64 != 0 {
		am = s
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dc - 1
	am = s
	goto t
a9:
	base.MemoryCopy(m, s+16, bh, bi)
	goto ba
ae:
	Fn9438(m, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn7893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, bV, b, au, bW, bX, bY, bZ, av, b0, b1, g, aw, P, ax, b2 int32
	var b3, Q, ay, az, aA, aB, aC, aD, aE, b4, b5, c, R, aF, b6, aG int32
	var b7, d, F, aH, aI, b8, b9, ca, cb, ab, cc, cd, aJ, aK, ce, ac int32
	var cf, cg, aL, ch, ci, cj, aM, ck, cl, cm, aN, cn, co, cp, aO, cq int32
	var cr, cs, aP, ct, t, aQ, G, cu, aR, aS, ad, cv, aT, aU, aV, aW int32
	var aX, aY, n, o, S, H, cw, cx, I, ae, cy, p, aZ, cz, a0, cA int32
	var a1, a2, a3, a4, cB, a5, a6, w, x, a7, a8, af, ag, ah, cC, cD int32
	var a9, ba, cE, bb, h, i, bc, q, T, cF, cG, cH, J, bd, be, bf int32
	var cI, e, cJ, u, cK, cL, bg, cM, cN, cO, bh, cP, bi, bj, bk, bl int32
	var cQ, cR, cS, U, V, cT, cU, bm, bn, bo, cV, j, k, bp, y, K int32
	var z, bq, A, r, cW, L, cX, cY, br, cZ, c0, bs, bt, c1, bu, ai int32
	var B, c2, W, c3, c4, bv, c5, C, aj, X, ak, bw, al, c6, am, c7 int32
	var c8, bx, c9, Y, by, bz, bA, an, ao, da, db, dc, bB, dd, bC, bD int32
	var bE, de, N, Z, df, dg, bF, dh, bG, l, v, bH, ap, bI, aq, aa int32
	var di, dj, dk, bJ, dl, bK, bL, bM, dm, f, s, dn, do, dp, O, dq int32
	var dr, D, ds, bN, bO, bP, bQ, dt, du, ar, as, dv, bR, dw, dx, at int32
	var dy, dz, bS, dA, dB, dC, dD, bT, dE, bU, dF, dG int32
	_, _, _, _, _ = cN, cR, c7, db, dj
	E = 0
	bV = m.G0
	b = bV - 320
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if au == E {
		goto t
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bY&64 == 0 {
		goto u
	}
v:
	if au == 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 0
	aQ = 4
	G = Fn9493(m, int32(uint32(t+aQ)>>2), aQ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aR = 0
	base.MemoryFill(m, b, aR, int32(256))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if aS == aR {
		bS = l2
		goto k
	}
	ad = l1 + 16
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aT = aS
	aU = 131072
	aV = E
	aW = E
	aX = cv
x:
	aY = 0
	n = aU
	o = aV
	S = 1 - aT
	H = aX
y:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cw&4 != 0 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = cx
	ae = H + 24
A:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if cy == 0 {
		w = n
		x = o
		goto f
	}
	if I == 0 {
		goto B
	}
	p = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if p == 0 {
		goto C
	}
	if uint32(t) < uint32(p) {
		w = n
		x = o
		goto f
	}
	a0 = G + p&-4
	cA = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 1
	a2 = 3
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(cA) | int64(a1<<(uint(p&a2)%32)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	a4 = b + a3&252
	cB = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = int32(int64(cB) | int64(a1<<(uint(a3&a2)%32)))
	if uint32(p) < uint32(n) {
		goto D
	}
	a5 = n
E:
	if uint32(o) < uint32(p) {
		goto F
	}
	a6 = o
G:
	w = a5
	x = a6
f:
	a7 = 1
	a8 = S + a7
	if a8 != a7 {
		aY = I
		n = w
		o = x
		S = a8
		H = ae
		goto y
	}
	if aW&1 == 0 {
		y = w
		K = x
		z = l2
		goto l
	}
	af = w
	ag = x
H:
	ah = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Fn11252(m, b+276, cC, ah, ah)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a9 = b + 276
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if ba == 0 {
		y = af
		K = ag
		z = a9
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bb = 0
	h = af
	i = ag
	bc = ba
	q = cE
	T = ah
I:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cF&4 != 0 {
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	J = cG
	bd = cH
	be = T
	bf = q + 24
K:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cI == 0 {
		j = h
		k = i
		goto d
	}
	if J == 0 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if uint32(t) < uint32(cM) {
		j = h
		k = i
		goto d
	}
	cN = Fn11283(m, b+276, J, q)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	j = h
	k = i
d:
	bp = bc - 1
	if bp != 0 {
		bb = J
		h = j
		i = k
		bc = bp
		q = bf
		T = be
		goto I
	}
	y = j
	K = k
	z = a9
l:
	if uint32(K) < uint32(y) {
		bS = z
		goto k
	}
	bq = 0
	A = bq
	r = bq
M:
	cW = *(*int32)(unsafe.Add(a, _consts[42]))
	if cW != 0 {
		goto N
	}
	bs = r + ad
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	c1 = *(*int32)(unsafe.Add(a, uint32(b+bt&252)))
	if int32(uint32(c1)>>(uint(bt&3)%32))&1 == 0 {
		l = A
		v = r
		goto e
	}
	bu = t - r
	if uint32(K) < uint32(bu) {
		goto O
	}
	ai = bu
P:
	if uint32(ai) < uint32(y) {
		l = A
		v = r
		goto e
	}
	B = ai
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(G+B&-4)))
	if int32(uint32(c2)>>(uint(B&3)%32))&1 == 0 {
		goto m
	}
	W = Fn11250(m, z, bs, B)
	a = m.M
	if W == 0 {
		goto m
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if c3 == 6 {
		goto R
	}
	bv = Fn11646(m, W)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	C = bv
	aj = bv
S:
	X = r - A
	ak = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ak != 0 {
		goto T
	}
	am = X
U:
	c7 = Fn11736(m, b+264, am, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	c9 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Y = am
	by = bx
	bz = c9
V:
	if X != 0 {
		goto W
	}
X:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = Y
	an = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ao = an + Y
	da = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(da) <= uint32(ao) {
		goto Y
	}
	bC = Y
	bD = bA
Z:
	if an != 0 {
		goto aa
	}
ab:
	de = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(de)+12)) = ao
	N = B + r
	Z = N - 1
	if C == 0 {
		l = N
		v = Z
		goto e
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if df&64 != 0 {
		l = N
		v = Z
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)))
	bF = dg - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
	if bF != 0 {
		l = N
		v = Z
		goto e
	}
	Fn9438(m, C)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	l = N
	v = Z
e:
	bH = v + 1
	if uint32(bH) <= uint32(t-y) {
		A = l
		r = bH
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ap != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dw&64 != 0 {
		at = 6
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dx + 1
	at = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	if z != b+276 {
		goto g
	}
	Fn11312(m, b+276)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
g:
	Fn9438(m, G)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
c:
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bT&64 != 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = dE - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU
	if bU == 0 {
		goto ad
	}
	if bT&-1008 != 0 {
		goto b
	}
	Fn11207(m, l2)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bW&64 == 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = bX + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto b
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ + 1
	goto v
w:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if av == 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = b1
	aw = E
	P = E
	ax = av
ae:
	if b0&4 != 0 {
		goto af
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = b2
	ay = b3
	az = P
	aA = g + 24
ag:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aB == 0 {
		goto ah
	}
	aD = 0
	if Q == aD {
		goto ai
	}
	c = aD
	R = Q
	aF = aB
aj:
	if aF&255 == 6 {
		goto ak
	}
	aG = Fn11646(m, g)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = aG
	F = aG
al:
	aH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	switch aH {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aK = 16
	ce = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ac = Fn7895(m, l1, R+aK, aH, F+aK, ce, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	cg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cg&64 != 0 {
		goto ao
	}
	aL = 262
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
h:
	if c == 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ci&64 != 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = cj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
i:
	if d == 0 {
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cl&64 != 0 {
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto c
af:
	Q = aw
	ay = P
	az = P + 1
	aA = g + 16
	goto ag
ah:
	aC = ax - 1
	if aC == 0 {
		goto c
	}
	g = aA
	aw = Q
	P = az
	ax = aC
	goto ae
ai:
	aE = Fn11639(m, ay)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
		c = aE
		R = aE
		aF = b5
		goto aj
	}
a:
	return
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	F = b6
	goto al
o:
	if c == 0 {
		goto j
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if co&64 != 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = cp - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
j:
	if d == 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cr&64 != 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cs - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ch + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto h
an:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(R)+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ab = Fn7894(m, l1, ca, F+16, cb, 1, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if ab == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	cd = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if cd&64 != 0 {
		goto ar
	}
	aJ = 262
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	goto h
am:
	aI = 0
	Fn8924(m, aI, 2, 8755088, aI)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b9&64 == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto h
ar:
	aJ = 6
	goto as
ao:
	aL = 6
	goto ap
k:
	if b+276 == bS {
		goto at
	}
au:
	Fn9438(m, G)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dC&64 != 0 {
		goto av
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto c
B:
	if S != 0 {
		aT = 0 - S
		aU = n
		aV = o
		aW = 1
		aX = ae
		goto x
	}
	af = n
	ag = o
	goto H
z:
	I = aY
	ae = H + 16
	goto A
C:
	aZ = 0
	Fn8924(m, aZ, 2, 8755088, aZ)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	w = n
	x = o
	goto f
D:
	a5 = p
	goto E
F:
	a6 = p
	goto G
J:
	J = bb
	bd = T
	be = T + 1
	bf = q + 16
	goto K
p:
	Fn9438(m, e)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	j = bn
	k = bo
	goto d
aw:
	bh = G + u&-4
	cP = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 1
	bj = 3
	*(*int32)(unsafe.Add(a, uint32(bh))) = int32(int64(cP) | int64(bi<<(uint(u&bj)%32)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bl = b + bk&252
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = int32(int64(cQ) | int64(bi<<(uint(bk&bj)%32)))
	cR = Fn11283(m, b+276, e, q)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if uint32(u) < uint32(h) {
		goto ax
	}
	U = h
ay:
	if uint32(i) < uint32(u) {
		goto az
	}
	V = i
aA:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cT&64 != 0 {
		j = U
		k = V
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = cU - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		j = U
		k = V
		goto d
	}
	bn = U
	bo = V
	goto p
L:
	e = Fn11639(m, bd)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(u) <= uint32(t) {
		goto aw
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cK&64 != 0 {
		j = h
		k = i
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = cL - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg == 0 {
		bn = h
		bo = i
		goto p
	}
	j = h
	k = i
	goto d
ax:
	U = u
	goto ay
az:
	V = u
	goto aA
N:
	L = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if L != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	if z != b+276 {
		goto g
	}
	Fn11312(m, b+276)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto g
aB:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if cX&64 != 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(L)))
	br = cY - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto q
	}
	Fn9438(m, L)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	goto aC
O:
	ai = K
	goto P
aD:
	l = A
	v = r
	goto e
m:
	bG = B - 1
	if uint32(y) <= uint32(bG) {
		B = bG
		goto Q
	}
	goto aD
R:
	c4 = *(*int32)(unsafe.Add(a, uint32(W)))
	C = 0
	aj = c4
	goto S
T:
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bw + X
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(al) < uint32(c6) {
		Y = al
		by = ak
		bz = bw
		goto V
	}
	am = al
	goto U
W:
	base.MemoryCopy(m, by+bz+16, A+ad, X)
	goto X
Y:
	db = Fn11736(m, b+264, ao, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dd = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bC = dd
	bD = bB
	goto Z
aa:
	bE = 16
	base.MemoryCopy(m, bC+bD+bE, aj+bE, an)
	goto ab
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = t - l
	aa = bI + aq
	di = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(di) <= uint32(aa) {
		goto aE
	}
	bK = ap
	bL = bI
aF:
	if aq != 0 {
		goto aG
	}
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+aa)+16)) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aa
	f = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(dn) <= uint32(s) {
		goto aI
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if do&64 != 0 {
		goto r
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if dp != 1 {
		goto r
	}
	O = Fn9490(m, f, 1, s, 24)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = s
	dr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = dr & -513
	ar = O
s:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = s
	as = ar
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if dv&64 != 0 {
		goto aK
	}
	bR = 262
aL:
	at = bR
	goto n
aE:
	dj = Fn11736(m, b+264, aa, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dl = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = bJ
	bL = dl
	goto aF
aG:
	base.MemoryCopy(m, bK+bL+16, l+ad, aq)
	goto aH
aI:
	as = f
	goto aJ
r:
	D = Fn9485(m, s&-8+24)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(s) < uint32(bN) {
		goto aM
	}
	bO = bN
aN:
	bP = bO + 1
	if bP != 0 {
		goto aO
	}
aP:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dt&64 != 0 {
		ar = D
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = du - 1
	ar = D
	goto s
aM:
	bO = s
	goto aN
aO:
	bQ = 16
	base.MemoryCopy(m, D+bQ, f+bQ, bP)
	goto aP
aK:
	bR = 6
	goto aL
at:
	Fn11312(m, b+276)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto c
ad:
	Fn11795(m, l2)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, cV, c, cW, cX, bf, aw, cY, bg, cZ, c0, n, bh, c1, bi, c2 int32
	var bj, bk, c3, b, c4, bl, R, bm, bn, bo, S, bp, bq, br, c5, c6 int32
	var c7, T, c8, g, ax, c9, da, db, dc, dd, de, df, bs, bt, bu, ay int32
	var o, az, p, aA, dg, dh, aB, bv, bw, bx, U, V, di, dj, dk, W int32
	var dl, A, by, dm, X, B, aC, bz, bA, bB, dn, bC, bD, bE, bF, bG int32
	var aD, bH, bI, bJ, bK, do, bL, aE, bM, aF, dp, dq, bN, aG, j, bO int32
	var bP, dr, q, Y, bQ, bR, aH, C, D, aI, ds, dt, bS, bT, bU, Z int32
	var aa, du, dv, dw, aJ, bV, dx, bW, bX, bY, bZ, aK, dy, b0, h, dz int32
	var dA, dB, d, aL, E, b1, ab, dC, b2, b3, aM, r, aN, F, b4, aO int32
	var b5, b6, ac, ad, b7, b8, dD, dE, k, aP, aQ, dF, ae, dG, dH, dI int32
	var dJ, i, b9, dK, ca, dL, cb, dM, dN, dO, dP, dQ, dR, af, G, dS int32
	var cc, cd, ag, dT, aR, aS, dU, dV, dW, ce, dX, dY, cf, aT, cg, aU int32
	var H, I, aV, dZ, d0, ch, ci, cj, ah, ai, d1, d2, d3, e, d4, d5 int32
	var d6, d7, d8, ck, d9, cl, aW, cm, aX, J, K, aY, ea, eb, cn, co int32
	var cp, aj, ak, ec, ed, ee, aZ, cq, ef, eg, a0, eh, ei, cr, ej, cs int32
	var ek, ct, a1, cu, a2, L, N, a3, el, em, cv, cw, cx, al, am, en int32
	var eo, ep, eq, cy, er, es, et, eu, cz, ev, O, cA, ew, ex, ey, cB int32
	var cC, ez, P, eA, eB, a4, an, cD, s, t, eC, ao, eD, cE, cF, a5 int32
	var u, a6, v, a7, eE, eF, a8, cG, cH, cI, ap, aq, eG, eH, eI, cJ int32
	var ar, eJ, eK, eL, eM, eN, eO, eP, l, cK, cL, eQ, cM, eR, eS, eT int32
	var cN, eU, eV, cO, a9, w, x, eW, as, eX, cP, cQ, ba, y, bb, z int32
	var bc, eY, eZ, bd, cR, cS, cT, at, au, e0, e1, e2, cU, av, e3, e4 int32
	var e5, e6, e7, f int32
	var be, e8, e9, fa, fb int64
	_, _, _, _, _, _, _ = c3, c5, dU, dV, eL, eU, e5
	Q = 0
	cV = m.G0
	c = cV - 32
	m.G0 = c
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if cW != 1 {
		goto s
	}
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if cX&1 != 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, _consts[45]))
	if bf != 0 {
		goto K
	}
	aw = 0
L:
	cY = *(*int32)(unsafe.Add(a, _consts[46]))
	bg = *(*int32)(unsafe.Add(a, _consts[47]))
	if aw != 0 {
		goto M
	}
	m.T0[bg].(func(*base.Module, int32, int32, int32))(m, 2, 8461378, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	f = -1
c:
	m.G0 = c + 32
	return f
s:
	n = -1
	switch l0 {
	case 0, 1, 2, 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	default:
		f = n
		goto c
	}
K:
	aw = bf + 16
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	m.T0[bg].(func(*base.Module, int32, int32, int32))(m, 2, 9240166, c)
	a = m.M
	cZ = m.ExcPending
	if cZ == 0 {
		f = -1
		goto c
	}
a:
	return 0
d:
	f = 0
	goto c
t:
	if l0 != 2 {
		goto u
	}
	cK = 58
	cL = Fn27947(m, b, cK)
	a = m.M
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if eQ == cK {
		goto Q
	}
	cM = 0
R:
	if cM == 0 {
		goto u
	}
	Fn9438(m, b)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[47]))
	m.T0[eS].(func(*base.Module, int32, int32, int32))(m, 2, 9217604, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	f = n
	goto c
g:
	if l0 == 3 {
		goto S
	}
	j = bl
T:
	bO = 58
	bP = Fn27947(m, b, bO)
	a = m.M
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if dr == bO {
		goto U
	}
	q = 0
V:
	if q == 0 {
		goto v
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Y)
	bQ = 8815322
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bR == Y {
		Z = bQ
		aa = Y
		goto h
	}
	aH = b + 1
	C = bQ
	D = bR
W:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aI == 0 {
		goto X
	}
	if D == aI {
		goto w
	}
	ds = Fn27806(m, D)
	a = m.M
	dt = Fn27806(m, aI)
	a = m.M
	if ds == dt {
		goto w
	}
	Z = C
	aa = D
h:
	du = Fn27806(m, aa)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	dw = Fn27806(m, dv)
	a = m.M
	if du-dw == 0 {
		goto Y
	}
	cf = 8737307
	aT = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cg == aT {
		ah = cf
		ai = aT
		goto i
	}
	aU = b + 1
	H = cf
	I = cg
Z:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aV == 0 {
		goto aa
	}
	if I == aV {
		goto x
	}
	dZ = Fn27806(m, I)
	a = m.M
	d0 = Fn27806(m, aV)
	a = m.M
	if dZ == d0 {
		goto x
	}
	ah = H
	ai = I
i:
	d1 = Fn27806(m, ai)
	a = m.M
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	d3 = Fn27806(m, d2)
	a = m.M
	if d1-d3 == 0 {
		goto ab
	}
	cl = 8663438
	aW = 0
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cm == aW {
		aj = cl
		ak = aW
		goto j
	}
	aX = b + 1
	J = cl
	K = cm
ac:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aY == 0 {
		goto ad
	}
	if K == aY {
		goto y
	}
	ea = Fn27806(m, K)
	a = m.M
	eb = Fn27806(m, aY)
	a = m.M
	if ea == eb {
		goto y
	}
	aj = J
	ak = K
j:
	ec = Fn27806(m, ak)
	a = m.M
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ee = Fn27806(m, ed)
	a = m.M
	if ec-ee == 0 {
		goto ae
	}
	ct = 8793218
	a1 = 0
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cu == a1 {
		al = ct
		am = a1
		goto k
	}
	a2 = b + 1
	L = ct
	N = cu
af:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a3 == 0 {
		goto ag
	}
	if N == a3 {
		goto z
	}
	el = Fn27806(m, N)
	a = m.M
	em = Fn27806(m, a3)
	a = m.M
	if el == em {
		goto z
	}
	al = L
	am = N
k:
	en = Fn27806(m, am)
	a = m.M
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	ep = Fn27806(m, eo)
	a = m.M
	if en-ep != 0 {
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, _consts[48]))
	if eq == 401 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, _consts[49]))
	if cy != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[48])) = 401
b:
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if es != b {
		goto v
	}
	et = 58
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(et)
v:
	if j == 0 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(a, _consts[48]))
	if eu == j {
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, _consts[49]))
	if cz != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, _consts[48])) = j
A:
	O = c + 24
	cA = *(*int32)(unsafe.Add(a, _consts[50]))
	if cA != 0 {
		goto al
	}
am:
	if l0 != 0 {
		goto B
	}
	ey = *(*int32)(unsafe.Add(a, uint32(O)))
	cB = 58
	cC = Fn27947(m, ey, cB)
	a = m.M
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if ez == cB {
		goto an
	}
	P = 0
ao:
	if P == 0 {
		goto B
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(eB)
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	an = Fn27955(m, a4)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, _consts[51]))
	if cD != 0 {
		goto ap
	}
aq:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(eA)
B:
	Fn11514(m, 25634384, O)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
ar:
	goto d
C:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	aG = bN
	goto g
as:
	if l0&-2 == 2 {
		l = 0
		goto t
	}
	goto C
D:
	if l0&-2 == 2 {
		l = g
		goto t
	}
	if g == 0 {
		goto C
	}
	ax = 0
at:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+b))))
	switch c9 {
	case 0:
		goto au
	default:
	case 10, 13:
		goto av
	}
	bs = ax + 1
	if g != bs {
		ax = bs
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	if uint32(g) < 5 {
		aG = g
		goto g
	}
	bt = 9212636
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bu != 0 {
		goto aw
	}
	bx = bt
ax:
	U = bx
	V = 0
l:
	di = Fn27806(m, V)
	a = m.M
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	dk = Fn27806(m, dj)
	a = m.M
	if di-dk != 0 {
		aG = g
		goto g
	}
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	dl = *(*int32)(unsafe.Add(a, _consts[48]))
	A = b + 1
ay:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	if by != 32 {
		goto az
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dm == 32 {
		goto E
	}
	X = A
F:
	B = X + 1
	aC = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	bz = aC & 255
	if bz == 32 {
		X = B
		goto F
	}
	if 4294967290 < uint32(aC-14) {
		X = B
		goto F
	}
	bA = 1
	switch bz - 43 {
	case 0:
		bB = bA
		goto G
	default:
	case 2:
		goto aA
	}
	bC = B - 1
	bD = aC
	bE = bA
aB:
	bF = 0
	bG = bD - 48
	if uint32(bG) <= 9 {
		goto aC
	}
	aE = bF
aD:
	if bE != 0 {
		goto aE
	}
	bM = aE
aF:
	aF = bM
aG:
	if dl != aF {
		goto aH
	}
	if W == 0 {
		goto H
	}
	Fn9438(m, W)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, _consts[49])) = b
	goto d
m:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(T+b))) = uint8(c8)
	g = T
	goto D
aI:
	T = S
	goto m
O:
	br = *(*int32)(unsafe.Add(a, _consts[50]))
	if br != 0 {
		goto aJ
	}
aK:
	Fn11516(m, 25634384)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bj == 0 {
		f = n
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bk == 0 {
		f = n
		goto c
	}
	c3 = base.B2i32(l0 == 3)
	b = Fn9495(m, bj, bk)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R == 0 {
		goto as
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(R+b-1))))
	if base.B2i32(5 <= uint32(bm-9))&base.B2i32(bm != 32) != 0 {
		g = R
		goto D
	}
	bn = 0
	bo = R - 1
	if bo == bn {
		T = bn
		goto m
	}
	S = bo
aL:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(S+b-1))))
	if base.B2i32(5 <= uint32(bp-9))&base.B2i32(bp != 32) != 0 {
		goto aI
	}
	bq = S - 1
	if bq != 0 {
		S = bq
		goto aL
	}
	T = 0
	goto m
P:
	bh = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if c1 == l1 {
		f = bh
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[49]))
	if bi != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, _consts[48])) = l1
	f = bh
	goto c
aM:
	Fn9438(m, bi)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto aN
aJ:
	c5 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c+24, 4, 25634384)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aK
au:
	Fn9438(m, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[47]))
	m.T0[de].(func(*base.Module, int32, int32, int32))(m, 2, 8541667, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f = n
	goto c
av:
	Fn9438(m, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[47]))
	m.T0[db].(func(*base.Module, int32, int32, int32))(m, 2, 8905980, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	f = n
	goto c
aw:
	ay = b + 1
	o = bt
	az = 4
	p = bu
aO:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aA == 0 {
		U = o
		V = p
		goto l
	}
	if az == 0 {
		U = o
		V = p
		goto l
	}
	if p != aA {
		goto aP
	}
aQ:
	aB = 1
	bv = o + aB
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bw != 0 {
		ay = ay + aB
		o = bv
		az = az - aB
		p = bw
		goto aO
	}
	bx = bv
	goto ax
aP:
	dg = Fn27806(m, p)
	a = m.M
	dh = Fn27806(m, aA)
	a = m.M
	if dg != dh {
		U = o
		V = p
		goto l
	}
	goto aQ
E:
	A = A + 1
	goto ay
aR:
	aF = 200
	goto aG
az:
	if by == 0 {
		goto aR
	}
	goto E
G:
	dn = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bC = B
	bD = dn
	bE = bB
	goto aB
aA:
	bB = 0
	goto G
aC:
	aD = bC + 1
	bH = bG
	bI = bF
aS:
	bJ = 10
	bK = bI*bJ - bH
	do = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bL = do - 48
	if uint32(bL) < uint32(bJ) {
		aD = aD + 1
		bH = bL
		bI = bK
		goto aS
	}
	aE = bK
	goto aD
aE:
	bM = 0 - aE
	goto aF
aH:
	if W != 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, _consts[48])) = aF
	goto H
aT:
	Fn9438(m, W)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aU
S:
	j = 0
	goto T
U:
	q = bP
	goto V
aV:
	Z = bT
	aa = Y
	goto h
X:
	Z = C
	aa = D
	goto h
w:
	bS = 1
	bT = C + bS
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bU != 0 {
		aH = aH + bS
		C = bT
		D = bU
		goto W
	}
	goto aV
Y:
	aJ = q + 1
	bV = aG + b - aJ
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if dx == 32 {
		goto aW
	}
	b0 = aJ
	h = bV
aX:
	dz = Fn9494(m, b0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dz
	dB = m.G0
	d = dB - 48
	m.G0 = d
	aL = c + 20
	E = *(*int32)(unsafe.Add(a, uint32(aL)))
	if E == 0 {
		i = Q
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b1 != 0 {
		goto aY
	}
	ab = 9164328
aZ:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if dC == 0 {
		i = Q
		goto e
	}
	b2 = 9212259
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b3 == 0 {
		goto a0
	}
	aM = E + 1
	r = b2
	aN = 4
	F = b3
a1:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != b4 {
		ac = r
		ad = F
		goto n
	}
	if b4 == 0 {
		ac = r
		ad = F
		goto n
	}
	if aN == 0 {
		ac = r
		ad = F
		goto n
	}
	aO = 1
	b5 = r + aO
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if b6 != 0 {
		aM = aM + aO
		r = b5
		aN = aN - aO
		F = b6
		goto a1
	}
	ac = b5
	ad = 0
n:
	b7 = ac
	b8 = ad
a2:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if b8-dD != 0 {
		i = Q
		goto e
	}
	dE = Fn27963(m, E, 9154950)
	a = m.M
	if dE != 0 {
		i = Q
		goto e
	}
	k = Fn27955(m, ab)
	a = m.M
	if 4294967287 <= uint32(h) {
		goto a3
	}
	aP = h + 9
	be = base.I64_extend_i32_u(k) + base.I64_extend_i32_u(aP)
	if 4294967296 <= uint64(be) {
		goto a4
	}
	if be == 4294967295 {
		goto a5
	}
	aQ = Fn9485(m, base.I32_wrap_i64(be)+1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if h == 0 {
		goto I
	}
	if h == 0 {
		goto I
	}
	base.MemoryCopy(m, aQ, E, h)
I:
	ae = h + aQ
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(ae)+8)) = uint8(dG)
	e8 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(ae))) = e8
	if k == 0 {
		goto J
	}
	if k == 0 {
		goto J
	}
	base.MemoryCopy(m, ae+9, ab, k)
J:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ae+9))) = uint8(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(aL)))
	Fn9438(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = aQ
	i = k + aP
e:
	m.G0 = d + 48
	dN = *(*int32)(unsafe.Add(a, _consts[55]))
	if dN == 0 {
		goto a6
	}
a7:
	if i == 0 {
		goto a8
	}
	af = i + 15
	G = Fn9485(m, af)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cc = 14
	cd = i + cc
	if uint32(i) <= 4294967280 {
		goto a9
	}
	ag = cd
ba:
	if ag != 0 {
		goto bb
	}
bc:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+G))) = uint8(dT)
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = Fn27249(m, G, af)
	a = m.M
	if aS == af {
		goto bd
	}
	dV = Fn27954(m, G+aS, aR, af-aS)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	Fn9438(m, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ce = aR
bf:
	Fn9438(m, ce)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(dY)
	goto b
aW:
	bW = aJ
	bX = bV
bg:
	bY = 1
	bZ = bX - bY
	aK = bW + bY
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dy == 32 {
		bW = aK
		bX = bZ
		goto bg
	}
	b0 = aK
	h = bZ
	goto aX
a5:
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cb
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -4294967295
	Fn11865(m, cb, 9228203, d+32)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aP
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ca
	Fn11865(m, ca, 9228203, d+16)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	Fn11865(m, b9, 9228203, d)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ab = b1
	goto aZ
a0:
	b7 = b2
	b8 = 0
	goto a2
a6:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dP = Fn9494(m, dO)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = dP
	goto a7
a8:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = dR
	goto bf
a9:
	ag = cc
	goto ba
bb:
	base.MemoryCopy(m, G, int32(9296707), ag)
	goto bc
bd:
	dU = Fn27955(m, aR)
	a = m.M
	goto be
bh:
	ah = ci
	ai = aT
	goto i
aa:
	ah = H
	ai = I
	goto i
x:
	ch = 1
	ci = H + ch
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cj != 0 {
		aU = aU + ch
		H = ci
		I = cj
		goto Z
	}
	goto bh
ab:
	e = Fn9461(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 98784247808
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(d5)
	e9 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(e)+31)) = fb
	Fn11409(m, e, 9212211, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d7&64 != 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	ck = d8 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
bi:
	aj = co
	ak = aW
	goto j
ad:
	aj = J
	ak = K
	goto j
y:
	cn = 1
	co = J + cn
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cp != 0 {
		aX = aX + cn
		J = co
		K = cp
		goto ac
	}
	goto bi
ae:
	aZ = *(*int32)(unsafe.Add(a, _consts[48]))
	if aZ == 201 {
		goto b
	}
	if 4294967195 < uint32(aZ-400) {
		goto b
	}
	if j != 0 {
		goto bj
	}
	eg = *(*int32)(unsafe.Add(a, _consts[60]))
	if eg < 1001 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if a0 == 0 {
		goto f
	}
	eh = Fn27948(m, a0, 9125114)
	a = m.M
	if eh == 0 {
		goto f
	}
	ei = Fn27948(m, a0, 9028331)
	a = m.M
	if ei == 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, _consts[49]))
	if cr != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, _consts[48])) = 303
	goto b
bj:
	if aZ == j {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, _consts[49]))
	if cq != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, _consts[48])) = j
	goto b
bm:
	Fn9438(m, cq)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto bn
f:
	cs = *(*int32)(unsafe.Add(a, _consts[49]))
	if cs != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, _consts[48])) = 302
	goto b
bk:
	Fn9438(m, cr)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto bl
bo:
	Fn9438(m, cs)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto bp
bq:
	al = cw
	am = a1
	goto k
ag:
	al = L
	am = N
	goto k
z:
	cv = 1
	cw = L + cv
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cx != 0 {
		a2 = a2 + cv
		L = cw
		N = cx
		goto af
	}
	goto bq
ah:
	Fn9438(m, cy)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto ai
aj:
	Fn9438(m, cz)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto ak
br:
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn9438(m, eO)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto ar
al:
	ew = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, O, l0, 25634384)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew&1 == 0 {
		goto br
	}
	goto am
an:
	P = cC
	goto ao
ap:
	s = cD
bs:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(eC) <= uint32(an) {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao+an))))
	if eD != 58 {
		goto o
	}
	if an == 0 {
		goto bt
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cE != 0 {
		goto bu
	}
	cI = a4
bv:
	ap = cI
	aq = 0
p:
	eG = Fn27806(m, aq)
	a = m.M
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	eI = Fn27806(m, eH)
	a = m.M
	cJ = eG - eI
bw:
	if cJ != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ar != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = t
by:
	if t != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = ar
bA:
	Fn9438(m, ao)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn9438(m, s)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = 25634392
	eM = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = eM - 1
o:
	if t != 0 {
		s = t
		goto bs
	}
	goto aq
bt:
	cJ = 0
	goto bw
bu:
	cF = 1
	a5 = ao + cF
	u = a4
	a6 = an - cF
	v = cE
bB:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a7 == 0 {
		ap = u
		aq = v
		goto p
	}
	if a6 == 0 {
		ap = u
		aq = v
		goto p
	}
	if v != a7 {
		goto bC
	}
bD:
	a8 = 1
	cG = u + a8
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cH != 0 {
		a5 = a5 + a8
		u = cG
		a6 = a6 - a8
		v = cH
		goto bB
	}
	cI = cG
	goto bv
bC:
	eE = Fn27806(m, v)
	a = m.M
	eF = Fn27806(m, a7)
	a = m.M
	if eE != eF {
		ap = u
		aq = v
		goto p
	}
	goto bD
bx:
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ar
	goto bA
u:
	cN = *(*int32)(unsafe.Add(a, _consts[50]))
	if cN != 0 {
		goto bE
	}
bF:
	cO = *(*int32)(unsafe.Add(a, _consts[51]))
	if cO != 0 {
		goto bG
	}
bH:
	Fn9438(m, b)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto d
Q:
	cM = cL
	goto R
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	eU = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c+24, l0, 25634384)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto bF
bG:
	if l0 == 3 {
		goto bI
	}
	a9 = 0
bJ:
	w = cO
bK:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	eW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(eW) <= uint32(l) {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(as+l))))
	if (base.B2i32(a9 != 0)&base.B2i32(uint32(a9) < uint32(l))^-1)&base.B2i32(eX != 58) != 0 {
		goto q
	}
	if l == 0 {
		goto bL
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cP != 0 {
		goto bM
	}
	cT = b
bN:
	at = cT
	au = 0
r:
	e0 = Fn27806(m, au)
	a = m.M
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	e2 = Fn27806(m, e1)
	a = m.M
	cU = e0 - e2
bO:
	if cU != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if av != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = x
bQ:
	if x != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = av
bS:
	Fn9438(m, as)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Fn9438(m, w)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = 25634392
	e6 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = e6 - 1
q:
	if x != 0 {
		w = x
		goto bK
	}
	goto bH
bI:
	a9 = bl
	goto bJ
bL:
	cU = 0
	goto bO
bM:
	cQ = 1
	ba = as + cQ
	y = b
	bb = l - cQ
	z = cP
bT:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bc == 0 {
		at = y
		au = z
		goto r
	}
	if bb == 0 {
		at = y
		au = z
		goto r
	}
	if z != bc {
		goto bU
	}
bV:
	bd = 1
	cR = y + bd
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cS != 0 {
		ba = ba + bd
		y = cR
		bb = bb - bd
		z = cS
		goto bT
	}
	cT = cR
	goto bN
bU:
	eY = Fn27806(m, z)
	a = m.M
	eZ = Fn27806(m, bc)
	a = m.M
	if eY != eZ {
		at = y
		au = z
		goto r
	}
	goto bV
bP:
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = av
	goto bS
}
func Fn9376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	l := m.M
	var z, h, A, B, C, D, E, F, G, k, H, I, J, p, K, L int32
	var N, O, s, t, u, P, Q, R, i, S, n, T, U, V, d, W int32
	var b, X, Y, Z, j, aa, o, ab, ac, v, q, r, e, ad, c, w int32
	var ae, x, y, f, af, a, ag, ah, g int32
	switch int32(uint32(l2)>>30)&2 | (int32(uint32(l1)>>29)&4 | int32(uint32(l0)>>28)&8) | int32(uint32(l3)>>31) {
	case 0, 3, 12, 15:
		goto q
	default:
	case 2:
		goto r
	case 8:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 14:
		goto v
	}
w:
	return
d:
	*(*int32)(unsafe.Add(l, uint32(l4)+4)) = g
	goto w
e:
	*(*int32)(unsafe.Add(l, uint32(l4))) = x | y
	f = l1 & l3
	if f < 0 {
		goto x
	}
	if 1073741823 < uint32(f) {
		goto y
	}
	if 536870911 < uint32(f) {
		goto z
	}
	if 268435455 < uint32(f) {
		goto A
	}
	if 134217727 < uint32(f) {
		goto B
	}
	if 67108863 < uint32(f) {
		goto C
	}
	if 33554431 < uint32(f) {
		goto D
	}
	if 16777215 < uint32(f) {
		goto E
	}
	if 8388607 < uint32(f) {
		goto F
	}
	if 4194303 < uint32(f) {
		goto G
	}
	if 2097151 < uint32(f) {
		goto H
	}
	if 1048575 < uint32(f) {
		goto I
	}
	if 524287 < uint32(f) {
		goto J
	}
	if 262143 < uint32(f) {
		goto K
	}
	if 131071 < uint32(f) {
		goto L
	}
	if 65535 < uint32(f) {
		goto M
	}
	if 32767 < uint32(f) {
		goto N
	}
	if 16383 < uint32(f) {
		goto O
	}
	if 8191 < uint32(f) {
		goto P
	}
	if 4095 < uint32(f) {
		goto Q
	}
	if 2047 < uint32(f) {
		goto R
	}
	if 1023 < uint32(f) {
		goto S
	}
	if 511 < uint32(f) {
		goto T
	}
	if 255 < uint32(f) {
		goto U
	}
	if 127 < uint32(f) {
		goto V
	}
	if 63 < uint32(f) {
		goto W
	}
	if 31 < uint32(f) {
		goto X
	}
	if 15 < uint32(f) {
		goto Y
	}
	if 7 < uint32(f) {
		goto Z
	}
	if 3 < uint32(f) {
		goto aa
	}
	af = 1
	if uint32(af) < uint32(f) {
		goto ab
	}
	if f != 0 {
		a = af
		goto a
	}
	g = l1 | l3
	goto d
g:
	x = ae
	y = l0
	goto e
h:
	ae = (0 - w) & (l2 | w)
	goto g
s:
	X = -1
	Y = l0 & (l2 ^ X)
	Z = l2 & (l0 ^ X)
	j = -2147483648
ac:
	if j&Z != 0 {
		v = j
		goto i
	}
	if j&Y == 0 {
		goto j
	}
	aa = (0 - j) & (l2 | j)
	if uint32(l3) < uint32(aa) {
		goto j
	}
	q = l0
	r = aa
f:
	*(*int32)(unsafe.Add(l, uint32(l4))) = q | r
	e = l1 & l3
	if e < 0 {
		goto ad
	}
	if 1073741823 < uint32(e) {
		goto ae
	}
	if 536870911 < uint32(e) {
		goto af
	}
	if 268435455 < uint32(e) {
		goto ag
	}
	if 134217727 < uint32(e) {
		goto ah
	}
	if 67108863 < uint32(e) {
		goto ai
	}
	if 33554431 < uint32(e) {
		goto aj
	}
	if 16777215 < uint32(e) {
		goto ak
	}
	if 8388607 < uint32(e) {
		goto al
	}
	if 4194303 < uint32(e) {
		goto am
	}
	if 2097151 < uint32(e) {
		goto an
	}
	if 1048575 < uint32(e) {
		goto ao
	}
	if 524287 < uint32(e) {
		goto ap
	}
	if 262143 < uint32(e) {
		goto aq
	}
	if 131071 < uint32(e) {
		goto ar
	}
	if 65535 < uint32(e) {
		goto as
	}
	if 32767 < uint32(e) {
		goto at
	}
	if 16383 < uint32(e) {
		goto au
	}
	if 8191 < uint32(e) {
		goto av
	}
	if 4095 < uint32(e) {
		goto aw
	}
	if 2047 < uint32(e) {
		goto ax
	}
	if 1023 < uint32(e) {
		goto ay
	}
	if 511 < uint32(e) {
		goto az
	}
	if 255 < uint32(e) {
		goto aA
	}
	if 127 < uint32(e) {
		goto aB
	}
	if 63 < uint32(e) {
		goto aC
	}
	if 31 < uint32(e) {
		goto aD
	}
	if 15 < uint32(e) {
		goto aE
	}
	if 7 < uint32(e) {
		goto aF
	}
	if 3 < uint32(e) {
		goto aG
	}
	ad = 1
	if uint32(ad) < uint32(e) {
		goto aH
	}
	if e != 0 {
		c = ad
		goto b
	}
	g = l1 | l3
	goto d
t:
	if l0 < l2 {
		goto aI
	}
	V = l2
aJ:
	*(*int32)(unsafe.Add(l, uint32(l4))) = V
	d = l1 & l3
	if d < 0 {
		goto aK
	}
	if 1073741823 < uint32(d) {
		goto aL
	}
	if 536870911 < uint32(d) {
		goto aM
	}
	if 268435455 < uint32(d) {
		goto aN
	}
	if 134217727 < uint32(d) {
		goto aO
	}
	if 67108863 < uint32(d) {
		goto aP
	}
	if 33554431 < uint32(d) {
		goto aQ
	}
	if 16777215 < uint32(d) {
		goto aR
	}
	if 8388607 < uint32(d) {
		goto aS
	}
	if 4194303 < uint32(d) {
		goto aT
	}
	if 2097151 < uint32(d) {
		goto aU
	}
	if 1048575 < uint32(d) {
		goto aV
	}
	if 524287 < uint32(d) {
		goto aW
	}
	if 262143 < uint32(d) {
		goto aX
	}
	if 131071 < uint32(d) {
		goto aY
	}
	if 65535 < uint32(d) {
		goto aZ
	}
	if 32767 < uint32(d) {
		goto a0
	}
	if 16383 < uint32(d) {
		goto a1
	}
	if 8191 < uint32(d) {
		goto a2
	}
	if 4095 < uint32(d) {
		goto a3
	}
	if 2047 < uint32(d) {
		goto a4
	}
	if 1023 < uint32(d) {
		goto a5
	}
	if 511 < uint32(d) {
		goto a6
	}
	if 255 < uint32(d) {
		goto a7
	}
	if 127 < uint32(d) {
		goto a8
	}
	if 63 < uint32(d) {
		goto a9
	}
	if 31 < uint32(d) {
		goto ba
	}
	if 15 < uint32(d) {
		goto bb
	}
	if 7 < uint32(d) {
		goto bc
	}
	if 3 < uint32(d) {
		goto bd
	}
	W = 1
	if uint32(W) < uint32(d) {
		goto be
	}
	if d != 0 {
		b = W
		goto c
	}
	g = l1 | l3
	goto d
k:
	g = -1
	goto d
u:
	*(*int32)(unsafe.Add(l, uint32(l4))) = l2
	goto k
v:
	*(*int32)(unsafe.Add(l, uint32(l4))) = l0
	goto k
r:
	P = -1
	Q = l0 & (l2 ^ P)
	R = l2 & (l0 ^ P)
	i = -2147483648
bf:
	if i&R != 0 {
		goto bg
	}
	if i&Q == 0 {
		goto l
	}
	w = i
	goto h
q:
	z = -1
	h = -2147483648
bh:
	if h&(l2&(l0^z)) != 0 {
		goto bi
	}
	if h&(l0&(l2^z)) == 0 {
		goto m
	}
	B = (0 - h) & (l2 | h)
	if uint32(B) <= uint32(l3) {
		D = B
		goto bj
	}
m:
	C = int32(uint32(h) >> 1)
	if C != 0 {
		h = C
		goto bh
	}
	D = l2
bj:
	E = l0
	F = D
bk:
	*(*int32)(unsafe.Add(l, uint32(l4))) = E | F
	G = l1 & l3
	k = -2147483648
bl:
	if k&G != 0 {
		goto bm
	}
bn:
	p = int32(uint32(k) >> 1)
	if G&p != 0 {
		goto bo
	}
bp:
	O = int32(uint32(k) >> 2)
	if O != 0 {
		k = O
		goto bl
	}
	s = l1
n:
	t = s
	u = l3
o:
	g = t | u
	goto d
bi:
	A = (0 - h) & (l0 | h)
	if uint32(l1) < uint32(A) {
		goto m
	}
	E = A
	F = l2
	goto bk
bm:
	H = k - 1
	I = H | (l1 - k)
	if uint32(l0) <= uint32(I) {
		goto bq
	}
	J = l3 - k | H
	if uint32(l2) <= uint32(J) {
		t = l1
		u = J
		goto o
	}
	goto bn
bq:
	s = I
	goto n
bo:
	K = p - 1
	L = K | (l1 - p)
	if uint32(l0) <= uint32(L) {
		goto br
	}
	N = l3 - p | K
	if uint32(l2) <= uint32(N) {
		t = l1
		u = N
		goto o
	}
	goto bp
br:
	s = L
	goto n
bs:
	ae = l2
	goto g
l:
	n = int32(uint32(i) >> 1)
	if R&n != 0 {
		goto bt
	}
	if n&Q != 0 {
		w = n
		goto h
	}
bu:
	U = int32(uint32(i) >> 2)
	if U != 0 {
		i = U
		goto bf
	}
	goto bs
bg:
	S = (0 - i) & (l0 | i)
	if uint32(S) <= uint32(l1) {
		x = l2
		y = S
		goto e
	}
	goto l
bt:
	T = (0 - n) & (l0 | n)
	if uint32(l1) < uint32(T) {
		goto bu
	}
	x = l2
	y = T
	goto e
aI:
	V = l0
	goto aJ
c:
	g = b - 1 | (l1 - b) | l3
	goto d
aK:
	b = -2147483648
	goto c
aL:
	b = 1073741824
	goto c
aM:
	b = 536870912
	goto c
aN:
	b = 268435456
	goto c
aO:
	b = 134217728
	goto c
aP:
	b = 67108864
	goto c
aQ:
	b = 33554432
	goto c
aR:
	b = 16777216
	goto c
aS:
	b = 8388608
	goto c
aT:
	b = 4194304
	goto c
aU:
	b = 2097152
	goto c
aV:
	b = 1048576
	goto c
aW:
	b = 524288
	goto c
aX:
	b = 262144
	goto c
aY:
	b = 131072
	goto c
aZ:
	b = 65536
	goto c
a0:
	b = 32768
	goto c
a1:
	b = 16384
	goto c
a2:
	b = 8192
	goto c
a3:
	b = 4096
	goto c
a4:
	b = 2048
	goto c
a5:
	b = 1024
	goto c
a6:
	b = 512
	goto c
a7:
	b = 256
	goto c
a8:
	b = 128
	goto c
a9:
	b = 64
	goto c
ba:
	b = 32
	goto c
bb:
	b = 16
	goto c
bc:
	b = 8
	goto c
bd:
	b = 4
	goto c
be:
	b = 2
	goto c
bv:
	q = (0 - v) & (l0 | v)
	r = l2
	goto f
i:
	goto bv
j:
	o = int32(uint32(j) >> 1)
	if Z&o != 0 {
		goto bw
	}
	if o&Y == 0 {
		goto p
	}
	ab = (0 - o) & (l2 | o)
	if uint32(l3) < uint32(ab) {
		goto p
	}
	q = l0
	r = ab
	goto f
bw:
	v = o
	goto i
p:
	ac = int32(uint32(j) >> 2)
	if ac != 0 {
		j = ac
		goto ac
	}
	q = l0
	r = l2
	goto f
b:
	g = c - 1 | (l1 - c) | l3
	goto d
ad:
	c = -2147483648
	goto b
ae:
	c = 1073741824
	goto b
af:
	c = 536870912
	goto b
ag:
	c = 268435456
	goto b
ah:
	c = 134217728
	goto b
ai:
	c = 67108864
	goto b
aj:
	c = 33554432
	goto b
ak:
	c = 16777216
	goto b
al:
	c = 8388608
	goto b
am:
	c = 4194304
	goto b
an:
	c = 2097152
	goto b
ao:
	c = 1048576
	goto b
ap:
	c = 524288
	goto b
aq:
	c = 262144
	goto b
ar:
	c = 131072
	goto b
as:
	c = 65536
	goto b
at:
	c = 32768
	goto b
au:
	c = 16384
	goto b
av:
	c = 8192
	goto b
aw:
	c = 4096
	goto b
ax:
	c = 2048
	goto b
ay:
	c = 1024
	goto b
az:
	c = 512
	goto b
aA:
	c = 256
	goto b
aB:
	c = 128
	goto b
aC:
	c = 64
	goto b
aD:
	c = 32
	goto b
aE:
	c = 16
	goto b
aF:
	c = 8
	goto b
aG:
	c = 4
	goto b
aH:
	c = 2
	goto b
a:
	ag = a - 1
	ah = ag | (l1 - a)
	if uint32(l0) <= uint32(ah) {
		goto bx
	}
	g = l3 - a | ag | l1
	goto d
x:
	a = -2147483648
	goto a
y:
	a = 1073741824
	goto a
z:
	a = 536870912
	goto a
A:
	a = 268435456
	goto a
B:
	a = 134217728
	goto a
C:
	a = 67108864
	goto a
D:
	a = 33554432
	goto a
E:
	a = 16777216
	goto a
F:
	a = 8388608
	goto a
G:
	a = 4194304
	goto a
H:
	a = 2097152
	goto a
I:
	a = 1048576
	goto a
J:
	a = 524288
	goto a
K:
	a = 262144
	goto a
L:
	a = 131072
	goto a
M:
	a = 65536
	goto a
N:
	a = 32768
	goto a
O:
	a = 16384
	goto a
P:
	a = 8192
	goto a
Q:
	a = 4096
	goto a
R:
	a = 2048
	goto a
S:
	a = 1024
	goto a
T:
	a = 512
	goto a
U:
	a = 256
	goto a
V:
	a = 128
	goto a
W:
	a = 64
	goto a
X:
	a = 32
	goto a
Y:
	a = 16
	goto a
Z:
	a = 8
	goto a
aa:
	a = 4
	goto a
ab:
	a = 2
	goto a
bx:
	g = l3 | ah
	goto d
}
func Fn11378(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, aj, K, ak, al, L, n, bQ, b, bR, am, bS, bT, bU, an, bV int32
	var bW, N, bX, O, ao, ap, aq, ar, as, D, E, at, P, au, av, aw int32
	var ax, ay, f, g, az, aA, aB, aC, aD, aE, aF, aG, bY, bZ, b0, aH int32
	var b1, aI, aJ, b2, Q, aK, b3, aL, F, aM, e, w, aN, R, aO, aP int32
	var S, o, b4, c, aQ, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, aR, aS, cj, ck, T, cl, U, aT, aU, aV, aW, aX, G int32
	var H, aY, aZ, cm, V, a0, a1, a2, a3, a4, h, i, a5, cn, a6, a7 int32
	var co, a8, a9, cp, ba, bb, cq, bc, bd, cr, cs, ct, be, cu, bf, bg int32
	var cv, W, bh, cw, bi, I, bj, u, x, bk, X, bl, bm, Y, p, cx int32
	var d, cy, cz, y, bn, Z, bo, bp, aa, q, cA, ab, cB, bq, br, z int32
	var bs, ac, bt, bu, ad, r, cC, j, bv, bw, cD, bx, by, A, bz, ae int32
	var bA, bB, af, s, cE, k, bC, cF, cG, bD, bE, cH, cI, cJ, bF, cK int32
	var bG, bH, cL, ag, bI, cM, bJ, J, bK, B, C, bL, ah, bM, bN, ai int32
	var t, cN, l, bO, bP int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	v = *(*int32)(unsafe.Add(a, _consts[64]))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 336 <= uint32(aj-K) {
		goto h
	}
	ak = 352
	al = aj - v
	if uint32(al) <= uint32(ak) {
		goto i
	}
	L = al
j:
	n = Fn9485(m, L)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + L
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 352
	b = n + 16
k:
	base.MemoryCopy(m, b, l0, int32(332))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR & -129
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bS&128 != 0 {
		goto l
	}
	an = am
m:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	bV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bV == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = Fn9485(m, bW<<4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 0 {
		goto b
	}
	ap = 4
	aq = ao << (uint(ap) % 32)
	ar = aq - 16
	as = (int32(uint32(ar)>>(uint(ap)%32)) + 1) & 3
	if as == 0 {
		goto n
	}
	D = O
	E = N
	at = as << 4
o:
	cO = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cP
	P = 16
	au = E + P
	av = D + P
	aw = at - P
	if aw != 0 {
		D = av
		E = au
		at = aw
		goto o
	}
	ax = av
	ay = au
p:
	if uint32(ar) < 48 {
		goto b
	}
	f = ax
	g = ay
q:
	cQ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cR
	az = 24
	cS = *(*int64)(unsafe.Add(a, uint32(f+az)))
	*(*int64)(unsafe.Add(a, uint32(g+az))) = cS
	aA = 16
	cT = *(*int64)(unsafe.Add(a, uint32(f+aA)))
	*(*int64)(unsafe.Add(a, uint32(g+aA))) = cT
	aB = 40
	cU = *(*int64)(unsafe.Add(a, uint32(f+aB)))
	*(*int64)(unsafe.Add(a, uint32(g+aB))) = cU
	aC = 32
	cV = *(*int64)(unsafe.Add(a, uint32(f+aC)))
	*(*int64)(unsafe.Add(a, uint32(g+aC))) = cV
	aD = 48
	cW = *(*int64)(unsafe.Add(a, uint32(f+aD)))
	*(*int64)(unsafe.Add(a, uint32(g+aD))) = cW
	aE = 56
	cX = *(*int64)(unsafe.Add(a, uint32(f+aE)))
	*(*int64)(unsafe.Add(a, uint32(g+aE))) = cX
	aF = -64
	aG = f - aF
	if aG != O+aq {
		f = aG
		g = g - aF
		goto q
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3166
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if bY&8 != 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = Fn9485(m, bZ*24-b0<<2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aJ = aI * 24
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = b2 << 2
	aK = aJ - Q
	if aK != 0 {
		goto r
	}
s:
	aL = aH - Q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	if aI == 0 {
		goto d
	}
	F = aL
	aM = aJ
t:
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 160 <= uint32(aN-R) {
		goto u
	}
	aO = 176
	aP = aN - w
	if uint32(aP) <= uint32(aO) {
		goto v
	}
	S = aP
w:
	o = Fn9485(m, S)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[64])) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + S
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 176
	c = o + 16
x:
	base.MemoryCopy(m, c, e, int32(156))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b5 & -129
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if e == b6 {
		goto y
	}
z:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if e == b7 {
		goto A
	}
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if e == b8 {
		goto C
	}
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if e == b9 {
		goto E
	}
F:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if e == ca {
		goto G
	}
H:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if e == cb {
		goto I
	}
J:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if e == cc {
		goto K
	}
L:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if e == cd {
		goto M
	}
N:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if e == ce {
		goto O
	}
P:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if e == cf {
		goto Q
	}
R:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if e == cg {
		goto S
	}
T:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if e == ch {
		goto U
	}
V:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if e == ci {
		goto W
	}
X:
	aR = 24
	aS = aM - aR
	if aS != 0 {
		F = F + aR
		aM = aS
		goto t
	}
d:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cj == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+28))
	T = Fn9485(m, ck<<4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	aT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aT == 0 {
		goto c
	}
	aU = 4
	aV = aT << (uint(aU) % 32)
	aW = aV - 16
	aX = (int32(uint32(aW)>>(uint(aU)%32)) + 1) & 3
	if aX == 0 {
		goto Y
	}
	G = U
	H = T
	aY = aX << 4
Z:
	cY = *(*int64)(unsafe.Add(a, uint32(G)))
	aZ = 8
	cm = *(*int32)(unsafe.Add(a, uint32(G+aZ)))
	*(*int32)(unsafe.Add(a, uint32(H+aZ))) = cm
	*(*int64)(unsafe.Add(a, uint32(H))) = cY
	V = 16
	a0 = H + V
	a1 = G + V
	a2 = aY - V
	if a2 != 0 {
		G = a1
		H = a0
		aY = a2
		goto Z
	}
	a3 = a1
	a4 = a0
aa:
	if uint32(aW) < 48 {
		goto c
	}
	h = a3
	i = a4
ab:
	cZ = *(*int64)(unsafe.Add(a, uint32(h)))
	a5 = 8
	cn = *(*int32)(unsafe.Add(a, uint32(h+a5)))
	*(*int32)(unsafe.Add(a, uint32(i+a5))) = cn
	*(*int64)(unsafe.Add(a, uint32(i))) = cZ
	a6 = 16
	c0 = *(*int64)(unsafe.Add(a, uint32(h+a6)))
	a7 = 24
	co = *(*int32)(unsafe.Add(a, uint32(h+a7)))
	*(*int32)(unsafe.Add(a, uint32(i+a7))) = co
	*(*int64)(unsafe.Add(a, uint32(i+a6))) = c0
	a8 = 32
	c1 = *(*int64)(unsafe.Add(a, uint32(h+a8)))
	a9 = 40
	cp = *(*int32)(unsafe.Add(a, uint32(h+a9)))
	*(*int32)(unsafe.Add(a, uint32(i+a9))) = cp
	*(*int64)(unsafe.Add(a, uint32(i+a8))) = c1
	ba = 48
	c2 = *(*int64)(unsafe.Add(a, uint32(h+ba)))
	bb = 56
	cq = *(*int32)(unsafe.Add(a, uint32(h+bb)))
	*(*int32)(unsafe.Add(a, uint32(i+bb))) = cq
	*(*int64)(unsafe.Add(a, uint32(i+ba))) = c2
	bc = -64
	bd = h - bc
	if bd != U+aV {
		h = bd
		i = i - bc
		goto ab
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if cr&8 != 0 {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+100))
	be = Fn9485(m, cs*24-ct<<2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = bf * 24
	cv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = cv << 2
	bh = bg - W
	if bh != 0 {
		goto ac
	}
ad:
	bi = be - W
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	if bf == 0 {
		goto e
	}
	I = bi
	bj = bg
ae:
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	x = *(*int32)(unsafe.Add(a, _consts[64]))
	bk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 40 <= uint32(bk-X) {
		goto af
	}
	bl = 56
	bm = bk - x
	if uint32(bm) <= uint32(bl) {
		goto ag
	}
	Y = bm
ah:
	p = Fn9485(m, Y)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int32)(unsafe.Add(a, _consts[64])) = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + Y
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 56
	d = p + 16
ai:
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	c3 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d))) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d
	Fn11375(m, d+24)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cz == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 8 <= uint32(bn-Z) {
		goto aj
	}
	bo = 24
	bp = bn - y
	if uint32(bp) <= uint32(bo) {
		goto ak
	}
	aa = bp
al:
	q = Fn9485(m, aa)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, _consts[64])) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + aa
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 24
	ab = q + 16
am:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ab
	cB = *(*int32)(unsafe.Add(a, uint32(u)+36))
	c8 = *(*int64)(unsafe.Add(a, uint32(cB)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = c8
	bq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != 0 {
		goto an
	}
	bx = bq
ao:
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[64]))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 160 <= uint32(bz-ae) {
		goto ap
	}
	bA = 176
	bB = bz - A
	if uint32(bB) <= uint32(bA) {
		goto aq
	}
	af = bB
ar:
	s = Fn9485(m, af)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[64])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = s + af
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 176
	k = s + 16
as:
	base.MemoryCopy(m, k, by, int32(156))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bC
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	cF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = k
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cG & -129
f:
	bD = 24
	bE = bj - bD
	if bE != 0 {
		I = I + bD
		bj = bE
		goto ae
	}
e:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if cH&8 != 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bF = Fn9485(m, cI*24-cJ<<2)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bH = bG * 24
	cL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ag = cL << 2
	bI = bH - ag
	if bI != 0 {
		goto at
	}
au:
	bJ = bF - ag
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	if bG == 0 {
		goto g
	}
	J = bJ
	bK = bH
av:
	B = *(*int32)(unsafe.Add(a, uint32(J)))
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 40 <= uint32(bL-ah) {
		goto aw
	}
	bM = 56
	bN = bL - C
	if uint32(bN) <= uint32(bM) {
		goto ax
	}
	ai = bN
ay:
	t = Fn9485(m, ai)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, _consts[64])) = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + ai
	*(*int32)(unsafe.Add(a, uint32(t))) = t + 56
	l = t + 16
az:
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	c9 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dd
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = b
	bO = 24
	bP = bK - bO
	if bP != 0 {
		J = J + bO
		bK = bP
		goto av
	}
g:
	return b
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 336
	b = K
	goto k
i:
	L = ak
	goto j
a:
	return 0
l:
	bT = Fn11877(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	an = bT
	goto m
n:
	ax = O
	ay = N
	goto p
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	base.MemoryCopy(m, aH, b3+Q, aK)
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 160
	c = R
	goto x
v:
	S = aO
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	goto X
Y:
	a3 = U
	a4 = T
	goto aa
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, be, cw+W, bh)
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 40
	d = X
	goto ai
ag:
	Y = bl
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 8
	ab = Z
	goto am
ak:
	aa = bo
	goto al
an:
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 160 <= uint32(bs-ac) {
		goto aA
	}
	bt = 176
	bu = bs - z
	if uint32(bu) <= uint32(bt) {
		goto aB
	}
	ad = bu
aC:
	r = Fn9485(m, ad)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, _consts[64])) = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + ad
	*(*int32)(unsafe.Add(a, uint32(r))) = r + 176
	j = r + 16
aD:
	base.MemoryCopy(m, j, br, int32(156))
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	bw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(bw))) = j
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cD & -129
	bx = bw
	goto ao
aA:
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 160
	j = ac
	goto aD
aB:
	ad = bt
	goto aC
ap:
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 160
	k = ae
	goto as
aq:
	af = bA
	goto ar
at:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	base.MemoryCopy(m, bF, cM+ag, bI)
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 40
	l = ah
	goto az
ax:
	ai = bM
	goto ay
}
func Fn11928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, cl, b, aC, aD, cm, cn, e, x, U, V, aE, aF, y, aG, aH int32
	var co, W, X, z, aI, aJ, aK, aL, aM, cp, cq, cr, i, cs, ct, j int32
	var cu, aN, cv, A, Y, cw, aO, c, cx, aP, aQ, cy, cz, cA, cB, Z int32
	var aR, aS, aT, n, cC, aU, aV, o, cD, aW, aX, aY, cE, aZ, f, cF int32
	var a0, a1, cG, cH, cI, cJ, cK, a2, g, cL, a3, a4, a5, cM, cN, p int32
	var cO, cP, aa, a6, a7, a8, q, cQ, a9, ba, d, cR, cS, cT, cU, ab int32
	var bb, ac, bc, ad, cV, bd, cW, cX, r, be, B, ae, C, cY, D, cZ int32
	var c0, bf, c1, bg, E, bh, s, af, c2, bi, c3, bj, k, ag, bk, bl int32
	var bm, F, c4, bn, c5, bo, bp, bq, br, c6, G, ah, bs, bt, c7, H int32
	var bu, ai, bv, aj, c8, ak, c9, bw, da, t, bx, by, bz, u, db, dc int32
	var bA, dd, bB, bC, de, al, am, df, dg, bD, dh, bE, bF, bG, di, dj int32
	var dk, bH, I, an, bI, ao, dl, ap, dm, bJ, dn, J, bK, bL, bM, aq int32
	var do, dp, bN, dq, bO, bP, dr, ds, bQ, K, ar, bR, as, dt, at, du int32
	var bS, dv, L, bT, bU, bV, au, dw, dx, bW, dy, bX, bY, dz, dA, bZ int32
	var N, av, b0, aw, dB, ax, dC, b1, dD, b2, O, b3, b4, P, dE, dF int32
	var b5, dG, b6, b7, dH, b8, ay, b9, Q, dI, dJ, ca, dK, cb, cc, dL int32
	var az, l, dM, R, cd, dN, dO, ce, dP, v, cf, aA, cg, aB, dQ, ch int32
	var dR, w, ci, S, cj, ck, dS, h int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	_, _, _ = cy, cH, cM
	T = 0
	cl = m.G0
	b = cl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	aC = 48
	aD = Fn27929(m, b+aC, 23228768, aC, 8, 8672)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aD != 0 {
		goto g
	}
	e = 8867199
h:
	x = 6
	U = T
i:
	V = 1
	aE = int32(uint32(x+U+V) >> (uint(V) % 32))
	aF = x - V
	if uint32(aE) < uint32(aF) {
		goto j
	}
	y = aF
k:
	aG = y << 3
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[66])))
	if l2 < aH {
		goto l
	}
	if aH < l2 {
		W = x
		X = y
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[67])))
	z = co
m:
	aI = *(*int32)(unsafe.Add(a, _consts[41]))
	aJ = *(*int32)(unsafe.Add(a, _consts[68]))
	if aJ == 0 {
		goto n
	}
	aL = aJ
o:
	if uint32(aI) <= 76 {
		goto p
	}
	aM = 0
q:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[69]))))
	cq = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	cr = Fn27816(m, cp+24457136, cq)
	a = m.M
	i = Fn9515(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+360)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(l1)+364)) = 0
	j = l1 + 364
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cu != 2 {
		goto r
	}
	d = T
s:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn11911(m, b+40, cR, l2, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cT != 0 {
		goto t
	}
	if i != 0 {
		goto u
	}
v:
	S = -1
	if d == 0 {
		h = S
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cj&64 != 0 {
		h = S
		goto b
	}
	if cj&128 == 0 {
		ck = S
		goto d
	}
	Fn27978(m, d)
	a = m.M
	h = S
b:
	m.G0 = b + 80
	return h
a:
	return 0
g:
	cn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	e = cn
	goto h
w:
	z = 0
	goto m
c:
	if W != X {
		x = W
		U = X
		goto i
	}
	goto w
j:
	y = aE
	goto k
l:
	W = y
	X = U
	goto c
n:
	aK = 25709480
	*(*int32)(unsafe.Add(a, _consts[68])) = aK
	aL = aK
	goto o
p:
	aM = aI
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	cv = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	A = 0
	Y = Fn7548(m, aN+16, cv, A, 3, A, A, A)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aO = Fn27955(m, e)
	a = m.M
	c = Fn9436(m, aO+139)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aP = aO + 119
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aQ = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	cy = Fn9111(m, aQ, aP, 23238752, b+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = Fn27955(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cB
	Z = c
x:
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aR != 0 {
		Z = aR
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if aS != 0 {
		goto y
	}
	aT = j
z:
	*(*int32)(unsafe.Add(a, uint32(aT))) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = Z
	n = Fn9436(m, 20)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 347
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 23238880
	*(*int64)(unsafe.Add(a, uint32(n))) = 4294967296
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if aU != 0 {
		goto A
	}
	aV = j
B:
	*(*int32)(unsafe.Add(a, uint32(aV))) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = n
	o = Fn9436(m, 20)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 23239228
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if aW != 0 {
		goto C
	}
	aX = j
D:
	*(*int32)(unsafe.Add(a, uint32(aX))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = o
	aY = Fn27955(m, z)
	a = m.M
	if l2 == 413 {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cK = Fn27955(m, e)
	a = m.M
	a2 = aY + cJ + cK
	g = Fn9436(m, a2+24)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a3 = a2 + 4
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	a4 = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + a5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	cM = Fn9111(m, a4, a3, z, b+a5)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	p = g
F:
	cO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cP = Fn27955(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cP
	aa = p
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a6 != 0 {
		aa = a6
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if a7 != 0 {
		goto H
	}
	a8 = j
I:
	*(*int32)(unsafe.Add(a, uint32(a8))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = aa
	q = Fn9436(m, 20)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 14
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 23239242
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967296
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if a9 != 0 {
		goto J
	}
	ba = j
K:
	*(*int32)(unsafe.Add(a, uint32(ba))) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = q
	d = Y
	goto s
y:
	aT = aS
	goto z
A:
	aV = aU
	goto B
C:
	aX = aW
	goto D
E:
	cE = Fn27955(m, e)
	a = m.M
	aZ = cE + aY
	f = Fn9436(m, aZ+32)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a0 = aZ + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	a1 = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	cG = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	cH = Fn9111(m, a1, a0, z, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	p = f
	goto F
H:
	a8 = a7
	goto I
J:
	ba = a9
	goto K
d:
	Fn9438(m, d)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	h = ck
	goto b
t:
	Fn11912(m, b+40, 1, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ab == 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = bb + 25
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ac) < uint32(bc) {
		r = ac
		be = bb
		B = ab
		ae = bc
		goto M
	}
	ad = ac
N:
	Fn11737(m, b+40, ad)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = ad
	be = cW
	B = bd
	ae = cX
M:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	C = be + B
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(C)+40)) = uint8(cY)
	dT = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = dT
	dU = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = dV
	D = r + 40
	if uint32(ae) <= uint32(D) {
		goto O
	}
	bg = r
	E = B
	bh = ae
P:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	s = bg + E
	dW = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dZ
	d0 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = d0
	af = r + 56
	if uint32(bh) <= uint32(af) {
		goto Q
	}
	bj = D
	k = E
R:
	ag = 0
	bk = bj + k
	d1 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = d2
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = af
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl != 0 {
		goto S
	}
	br = ag
T:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(c6)
	G = br
	ah = ag
U:
	bs = 10
	bt = base.I32_div_u_s(G, bs)
	c7 = G - bt*bs | 48
	*(*uint8)(unsafe.Add(a, uint32(ah+b+78))) = uint8(c7)
	H = ah - 1
	if 9 < uint32(G) {
		G = bt
		ah = H
		goto U
	}
	bu = 0
	ai = bu - H
	if k == bu {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = bv - H
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aj) < uint32(c8) {
		t = aj
		bx = bv
		by = k
		goto W
	}
	ak = aj
X:
	Fn11737(m, b+40, ak)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	da = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	t = ak
	bx = da
	by = bw
W:
	if ai != 0 {
		goto Y
	}
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = t
	u = t + 2
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(db) <= uint32(u) {
		goto aa
	}
	bB = bz
	bC = t
ab:
	de = 2573
	*(*uint16)(unsafe.Add(a, uint32(bB+bC)+16)) = uint16(de)
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = u
	if l2 == 405 {
		goto ac
	}
	ay = u
	b9 = al
ad:
	Q = ay + 2
	dI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(dI) <= uint32(Q) {
		goto ae
	}
	cb = b9
	cc = ay
af:
	dL = 2573
	*(*uint16)(unsafe.Add(a, uint32(cc+cb)+16)) = uint16(dL)
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = Q
	l = Fn9436(m, 20)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az + 16
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	R = l
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if cd != 0 {
		R = cd
		goto ag
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if dO == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = l
	if i != 0 {
		goto aj
	}
	ce = 9138219
ak:
	Fn11931(m, l1, l2, ce)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1023 < v {
		goto e
	}
	cf = l0 + 4108
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	cg = cf + aA<<2
	if aA != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(cg))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = aA + 1
e:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
	if dR < v {
		goto an
	}
ao:
	if i != 0 {
		goto ap
	}
aq:
	w = 0
	if d == w {
		h = w
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ci&64 != 0 {
		h = w
		goto b
	}
	if ci&128 == 0 {
		ck = w
		goto d
	}
	Fn27978(m, d)
	a = m.M
	h = w
	goto b
L:
	ad = 25
	goto N
O:
	Fn11737(m, b+40, D)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = c1
	E = bf
	bh = c0
	goto P
Q:
	Fn11737(m, b+40, af)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = c3
	k = bi
	goto R
S:
	bm = ag
	F = bl
ar:
	c4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	switch c4 {
	case 0:
		bn = 16
		goto f
	case 1:
		goto as
	default:
		bo = 0
	}
at:
	bp = bm + bo
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if bq != 0 {
		bm = bp
		F = bq
		goto ar
	}
	br = bp
	goto T
f:
	c5 = *(*int32)(unsafe.Add(a, uint32(F+bn)))
	bo = c5
	goto at
as:
	bn = 12
	goto f
V:
	ak = ai
	goto X
Y:
	base.MemoryCopy(m, bx+by+16, H+b+79, ai)
	goto Z
aa:
	Fn11737(m, b+40, u)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bB = bA
	bC = dd
	goto ab
ac:
	am = t + 9
	df = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(df) <= uint32(am) {
		goto au
	}
	bE = al
	bF = u
av:
	bG = bF + bE
	di = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(bG)+19)) = di
	dj = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dk)+12)) = am
	bH = *(*int32)(unsafe.Add(a, _consts[86]))
	I = Fn27955(m, bH)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if an != 0 {
		goto aw
	}
	ap = I
ax:
	Fn11737(m, b+40, ap)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dn = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	J = ap
	bK = bJ
	bL = dn
ay:
	if I != 0 {
		goto az
	}
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = J
	aq = J + 2
	do = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(do) <= uint32(aq) {
		goto aB
	}
	bO = bM
	bP = J
aC:
	dr = 8236
	*(*uint16)(unsafe.Add(a, uint32(bP+bO)+16)) = uint16(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = aq
	bQ = *(*int32)(unsafe.Add(a, _consts[87]))
	K = Fn27955(m, bQ)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ar != 0 {
		goto aD
	}
	at = K
aE:
	Fn11737(m, b+40, at)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	L = at
	bT = bS
	bU = dv
aF:
	if K != 0 {
		goto aG
	}
aH:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = L
	au = L + 2
	dw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(dw) <= uint32(au) {
		goto aI
	}
	bX = bV
	bY = L
aJ:
	dz = 8236
	*(*uint16)(unsafe.Add(a, uint32(bY+bX)+16)) = uint16(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(dA)+12)) = au
	bZ = *(*int32)(unsafe.Add(a, _consts[88]))
	N = Fn27955(m, bZ)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av != 0 {
		goto aK
	}
	ax = N
aL:
	Fn11737(m, b+40, ax)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = b1
	O = ax
	b3 = dD
aM:
	if N != 0 {
		goto aN
	}
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = O
	P = O + 2
	dE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(dE) <= uint32(P) {
		goto aP
	}
	b6 = b4
	b7 = O
aQ:
	dH = 2573
	*(*uint16)(unsafe.Add(a, uint32(b7+b6)+16)) = uint16(dH)
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = P
	ay = P
	b9 = b8
	goto ad
au:
	Fn11737(m, b+40, am)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bE = bD
	bF = dh
	goto av
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = bI + I
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ao) < uint32(dl) {
		J = ao
		bK = an
		bL = bI
		goto ay
	}
	ap = ao
	goto ax
az:
	base.MemoryCopy(m, bK+bL+16, bH, I)
	goto aA
aB:
	Fn11737(m, b+40, aq)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dq = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bO = bN
	bP = dq
	goto aC
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = bR + K
	dt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(as) < uint32(dt) {
		L = as
		bT = ar
		bU = bR
		goto aF
	}
	at = as
	goto aE
aG:
	base.MemoryCopy(m, bT+bU+16, bQ, K)
	goto aH
aI:
	Fn11737(m, b+40, au)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dy = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = bW
	bY = dy
	goto aJ
aK:
	b0 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = b0 + N
	dB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(aw) < uint32(dB) {
		b2 = av
		O = aw
		b3 = b0
		goto aM
	}
	ax = aw
	goto aL
aN:
	base.MemoryCopy(m, b2+b3+16, bZ, N)
	goto aO
aP:
	Fn11737(m, b+40, P)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = b5
	b7 = dG
	goto aQ
ae:
	Fn11737(m, b+40, Q)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dK = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = ca
	cc = dK
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = R
	goto ai
aj:
	ce = i
	goto ak
al:
	aB = cf
aR:
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dQ == v {
		goto e
	}
	ch = aB + 4
	if uint32(ch) < uint32(cg) {
		aB = ch
		goto aR
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = v
	goto ao
ap:
	Fn27978(m, i)
	a = m.M
	goto aq
u:
	Fn27978(m, i)
	a = m.M
	goto v
}
func Fn12300(m *base.Module, l0 int32) {
	a := m.M
	var bf, b, u, ak, al, am, bg, an, bh, bi, ao, ap, bj, aq, ar, as int32
	var at, v, bk, au, av, w, h, T, aw, ax, bl, x, U, y, z, ay int32
	var bm, bn, bo, bp, bq, c, br, bs, az, V, W, aA, bt, aB, A, bu int32
	var X, bv, bw, bx, B, aC, by, Y, bz, aD, bA, bB, C, D, aE, aF int32
	var aG, bC, aH, bD, bE, bF, bG, E, bH, bI, p, bJ, F, aI, aJ, aK int32
	var bK, aL, bL, bM, bN, bO, G, bP, bQ, q, bR, bS, bT, aM, Z, g int32
	var aN, bU, bV, bW, aO, H, aa, I, J, aP, bX, bY, bZ, b0, b1, aQ int32
	var d, aR, K, L, ab, N, aS, b2, b3, b4, b5, b6, b7, k, f, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, aT, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, l, i, cz, cA, aU int32
	var cB, aV, cC, cD, cE, cF, cG, aW, cH, aX, cI, cJ, cK, cL, r, cM int32
	var cN, cO, cP, cQ, cR, n, j, cS, cT, aY, cU, aZ, cV, cW, cX, cY int32
	var cZ, a0, c0, a1, c1, c2, c3, c4, s, c5, c6, c7, c8, c9, da, db int32
	var a2, ac, a3, ad, dc, dd, de, t, a4, e, a5, O, ae, P, Q, a6 int32
	var df, dg, dh, di, dj, dk, o, R, dl, dm, a7, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, a8, dx, dy, a9, af, ba, ag, dz, dA, dB, dC int32
	var bb, ah, bc, ai, dD, dE, bd, aj, be, S, dF, dG, dH int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bh, bp, bF, bN, bU, b0, b5, ck, cm, ct, cD, cJ, cW, c2, dd, di
	_, _, _ = dp, dA, dG
	bf = m.G0
	b = bf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -2
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(u)+16))
	al = 5
	am = ak + al
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = am
	bg = *(*int32)(unsafe.Add(a, uint32(u)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bg + al
	an = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+5)))
	if an != 0 {
		goto z
	}
	bh = Fn12331(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = ap
	ar = ao
	as = bj
A:
	at = as&255 - 9
	if uint32(at) <= 23 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 9345753
	v = 0
	Fn12326(m, l0, 1, 65, 3, v, v, v, v, 8580213, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	au = v
	av = 0
D:
	w = aq
	h = ar
	T = av
	aw = au
t:
	if T == 0 {
		goto E
	}
	x = w
	U = w
	y = aw
F:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if z == 32 {
		goto g
	}
	if 2 <= uint32((z-9)&255) {
		goto G
	}
	if z != 10 {
		goto g
	}
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ay
	bm = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bm + ay
H:
	bd = y + 1
	if bd < y {
		goto I
	}
	aj = bd
J:
	be = 1
	S = x + be
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dF != 0 {
		x = S
		U = U + be
		y = aj
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	dG = Fn12331(m, l0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	w = S
	T = 0
	aw = aj
	goto t
K:
	au = 0
	av = 1
	goto D
z:
	aq = am
	ar = u
	as = an
	goto A
a:
	return
B:
	if int32(1)<<(uint(at)%32)&8388627 != 0 {
		goto K
	}
	goto C
E:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	w = bl
	h = ax
	T = 1
	goto t
g:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dE + 1
	goto H
L:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	if y < 5 {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+52)))
	if bn&64 != 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 249 < bo-U {
		goto h
	}
	bp = Fn12331(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
h:
	c = Fn12280(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if c == 0 {
		goto M
	}
	az = 9210684
	if c == az {
		goto N
	}
	if c == 0 {
		goto O
	}
	V = c
	W = az
P:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aA != bt {
		goto Q
	}
	aB = 1
	if aA != 0 {
		V = V + aB
		W = W + aB
		goto P
	}
	A = 1
i:
	if A != 0 {
		goto j
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if bu&2 != 0 {
		goto R
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bw != 49 {
		goto u
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bx != 46 {
		goto u
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	aC = 1
	Fn12326(m, l0, aC, 97, aC, c, B, B, B, 9345356, b+32)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aD != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
U:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aF = aE - 9
	if int32(1)<<(uint(aF)%32)&8388627 != 0 {
		goto V
	}
	aG = 0
W:
	if aG == 0 {
		goto X
	}
Y:
	Fn12281(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bJ == 0 {
		q = p
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aJ = aI - 9
	if int32(1)<<(uint(aJ)%32)&8388627 != 0 {
		goto Z
	}
	aK = 0
aa:
	if aK != 0 {
		q = p
		goto k
	}
	if aI != 63 {
		goto v
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bK != 62 {
		goto v
	}
	aL = 2
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F + aL
	bL = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bL + aL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if bM != 0 {
		goto c
	}
	bN = Fn12331(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
G:
	if z != 13 {
		goto L
	}
	goto g
M:
	Fn12329(m, l0, 96, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto U
N:
	A = 1
	goto i
O:
	A = 0
	goto i
Q:
	A = 0
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = 0
	Fn12326(m, l0, 1, 108, 3, c, X, X, X, 9345356, b - -64)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Y = 0
	Fn12326(m, l0, 1, 108, 3, c, Y, Y, Y, 9345356, b+48)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto j
S:
	bA = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[bA].(func(*base.Module, int32))(m, aD)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto T
V:
	aG = base.B2i32(uint32(aF) <= 23)
	goto W
X:
	if aE != 63 {
		goto w
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if bC != 62 {
		goto w
	}
	aH = 2
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = D + aH
	bD = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = bD + aH
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if bE != 0 {
		goto c
	}
	bF = Fn12331(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9319967
	E = 0
	Fn12326(m, l0, 1, 65, 3, E, E, E, E, 8580213, b+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto Y
k:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+52)))
	if bR&64 != 0 {
		goto x
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if 249 < bS-bT {
		goto x
	}
	aM = 0
ab:
	Z = aM
	g = q
	aN = 0
y:
	if Z == 0 {
		goto ac
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = aO
	aa = aO
	I = aN
ad:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J == 32 {
		goto l
	}
	if 2 <= uint32((J-9)&255) {
		goto ae
	}
	if J != 10 {
		goto l
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aP
	bX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bX + aP
af:
	bb = I + 1
	if bb < I {
		goto ag
	}
	ah = bb
ah:
	bc = 1
	ai = H + bc
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dD != 0 {
		H = ai
		aa = aa + bc
		I = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ai
	Z = 0
	aN = ah
	goto y
Z:
	aK = base.B2i32(uint32(aJ) <= 23)
	goto aa
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9319967
	G = 0
	Fn12326(m, l0, 1, 65, 3, G, G, G, G, 8580213, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = bQ
	goto k
x:
	aM = 1
	goto ab
ac:
	bU = Fn12331(m, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = 1
	g = bW
	goto y
l:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dC + 1
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	if I < 5 {
		goto m
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+52)))
	if bY&64 != 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if 249 < bZ-aa {
		goto m
	}
	b0 = Fn12331(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
m:
	aQ = 0
aj:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = aR
	L = aQ
	ab = aR
ak:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if N == 32 {
		goto n
	}
	if 2 <= uint32((N-9)&255) {
		goto al
	}
	if N != 10 {
		goto n
	}
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aS
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b2 + aS
am:
	a2 = L + 1
	if a2 < L {
		goto an
	}
	ac = a2
ao:
	a3 = 1
	ad = K + a3
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dc != 0 {
		K = ad
		L = ac
		ab = ab + a3
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	dd = Fn12331(m, l0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aQ = ac
	goto aj
ae:
	if J != 13 {
		goto ai
	}
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	a4 = 0
ap:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = a5
	ae = a5
	P = a4
aq:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if Q == 32 {
		goto o
	}
	if 2 <= uint32((Q-9)&255) {
		goto ar
	}
	if Q != 10 {
		goto o
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a6
	df = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = df + a6
as:
	a9 = P + 1
	if a9 < P {
		goto at
	}
	af = a9
au:
	ba = 1
	ag = O + ba
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dz != 0 {
		O = ag
		ae = ae + ba
		P = af
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	dA = Fn12331(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	a4 = af
	goto ap
n:
	db = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = db + 1
	goto am
av:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	if L < 5 {
		k = d
		goto p
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if b3&64 != 0 {
		k = d
		goto p
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 249 < b4-ab {
		k = d
		goto p
	}
	b5 = Fn12331(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = b7
p:
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b8 != 115 {
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b9 != 116 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ca != 97 {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if cb != 110 {
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cc != 100 {
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if cd != 97 {
		goto b
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if ce != 108 {
		goto b
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if cf != 111 {
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if cg != 110 {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ch != 101 {
		goto b
	}
	aT = 10
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = f + aT
	ci = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ci + aT
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if cj == 0 {
		goto aw
	}
ax:
	cm = Fn12249(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if cq != 61 {
		goto ay
	}
	Fn12334(m, l0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn12249(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	switch cx - 34 {
	case 0:
		goto az
	default:
	case 5:
		goto aA
	}
	Fn12329(m, l0, 33, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
b:
	t = -2
	goto d
al:
	if N != 13 {
		goto av
	}
	goto n
aw:
	ck = Fn12331(m, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto ax
ay:
	Fn12329(m, l0, 75, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	t = -2
	goto d
az:
	Fn12334(m, l0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch cS - 110 {
	case 0:
		goto aB
	default:
	case 11:
		goto aC
	}
q:
	Fn12329(m, l0, 78, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	s = -2
e:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+16))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if c7 != 34 {
		goto aD
	}
	Fn12334(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	t = s
	goto d
aA:
	Fn12334(m, l0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch cz - 110 {
	case 0:
		goto aE
	default:
	case 11:
		goto aF
	}
r:
	Fn12329(m, l0, 78, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	r = -2
f:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if cO != 39 {
		goto aG
	}
	Fn12334(m, l0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	t = r
	goto d
aF:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cF != 101 {
		goto r
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cG != 115 {
		goto r
	}
	aW = 3
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i + aW
	cH = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cH + aW
	aX = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if cI != 0 {
		r = aX
		goto f
	}
	cJ = Fn12331(m, l0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	r = aX
	goto f
aE:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cA != 111 {
		goto r
	}
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i + aU
	cB = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cB + aU
	aV = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cC != 0 {
		r = aV
		goto f
	}
	cD = Fn12331(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	r = aV
	goto f
aG:
	Fn12329(m, l0, 34, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	t = r
	goto d
aC:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cY != 101 {
		goto q
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cZ != 115 {
		goto q
	}
	a0 = 3
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j + a0
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = c0 + a0
	a1 = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if c1 != 0 {
		s = a1
		goto e
	}
	c2 = Fn12331(m, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	s = a1
	goto e
aB:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cT != 111 {
		goto q
	}
	aY = 2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j + aY
	cU = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cU + aY
	aZ = 0
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if cV != 0 {
		s = aZ
		goto e
	}
	cW = Fn12331(m, l0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	s = aZ
	goto e
aD:
	Fn12329(m, l0, 34, 0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	t = s
	goto d
an:
	ac = 2147483647
	goto ao
o:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dy + 1
	goto as
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	if P < 5 {
		o = e
		goto s
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if dg&64 != 0 {
		o = e
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 249 < dh-ae {
		o = e
		goto s
	}
	di = Fn12331(m, l0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = dk
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch dl - 62 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
aK:
	Fn12329(m, l0, 57, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
aL:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < du {
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if a8 == 0 {
		goto c
	}
	Fn12334(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if a8 != 62 {
		goto aL
	}
	goto c
ar:
	if Q != 13 {
		goto aH
	}
	goto o
aI:
	Fn12329(m, l0, 57, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn12334(m, l0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
aJ:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if dm != 62 {
		goto aK
	}
	a7 = 2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R + a7
	dn = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = dn + a7
	do = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if do != 0 {
		goto c
	}
	dp = Fn12331(m, l0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
at:
	af = 2147483647
	goto au
ag:
	ah = 2147483647
	goto ah
I:
	aj = 2147483647
	goto J
}
func Fn12597(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, n, G, H, I, y, J, g, K, L, o, N, O, h, P int32
	var Q, p, q, R, S, r, b, T, c, U, z, V, W, X, s, t int32
	var Y, Z, i, aa, ab, u, v, ac, ad, w, d, ae, e, af, A, ag int32
	var ah, j, B, k, f, C, x, D, l, ai int32
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto m
	}
	n = -1
	if l0 == 0 {
		k = n
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		k = n
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto a
	}
n:
	y = Fn12183(m, l0, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	if y < 0 {
		k = n
		goto b
	}
	if y != 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		goto a
	}
	o = 0
	if g == o {
		h = o
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if N&3 != 0 {
		h = o
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = O
h:
	if uint32(h) <= 2147483646 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	l = -1
f:
	ai = m.G0
	m.G0 = ai + 32
	return l
m:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = f + C
	if base.B2i32(C < 0)^base.B2i32(x < f) != 0 {
		goto p
	}
	D = x
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	l = f
	goto f
b:
	l = k
	goto f
i:
	if j == -1 {
		goto r
	}
	B = 0 - j
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	k = j
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	if s == t {
		i = t
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if Y&3 != 0 {
		i = t
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+8))
	i = Z
j:
	if uint32(i) <= 2147483646 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	l = -1
	goto f
e:
	return 0
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 0
	if p == q {
		r = q
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if R&3 != 0 {
		r = q
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	r = S
k:
	b = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, r, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if b < 0 {
		j = b
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U&3 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(z) < uint32(b) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z - b
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + b
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W - b
c:
	f = b
	goto g
t:
	f = 0
	goto g
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	if u == v {
		w = v
		goto l
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if ac&3 != 0 {
		w = v
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	w = ad
l:
	d = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, ab, w, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	if d < 0 {
		j = d
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if af&3 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(A) < uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A - d
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + d
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah - d
d:
	f = d
	goto g
r:
	B = 1546
	goto s
p:
	D = x>>31 ^ -2147483648
	goto q
}
func Fn14822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, ds, t, dt, du, dv, dw, bx, dx, dy, by, bz, dz, dA, dB, S int32
	var dC, dD, ac, dE, u, dF, dG, dH, dI, dJ, bA, ad, ae, af, dK, bB int32
	var dL, ag, T, bC, bD, bE, ah, bF, bG, ai, aj, bH, bI, ak, al, bJ int32
	var am, an, bK, ao, ap, bL, bM, bN, bO, bP, bQ, bR, bS, dM, aq, bT int32
	var bU, ar, bV, as, at, bW, au, av, bX, aw, ax, bY, bZ, ay, dN, dO int32
	var az, dP, b0, b1, b2, b3, dQ, dR, aA, dS, aB, b4, b5, b6, b7, x int32
	var aC, s, I, aD, aE, aF, aG, y, d, dT, e, dU, b, dV, c, dW int32
	var D, b8, E, z, J, aH, b9, dX, dY, F, aI, aJ, aK, dZ, ca, d0 int32
	var aL, U, cb, cc, cd, aM, ce, cf, aN, aO, cg, ch, aP, aQ, ci, aR int32
	var aS, cj, aT, aU, ck, cl, cm, cn, co, cp, cq, cr, d1, aV, cs, ct int32
	var aW, cu, aX, aY, cv, aZ, a0, cw, a1, a2, cx, cy, A, cz, B, cA int32
	var d2, cB, cC, cD, d3, cE, cF, cG, a3, cH, C, V, d4, d5, a4, d6 int32
	var cI, d7, d8, cJ, d9, cK, v, ea, W, cL, a5, eb, cM, cN, ec, ed int32
	var ee, cO, ef, eg, K, cP, a6, eh, a7, L, X, a8, a9, ba, bb, cQ int32
	var ei, ej, cR, ek, el, cS, cT, cU, bc, em, en, Y, eo, ep, eq, cV int32
	var er, es, bd, cW, cX, cY, et, G, N, f, eu, cZ, c0, be, bf, c1 int32
	var bg, bh, c2, ev, c3, bi, ew, c4, c5, c6, ex, ey, bj, ez, w, p int32
	var eA, Z, bk, bl, c7, eB, eC, eD, eE, eF, c8, eG, eH, eI, bm, bn int32
	var c9, eJ, eK, eL, eM, da, eN, db, eO, eP, bo, aa, bp, eQ, eR, bq int32
	var H, O, P, dc, eS, eT, ab, eU, eV, br, eW, dd, de, eX, eY, df int32
	var eZ, dg, e0, e1, dh, e2, e3, di, e4, dj, e5, e6, Q, R, dk, bs int32
	var bt, e7, e8, e9, fa, q, r, dl, g, i, j, h, k, l, n, fb int32
	var fc, fd, dm, dn, bu, fe, do, ff, dp, dq, bv, fg, dr, fh, fi, bw int32
	_ = dX
	o = 0
	ds = m.G0
	t = ds - 16
	m.G0 = t
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == o {
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if dw == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l3 != 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	if l2 == bx {
		goto f
	}
	dx = Fn14821(m, l0, l1, l2, 0, l6)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bw = dx
m:
	m.G0 = t + 16
	return bw
b:
	Fn14787(m, i)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn15841(m, l, 8976224, 813)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	Fn15841(m, n, 8976224, 814)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if h != 0 {
		goto t
	}
u:
	if g != 0 {
		goto v
	}
w:
	Fn15841(m, k, 8976224, 829)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bw = j
	goto m
g:
	y = l3 + I
	d = Fn15743(m, y, 4, 8976224, 542)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	e = Fn15743(m, y, 4, 8976224, 543)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b = Fn15743(m, y+1, 4, 8976224, 545)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	c = Fn15743(m, y, 4, 8976224, 546)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	D = 0
	if b == D {
		goto x
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	if d == b8 {
		q = D
		r = b
		goto c
	}
	if e == 0 {
		q = D
		r = b
		goto c
	}
	if c == 0 {
		q = D
		r = b
		goto c
	}
	E = l3 + aG
	if E != 0 {
		goto y
	}
	C = o
	V = o
z:
	if I == 0 {
		G = C
		N = y
		goto h
	}
	if x == 0 {
		goto A
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cI
	if aC == cI {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(d+l3<<2))) = cK
	v = Fn14675(m, l2, cK, t+12)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(W) <= uint32(C) {
		goto C
	}
	if uint32(W) < uint32(s*I) {
		goto D
	}
	K = y
E:
	if uint32(l3) < uint32(K) {
		goto F
	}
	cY = C
G:
	Fn15841(m, v, 8976224, 678)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	G = cY
	N = K
h:
	f = Fn15743(m, V+1, 4, 8976224, 688)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	cZ = 0
	c0 = f + V<<2
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ
	if E != 0 {
		goto H
	}
	c6 = f
I:
	if c6 != c0 {
		goto J
	}
	w = 0
	p = Fn14790(m, l0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if p == 0 {
		goto K
	}
	if E != 0 {
		goto L
	}
M:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if db == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	eO = m.T0[db].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, V, f, l6)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	if G < 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	if G != 0 {
		goto N
	}
O:
	e7 = Fn14804(m, l0, l1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 != 0 {
		goto j
	}
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
n:
	x = o
	aC = b7
	s = o
	I = o
	aD = o
	aE = o
	aF = o
	aG = 0
	goto g
d:
	if l2 == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == 0 {
		goto Q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if u == 0 {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dF == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = Fn14803(m, l0, S, dH, l6)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = ae - 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dK&4 != 0 {
		goto R
	}
	if ae == 0 {
		goto S
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(dM+af<<2)))
	bT = 0
	bU = 16
	ar = int32(uint32(aq) >> (uint(bU) % 32))
	if ar != 0 {
		goto T
	}
	bV = bT
U:
	if ar != 0 {
		goto V
	}
	as = aq
W:
	at = int32(uint32(as) >> 8)
	if at != 0 {
		goto X
	}
	bW = 0
Y:
	if at != 0 {
		goto Z
	}
	au = as
aa:
	av = int32(uint32(au) >> 4)
	if av != 0 {
		goto ab
	}
	bX = 0
ac:
	if av != 0 {
		goto ad
	}
	aw = au
ae:
	ax = int32(uint32(aw) >> 2)
	if ax != 0 {
		goto af
	}
	bY = 0
ag:
	if ax != 0 {
		goto ah
	}
	bZ = aw
ai:
	ay = af<<5 | base.B2i32(aq != bT) | bV | bW | bX | bY + base.B2i32(1 < uint32(bZ))
o:
	dN = base.I32_div_u_s(ay, bA)
	dO = *(*int32)(unsafe.Add(a, uint32(u)+20))
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b0 = dP - 1
	if dO == az<<(uint(b0)%32) {
		goto aj
	}
	Fn14959(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn14960(m, 8976224, 528, 8701975)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 16, 786691, aA, aA)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b5 = aA
ak:
	b6 = 0
	g = b6
	i = b5
	j = o
	h = b6
	k = o
	l = o
	n = o
	goto b
f:
	if l2 != 0 {
		goto d
	}
	by = 1
	if l3 != by {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bx == bz {
		b7 = by
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l4)))
	dA = Fn14821(m, l0, l1, bz, dz, l6)
	a = m.M
	dB = m.ExcPending
	if dB == 0 {
		bw = dA
		goto m
	}
a:
	return 0
P:
	b7 = 1
	goto n
Q:
	Fn14959(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn14960(m, 8976224, 501, 8701975)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 16, 113, ac, ac)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	b5 = ac
	goto ak
k:
	aB = 1
	b4 = 0
	x = b4
	aC = b4
	s = o
	I = aB
	aD = aB
	aE = S
	aF = o
	aG = aB
	goto g
R:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bB {
		goto al
	}
	bR = ad
am:
	if ae != 0 {
		goto an
	}
	bS = 0
ao:
	ay = bS
	goto o
al:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = dL
	T = af
	bC = ad
	bD = bB
	bE = ad
ap:
	if T != 0 {
		goto aq
	}
	ah = -1
ar:
	bF = 0
	bG = 16
	ai = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = int32(uint32(ai) >> (uint(bG) % 32))
	if aj != 0 {
		goto as
	}
	bH = bF
at:
	bI = 0
	if aj != 0 {
		goto au
	}
	ak = ai
av:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto aw
	}
	bJ = bI
ax:
	if al != 0 {
		goto ay
	}
	am = ak
az:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto aA
	}
	bK = 0
aB:
	if an != 0 {
		goto aC
	}
	ao = am
aD:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto aE
	}
	bL = 0
aF:
	if ap != 0 {
		goto aG
	}
	bM = ao
aH:
	if T != 0 {
		goto aI
	}
	bN = bH | base.B2i32(ai != bI) | bJ | bK | bL + base.B2i32(1 < uint32(bM))
aJ:
	bO = (ah^-1)&32 + bC + bN
	bP = 1
	bQ = bD - bP
	if bQ != 0 {
		ag = ag + 4
		T = T - bP
		bC = bO
		bD = bQ
		bE = ah
		goto ap
	}
	bR = bO
	goto am
aq:
	ah = bE
	goto ar
as:
	bH = bG
	goto at
au:
	ak = aj
	goto av
aw:
	bJ = 8
	goto ax
ay:
	am = al
	goto az
aA:
	bK = 4
	goto aB
aC:
	ao = an
	goto aD
aE:
	bL = 2
	goto aF
aG:
	bM = ap
	goto aH
aI:
	bN = bF
	goto aJ
an:
	bS = bR
	goto ao
S:
	ay = 0
	goto o
T:
	bV = bU
	goto U
V:
	as = ar
	goto W
X:
	bW = 8
	goto Y
Z:
	au = at
	goto aa
ab:
	bX = 4
	goto ac
ad:
	aw = av
	goto ae
af:
	bY = 2
	goto ag
ah:
	bZ = ax
	goto ai
aj:
	b1 = 1
	b2 = dN + b1
	if uint32(b2) < uint32(az) {
		goto aK
	}
	b3 = az
aL:
	x = u
	aC = b1
	s = bA
	I = b3
	aD = o
	aE = S
	aF = int32(1) << (uint(b0) % 32)
	aG = 0
	goto g
aK:
	b3 = b2
	goto aL
c:
	dl = 0
	g = dl
	i = q
	j = dl
	h = r
	k = c
	l = d
	n = e
	goto b
x:
	q = D
	r = 0
	goto c
i:
	q = 0
	r = b
	goto c
y:
	z = D
	J = o
	aH = o
	b9 = o
aM:
	dX = base.B2i32(uint32(l3) <= uint32(J))
	if uint32(l3) <= uint32(J) {
		goto aN
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l5+z)))
	F = dY
aO:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aK = aJ - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if dZ&4 != 0 {
		goto aP
	}
	if aJ == 0 {
		goto aQ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	aV = *(*int32)(unsafe.Add(a, uint32(d1+aK<<2)))
	cs = 0
	ct = 16
	aW = int32(uint32(aV) >> (uint(ct) % 32))
	if aW != 0 {
		goto aR
	}
	cu = cs
aS:
	if aW != 0 {
		goto aT
	}
	aX = aV
aU:
	aY = int32(uint32(aX) >> 8)
	if aY != 0 {
		goto aV
	}
	cv = 0
aW:
	if aY != 0 {
		goto aX
	}
	aZ = aX
aY:
	a0 = int32(uint32(aZ) >> 4)
	if a0 != 0 {
		goto aZ
	}
	cw = 0
a0:
	if a0 != 0 {
		goto a1
	}
	a1 = aZ
a2:
	a2 = int32(uint32(a1) >> 2)
	if a2 != 0 {
		goto a3
	}
	cx = 0
a4:
	if a2 != 0 {
		goto a5
	}
	cy = a1
a6:
	A = aK<<5 | base.B2i32(aV != cs) | cu | cv | cw | cx + base.B2i32(1 < uint32(cy))
p:
	if 1999 < uint32(A) {
		B = 6
		goto e
	}
	if 799 < uint32(A) {
		B = 5
		goto e
	}
	if 299 < uint32(A) {
		B = 4
		goto e
	}
	if 69 < uint32(A) {
		B = 3
		goto e
	}
	if 19 < uint32(A) {
		goto a7
	}
	cz = 1
a8:
	B = cz
e:
	*(*int32)(unsafe.Add(a, uint32(z+d))) = B
	cA = z + b
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = 0
	if uint32(l3) <= uint32(J) {
		goto a9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l5+z)))
	cB = d2
ba:
	cC = z + e
	cD = Fn14675(m, cB, B, cC)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = cD
	if cD == 0 {
		goto i
	}
	cE = 1
	cF = int32(int64(cE<<(uint(B-cE)%32)) + int64(b9))
	cG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(aH) < uint32(cG) {
		goto bb
	}
	a3 = aH
bc:
	cH = J + 1
	if E != cH {
		z = z + 4
		J = cH
		aH = a3
		b9 = cF
		goto aM
	}
	C = a3
	V = cF
	goto z
aN:
	F = l2
	goto aO
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < ca {
		goto bd
	}
	cq = aI
be:
	if aJ != 0 {
		goto bf
	}
	cr = 0
bg:
	A = cr
	goto p
bd:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	aL = d0
	U = aK
	cb = aI
	cc = ca
	cd = aI
bh:
	if U != 0 {
		goto bi
	}
	aM = -1
bj:
	ce = 0
	cf = 16
	aN = *(*int32)(unsafe.Add(a, uint32(aL)))
	aO = int32(uint32(aN) >> (uint(cf) % 32))
	if aO != 0 {
		goto bk
	}
	cg = ce
bl:
	ch = 0
	if aO != 0 {
		goto bm
	}
	aP = aN
bn:
	aQ = int32(uint32(aP) >> 8)
	if aQ != 0 {
		goto bo
	}
	ci = ch
bp:
	if aQ != 0 {
		goto bq
	}
	aR = aP
br:
	aS = int32(uint32(aR) >> 4)
	if aS != 0 {
		goto bs
	}
	cj = 0
bt:
	if aS != 0 {
		goto bu
	}
	aT = aR
bv:
	aU = int32(uint32(aT) >> 2)
	if aU != 0 {
		goto bw
	}
	ck = 0
bx:
	if aU != 0 {
		goto by
	}
	cl = aT
bz:
	if U != 0 {
		goto bA
	}
	cm = cg | base.B2i32(aN != ch) | ci | cj | ck + base.B2i32(1 < uint32(cl))
bB:
	cn = (aM^-1)&32 + cb + cm
	co = 1
	cp = cc - co
	if cp != 0 {
		aL = aL + 4
		U = U - co
		cb = cn
		cc = cp
		cd = aM
		goto bh
	}
	cq = cn
	goto be
bi:
	aM = cd
	goto bj
bk:
	cg = cf
	goto bl
bm:
	aP = aO
	goto bn
bo:
	ci = 8
	goto bp
bq:
	aR = aQ
	goto br
bs:
	cj = 4
	goto bt
bu:
	aT = aS
	goto bv
bw:
	ck = 2
	goto bx
by:
	cl = aU
	goto bz
bA:
	cm = ce
	goto bB
bf:
	cr = cq
	goto bg
aQ:
	A = 0
	goto p
aR:
	cu = ct
	goto aS
aT:
	aX = aW
	goto aU
aV:
	cv = 8
	goto aW
aX:
	aZ = aY
	goto aY
aZ:
	cw = 4
	goto a0
a1:
	a1 = a0
	goto a2
a3:
	cx = 2
	goto a4
a5:
	cy = a2
	goto a6
a7:
	cz = 2
	goto a8
a9:
	cB = l2
	goto ba
bb:
	a3 = cG
	goto bc
A:
	if aD != 0 {
		G = C
		N = y
		goto h
	}
	Fn14959(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn14960(m, 8976224, 580, 8701975)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a4 = 0
	Fn14961(m, 16, 786691, a4, a4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	q = a4
	r = b
	goto c
B:
	Fn14959(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn14960(m, 8976224, 589, 8701975)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cJ = 0
	Fn14961(m, 16, 786691, cJ, cJ)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
C:
	cL = 2
	a5 = l3 << (uint(cL) % 32)
	*(*int32)(unsafe.Add(a, uint32(b+a5))) = v
	*(*int32)(unsafe.Add(a, uint32(a5+e))) = W
	eb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(a5+c))) = eb
	cM = l3 + 1
	*(*int32)(unsafe.Add(a, uint32(b+cM<<(uint(cL)%32)))) = 0
	G = C
	N = cM
	goto h
D:
	cN = base.I32_div_u_s(W+s-1, s)
	ec = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if !(uint32(ec) < uint32(cN)) {
		K = l3 + cN
		goto E
	}
	Fn14959(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn14960(m, 8976224, 632, 8701975)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cO = 0
	Fn14961(m, 16, 786691, cO, cO)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn15841(m, v, 8976224, 633)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
F:
	cP = 2
	a6 = l3 << (uint(cP) % 32)
	eh = *(*int32)(unsafe.Add(a, uint32(x)+16))
	a7 = b + a6
	L = a6 + e
	X = eh
	a8 = l3
	a9 = a6 + c
	ba = v
	bb = C
bC:
	if uint32(a8) < uint32(K-1) {
		goto bD
	}
	cS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(L))) = cS
	cT = cS
bE:
	cU = a7 + 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	bc = Fn15838(m, cT, 8976224, 660)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bc
	if bc == 0 {
		goto bF
	}
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if Y != 0 {
		goto bG
	}
bH:
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if eo == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = X
	if uint32(bb) < uint32(Y) {
		goto bJ
	}
	bd = bb
bK:
	cW = 4
	cX = a8 + 1
	if K != cX {
		a7 = cU
		L = L + cW
		X = X + aF<<(uint(cP)%32)
		a8 = cX
		a9 = a9 + cW
		ba = ba + s
		bb = bd
		goto bC
	}
	cY = bd
	goto G
bD:
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if !(uint32(cQ) < uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(t)+12)) = cQ - s
		cT = s
		goto bE
	}
	Fn14959(m)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	Fn14960(m, 8976224, 647, 8701975)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	cR = 0
	Fn14961(m, 16, 786691, cR, cR)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn15841(m, v, 8976224, 648)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
bF:
	Fn15841(m, v, 8976224, 662)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
bG:
	base.MemoryCopy(m, bc, ba, Y)
	goto bH
bI:
	Fn14959(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn14960(m, 8976224, 670, 8701975)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cV = 0
	Fn14961(m, 16, 786691, cV, cV)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn15841(m, v, 8976224, 671)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	q = 0
	r = b
	goto c
bJ:
	bd = Y
	goto bK
H:
	be = f
	bf = cZ
bL:
	c1 = bf << 2
	*(*int32)(unsafe.Add(a, uint32(c+c1))) = be
	bg = be
	bh = 1
bM:
	c2 = Fn14790(m, l0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c2
	if c2 == 0 {
		goto bN
	}
	bi = bg + 4
	ew = *(*int32)(unsafe.Add(a, uint32(c1+d)))
	c4 = 1
	if int32(uint32(bh)>>(uint(ew-c4)%32)) == 0 {
		bg = bi
		bh = bh + c4
		goto bM
	}
	c5 = bf + 1
	if c5 != E {
		be = bi
		bf = c5
		goto bL
	}
	c6 = bi
	goto I
bN:
	c3 = 0
	g = f
	i = c3
	j = c3
	h = b
	k = c
	l = d
	n = e
	goto b
J:
	Fn14959(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn14960(m, 8976224, 705, 8701975)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bj = 0
	Fn14961(m, 16, 786691, bj, bj)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	g = f
	i = bj
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
K:
	g = f
	i = 0
	j = w
	h = b
	k = c
	l = d
	n = e
	goto b
L:
	Z = 0
bO:
	bk = Z << 2
	bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(Z) < uint32(l3) {
		goto bP
	}
	eE = Fn14791(m, c7, aE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
bQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(bk+d)))
	if uint32(c8) < 2 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	eH = Fn14810(m, l0, p, eG, l6)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		g = f
		i = p
		j = w
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	bm = bl
	bn = 2
bR:
	c9 = bm + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	eK = *(*int32)(unsafe.Add(a, uint32(bm)))
	eL = Fn14809(m, l0, eJ, eK, p, l6)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL != 0 {
		goto bS
	}
	g = f
	i = p
	j = w
	h = b
	k = c
	l = d
	n = e
	goto b
bP:
	eB = *(*int32)(unsafe.Add(a, uint32(l4+bk)))
	eC = Fn14791(m, c7, eB)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		goto bQ
	}
	g = f
	i = p
	j = w
	h = b
	k = c
	l = d
	n = e
	goto b
q:
	da = Z + 1
	if da != E {
		Z = da
		goto bO
	}
	goto M
bS:
	if int32(uint32(bn)>>(uint(c8-1)%32)) == 0 {
		bm = c9
		bn = bn + 1
		goto bR
	}
	goto q
j:
	g = f
	i = p
	j = 1
	h = b
	k = c
	l = d
	n = e
	goto b
bT:
	if bs == 0 {
		goto j
	}
	e9 = Fn14811(m, l0, l1, l6)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		goto j
	}
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
N:
	bo = 0
	aa = 1
	bp = G
bU:
	if aa != 0 {
		goto r
	}
	eQ = Fn14810(m, l0, l1, l1, l6)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ != 0 {
		goto r
	}
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
bV:
	if bt == 0 {
		goto bT
	}
	goto O
r:
	bq = bp - 1
	if N != 0 {
		goto bW
	}
	bs = bo
	bt = aa
bX:
	if 2 <= bp {
		bo = bs
		aa = bt
		bp = bq
		goto bU
	}
	goto bV
bW:
	H = bo
	O = 0
	P = aa
	dc = N
bY:
	eS = *(*int32)(unsafe.Add(a, uint32(O+e)))
	if uint32(eS) <= uint32(bq) {
		Q = H
		R = P
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(O+b)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(eT+bq))))
	if ab == 0 {
		Q = H
		R = P
		goto l
	}
	if int32(uint32(ab)>>7)&255 != H {
		goto bZ
	}
	br = H
b0:
	eW = *(*int32)(unsafe.Add(a, uint32(O+c)))
	dd = base.I32_extend8_s(ab) >> 7
	de = *(*int32)(unsafe.Add(a, uint32(eW+(ab^dd-dd)&254<<1)))
	if P != 0 {
		goto b1
	}
	dj = 0
	e5 = Fn14809(m, l0, l1, l1, de, l6)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		g = f
		i = p
		j = dj
		h = b
		k = c
		l = d
		n = e
		goto b
	}
	Q = br
	R = dj
l:
	dk = dc - 1
	if dk != 0 {
		H = Q
		O = O + 4
		P = R
		dc = dk
		goto bY
	}
	bs = Q
	bt = R
	goto bX
bZ:
	if P != 0 {
		goto b2
	}
	eU = Fn14811(m, l0, l1, l6)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		g = f
		i = p
		j = 0
		h = b
		k = c
		l = d
		n = e
		goto b
	}
b2:
	br = base.B2i32(H == 0)
	goto b0
b1:
	eX = Fn14791(m, l1, de)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		goto b3
	}
	df = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(eZ)+208))
	if dg != 0 {
		goto b4
	}
	dh = 1
b5:
	if dh != 0 {
		Q = br
		R = df
		goto l
	}
	Fn14959(m)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	Fn14960(m, 8976224, 786, 8701975)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	di = 0
	Fn14961(m, 16, 163, di, di)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	g = f
	i = p
	j = df
	h = b
	k = c
	l = d
	n = e
	goto b
b3:
	g = f
	i = p
	j = 0
	h = b
	k = c
	l = d
	n = e
	goto b
b4:
	e0 = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l6)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dh = e0
	goto b5
t:
	dm = *(*int32)(unsafe.Add(a, uint32(h)))
	if dm != 0 {
		goto b6
	}
b7:
	Fn15841(m, h, 8976224, 821)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto u
b6:
	dn = dm
	bu = h + 4
b8:
	Fn15841(m, dn, 8976224, 819)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	if do != 0 {
		dn = do
		bu = bu + 4
		goto b8
	}
	goto b7
v:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if dp != 0 {
		goto b9
	}
s:
	Fn15841(m, g, 8976224, 827)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto w
b9:
	dq = dp
	bv = g + 4
ca:
	Fn14788(m, dq)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dr != 0 {
		dq = dr
		bv = bv + 4
		goto ca
	}
	goto s
	goto s
}
func Fn15325(m *base.Module, l0 int32) {
	a := m.M
	var ab, V, o, bp, ac, p, ad, W, ae, af, ag, ah, ai, aj int32
	var q, f, bq, br, l, X, ak, c, al, b, r, bs, s, d, t, g int64
	var bt, n, bu, u, v, h, bv, bw, w, i, bx, O, x, j, by, bz int64
	var G, y, k, am, an, e, bA, bB, ao, ap, aq, ar, as, at, bC, bD int64
	var H, au, av, aw, ax, z, bE, bF, ay, az, aA, aB, A, aC, aD, aE int64
	var aF, bG, bH, aG, aH, aI, aJ, B, C, aK, aL, aM, aN, bI, bJ, bK int64
	var aO, aP, D, aQ, aR, aS, aT, aU, aV, E, bL, bM, bN, aW, aX, aY int64
	var aZ, bO, bP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, Y, F, P, bQ, I, bf, bR, bS, bg, Z, bT, Q, bU, bh int64
	var bi, bV, J, bj, bW, bX, bk, bl, bY, K, bZ, bm, b0, bn, b1, R int64
	var b2, b3, L, b4, b5, b6, S, b7, b8, T, b9, ca, N, cb, cc, cd int64
	var U, ce, cf, bo, aa, cg, ch, ci, cj int64
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = 5
	o = 2097151
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = base.I64_extend_i32_u(int32(uint32(bp) >> 3))
	f = -683901
	bq = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	l = 16
	X = 2031616
	ak = q*f + (bq | br<<(uint(l)%64)&X)
	c = -1048576
	al = ak - c
	b = 21
	r = base.I64_extend_i32_u(int32(uint32(ab)>>(uint(V)%32))&o) + al>>(uint(b)%64)
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+49)))
	s = 7
	d = 2097151
	t = int64(uint64(bs)>>(uint(s)%64)) & d
	g = -997805
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+23))
	p = 24
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	n = 8
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	u = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = 4
	v = base.I64_extend_i32_u(int32(uint32(ad)>>(uint(W)%32)) & o)
	h = 654183
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	w = int64(uint64(base.I64_extend_i32_u(int32(uint32(ab)>>(uint(p)%32)))|bv<<(uint(n)%64)|bw<<(uint(l)%64))>>(uint(u)%64)) & d
	i = 136657
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+57)))
	O = 6
	x = int64(uint64(bx)>>(uint(O)%64)) & d
	j = 666643
	by = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	G = 1
	y = int64(uint64(base.I64_extend_i32_u(int32(uint32(ad)>>(uint(p)%32)))|by<<(uint(n)%64)|bz<<(uint(l)%64))>>(uint(G)%64)) & d
	k = 470296
	am = t*g + int64(uint64(base.I64_extend_i32_u(int32(uint32(ac)>>(uint(p)%32)))|bt<<(uint(n)%64)|bu<<(uint(l)%64))>>(uint(u)%64))&d + v*h + w*i + x*j + y*k
	an = am - c
	e = -2097152
	bA = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+21)))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	ao = t*k + (bA | bB<<(uint(l)%64)&X) + v*j + w*h
	ap = ao - c
	aq = base.I64_extend_i32_u(int32(uint32(ac)>>(uint(V)%32))&o) + t*h + v*k + w*g + y*j + int64(uint64(ap)>>(uint(b)%64))
	ar = aq - c
	as = r*f + am - an&e + ar>>(uint(b)%64)
	at = as - c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	H = 3
	af = 6
	au = base.I64_extend_i32_u(int32(uint32(ae)>>(uint(af)%32))&o) + q*g + x*i + y*f
	av = au - c
	aw = q*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(ae)>>(uint(p)%32)))|bC<<(uint(n)%64)|bD<<(uint(l)%64))>>(uint(H)%64)) + x*f + av>>(uint(b)%64)
	ax = aw - c
	z = ak - al&e + ax>>(uint(b)%64)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+15))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ay = base.I64_extend_i32_u(int32(uint32(ag)>>(uint(af)%32))&o) + w*j
	az = ay - c
	aA = t*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ag)>>(uint(p)%32)))|bE<<(uint(n)%64)|bF<<(uint(l)%64))>>(uint(H)%64)) + w*k + int64(uint64(az)>>(uint(b)%64))
	aB = aA - c
	A = aw - ax&e
	aC = ao - ap&17592183947264 + int64(uint64(aB)>>(uint(b)%64)) + r*g + z*i + A*f
	aD = aC - c
	aE = aq + r*i - ar&e + z*f + aD>>(uint(b)%64)
	aF = aE - c
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+31))
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	aG = base.I64_extend_i32_u(int32(uint32(ah)>>(uint(W)%32))&o) + t*f + v*i + q*k + x*h + y*g
	aH = aG - c
	aI = v*f + int64(uint64(base.I64_extend_i32_u(int32(uint32(ah)>>(uint(p)%32)))|bG<<(uint(n)%64)|bH<<(uint(l)%64))>>(uint(G)%64))&d + q*h + x*g + y*i + aH>>(uint(b)%64)
	aJ = aI - c
	B = au - av&e + aJ>>(uint(b)%64)
	C = aI - aJ&e
	aK = ay - az&8796090925056 + r*k + z*h + A*g + B*i + C*f
	aL = aK - c
	aM = aA - aB&9223372036852678656 + r*h + z*g + A*i + B*f + aL>>(uint(b)%64)
	aN = aM - c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+10))
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	aO = t*i + int64(uint64(bK)>>(uint(s)%64))&d + v*g + w*f + q*j + x*k + y*h + an>>(uint(b)%64)
	aP = aO - c
	D = aG - aH&e + aP>>(uint(b)%64)
	aQ = base.I64_extend_i32_u(int32(uint32(ai)>>(uint(W)%32))&o) + z*j + A*k + B*h + C*g + D*i
	aR = aQ - c
	aS = r*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(ai)>>(uint(p)%32)))|bI<<(uint(n)%64)|bJ<<(uint(l)%64))>>(uint(G)%64))&d + z*k + A*h + B*g + C*i + D*f + aR>>(uint(b)%64)
	aT = aS - c
	aU = aO - aP&e + at>>(uint(b)%64)
	aV = aU - c
	E = aV >> (uint(b) % 64)
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+7)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2))
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	aW = B*j + int64(uint64(base.I64_extend_i32_u(int32(uint32(aj)>>(uint(p)%32)))|bM<<(uint(n)%64)|bN<<(uint(l)%64))>>(uint(u)%64))&d + C*k + D*h
	aX = aW - c
	aY = A*j + int64(uint64(bL)>>(uint(s)%64))&d + B*k + C*h + D*g + aX>>(uint(b)%64)
	aZ = aY - c
	bO = int64(*(*uint16)(unsafe.Add(a, uint32(l0))))
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	a0 = D*j + (bO | bP<<(uint(l)%64)&X)
	a1 = a0 - c
	a2 = base.I64_extend_i32_u(int32(uint32(aj)>>(uint(V)%32))&o) + C*j + D*k + a1>>(uint(b)%64)
	a3 = a2 - c
	a4 = a0 - a1&e + E*j
	a5 = E*k + a2 - a3&e + a4>>(uint(b)%64)
	a6 = E*h + aW - aX&e + a3>>(uint(b)%64) + a5>>(uint(b)%64)
	a7 = aY + E*g - aZ&e + a6>>(uint(b)%64)
	a8 = E*i + aQ - aR&e + aZ>>(uint(b)%64) + a7>>(uint(b)%64)
	a9 = aS + E*f - aT&e + a8>>(uint(b)%64)
	ba = aK - aL&e + aT>>(uint(b)%64) + a9>>(uint(b)%64)
	bb = aM - aN&e + ba>>(uint(b)%64)
	bc = aC - aD&e + aN>>(uint(b)%64) + bb>>(uint(b)%64)
	bd = aE - aF&e + bc>>(uint(b)%64)
	be = as - at&e + aF>>(uint(b)%64) + bd>>(uint(b)%64)
	Y = be>>(uint(b)%64) + (aU - aV&e)
	F = Y >> (uint(b) % 64)
	P = F*j + a4&d
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	bQ = int64(uint64(P) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bQ)
	I = F*k + a5&d + P>>(uint(b)%64)
	bf = 11
	bR = int64(uint64(I) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bR)
	bS = int64(uint64(I) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(bS)
	bg = 31
	Z = 5
	bT = int64(uint64(P)>>(uint(l)%64))&bg | I<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bT)
	Q = F*h + a6&d + I>>(uint(b)%64)
	bU = int64(uint64(Q) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(bU)
	bh = 1572864
	bi = 19
	bV = Q<<(uint(u)%64) | int64(uint64(I&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bV)
	J = F*g + a7&d + Q>>(uint(b)%64)
	bj = 9
	bW = int64(uint64(J) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(bW)
	bX = int64(uint64(J) >> (uint(G) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bX)
	bk = 2080768
	bl = 14
	bY = J<<(uint(s)%64) | int64(uint64(Q&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bY)
	K = F*i + a8&d + J>>(uint(b)%64)
	bZ = int64(uint64(K) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bZ)
	bm = 4
	b0 = int64(uint64(K) >> (uint(bm) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(b0)
	bn = 17
	b1 = K<<(uint(bm)%64) | int64(uint64(J&1966080)>>(uint(bn)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(b1)
	R = F*f + a9&d + K>>(uint(b)%64)
	b2 = int64(uint64(R) >> (uint(s) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(b2)
	b3 = R<<(uint(G)%64) | int64(uint64(K&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(b3)
	L = ba&d + R>>(uint(b)%64)
	b4 = int64(uint64(L) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(b4)
	b5 = int64(uint64(L) >> (uint(u) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b5)
	b6 = L<<(uint(O)%64) | int64(uint64(R&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b6)
	S = bb&d + L>>(uint(b)%64)
	b7 = int64(uint64(S) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b7)
	b8 = int64(uint64(S) >> (uint(Z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(b8)
	T = bc&d + S>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(T)
	b9 = S<<(uint(H)%64) | int64(uint64(L&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(b9)
	ca = int64(uint64(T) >> (uint(n) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ca)
	N = bd&d + T>>(uint(b)%64)
	cb = int64(uint64(N) >> (uint(bf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(cb)
	cc = int64(uint64(N) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(cc)
	cd = int64(uint64(T)>>(uint(l)%64))&bg | N<<(uint(Z)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(cd)
	U = be&d + N>>(uint(b)%64)
	ce = int64(uint64(U) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ce)
	cf = U<<(uint(u)%64) | int64(uint64(N&bh)>>(uint(bi)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cf)
	bo = U >> (uint(b) % 64)
	aa = bo + Y&d
	cg = int64(uint64(aa) >> (uint(bn) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(cg)
	ch = int64(uint64(aa) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ch)
	ci = aa<<(uint(s)%64) | int64(uint64(U&bk)>>(uint(bl)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ci)
	cj = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bo)+base.I32_wrap_i64(Y)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(cj)
	return
}
func Fn15525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, b, u, v, w, g, h, i, j, x, k, l, c, n, o, p int32
	var T, y, z, U, V, W, A, B, X, C, Y, D, Z, aa, E, ab int32
	var ac, ad, F, G, H, I, ae, J, af, K, q, d, ag, L, N, r int32
	var s, ah, ai, aj, ak, al, am, an, e, ao, ap, aq, O, ar, P, Q int32
	var R, as, f int32
	var t int64
	_ = ao
	S = m.G0
	b = S - 144
	m.G0 = b
	u = 1
	if l2 == 0 {
		f = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v == 0 {
		f = u
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto k
	}
	g = -1
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = b + 16
	j = l2
	x = v
m:
	k = 0
	base.MemoryFill(m, b+40, k, int32(104))
	t = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	l = 23439904
	c = k
	n = k
n:
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	p = -1
	T = base.B2i32(o == p)
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if T == base.B2i32(y != p) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if z != -1 {
		goto o
	}
p:
	if o == p {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V == o {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != y {
		goto a
	}
g:
	A = l + n*40
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if I != 0 {
		goto t
	}
u:
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if J == 0 {
		goto v
	}
	af = Fn15864(m, H, J)
	a = m.M
	if af == 0 {
		q = A
		goto d
	}
a:
	K = c + 40
	if 3440 != K {
		c = K
		n = n + 1
		goto n
	}
	d = 0
e:
	if d != 0 {
		goto w
	}
	r = 9992
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 7, d, b+40)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if s <= 0 {
		e = s
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ai == 0 {
		e = s
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	am = Fn15658(m, l0, h, g, aj, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = am
h:
	if e < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ao = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 8, d, b+40)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O != 0 {
		goto z
	}
i:
	if aq <= 0 {
		goto f
	}
	P = j + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		j = P
		x = Q
		goto m
	}
	f = 1
c:
	m.G0 = b + 144
	return f
k:
	g = w
	goto l
f:
	f = 0
	goto c
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if R == 0 {
		goto f
	}
	Fn15841(m, R, 8984482, 719)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto f
d:
	d = q
	goto e
v:
	q = l + c
	goto d
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U&z == 0 {
		goto a
	}
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if B != X {
		goto a
	}
	q = A
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	switch Y {
	case 0, 2:
	default:
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	if D == 0 {
		goto j
	}
	Z = Fn15864(m, C, D)
	a = m.M
	if Z != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = 0
	G = aa
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	d = l + c
	goto e
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if E == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = Fn15864(m, ab, E)
	a = m.M
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = ad
	G = 0
	goto A
s:
	d = 0
	goto e
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae != I {
		goto a
	}
	goto u
w:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	L = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if L != 0 {
		goto B
	}
	N = 9992
C:
	r = N
	goto x
B:
	N = L
	goto C
b:
	return 0
z:
	Fn15841(m, O, 8984482, 719)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto i
	goto i
}
func Fn15651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, t, u, v, w, x, g, h, y, z, A, i, j, B int32
	var C, D, k, l, E, F, G, e, H, I, n, o, J, K, p, q int32
	var r, L, N, O, P, Q, R, s, d int32
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == c {
		d = c
		goto b
	}
	f = b & 2048
	if f != 0 {
		goto i
	}
j:
	if b&49648 != 0 {
		goto k
	}
l:
	if b&1536 != 0 {
		goto m
	}
n:
	if b&6 != 0 {
		goto o
	}
p:
	if b&12288 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == 0 {
		goto h
	}
c:
	if f == 0 {
		goto d
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = m.T0[h].(func(*base.Module, int32, int32) int32)(m, y, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
b:
	return d
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P != 0 {
		goto r
	}
	Q = Fn15525(m, l0, 2, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = Q
s:
	d = s
	goto b
d:
	if b&49648 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+120))
	if j == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = m.T0[j].(func(*base.Module, int32, int32) int32)(m, B, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t != 0 {
		goto q
	}
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		goto c
	}
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v != 0 {
		goto c
	}
	goto n
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto c
	}
	goto p
a:
	return 0
e:
	if b&1536 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if l == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = m.T0[l].(func(*base.Module, int32, int32) int32)(m, E, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
f:
	if b&6 == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if o == n {
		p = n
		goto t
	}
	J = m.T0[o].(func(*base.Module, int32, int32) int32)(m, I, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = J
t:
	return p
g:
	if b&12288 == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if r == 0 {
		d = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = m.T0[r].(func(*base.Module, int32, int32) int32)(m, L, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
r:
	s = 0
	goto s
}
func Fn15652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, b, f, u, v, w, x, y, g, h, z, A, B, i, j int32
	var C, D, E, k, l, F, G, H, n, o, I, J, K, e, L, N int32
	var p, q, O, P, r, Q, R, S, s, T, U, V, W, c int32
	t = m.G0
	d = t - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto c
	}
	f = b & 2048
	if f != 0 {
		goto j
	}
k:
	if b&49648 != 0 {
		goto l
	}
m:
	if b&1536 != 0 {
		goto n
	}
o:
	if b&6 != 0 {
		goto p
	}
q:
	if b&12288 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto i
	}
d:
	if f == 0 {
		goto e
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if h == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = m.T0[h].(func(*base.Module, int32, int32) int32)(m, z, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
b:
	m.G0 = d + 16
	return c
c:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8987182, 501, 8531115)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	Fn14961(m, 6, 238, 8422037, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = 0
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q != 0 {
		goto s
	}
	R = Fn15525(m, l0, 1, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = R
t:
	c = s
	goto b
e:
	if b&49648 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if j == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = m.T0[j].(func(*base.Module, int32, int32) int32)(m, C, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		goto r
	}
	goto k
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v != 0 {
		goto d
	}
	goto m
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto d
	}
	goto o
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x != 0 {
		goto d
	}
	goto q
a:
	return 0
f:
	if b&1536 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = m.T0[l].(func(*base.Module, int32, int32) int32)(m, F, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	goto b
g:
	if b&12288 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if o == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = m.T0[o].(func(*base.Module, int32, int32) int32)(m, I, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
	goto b
h:
	if b&6 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if q == p {
		r = p
		goto u
	}
	O = m.T0[q].(func(*base.Module, int32, int32) int32)(m, N, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = O
u:
	c = r
	goto b
s:
	s = 0
	goto t
}
func Fn15654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, c, q, h, d, e, i, f, j, r, k, l, n, o, s int32
	var t, g int32
	b = 0
	if l0 == b {
		g = b
		goto b
	}
	if l1 == 0 {
		g = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto a
	}
	c = Fn15653(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto a
	}
	d = h
	e = l1 + 20
e:
	if c == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto c
	}
	f = c
	j = i
f:
	r = Fn27948(m, d, j)
	a = m.M
	if r == 0 {
		goto g
	}
	k = f + 20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		f = k
		j = l
		goto f
	}
c:
	n = 0
h:
	if n != 0 {
		goto i
	}
	return -2
b:
	return g
a:
	s = Fn15651(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = s
		goto b
	}
d:
	return 0
g:
	n = f
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		d = o
		e = e + 20
		goto e
	}
	goto a
	goto a
}
func Fn15655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, H, c, g, I, q, J, r, K, L, N, O, P, h, Q, s int32
	var R, t, S, T, U, V, W, i, X, u, Y, v, Z, aa, ab, ac int32
	var ad, j, ae, w, af, x, ag, ah, ai, aj, ak, d, k, al, y, am int32
	var z, an, ao, ap, aq, ar, e, b, A, l, n, B, o, C, as, D int32
	var E, F, G, at, au, p int32
	f = 0
	if l0 == f {
		p = f
		goto d
	}
	if l1 == 0 {
		p = f
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&2048 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if I == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+108))
	r = J
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = O
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto b
	}
	l = A
	n = l1 + 20
m:
	if b == 0 {
		goto f
	}
	if l == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 0 {
		goto f
	}
	o = b
	C = B
n:
	as = Fn27948(m, l, C)
	a = m.M
	if as == 0 {
		goto o
	}
	D = o + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		o = D
		C = E
		goto n
	}
f:
	F = 0
p:
	if F != 0 {
		goto q
	}
	return -2
d:
	return p
b:
	at = Fn15652(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = at
	goto d
e:
	if c&49648 == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if Q == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+108))
	t = R
s:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+116))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, S, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = V
	goto c
k:
	r = 0
	goto l
a:
	return 0
g:
	if c&1536 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if X == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+108))
	v = Y
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, Z, v)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = ac
	goto c
r:
	t = 0
	goto s
h:
	if c&12288 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if ae == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if w == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+108))
	x = af
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, ag, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = aj
	goto c
t:
	v = 0
	goto u
i:
	d = 0
	if c&6 == d {
		e = d
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		e = d
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if al == 0 {
		e = d
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+108))
	z = am
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, an, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
j:
	b = e
	goto c
v:
	x = 0
	goto w
x:
	z = 0
	goto y
o:
	F = o
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G != 0 {
		l = G
		n = n + 20
		goto m
	}
	goto b
	goto b
}
func Fn15657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, R, g, S, T, u, U, V, W, v, X, Y, Z, aa, ab, ac int32
	var ad, b, ae, k, d, l, w, c, n, o, p, af, x, y, ag, ah int32
	var ai, z, A, aj, B, ak, C, al, am, D, an, ao, ap, E, F, G int32
	var H, aq, I, ar, J, q, f, as, at, K, au, av, L, r, s, aw int32
	var ax, ay, az, aA, aB, aC, aD, h, N, aE, aF, aG, i, O, aH, t int32
	var aI, aJ, P, aK, j, aL int32
	var e int64
	_ = aE
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto n
	}
	if l2&g == 0 {
		goto o
	}
	if g&2048 != 0 {
		goto p
	}
q:
	if g&49648 != 0 {
		goto r
	}
s:
	if g&1536 != 0 {
		goto t
	}
u:
	if g&6 != 0 {
		goto v
	}
w:
	if g&12288 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac == 0 {
		goto g
	}
c:
	ad = m.G0
	b = ad - 192
	m.G0 = b
	base.MemoryFill(m, b+88, int32(0), int32(104))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	if l1 == -1 {
		goto x
	}
	k = l1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	d = b + 48
	l = 23439904
	w = 0
	c = w
	n = w
z:
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	p = -1
	af = base.B2i32(o == p)
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if af == base.B2i32(x != p) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if y != -1 {
		goto A
	}
B:
	if o == p {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah == o {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai != x {
		goto b
	}
h:
	z = l + n*40
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A != 0 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if B != 0 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if G == 0 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if H != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	if I == 0 {
		goto H
	}
	ar = Fn15864(m, G, I)
	a = m.M
	if ar == 0 {
		q = z
		goto d
	}
b:
	J = c + 40
	if 3440 != J {
		c = J
		n = n + 1
		goto z
	}
	f = 0
e:
	if f == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	L = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b
	if L != 0 {
		goto J
	}
	r = 9992
K:
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 1, f, b+88)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if s <= 0 {
		i = s
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	switch ax - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		N = s
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	aE = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 2, f, b+88)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = aG
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if O == 0 {
		t = i
		goto j
	}
	Fn15841(m, O, 8984482, 719)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = i
j:
	m.G0 = b + 192
	j = t
f:
	aL = m.G0
	m.G0 = aL + 32
	return j
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1052, 8458978)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, 149, u, u)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		j = -1
		goto f
	}
a:
	return 0
o:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1057, 8458978)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 6, 148, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = -1
	goto f
g:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1066, 8458978)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 6, 147, P, P)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = -2
	goto f
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto c
	}
	goto q
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z != 0 {
		goto c
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa != 0 {
		goto c
	}
	goto u
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab != 0 {
		goto c
	}
	goto w
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = ae
	goto y
d:
	f = q
	goto e
H:
	q = l + c
	goto d
A:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag&y == 0 {
		goto b
	}
	goto B
C:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if A != aj {
		goto b
	}
	q = z
	goto d
D:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	switch ak {
	case 0, 2:
	default:
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	if C == 0 {
		goto k
	}
	al = Fn15864(m, B, C)
	a = m.M
	if al != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = 0
	F = am
O:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	f = l + c
	goto e
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	if D == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = Fn15864(m, an, D)
	a = m.M
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = ap
	F = 0
	goto O
E:
	f = 0
	goto e
F:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq != H {
		goto b
	}
	goto G
I:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8984482, 2750, 8699543)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 6, 147, K, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = -2
	goto j
J:
	r = L
	goto K
l:
	if h <= 0 {
		i = h
		goto i
	}
	N = h
	goto N
M:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = Fn15654(m, l0, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = aC
	goto l
L:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	az = Fn15655(m, l0, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = az
	goto l
}
func Fn15658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, d, g, h, i, b, j, k, l, n, o, p, q, r, c int32
	_, _, _ = h, k, n
	if l0 == 0 {
		goto d
	}
	h = Fn14963(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = Fn15659(m, l0, l1, l2, l3, l5, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == -2 {
		goto e
	}
	n = Fn14966(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b <= 0 {
		c = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		c = 1
		goto b
	}
c:
	q = Fn15657(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	return c
d:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1078, 8702808)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 6, 147, d, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return -2
	}
a:
	return 0
e:
	k = Fn14964(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn17927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, eu, b, k, ev, c, J, s, bj, ew, ex, K, bk, bl, g, L int32
	var bm, N, bn, bo, bp, bq, br, bs, bt, bu, O, bv, bw, ey, ez, bx int32
	var by, P, bz, bA, bB, bC, Q, bD, bE, eA, R, S, T, U, h, V int32
	var bF, bG, eB, bH, bI, bJ, bK, bL, bM, bN, bO, bP, W, bQ, bR, eC int32
	var bS, eD, eE, bT, bU, X, bV, bW, bX, bY, Y, bZ, b0, eF, l, b1 int32
	var b2, n, Z, aa, b3, eG, t, b4, b5, b6, b7, b8, b9, ca, ab, cb int32
	var cc, eH, cd, ac, ce, cf, eI, ad, cg, u, ch, eJ, ci, cj, ae, ck int32
	var cl, eK, eL, af, ag, d, ah, i, ai, cm, aj, cn, co, cp, cq, cr int32
	var cs, ct, cu, ak, cv, cw, eM, eN, cx, cy, al, cz, cA, cB, cC, am int32
	var cD, cE, eO, cF, an, ao, ap, j, aq, ar, cG, cH, eP, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, as, cQ, cR, eQ, eR, eS, cS, cT, at, cU, cV int32
	var cW, cX, au, cY, cZ, eT, c0, c1, c2, c3, o, av, aw, c4, eU, v int32
	var c5, c6, c7, c8, c9, da, db, ax, dc, dd, eV, de, ay, df, dg, eW int32
	var az, dh, w, di, eX, dj, dk, aA, dl, dm, eY, eZ, aB, dn, aC, e0 int32
	var e1, e2, aD, do, dp, e3, aE, x, y, aF, dq, e4, e5, dr, aG, ds int32
	var dt, e6, du, dv, e7, e8, dw, aH, dx, dy, e9, dz, dA, dB, aI, aJ int32
	var aK, dC, fa, dD, dE, z, dF, fb, dG, dH, aL, aM, aN, dI, p, A int32
	var B, C, dJ, aO, aP, dK, fc, fd, D, aQ, dL, fe, ff, dM, aR, dN int32
	var dO, fg, dP, dQ, fh, fi, dR, aS, dS, dT, fj, dU, aT, aU, e, dV int32
	var fk, f, dW, aV, dX, dY, fl, dZ, fm, aW, d0, aX, d1, fn, d2, fo int32
	var aY, d3, d4, aZ, d5, fp, d6, fq, a0, d7, a1, d8, fr, d9, fs, a2 int32
	var ea, a3, eb, ft, ec, fu, a4, ed, a5, ee, fv, ef, fw, a6, eg, a7 int32
	var eh, fx, ei, fy, a8, ej, a9, ek, fz, el, em, ba, en, fA, eo, ep int32
	var E, eq, fB, er, fC, es, q, F, G, H, et, bb, bc, I, fD, fE int32
	var fF, fG, fH, fI, bd, be, bf, fJ, fK, fL, fM, bg, bh, bi int64
	r = 0
	eu = m.G0
	b = eu - 576
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	ev = *(*int32)(unsafe.Add(a, uint32(k)+32))
	c = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	J = *(*int32)(unsafe.Add(a, uint32(k)+48))
	s = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if ev == 1454 {
		goto e
	}
	bj = 11581
f:
	ew = Fn17924(m, l3, bj, b+15, l2, c, l4, l5)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		I = r
		goto b
	}
	K = l3 + c<<9
	bk = b + 16
	bl = *(*int32)(unsafe.Add(a, uint32(l5)+32))
	g = 0
	L = 23647792
g:
	bm = bk + g
	N = 2
	bn = l3 + g
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+N))))
	bp = bl + g
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bp+N))))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	bt = bo*bq + br*bs
	bu = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bt)*5039)>>24))*62207 + bt
	O = base.I32_extend16_s(bu - 3329)
	bv = 0
	if bv < O {
		goto h
	}
	bw = bv
i:
	ey = int32(uint32(O)>>15)&bu | bw
	*(*uint16)(unsafe.Add(a, uint32(bm+N))) = uint16(ey)
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bx = bo * br
	by = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bx)*5039)>>24))*62207 + bx
	P = base.I32_extend16_s(by - 3329)
	bz = 0
	if bz < P {
		goto j
	}
	bA = bz
k:
	bB = ez*((int32(uint32(P)>>15)&by|bA)&65535) + bq*bs
	bC = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bB)*5039)>>24))*62207 + bB
	Q = base.I32_extend16_s(bC - 3329)
	bD = 0
	if bD < Q {
		goto l
	}
	bE = bD
m:
	eA = int32(uint32(Q)>>15)&bC | bE
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(eA)
	if uint32(g) < 508 {
		g = g + 4
		L = L + 2
		goto g
	}
	if 2 <= c {
		goto n
	}
o:
	l = b + 16
	b1 = 23648048
	b2 = 2
p:
	n = b2 << 1
	Z = b1
	aa = 0
q:
	b3 = Z + 2
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	t = aa
r:
	b4 = t + (l + n)
	b5 = l + t
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	b8 = 3329
	b9 = (b6 - b7 + b8) * eG
	ca = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b9)*5039)>>24))*62207 + b9
	ab = base.I32_extend16_s(ca - b8)
	cb = 0
	if cb < ab {
		goto s
	}
	cc = cb
t:
	eH = int32(uint32(ab)>>15)&ca | cc
	*(*uint16)(unsafe.Add(a, uint32(b4))) = uint16(eH)
	cd = b6 + b7
	ac = base.I32_extend16_s(cd - 3329)
	ce = 0
	if ce < ac {
		goto u
	}
	cf = ce
v:
	eI = int32(uint32(ac)>>15)&cd | cf
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(eI)
	ad = t + 2
	if uint32(l+ad) < uint32(l+(aa+n)) {
		t = ad
		goto r
	}
	cg = ad + n
	if cg-2 < 510 {
		Z = b3
		aa = cg
		goto q
	}
	if n < 256 {
		b1 = b3
		b2 = n
		goto p
	}
	u = 0
w:
	ch = l + u
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	ci = eJ * 3303
	cj = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ci)*5039)>>24))*62207 + ci
	ae = base.I32_extend16_s(cj - 3329)
	ck = 0
	if ck < ae {
		goto x
	}
	cl = ck
y:
	eK = int32(uint32(ae)>>15)&cj | cl
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(eK)
	if uint32(u) < 510 {
		u = u + 2
		goto w
	}
	if 0 < c {
		goto z
	}
A:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fI
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aB = l3
	dn = c + 1
	aC = eZ
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(aC)
	e0 = Fn17923(m, aB, b+528, l4, l5)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == 0 {
		goto C
	}
	aD = 1
	do = aC + aD
	dp = dn - aD
	if aD < dp {
		aB = aB + 512
		dn = dp
		aC = do
		goto B
	}
	Fn15844(m, b+528, 33)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aE = c
	x = 0
D:
	y = 0
E:
	aF = y + (x + (l3 + c<<9))
	dq = y + (l3 + x)
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	dr = e4 + e5
	aG = base.I32_extend16_s(dr - 3329)
	ds = 0
	if ds < aG {
		goto F
	}
	dt = ds
G:
	e6 = int32(uint32(aG)>>15)&dr | dt
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(e6)
	du = 2
	dv = aF + du
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(dq+du))))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	dw = e7 + e8
	aH = base.I32_extend16_s(dw - 3329)
	dx = 0
	if dx < aH {
		goto H
	}
	dy = dx
I:
	e9 = int32(uint32(aH)>>15)&dw | dy
	*(*uint16)(unsafe.Add(a, uint32(dv))) = uint16(e9)
	dz = y + 4
	if dz != 512 {
		y = dz
		goto E
	}
	dA = 1
	if dA < aE {
		aE = aE - dA
		x = x + 512
		goto D
	}
	dB = -1
	aI = K
	aJ = c
J:
	aK = 0
K:
	dC = aI + aK
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(dC))))
	dD = fa << (uint(s) % 32)
	dE = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dD)*5039) >> 24))
	z = int32(int64(dE*-3329) + int64(dD))
	dF = 31
	fb = (int32(uint32(1664-z|z)>>(uint(dF)%32)) + dE + int32(uint32(4993-z|z)>>(uint(dF)%32))) & int32(int64(dB<<(uint(s)%32))^int64(dB))
	*(*uint16)(unsafe.Add(a, uint32(dC))) = uint16(fb)
	dG = aK + 2
	if dG != 512 {
		aK = dG
		goto K
	}
	dH = 1
	if dH < aJ {
		aI = aI + 512
		aJ = aJ - dH
		goto J
	}
	if 0 < c {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(do)
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fM
	fc = Fn17923(m, l3, b+528, l4, l5)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		goto N
	}
	D = 0
O:
	aQ = b + 16 + D
	dL = l3 + D
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	dM = fe + ff
	aR = base.I32_extend16_s(dM - 3329)
	dN = 0
	if dN < aR {
		goto P
	}
	dO = dN
Q:
	fg = int32(uint32(aR)>>15)&dM | dO
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(fg)
	dP = 2
	dQ = aQ + dP
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(dL+dP))))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	dR = fh + fi
	aS = base.I32_extend16_s(dR - 3329)
	dS = 0
	if dS < aS {
		goto R
	}
	dT = dS
S:
	fj = int32(uint32(aS)>>15)&dR | dT
	*(*uint16)(unsafe.Add(a, uint32(dQ))) = uint16(fj)
	dU = D + 4
	if dU != 512 {
		D = dU
		goto O
	}
	aT = l1
	aU = -16
T:
	e = b + 16 + aU
	dV = e + 30
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	f = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	dW = fk + f>>31&1665
	aV = base.I32_extend16_s(dW - 3329)
	dX = 0
	if dX < aV {
		goto U
	}
	dY = dX
V:
	fl = int32(uint32(aV)>>15)&dW | dY
	*(*uint16)(unsafe.Add(a, uint32(dV))) = uint16(fl)
	dZ = e + 16
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(dZ))))
	aW = 0
	d0 = fm + (aW-f&1)&1665
	aX = base.I32_extend16_s(d0 - 3329)
	if aW < aX {
		goto W
	}
	d1 = aW
X:
	fn = int32(uint32(aX)>>15)&d0 | d1
	*(*uint16)(unsafe.Add(a, uint32(dZ))) = uint16(fn)
	d2 = e + 18
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	aY = 0
	d3 = 1
	d4 = fo + (aY-int32(uint32(f)>>(uint(d3)%32))&d3)&1665
	aZ = base.I32_extend16_s(d4 - 3329)
	if aY < aZ {
		goto Y
	}
	d5 = aY
Z:
	fp = int32(uint32(aZ)>>15)&d4 | d5
	*(*uint16)(unsafe.Add(a, uint32(d2))) = uint16(fp)
	d6 = e + 20
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	a0 = 0
	d7 = fq + (a0-int32(uint32(f)>>2)&1)&1665
	a1 = base.I32_extend16_s(d7 - 3329)
	if a0 < a1 {
		goto aa
	}
	d8 = a0
ab:
	fr = int32(uint32(a1)>>15)&d7 | d8
	*(*uint16)(unsafe.Add(a, uint32(d6))) = uint16(fr)
	d9 = e + 22
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	a2 = 0
	ea = fs + (a2-int32(uint32(f)>>3)&1)&1665
	a3 = base.I32_extend16_s(ea - 3329)
	if a2 < a3 {
		goto ac
	}
	eb = a2
ad:
	ft = int32(uint32(a3)>>15)&ea | eb
	*(*uint16)(unsafe.Add(a, uint32(d9))) = uint16(ft)
	ec = e + 24
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(ec))))
	a4 = 0
	ed = fu + (a4-int32(uint32(f)>>4)&1)&1665
	a5 = base.I32_extend16_s(ed - 3329)
	if a4 < a5 {
		goto ae
	}
	ee = a4
af:
	fv = int32(uint32(a5)>>15)&ed | ee
	*(*uint16)(unsafe.Add(a, uint32(ec))) = uint16(fv)
	ef = e + 26
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	a6 = 0
	eg = fw + (a6-int32(uint32(f)>>5)&1)&1665
	a7 = base.I32_extend16_s(eg - 3329)
	if a6 < a7 {
		goto ag
	}
	eh = a6
ah:
	fx = int32(uint32(a7)>>15)&eg | eh
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(fx)
	ei = e + 28
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	a8 = 0
	ej = fy + (a8-int32(uint32(f)>>6)&1)&1665
	a9 = base.I32_extend16_s(ej - 3329)
	if a8 < a9 {
		goto ai
	}
	ek = a8
aj:
	fz = int32(uint32(a9)>>15)&ej | ek
	*(*uint16)(unsafe.Add(a, uint32(ei))) = uint16(fz)
	el = aU + 16
	if uint32(el) < 496 {
		aT = aT + 1
		aU = el
		goto T
	}
	em = -1
	ba = 0
ak:
	en = b + 16 + ba
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	eo = fA << (uint(J) % 32)
	ep = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(eo)*5039) >> 24))
	E = int32(int64(ep*-3329) + int64(eo))
	eq = 31
	fB = (int32(uint32(1664-E|E)>>(uint(eq)%32)) + ep + int32(uint32(4993-E|E)>>(uint(eq)%32))) & int32(int64(em<<(uint(J)%32))^int64(em))
	*(*uint16)(unsafe.Add(a, uint32(en))) = uint16(fB)
	er = ba + 2
	if er != 512 {
		ba = er
		goto ak
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k)+28))
	es = 0
	q = es
	F = l0 + fC
	G = es
	bg = 0
al:
	bh = int64(*(*uint16)(unsafe.Add(a, uint32(G+(b+16)))))
	H = q + J
	if H <= 63 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = bh<<(uint(base.I64_extend_i32_u(q))%64) | bg
	et = F + 8
	if H == 64 {
		goto an
	}
	bb = et
	bi = int64(uint64(bh) >> (uint(base.I64_extend_i32_u(64-q)) % 64))
	bc = H + -64
c:
	if uint32(G) < 510 {
		q = bc
		F = bb
		G = G + 2
		bg = bi
		goto al
	}
	I = 1
b:
	Fn15844(m, b+528, 33)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Fn15844(m, b+16, 512)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	m.G0 = b + 576
	return I
e:
	bj = 11580
	goto f
a:
	return 0
h:
	bw = O
	goto i
j:
	bA = P
	goto k
l:
	bE = Q
	goto m
n:
	R = bl
	S = l3
	T = c
ao:
	U = 512
	h = U
	V = 23647792
ap:
	bF = bk + h
	bG = bF - 510
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	bH = S + h
	bI = 2
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bH+bI))))
	bK = R + h
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(bK+bI))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	bO = eB + (bJ*bL + bM*bN)
	bP = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bO)*5039)>>24))*62207 + bO
	W = base.I32_extend16_s(bP - 3329)
	bQ = 0
	if bQ < W {
		goto aq
	}
	bR = bQ
ar:
	eC = int32(uint32(W)>>15)&bP | bR
	*(*uint16)(unsafe.Add(a, uint32(bG))) = uint16(eC)
	bS = bF - 512
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bT = bJ * bM
	bU = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bT)*5039)>>24))*62207 + bT
	X = base.I32_extend16_s(bU - 3329)
	bV = 0
	if bV < X {
		goto as
	}
	bW = bV
at:
	bX = eD + bN*bL + eE*((int32(uint32(X)>>15)&bU|bW)&65535)
	bY = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(bX)*5039)>>24))*62207 + bX
	Y = base.I32_extend16_s(bY - 3329)
	bZ = 0
	if bZ < Y {
		goto au
	}
	b0 = bZ
av:
	eF = int32(uint32(Y)>>15)&bY | b0
	*(*uint16)(unsafe.Add(a, uint32(bS))) = uint16(eF)
	if uint32(h-512) < 508 {
		h = h + 4
		V = V + 2
		goto ap
	}
	if 2 < T {
		R = R + U
		S = S + U
		T = T - 1
		goto ao
	}
	goto o
aq:
	bR = W
	goto ar
as:
	bW = X
	goto at
au:
	b0 = Y
	goto av
s:
	cc = ab
	goto t
u:
	cf = ac
	goto v
x:
	cl = ae
	goto y
z:
	eL = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	af = c
	ag = eL
	d = K
	ah = c << 9
aw:
	i = 0
	ai = 23647792
ax:
	cm = i + (l3 + ah)
	aj = 2
	cn = l3 + i
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cn+aj))))
	cp = i + ag
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cp+aj))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	ct = co*cq + cr*cs
	cu = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ct)*5039)>>24))*62207 + ct
	ak = base.I32_extend16_s(cu - 3329)
	cv = 0
	if cv < ak {
		goto ay
	}
	cw = cv
az:
	eM = int32(uint32(ak)>>15)&cu | cw
	*(*uint16)(unsafe.Add(a, uint32(cm+aj))) = uint16(eM)
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	cx = co * cr
	cy = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cx)*5039)>>24))*62207 + cx
	al = base.I32_extend16_s(cy - 3329)
	cz = 0
	if cz < al {
		goto aA
	}
	cA = cz
aB:
	cB = eN*((int32(uint32(al)>>15)&cy|cA)&65535) + cs*cq
	cC = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cB)*5039)>>24))*62207 + cB
	am = base.I32_extend16_s(cC - 3329)
	cD = 0
	if cD < am {
		goto aC
	}
	cE = cD
aD:
	eO = int32(uint32(am)>>15)&cC | cE
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(eO)
	if uint32(i) < 508 {
		i = i + 4
		ai = ai + 2
		goto ax
	}
	cF = ag + 512
	if base.B2i32(c == 1) == 0 {
		goto aE
	}
	c1 = cF
aF:
	c2 = 23648048
	c3 = 2
aG:
	o = c3 << 1
	av = c2
	aw = 0
aH:
	c4 = av + 2
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	v = aw
aI:
	c5 = v + (d + o)
	c6 = d + v
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	c9 = 3329
	da = (c7 - c8 + c9) * eU
	db = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(da)*5039)>>24))*62207 + da
	ax = base.I32_extend16_s(db - c9)
	dc = 0
	if dc < ax {
		goto aJ
	}
	dd = dc
aK:
	eV = int32(uint32(ax)>>15)&db | dd
	*(*uint16)(unsafe.Add(a, uint32(c5))) = uint16(eV)
	de = c7 + c8
	ay = base.I32_extend16_s(de - 3329)
	df = 0
	if df < ay {
		goto aL
	}
	dg = df
aM:
	eW = int32(uint32(ay)>>15)&de | dg
	*(*uint16)(unsafe.Add(a, uint32(c6))) = uint16(eW)
	az = v + 2
	if uint32(d+az) < uint32(d+(aw+o)) {
		v = az
		goto aI
	}
	dh = az + o
	if dh-2 < 510 {
		av = c4
		aw = dh
		goto aH
	}
	if o < 256 {
		c2 = c4
		c3 = o
		goto aG
	}
	w = 0
aN:
	di = d + w
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	dj = eX * 3303
	dk = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(dj)*5039)>>24))*62207 + dj
	aA = base.I32_extend16_s(dk - 3329)
	dl = 0
	if dl < aA {
		goto aO
	}
	dm = dl
aP:
	eY = int32(uint32(aA)>>15)&dk | dm
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(eY)
	if uint32(w) < 510 {
		w = w + 2
		goto aN
	}
	if 1 < af {
		af = af - 1
		ag = c1
		d = d + 512
		ah = ah + 512
		goto aw
	}
	goto A
ay:
	cw = ak
	goto az
aA:
	cA = al
	goto aB
aC:
	cE = am
	goto aD
aE:
	an = cF
	ao = l3
	ap = c
aQ:
	j = 0
	aq = 23647792
aR:
	ar = j + d
	cG = 2
	cH = ar + cG
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	cI = j + ao
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI+514))))
	cK = j + an
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cK+cG))))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cI+512))))
	cO = eP + (cJ*cL + cM*cN)
	cP = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cO)*5039)>>24))*62207 + cO
	as = base.I32_extend16_s(cP - 3329)
	cQ = 0
	if cQ < as {
		goto aS
	}
	cR = cQ
aT:
	eQ = int32(uint32(as)>>15)&cP | cR
	*(*uint16)(unsafe.Add(a, uint32(cH))) = uint16(eQ)
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	cS = cJ * cM
	cT = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cS)*5039)>>24))*62207 + cS
	at = base.I32_extend16_s(cT - 3329)
	cU = 0
	if cU < at {
		goto aU
	}
	cV = cU
aV:
	cW = eR + cN*cL + eS*((int32(uint32(at)>>15)&cT|cV)&65535)
	cX = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(cW)*5039)>>24))*62207 + cW
	au = base.I32_extend16_s(cX - 3329)
	cY = 0
	if cY < au {
		goto aW
	}
	cZ = cY
aX:
	eT = int32(uint32(au)>>15)&cX | cZ
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(eT)
	if uint32(j) < 508 {
		j = j + 4
		aq = aq + 2
		goto aR
	}
	c0 = an + 512
	if 2 < ap {
		an = c0
		ao = ao + 512
		ap = ap - 1
		goto aQ
	}
	c1 = c0
	goto aF
aS:
	cR = as
	goto aT
aU:
	cV = at
	goto aV
aW:
	cZ = au
	goto aX
aJ:
	dd = ax
	goto aK
aL:
	dg = ay
	goto aM
aO:
	dm = aA
	goto aP
C:
	Fn15844(m, b+528, 33)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	I = r
	goto b
F:
	dt = aG
	goto G
H:
	dy = aH
	goto I
L:
	aL = l0
	aM = c
	aN = K
aY:
	dI = 0
	p = dI
	A = aL
	B = dI
	bd = 0
aZ:
	be = int64(*(*uint16)(unsafe.Add(a, uint32(aN+B))))
	C = p + s
	if C <= 63 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = be<<(uint(base.I64_extend_i32_u(p))%64) | bd
	dJ = A + 8
	if C == 64 {
		goto a1
	}
	aO = dJ
	bf = int64(uint64(be) >> (uint(base.I64_extend_i32_u(64-p)) % 64))
	aP = C + -64
d:
	if uint32(B) < 510 {
		p = aP
		A = aO
		B = B + 2
		bd = bf
		goto aZ
	}
	dK = 1
	if dK < aM {
		aL = aL + s<<5
		aM = aM - dK
		aN = aN + 512
		goto aY
	}
	goto M
a0:
	aO = A
	bf = be<<(uint(base.I64_extend_i32_u(p))%64) | bd
	aP = C
	goto d
a1:
	aO = dJ
	bf = 0
	aP = 0
	goto d
N:
	I = r
	goto b
P:
	dO = aR
	goto Q
R:
	dT = aS
	goto S
U:
	dY = aV
	goto V
W:
	d1 = aX
	goto X
Y:
	d5 = aZ
	goto Z
aa:
	d8 = a1
	goto ab
ac:
	eb = a3
	goto ad
ae:
	ee = a5
	goto af
ag:
	eh = a7
	goto ah
ai:
	ek = a9
	goto aj
am:
	bb = F
	bi = bh<<(uint(base.I64_extend_i32_u(q))%64) | bg
	bc = H
	goto c
an:
	bb = et
	bi = 0
	bc = 0
	goto c
}
func Fn19694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, as, at, au, av, j, aw, ax, k, c8, ay, c9, az, aA, l, aB int32
	var aC, n, aD, aE, aF, o, aG, aH, p, aI, aJ, q, aK, aL, b, aM int32
	var aN, aO, r, aP, aQ, s, da, aR, db, aS, aT, t, aU, aV, u, aW int32
	var aX, aY, v, aZ, a0, w, a1, a2, x, a3, a4, c, a5, a6, a7, y int32
	var a8, a9, z, dc, ba, dd, bb, bc, A, bd, be, B, bf, bg, bh, C int32
	var bi, bj, D, bk, bl, E, bm, bn, d, bo, bp, bq, F, br, bs, G int32
	var de, bt, df, bu, bv, H, bw, bx, I, by, bz, bA, J, bB, bC, K int32
	var bD, bE, L, bF, bG, e, bH, bI, bJ, N, bK, bL, O, dg, bM, dh int32
	var bN, bO, P, bP, bQ, Q, bR, bS, bT, R, bU, bV, S, bW, bX, T int32
	var bY, bZ, f, b0, b1, b2, U, b3, b4, V, di, b5, dj, b6, b7, W int32
	var b8, b9, X, ca, cb, cc, Y, cd, ce, Z, cf, cg, aa, ch, ci, g int32
	var cj, ck, cl, ab, cm, cn, ac, dk, co, dl, cp, cq, ad, cr, cs, ae int32
	var ct, cu, cv, af, cw, cx, ag, cy, cz, ah, cA, cB, h, cC, cD, cE int32
	var ai, cF, cG, aj, dm, cH, dn, cI, cJ, ak, cK, cL, al, cM, cN, cO int32
	var am, cP, cQ, an, cR, cS, ao, cT, cU, i, cV, cW, cX, ap, cY, cZ int32
	var c0, do, dp, c1, c2, aq, c3, c4, c5, c6, c7 int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = 16
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(uint32(au) >> (uint(as) % 32))
	j = at * av
	if j != 0 {
		aw = 16
		ax = j&65535 - int32(uint32(j)>>(uint(aw)%32))
		k = ax - int32(uint32(ax)>>(uint(aw)%32))
	} else {
		k = 1 - (av + at)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = c8 + int32(uint32(ar)>>(uint(as)%32))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = ar & 65535
	l = az * aA
	if l != 0 {
		aB = 16
		aC = l&65535 - int32(uint32(l)>>(uint(aB)%32))
		n = aC - int32(uint32(aC)>>(uint(aB)%32))
	} else {
		n = 1 - (az + aA)
	}
	aD = c9 + au
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = (k ^ ay) & 65535
	o = aE * aF
	if o != 0 {
		aG = 16
		aH = o&65535 - int32(uint32(o)>>(uint(aG)%32))
		p = aH - int32(uint32(aH)>>(uint(aG)%32))
	} else {
		p = 1 - (aE + aF)
	}
	aI = (n ^ aD + p) & 65535
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = aI * aJ
	if q != 0 {
		aK = 16
		aL = q&65535 - int32(uint32(q)>>(uint(aK)%32))
		b = aL - int32(uint32(aL)>>(uint(aK)%32))
	} else {
		b = 1 - (aI + aJ)
	}
	aM = b + p
	aN = (b ^ k) & 65535
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = aN * aO
	if r != 0 {
		aP = 16
		aQ = r&65535 - int32(uint32(r)>>(uint(aP)%32))
		s = aQ - int32(uint32(aQ)>>(uint(aP)%32))
	} else {
		s = 1 - (aN + aO)
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aR = da + (aM ^ aD)
	db = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aT = (aM ^ n) & 65535
	t = aS * aT
	if t != 0 {
		aU = 16
		aV = t&65535 - int32(uint32(t)>>(uint(aU)%32))
		u = aV - int32(uint32(aV)>>(uint(aU)%32))
	} else {
		u = 1 - (aS + aT)
	}
	aW = b ^ ay + db
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aY = (s ^ aR) & 65535
	v = aX * aY
	if v != 0 {
		aZ = 16
		a0 = v&65535 - int32(uint32(v)>>(uint(aZ)%32))
		w = a0 - int32(uint32(a0)>>(uint(aZ)%32))
	} else {
		w = 1 - (aX + aY)
	}
	a1 = (u ^ aW + w) & 65535
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	x = a1 * a2
	if x != 0 {
		a3 = 16
		a4 = x&65535 - int32(uint32(x)>>(uint(a3)%32))
		c = a4 - int32(uint32(a4)>>(uint(a3)%32))
	} else {
		c = 1 - (a1 + a2)
	}
	a5 = c + w
	a6 = (c ^ s) & 65535
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	y = a6 * a7
	if y != 0 {
		a8 = 16
		a9 = y&65535 - int32(uint32(y)>>(uint(a8)%32))
		z = a9 - int32(uint32(a9)>>(uint(a8)%32))
	} else {
		z = 1 - (a6 + a7)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ba = dc + (a5 ^ aW)
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bc = (a5 ^ u) & 65535
	A = bb * bc
	if A != 0 {
		bd = 16
		be = A&65535 - int32(uint32(A)>>(uint(bd)%32))
		B = be - int32(uint32(be)>>(uint(bd)%32))
	} else {
		B = 1 - (bb + bc)
	}
	bf = c ^ aR + dd
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bh = (z ^ ba) & 65535
	C = bg * bh
	if C != 0 {
		bi = 16
		bj = C&65535 - int32(uint32(C)>>(uint(bi)%32))
		D = bj - int32(uint32(bj)>>(uint(bi)%32))
	} else {
		D = 1 - (bg + bh)
	}
	bk = (B ^ bf + D) & 65535
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	E = bk * bl
	if E != 0 {
		bm = 16
		bn = E&65535 - int32(uint32(E)>>(uint(bm)%32))
		d = bn - int32(uint32(bn)>>(uint(bm)%32))
	} else {
		d = 1 - (bk + bl)
	}
	bo = d + D
	bp = (d ^ z) & 65535
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	F = bp * bq
	if F != 0 {
		br = 16
		bs = F&65535 - int32(uint32(F)>>(uint(br)%32))
		G = bs - int32(uint32(bs)>>(uint(br)%32))
	} else {
		G = 1 - (bp + bq)
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bt = de + (bo ^ bf)
	df = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bv = (bo ^ B) & 65535
	H = bu * bv
	if H != 0 {
		bw = 16
		bx = H&65535 - int32(uint32(H)>>(uint(bw)%32))
		I = bx - int32(uint32(bx)>>(uint(bw)%32))
	} else {
		I = 1 - (bu + bv)
	}
	by = d ^ ba + df
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bA = (G ^ bt) & 65535
	J = bz * bA
	if J != 0 {
		bB = 16
		bC = J&65535 - int32(uint32(J)>>(uint(bB)%32))
		K = bC - int32(uint32(bC)>>(uint(bB)%32))
	} else {
		K = 1 - (bz + bA)
	}
	bD = (I ^ by + K) & 65535
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	L = bD * bE
	if L != 0 {
		bF = 16
		bG = L&65535 - int32(uint32(L)>>(uint(bF)%32))
		e = bG - int32(uint32(bG)>>(uint(bF)%32))
	} else {
		e = 1 - (bD + bE)
	}
	bH = e + K
	bI = (e ^ G) & 65535
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	N = bI * bJ
	if N != 0 {
		bK = 16
		bL = N&65535 - int32(uint32(N)>>(uint(bK)%32))
		O = bL - int32(uint32(bL)>>(uint(bK)%32))
	} else {
		O = 1 - (bI + bJ)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bM = dg + (bH ^ by)
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	bO = (bH ^ I) & 65535
	P = bN * bO
	if P != 0 {
		bP = 16
		bQ = P&65535 - int32(uint32(P)>>(uint(bP)%32))
		Q = bQ - int32(uint32(bQ)>>(uint(bP)%32))
	} else {
		Q = 1 - (bN + bO)
	}
	bR = e ^ bt + dh
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bT = (O ^ bM) & 65535
	R = bS * bT
	if R != 0 {
		bU = 16
		bV = R&65535 - int32(uint32(R)>>(uint(bU)%32))
		S = bV - int32(uint32(bV)>>(uint(bU)%32))
	} else {
		S = 1 - (bS + bT)
	}
	bW = (Q ^ bR + S) & 65535
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	T = bW * bX
	if T != 0 {
		bY = 16
		bZ = T&65535 - int32(uint32(T)>>(uint(bY)%32))
		f = bZ - int32(uint32(bZ)>>(uint(bY)%32))
	} else {
		f = 1 - (bW + bX)
	}
	b0 = f + S
	b1 = (f ^ O) & 65535
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	U = b1 * b2
	if U != 0 {
		b3 = 16
		b4 = U&65535 - int32(uint32(U)>>(uint(b3)%32))
		V = b4 - int32(uint32(b4)>>(uint(b3)%32))
	} else {
		V = 1 - (b1 + b2)
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	b5 = di + (b0 ^ bR)
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	b7 = (b0 ^ Q) & 65535
	W = b6 * b7
	if W != 0 {
		b8 = 16
		b9 = W&65535 - int32(uint32(W)>>(uint(b8)%32))
		X = b9 - int32(uint32(b9)>>(uint(b8)%32))
	} else {
		X = 1 - (b6 + b7)
	}
	ca = f ^ bM + dj
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	cc = (V ^ b5) & 65535
	Y = cb * cc
	if Y != 0 {
		cd = 16
		ce = Y&65535 - int32(uint32(Y)>>(uint(cd)%32))
		Z = ce - int32(uint32(ce)>>(uint(cd)%32))
	} else {
		Z = 1 - (cb + cc)
	}
	cf = (X ^ ca + Z) & 65535
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	aa = cf * cg
	if aa != 0 {
		ch = 16
		ci = aa&65535 - int32(uint32(aa)>>(uint(ch)%32))
		g = ci - int32(uint32(ci)>>(uint(ch)%32))
	} else {
		g = 1 - (cf + cg)
	}
	cj = g + Z
	ck = (g ^ V) & 65535
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	ab = ck * cl
	if ab != 0 {
		cm = 16
		cn = ab&65535 - int32(uint32(ab)>>(uint(cm)%32))
		ac = cn - int32(uint32(cn)>>(uint(cm)%32))
	} else {
		ac = 1 - (ck + cl)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	co = dk + (cj ^ ca)
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	cq = (cj ^ X) & 65535
	ad = cp * cq
	if ad != 0 {
		cr = 16
		cs = ad&65535 - int32(uint32(ad)>>(uint(cr)%32))
		ae = cs - int32(uint32(cs)>>(uint(cr)%32))
	} else {
		ae = 1 - (cp + cq)
	}
	ct = g ^ b5 + dl
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	cv = (ac ^ co) & 65535
	af = cu * cv
	if af != 0 {
		cw = 16
		cx = af&65535 - int32(uint32(af)>>(uint(cw)%32))
		ag = cx - int32(uint32(cx)>>(uint(cw)%32))
	} else {
		ag = 1 - (cu + cv)
	}
	cy = (ae ^ ct + ag) & 65535
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	ah = cy * cz
	if ah != 0 {
		cA = 16
		cB = ah&65535 - int32(uint32(ah)>>(uint(cA)%32))
		h = cB - int32(uint32(cB)>>(uint(cA)%32))
	} else {
		h = 1 - (cy + cz)
	}
	cC = h + ag
	cD = (h ^ ac) & 65535
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	ai = cD * cE
	if ai != 0 {
		cF = 16
		cG = ai&65535 - int32(uint32(ai)>>(uint(cF)%32))
		aj = cG - int32(uint32(cG)>>(uint(cF)%32))
	} else {
		aj = 1 - (cD + cE)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	cH = dm + (cC ^ ct)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	cJ = (cC ^ ae) & 65535
	ak = cI * cJ
	if ak != 0 {
		cK = 16
		cL = ak&65535 - int32(uint32(ak)>>(uint(cK)%32))
		al = cL - int32(uint32(cL)>>(uint(cK)%32))
	} else {
		al = 1 - (cI + cJ)
	}
	cM = h ^ co + dn
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	cO = (aj ^ cH) & 65535
	am = cN * cO
	if am != 0 {
		cP = 16
		cQ = am&65535 - int32(uint32(am)>>(uint(cP)%32))
		an = cQ - int32(uint32(cQ)>>(uint(cP)%32))
	} else {
		an = 1 - (cN + cO)
	}
	cR = (al ^ cM + an) & 65535
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	ao = cR * cS
	if ao != 0 {
		cT = 16
		cU = ao&65535 - int32(uint32(ao)>>(uint(cT)%32))
		i = cU - int32(uint32(cU)>>(uint(cT)%32))
	} else {
		i = 1 - (cR + cS)
	}
	cV = i + an
	cW = (i ^ aj) & 65535
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	ap = cW * cX
	if ap != 0 {
		cY = 16
		cZ = ap&65535 - int32(uint32(ap)>>(uint(cY)%32))
		c0 = cZ - int32(uint32(cZ)>>(uint(cY)%32))
	} else {
		c0 = 1 - (cW + cX)
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	c2 = (cV ^ al) & 65535
	aq = c1 * c2
	if aq != 0 {
		c3 = 16
		c4 = aq&65535 - int32(uint32(aq)>>(uint(c3)%32))
		c5 = c4 - int32(uint32(c4)>>(uint(c3)%32))
	} else {
		c5 = 1 - (c2 + c1)
	}
	c6 = 65535
	c7 = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5&c6 | (do+(i^cH))<<(uint(c7)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = (dp+(cV^cM))&c6 | c0<<(uint(c7)%32)
	return
}
func Fn20038(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var p, i, ao, ap, A, aq, q, ar, as, B, r, at, C, au, D, E int64
	var av, aw, ax, c, f, F, ay, az, aA, G, H, s, I, aB, aC, b int64
	var bk, bl, bm, bn, aD, aE, aF, t, aG, J, aH, aI, d, aJ, aK, u int64
	var K, L, aL, N, g, O, e, aM, aN, h int64
	var j, bo, aO, P, bp, aP, bq, br, Q, bs, bt, bu, aQ, v, aR, bv int32
	var aS, bw, bx, by, bz, bA, aT, bB, aU, bC, aV, aW, bD, bE, bF, R int32
	var S, bG, T, aX, U, bH, aY, aZ, V, bI, W, w, a0, bJ, bK, a1 int32
	var bL, bM, X, a2, bN, bO, bP, a3, a4, a5, x, Y, bQ, bR, bS, Z int32
	var aa, bT, bU, a6, a7, bV, bW, a8, ab, a9, bX, ac, ad, bY, bZ, ae int32
	var b0, b1, y, z, k, ba, bb, bc, b2, bd, af, l, ag, ah, be, ai int32
	var aj, bf, ak, bg, n, bh, bi, bj, b3, al, am, o, b4, an, b5, b6 int32
	p = 0
	i = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[98]))))
	switch bo {
	case 0:
		goto v
	case 1:
		goto w
	case 2, 27:
		d = i
		goto b
	case 3:
		goto h
	case 4, 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		goto C
	case 11:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	case 18:
		goto K
	case 19:
		goto L
	case 20:
		goto M
	case 21:
		goto N
	case 22:
		goto O
	case 23:
		goto P
	case 24:
		goto Q
	case 25:
		goto R
	case 26:
		goto S
	default:
	case 29:
		goto T
	case 30:
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
a:
	h = 1
c:
	return h
d:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o&255)+uint32(_consts[99]))))
	if b4&70 == 0 {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	an = base.I32_wrap_i64(e) + l0 + 1
	aM = e
V:
	aN = aM + 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[99]))))
	if b6&70 != 0 {
		an = an + 1
		aM = aN
		goto V
	}
	h = aN
	goto c
f:
	y = 0
	u = p
	z = aW
	k = aV
W:
	if uint32((z-58)&255) <= 245 {
		goto X
	}
	bc = k
Y:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+(l0+1)))))
	y = y + 1
	u = u + 1
	z = b2
	k = bc
	goto W
b:
	ae = l0 + base.I32_wrap_i64(d)
	aJ = d - 1
Z:
	aK = aJ + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[99]))))
	if b1&70 != 0 {
		ae = ae + 1
		aJ = aK
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	return aK
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 110
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	return 0
U:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bY != 187 {
		d = i
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bZ != 191 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	return 3
v:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bW != 39 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 155
	a8 = l0 + 1
	aF = 1
aa:
	t = aF + 1
	ab = a8 + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[99]))))
	if bX&8 != 0 {
		a8 = ab
		aF = t
		goto aa
	}
	if a9 == 39 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	ac = ab
	J = t
ad:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad == 0 {
		goto j
	}
	if ad == 39 {
		goto j
	}
	ac = ac + 1
	J = J + 1
	goto ad
w:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[98]))))
	if 2 < uint32(bM) {
		d = i
		goto b
	}
	X = l0 + 2
	aC = 1
ae:
	b = aC + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[98]))))
	if uint32(bN) < 3 {
		X = X + 1
		aC = b
		goto ae
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[99]))))
	if bO&70 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(b)-1))))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[100]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[100]))))
	bm = base.I64_rem_s(b^(bk*3^bl<<2), int64(127))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bm))+uint32(_consts[101]))))
	if a4 != 0 {
		goto ag
	}
k:
	return b
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aY == 0 {
		goto ah
	}
	aZ = aY
	c = 1
	f = p
ai:
	V = aZ & 255
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[99]))))
	if bI&70 != 0 {
		goto aj
	}
	if V != 40 {
		goto l
	}
	if f <= 0 {
		goto l
	}
	W = l0 + base.I32_wrap_i64(c) + 1
	F = c + 1
ak:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if w == 0 {
		goto al
	}
	ay = F + 1
	if w != 41 {
		goto am
	}
an:
	if w == 41 {
		h = ay
		goto c
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	return F
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 157
	U = l0 + 1
	aw = p
ao:
	ax = aw + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 246 <= uint32((bH-58)&255) {
		U = U + 1
		aw = ax
		goto ao
	}
	h = ax
	goto c
ap:
	T = l0 + 1
	E = 1
aq:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aX == 0 {
		goto ar
	}
	av = E + 1
	if aX != 93 {
		T = T + 1
		E = av
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	return av
h:
	aV = 156
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aW != 48 {
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bD|32 != 120 {
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[99]))))
	if bF&8 == 0 {
		goto f
	}
	R = l0 + 3
	D = 3
as:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[99]))))
	if bG&8 == 0 {
		goto at
	}
au:
	R = R + 1
	D = D + 1
	goto as
S:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if 245 < uint32((bC-58)&255) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 142
	goto a
av:
	if j == 39 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	return r
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	return au
ax:
	B = 1
	aT = aO
ay:
	if j == aT&255 {
		goto az
	}
	at = B
aA:
	C = at + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(C)))))
	if aU != 0 {
		B = C
		aT = aU
		goto ay
	}
	au = C
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 115
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 103
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 25
	goto a
C:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bA != 124 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 112
	return 2
H:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bz != 61 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	return 2
F:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch by - 61 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 55
	goto a
E:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch bx - 60 {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 57
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 54
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bw == 61 {
		goto aI
	}
	as = 1
aJ:
	return as
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 111
	goto a
I:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bu != 42 {
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aQ == 0 {
		goto i
	}
	v = l0 + 3
	q = 3
	aR = aQ
aK:
	if aR&255 == 42 {
		goto aL
	}
aM:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS == 0 {
		ar = q
		goto n
	}
	v = v + 1
	q = q + 1
	aR = aS
	goto aK
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 109
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 107
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 22
	goto a
D:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch br - 45 {
	case 0:
		goto aN
	default:
	case 17:
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 108
	goto a
z:
	P = l0 + 1
	ao = p
aP:
	ap = ao + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aP = 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[99]))))
	if bq&aP != 0 {
		P = P + aP
		ao = ap
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 184
	return ap
A:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aO != 0 {
		goto ax
	}
	au = 1
	goto m
B:
	if j != 93 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 60
	return 1
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 113
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bt == 62 {
		goto aQ
	}
	aq = 2
aR:
	return aq
aN:
	Q = l0 + 2
	A = 2
aS:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bs {
	case 0, 10:
		goto aT
	default:
	}
	Q = Q + 1
	A = A + 1
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	return A
aQ:
	aq = 3
	goto aR
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 185
	return ar
aU:
	ar = q + 1
	goto n
aL:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bv == 47 {
		goto aU
	}
	goto aM
aI:
	as = 2
	goto aJ
aF:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 105
	return 2
aH:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 53
	return 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 56
	return 2
aE:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 106
	return 2
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 58
	return 2
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 104
	goto a
az:
	r = B + 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(r)))))
	if bB != j {
		goto av
	}
	at = r
	goto aA
aw:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 118
	return r
at:
	if S != 95 {
		e = D
		o = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 183
	goto au
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	return E
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 186
	return aB
ah:
	aB = 1
	goto o
aV:
	if I != 0 {
		h = s
		goto c
	}
	aB = s
	goto o
g:
	goto aV
p:
	H = aA + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(H)))))
	if a1 != 0 {
		aZ = a1
		c = H
		f = G
		goto ai
	}
	s = H
	I = G
	goto g
aj:
	aA = c
	G = f + 1
	goto p
l:
	if V != 58 {
		s = c
		I = f
		goto g
	}
	az = c + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+base.I32_wrap_i64(az)))))
	if bK != 58 {
		s = c
		I = f
		goto g
	}
	aA = az
	G = f
	goto p
am:
	a0 = 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[99]))))
	if bJ&a0 == 0 {
		W = W + a0
		F = ay
		goto ak
	}
	goto an
af:
	d = b + 1
	goto b
q:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bV
	goto k
ag:
	a5 = a4
aW:
	x = a5 & 255
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[103]))))
	if b != bn {
		goto e
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[104]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[105]))))
	if a3&223 != bQ {
		goto e
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[106]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bR != bS&223 {
		goto e
	}
	if b < 3 {
		goto q
	}
	aD = b - 2
	Z = l0 + 2
	aa = Y + 23762786
aX:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bT != bU&223 {
		goto e
	}
	a6 = 1
	aE = aD - 1
	if aE != 0 {
		aD = aE
		Z = Z + a6
		aa = aa + a6
		goto aX
	}
	goto q
e:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))))
	if a7 != 0 {
		a5 = a7
		goto aW
	}
	goto k
r:
	return aI + aH
ab:
	aG = 1
	if t&aG == 0 {
		aH = t
		aI = aG
		goto r
	}
	goto ac
aY:
	aH = J
	aI = base.I64_extend_i32_u(base.B2i32(ad != 0))
	goto r
j:
	goto aY
s:
	if (n|32)&255 != 101 {
		e = g
		o = n
		goto d
	}
	bi = l0 + bg
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+1))))
	if uint32((bj-58)&255) <= 245 {
		goto aZ
	}
a0:
	if bh == 156 {
		goto a1
	}
a2:
	al = base.I32_wrap_i64(g) + l0 + 2
	O = g + 2
a3:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32((am-58)&255) <= 245 {
		goto a4
	}
a5:
	al = al + 1
	O = O + 1
	goto a3
t:
	l = bd
	L = u
	ah = 154
	ai = k
	af = l
	K = L
	ag = ah
	be = ai
u:
	if af == 0 {
		goto a6
	}
	aj = base.I32_wrap_i64(K)
	aL = K
a7:
	bf = aj + 1
	N = aL + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+(l0+1)))))
	if 245 < uint32((ak-58)&255) {
		aj = bf
		aL = N
		goto a7
	}
	if ak&255 != 95 {
		bg = bf
		g = N
		n = ak
		bh = be
		goto s
	}
	l = 0
	L = N
	ah = 183
	af = l
	K = L
	ag = ah
	goto u
a8:
	bd = 1
	goto t
X:
	ba = z & 255
	if ba == 95 {
		bb = 183
		*(*int32)(unsafe.Add(a, uint32(l1))) = bb
		bc = bb
		goto Y
	}
	if ba != 46 {
		bg = y
		g = u
		n = z
		bh = k
		goto s
	}
	if k != 156 {
		goto a8
	}
	bd = 0
	goto t
a6:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	l = 1
	ai = ag
	af = l
	be = ai
	goto u
aZ:
	switch bj - 43 {
	case 0, 2:
	default:
		e = g
		o = n
		goto d
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+2))))
	if uint32((b3-58)&255) < 246 {
		e = g
		o = n
		goto d
	}
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 154
	goto a2
a4:
	if am&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 183
		goto a5
	}
	e = O
	o = am
	goto d
}
func Fn20055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aZ, a0, k, di, G, H, I, a1, dj, dk, a2, a3, l, J, a4, dl int32
	var dm, dn, K, g, h, a5, a6, L, a7, a8, N, O, a9, do, dp, ba int32
	var bb, bc, bd, be, bf, bg, n, dq, dr, P, Q, R, bh, ds, dt, bi int32
	var bj, S, bk, i, bl, bm, T, bn, bo, U, V, bp, du, dv, bq, br int32
	var bs, bt, bu, bv, bw, o, dw, dx, W, X, Y, bx, dy, dz, by, bz int32
	var Z, bA, bB, aa, p, bC, bD, bE, ab, bF, bG, ac, bH, dA, dB, bI int32
	var bJ, bK, bL, bM, bN, bO, q, dC, dD, ad, ae, af, bP, dE, dF, bQ int32
	var bR, ag, bS, bT, ah, ai, r, bU, bV, bW, dG, dH, s, bX, bY, dI int32
	var dJ, aj, t, ak, bZ, dK, dL, u, al, b0, dM, am, b1, b2, an, b3 int32
	var b4, b5, ao, b6, dN, dO, b7, b8, b9, ca, cb, cc, v, dP, dQ, ap int32
	var aq, ar, cd, dR, dS, dT, ce, cf, dU, cg, dV, dW, dX, as, ch, ci int32
	var at, cj, ck, cl, au, cm, dY, dZ, cn, co, cp, cq, cr, cs, w, d0 int32
	var d1, av, aw, ax, ct, d2, d3, d4, cu, cv, d5, cw, ay, az, j, cx int32
	var cy, aA, cz, cA, cB, aB, aC, cC, d6, d7, cD, cE, cF, cG, cH, cI int32
	var cJ, x, d8, d9, aD, aE, aF, cK, ea, eb, cL, cM, aG, cN, cO, aH int32
	var aI, aJ, aK, aL, aM, aN, e, f, ec, b, c, ed, ee, y, aO, cP int32
	var ef, eg, eh, aP, cQ, cR, aQ, cS, cT, cU, aR, cV, ei, ej, cW, cX int32
	var cY, cZ, c0, c1, z, ek, el, aS, aT, aU, c2, em, en, eo, c3, c4 int32
	var ep, c5, d, A, aV, c6, eq, er, B, aW, c7, es, et, C, aX, c8 int32
	var eu, ev, D, c9, ew, ex, da, db, dc, dd, de, df, E, ey, ez, F int32
	var aY, dg, eA, eB, eC, dh, eD int32
	if l2 != 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(K)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h == 0 {
		goto A
	}
	a5 = 0
	a6 = h
	L = l1 + 1
B:
	a7 = (a5 + a6&223) * -1640531535
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a8 != 0 {
		a5 = a7
		a6 = a8
		L = L + 1
		goto B
	}
	N = a7
C:
	O = g + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if a9 != 0 {
		goto D
	}
	bb = g + 12
	bc = g + 16
E:
	bd = 25702500
	be = *(*int32)(unsafe.Add(a, uint32(bb)))
	if be == 0 {
		S = bd
		goto d
	}
	bf = bc
	bg = be
F:
	n = *(*int32)(unsafe.Add(a, uint32(bf)))
	dq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if N != dq {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = l1
	Q = dr
G:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if R == bh {
		goto H
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[100]))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[100]))))
	if ds != dt {
		goto i
	}
I:
	bi = 1
	P = P + bi
	Q = Q + bi
	goto G
J:
	A = 7
K:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[108]))))
	if aV == c6 {
		goto L
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[100]))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[100]))))
	if eq == er {
		goto j
	}
	B = 7
M:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[109]))))
	if aW == c7 {
		goto N
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[100]))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[100]))))
	if es == et {
		goto k
	}
	C = 7
O:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[110]))))
	if aX == c8 {
		goto P
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[100]))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[100]))))
	if eu == ev {
		goto l
	}
	return 0
a:
	return d
m:
	j = *(*int32)(unsafe.Add(a, uint32(az+ay<<4)+12))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cx == 0 {
		goto Q
	}
	cy = 0
	aA = l1 + 1
	cz = cx
R:
	cA = (cy + cz&223) * -1640531535
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cB != 0 {
		cy = cA
		aA = aA + 1
		cz = cB
		goto R
	}
	aB = cA
S:
	aC = j + 8
	cC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cC != 0 {
		goto T
	}
	cE = j + 12
	cF = j + 16
U:
	cG = 25702500
	cH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if cH == 0 {
		aG = cG
		goto e
	}
	cI = cH
	cJ = cF
V:
	x = *(*int32)(unsafe.Add(a, uint32(cJ)))
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aB != d8 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aD = l1
	aE = d9
W:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aF == cK {
		goto X
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[100]))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[100]))))
	if ea != eb {
		goto n
	}
Y:
	cL = 1
	aD = aD + cL
	aE = aE + cL
	goto W
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < aZ {
		goto Z
	}
aa:
	l = 0
ab:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[111]))))
	if J == a4 {
		goto ac
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[100]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[100]))))
	if dl == dm {
		goto o
	}
	return 0
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
ad:
	di = *(*int32)(unsafe.Add(a, uint32(a0+k<<4)))
	G = l2
	H = di
ae:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I == a1 {
		goto af
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[100]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[100]))))
	if dj != dk {
		goto ag
	}
ah:
	a2 = 1
	G = G + a2
	H = H + a2
	goto ae
ag:
	a3 = k + 1
	if a3 != aZ {
		k = a3
		goto ad
	}
	goto aa
af:
	if I != 0 {
		goto ah
	}
	ay = k
	az = a0
	goto m
o:
	l = l + 1
	goto ab
ai:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 0
	az = dn
	goto m
ac:
	if J == 0 {
		goto ai
	}
	goto o
A:
	N = 0
	goto C
D:
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	dp = base.I32_rem_u_s(N, do)
	ba = a9 + dp<<3
	bb = ba
	bc = ba + 4
	goto E
d:
	bk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bk != 0 {
		d = bk
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if h == 0 {
		goto aj
	}
	bl = 0
	bm = h
	T = l1 + 1
ak:
	bn = (bl + bm&223) * -1640531535
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bo != 0 {
		bl = bn
		bm = bo
		T = T + 1
		goto ak
	}
	U = bn
al:
	V = i + 8
	bp = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bp != 0 {
		goto am
	}
	br = i + 12
	bs = i + 16
an:
	bt = 25702500
	bu = *(*int32)(unsafe.Add(a, uint32(br)))
	if bu == 0 {
		Z = bt
		goto f
	}
	bv = bs
	bw = bu
ao:
	o = *(*int32)(unsafe.Add(a, uint32(bv)))
	dw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if U != dw {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	W = l1
	X = dx
ap:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if Y == bx {
		goto aq
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[100]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[100]))))
	if dy != dz {
		goto p
	}
ar:
	by = 1
	W = W + by
	X = X + by
	goto ap
as:
	S = bd
	goto d
i:
	bj = bg - 1
	if bj != 0 {
		bf = n
		bg = bj
		goto F
	}
	goto as
H:
	if R != 0 {
		goto I
	}
	S = n
	goto d
aj:
	U = 0
	goto al
am:
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	dv = base.I32_rem_u_s(U, du)
	bq = bp + dv<<3
	br = bq
	bs = bq + 4
	goto an
f:
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bA != 0 {
		d = bA
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 3 <= bB {
		goto at
	}
au:
	ah = 0
	if l1 == ah {
		goto av
	}
	ai = l1
	r = 9004815
	bU = 8
aw:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bV == 0 {
		goto ax
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[100]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[100]))))
	if bW != dH {
		bY = bW
		goto q
	}
	s = 1
	bX = bU - s
	if uint32(s) < uint32(bX) {
		ai = ai + s
		r = r + s
		bU = bX
		goto aw
	}
	aj = 0
r:
	if aj != 0 {
		d = ah
		goto a
	}
	t = 7
ay:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[109]))))
	if ak == bZ {
		goto az
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[100]))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[100]))))
	if dK == dL {
		goto s
	}
	u = 7
aA:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))))
	if al == b0 {
		goto aB
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[100]))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[100]))))
	if dV != dW {
		d = ah
		goto a
	}
aC:
	u = u + 1
	goto aA
aD:
	Z = bt
	goto f
p:
	bz = bw - 1
	if bz != 0 {
		bv = o
		bw = bz
		goto ao
	}
	goto aD
aq:
	if Y != 0 {
		goto ar
	}
	Z = o
	goto f
at:
	aa = 2
aE:
	p = *(*int32)(unsafe.Add(a, uint32(K+aa<<4)+12))
	bC = 0
	if h != 0 {
		goto aF
	}
	ac = bC
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bH != 0 {
		goto aH
	}
	bJ = p + 12
	bK = p + 16
aI:
	bL = 25702500
	bM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bM == 0 {
		ag = bL
		goto g
	}
	bN = bK
	bO = bM
aJ:
	q = *(*int32)(unsafe.Add(a, uint32(bN)))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ac != dC {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ad = l1
	ae = dD
aK:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if af == bP {
		goto aL
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[100]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[100]))))
	if dE != dF {
		goto t
	}
aM:
	bQ = 1
	ad = ad + bQ
	ae = ae + bQ
	goto aK
aF:
	bD = bC
	bE = h
	ab = l1 + 1
aN:
	bF = (bD + bE&223) * -1640531535
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bG != 0 {
		bD = bF
		bE = bG
		ab = ab + 1
		goto aN
	}
	ac = bF
	goto aG
aH:
	dA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dB = base.I32_rem_u_s(ac, dA)
	bI = bH + dB<<3
	bJ = bI
	bK = bI + 4
	goto aI
g:
	bS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if bS != 0 {
		d = bS
		goto a
	}
	bT = aa + 1
	if bT != bB {
		aa = bT
		goto aE
	}
	goto au
aO:
	ag = bL
	goto g
t:
	bR = bO - 1
	if bR != 0 {
		bN = q
		bO = bR
		goto aJ
	}
	goto aO
aL:
	if af != 0 {
		goto aM
	}
	ag = q
	goto g
av:
	aj = -1
	goto r
q:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[100]))))
	aj = bY - dJ
	goto r
ax:
	bY = 0
	goto q
s:
	t = t + 1
	goto ay
aP:
	dX = 8598279
	as = 0
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if ch == as {
		goto aQ
	}
	ci = ch
	at = 8598280
	cj = as
aR:
	ck = (cj + ci&223) * -1640531535
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cl != 0 {
		ci = cl
		at = at + 1
		cj = ck
		goto aR
	}
	au = ck
aS:
	cm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if cm != 0 {
		goto aT
	}
	co = i + 12
	cp = i + 16
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(co)))
	if cq != 0 {
		goto aV
	}
aW:
	d5 = *(*int32)(unsafe.Add(a, _consts[112]))
	cw = d5
aX:
	return cw
az:
	if ak == 0 {
		goto aP
	}
	goto s
aB:
	if al != 0 {
		goto aC
	}
	dM = 8598260
	am = 0
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if b1 == am {
		goto aY
	}
	b2 = b1
	an = 8598261
	b3 = am
aZ:
	b4 = (b3 + b2&223) * -1640531535
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b5 != 0 {
		b2 = b5
		an = an + 1
		b3 = b4
		goto aZ
	}
	ao = b4
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if b6 != 0 {
		goto a1
	}
	b8 = g + 12
	b9 = g + 16
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(b8)))
	if ca != 0 {
		goto a3
	}
a4:
	dU = *(*int32)(unsafe.Add(a, _consts[112]))
	cg = dU
a5:
	return cg
aY:
	ao = am
	goto a0
a1:
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	dO = base.I32_rem_u_s(ao, dN)
	b7 = b6 + dO<<3
	b8 = b7
	b9 = b7 + 4
	goto a2
a3:
	cb = b9
	cc = ca
a6:
	v = *(*int32)(unsafe.Add(a, uint32(cb)))
	dP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if ao != dP {
		goto u
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ap = dQ
	aq = dM
a7:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar == cd {
		goto a8
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[100]))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+uint32(_consts[100]))))
	if dS != dT {
		goto u
	}
a9:
	ce = 1
	ap = ap + ce
	aq = aq + ce
	goto a7
u:
	cf = cc - 1
	if cf != 0 {
		cb = v
		cc = cf
		goto a6
	}
	goto a4
a8:
	if ar != 0 {
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cg = dR
	goto a5
aQ:
	au = as
	goto aS
aT:
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	dZ = base.I32_rem_u_s(au, dY)
	cn = cm + dZ<<3
	co = cn
	cp = cn + 4
	goto aU
aV:
	cr = cp
	cs = cq
ba:
	w = *(*int32)(unsafe.Add(a, uint32(cr)))
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if au != d0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	av = d1
	aw = dX
bb:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax == ct {
		goto bc
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[100]))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[100]))))
	if d3 != d4 {
		goto v
	}
bd:
	cu = 1
	av = av + cu
	aw = aw + cu
	goto bb
v:
	cv = cs - 1
	if cv != 0 {
		cr = w
		cs = cv
		goto ba
	}
	goto aW
bc:
	if ax != 0 {
		goto bd
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cw = d2
	goto aX
Q:
	aB = 0
	goto S
T:
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d7 = base.I32_rem_u_s(aB, d6)
	cD = cC + d7<<3
	cE = cD
	cF = cD + 4
	goto U
e:
	cN = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if cN != 0 {
		d = cN
		goto a
	}
	cO = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aH == cO {
		goto be
	}
	if aH&223 != 83 {
		goto bf
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aI == 0 {
		goto bg
	}
	if aI&223 != 81 {
		goto bh
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aJ == 0 {
		goto bi
	}
	if aJ&223 != 76 {
		goto bj
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aK == 0 {
		goto bk
	}
	if aK&223 != 73 {
		goto bl
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aL == 0 {
		goto bm
	}
	if aL&223 != 84 {
		goto bn
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aM == 0 {
		goto bo
	}
	if aM&223 != 69 {
		goto bp
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aN == 0 {
		goto bq
	}
	if aN == 95 {
		goto br
	}
	e = aN + 23762144
	f = 9004821
c:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b = f
	c = ec
b:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[100]))))
	if c != ee {
		d = cO
		goto a
	}
br:
	if ay == 1 {
		goto J
	}
	y = 7
bs:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[109]))))
	if aO == cP {
		goto bt
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[100]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[100]))))
	if ef == eg {
		goto w
	}
	return 0
bu:
	aG = cG
	goto e
n:
	cM = cI - 1
	if cM != 0 {
		cI = cM
		cJ = x
		goto V
	}
	goto bu
X:
	if aF != 0 {
		goto Y
	}
	aG = x
	goto e
be:
	b = 9004815
	c = 0
	goto b
bf:
	e = aH + 23762144
	f = 9004815
	goto c
bg:
	b = 9004816
	c = 0
	goto b
bh:
	e = aI + 23762144
	f = 9004816
	goto c
bi:
	b = 9004817
	c = 0
	goto b
bj:
	e = aJ + 23762144
	f = 9004817
	goto c
bk:
	b = 9004818
	c = 0
	goto b
bl:
	e = aK + 23762144
	f = 9004818
	goto c
bm:
	b = 9004819
	c = 0
	goto b
bn:
	e = aL + 23762144
	f = 9004819
	goto c
bo:
	b = 9004820
	c = 0
	goto b
bp:
	e = aM + 23762144
	f = 9004820
	goto c
bq:
	b = 9004821
	c = 0
	goto b
w:
	y = y + 1
	goto bs
bv:
	eh = 8598279
	aP = 0
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if cQ == aP {
		goto bw
	}
	cR = cQ
	aQ = 8598280
	cS = aP
bx:
	cT = (cS + cR&223) * -1640531535
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cU != 0 {
		cR = cU
		aQ = aQ + 1
		cS = cT
		goto bx
	}
	aR = cT
by:
	cV = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if cV != 0 {
		goto bz
	}
	cX = j + 12
	cY = j + 16
bA:
	cZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cZ != 0 {
		goto bB
	}
bC:
	ep = *(*int32)(unsafe.Add(a, _consts[112]))
	c5 = ep
bD:
	d = c5
	goto a
bt:
	if aO == 0 {
		goto bv
	}
	goto w
bw:
	aR = aP
	goto by
bz:
	ei = *(*int32)(unsafe.Add(a, uint32(aC)))
	ej = base.I32_rem_u_s(aR, ei)
	cW = cV + ej<<3
	cX = cW
	cY = cW + 4
	goto bA
bB:
	c0 = cY
	c1 = cZ
bE:
	z = *(*int32)(unsafe.Add(a, uint32(c0)))
	ek = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aR != ek {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aS = el
	aT = eh
bF:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if aU == c2 {
		goto bG
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[100]))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[100]))))
	if en != eo {
		goto x
	}
bH:
	c3 = 1
	aS = aS + c3
	aT = aT + c3
	goto bF
x:
	c4 = c1 - 1
	if c4 != 0 {
		c0 = z
		c1 = c4
		goto bE
	}
	goto bC
bG:
	if aU != 0 {
		goto bH
	}
	em = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c5 = em
	goto bD
j:
	A = A + 1
	goto K
h:
	D = *(*int32)(unsafe.Add(a, uint32(az)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if c9 != 0 {
		goto bI
	}
	db = D + 12
	dc = D + 16
bJ:
	dd = *(*int32)(unsafe.Add(a, uint32(db)))
	if dd != 0 {
		goto bK
	}
bL:
	eD = *(*int32)(unsafe.Add(a, _consts[112]))
	return eD
L:
	if aV == 0 {
		goto h
	}
	goto j
k:
	B = B + 1
	goto M
N:
	if aW == 0 {
		goto h
	}
	goto k
l:
	C = C + 1
	goto O
P:
	if aX == 0 {
		goto h
	}
	goto l
bI:
	ew = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ex = base.I32_rem_u_s(int32(1927239730), ew)
	da = c9 + ex<<3
	db = da
	dc = da + 4
	goto bJ
bK:
	de = dd
	df = dc
bM:
	E = *(*int32)(unsafe.Add(a, uint32(df)))
	ey = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if ey != 1927239730 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = 0
bN:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F+ez))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[113]))))
	if aY == dg {
		goto bO
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[100]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[100]))))
	if eB != eC {
		goto y
	}
bP:
	F = F + 1
	goto bN
y:
	dh = de - 1
	if dh != 0 {
		de = dh
		df = E
		goto bM
	}
	goto bL
bO:
	if aY != 0 {
		goto bP
	}
	eA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	return eA
}
func Fn20258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var bU, b, bV, bW, bX, x, bY, bZ, aE, b0, aF, b1, b2, b3, b4, b5 int32
	var b6, b7, y, b8, b9, aG, ca, aH, aI, cb, k, z, cc, aJ, cd, R int32
	var ce, S, c, cf, cg, aK, ch, ci, aL, cj, ck, cl, aM, aN, cm, cn int32
	var o, aO, e, co, aP, aQ, aR, A, cp, cq, T, cr, U, aS, aT, cs int32
	var ct, cu, cv, aU, h, V, aV, aW, B, aX, W, X, C, i, aY, p int32
	var q, cw, aZ, Y, cx, cy, j, cz, Z, cA, cB, cC, a0, cD, cE, cF int32
	var a1, a2, a3, cG, aa, a4, a5, cH, cI, cJ, cK, cL, ab, a6, a7, cM int32
	var cN, a8, a9, cO, cP, cQ, ac, cR, D, ba, bb, ad, E, ae, bc, bd int32
	var be, bf, bg, bh, l, r, n, af, bi, bj, s, cS, cT, f, bk, F int32
	var bl, cU, cV, ag, cW, cX, cY, cZ, ah, G, bm, bn, ai, H, aj, bo int32
	var bp, bq, br, bs, bt, d, c0, c1, bu, I, J, c2, c3, c4, ak, K int32
	var bv, bw, al, L, am, bx, by, bz, bA, bB, bC, c5, c6, bD, bE, N int32
	var an, ao, ap, bF, c7, aq, ar, c8, c9, as, bG, bH, at, au, bI, av int32
	var bJ, aw, bK, ax, O, ay, bL, bM, da, db, az, bN, bO, t, bP, aA int32
	var bQ, dc, dd, aB, aC, bR, bS, de, g, u, df, P, dg, dh, di, v int32
	var Q int32
	var dj, dk, bT, w, dl, aD, dm, dn int64
	bU = m.G0
	b = bU - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l3
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+296))
	if bY != 0 {
		goto n
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+372))
	if aE == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aF = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aF
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+380))
	b2 = base.I32_rem_u_s(aF, b1)
	if b2 != 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+376))
	b4 = m.T0[aE].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b6 + 1
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto p
	}
	y = 0
	if l1 == y {
		Q = y
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b8) <= uint32(l1-1) {
		goto q
	}
	aG = int32(1) << (uint(l1&7) % 32)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = ca + int32(uint32(l1)>>3)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aG&aI != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cc = int32(int64(aG) | int64(aI))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9295377
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+220))
	R = m.T0[cd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, l1, b+144, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	Fn20257(m, l0, 8951073, b+96)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aM = -1
	if R != 3082 {
		v = aM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	v = aM
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bX
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bV
	Q = v + 1
f:
	m.G0 = b + 176
	return Q
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bZ + 1
	goto o
a:
	return 0
p:
	v = -1
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l1
	Fn20257(m, l0, 8431643, b+128)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Q = y
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	Fn20257(m, l0, 8432594, b+112)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Q = y
	goto f
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if df&32 != 0 {
		goto t
	}
	Fn19910(m, u)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	v = g
	goto c
u:
	aN = Fn20299(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aN != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9295351
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	e = o + aO
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aP = 8
	aQ = co << (uint(aP) % 32)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	A = aQ | aR
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T == 0 {
		goto w
	}
x:
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = dj + base.I64_extend_i32_u(A)
y:
	if T == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	h = aU
	V = -1
	aV = 1
A:
	aW = A - 1
	B = (cp | cq<<(uint(aP)%32) - 1) & 65535
	aX = aO - T<<2 + o + 12
	if A == 0 {
		goto B
	}
	W = 1
	X = z - 4
	C = aX + aW<<(uint(W)%32)
	i = V
	aY = aR + aQ
	p = aV
	q = W
C:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cw != 0 {
		goto D
	}
	af = i
	bi = q
E:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dn
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj
	if bi == bj {
		goto F
	}
	s = af
G:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cS <= 0 {
		g = s
		goto b
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cT != 0 {
		d = h
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if A == bk {
		d = f
		goto h
	}
	F = aW
H:
	bl = aX + F<<1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	ag = cU<<8 | cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cX = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, o+ag)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = 1
	G = cZ + ah
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	*(*int32)(unsafe.Add(a, uint32(f+G<<2))) = ag + cX - ah | ag<<16
	bm = int32(uint32(G) >> (uint(ah) % 32))
	if bm == 0 {
		goto i
	}
	ai = G
	aj = bm
	bn = ai
	H = aj
I:
	bo = 2
	bp = f + H<<(uint(bo)%32)
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = f + bn<<(uint(bo)%32)
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(bq) <= uint32(bs) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bs
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
	bt = int32(uint32(H) >> 1)
	if bt != 0 {
		ai = H
		aj = bt
		bn = ai
		H = aj
		goto I
	}
i:
	if 0 < F {
		F = F - 1
		goto H
	}
	d = f
h:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bu = c0 | c1<<8
	if bu != 0 {
		goto J
	}
K:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE == 0 {
		goto L
	}
	N = bE
	an = 0
	ao = B
M:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = d + N<<2
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c7
	aq = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	*(*int32)(unsafe.Add(a, uint32(bF))) = -1
	if uint32(N) < 3 {
		t = aq
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(c9) < uint32(c8) {
		goto N
	}
	as = 2
O:
	bG = d + as<<2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(ar) < uint32(bH) {
		t = aq
		goto g
	}
	au = as
	av = bG
	aw = bH
	ax = 1
	at = au
	bI = av
	bJ = aw
	bK = ax
P:
	*(*int32)(unsafe.Add(a, uint32(d+bK<<2))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bI))) = ar
	O = at << 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < uint32(O) {
		t = ay
		goto g
	}
	bL = O | 1
	bM = 2
	da = *(*int32)(unsafe.Add(a, uint32(d+O<<(uint(bM)%32))))
	db = *(*int32)(unsafe.Add(a, uint32(d+bL<<(uint(bM)%32))))
	if uint32(db) < uint32(da) {
		goto Q
	}
	az = O
R:
	bN = d + az<<2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(bO) <= uint32(ar) {
		au = az
		av = bN
		aw = bO
		ax = at
		at = au
		bI = av
		bJ = aw
		bK = ax
		goto P
	}
	t = ay
g:
	bP = ao & 65535
	aA = int32(uint32(ap) >> 16)
	if uint32(bP) < uint32(aA) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn20257(m, l0, 8432710, b+16)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd != 0 {
		g = s
		goto b
	}
	aB = an
	aC = ao
j:
	bR = z + (aC ^ -1 | -65536) + aB
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if bR == bS {
		g = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	Fn20257(m, l0, 8432619, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	g = s
	goto b
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	c = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf != l1 {
		goto T
	}
U:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ci)
	aL = Fn20219(m, c)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aL == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn20257(m, l0, 8957504, b+80)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	g = -1
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cg
	if l1 == 1 {
		goto V
	}
	aK = 0
W:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aK)
	goto U
V:
	aK = 100
	goto W
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	Fn20257(m, l0, 8645472, b - -64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	g = -1
	goto b
w:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cr != 0 {
		goto y
	}
	goto x
z:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = 8
	aT = int32(uint32((U^base.I32_rotr(U, int32(16)))&-16711936)>>(uint(aS)%32)) ^ base.I32_rotr(U, aS)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cs != 0 {
		goto X
	}
Y:
	cu = Fn20258(m, l0, aT, b+168, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	h = 0
	V = cu
	aV = 0
	goto A
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9296881
	Fn20340(m, l0, aT, 5, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto Y
F:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ch)
	g = af
	goto b
B:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dk
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	s = V
	goto G
D:
	aZ = 1
	Y = aY - aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(C+aZ))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	j = cx | cy<<8
	if base.B2i32(uint32(B) < uint32(j))&base.B2i32(uint32(j) <= uint32(X)) == 0 {
		goto Z
	}
	Z = j + o
	cA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.T0[cA].(func(*base.Module, int32, int32, int32))(m, c, Z, b+144)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	if uint32(z) < uint32(j+cC) {
		goto aa
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cE != 0 {
		goto ab
	}
	a1 = p
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+160)))
	if uint32(a3) < uint32(a2) {
		goto ad
	}
ae:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cL == 0 {
		goto af
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	ac = 1
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	D = cR + ac
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h+D<<2))) = j + cQ - ac | j<<16
	ba = int32(uint32(D) >> (uint(ac) % 32))
	if ba == 0 {
		goto k
	}
	ad = D
	ae = ba
	bb = ad
	E = ae
ag:
	bc = 2
	bd = h + E<<(uint(bc)%32)
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = h + bb<<(uint(bc)%32)
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(be) <= uint32(bg) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bg
	*(*int32)(unsafe.Add(a, uint32(bf))) = be
	bh = int32(uint32(E) >> 1)
	if bh != 0 {
		ad = E
		ae = bh
		bb = ad
		E = ae
		goto ag
	}
k:
	l = i
	r = a1
	n = q
d:
	if 0 < Y {
		C = C - 2
		i = l
		aY = Y
		p = r
		q = n
		goto C
	}
	af = l
	bi = n
	goto E
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + W
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn20257(m, l0, 8431236, b+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	l = i
	r = p
	n = 0
	goto d
aa:
	a0 = 0
	Fn20257(m, l0, 8848723, a0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	l = i
	r = p
	n = a0
	goto d
ab:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if p != 0 {
		goto ah
	}
	if w < bT {
		aD = w
		goto l
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn20257(m, l0, 8610252, b+48)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	aD = dl
l:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aD
	a1 = 0
	goto ac
ah:
	if bT < w {
		goto ai
	}
	aD = w
	goto l
ad:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+162)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+cG-4)))
	a4 = 8
	a5 = int32(uint32((aa^base.I32_rotr(aa, int32(16)))&-16711936)>>(uint(a4)%32)) ^ base.I32_rotr(aa, a4)
	cH = base.I32_div_u_s(a2+(z-5)-a3, X)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cI != 0 {
		goto aj
	}
ak:
	Fn20256(m, l0, 0, a5, cH)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ae
aj:
	Fn20340(m, l0, a5, 3, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto ak
af:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = 8
	a7 = int32(uint32((ab^base.I32_rotr(ab, int32(16)))&-16711936)>>(uint(a6)%32)) ^ base.I32_rotr(ab, a6)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if cM != 0 {
		goto al
	}
am:
	a8 = 0
	dm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	a9 = Fn20258(m, l0, a7, b+168, dm)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if a9 == i {
		l = i
		r = a8
		n = q
		goto d
	}
	Fn20257(m, l0, 8520345, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	l = a9
	r = a8
	n = q
	goto d
al:
	Fn20340(m, l0, a7, 5, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto am
J:
	I = bu
an:
	J = I + o
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = 1
	K = c4 + ak
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d+K<<2))) = I + (c2 | c3<<8) - ak | I<<16
	bv = int32(uint32(K) >> (uint(ak) % 32))
	if bv == 0 {
		goto m
	}
	al = K
	am = bv
	bw = al
	L = am
ao:
	bx = 2
	by = d + L<<(uint(bx)%32)
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = d + bw<<(uint(bx)%32)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(bz) <= uint32(bB) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = bB
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz
	bC = int32(uint32(L) >> 1)
	if bC != 0 {
		al = L
		am = bC
		bw = al
		L = am
		goto ao
	}
m:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bD = c5 | c6<<8
	if bD != 0 {
		I = bD
		goto an
	}
	goto K
L:
	aB = 0
	aC = B
	goto j
N:
	as = 3
	goto O
Q:
	az = bL
	goto R
S:
	bQ = an + (bP ^ -1) + aA
	if t != 0 {
		N = t
		an = bQ
		ao = ap
		goto M
	}
	aB = bQ
	aC = ap
	goto j
t:
	P = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(P)+144))
	*(*int32)(unsafe.Add(a, uint32(P)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(P)+128))
	*(*int32)(unsafe.Add(a, uint32(P)+128)) = dh - 1
	v = g
	goto c
}
func Fn21183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aL, aM, Y, p, g, aN, aO, aP, aQ, aR, Z, aS, aT, aU, q int32
	var aV, aW, aX, aY, aZ, a0, F, a1, a2, a3, G, a4, a5, aa, a6, a7 int32
	var b, a8, a9, ba, bb, ab, bc, bd, be, r, bf, bg, bh, bi, bj, H int32
	var bk, bl, bm, I, bn, bo, bp, bq, j, J, K, L, ac, ad, s, N int32
	var ae, br, bs, bt, t, af, u, ag, O, P, v, f, ah, bu, e, bv int32
	var ai, bw, bx, by, bz, bA, bB, aj, ak, bC, bD, bE, bF, bG, bH, al int32
	var bI, bJ, bK, bL, bM, am, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, an, ao, b0, b1, b2, b3, ap, b4, b5, b6, b7, b8, k int32
	var w, h, Q, aq, ar, as, x, at, b9, R, S, T, y, au, l, z int32
	var A, U, av, ca, cb, B, V, aw, cc, cd, C, W, ax, ce, cf, D int32
	var X, ay, cg, ch, ci, cj, ck, cl, cm, az, cn, i, aA, aB, c, d int32
	var co, n, o, aC, cp int32
	var aD, aE, aF, aG, aH, aI, aJ, aK int64
	_, _ = a2, bl
	E = 0
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < E {
		goto u
	}
	Y = 1
	if l2&Y == 0 {
		goto v
	}
	aC = Y
w:
	cp = m.G0
	m.G0 = cp + 32
	return aC
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	p = 0
	g = 7
	aN = Fn19861(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	if aN != 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[114]))
	if aQ != 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[115]))
	aa = m.T0[a5].(func(*base.Module, int32) int32)(m, 180)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if aa != 0 {
		b = aa
		goto f
	}
	Fn21184(m, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	n = p
	o = g
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	aC = o
	goto w
c:
	return 0
x:
	Fn21184(m, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	n = p
	o = g
	goto d
b:
	Fn21184(m, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	n = p
	o = d
	goto d
f:
	base.MemoryFill(m, b, int32(0), int32(180))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967360
	a8 = Fn19861(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if a8 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, _consts[114]))
	if ba != 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, _consts[115]))
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	j = bp
m:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	J = 8640220
	if j == 0 {
		u = J
		goto h
	}
	if l2 <= 0 {
		u = J
		goto h
	}
	K = J
	L = E
A:
	ac = l1 + L<<2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		t = K
		goto i
	}
	s = 0
B:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s+ad))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))))
	if N == ae {
		goto C
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[100]))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[100]))))
	if bs != bt {
		t = K
		goto i
	}
D:
	s = s + 1
	goto B
y:
	aR = *(*int32)(unsafe.Add(a, _consts[117]))
	Z = m.T0[aR].(func(*base.Module, int32) int32)(m, 180)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(aT) <= 179 {
		goto E
	}
F:
	aD = *(*int64)(unsafe.Add(a, _consts[119]))
	if aD <= 0 {
		goto j
	}
	aE = base.I64_extend_i32_s(Z)
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[120])))
	if aD-aE <= aF {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
j:
	aU = *(*int32)(unsafe.Add(a, _consts[115]))
	q = m.T0[aU].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	if q == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, _consts[122]))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[120]))
	F = aY + a0
	*(*int32)(unsafe.Add(a, _consts[120])) = F
	a1 = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(a1) < uint32(F) {
		goto I
	}
J:
	a2 = 25702052
	a3 = *(*int32)(unsafe.Add(a, _consts[124]))
	G = a3 + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = G
	a4 = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(G) <= uint32(a4) {
		b = q
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = G
	b = q
	goto f
E:
	*(*int32)(unsafe.Add(a, _consts[118])) = 180
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	aG = *(*int64)(unsafe.Add(a, _consts[126]))
	if aG == 0 {
		goto j
	}
	if aF < aG-aE {
		goto j
	}
	c = E
	d = g
	goto b
H:
	Fn21184(m, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	n = p
	o = g
	goto d
I:
	*(*int32)(unsafe.Add(a, _consts[123])) = F
	goto J
g:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	c = b
	d = g
	goto b
z:
	bb = *(*int32)(unsafe.Add(a, _consts[117]))
	ab = m.T0[bb].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(bd) <= 63 {
		goto K
	}
L:
	aH = *(*int64)(unsafe.Add(a, _consts[119]))
	if aH <= 0 {
		goto k
	}
	aI = base.I64_extend_i32_s(ab)
	aJ = int64(*(*uint32)(unsafe.Add(a, _consts[120])))
	if aH-aI <= aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
k:
	be = *(*int32)(unsafe.Add(a, _consts[115]))
	r = m.T0[be].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	if r == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, _consts[122]))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[120]))
	H = bh + bj
	*(*int32)(unsafe.Add(a, _consts[120])) = H
	bk = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(bk) < uint32(H) {
		goto N
	}
O:
	bl = 25702052
	bm = *(*int32)(unsafe.Add(a, _consts[124]))
	I = bm + 1
	*(*int32)(unsafe.Add(a, _consts[124])) = I
	bn = *(*int32)(unsafe.Add(a, _consts[125]))
	if uint32(I) <= uint32(bn) {
		j = r
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = I
	j = r
	goto m
K:
	*(*int32)(unsafe.Add(a, _consts[118])) = 64
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
	aK = *(*int64)(unsafe.Add(a, _consts[126]))
	if aK == 0 {
		goto k
	}
	if aK-aI <= aJ {
		goto g
	}
	goto k
N:
	*(*int32)(unsafe.Add(a, _consts[123])) = H
	goto O
h:
	if j == 0 {
		c = b
		d = g
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag == 0 {
		goto n
	}
	O = b + 153
	P = b + 164
	v = ag
	f = u
l:
	ah = v & 255
	switch ah {
	case 0:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto o
	case 9:
		goto P
	default:
	}
	if ah != 32 {
		goto o
	}
P:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	v = bu
	f = f + 1
	goto l
Q:
	u = t
	goto h
i:
	af = L + 2
	if af < l2 {
		K = t
		L = af
		goto A
	}
	goto Q
C:
	if N != 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	t = br
	goto i
n:
	h = 0
	Q = 23787392
R:
	aq = 128
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	as = int32(uint32(ar)>>5) + h
	if aq <= as {
		goto S
	}
	x = as
T:
	if h < x {
		goto U
	}
	R = h
V:
	if R < 128 {
		h = R
		Q = Q + 2
		goto R
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	if l2 <= S {
		aB = S
		goto p
	}
	T = 0
W:
	y = 1
	au = l1 + T<<2
	l = *(*int32)(unsafe.Add(a, uint32(au)))
	if l == 0 {
		c = b
		d = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(au)+4))
	A = 0
X:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A+l))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[127]))))
	if U == av {
		goto Y
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[100]))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[100]))))
	if ca == cb {
		goto q
	}
	B = 0
Z:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B+l))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[128]))))
	if V == aw {
		goto aa
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[100]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[100]))))
	if cc == cd {
		goto r
	}
	C = 0
ab:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))))
	if W == ax {
		goto ac
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[100]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[100]))))
	if ce == cf {
		goto s
	}
	D = 0
ad:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[116]))))
	if X == ay {
		goto ae
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[100]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[100]))))
	if cg != ch {
		c = b
		d = y
		goto b
	}
af:
	D = D + 1
	goto ad
a:
	k = f
ag:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch w {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto ah
	case 9:
		v = w
		f = k
		goto l
	default:
	}
	if w == 32 {
		v = w
		f = k
		goto l
	}
ah:
	k = k + 1
	goto ag
o:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(e)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch bv - 67 {
	case 0:
		goto ai
	default:
		c = b
		d = e
		goto b
	case 9:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	case 13:
		goto am
	case 16:
		goto an
	case 23:
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ap - 108 {
	case 0:
		goto ao
	case 1, 2, 3, 5, 6:
		c = b
		d = e
		goto b
	case 4:
		goto ap
	case 7:
		goto aq
	default:
	}
	if ap != 42 {
		c = b
		d = e
		goto b
	}
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+177)) = uint8(b4)
	b5 = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+175)) = uint16(b5)
	goto a
an:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ao - 99 {
	case 0:
		goto ar
	case 1, 2, 3, 4, 5, 6, 7, 9, 11:
		c = b
		d = e
		goto b
	case 8:
		goto as
	case 10:
		goto at
	case 12:
		goto au
	default:
	}
	if ao != 42 {
		c = b
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+171)) = 16843009
	goto a
am:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch bS - 42 {
	case 0:
		goto av
	default:
		c = b
		d = e
		goto b
	case 57:
		goto aw
	case 58:
		goto ax
	case 59:
		goto ay
	case 60:
		goto az
	case 63:
		goto aA
	case 69:
		goto aB
	case 73:
		goto aC
	}
al:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch am - 100 {
	case 0:
		goto aD
	case 1, 2, 3, 4, 5, 6, 7, 9, 10:
		c = b
		d = e
		goto b
	case 8:
		goto aE
	case 11:
		goto aF
	default:
	}
	if am != 42 {
		c = b
		d = e
		goto b
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+163)) = uint8(bN)
	bO = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+161)) = uint16(bO)
	goto a
ak:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch al - 99 {
	case 0:
		goto aG
	case 1, 3, 4, 5, 6, 7, 8, 9, 10:
		c = b
		d = e
		goto b
	case 2:
		goto aH
	case 11:
		goto aI
	default:
	}
	if al != 42 {
		c = b
		d = e
		goto b
	}
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(bI)
	bJ = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+158)) = uint16(bJ)
	goto a
aj:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch aj - 67 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 43, 45, 46, 47, 48:
		c = b
		d = e
		goto b
	case 41:
		goto aK
	case 42:
		goto aL
	case 44:
		goto aM
	case 49:
		goto aN
	case 50:
		goto aO
	default:
	}
	if aj != 42 {
		c = b
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 16843009
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+178)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(ak)
	goto a
ai:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch ai - 99 {
	case 0:
		goto aP
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 13, 14, 15:
		c = b
		d = e
		goto b
	case 3:
		goto aQ
	case 11:
		goto aR
	case 12:
		goto aS
	case 16:
		goto aT
	default:
	}
	if ai != 42 {
		c = b
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+149)) = 16843009
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+179)) = uint8(bw)
	goto a
aS:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+179)) = uint8(bB)
	goto a
aT:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bA)
	goto a
aR:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(bz)
	goto a
aQ:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+150)) = uint8(by)
	goto a
aP:
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+149)) = uint8(bx)
	goto a
aJ:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+178)) = uint8(bH)
	goto a
aO:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+157)) = uint8(bG)
	goto a
aN:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(bF)
	goto a
aM:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(bE)
	goto a
aL:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+154)) = uint8(bD)
	goto a
aK:
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bC)
	goto a
aI:
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(bM)
	goto a
aH:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+159)) = uint8(bL)
	goto a
aG:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+158)) = uint8(bK)
	goto a
aF:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+163)) = uint8(bR)
	goto a
aE:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(bQ)
	goto a
aD:
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(bP)
	goto a
av:
	an = 16843009
	*(*int32)(unsafe.Add(a, uint32(P)+3)) = an
	*(*int32)(unsafe.Add(a, uint32(P))) = an
	goto a
aC:
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+170)) = uint8(bZ)
	goto a
aB:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+169)) = uint8(bY)
	goto a
aA:
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(bX)
	goto a
az:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(bW)
	goto a
ay:
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+166)) = uint8(bV)
	goto a
ax:
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+165)) = uint8(bU)
	goto a
aw:
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bT)
	goto a
au:
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+174)) = uint8(b3)
	goto a
at:
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+173)) = uint8(b2)
	goto a
as:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(b1)
	goto a
ar:
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+171)) = uint8(b0)
	goto a
aq:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+177)) = uint8(b8)
	goto a
ap:
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(b7)
	goto a
ao:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+175)) = uint8(b6)
	goto a
S:
	x = aq
	goto T
U:
	at = x - h
	if at != 0 {
		goto aU
	}
aV:
	R = x
	goto V
aU:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+148+ar&31))))
	base.MemoryFill(m, h+b, b9, at)
	goto aV
p:
	n = b
	o = aB
	goto d
q:
	A = A + 1
	goto X
e:
	if i == 0 {
		goto aW
	}
t:
	if i != 0 {
		c = b
		d = i
		goto b
	}
	aB = 0
	goto p
aX:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	az = cm - 48
	if 2 < uint32(az&255) {
		c = b
		d = y
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if cn != 0 {
		c = b
		d = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	i = 0
	goto e
Y:
	if U == 0 {
		goto aX
	}
	goto q
r:
	B = B + 1
	goto Z
aY:
	ck = Fn21185(m, b, z, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	i = ck
	goto e
aa:
	if V == 0 {
		goto aY
	}
	goto r
s:
	C = C + 1
	goto ab
aZ:
	ci = Fn21185(m, b, z, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto c
	}
	i = ci
	goto e
ac:
	if W == 0 {
		goto aZ
	}
	goto s
ae:
	if X != 0 {
		goto af
	}
	i = 0
	goto e
aW:
	aA = T + 2
	if aA < l2 {
		T = aA
		goto W
	}
	goto t
	goto t
}
func Fn25976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, Z, aa, B, ab, ac, ad, q, ae, af, ag, ah, o, ai, C, D int32
	var aj, i, ak, E, al, F, am, an, e, ao, G, ap, aq, ar, as, at int32
	var au, p, H, g, k, av, aw, ax, ay, I, az, aA, aB, aC, J, aD int32
	var r, aE, K, aF, L, aG, aH, l, aI, N, s, O, aJ, aK, d, aL int32
	var aM, t, aN, aO, aP, aQ, P, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, j, u, Q, R, a2, a3, a4, a5, a6, v, a7, w, a8, f int32
	var a9, ba, S, x, b, bb, bc, bd, be, bf, bg, h, bh, bi, bj, bk int32
	var bl, bm, T, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, U, y, bx int32
	var V, W, by, c, bz, X, bA, bB, bC, bD, Y, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, z, n, bP int32
	_ = af
	A = 0
	Z = m.G0
	m.G0 = Z - 32
	aa = m.G0
	if aa < A {
		goto j
	}
	B = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B < ab {
		z = B
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	q = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = base.B2i32(q != l3)
	if q != l3 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	o = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = l1 + 1
	if C != l2 {
		g = C
		k = o
		goto g
	}
	D = 0
	aj = m.G0
	i = aj - 16
	m.G0 = i
	ak = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ak <= D {
		goto l
	}
	H = D
m:
	m.G0 = i + 16
	n = H
c:
	bP = m.G0
	m.G0 = bP + 32
	return n
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = z
	goto c
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	I = l2 - 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l0, I, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aB == ax {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	v = m.T0[a6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, l2, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = Fn25978(m, l0, g, l2, l3, v, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = Fn25405(m, 28)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	if w != 0 {
		goto p
	}
	S = 0
q:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f))) = 24042964
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v*37 + S + 597268342
	b = f
r:
	if q != l3 {
		goto s
	}
	if b == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+40))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto u
	}
	h = Fn25405(m, 24)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if h == 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bi {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = Fn26389(m, bm, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if T == 0 {
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	m.T0[bv].(func(*base.Module, int32))(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U != 0 {
		y = U
		goto h
	}
i:
	V = 0
	W = -1232566318
y:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24042568
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W + k
	c = h
b:
	bz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bz {
		goto z
	}
	if c == 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = Fn26389(m, bD, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if Y != 0 {
		goto B
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26382(m, bJ, c, 1, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bL <= 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.T0[bN].(func(*base.Module, int32))(m, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
D:
	z = 0
	goto e
a:
	return 0
k:
	g = l1
	k = A
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 24042424
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	E = o + 41383797
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = Fn26389(m, al, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if F != 0 {
		goto E
	}
	e = Fn25405(m, 16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if e == 0 {
		goto F
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = 24042424
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26382(m, ap, e, 1, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ar <= 0 {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m.T0[at].(func(*base.Module, int32))(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = G
f:
	H = p
	goto m
E:
	an = *(*int32)(unsafe.Add(a, uint32(F)+8))
	p = an
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	p = 0
	goto f
G:
	p = e
	goto f
n:
	aD = *(*int32)(unsafe.Add(a, uint32(J)+24))
	r = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, I, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	K = Fn25976(m, l0, g, l2, r, l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = r - l3
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	l = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if l < L {
		goto H
	}
	Q = K
	R = L
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, l3, R, Q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	b = a4
	goto r
H:
	N = 0
	s = r
	O = K
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	d = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, s+(N-l), l, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aM {
		goto K
	}
	if d == 0 {
		goto L
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = Fn26389(m, aQ, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if P != 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26382(m, aW, d, 1, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aY <= 0 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	m.T0[a0].(func(*base.Module, int32))(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
O:
	j = 0
d:
	u = s - l
	if l < N-l3+u {
		s = u
		O = j
		goto J
	}
	Q = j
	R = u - l3
	goto I
K:
	t = 0
	if d == t {
		j = t
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m.T0[aO].(func(*base.Module, int32))(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	j = t
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto O
M:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.T0[aT].(func(*base.Module, int32))(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	j = aV
	goto d
N:
	j = d
	goto d
o:
	c = 0
	goto b
p:
	ba = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = ba
	goto q
s:
	c = b
	goto b
t:
	c = b
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg*37 + k
	c = b
	goto b
v:
	c = 0
	goto b
h:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = y
	W = bx*37 - 1232566318
	goto y
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	m.T0[bk].(func(*base.Module, int32))(m, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto i
x:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26382(m, bo, b, 1, l4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bq <= 0 {
		y = b
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.T0[bs].(func(*base.Module, int32))(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto i
z:
	X = 0
	if c == X {
		z = X
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.T0[bB].(func(*base.Module, int32))(m, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	n = 0
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto D
B:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	m.T0[bG].(func(*base.Module, int32))(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	n = bI
	goto c
C:
	n = c
	goto c
}
func Fn25978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, ay, g, az, aA, aB, aC, aD, u, v, w, x, H, y, aE, aF int32
	var l, aG, aH, aI, aJ, aK, aL, aM, I, z, aN, aO, aP, aQ, J, K int32
	var i, aR, b, aS, A, L, N, n, o, p, q, e, O, aT, aU, j int32
	var aV, aW, aX, d, aY, aZ, a0, a1, a2, a3, a4, P, a5, Q, R, S int32
	var a6, a7, T, B, a8, U, V, W, a9, ba, X, bb, Y, Z, aa, bc int32
	var bd, r, be, bf, bg, bh, bi, bj, bk, ab, bl, ac, ad, ae, bm, bn int32
	var af, C, bo, ag, ah, ai, bp, bq, aj, br, ak, al, bs, bt, bu, bv int32
	var bw, am, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, s, an, D int32
	var E, ao, t, c, bI, ap, F, bJ, aq, bK, ar, as, at, au, bL, bM int32
	var bN, bO, G, bP, bQ, av, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, h, aw, ax, k int32
	f = 0
	ay = m.G0
	g = ay - 96
	m.G0 = g
	az = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f < az {
		k = f
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < l4 {
		goto h
	}
	J = l1
	K = l4
	i = f
i:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aR {
		k = f
		goto b
	}
	b = Fn25405(m, 72)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	k = f
b:
	m.G0 = g + 96
	return k
a:
	return 0
h:
	u = l1
	v = l4
	w = g - -64
	x = g
	H = f
k:
	y = base.I32_div_s(v, int32(2))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	l = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, u, l3, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(aJ)
	aL = Fn25978(m, l0, u, l, l3, y, l5)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	I = H + 1
	z = v - y
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < z {
		u = l
		v = z
		w = w + 2
		x = x + 4
		H = I
		goto k
	}
	J = l
	K = z
	i = I
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4473924
	*(*int32)(unsafe.Add(a, uint32(b))) = 24042724
	A = 1
	L = K - A
	if L <= A {
		goto l
	}
	N = L
m:
	n = b + 40
	o = b + 16
	p = b + 60
	q = l3 + 1
	e = J
	O = N
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	j = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+36))
	d = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e+1, l3, j)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e != d-1 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != q {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	P = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	R = Q << 2
	*(*int32)(unsafe.Add(a, uint32(n+R))) = P
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(p+Q<<(uint(S)%32)))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(R+o))) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + S
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = 37
	Z = P + (a7*T+j)*T
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	aa = O - 1
	if aa != 0 {
		e = d
		O = aa
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	r = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if d != l2-1 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != q {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	ab = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = ac << 2
	*(*int32)(unsafe.Add(a, uint32(n+ad))) = ab
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(p+ac<<(uint(ae)%32)))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(ad+o))) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm + ae
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = 37
	al = ab + (bn*af+r)*af
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	bs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bs {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = Fn26389(m, bw, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if am != 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26382(m, bC, b, 1, l5)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bE <= 0 {
		s = b
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	m.T0[bG].(func(*base.Module, int32))(m, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
s:
	s = 0
f:
	if i <= 0 {
		k = s
		goto b
	}
	an = 1
	D = i<<(uint(an)%32) + g + 62
	E = i<<2 + g - 4
	ao = i + an
	t = s
t:
	c = Fn25405(m, 28)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if c != 0 {
		goto u
	}
	G = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l5)))
	if G < bP {
		h = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	h = G
c:
	aw = 1
	ax = ao - aw
	if uint32(aw) < uint32(ax) {
		D = D - 2
		E = E - 4
		ao = ax
		t = h
		goto t
	}
	k = h
	goto b
l:
	N = A
	goto m
d:
	B = Fn25976(m, l0, e, d, q, l5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = U << 2
	*(*int32)(unsafe.Add(a, uint32(n+V))) = 0
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(p+U<<(uint(W)%32)))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(V+o))) = B
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + W
	if B != 0 {
		goto v
	}
	X = 0
w:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = 37
	Z = X + (bb*Y+j)*Y
	goto o
v:
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	X = ba
	goto w
e:
	C = Fn25976(m, l0, d, l2, q, l5)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ah = ag << 2
	*(*int32)(unsafe.Add(a, uint32(n+ah))) = 0
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(p+ag<<(uint(ai)%32)))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(ah+o))) = C
	bp = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + ai
	if C != 0 {
		goto x
	}
	aj = 0
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = 37
	al = aj + (br*ak+r)*ak
	goto p
x:
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = bq
	goto y
q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m.T0[bu].(func(*base.Module, int32))(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto s
r:
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.T0[bz].(func(*base.Module, int32))(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(am)+8))
	s = bB
	goto f
g:
	h = 0
	goto c
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = Fn26389(m, bQ, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if av != 0 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26382(m, bW, c, 1, l5)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bY <= 0 {
		goto B
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	m.T0[b0].(func(*base.Module, int32))(m, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto g
u:
	ap = 0
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		goto C
	}
	aq = ap
D:
	if t != 0 {
		goto E
	}
	ar = ap
F:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24042872
	au = 37
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (as*au+aq)*au + ar - 195751071
	bL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bL <= at {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.T0[bN].(func(*base.Module, int32))(m, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto g
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aq = bJ
	goto D
E:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ar = bK
	goto F
A:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m.T0[bT].(func(*base.Module, int32))(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(av)+8))
	h = bV
	goto c
B:
	h = c
	goto c
}
func Fn26034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, H, ae, I, af, ag, ah, l, n, o, w, i, f, ai, aj int32
	var ak, J, al, am, p, x, an, y, g, ao, ap, K, aq, ar, as, q int32
	var z, at, A, b, au, av, aw, L, ax, ay, r, B, az, N, c, aA int32
	var aB, O, aC, aD, aE, s, C, aF, P, t, d, aG, aH, aI, Q, aJ int32
	var aK, u, D, aL, R, e, aM, aN, S, aO, aP, aQ, v, E, aR, T int32
	var U, V, F, aS, W, aT, aU, aV, aW, X, Y, aX, Z, aY, aZ, G int32
	var aa, a0, a1, a2, k, ab, j, h, a3 int32
	ac = m.G0
	m.G0 = ac - 32
	ad = m.G0
	if ad < 0 {
		goto A
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	if uint32(l0) <= 55295 {
		goto B
	}
	if uint32(l0) <= 65535 {
		goto C
	}
	if 1114111 < uint32(l0) {
		l = 3596
		goto f
	}
	if 919551 < uint32(l0) {
		l = 13540
		goto f
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[130]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+ag<<1)+uint32(_consts[131]))))
	l = l0&31 + ah<<2
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[131]))))
	if n&8 == 0 {
		goto D
	}
	o = int32(uint32(n)>>3) & 8190
	w = o + 24075186
	i = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[132]))))
	if i&16384 != 0 {
		goto E
	}
	if i&128 == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i&127)+uint32(_consts[133]))))
	V = 2
	if i&256 != 0 {
		goto F
	}
	F = w + U<<1
G:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	W = aS & 15
	if W == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 2
	h = W
a:
	a3 = m.G0
	m.G0 = a3 + 32
	return h
A:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 24075110
	h = 3
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 24073536
	h = 2
	goto a
c:
	h = j
	goto a
e:
	if k == l0 {
		goto H
	}
	ab = H
I:
	j = ab ^ k
	goto c
B:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[131]))))
	l = l0&31 + ae<<2
	goto f
C:
	if uint32(l0) < 56320 {
		goto J
	}
	I = 0
K:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+I)+uint32(_consts[131]))))
	l = l0&31 + af<<2
	goto f
J:
	I = 640
	goto K
D:
	if n&2 == 0 {
		k = l0
		goto e
	}
	k = l0 + base.I32_extend16_s(n)>>7
	goto e
b:
	if n&2 == 0 {
		goto t
	}
	if i&16 == 0 {
		goto t
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i&15)+uint32(_consts[133]))))
	Y = 0
	if i&256 == Y {
		goto L
	}
	Z = w + X<<2
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	G = aY<<16 | aZ
M:
	if i&1024 != 0 {
		goto N
	}
	aa = G
O:
	h = aa + l0
	goto a
u:
	aT = Fn26035(m, l1, l2, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT != 0 {
		goto b
	}
	aV = Fn26035(m, l1, l2, -1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	if aV == 0 {
		goto b
	}
	h = 962
	goto a
P:
	if l0 != 931 {
		goto b
	}
	goto u
E:
	if l4 != 3 {
		goto v
	}
	if l0 <= 295 {
		goto Q
	}
	switch l0 - 296 {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 7:
		goto b
	case 6:
		goto w
	case 8:
		goto g
	default:
		goto P
	}
v:
	if l0 != 304 {
		goto x
	}
	if l4 != 2 {
		goto x
	}
	h = 105
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 24075104
	h = 3
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 24075098
	h = 3
	goto a
w:
	if l1 == 0 {
		goto h
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	if f < 0 {
		goto h
	}
	if 55296 <= uint32(f) {
		goto R
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[131]))))
	p = f&31 + am<<2
i:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[131]))))
	if x&8 != 0 {
		goto S
	}
	y = x & 96
T:
	if y == 64 {
		goto z
	}
	if y != 96 {
		goto h
	}
U:
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	if g < 0 {
		goto h
	}
	if uint32(g) <= 55295 {
		goto V
	}
	if uint32(g) <= 65535 {
		goto W
	}
	if 1114111 < uint32(g) {
		q = 3596
		goto j
	}
	if 919551 < uint32(g) {
		q = 13540
		goto j
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[130]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+ar<<1)+uint32(_consts[131]))))
	q = g&31 + as<<2
j:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[131]))))
	if z&8 == 0 {
		goto X
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8190)+uint32(_consts[132]))))
	A = int32(uint32(at)>>7) & 96
Y:
	if A == 96 {
		goto U
	}
	if A == 64 {
		goto z
	}
h:
	if l0 == 205 {
		goto p
	}
	if l0 != 296 {
		goto v
	}
	goto o
Q:
	if uint32(l0-73) < 2 {
		goto w
	}
	switch l0 - 204 {
	case 0:
		goto y
	case 1:
		goto p
	default:
		goto b
	}
z:
	switch l0 - 73 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	switch l0 - 204 {
	case 0:
		goto y
	case 1:
		goto p
	default:
	}
	switch l0 - 296 {
	case 0:
		goto o
	default:
		j = 0
		goto c
	case 6:
		goto ab
	}
d:
	return 0
R:
	if 65536 <= uint32(f) {
		goto ac
	}
	if uint32(f) < 56320 {
		goto ad
	}
	J = 0
ae:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&268435454+J)+uint32(_consts[131]))))
	p = f&31 + al<<2
	goto i
ac:
	if 1114111 < uint32(f) {
		p = 3596
		goto i
	}
	if 919551 < uint32(f) {
		p = 13540
		goto i
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[130]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>4)&126+aj<<1)+uint32(_consts[131]))))
	p = f&31 + ak<<2
	goto i
ad:
	J = 640
	goto ae
S:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(x)>>3)&8190)+uint32(_consts[132]))))
	y = int32(uint32(an)>>7) & 96
	goto T
V:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[131]))))
	q = g&31 + ap<<2
	goto j
W:
	if uint32(g) < 56320 {
		goto af
	}
	K = 0
ag:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+K)+uint32(_consts[131]))))
	q = g&31 + aq<<2
	goto j
af:
	K = 640
	goto ag
X:
	A = z & 96
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 24075092
	h = 2
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 24075088
	h = 2
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 24073536
	h = 2
	goto a
x:
	if l0 != 775 {
		goto q
	}
	if l4 != 2 {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, -1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	if b < 0 {
		goto r
	}
	if b == 73 {
		j = 0
		goto c
	}
	if 55296 <= uint32(b) {
		goto ah
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[131]))))
	r = b&31 + ay<<2
k:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[131]))))
	if B&8 != 0 {
		goto ai
	}
	N = B & 96
aj:
	if N != 96 {
		goto r
	}
ak:
	c = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if c < 0 {
		goto q
	}
	if c == 73 {
		goto al
	}
	if uint32(c) <= 55295 {
		goto am
	}
	if uint32(c) <= 65535 {
		goto an
	}
	if 1114111 < uint32(c) {
		s = 3596
		goto l
	}
	if 919551 < uint32(c) {
		s = 13540
		goto l
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[130]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aD<<1)+uint32(_consts[131]))))
	s = c&31 + aE<<2
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[131]))))
	if C&8 == 0 {
		goto ao
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(C)>>3)&8190)+uint32(_consts[132]))))
	P = int32(uint32(aF)>>7) & 96
ap:
	if P == 96 {
		goto ak
	}
q:
	if l0 != 73 {
		goto s
	}
	if l4 != 2 {
		goto s
	}
	t = 305
	if l1 == 0 {
		j = t
		goto c
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	if d < 0 {
		j = t
		goto c
	}
	if d == 775 {
		goto aq
	}
	if 55296 <= uint32(d) {
		goto ar
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[131]))))
	u = d&31 + aK<<2
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[131]))))
	if D&8 != 0 {
		goto as
	}
	R = D & 96
at:
	if R != 96 {
		j = t
		goto c
	}
au:
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	if e < 0 {
		j = t
		goto c
	}
	if e == 775 {
		goto s
	}
	if uint32(e) <= 55295 {
		goto av
	}
	if uint32(e) <= 65535 {
		goto aw
	}
	if 1114111 < uint32(e) {
		v = 3596
		goto n
	}
	if 919551 < uint32(e) {
		v = 13540
		goto n
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[130]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+aP<<1)+uint32(_consts[131]))))
	v = e&31 + aQ<<2
n:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[131]))))
	if E&8 == 0 {
		goto ax
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8190)+uint32(_consts[132]))))
	T = int32(uint32(aR)>>7) & 96
ay:
	if T == 96 {
		goto au
	}
	j = t
	goto c
s:
	if l0 == 304 {
		goto g
	}
	if l0 != 931 {
		goto b
	}
	goto u
aq:
	if l0 != 304 {
		goto b
	}
	goto g
r:
	if l0 == 304 {
		goto g
	}
	goto b
ah:
	if 65536 <= uint32(b) {
		goto az
	}
	if uint32(b) < 56320 {
		goto aA
	}
	L = 0
aB:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+L)+uint32(_consts[131]))))
	r = b&31 + ax<<2
	goto k
az:
	if 1114111 < uint32(b) {
		r = 3596
		goto k
	}
	if 919551 < uint32(b) {
		r = 13540
		goto k
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[130]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+av<<1)+uint32(_consts[131]))))
	r = b&31 + aw<<2
	goto k
aA:
	L = 640
	goto aB
ai:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&8190)+uint32(_consts[132]))))
	N = int32(uint32(az)>>7) & 96
	goto aj
al:
	h = 0
	goto a
am:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[131]))))
	s = c&31 + aB<<2
	goto l
an:
	if uint32(c) < 56320 {
		goto aC
	}
	O = 0
aD:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+O)+uint32(_consts[131]))))
	s = c&31 + aC<<2
	goto l
aC:
	O = 640
	goto aD
ao:
	P = C & 96
	goto ap
ar:
	if 65536 <= uint32(d) {
		goto aE
	}
	if uint32(d) < 56320 {
		goto aF
	}
	Q = 0
aG:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+Q)+uint32(_consts[131]))))
	u = d&31 + aJ<<2
	goto m
aE:
	if 1114111 < uint32(d) {
		u = 3596
		goto m
	}
	if 919551 < uint32(d) {
		u = 13540
		goto m
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[130]))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+aH<<1)+uint32(_consts[131]))))
	u = d&31 + aI<<2
	goto m
aF:
	Q = 640
	goto aG
as:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8190)+uint32(_consts[132]))))
	R = int32(uint32(aL)>>7) & 96
	goto at
av:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[131]))))
	v = e&31 + aN<<2
	goto n
aw:
	if uint32(e) < 56320 {
		goto aH
	}
	S = 0
aI:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+S)+uint32(_consts[131]))))
	v = e&31 + aO<<2
	goto n
aH:
	S = 640
	goto aI
ax:
	T = E & 96
	goto ay
F:
	F = w + U<<(uint(V)%32) + V
	goto G
t:
	if i&1 == 0 {
		k = l0
		goto e
	}
	if i&256 == 0 {
		goto aJ
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[134]))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))))
	k = a1<<16 | a2
	goto e
L:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(w+X<<1))))
	G = aX
	goto M
N:
	aa = Y - G
	goto O
aJ:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[134]))))
	k = a0
	goto e
H:
	ab = -1
	goto I
}
func Fn26271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, e, I, w, x, aK, d, b4, b5, aL, aM, q, u, r, v, s int32
	var f, y, b6, J, b7, b8, z, aN, aO, ak, aP, b9, aQ, aR, ca, aS int32
	var cb, al, aT, cc, aU, aV, cd, g, h, j, K, ce, aW, cf, aX, aY int32
	var aZ, cg, am, ch, a0, ci, a1, an, a2, L, cj, ck, a3, cl, a4, a5 int32
	var ao, n, a6, p, a7, a8, cm, cn, a9, co, ba, bb, bc, A, N, cp int32
	var cq, B, bd, be, ap, bf, bg, cr, bh, cs, aq, bi, ct, ar, bj, cu int32
	var O, P, cv, bk, as, bl, cw, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, cx, Q, R, S, T, U, o, b, i, c, V, cy, cz, cA, C int32
	var W, cB, bw, bx, by, cC, X, bz, t, Y, Z, cD, bA, bB, at, bC int32
	var bD, cE, bE, cF, au, bF, cG, aa, bG, cH, cI, cJ, ab, bH, bI, cK int32
	var bJ, cL, av, bK, cM, cN, bL, aw, cO, ax, cP, cQ, bM, bN, bO, ay int32
	var bP, cR, az, bQ, cS, cT, aA, bR, cU, D, ac, cV, aB, cW, aC, E int32
	var aD, F, aE, bS, cX, bT, bU, cY, ad, aF, aG, bV, aH, bW, bX, aI int32
	var bY, bZ, b0, ae, aJ, G, H, cZ, b1, b2, b3, af, ag, ah, ai, c0 int32
	var k, l int32
	_ = cZ
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(I) {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(x) <= uint32(w) {
		goto A
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return
A:
	aK = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if aK != 0 {
		goto B
	}
	if uint32(w) <= uint32(x) {
		goto C
	}
	d = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aL = I
	aM = b5
	q = x
	u = int32(uint32(b4) >> 7)
D:
	r = aL
	v = aM
	s = 0
E:
	f = q + s
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if b6 == 10 {
		goto F
	}
	g = r
	h = v
G:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(j) <= 160 {
		goto H
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if j != 8204 {
		goto I
	}
	if am&65535 == 0 {
		aI = g
		bY = h
		goto k
	}
	ci = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ci)
	Q = g
	R = 8204
	S = h
	T = 232
	U = u
d:
	o = R
	b = Q
	i = S
	c = T
	V = U
l:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if cy != 256 {
		goto b
	}
	if am&65535 != 2673 {
		goto b
	}
	if uint32(o-2384) < 4294967216 {
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[136]))))
	if cz&1 == 0 {
		goto b
	}
	cA = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cA)
	C = c<<16 | c
	W = C | 59392
	if uint32(b) < uint32(e) {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C&16711680 != 0 {
		goto K
	}
	ab = aa
L:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ab)+63)))
	bI = 1
	cK = bH + bI
	*(*uint8)(unsafe.Add(a, uint32(ab)+63)) = uint8(cK)
	bJ = 76
	cL = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bH+ab+bJ))) = uint8(cL)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(av)+63)))
	cM = bK + bI
	*(*uint8)(unsafe.Add(a, uint32(av)+63)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint32(av+bK+bJ))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = b
	l = f + 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c0)+56)) = af
	k = ag
	l = ah
	goto a
m:
	if uint32(w) <= uint32(G) {
		af = ae
		ag = aJ
		ah = G
		ai = 0
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	cZ = base.B2i32(H&64512 == 56320)
	if H&64512 == 56320 {
		goto M
	}
	b1 = ae
N:
	if H&64512 == 56320 {
		goto O
	}
	b2 = 0
P:
	if H&64512 == 56320 {
		goto Q
	}
	b3 = 12
R:
	af = b1
	ag = aJ
	ah = G + b2
	ai = b3
	goto c
B:
	ae = aK
	aJ = I
	G = x
	goto m
C:
	k = I
	l = x
	goto a
S:
	k = b0
	l = f + 2
	goto a
n:
	goto S
k:
	bZ = s + 2
	if uint32(q+bZ) < uint32(w) {
		r = aI
		v = bY
		s = bZ
		goto E
	}
	b0 = aI
	goto n
o:
	k = bW
	l = bX
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(u*12)+uint32(_consts[137])))
	if uint32(r) < uint32(e) {
		goto T
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(y)+63)))
	aR = 1
	ca = aQ + aR
	*(*uint8)(unsafe.Add(a, uint32(y)+63)) = uint8(ca)
	aS = 76
	cb = 239
	*(*uint8)(unsafe.Add(a, uint32(y+aQ+aS))) = uint8(cb)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(al)+63)))
	cc = aT + aR
	*(*uint8)(unsafe.Add(a, uint32(al)+63)) = uint8(cc)
	*(*uint8)(unsafe.Add(a, uint32(al+aT+aS))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = r
	l = f
	goto a
p:
	aV = r + 2
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cd {
		bW = aV
		bX = f
		goto o
	}
	g = aV
	h = aU
	goto G
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = 239
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(b8)
	z = r + 1
	if v != 0 {
		goto U
	}
	if !(uint32(e) <= uint32(z)) {
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(J)
		aU = 0
		goto p
	}
V:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(ak)+63)))
	b9 = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+63)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(ak+aP+76))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = z
	l = f
	goto a
U:
	aN = 1
	aO = (f-b7)>>(uint(aN)%32) - aN
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if uint32(e) <= uint32(z) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aO
	aU = v + 8
	goto p
H:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = j
	if uint32(g) < uint32(e) {
		goto W
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(K)+63)))
	cf = aW + 1
	*(*uint8)(unsafe.Add(a, uint32(K)+63)) = uint8(cf)
	*(*uint8)(unsafe.Add(a, uint32(K+aW+76))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = g
	l = f + 2
	goto a
q:
	aZ = g + 1
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cg {
		b0 = aZ
		goto n
	}
	aI = aZ
	bY = aY
	goto k
X:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = (f-ce+2)>>(uint(aX)%32) - aX
	aY = h + 4
	goto q
W:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	if h != 0 {
		goto X
	}
	aY = 0
	goto q
e:
	bW = aH
	bX = f + 2
	goto o
f:
	bV = f + 2
	if uint32(bV) < uint32(w) {
		aL = ad
		aM = aF
		q = bV
		u = aG
		goto D
	}
	aH = ad
	goto e
Y:
	a1 = 65535
	an = j - 2304
	if 1151 < uint32(an&a1) {
		bm = g
		bn = j
		bo = h
		bp = a1
		bq = u
		goto r
	}
	if uint32((j-2406)&65535) <= 65533 {
		goto Z
	}
	n = j
	a6 = 1
	p = u
aa:
	a7 = n & 255
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[138]))))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[139]))))
	if cm&cn != 0 {
		goto ab
	}
	a9 = -1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if co != 768 {
		goto ac
	}
	ba = a8
ad:
	if n != 2353 {
		goto ae
	}
	bb = ba
af:
	bc = bb
ag:
	A = bc & 65535
	if a6 == 0 {
		goto ah
	}
	O = g
	P = h
ai:
	if n != 2417 {
		bm = O
		bn = n
		bo = P
		bp = A
		bq = p
		goto r
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if cv != 256 {
		br = n
		bs = P
		bt = A
		bu = p
		bv = O
		goto s
	}
	ad = O
	aF = P
	aG = p
	goto f
I:
	if j != 8205 {
		goto Y
	}
	ch = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ch)
	if am&65535 != 0 {
		goto aj
	}
	a0 = 217
ak:
	Q = g
	R = 8205
	S = h
	T = a0
	U = u
	goto d
aj:
	a0 = 233
	goto ak
s:
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cx)
	o = br
	b = bv
	i = bs
	c = bt
	V = bu
	goto l
r:
	br = bn
	bs = bo
	bt = bp
	bu = bq
	bv = bm
	goto s
Z:
	a2 = int32(uint32(an&65408) >> 7)
	L = an & 1920
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if L != cj {
		goto t
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if ck != 0 {
		goto t
	}
	a4 = 1
al:
	if L != 256 {
		goto am
	}
	switch j - 2672 {
	case 0:
		ao = 2562
		goto u
	case 1:
		goto an
	default:
	}
am:
	ao = j
u:
	n = ao - L
	a6 = a4
	p = a2
	goto aa
t:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a3)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(L)
	cl = *(*int32)(unsafe.Add(a, uint32(a2*12)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cl
	a4 = a3
	goto al
an:
	a5 = 2673
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(a5)
	ao = a5
	goto u
ab:
	bc = a8
	goto ag
ac:
	ba = a9
	goto ad
ae:
	bb = a9
	goto af
v:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(as)+63)))
	cw = bl + 1
	*(*uint8)(unsafe.Add(a, uint32(as)+63)) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(as+bl+76))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	o = n
	b = B
	i = bk
	c = A
	V = p
	goto l
ah:
	N = *(*int32)(unsafe.Add(a, uint32(p*12)+uint32(_consts[137])))
	if uint32(g) < uint32(e) {
		goto ao
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ap)+63)))
	bg = 1
	cr = bf + bg
	*(*uint8)(unsafe.Add(a, uint32(ap)+63)) = uint8(cr)
	bh = 76
	cs = 239
	*(*uint8)(unsafe.Add(a, uint32(ap+bf+bh))) = uint8(cs)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(aq)+63)))
	ct = bi + bg
	*(*uint8)(unsafe.Add(a, uint32(aq)+63)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(aq+bi+bh))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Q = g
	R = n
	S = h
	T = A
	U = p
	goto d
w:
	bj = g + 2
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cu {
		Q = bj
		R = n
		S = ar
		T = A
		U = p
		goto d
	}
	O = bj
	P = ar
	goto ai
ap:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = be
	ar = h + 8
	goto w
ao:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cq = 239
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cq)
	B = g + 1
	if h != 0 {
		goto aq
	}
	if uint32(e) <= uint32(B) {
		bk = 0
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(N)
	ar = 0
	goto w
aq:
	bd = 1
	be = (q-cp+s+2)>>(uint(bd)%32) - bd
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if uint32(B) < uint32(e) {
		goto ap
	}
	bk = h + 4
	goto v
g:
	if uint32(E) < uint32(e) {
		goto ar
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(aE)+63)))
	cX = bS + 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+63)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(aE+bS+76))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = E
	l = f + 2
	goto a
as:
	cW = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cW)
	aC = X
	E = b + 2
	aD = by
	F = 0
	goto g
b:
	if c != 232 {
		goto at
	}
	cP = 232
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cP)
	if uint32(e) <= uint32(b) {
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bM = 1
	bN = (q-cQ+s+2)>>(uint(bM)%32) - bM
au:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	bO = b + 1
	if i != 0 {
		goto av
	}
	D = bO
	ac = 0
i:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cV <= 0 {
		ad = D
		aF = ac
		aG = V
		goto f
	}
	aH = D
	goto e
J:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = 1
	bx = (q - cB + s + 2) >> (uint(bw) % 32)
	by = bx - bw
	if uint32(C) < 65536 {
		goto aw
	}
	cC = int32(uint32(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cC)
	X = b + 1
	if i == 0 {
		goto ax
	}
	bz = bx - 2
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	t = X
	Y = i + 4
	Z = bz
ay:
	if uint32(e) <= uint32(t) {
		bB = t
		goto x
	}
	cD = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cD)
	bA = t + 1
	if Y == 0 {
		aC = t
		E = bA
		aD = Z
		F = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	aC = t
	E = bA
	aD = Z
	F = Y + 4
	goto g
x:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(at)+63)))
	bD = 1
	cE = bC + bD
	*(*uint8)(unsafe.Add(a, uint32(at)+63)) = uint8(cE)
	bE = 76
	cF = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(at+bC+bE))) = uint8(cF)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = int32(*(*int8)(unsafe.Add(a, uint32(au)+63)))
	cG = bF + bD
	*(*uint8)(unsafe.Add(a, uint32(au)+63)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(au+bF+bE))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = bB
	l = f + 2
	goto a
ax:
	if uint32(X) < uint32(e) {
		goto as
	}
	bB = X
	goto x
aw:
	t = b
	Y = i
	Z = by
	goto ay
K:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(aa)+63)))
	cH = bG + 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+63)) = uint8(cH)
	cI = int32(uint32(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aa+bG+76))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = cJ
	goto L
az:
	aB = f + 2
	if o&63488 != 55296 {
		af = o
		ag = b
		ah = aB
		ai = 10
		goto c
	}
	if o&1024 == 0 {
		ae = o
		aJ = b
		G = aB
		goto m
	}
	af = o
	ag = b
	ah = aB
	ai = 12
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	D = bO
	ac = i + 4
	goto i
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aA)+63)))
	cU = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+63)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(aA+bR+76))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = b
	l = f + 2
	goto a
aA:
	if c&65280 == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(az)+63)))
	cS = bQ + 1
	*(*uint8)(unsafe.Add(a, uint32(az)+63)) = uint8(cS)
	cT = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(az+bQ+76))) = uint8(cT)
	goto h
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(ay)+63)))
	cR = bP + 1
	*(*uint8)(unsafe.Add(a, uint32(ay)+63)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(ay+bP+76))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	k = ax
	l = f + 2
	goto a
aB:
	if uint32(e) <= uint32(ax) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c)
	D = b + 2
	ac = 0
	goto i
at:
	if c == 65535 {
		goto az
	}
	if uint32(e) <= uint32(b) {
		goto aA
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = 1
	aw = (q-cN+s+2)>>(uint(bL)%32) - bL
	if uint32(c) <= 255 {
		bN = aw
		goto au
	}
	cO = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cO)
	ax = b + 1
	if i == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if uint32(e) <= uint32(ax) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aw
	D = b + 2
	ac = i + 8
	goto i
z:
	bU = aC + 2
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cY {
		aH = bU
		goto e
	}
	ad = bU
	aF = bT
	aG = V
	goto f
aC:
	*(*int32)(unsafe.Add(a, uint32(F))) = aD
	bT = F + 4
	goto z
ar:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(c)
	if F != 0 {
		goto aC
	}
	bT = 0
	goto z
M:
	b1 = H + ae<<10 - 56613888
	goto N
O:
	b2 = 2
	goto P
Q:
	b3 = 10
	goto R
}
func Fn26912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, ab, bq, aC, aD, h, aE, ac, d, n, i, K, aF, br, bs, aG int32
	var aH, aI, bt, bu, bv, aJ, ad, F, aK, g, r, G, bw, bx, aL, aM int32
	var by, bz, bA, ae, af, bB, bC, bD, bE, p, q, aN, aO, o, aP, ag int32
	var aQ, bF, aR, bG, ah, ai, aj, bH, aS, bI, s, e, L, ak, k, bJ int32
	var bK, aT, aU, bL, bM, bN, al, am, an, ao, bO, ap, bP, bQ, bR, aV int32
	var N, aq, O, P, Q, aW, R, S, aX, aY, ar, T, as, U, c, j int32
	var l, bS, bT, aZ, a0, bU, bV, bW, a1, at, H, a2, f, t, u, bX int32
	var bY, a3, a4, bZ, b0, b1, au, av, b2, b3, b4, b5, V, v, I, a5 int32
	var a6, w, x, y, a7, a8, a9, ba, bb, W, z, aw, X, b6, bc, Y int32
	var ax, ay, A, B, bd, be, bf, bg, bh, bi, bj, az, C, bk, Z, b7 int32
	var bl, aa, aA, aB, bm, D, E, J, b8, bn, b9, bo, bp int32
	b = l5
	ab = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ab < bq {
		goto v
	}
	if l1 < 0 {
		goto b
	}
	if l4 < -1 {
		goto b
	}
	aC = 0
	if base.B2i32(l3 == aC)&base.B2i32(l4 != aC) != 0 {
		goto b
	}
	aD = 0
	if base.B2i32(l0 == aD)&base.B2i32(l1 != aD) != 0 {
		goto b
	}
	if 1114111 < b {
		goto b
	}
	if b&-2048 != 55296 {
		goto w
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	return
v:
	return
w:
	if l0 != 0 {
		goto x
	}
	h = 0
y:
	if l4 == -1 {
		goto z
	}
	aO = base.I32_div_s(h-l0, int32(3))
	if l3 != 0 {
		goto A
	}
	o = 0
B:
	aP = (o - l3) >> 1
	if aO < aP {
		goto C
	}
	ag = aP
D:
	if ag < 3 {
		goto E
	}
	aQ = int32(uint32(b) >> 6)
	bF = aQ | -64
	aR = int32(uint32(b) >> 12)
	bG = aR | -32
	ah = 63
	ai = -128
	aj = b&ah | ai
	bH = int32(uint32(b)>>18) | -16
	aS = aQ&ah | ai
	bI = aR&ah | ai
	s = l3
	e = l0
	L = ag
q:
	ak = s + 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(k) <= 127 {
		goto F
	}
	if uint32(k) <= 2047 {
		goto G
	}
	if uint32((k - -8192)&65535) <= 63487 {
		goto H
	}
	al = L - 1
	if al == 0 {
		R = s
		S = e
		goto I
	}
	if k&1024 != 0 {
		goto r
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if am&64512 != 56320 {
		goto r
	}
	an = 63
	ao = 128
	bO = am&an | ao
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bO)
	ap = k<<10 + am - 56613888
	bP = int32(uint32(ap)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bP)
	bQ = int32(uint32(ap)>>6)&an | ao
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bQ)
	bR = int32(uint32(ap)>>12)&an | ao
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bR)
	aV = 4
	O = e + aV
	P = al
	Q = s + aV
s:
	aW = 1
	if aW < P {
		s = Q
		e = O
		L = P - aW
		goto q
	}
	R = Q
	S = O
I:
	aX = base.I32_div_s(h-S, int32(3))
	aY = (o - R) >> 1
	if aX < aY {
		goto J
	}
	ar = aY
K:
	if 3 <= ar {
		s = R
		e = S
		L = ar
		goto q
	}
	T = R
	as = S
L:
	if uint32(T) < uint32(o) {
		goto M
	}
	a5 = T
	a6 = as
N:
	w = a6
	x = a5
	y = ab
e:
	if uint32(o) <= uint32(x) {
		D = w
		E = y
		goto c
	}
	if uint32(b) < 128 {
		goto O
	}
	a7 = 2
P:
	if 2048 <= uint32(b) {
		goto Q
	}
	a8 = a7
R:
	if uint32(b) < 65536 {
		goto S
	}
	a9 = 4
T:
	if 57344 <= uint32(b) {
		goto U
	}
	ba = 0
V:
	if uint32(b) < 55296 {
		goto W
	}
	bb = ba
X:
	W = x
	z = y
Y:
	aw = W + 2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if uint32(X) <= 127 {
		Y = z + 1
		goto f
	}
	if uint32(X) <= 2047 {
		Y = z + 2
		goto f
	}
	if X&63488 != 55296 {
		Y = z + 3
		goto f
	}
	if X&1024 != 0 {
		goto k
	}
	if uint32(o) <= uint32(aw) {
		goto k
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if b6&64512 != 56320 {
		goto k
	}
	bc = 4
	ax = z + bc
	ay = W + bc
Z:
	if uint32(ay) < uint32(o) {
		W = ay
		z = ax
		goto Y
	}
	D = w
	E = ax
c:
	J = E + (D - l0)
	if l2 != 0 {
		goto aa
	}
ab:
	if l6 == 0 {
		goto g
	}
	if J < 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < b8 {
		goto g
	}
	if J < l1 {
		goto ac
	}
	if l1 == J {
		goto ad
	}
	bo = 15
ae:
	bp = bo
af:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bp
g:
	return
x:
	h = l0 + l1
	goto y
ag:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	return
d:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if bd == 0 {
		D = d
		E = B
		goto c
	}
	if uint32(b) < 128 {
		goto ah
	}
	be = 2
ai:
	if 2048 <= uint32(b) {
		goto aj
	}
	bf = be
ak:
	if uint32(b) < 65536 {
		goto al
	}
	bg = 4
am:
	if 57344 <= uint32(b) {
		goto an
	}
	bh = 0
ao:
	if uint32(b) < 55296 {
		goto ap
	}
	bi = bh
aq:
	bj = bd
	az = A
	C = B
ar:
	bk = az + 2
	Z = bj & 65535
	if uint32(Z) <= 127 {
		aa = C + 1
		goto h
	}
	if uint32(Z) <= 2047 {
		aa = C + 2
		goto h
	}
	if Z&63488 != 55296 {
		aa = C + 3
		goto h
	}
	if Z&1024 != 0 {
		goto t
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if b7&64512 != 56320 {
		goto t
	}
	bl = 4
	aA = C + bl
	aB = az + bl
as:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bm != 0 {
		bj = bm
		az = aB
		C = aA
		goto ar
	}
	D = d
	E = aA
	goto c
z:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if aE == 0 {
		goto at
	}
	ac = l3
	d = l0
	n = aE
au:
	i = ac + 2
	K = n & 65535
	if uint32(K) <= 127 {
		goto av
	}
	if uint32(K) <= 2047 {
		goto aw
	}
	if uint32((n - -8192)&65535) <= 63487 {
		goto ax
	}
	if K&1024 != 0 {
		goto u
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aJ&64512 != 56320 {
		goto u
	}
	ad = ac + 4
	F = K<<10 + aJ - 56613888
ay:
	if uint32(F-1114112) < 4293910528 {
		g = F
		r = ad
		G = 0
		goto l
	}
	if uint32(F) < 65536 {
		goto az
	}
	aK = 4
aA:
	g = F
	r = ad
	G = aK
l:
	if h-d < G {
		A = r
		B = G
		goto d
	}
	if uint32(g) <= 2047 {
		goto aB
	}
	if uint32(g) <= 65535 {
		goto aC
	}
	ae = 63
	af = 128
	bB = g&ae | af
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bB)
	bC = int32(uint32(g)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bC)
	bD = int32(uint32(g)>>6)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bD)
	bE = int32(uint32(g)>>12)&ae | af
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bE)
	p = r
	q = d + 4
a:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if aN != 0 {
		ac = p
		d = q
		n = aN
		goto au
	}
	D = q
	E = 0
	goto c
at:
	D = l0
	E = ab
	goto c
av:
	if !(uint32(h) <= uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
		p = i
		q = d + 1
		goto a
	}
	A = i
	B = 1
	goto d
aw:
	aF = 2
	if h-d < aF {
		A = i
		B = aF
		goto d
	}
	br = n&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(br)
	bs = int32(uint32(n)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bs)
	p = i
	q = d + 2
	goto a
ax:
	aG = 3
	if h-d < aG {
		A = i
		B = aG
		goto d
	}
	aH = 63
	aI = 128
	bt = n&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bt)
	bu = int32(uint32(n)>>6)&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bu)
	bv = int32(uint32(n&61440)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bv)
	p = i
	q = d + 3
	goto a
aD:
	g = b
	r = i
	G = 3
	goto l
aE:
	if h-d <= 0 {
		A = i
		B = 1
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	p = i
	q = d + 1
	goto a
u:
	if base.B2i32(0 <= b) == 0 {
		goto aF
	}
	if uint32(b) < 128 {
		goto aE
	}
	if uint32(b) < 2048 {
		goto aG
	}
	if uint32(b) < 55296 {
		goto aD
	}
	ad = i
	F = b
	goto ay
aF:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	return
aG:
	g = b
	r = i
	G = 2
	goto l
az:
	aK = 3
	goto aA
aB:
	bw = g&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bw)
	bx = int32(uint32(g)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bx)
	p = r
	q = d + 2
	goto a
aC:
	aL = 63
	aM = 128
	by = g&aL | aM
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(by)
	bz = int32(uint32(g)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
	bA = int32(uint32(g)>>6)&aL | aM
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bA)
	p = r
	q = d + 3
	goto a
A:
	o = l3 + l4<<1
	goto B
C:
	ag = aO
	goto D
E:
	T = l3
	as = l0
	goto L
m:
	O = aq
	P = L
	Q = ak
	goto s
F:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	aq = e + 1
	goto m
G:
	bJ = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bJ)
	bK = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bK)
	aq = e + 2
	goto m
H:
	aT = 63
	aU = 128
	bL = k&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bL)
	bM = int32(uint32(k)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bM)
	bN = int32(uint32(k)>>6)&aT | aU
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bN)
	aq = e + 3
	goto m
r:
	if 0 <= b {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	return
i:
	O = N
	P = al
	Q = ak
	goto s
aI:
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bH)
	N = e + 4
	goto i
aH:
	if uint32(b) <= 127 {
		goto aJ
	}
	if uint32(b) <= 2047 {
		goto aK
	}
	if 65535 < uint32(b) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bG)
	N = e + 3
	goto i
aJ:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b)
	N = e + 1
	goto i
aK:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bF)
	N = e + 2
	goto i
J:
	ar = aX
	goto K
M:
	U = T
	c = as
aL:
	j = U + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if uint32(l) <= 127 {
		goto aM
	}
	if uint32(l) <= 2047 {
		goto aN
	}
	if uint32((l - -8192)&65535) <= 63487 {
		goto aO
	}
	if l&1024 != 0 {
		goto n
	}
	if uint32(o) <= uint32(j) {
		goto n
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if a1&64512 != 56320 {
		goto n
	}
	at = U + 4
	H = l<<10 + a1 - 56613888
aP:
	if uint32(H-1114112) < 4293910528 {
		goto aQ
	}
	if uint32(H) < 65536 {
		goto aR
	}
	a2 = 4
aS:
	f = H
	t = a2
	u = at
j:
	if h-c < t {
		goto aT
	}
	if uint32(f) <= 127 {
		goto aU
	}
	if uint32(f) <= 2047 {
		goto aV
	}
	if uint32(f) <= 65535 {
		goto aW
	}
	au = 63
	av = 128
	b2 = f&au | av
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(b2)
	b3 = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b3)
	b4 = int32(uint32(f)>>6)&au | av
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(b4)
	b5 = int32(uint32(f)>>12)&au | av
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b5)
	V = c + 4
o:
	v = u
	I = V
p:
	if uint32(v) < uint32(o) {
		U = v
		c = I
		goto aL
	}
	a5 = v
	a6 = I
	goto N
aM:
	if !(uint32(h) <= uint32(c)) {
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
		v = j
		I = c + 1
		goto p
	}
	w = c
	x = j
	y = 1
	goto e
aN:
	if !(h-c < 2) {
		bS = l&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bS)
		bT = int32(uint32(l)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bT)
		v = j
		I = c + 2
		goto p
	}
	w = c
	x = j
	y = 2
	goto e
aO:
	if !(h-c < 3) {
		aZ = 63
		a0 = 128
		bU = l&aZ | a0
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bU)
		bV = int32(uint32(l)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bV)
		bW = int32(uint32(l)>>6)&aZ | a0
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bW)
		v = j
		I = c + 3
		goto p
	}
	w = c
	x = j
	y = 3
	goto e
aX:
	f = b
	t = 3
	u = j
	goto j
n:
	if base.B2i32(0 <= b) == 0 {
		goto aY
	}
	if uint32(b) < 128 {
		goto aZ
	}
	if uint32(b) < 2048 {
		goto a0
	}
	if uint32(b) < 55296 {
		goto aX
	}
	at = j
	H = b
	goto aP
aY:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	return
aZ:
	f = b
	t = 1
	u = j
	goto j
a0:
	f = b
	t = 2
	u = j
	goto j
aQ:
	f = H
	t = 0
	u = at
	goto j
aR:
	a2 = 3
	goto aS
aT:
	w = c
	x = u
	y = t
	goto e
aU:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	V = c + 1
	goto o
aV:
	bX = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bX)
	bY = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bY)
	V = c + 2
	goto o
aW:
	a3 = 63
	a4 = 128
	bZ = f&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bZ)
	b0 = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b0)
	b1 = int32(uint32(f)>>6)&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b1)
	V = c + 3
	goto o
O:
	a7 = 1
	goto P
Q:
	a8 = 3
	goto R
S:
	a9 = 3
	goto T
U:
	ba = a9
	goto V
W:
	bb = a8
	goto X
a1:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	return
f:
	ax = Y
	ay = aw
	goto Z
k:
	if b < 0 {
		goto a1
	}
	Y = z + bb
	goto f
ah:
	be = 1
	goto ai
aj:
	bf = 3
	goto ak
al:
	bg = 3
	goto am
an:
	bh = bg
	goto ao
ap:
	bi = bf
	goto aq
h:
	aA = aa
	aB = bk
	goto as
t:
	if b < 0 {
		goto ag
	}
	aa = C + bi
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	goto ab
ac:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+J))) = uint8(bn)
	b9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if b9 == -124 {
		bp = bn
		goto af
	}
	goto g
ad:
	bo = -124
	goto ae
}
func Fn27437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eJ, b, au, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, t, cp, cq int32
	var aL, cr, aM, cs, ct, cu, cv, aN, aO, aP, cw, aQ, aR, eK, aS, cx int32
	var av, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, aT, aU, h, i, C, aV, eL, eM, aW, D, eN, aX, eO, aw, eP int32
	var E, cO, eQ, eR, eS, F, eT, cP, eU, cQ, eV, G, cR, eW, eX, eY int32
	var H, eZ, e0, e1, I, e2, e3, e4, J, e5, e6, e7, K, e8, e9, fa int32
	var ax, fb, fc, fd, fe, ff, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var fg, c2, fh, c3, fi, c4, fj, c5, fk, c6, fl, fm, fn, fo, aY, c int32
	var c7, fp, c8, c9, da, db, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var dc, fA, dd, fB, de, fC, df, fD, dg, fE, dh, fF, di, fG, dj, fH int32
	var dk, fI, dl, fJ, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, aZ, a0, j, k, L, a1, fK, fL, a2, N, fM, a3, fN, ay int32
	var fO, O, dA, fP, fQ, fR, P, fS, dB, fT, dC, fU, Q, dD, fV, fW int32
	var fX, R, fY, fZ, f0, S, f1, f2, f3, T, f4, f5, f6, U, f7, f8 int32
	var f9, az, ga, gb, gc, gd, ge, a4, d, gf, a5, l, gg, a6, gh, a7 int32
	var gi, a8, gj, a9, gk, ba, gl, bb, gm, bc, gn, bd, gp, be, bf, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, bg, bh, n, o int32
	var V, bi, gq, gr, bj, W, gs, bk, gt, aA, gu, X, dR, gv, gw, gx int32
	var Y, gy, dS, gz, dT, gA, Z, dU, gB, gC, gD, aa, gE, gF, gG, ab int32
	var gH, gI, gJ, ac, gK, gL, gM, ad, gN, gO, gP, aB, gQ, gR, gS, gT int32
	var e, gU, aC, p, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, dV, dW int32
	var bv, dX, dY, dZ, bw, d0, d1, d2, bx, d3, by, d4, d5, bz, aD, f int32
	var g, ae, aE, gV, gW, aF, af, d6, gX, aG, gY, ag, gZ, ah, bA, g0 int32
	var d7, g1, d8, g2, d9, ai, g3, bB, g4, bC, g5, ea, aj, bD, g6, g7 int32
	var g8, ak, g9, ha, hb, al, hc, hd, he, am, hf, eb, hg, hh, an, hi int32
	var hj, hk, aH, hl, hm, hn, ho int32
	var u, bE, v, A, B, q, w, r, x, aI, s, bF, aJ, ao, ap, bG int64
	var ec, y, ed, z, ee, aq, ef, ar, eg, eh, as, hp, ei, bH, bI, ej int64
	var ek, el, em, en, eo, ep, hq, eq, er, at, hr, es, et, hs, eu, ev int64
	var ew, ht, ex, ey, ez, hu, hv, eA, eB, hw, eC, eD, hx, hy, aK, eE int64
	var eF, eG, eH, eI int64
	_ = eK
	eJ = m.G0
	b = eJ - 800
	m.G0 = b
	au = l1 + 40
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	bK = l1 + 80
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = l1 + 44
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = l1 + 84
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = l1 + 48
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = l1 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = l1 + 52
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = l1 + 92
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = l1 + 56
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = l1 + 96
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = l1 + 60
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = l1 + 100
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = l1 - -64
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = l1 + 104
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = l1 + 68
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = l1 + 108
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = l1 + 72
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = l1 + 112
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = l1 + 76
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = l1 + 116
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cj + cl
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cf + ch
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cb + cd
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b7 + b9
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b3 + b5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b1 + bZ
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bV + bX
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bR + bT
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bN + bP
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bL + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl - cj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch - cf
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd - cb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9 - b7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5 - b3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1 - bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX - bV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT - bR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP - bN
	*(*int32)(unsafe.Add(a, uint32(b))) = bL - bJ
	cm = b + 288
	Fn27416(m, cm, cm, b)
	a = m.M
	cn = b + 240
	Fn27416(m, cn, l1, au)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b+252)))
	t = 1
	u = base.I64_extend_i32_s(co << (uint(t) % 32))
	bE = base.I64_extend_i32_s(co)
	cp = *(*int32)(unsafe.Add(a, uint32(b+256)))
	v = base.I64_extend_i32_s(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(b+248)))
	A = base.I64_extend_i32_s(cq << (uint(t) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(b+260)))
	B = base.I64_extend_i32_s(aL << (uint(t) % 32))
	cr = *(*int32)(unsafe.Add(a, uint32(b+244)))
	q = base.I64_extend_i32_s(cr << (uint(t) % 32))
	aM = *(*int32)(unsafe.Add(a, uint32(b+264)))
	w = base.I64_extend_i32_s(aM)
	cs = *(*int32)(unsafe.Add(a, uint32(cn)))
	r = base.I64_extend_i32_s(cs << (uint(t) % 32))
	ct = *(*int32)(unsafe.Add(a, uint32(b+272)))
	cu = 19
	x = base.I64_extend_i32_s(ct * cu)
	aI = base.I64_extend_i32_s(ct)
	cv = *(*int32)(unsafe.Add(a, uint32(b+276)))
	aN = 38
	s = base.I64_extend_i32_s(cv * aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b+268)))
	bF = base.I64_extend_i32_s(aO << (uint(t) % 32))
	aJ = base.I64_extend_i32_s(aL)
	ao = base.I64_extend_i32_s(cq)
	ap = base.I64_extend_i32_s(aO * aN)
	bG = base.I64_extend_i32_s(aO)
	ec = q*u + ao*ao + r*v + ap*bG + x*base.I64_extend_i32_s(aM<<(uint(t)%32)) + s*B
	y = 33554432
	ed = ec + y
	z = 26
	ee = q*v + A*bE + aJ*r + x*bF + s*w + ed>>(uint(z)%64)
	aq = 16777216
	ef = ee + aq
	ar = 25
	eg = u*bE + v*A + B*q + w*r + x*aI + s*bF + ef>>(uint(ar)%64)
	eh = eg + y
	as = 4227858432
	hp = eg - eh&as
	*(*uint32)(unsafe.Add(a, uint32(b+216))) = uint32(hp)
	ei = base.I64_extend_i32_s(cr)
	bH = base.I64_extend_i32_s(aM * cu)
	bI = base.I64_extend_i32_s(cp << (uint(t) % 32))
	ej = base.I64_extend_i32_s(cs)
	ek = base.I64_extend_i32_s(aL*aN)*aJ + ej*ej + bH*bI + u*ap + x*A + q*s
	el = ek + y
	em = B*bH + r*ei + v*ap + x*u + s*ao + el>>(uint(z)%64)
	en = em + aq
	eo = r*ao + q*ei + bH*w + B*ap + x*bI + s*u + en>>(uint(ar)%64)
	ep = eo + y
	hq = eo - ep&as
	*(*uint32)(unsafe.Add(a, uint32(b+200))) = uint32(hq)
	eq = A*aJ + v*u + q*w + r*bG + s*aI + eh>>(uint(z)%64)
	er = eq + aq
	at = 4261412864
	hr = eq - er&at
	*(*uint32)(unsafe.Add(a, uint32(b+220))) = uint32(hr)
	es = r*bE + q*ao + w*ap + x*B + s*v + ep>>(uint(z)%64)
	et = es + aq
	hs = es - et&at
	*(*uint32)(unsafe.Add(a, uint32(b+204))) = uint32(hs)
	eu = base.I64_extend_i32_s(cv)
	ev = w*A + v*v + u*B + q*bF + r*aI + s*eu + er>>(uint(ar)%64)
	ew = ev + y
	ht = ev - ew&as
	*(*uint32)(unsafe.Add(a, uint32(b+224))) = uint32(ht)
	ex = -67108864
	ey = ec - ed&ex + et>>(uint(ar)%64)
	ez = ey + y
	hu = ee - ef&at + int64(uint64(ez)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+212))) = uint32(hu)
	hv = ey - ez&as
	*(*uint32)(unsafe.Add(a, uint32(b+208))) = uint32(hv)
	eA = u*w + aJ*bI + A*bG + q*aI + r*eu + ew>>(uint(z)%64)
	eB = eA + aq
	hw = eA - eB&at
	*(*uint32)(unsafe.Add(a, uint32(b+228))) = uint32(hw)
	eC = ek - el&ex + eB>>(uint(ar)%64)*19
	eD = eC + y
	hx = em - en&at + int64(uint64(eD)>>(uint(z)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+196))) = uint32(hx)
	hy = eC - eD&as
	*(*uint32)(unsafe.Add(a, uint32(b+192))) = uint32(hy)
	aP = b + 192
	cw = b + 288
	Fn27416(m, aP, cw, aP)
	a = m.M
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aQ
	aR = b + 576
	eK = Fn27436(m, aR, b+432, aP)
	a = m.M
	aS = b + 720
	Fn27416(m, aS, aR, cw)
	a = m.M
	cx = b + 672
	Fn27416(m, cx, aR, b+240)
	a = m.M
	av = b + 48
	Fn27416(m, av, aS, cx)
	a = m.M
	cy = l1 + 120
	Fn27416(m, av, av, cy)
	a = m.M
	cz = 24422896
	Fn27416(m, b+528, l1, cz)
	a = m.M
	Fn27416(m, b+480, au, cz)
	a = m.M
	Fn27416(m, b+624, aS, 24424208)
	a = m.M
	cA = b + 336
	Fn27416(m, cA, cy, av)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b+368)))
	cC = *(*int32)(unsafe.Add(a, uint32(b+364)))
	cD = 24
	cE = *(*int32)(unsafe.Add(a, uint32(b+360)))
	cF = *(*int32)(unsafe.Add(a, uint32(b+356)))
	cG = 16
	cH = *(*int32)(unsafe.Add(a, uint32(b+352)))
	cI = *(*int32)(unsafe.Add(a, uint32(b+348)))
	cJ = 8
	cK = *(*int32)(unsafe.Add(a, uint32(b+344)))
	cL = 4
	cM = *(*int32)(unsafe.Add(a, uint32(b+340)))
	cN = *(*int32)(unsafe.Add(a, uint32(cA)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+372)))
	aU = 19
	h = 25
	i = 26
	C = ((cB+(cC+(cE+(cF+(cH+(cI+(cK+(cM+(cN+int32(uint32(aT*aU+16777216)>>(uint(h)%32)))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32))>>(uint(h)%32))>>(uint(i)%32)+aT)>>(uint(h)%32)*aU + cN
	*(*uint8)(unsafe.Add(a, uint32(b+384))) = uint8(C)
	aV = 2
	eL = int32(uint32(C) >> (uint(cG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+386))) = uint8(eL)
	eM = int32(uint32(C) >> (uint(cJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+385))) = uint8(eM)
	aW = 5
	D = cM + C>>(uint(i)%32)
	eN = int32(uint32(D) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+389))) = uint8(eN)
	aX = 6
	eO = int32(uint32(D) >> (uint(aX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+388))) = uint8(eO)
	aw = 3
	eP = int32(uint32(C)>>(uint(cD)%32))&aw | D<<(uint(aV)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+387))) = uint8(eP)
	E = cK + D>>(uint(h)%32)
	cO = 13
	eQ = int32(uint32(E) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+392))) = uint8(eQ)
	eR = int32(uint32(E) >> (uint(aW) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+391))) = uint8(eR)
	eS = E<<(uint(aw)%32) | int32(uint32(D&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+390))) = uint8(eS)
	F = cI + E>>(uint(i)%32)
	eT = int32(uint32(F) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+395))) = uint8(eT)
	cP = 10
	eU = int32(uint32(F) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+394))) = uint8(eU)
	cQ = 21
	eV = F<<(uint(aW)%32) | int32(uint32(E&65011712)>>(uint(cQ)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+393))) = uint8(eV)
	G = cH + F>>(uint(h)%32)
	cR = 18
	eW = int32(uint32(G) >> (uint(cR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+399))) = uint8(eW)
	eX = int32(uint32(G) >> (uint(cP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+398))) = uint8(eX)
	eY = int32(uint32(G) >> (uint(aV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+397))) = uint8(eY)
	H = cF + G>>(uint(i)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+400))) = uint8(H)
	eZ = G<<(uint(aX)%32) | int32(uint32(F&33030144)>>(uint(aU)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+396))) = uint8(eZ)
	e0 = int32(uint32(H) >> (uint(cG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+402))) = uint8(e0)
	e1 = int32(uint32(H) >> (uint(cJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+401))) = uint8(e1)
	I = cE + H>>(uint(h)%32)
	e2 = int32(uint32(I) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+405))) = uint8(e2)
	e3 = int32(uint32(I) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+404))) = uint8(e3)
	e4 = int32(uint32(H)>>(uint(cD)%32))&aQ | I<<(uint(aQ)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+403))) = uint8(e4)
	J = cC + I>>(uint(i)%32)
	e5 = int32(uint32(J) >> (uint(cO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+408))) = uint8(e5)
	e6 = int32(uint32(J) >> (uint(aW) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+407))) = uint8(e6)
	e7 = J<<(uint(aw)%32) | int32(uint32(I&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+406))) = uint8(e7)
	K = cB + J>>(uint(h)%32)
	e8 = int32(uint32(K) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+411))) = uint8(e8)
	e9 = int32(uint32(K) >> (uint(cL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+410))) = uint8(e9)
	fa = K<<(uint(cL)%32) | int32(uint32(J&31457280)>>(uint(cQ)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+409))) = uint8(fa)
	ax = aT + K>>(uint(i)%32)
	fb = int32(uint32(ax) >> (uint(cP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+414))) = uint8(fb)
	fc = int32(uint32(ax) >> (uint(aV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+413))) = uint8(fc)
	fd = int32(uint32(ax&33292288) >> (uint(cR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+415))) = uint8(fd)
	fe = ax<<(uint(aX)%32) | int32(uint32(K&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+412))) = uint8(fe)
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	eE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eI
	cS = *(*int32)(unsafe.Add(a, uint32(au)))
	cT = *(*int32)(unsafe.Add(a, uint32(bM)))
	cU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	cV = *(*int32)(unsafe.Add(a, uint32(bU)))
	cW = *(*int32)(unsafe.Add(a, uint32(bY)))
	cX = *(*int32)(unsafe.Add(a, uint32(b2)))
	cY = *(*int32)(unsafe.Add(a, uint32(b6)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+484))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+492))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+500))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+508))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+516))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+480))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+488))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+496))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+504))
	aY = 1
	c = 0 - ff&aY
	c7 = base.I32_wrap_i64(eI)
	fp = *(*int32)(unsafe.Add(a, uint32(b)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c&(c7^fp) ^ c7
	c8 = base.I32_wrap_i64(eH)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = (fo^c8)&c ^ c8
	c9 = base.I32_wrap_i64(eG)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = (fn^c9)&c ^ c9
	da = base.I32_wrap_i64(eF)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = (fm^da)&c ^ da
	db = base.I32_wrap_i64(eE)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = (fl^db)&c ^ db
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c6 ^ (c6^fk)&c
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5 ^ (c5^fj)&c
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c4 ^ (c4^fi)&c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c3 ^ (c3^fh)&c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2 ^ (c2^fg)&c
	fq = *(*int32)(unsafe.Add(a, uint32(b)+528))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+532))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+536))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+540))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+544))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+548))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+552))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+556))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+560))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+564))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+672))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+624))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+676))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+628))
	de = *(*int32)(unsafe.Add(a, uint32(b)+680))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+632))
	df = *(*int32)(unsafe.Add(a, uint32(b)+684))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+636))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+688))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+640))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+692))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+644))
	di = *(*int32)(unsafe.Add(a, uint32(b)+696))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+648))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+700))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+652))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+704))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+656))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+708))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+660))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = (dl^fJ)&c ^ dl
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dk ^ (dk^fI)&c
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dj ^ (dj^fH)&c
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = di ^ (di^fG)&c
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dh ^ (dh^fF)&c
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dg ^ (dg^fE)&c
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = df ^ (df^fD)&c
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = de ^ (de^fC)&c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dd ^ (dd^fB)&c
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dc ^ (dc^fA)&c
	dm = b + 96
	Fn27416(m, dm, b+144, b+48)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b+128)))
	do = *(*int32)(unsafe.Add(a, uint32(b+124)))
	dp = 24
	dq = *(*int32)(unsafe.Add(a, uint32(b+120)))
	dr = *(*int32)(unsafe.Add(a, uint32(b+116)))
	ds = 16
	dt = *(*int32)(unsafe.Add(a, uint32(b+112)))
	du = *(*int32)(unsafe.Add(a, uint32(b+108)))
	dv = 8
	dw = *(*int32)(unsafe.Add(a, uint32(b+104)))
	dx = 4
	dy = *(*int32)(unsafe.Add(a, uint32(b+100)))
	dz = *(*int32)(unsafe.Add(a, uint32(dm)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+132)))
	a0 = 19
	j = 25
	k = 26
	L = ((dn+(do+(dq+(dr+(dt+(du+(dw+(dy+(dz+int32(uint32(aZ*a0+16777216)>>(uint(j)%32)))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32))>>(uint(j)%32))>>(uint(k)%32)+aZ)>>(uint(j)%32)*a0 + dz
	*(*uint8)(unsafe.Add(a, uint32(b+384))) = uint8(L)
	a1 = 2
	fK = int32(uint32(L) >> (uint(ds) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+386))) = uint8(fK)
	fL = int32(uint32(L) >> (uint(dv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+385))) = uint8(fL)
	a2 = 5
	N = dy + L>>(uint(k)%32)
	fM = int32(uint32(N) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+389))) = uint8(fM)
	a3 = 6
	fN = int32(uint32(N) >> (uint(a3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+388))) = uint8(fN)
	ay = 3
	fO = int32(uint32(L)>>(uint(dp)%32))&ay | N<<(uint(a1)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+387))) = uint8(fO)
	O = dw + N>>(uint(j)%32)
	dA = 13
	fP = int32(uint32(O) >> (uint(dA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+392))) = uint8(fP)
	fQ = int32(uint32(O) >> (uint(a2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+391))) = uint8(fQ)
	fR = O<<(uint(ay)%32) | int32(uint32(N&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+390))) = uint8(fR)
	P = du + O>>(uint(k)%32)
	fS = int32(uint32(P) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+395))) = uint8(fS)
	dB = 10
	fT = int32(uint32(P) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+394))) = uint8(fT)
	dC = 21
	fU = P<<(uint(a2)%32) | int32(uint32(O&65011712)>>(uint(dC)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+393))) = uint8(fU)
	Q = dt + P>>(uint(j)%32)
	dD = 18
	fV = int32(uint32(Q) >> (uint(dD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+399))) = uint8(fV)
	fW = int32(uint32(Q) >> (uint(dB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+398))) = uint8(fW)
	fX = int32(uint32(Q) >> (uint(a1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+397))) = uint8(fX)
	R = dr + Q>>(uint(k)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+400))) = uint8(R)
	fY = Q<<(uint(a3)%32) | int32(uint32(P&33030144)>>(uint(a0)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+396))) = uint8(fY)
	fZ = int32(uint32(R) >> (uint(ds) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+402))) = uint8(fZ)
	f0 = int32(uint32(R) >> (uint(dv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+401))) = uint8(f0)
	S = dq + R>>(uint(j)%32)
	f1 = int32(uint32(S) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+405))) = uint8(f1)
	f2 = int32(uint32(S) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+404))) = uint8(f2)
	f3 = int32(uint32(R)>>(uint(dp)%32))&aY | S<<(uint(aY)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+403))) = uint8(f3)
	T = do + S>>(uint(k)%32)
	f4 = int32(uint32(T) >> (uint(dA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+408))) = uint8(f4)
	f5 = int32(uint32(T) >> (uint(a2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+407))) = uint8(f5)
	f6 = T<<(uint(ay)%32) | int32(uint32(S&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+406))) = uint8(f6)
	U = dn + T>>(uint(j)%32)
	f7 = int32(uint32(U) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+411))) = uint8(f7)
	f8 = int32(uint32(U) >> (uint(dx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+410))) = uint8(f8)
	f9 = U<<(uint(dx)%32) | int32(uint32(T&31457280)>>(uint(dC)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+409))) = uint8(f9)
	az = aZ + U>>(uint(k)%32)
	ga = int32(uint32(az) >> (uint(dB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+414))) = uint8(ga)
	gb = int32(uint32(az) >> (uint(a1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+413))) = uint8(gb)
	gc = int32(uint32(az&33292288) >> (uint(dD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+415))) = uint8(gc)
	gd = az<<(uint(a3)%32) | int32(uint32(U&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+412))) = uint8(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(ck)))
	a4 = c1 ^ (c1^fz)&c
	d = 0
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	a5 = 1
	l = d - gf&a5
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ge - ((a4^(d-a4))&l ^ a4)
	gg = *(*int32)(unsafe.Add(a, uint32(cg)))
	a6 = c0 ^ (c0^fy)&c
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gg - ((a6^(d-a6))&l ^ a6)
	gh = *(*int32)(unsafe.Add(a, uint32(cc)))
	a7 = cZ ^ (cZ^fx)&c
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gh - ((a7^(d-a7))&l ^ a7)
	gi = *(*int32)(unsafe.Add(a, uint32(b8)))
	a8 = cY ^ (cY^fw)&c
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gi - ((a8^(d-a8))&l ^ a8)
	gj = *(*int32)(unsafe.Add(a, uint32(b4)))
	a9 = cX ^ (cX^fv)&c
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gj - ((a9^(d-a9))&l ^ a9)
	gk = *(*int32)(unsafe.Add(a, uint32(b0)))
	ba = cW ^ (cW^fu)&c
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gk - ((ba^(d-ba))&l ^ ba)
	gl = *(*int32)(unsafe.Add(a, uint32(bW)))
	bb = cV ^ (cV^ft)&c
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = gl - ((bb^(d-bb))&l ^ bb)
	gm = *(*int32)(unsafe.Add(a, uint32(bS)))
	bc = cU ^ (cU^fs)&c
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = gm - ((bc^(d-bc))&l ^ bc)
	gn = *(*int32)(unsafe.Add(a, uint32(bO)))
	bd = cT ^ (cT^fr)&c
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gn - ((bd^(d-bd))&l ^ bd)
	gp = *(*int32)(unsafe.Add(a, uint32(bK)))
	be = cS ^ (cS^fq)&c
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gp - ((be^(d-be))&l ^ be)
	bf = b + 384
	Fn27416(m, bf, b+672, bf)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(b+416)))
	dF = *(*int32)(unsafe.Add(a, uint32(b+412)))
	dG = 24
	dH = *(*int32)(unsafe.Add(a, uint32(b+408)))
	dI = *(*int32)(unsafe.Add(a, uint32(b+404)))
	dJ = 16
	dK = *(*int32)(unsafe.Add(a, uint32(b+400)))
	dL = *(*int32)(unsafe.Add(a, uint32(b+396)))
	dM = 8
	dN = *(*int32)(unsafe.Add(a, uint32(b+392)))
	dO = 4
	dP = *(*int32)(unsafe.Add(a, uint32(b+388)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+420)))
	bh = 19
	n = 25
	o = 26
	V = ((dE+(dF+(dH+(dI+(dK+(dL+(dN+(dP+(dQ+int32(uint32(bg*bh+16777216)>>(uint(n)%32)))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32))>>(uint(n)%32))>>(uint(o)%32)+bg)>>(uint(n)%32)*bh + dQ
	*(*uint8)(unsafe.Add(a, uint32(b+768))) = uint8(V)
	bi = 2
	gq = int32(uint32(V) >> (uint(dJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+770))) = uint8(gq)
	gr = int32(uint32(V) >> (uint(dM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+769))) = uint8(gr)
	bj = 5
	W = dP + V>>(uint(o)%32)
	gs = int32(uint32(W) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+773))) = uint8(gs)
	bk = 6
	gt = int32(uint32(W) >> (uint(bk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+772))) = uint8(gt)
	aA = 3
	gu = int32(uint32(V)>>(uint(dG)%32))&aA | W<<(uint(bi)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+771))) = uint8(gu)
	X = dN + W>>(uint(n)%32)
	dR = 13
	gv = int32(uint32(X) >> (uint(dR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+776))) = uint8(gv)
	gw = int32(uint32(X) >> (uint(bj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+775))) = uint8(gw)
	gx = X<<(uint(aA)%32) | int32(uint32(W&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+774))) = uint8(gx)
	Y = dL + X>>(uint(o)%32)
	gy = int32(uint32(Y) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+779))) = uint8(gy)
	dS = 10
	gz = int32(uint32(Y) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+778))) = uint8(gz)
	dT = 21
	gA = Y<<(uint(bj)%32) | int32(uint32(X&65011712)>>(uint(dT)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+777))) = uint8(gA)
	Z = dK + Y>>(uint(n)%32)
	dU = 18
	gB = int32(uint32(Z) >> (uint(dU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+783))) = uint8(gB)
	gC = int32(uint32(Z) >> (uint(dS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+782))) = uint8(gC)
	gD = int32(uint32(Z) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+781))) = uint8(gD)
	aa = dI + Z>>(uint(o)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+784))) = uint8(aa)
	gE = Z<<(uint(bk)%32) | int32(uint32(Y&33030144)>>(uint(bh)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+780))) = uint8(gE)
	gF = int32(uint32(aa) >> (uint(dJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+786))) = uint8(gF)
	gG = int32(uint32(aa) >> (uint(dM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+785))) = uint8(gG)
	ab = dH + aa>>(uint(n)%32)
	gH = int32(uint32(ab) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+789))) = uint8(gH)
	gI = int32(uint32(ab) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+788))) = uint8(gI)
	gJ = int32(uint32(aa)>>(uint(dG)%32))&a5 | ab<<(uint(a5)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+787))) = uint8(gJ)
	ac = dF + ab>>(uint(o)%32)
	gK = int32(uint32(ac) >> (uint(dR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+792))) = uint8(gK)
	gL = int32(uint32(ac) >> (uint(bj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+791))) = uint8(gL)
	gM = ac<<(uint(aA)%32) | int32(uint32(ab&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+790))) = uint8(gM)
	ad = dE + ac>>(uint(n)%32)
	gN = int32(uint32(ad) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+795))) = uint8(gN)
	gO = int32(uint32(ad) >> (uint(dO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+794))) = uint8(gO)
	gP = ad<<(uint(dO)%32) | int32(uint32(ac&31457280)>>(uint(dT)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+793))) = uint8(gP)
	aB = bg + ad>>(uint(o)%32)
	gQ = int32(uint32(aB) >> (uint(dS) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+798))) = uint8(gQ)
	gR = int32(uint32(aB) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+797))) = uint8(gR)
	gS = int32(uint32(aB&33292288) >> (uint(dU) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+799))) = uint8(gS)
	gT = aB<<(uint(bk)%32) | int32(uint32(ad&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+796))) = uint8(gT)
	e = 0
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+768)))
	aC = 1
	p = e - gU&aC
	bl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = p&(bl^(e-bl)) ^ bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = (bm^(e-bm))&p ^ bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = (bn^(e-bn))&p ^ bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = (bo^(e-bo))&p ^ bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = (bp^(e-bp))&p ^ bp
	bq = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = (bq^(e-bq))&p ^ bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = (br^(e-br))&p ^ br
	bs = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = (bs^(e-bs))&p ^ bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = (bt^(e-bt))&p ^ bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = (bu^(e-bu))&p ^ bu
	dV = *(*int32)(unsafe.Add(a, uint32(b+416)))
	dW = *(*int32)(unsafe.Add(a, uint32(b+412)))
	bv = 24
	dX = *(*int32)(unsafe.Add(a, uint32(b+408)))
	dY = 20
	dZ = *(*int32)(unsafe.Add(a, uint32(b+404)))
	bw = 16
	d0 = *(*int32)(unsafe.Add(a, uint32(b+400)))
	d1 = 12
	d2 = *(*int32)(unsafe.Add(a, uint32(b+396)))
	bx = 8
	d3 = *(*int32)(unsafe.Add(a, uint32(b+392)))
	by = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(b+388)))
	d5 = *(*int32)(unsafe.Add(a, uint32(b+384)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+420)))
	aD = 19
	f = 25
	g = 26
	ae = ((dV+(dW+(dX+(dZ+(d0+(d2+(d3+(d4+(d5+int32(uint32(bz*aD+16777216)>>(uint(f)%32)))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32)+bz)>>(uint(f)%32)*aD + d5
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	aE = 2
	gV = int32(uint32(ae) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aE))) = uint8(gV)
	gW = int32(uint32(ae) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aC))) = uint8(gW)
	aF = 5
	af = d4 + ae>>(uint(g)%32)
	d6 = 14
	gX = int32(uint32(af) >> (uint(d6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aF))) = uint8(gX)
	aG = 6
	gY = int32(uint32(af) >> (uint(aG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+by))) = uint8(gY)
	ag = 3
	gZ = int32(uint32(ae)>>(uint(bv)%32))&ag | af<<(uint(aE)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+ag))) = uint8(gZ)
	ah = d3 + af>>(uint(f)%32)
	bA = 13
	g0 = int32(uint32(ah) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+bx))) = uint8(g0)
	d7 = 7
	g1 = int32(uint32(ah) >> (uint(aF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d7))) = uint8(g1)
	d8 = 22
	g2 = ah<<(uint(ag)%32) | int32(uint32(af&29360128)>>(uint(d8)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aG))) = uint8(g2)
	d9 = 11
	ai = d2 + ah>>(uint(g)%32)
	g3 = int32(uint32(ai) >> (uint(d9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d9))) = uint8(g3)
	bB = 10
	g4 = int32(uint32(ai) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+bB))) = uint8(g4)
	bC = 21
	g5 = ai<<(uint(aF)%32) | int32(uint32(ah&65011712)>>(uint(bC)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+9))) = uint8(g5)
	ea = 15
	aj = d0 + ai>>(uint(f)%32)
	bD = 18
	g6 = int32(uint32(aj) >> (uint(bD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+ea))) = uint8(g6)
	g7 = int32(uint32(aj) >> (uint(bB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d6))) = uint8(g7)
	g8 = int32(uint32(aj) >> (uint(aE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+bA))) = uint8(g8)
	ak = dZ + aj>>(uint(g)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+bw))) = uint8(ak)
	g9 = aj<<(uint(aG)%32) | int32(uint32(ai&33030144)>>(uint(aD)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d1))) = uint8(g9)
	ha = int32(uint32(ak) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+bD))) = uint8(ha)
	hb = int32(uint32(ak) >> (uint(bx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+17))) = uint8(hb)
	al = dX + ak>>(uint(f)%32)
	hc = int32(uint32(al) >> (uint(ea) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+bC))) = uint8(hc)
	hd = int32(uint32(al) >> (uint(d7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+dY))) = uint8(hd)
	he = int32(uint32(ak)>>(uint(bv)%32))&aC | al<<(uint(aC)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+aD))) = uint8(he)
	am = dW + al>>(uint(g)%32)
	hf = int32(uint32(am) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+bv))) = uint8(hf)
	eb = 23
	hg = int32(uint32(am) >> (uint(aF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+eb))) = uint8(hg)
	hh = am<<(uint(ag)%32) | int32(uint32(al&58720256)>>(uint(eb)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d8))) = uint8(hh)
	an = dV + am>>(uint(f)%32)
	hi = int32(uint32(an) >> (uint(d1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+27))) = uint8(hi)
	hj = int32(uint32(an) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(hj)
	hk = an<<(uint(by)%32) | int32(uint32(am&31457280)>>(uint(bC)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+f))) = uint8(hk)
	aH = bz + an>>(uint(g)%32)
	hl = int32(uint32(aH) >> (uint(bB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+30))) = uint8(hl)
	hm = int32(uint32(aH) >> (uint(aE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+29))) = uint8(hm)
	hn = int32(uint32(aH&33292288) >> (uint(bD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+31))) = uint8(hn)
	ho = aH<<(uint(aG)%32) | int32(uint32(an&66060288)>>(uint(dY)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+28))) = uint8(ho)
	m.G0 = b + 800
	return
}
