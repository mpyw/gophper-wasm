//go:build !arm64 && !amd64

package p44

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p43"
	"math"
	"unsafe"
)

func Fn486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, aJ, d, b1, aK, en, aL, eo, b2, ep, eq, b3, er, aM, b4, es int32
	var et, b5, b6, aN, eu, b7, ev, ew, b8, ex, aO, b9, ey, ez, ca, cb int32
	var U, cc, bl, I, aP, eA, cd, eB, bm, bn, ce, cf, cg, aQ, ch, aR int32
	var ci, eC, eD, cj, eE, ck, eF, cl, eG, eH, eI, cm, aS, k, cn, co int32
	var cp, eJ, J, bo, eK, eL, cq, eM, eN, bp, eO, eP, cr, eQ, eR, aT int32
	var cs, ct, eS, eT, cu, bq, cv, cw, eU, eV, cx, cy, eW, ac, br, bs int32
	var bt, cz, eX, r, K, bu, b, eY, eZ, cA, e0, f, e1, bv, e2, L int32
	var e3, bw, e4, cB, E, e5, cC, e6, cD, N, e7, cE, e8, n, aU, ad int32
	var cF, j, e9, fa, fb, cG, fc, bx, fd, cH, fe, ff, fg, by, y, fh int32
	var g, t, fi, fj, fk, fl, cI, fm, u, fn, c, fo, fp, fq, bz, fr int32
	var cJ, fs, ft, cK, cL, fu, cM, fv, bA, fw, fx, cN, fy, fz, cO, fA int32
	var fB, cP, fC, fD, cQ, cR, bB, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, h, gc, gd, ge, gf, bC, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, i, bD, gQ, gR, gS, cS, gT, gU, cT, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, bE, z, g4, g5, g6, cU, g7, cV, V, cW, aV, bF int32
	var g8, g9, ha, aW, hb, hc, hd, he, hf, hg, bG, cX, hh, cY, bH, cZ int32
	var hi, c0, aX, hj, hk, hl, hm, hn, ho, hp, hq, hr, c1, hs, c2, ht int32
	var hu, hv, hw, hx, hy, hz, aY, hA, hB, hC, c3, hD, p, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, bI, v, bJ, iD, W, c4, iE int32
	var iF, iG, iH, iI, iJ, c5, iK, iL, iM, bK, X, iN, iO, aZ, iP, c6 int32
	var a0, iQ, iR, iS, iT, a1, a2, a3, iU, iV, c7, iW, iX, iY, ae, iZ int32
	var a4, bL, i0, af, i1, i2, i3, ag, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, a5, jd, je, jf, jg, c8, jh, c9, a6, ji, bM, jj, jk, jl, jm int32
	var bN, bO, bP, jn, jo, da, jp, jq, jr, ah, js, a7, bQ, jt, ai, ju int32
	var jv, jw, aj, jx, jy, jz, jA, jB, jC, jD, jE, jF, a8, jG, db, dc int32
	var jH, jI, jJ, jK, jL, dd, jM, de, jN, A, jO, df, ak, a9, jP, jQ int32
	var jR, O, jS, jT, jU, dg, jV, dh, bR, jW, di, jX, jY, jZ, dj, dk int32
	var j0, j1, dl, j2, j3, j4, dm, j5, j6, j7, dn, j8, do, j9, ka, dp int32
	var kb, bS, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dq, kn, bT int32
	var ko, dr, kp, kq, ds, bU, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var dt, kB, du, kC, kD, dv, kE, dw, al, kF, dx, kG, kH, kI, kJ, dy int32
	var kK, e, kL, bV, am, F, an, ao, ap, q, Y, dz, aq, ar, as, at int32
	var kM, dA, au, ba, kN, kO, kP, bb, kQ, kR, dB, kS, dC, kT, kU, kV int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, kW, kX, dD int32
	var kY, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, kZ, bc, w, bd int32
	var l, x, be, B, bf, bg, bW, bX, dP, k0, dQ, dR, k1, Z, dS, k2 int32
	var bh, k3, k4, dT, k5, dU, k6, dV, k7, k8, dW, k9, dX, dY, la, aa int32
	var dZ, lb, bi, lc, ld, d0, le, bY, bZ, d1, lf, P, d2, d3, lg, lh int32
	var bj, d4, d5, d6, li, aI, lj, lk, C, d7, ll, lm, ln, lo, d8, d9 int32
	var lp, ea, lq, eb, lr, ec, ed, ls, ab, ee, lt, bk, lu, lv, ef, lw int32
	var eg, lx, b0, eh, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ int32
	var lK, lL, lM, ei, lN, lO, lP, lQ, lR, lS, ej, lT, lU, ek, el, em int32
	var G, Q, D, R, H, S, T, lV, lW, lX, lY, lZ, l2, l3, o int32
	_, _, _, _, _, _ = fs, hd, i2, jv, lV, lX
	s = 0
	aJ = m.G0
	d = aJ + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = s
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aK-9) <= 4294967291 {
		goto am
	}
	aL = l0 + 48
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eo != 6 {
		goto an
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b3 != 0 {
		aM = b3
		goto A
	}
	er = *(*int32)(unsafe.Add(a, 12))
	b5 = er
	b6 = 0
ao:
	aN = l0 - -64
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if eu != 6 {
		goto ap
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b8 != 0 {
		aO = b8
		goto B
	}
	ex = *(*int32)(unsafe.Add(a, 12))
	ca = ex
	cb = 0
aq:
	U = l0 + 80
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cc == 8 {
		goto ar
	}
	cj = cc
as:
	if cj&255 == 6 {
		goto at
	}
	ck = Fn9542(m, U, 3)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if ck != 0 {
		cm = ck
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	if cl == 0 {
		goto au
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Fn9525(m, 5, 3, eH+16, 0, U)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	o = d
e:
	m.G0 = o - -64
	return
h:
	lV = Fn14230(m, S)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = Fn14230(m, R)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if H != 0 {
		goto av
	}
D:
	Fn15598(m, Q)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	if G == 0 {
		o = D
		goto e
	}
	if T == 0 {
		o = D
		goto e
	}
	Fn17028(m, G)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	o = D
	goto e
E:
	bu = 0
	b = Fn526(m, l0+96, bu, 9355702, bu, 4)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if b == 0 {
		goto aw
	}
	f = Fn516(m, aS, k, 3)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if f == 0 {
		goto ax
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if e3&1 == 0 {
		goto F
	}
	if L&64 == 0 {
		goto F
	}
	bw = 0
	Fn8924(m, bw, 2, 8762594, bw)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	G = f
	Q = b
	D = d
	R = 0
	H = r
	S = bw
	T = k
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	r = 0
	K = l1 + 8
	goto E
n:
	cz = 0
	Fn9525(m, bt, bs, cz, cz, br)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	o = d
	goto e
am:
	Fn9524(m, 5, 8)
	a = m.M
	en = m.ExcPending
	if en == 0 {
		br = s
		bs = s
		bt = b1
		goto n
	}
a:
	return
A:
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	es = Fn27955(m, aM+16)
	a = m.M
	if b4 == es {
		b5 = b4
		b6 = aM
		goto ao
	}
	Fn9525(m, 9, 1, 0, 16, aL)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	o = d
	goto e
an:
	b2 = Fn9542(m, aL, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if b2 != 0 {
		aM = b2
		goto A
	}
	Fn9525(m, 9, 1, 0, 16, aL)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	o = d
	goto e
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ey = Fn27955(m, aO+16)
	a = m.M
	if b9 == ey {
		ca = b9
		cb = aO
		goto aq
	}
	Fn9525(m, 9, 2, 0, 16, aN)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	o = d
	goto e
ap:
	b7 = Fn9542(m, aN, 2)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if b7 != 0 {
		aO = b7
		goto B
	}
	Fn9525(m, 9, 2, 0, 16, aN)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	o = d
	goto e
j:
	cn = l0 + 112
	co = 9
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cp == 7 {
		goto ay
	}
	if cp != 1 {
		goto az
	}
	J = 0
aA:
	if aK == 5 {
		goto i
	}
	bo = l0 + 128
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if eK == 4 {
		goto aB
	}
	cq = 6
	eM = Fn9548(m, bo, aJ+-4, cq)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM == 0 {
		br = bo
		bs = cq
		bt = co
		goto n
	}
aC:
	if uint32(aK) < 7 {
		goto i
	}
	bp = l0 + 144
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if eO == 4 {
		goto aD
	}
	cr = 7
	eQ = Fn9548(m, bp, aJ+-8, cr)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		br = bp
		bs = cr
		bt = co
		goto n
	}
aE:
	if aK != 8 {
		goto i
	}
	aT = l0 + 160
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if cs != 6 {
		goto aF
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cu == 0 {
		goto i
	}
	bq = cu
aG:
	cv = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	cw = bq + 16
	eU = Fn27955(m, cw)
	a = m.M
	if cv != eU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	cx = 8
	cy = Fn519(m, cw, cv, cx)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if cy != 0 {
		r = cy
		K = l1 + cx
		goto E
	}
	ac = 0
	G = ac
	Q = ac
	D = d
	R = ac
	H = ac
	S = ac
	T = k
	goto h
C:
	aS = 0
	k = cm
	goto j
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if I == 0 {
		aS = bl
		k = s
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if aP == I {
		aS = bl
		k = s
		goto j
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if eA&1 != 0 {
		goto aI
	}
	cg = aP
aJ:
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	ch = base.B2i32(aQ == I)
	if aQ == I {
		aR = ch
		goto o
	}
	if aQ != 0 {
		cg = aQ
		goto aJ
	}
	aR = ch
o:
	ci = aR
aK:
	if ci != 0 {
		goto aL
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	cj = eD
	goto as
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(aP)+272))
	if cd == 0 {
		goto aM
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)+288))
	bm = eB
	bn = cd - 1
aN:
	ce = *(*int32)(unsafe.Add(a, uint32(bm)))
	cf = base.B2i32(ce == I)
	if ce == I {
		aR = cf
		goto o
	}
	if bn != 0 {
		bm = bm + 4
		bn = bn - 1
		goto aN
	}
	aR = cf
	goto o
aM:
	ci = 0
	goto aK
aL:
	eC = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = eC
	k = s
	goto j
at:
	eE = *(*int32)(unsafe.Add(a, uint32(U)))
	cm = eE
	goto C
au:
	Fn9525(m, 9, 3, 0, 34, U)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	o = d
	goto e
ay:
	J = cn
	goto aA
az:
	Fn9525(m, 9, 5, 0, 7, cn)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	o = d
	goto e
aB:
	eL = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = eL
	goto aC
aD:
	eP = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = eP
	goto aE
aF:
	if cs == 1 {
		goto i
	}
	ct = Fn9542(m, aT, 8)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if ct != 0 {
		bq = ct
		goto aG
	}
	Fn9525(m, 9, 8, 0, 17, aT)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	o = d
	goto e
aH:
	Fn9525(m, 9, 8, 0, 17, aT)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	o = d
	goto e
G:
	em = 0
	G = ek
	Q = el
	D = d
	R = em
	H = r
	S = em
	T = k
	goto h
H:
	ek = bu
	el = 0
	goto G
aw:
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if eZ != 0 {
		goto H
	}
	cA = 0
	Fn8924(m, cA, 2, 8408790, cA)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto H
ax:
	bv = 0
	Fn8924(m, bv, 2, 8897616, bv)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ek = bv
	el = b
	goto G
F:
	cB = b6 + 16
	E = Fn531(m, cB, b5, 1, 8622652)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if E == 0 {
		goto aO
	}
	cD = cb + 16
	N = Fn531(m, cD, ca, 2, 8425703)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if N == 0 {
		goto aP
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aU = 0
	ad = 524334
	cF = 560
	j = Fn14556(m, aU, aU)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if j == 0 {
		av = cF
		aw = f
		ax = j
		ay = b
		az = d
		aA = N
		aB = r
		aC = E
		aD = ad
		aE = J
		aF = k
		aG = L
		aH = K
		goto k
	}
	fa = Fn14585(m, j)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		av = cF
		aw = f
		ax = j
		ay = b
		az = d
		aA = N
		aB = r
		aC = E
		aD = ad
		aE = J
		aF = k
		aG = L
		aH = K
		goto k
	}
	if n&524288 == 0 {
		goto I
	}
	cG = Fn16067(m, 787)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bx = Fn14562(m, j)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if bx == 0 {
		by = aU
		goto J
	}
	if cG != 0 {
		goto aQ
	}
aR:
	by = 1
J:
	if by != 0 {
		goto I
	}
	av = 566
	aw = f
	ax = j
	ay = b
	az = d
	aA = N
	aB = r
	aC = E
	aD = ad
	aE = J
	aF = k
	aG = L
	aH = K
k:
	Fn14959(m)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	Fn14960(m, 8984962, av, 8419779)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	dD = 0
	Fn14961(m, 46, aD, dD, dD)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	dE = aw
	dF = ax
	dG = ay
	dH = az
	dI = aA
	dJ = aB
	dK = aC
	dL = aE
	dM = aF
	dN = aG
	dO = aH
aS:
	Fn14552(m, dF)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	bc = dE
	w = 0
	bd = dG
	l = dH
	x = dI
	be = dJ
	B = dK
	bf = dL
	bg = dM
	bW = dN
	bX = dO
K:
	if w == 0 {
		goto aT
	}
	dV = 0
	k7 = Fn14237(m, B, 1, dV, dV)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if k7 != 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if bf == 0 {
		b0 = bY
		goto p
	}
	if bY != 1 {
		b0 = bY
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if d1 == 0 {
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	P = lf
	d2 = 0
	d3 = d1
aV:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+8)))
	if lg&4 != 0 {
		goto aW
	}
	lh = *(*int32)(unsafe.Add(a, uint32(P)+20))
	bj = lh
	d4 = P + 24
aX:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if d5 != 6 {
		goto aY
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if lj&64 != 0 {
		C = aI
		goto M
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = lk + 1
	C = aI
M:
	if bj != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = C + 16
	ln = Fn14268(m, x, 9313814, l+32)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d8 = ln
a0:
	d9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if d9&64 != 0 {
		goto q
	}
	lp = *(*int32)(unsafe.Add(a, uint32(C)))
	ea = lp - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto q
	}
	if d9&128 != 0 {
		goto a1
	}
	Fn9438(m, C)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
q:
	if 0 <= d8 {
		goto N
	}
	eb = Fn14949(m)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	if eb == 0 {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	if ec == 0 {
		goto a2
	}
	ab = ec
a3:
	ee = eb
a4:
	lt = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	bk = base.I32_rem_s(lt+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = bk
	lu = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	if lu == bk {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(ab+bk<<2))) = ee
	ef = Fn14949(m)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if ef != 0 {
		ee = ef
		goto a4
	}
f:
	Fn14552(m, w)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	G = bc
	Q = bd
	D = l
	R = x
	H = be
	S = B
	T = bg
	goto h
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	cC = 0
	Fn8924(m, cC, 2, 9287264, d)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	G = f
	Q = b
	D = d
	R = 0
	H = r
	S = cC
	T = k
	goto h
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cD
	cE = 0
	Fn8924(m, cE, 2, 9287234, aJ+-48)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	G = f
	Q = b
	D = d
	R = cE
	H = r
	S = E
	T = k
	goto h
I:
	if b == 0 {
		am = f
		F = j
		an = b
		ao = d
		ap = N
		q = r
		Y = E
		dz = ad
		aq = J
		ar = k
		as = L
		at = K
		goto O
	}
	y = 0
	fh = m.G0
	g = fh - 112
	m.G0 = g
	if j != 0 {
		goto a7
	}
	t = y
a8:
	fi = Fn16836(m, f, b)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		goto a9
	}
	u = Fn14585(m, j)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if u == 0 {
		e = s
		goto b
	}
	c = Fn14131(m, 23344484)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if c == 0 {
		goto ba
	}
	cJ = -1
	fs = Fn16720(m, f, cJ, cJ)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = cK + 1
	if base.B2i32(0 < cK) == 0 {
		e = c
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL + 1
	if base.B2i32(0 < cL) == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	cM = Fn15015(m)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cM
	if cM == bA {
		goto bc
	}
	if n&65536 != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fC = Fn14570(m, cP+4, f)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		e = c
		goto b
	}
	cQ = cP
	cR = 0
be:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	bB = n & 256
	if bB == 0 {
		goto r
	}
	fE = Fn15612(m, b, 9181198)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE != 0 {
		h = 23349264
		goto c
	}
	fG = Fn15612(m, b, 9175334)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG != 0 {
		h = 23349284
		goto c
	}
	fI = Fn15612(m, b, 9165100)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI != 0 {
		h = 23349304
		goto c
	}
	fK = Fn15612(m, b, 9159121)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK != 0 {
		h = 23349324
		goto c
	}
	fM = Fn15612(m, b, 9162297)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != 0 {
		h = 23349344
		goto c
	}
	fO = Fn15612(m, b, 8771673)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO != 0 {
		h = 23349364
		goto c
	}
	fQ = Fn15612(m, b, 8557173)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ != 0 {
		h = 23349384
		goto c
	}
	fS = Fn15612(m, b, 8771939)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != 0 {
		h = 23349404
		goto c
	}
	fU = Fn15612(m, b, 8557392)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU != 0 {
		h = 23349424
		goto c
	}
	fW = Fn15612(m, b, 8771795)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW != 0 {
		h = 23349444
		goto c
	}
	fY = Fn15612(m, b, 8557280)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != 0 {
		h = 23349464
		goto c
	}
	f0 = Fn15612(m, b, 8771627)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		h = 23349484
		goto c
	}
	f2 = Fn15612(m, b, 8557127)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 != 0 {
		h = 23349504
		goto c
	}
	f4 = Fn15612(m, b, 8771893)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 != 0 {
		h = 23349524
		goto c
	}
	f6 = Fn15612(m, b, 8557346)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 != 0 {
		h = 23349544
		goto c
	}
	f8 = Fn15612(m, b, 8771749)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 != 0 {
		h = 23349564
		goto c
	}
	ga = Fn15612(m, b, 8557234)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		goto r
	}
	h = 23349584
c:
	gc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ge = Fn16069(m, gd)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bC = Fn15505(m, ge)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if bC == 0 {
		goto r
	}
	if gc == 0 {
		goto bf
	}
	z = bC
P:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g5 = Fn14176(m, g4, z)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if g5 == 0 {
		e = c
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cU == 0 {
		goto bg
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = g7
bh:
	if cV <= 0 {
		goto bi
	}
	V = 0
bj:
	cW = g + 108
	aV = 0
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bF == aV {
		aW = aV
		goto s
	}
	if V < 0 {
		aW = aV
		goto s
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if g8 <= V {
		aW = aV
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+V<<2)))
	aW = ha
s:
	if cW != 0 {
		goto bk
	}
bl:
	hc = *(*int32)(unsafe.Add(a, uint32(g)+108))
	hd = Fn16076(m, g+48, 50, hc, 0)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = Fn15101(m, z, g+48)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != 0 {
		bH = V
		goto Q
	}
	bG = V + 1
	cX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cX == 0 {
		goto bm
	}
	hh = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = hh
bn:
	if bG < cY {
		V = bG
		goto bj
	}
	bH = bG
Q:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cZ == 0 {
		goto bo
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = hi
bp:
	if c0 != bH {
		goto R
	}
	aX = Fn14131(m, 23328664)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if aX == 0 {
		goto S
	}
	hk = Fn14176(m, aX, z)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		goto S
	}
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hn = Fn16457(m, hm, aX)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if hn != 0 {
		goto R
	}
S:
	Fn14172(m, aX)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn14960(m, 8985513, 656, 8603288)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	c1 = 0
	Fn14961(m, 46, 524303, c1, c1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	e = c
b:
	Fn14126(m, e, 23344484)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	bV = s
T:
	m.G0 = g + 112
	if bV != 0 {
		am = f
		F = j
		an = b
		ao = d
		ap = N
		q = r
		Y = E
		dz = ad
		aq = J
		ar = k
		as = L
		at = K
		goto O
	}
	av = 571
	aw = f
	ax = j
	ay = b
	az = d
	aA = N
	aB = r
	aC = E
	aD = 99
	aE = J
	aF = k
	aG = L
	aH = K
	goto k
aQ:
	cH = Fn16084(m, cG)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if cH == 0 {
		by = aU
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bx)))
	Fn14046(m, ff)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cH
	goto aR
O:
	if q == 0 {
		goto bq
	}
	kM = *(*int32)(unsafe.Add(a, uint32(q)))
	dA = kM
br:
	if dA <= 0 {
		goto U
	}
	au = 0
bs:
	ba = 0
	if q == ba {
		bb = ba
		goto t
	}
	if au < 0 {
		bb = ba
		goto t
	}
	kN = *(*int32)(unsafe.Add(a, uint32(q)))
	if kN <= au {
		bb = ba
		goto t
	}
	kO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+au<<2)))
	bb = kP
t:
	kQ = Fn14565(m, F, bb)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if kQ != 0 {
		goto bt
	}
	av = 579
	aw = am
	ax = F
	ay = an
	az = ao
	aA = ap
	aB = q
	aC = Y
	aD = dz
	aE = aq
	aF = ar
	aG = as
	aH = at
	goto k
a7:
	t = j + 8
	goto a8
a9:
	Fn14959(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn14960(m, 8985513, 588, 8603288)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cI = 0
	Fn14961(m, 46, 136, cI, cI)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = s
	goto T
ba:
	Fn14959(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn14960(m, 8985513, 596, 8603288)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bz = 0
	Fn14961(m, 46, 524301, bz, bz)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	e = bz
	goto b
bb:
	Fn17028(m, f)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	e = c
	goto b
bc:
	Fn14959(m)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	Fn14960(m, 8985513, 617, 8603288)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cN = 0
	Fn14961(m, 46, 524294, cN, cN)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	e = c
	goto b
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	if fz <= 2 {
		goto bu
	}
bv:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = Fn14571(m, cO+4, f)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		e = c
		goto b
	}
	cQ = cO
	cR = 1
	goto be
bu:
	*(*int32)(unsafe.Add(a, uint32(u))) = 3
	goto bv
V:
	if bE == 0 {
		e = c
		goto b
	}
	z = bE
	goto P
W:
	bE = 0
	goto V
bw:
	Fn14959(m)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn14960(m, 8985513, 513, 8884937)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g2
	Fn14961(m, 46, 128, 8951179, g+16)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto W
X:
	gT = Fn16069(m, cS)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cT = Fn15505(m, gT)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if cT != 0 {
		bE = cT
		goto V
	}
	Fn14959(m)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	Fn14960(m, 8985513, 519, 8884937)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = gY
	Fn14961(m, 46, 128, 8951191, g+32)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto W
Y:
	gQ = Fn15614(m, b, g+48)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ <= 0 {
		goto bw
	}
	gS = *(*int32)(unsafe.Add(a, uint32(g)+48))
	cS = gS
	goto X
bf:
	z = bC
	goto P
r:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	gh = Fn15612(m, b, 9181198)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		i = 23349264
		goto d
	}
	gj = Fn15612(m, b, 9175334)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj != 0 {
		i = 23349284
		goto d
	}
	gl = Fn15612(m, b, 9165100)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl != 0 {
		i = 23349304
		goto d
	}
	gn = Fn15612(m, b, 9159121)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn != 0 {
		i = 23349324
		goto d
	}
	gq = Fn15612(m, b, 9162297)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != 0 {
		i = 23349344
		goto d
	}
	gs = Fn15612(m, b, 8771673)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		i = 23349364
		goto d
	}
	gu = Fn15612(m, b, 8557173)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		i = 23349384
		goto d
	}
	gw = Fn15612(m, b, 8771939)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw != 0 {
		i = 23349404
		goto d
	}
	gy = Fn15612(m, b, 8557392)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		i = 23349424
		goto d
	}
	gA = Fn15612(m, b, 8771795)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA != 0 {
		i = 23349444
		goto d
	}
	gC = Fn15612(m, b, 8557280)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC != 0 {
		i = 23349464
		goto d
	}
	gE = Fn15612(m, b, 8771627)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != 0 {
		i = 23349484
		goto d
	}
	gG = Fn15612(m, b, 8557127)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		i = 23349504
		goto d
	}
	gI = Fn15612(m, b, 8771893)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI != 0 {
		i = 23349524
		goto d
	}
	gK = Fn15612(m, b, 8557346)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		i = 23349544
		goto d
	}
	gM = Fn15612(m, b, 8771749)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 0 {
		i = 23349564
		goto d
	}
	gO = Fn15612(m, b, 8557234)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto Y
	}
	i = 23349584
d:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bD
	if bD != 0 {
		cS = bD
		goto X
	}
	goto Y
bg:
	cV = -1
	goto bh
bi:
	bH = 0
	goto Q
bk:
	hb = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = hb
	goto bl
bm:
	cY = -1
	goto bn
R:
	c2 = n & 262144
	if c2 != 0 {
		goto Z
	}
	ht = Fn14588(m, c, 0)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht != 0 {
		goto Z
	}
	Fn14959(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	Fn14960(m, 8985513, 661, 8603288)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = hx
	Fn14961(m, 46, 195, 8951179, g)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	e = c
	goto b
bo:
	c0 = -1
	goto bp
Z:
	if bB != 0 {
		goto l
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hz != 0 {
		goto aa
	}
	aY = Fn16444(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if aY != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	if aY != 0 {
		goto aa
	}
	Fn14959(m)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	Fn14960(m, 8985513, 673, 8603288)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	c3 = 0
	Fn14961(m, 46, 524303, c3, c3)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	e = c
	goto b
l:
	if n&2 != 0 {
		goto ab
	}
	kj = Fn14565(m, j, f)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 0 {
		goto ab
	}
	Fn14959(m)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	Fn14960(m, 8985513, 733, 8603288)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	dq = 0
	Fn14961(m, 46, 524334, dq, dq)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	e = c
	goto b
aa:
	if n&512 == 0 {
		goto bz
	}
bA:
	if n&4194304 != 0 {
		goto bB
	}
bC:
	if n&1048576 == 0 {
		goto bD
	}
	iL = Fn15101(m, z, 9201853)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		goto bE
	}
	bK = 524342
	X = Fn14131(m, 23371456)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if X == 0 {
		goto bF
	}
	iO = *(*int32)(unsafe.Add(a, uint32(X)))
	if iO != 0 {
		goto ac
	}
	aZ = Fn16444(m)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if aZ != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ
	if aZ != 0 {
		goto ac
	}
	a1 = 0
	a2 = 38
	a3 = 524303
u:
	Fn14959(m)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	Fn14960(m, 8986757, a2, 8473764)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	c7 = 0
	Fn14961(m, 54, a3, c7, c7)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	Fn14971(m, X)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	Fn14969(m, a1)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	ae = 0
bI:
	if ae == 0 {
		e = c
		goto b
	}
	iZ = m.G0
	a4 = iZ - 16
	m.G0 = a4
	bL = Fn14970(m, ae, 0)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if bL <= 0 {
		a5 = y
		goto v
	}
	af = Fn15838(m, bL, 8985513, 302)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if af == 0 {
		a5 = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = af
	i2 = Fn14970(m, ae, a4+12)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	ag = Fn14083(m)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if ag != 0 {
		goto bJ
	}
bK:
	Fn14084(m, ag)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	Fn15841(m, af, 8985513, 309)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	a5 = y
v:
	m.G0 = a4 + 16
	Fn14971(m, ae)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	db = a5
bL:
	if db == 0 {
		e = c
		goto b
	}
bD:
	if n&32768 == 0 {
		goto l
	}
	dc = 0
	jH = *(*int32)(unsafe.Add(a, uint32(j)))
	jI = Fn16077(m, jH)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != 22 {
		goto bM
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if de == 0 {
		A = dc
		goto ad
	}
	jN = *(*int32)(unsafe.Add(a, uint32(de)+20))
	A = jN
ad:
	if A == 0 {
		goto bN
	}
	jO = *(*int32)(unsafe.Add(a, uint32(A)))
	df = jO
bO:
	if 0 < df {
		goto bP
	}
bQ:
	Fn14959(m)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	Fn14960(m, 8985513, 169, 8445550)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dp = 0
	Fn14961(m, 46, 131, dp, dp)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	bS = 0
ae:
	if bS == 0 {
		e = c
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = Fn14577(m, c, 50, 6, ke, -1)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if kf <= 0 {
		e = c
		goto b
	}
	if n&278528 != 0 {
		goto l
	}
	kh = Fn14589(m, c)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if kh == 0 {
		e = c
		goto b
	}
	goto l
bx:
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = 9551
	goto by
bE:
	c9 = 524342
	a6 = Fn14131(m, 23371528)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if a6 == 0 {
		bN = 0
		bO = c9
		bP = 135
		goto w
	}
	bM = Fn14977(m, z, f)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if bM == 0 {
		goto bR
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a6)))
	jl = Fn16457(m, jk, bM)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl == 0 {
		goto bS
	}
	ah = a6
bT:
	if ah == 0 {
		e = c
		goto b
	}
	js = m.G0
	a7 = js - 16
	m.G0 = a7
	bQ = Fn14974(m, ah, 0)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if bQ <= 0 {
		a8 = y
		goto x
	}
	ai = Fn15838(m, bQ, 8985513, 327)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if ai == 0 {
		a8 = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ai
	jv = Fn14974(m, ah, a7+12)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	aj = Fn14083(m)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if aj != 0 {
		goto bU
	}
bV:
	Fn14084(m, aj)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	Fn15841(m, ai, 8985513, 334)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	a8 = y
x:
	m.G0 = a7 + 16
	Fn14975(m, ah)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	db = a8
	goto bL
af:
	Fn14959(m)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	Fn14960(m, 8985513, 685, 8603288)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	c8 = 0
	Fn14961(m, 46, 524334, c8, c8)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	e = c
	goto b
bW:
	Fn16460(m, bJ, 9552)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto af
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	p = g + 48
	hE = Fn16069(m, 427)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = Fn15502(m, hE)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if hG == 0 {
		goto ag
	}
	hI = Fn14591(m, p, 427, -1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI != 0 {
		goto ag
	}
	v = 0
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if v == 0 {
		goto bW
	}
	iD = m.G0
	W = iD - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	c4 = Fn14121(m, bJ, W+12, 23328744)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if 0 < c4 {
		goto bX
	}
	c5 = s
bY:
	m.G0 = W + 16
	Fn16460(m, bJ, 9552)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if c5 == 0 {
		goto af
	}
	goto bA
ag:
	hK = Fn16069(m, 982)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = Fn15505(m, hK)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM == 0 {
		goto bZ
	}
	hO = Fn14591(m, p, 982, -1)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO == 0 {
		v = 0
		goto g
	}
bZ:
	hQ = Fn16069(m, 983)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = Fn15505(m, hQ)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS == 0 {
		goto b0
	}
	hU = Fn14591(m, p, 983, -1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if hU == 0 {
		v = 0
		goto g
	}
b0:
	hW = Fn16069(m, 809)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = Fn15505(m, hW)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY == 0 {
		goto b1
	}
	h0 = Fn14591(m, p, 809, -1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if h0 == 0 {
		v = 0
		goto g
	}
b1:
	h2 = Fn16069(m, 813)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = Fn15502(m, h2)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if h4 == 0 {
		goto b2
	}
	h6 = Fn14591(m, p, 813, -1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if h6 == 0 {
		v = 0
		goto g
	}
b2:
	h8 = Fn16069(m, 423)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = Fn15502(m, h8)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ia == 0 {
		goto b3
	}
	ic = Fn14591(m, p, 423, -1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic == 0 {
		v = 0
		goto g
	}
b3:
	ie = Fn16069(m, 419)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = Fn15502(m, ie)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == 0 {
		goto b4
	}
	ij = Fn14591(m, p, 419, -1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij == 0 {
		v = 0
		goto g
	}
b4:
	il = Fn16069(m, 44)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = Fn15502(m, il)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in == 0 {
		goto b5
	}
	ip = Fn14591(m, p, 44, -1)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == 0 {
		v = 0
		goto g
	}
b5:
	ir = Fn16069(m, 37)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = Fn15502(m, ir)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it == 0 {
		goto b6
	}
	iv = Fn14591(m, p, 37, 128)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv == 0 {
		v = 0
		goto g
	}
b6:
	ix = Fn14592(m, p, 37, 64)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		bI = y
		goto ah
	}
	iz = Fn14592(m, p, 31, -1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz == 0 {
		bI = y
		goto ah
	}
	iB = Fn14592(m, p, 37, 40)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	bI = iB
ah:
	v = bI
	goto g
bX:
	iF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	iG = Fn14577(m, c, 167, 16, iF, c4)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn15841(m, iI, 8985513, 1552)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	c5 = iG
	goto bY
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	goto bC
bF:
	a1 = 0
	a2 = 33
	a3 = bK
	goto u
ac:
	c6 = 44
	a0 = Fn14976(m, f)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if a0 == 0 {
		a1 = a0
		a2 = c6
		a3 = bK
		goto u
	}
	iR = *(*int32)(unsafe.Add(a, uint32(X)))
	iS = Fn16457(m, iR, a0)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if iS == 0 {
		a1 = a0
		a2 = c6
		a3 = bK
		goto u
	}
	ae = X
	goto bI
bG:
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = 9763
	goto bH
b7:
	Fn15841(m, af, 8985513, 312)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = Fn14577(m, c, 223, 16, ag, -1)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	Fn14084(m, ag)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	a5 = ja
	goto v
bJ:
	i5 = Fn14081(m, ag, af, bL)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if i5 != 0 {
		goto b7
	}
	goto bK
w:
	Fn14959(m)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	Fn14960(m, 8986757, bP, 8473816)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	da = 0
	Fn14961(m, 54, bO, da, da)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	Fn14975(m, a6)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	Fn14973(m, bN)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	ah = 0
	goto bT
bR:
	bN = 0
	bO = c9
	bP = 140
	goto w
bS:
	bN = bM
	bO = 524303
	bP = 144
	goto w
b8:
	Fn15841(m, ai, 8985513, 337)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = Fn14577(m, c, 1086, 16, aj, -1)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	Fn14084(m, aj)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	a8 = jD
	goto x
bU:
	jy = Fn14081(m, aj, ai, bQ)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy != 0 {
		goto b8
	}
	goto bV
bM:
	Fn14959(m)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	Fn14960(m, 8985513, 30, 8921459)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dd = 0
	Fn14961(m, 46, 108, dd, dd)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	A = dc
	goto ad
bN:
	df = -1
	goto bO
bP:
	ak = 0
b9:
	a9 = 0
	if A == a9 {
		O = a9
		goto y
	}
	if ak < 0 {
		O = a9
		goto y
	}
	jP = *(*int32)(unsafe.Add(a, uint32(A)))
	if jP <= ak {
		O = a9
		goto y
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ+ak<<2)))
	O = jR
y:
	if O == c {
		goto z
	}
	jS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	jT = Fn16461(m, jS)
	a = m.M
	if jT < 0 {
		goto z
	}
	jU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(jV)))
	bR = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	di = bR - jW
	if di != 0 {
		goto ca
	}
	if bR == 0 {
		goto cb
	}
	jX = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	jZ = Fn27942(m, jX, jY, bR)
	a = m.M
	dj = jZ
cc:
	dk = dj
cd:
	if dk != 0 {
		goto z
	}
	j0 = Fn16067(m, 51)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	dl = Fn14578(m, O, j0, 4)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if dl == 0 {
		goto ce
	}
	j6 = Fn14577(m, c, 51, 4, dl, -1)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	bS = base.B2i32(j6 != 0)
	goto ae
z:
	dn = ak + 1
	if A == 0 {
		goto cf
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(A)))
	do = j8
cg:
	if dn < do {
		ak = dn
		goto b9
	}
	goto bQ
ca:
	dj = di
	goto cc
cb:
	dk = 0
	goto cd
ce:
	Fn14959(m)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	Fn14960(m, 8985513, 158, 8445550)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	dm = 0
	Fn14961(m, 46, 114, dm, dm)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	bS = 0
	goto ae
cf:
	do = -1
	goto cg
ab:
	if c2 == 0 {
		goto ai
	}
	bT = c + 40
	if bB != 0 {
		goto ch
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ky = Fn15109(m, z)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if t == 0 {
		goto ci
	}
	kA = *(*int32)(unsafe.Add(a, uint32(t)))
	dt = kA
cj:
	if t == 0 {
		goto ck
	}
	kB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	du = kB
cl:
	kC = Fn15475(m, kx, bT, ky, dt, du, b, 0)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC <= 0 {
		goto cm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kE = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = kE | 1024
ai:
	dw = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if dw == 0 {
		goto cn
	}
	dx = dw
co:
	kG = Fn16457(m, dx, c)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if kG == 0 {
		goto aj
	}
	bV = c
	goto T
ch:
	if t == 0 {
		goto cp
	}
	ko = *(*int32)(unsafe.Add(a, uint32(t)))
	dr = ko
cq:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t == 0 {
		goto cr
	}
	kq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = kq
cs:
	bU = Fn15646(m, dr, kp, ds)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bU
	if bU == 0 {
		e = c
		goto b
	}
	ks = Fn15670(m, bU)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks <= 0 {
		e = c
		goto b
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bT)))
	kv = Fn15660(m, ku, z)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if 0 < kv {
		goto ai
	}
	e = c
	goto b
cp:
	dr = 0
	goto cq
cr:
	ds = 0
	goto cs
ci:
	dt = 0
	goto cj
ck:
	du = 0
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	e = c
	goto b
aj:
	Fn14959(m)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	Fn14960(m, 8985513, 763, 8603288)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	dy = 0
	Fn14961(m, 46, 524303, dy, dy)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	e = c
	goto b
cn:
	al = Fn16444(m)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if al != 0 {
		goto ct
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = al
	if al == 0 {
		goto aj
	}
	dx = al
	goto co
ct:
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 9553
	goto cu
U:
	if n&64 == 0 {
		goto cv
	}
cw:
	if n&20480 != 0 {
		bc = am
		w = F
		bd = an
		l = ao
		x = ap
		be = q
		B = Y
		bf = aq
		bg = ar
		bW = as
		bX = at
		goto K
	}
	kU = Fn14598(m, F, Y, n)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if kU != 0 {
		bc = am
		w = F
		bd = an
		l = ao
		x = ap
		be = q
		B = Y
		bf = aq
		bg = ar
		bW = as
		bX = at
		goto K
	}
	dE = am
	dF = F
	dG = an
	dH = ao
	dI = ap
	dJ = q
	dK = Y
	dL = aq
	dM = ar
	dN = as
	dO = at
	goto aS
bq:
	dA = -1
	goto br
bt:
	dB = au + 1
	if q == 0 {
		goto cx
	}
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	dC = kS
cy:
	if dB < dC {
		au = dB
		goto bs
	}
	goto U
cx:
	dC = -1
	goto cy
cv:
	Fn14558(m, F)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto cw
aT:
	dP = Fn14949(m)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if dP != 0 {
		goto cz
	}
cA:
	dU = 0
	Fn8924(m, dU, 2, 9287998, dU)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	G = bc
	Q = bd
	D = l
	R = x
	H = be
	S = B
	T = bg
	goto h
cz:
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if dQ == 0 {
		goto cB
	}
	Z = dQ
cC:
	dS = dP
cD:
	k2 = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	bh = base.I32_rem_s(k2+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = bh
	k3 = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	if k3 == bh {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(Z+bh<<2))) = dS
	dT = Fn14949(m)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if dT != 0 {
		dS = dT
		goto cD
	}
	goto cA
cB:
	dR = Fn9514(m, 1, 72)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = dR
	Z = dR
	goto cC
cE:
	k4 = base.I32_rem_s(base.I32_extend8_s(bh+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = k4
	goto cF
aU:
	dW = Fn14949(m)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	if dW == 0 {
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, _consts[2]))
	if dX == 0 {
		goto cG
	}
	aa = dX
cH:
	dZ = dW
cI:
	lb = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	bi = base.I32_rem_s(lb+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(aa)+64)) = bi
	lc = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	if lc == bi {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(aa+bi<<2))) = dZ
	d0 = Fn14949(m)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if d0 != 0 {
		dZ = d0
		goto cI
	}
	goto f
cG:
	dY = Fn9514(m, 1, 72)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = dY
	aa = dY
	goto cH
cJ:
	ld = base.I32_rem_s(base.I32_extend8_s(bi+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = ld
	goto cK
m:
	*(*int32)(unsafe.Add(a, uint32(bX))) = 3
	goto f
cL:
	ej = 0
	Fn8924(m, ej, 2, 8762569, ej)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto f
cM:
	if eh != 16384 {
		goto ak
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l)+60))
	lK = Fn14598(m, w, B, lJ)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK == 1 {
		goto ak
	}
	Fn441(m)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto f
cN:
	if eh != 16384 {
		goto al
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l)+60))
	lD = Fn14598(m, w, B, lC)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD == 1 {
		goto al
	}
	Fn441(m)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto f
L:
	ly = *(*int32)(unsafe.Add(a, uint32(l)+60))
	lz = Fn14512(m, x, w, B, ly)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz != 0 {
		goto m
	}
	Fn441(m)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	goto f
p:
	eh = bW & 20480
	switch b0 {
	case 0:
		goto cN
	case 1:
		goto L
	case 2:
		goto cM
	default:
		goto cL
	}
cO:
	lx = *(*int32)(unsafe.Add(a, uint32(l)+56))
	b0 = lx
	goto p
aW:
	bj = d2
	d4 = P + 16
	goto aX
N:
	eg = d3 - 1
	if eg != 0 {
		P = d4
		d2 = bj
		d3 = eg
		goto aV
	}
	goto cO
aY:
	if d5 == 0 {
		goto N
	}
	d6 = Fn11641(m, P)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if d6 != 0 {
		C = d6
		goto M
	}
	goto f
aZ:
	d7 = 16
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = C + d7
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bj + d7
	ll = Fn14268(m, x, 9312218, l+48)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	d8 = ll
	goto a0
a1:
	Fn27978(m, C)
	a = m.M
	goto q
a2:
	ed = Fn9514(m, 1, 72)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = ed
	ab = ed
	goto a3
a5:
	lv = base.I32_rem_s(base.I32_extend8_s(bk+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(ab)+68)) = lv
	goto a6
al:
	lG = Fn14509(m, x, w)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 1 {
		goto m
	}
	Fn441(m)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto f
ak:
	ei = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if ei&4096 != 0 {
		goto cP
	}
	lQ = Fn14510(m, x, w)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ != 0 {
		goto m
	}
	Fn441(m)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto f
cP:
	lN = Fn14511(m, x, w, B, ei)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if lN != 0 {
		goto m
	}
	Fn441(m)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto f
av:
	Fn16460(m, H, 219)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, O, c, P, e, f, n, Q, s, t, R, S, g, o, h, u int32
	var v, T, U, w, x, y, V, z, W, X, A, B, Y, Z, aa, C int32
	var D, E, F, G, ab, p, H, ac, i, I, q, J, ad, K, ae, af int32
	var ag, ah, ai, aj, ak, j, al, am, an, k, r, L, ao, N, l, ap int32
	var aq, ar, as, at, au, b int32
	d = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = P | 8
	if 4294967293 < uint32(l1) {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(l1) < uint32(e) {
		goto g
	}
	f = l1 + 2
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(f) <= uint32(n) {
		goto i
	}
g:
	Fn1686(m, 8893361, l0, 2, 8773805, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = d
c:
	m.G0 = c + 16
	return b
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	t = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.B2i32(s == t)))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.B2i32(s != t)))))
	g = R<<8 | S
	o = g * 12
	if uint32(f^-1) < uint32(o) {
		goto e
	}
	if uint32(f) < uint32(e) {
		goto e
	}
	h = o + f
	if uint32(n) < uint32(h) {
		goto e
	}
	if g != 0 {
		goto j
	}
	D = 0
k:
	if l4 == 4 {
		goto a
	}
	if 4294967291 < uint32(h) {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(h) < uint32(E) {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(F) < uint32(h+4) {
		goto a
	}
	if l5 == 34665 {
		goto a
	}
	if l5 == 34853 {
		goto a
	}
	G = D + f
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ab != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	i = ac
m:
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(I^-1) < uint32(i) {
		goto h
	}
	q = i + I
	if uint32(q) < uint32(E) {
		goto h
	}
	if uint32(q) <= uint32(F) {
		goto n
	}
h:
	J = 0
	Fn1686(m, 8893361, l0, 2, 8480665, J)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		b = J
		goto c
	}
b:
	return 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[3])))
	w = l1 - 10
	x = g
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = y + 1
	if 1001 <= y {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 11 <= z {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	if X != 0 {
		b = d
		goto c
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = z + A
	B = w + 12
	Y = Fn1702(m, l0, B, l2, l3, l4, A, U)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = aa - 1
	if Y == 0 {
		b = d
		goto c
	}
	C = x - 1
	if C != 0 {
		w = B
		x = C
		goto o
	}
	D = g * 12
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n - e
	u = 2
	v = l1 + u
	*(*int32)(unsafe.Add(a, uint32(c))) = v - e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + o - e
	Fn1686(m, 8893361, l0, u, 9014680, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = d
	goto c
p:
	Fn1686(m, 8893361, l0, 2, 8932012, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = d
	goto c
q:
	Fn1686(m, 8893361, l0, 2, 8932175, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	b = d
	goto c
a:
	b = 1
	goto c
l:
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	H = 8
	i = int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(H)%32)) ^ base.I32_rotr(p, H)
	goto m
n:
	K = 0
	ae = Fn1701(m, l0, q, l2, l3, 4, K)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		b = K
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if aj == 0 {
		goto a
	}
	ak = m.G0
	j = ak - 16
	m.G0 = j
	al = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if al != 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if an == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if 4294901761 <= uint32(k-65536) {
		goto s
	}
t:
	L = 0
	Fn1686(m, L, l0, 2, 8480200, L)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
d:
	m.G0 = j + 16
	goto a
r:
	Fn1686(m, 8991326, l0, 2, 8532494, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto d
u:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(N^-1) < uint32(r) {
		goto f
	}
	l = r + N
	if uint32(l^-1) < uint32(k) {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(l) < uint32(ap) {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(l+k) <= uint32(aq) {
		goto v
	}
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8932236
	Fn1686(m, 0, l0, 2, 8580213, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto d
s:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if r != 0 {
		goto u
	}
	goto t
v:
	as = Fn9495(m, l, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = as
	Fn1700(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aI, iq, c, ir, br, aJ, is, it, iu, iv, iw, ix, iy, d, bs, aK int32
	var aq, iz, dK, iA, iB, iC, dL, iD, dM, iE, dN, dO, aL, iF, iG, dP int32
	var bt, aM, iH, bu, dQ, iI, f, dR, ar, iJ, dS, iK, iL, iM, dT, iN int32
	var dU, iO, dV, dW, aN, iP, iQ, dX, bv, aO, iR, bw, dY, iS, dZ, e int32
	var iT, bx, d0, iU, N, by, aP, iV, iW, d1, d2, d3, as, iX, d4, iY int32
	var iZ, i0, d5, i1, d6, i2, d7, d8, aQ, i3, i4, d9, bz, aR, i5, bA int32
	var i6, ea, i7, eb, bB, i8, bC, Y, ec, ed, bD, bE, i9, ja, jb, ee int32
	var jc, jd, je, at, ef, jf, bF, eg, jg, jh, ji, b, g, eh, ei, jj int32
	var jk, ej, au, jl, ek, jm, jn, jo, el, jp, em, jq, en, eo, aS, jr int32
	var js, ep, bG, aT, jt, bH, eq, ju, jv, jw, jx, jy, er, jz, bI, jA int32
	var bJ, A, Z, jB, jC, es, jD, jE, bK, et, jF, eu, jG, jH, bL, ev int32
	var ew, bM, ex, jI, bN, ey, ez, aU, bO, jJ, jK, aV, bP, jL, eA, jM int32
	var jN, bQ, eB, jO, O, i, bR, jP, bS, B, aa, jQ, jR, eC, jS, jT int32
	var bT, eD, jU, eE, jV, jW, bU, eF, eG, bV, eH, jX, bW, eI, eJ, aW int32
	var bX, jY, jZ, aX, bY, j0, eK, j1, j2, bZ, eL, j3, P, j, b0, j4 int32
	var b1, C, ab, j5, j6, eM, j7, j8, b2, eN, j9, eO, ka, kb, b3, eP int32
	var eQ, b4, eR, kc, b5, eS, eT, aY, b6, kd, ke, aZ, b7, kf, eU, kg int32
	var kh, b8, eV, ki, Q, k, eW, eX, b9, kj, ca, D, ac, kk, kl, eY int32
	var km, kn, cb, eZ, ko, e0, kp, kq, cc, e1, e2, cd, e3, kr, ce, e4 int32
	var e5, a0, cf, ks, kt, a1, cg, ku, e6, kv, kw, ch, e7, kx, R, l int32
	var ky, ci, kz, cj, E, ad, kA, kB, e8, kC, kD, ck, e9, kE, fa, kF int32
	var kG, cl, fb, fc, cm, fd, kH, cn, fe, ff, a2, co, kI, kJ, a3, cp int32
	var kK, fg, kL, kM, cq, fh, kN, S, n, fi, av, fj, kO, fk, kP, fl int32
	var kQ, kR, kS, fm, kT, kU, kV, kW, fn, kX, kY, kZ, fo, k0, aw, a4 int32
	var fp, k1, fq, k2, ae, k3, k4, a5, k5, fr, k6, fs, ft, k7, k8, k9 int32
	var x, ax, a6, la, fu, lb, fv, lc, ld, le, lf, fw, fx, cr, lg, lh int32
	var li, lj, lk, fy, ll, fz, af, fA, lm, fB, ln, fC, lo, lp, lq, lr int32
	var fD, fE, cs, ls, lt, fF, lu, lv, fG, ct, a7, a8, a9, cu, fH, lw int32
	var lx, fI, ay, ba, fJ, cv, ly, lz, lA, lB, cw, lC, T, lD, lE, fK int32
	var lF, lG, fL, az, fM, lH, lI, lJ, lK, fN, lL, lM, lN, lO, lP, fO int32
	var cx, lQ, lR, fP, lS, lT, lU, lV, F, lW, lX, fQ, lY, lZ, cy, fR int32
	var l7, fS, l8, cz, fT, fU, cA, fV, fW, fX, fY, l9, cB, fZ, f0, cC int32
	var f1, f2, f3, f4, ma, mb, cD, f5, mc, md, me, mf, mg, G, mh, mi int32
	var f6, mj, mk, cE, f7, ml, f8, mm, cF, f9, ga, cG, gb, gc, gd, ge int32
	var mn, cH, gf, gg, cI, gh, gi, gj, gk, mo, mp, cJ, gl, mq, gm, mr int32
	var ms, mt, mu, H, mv, mw, gn, mx, my, cK, gp, mz, gq, mA, cL, gr int32
	var gs, cM, gt, gu, gv, gw, mB, cN, gx, gy, cO, gz, gA, gB, gC, mC int32
	var mD, cP, gD, mE, gE, mF, mG, mH, mI, cQ, mJ, cR, I, ag, mK, mL int32
	var gF, mM, mN, cS, gG, mO, gH, mP, mQ, cT, gI, gJ, cU, gK, mR, cV int32
	var gL, gM, bb, cW, mS, mT, bc, cX, mU, gN, mV, mW, cY, gO, mX, U int32
	var o, mY, mZ, m0, m1, J, m2, m3, gP, m4, m5, cZ, gQ, m6, gR, m7 int32
	var c0, gS, gT, c1, gU, gV, gW, gX, m8, c2, gY, gZ, c3, g0, g1, g2 int32
	var g3, m9, na, c4, g4, nb, nc, nd, ne, nf, K, ng, nh, g5, ni, nj int32
	var c5, g6, nk, g7, nl, c6, g8, g9, c7, ha, hb, hc, hd, nm, c8, he int32
	var hf, c9, hg, hh, hi, hj, nn, no, da, hk, np, nq, nr, ns, nt, L int32
	var ah, nu, nv, hl, nw, nx, db, hm, ny, hn, nz, nA, dc, ho, hp, dd int32
	var hq, nB, de, hr, hs, bd, df, nC, nD, be, dg, nE, ht, nF, nG, dh int32
	var hu, nH, V, p, hv, nI, nJ, nK, hw, nL, nM, nN, hx, bf, r, hy int32
	var y, bg, nO, nP, di, hz, hA, hB, dj, ai, dk, aA, hC, dl, hD, hE int32
	var bh, bi, hF, hG, nQ, hH, hI, hJ, aj, nR, nS, ak, hK, nT, hL, hM int32
	var nU, nV, hN, hO, hP, nW, hQ, hR, hS, nX, nY, hT, aB, bj, nZ, n0 int32
	var hU, n1, hV, hW, hX, hY, n2, hZ, h0, n3, n4, h1, h2, n5, n6, n7 int32
	var h3, z, h4, n8, n9, oa, ob, oc, dm, dn, h5, od, do, h6, oe, dp int32
	var dq, dr, of, og, ds, oh, oi, oj, aC, ok, h7, ol, om, on, h8, oo int32
	var h9, op, ia, ib, bk, oq, or, ic, dt, bl, os, ot, ou, id, ov, ie int32
	var du, dv, ow, h int32
	var ox, q, bm, oy, oz, oA, oB, ig, oC, ih, oD int64
	var dw, dx, dy, dz, dA, oE, oF, oG, W, oH, oI, ii, bn, oJ, oK, X float32
	var oL, oM, ij, bo, dB, oN, oO, dC float32
	var dD, dE, dF, dG, dH, aD, oP, al, s, aE, oQ, am, t, oR, oS, ik float64
	var il, im, bp, oT, oU, aF, oV, an, u, oW, oX, in, io, ip, bq, oY float64
	var oZ, dI, aG, o0, ao, v, aH, o1, ap, w, dJ float64
	_, _, _, _, _ = i9, jh, jw, kV, ot
	aI = 0
	iq = m.G0
	c = iq - 368
	m.G0 = c
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ir != 0 {
		goto aH
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	d = ix
	bs = iw
	aK = iy
aI:
	if uint32(aK-14) <= 4294967282 {
		goto aJ
	}
	f = aK
aK:
	ox = int64(*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[5]))))
	q = ox * base.I64_extend_i32_u(bs)
	if 2147483648 <= uint64(q) {
		goto aL
	}
	dZ = l1 + 8
	e = base.I32_wrap_i64(q)
	if uint64(q) < 5 {
		b = dZ
		g = aI
		goto E
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if iT != 0 {
		goto aM
	}
	iU = *(*int32)(unsafe.Add(a, uint32(dZ)))
	N = iU
aN:
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(by^-1) < uint32(N) {
		goto D
	}
	aP = by + N
	if uint32(aP^-1) < uint32(e) {
		goto D
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aP) < uint32(iV) {
		goto D
	}
	if by == 0 {
		goto D
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e+aP) <= uint32(iW) {
		b = aP
		g = aI
		goto E
	}
D:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(d1) < uint32(e) {
		goto F
	}
	if uint32(d1-e) < uint32(N) {
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 8 < uint32(d2) {
		goto F
	}
	if int32(1)<<(uint(d2)%32)&388 != 0 {
		goto aO
	}
F:
	d3 = 0
	as = Fn1683(m, l6)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	d4 = 0
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if iY&4 != 0 {
		goto aP
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	i2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+(i2|d)<<2)))
	if d7 == -1 {
		bz = d4
		goto G
	}
	d8 = d7
aQ:
	aQ = d8 + d6
	i3 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if i3 != d {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if i4 != 0 {
		goto W
	}
	aR = aQ
X:
	if aR != 0 {
		goto aR
	}
	bA = d3
aS:
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c+36))) = i6
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c+32))) = N + e
	if bA != 0 {
		goto aT
	}
	ea = 8767397
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Fn1686(m, 8893361, l0, 2, 9243617, c+16)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	h = d3
c:
	m.G0 = c + 368
	return h
aH:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = 8
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	d = is | it<<(uint(aJ)%32)
	bs = int32(uint32((br^base.I32_rotr(br, int32(16)))&-16711936)>>(uint(aJ)%32)) ^ base.I32_rotr(br, aJ)
	aK = iu | iv<<(uint(aJ)%32)
	goto aI
aJ:
	aq = Fn1683(m, l6)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	dK = 0
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if iA&4 != 0 {
		goto aV
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	iE = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+(iE|d)<<2)))
	if dN == -1 {
		bt = dK
		goto H
	}
	dO = dN
aW:
	aL = dO + dM
	iF = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if iF != d {
		goto Y
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if iG != 0 {
		goto Y
	}
	aM = aL
Z:
	if aM != 0 {
		goto aX
	}
	bu = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = d
	if bu != 0 {
		goto aZ
	}
	dQ = 8767397
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = dQ
	Fn1686(m, 8893361, l0, 2, 9103432, c+256)
	a = m.M
	iI = m.ExcPending
	if iI == 0 {
		f = 1
		goto aK
	}
a:
	return 0
H:
	aM = bt
	goto Z
aV:
	iB = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if uint32(d) < uint32(iB) {
		goto a1
	}
a2:
	aM = 0
	goto Z
a1:
	iC = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	dL = iC + d<<4
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+8)))
	if iD != 0 {
		bt = dL
		goto H
	}
	goto a2
a3:
	bt = dK
	goto H
Y:
	dP = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if dP != -1 {
		dO = dP
		goto aW
	}
	goto a3
aX:
	iH = *(*int32)(unsafe.Add(a, uint32(aM)))
	bu = iH
	goto aY
aZ:
	dQ = bu
	goto a0
aL:
	dR = 0
	ar = Fn1683(m, l6)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	dS = 0
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if iK&4 != 0 {
		goto a4
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	iO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+(iO|d)<<2)))
	if dV == -1 {
		bv = dS
		goto I
	}
	dW = dV
a5:
	aN = dW + dU
	iP = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if iP != d {
		goto aa
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if iQ != 0 {
		goto aa
	}
	aO = aN
ab:
	if aO != 0 {
		goto a6
	}
	bw = dR
a7:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if bw != 0 {
		goto a8
	}
	dY = 8767397
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dY
	Fn1686(m, 8893361, l0, 2, 8455936, c)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	h = dR
	goto c
I:
	aO = bv
	goto ab
a4:
	iL = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if uint32(d) < uint32(iL) {
		goto ba
	}
bb:
	aO = 0
	goto ab
ba:
	iM = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	dT = iM + d<<4
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+8)))
	if iN != 0 {
		bv = dT
		goto I
	}
	goto bb
bc:
	bv = dS
	goto I
aa:
	dX = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if dX != -1 {
		dW = dX
		goto a5
	}
	goto bc
a6:
	iR = *(*int32)(unsafe.Add(a, uint32(aO)))
	bw = iR
	goto a7
a8:
	dY = bw
	goto a9
J:
	Fn9438(m, g)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	h = dv
	goto c
ac:
	du = 0
	if g == du {
		h = du
		goto c
	}
	dv = du
	goto J
b:
	aC = Fn1683(m, l6)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	h7 = 0
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+8)))
	if ol&4 != 0 {
		goto bd
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	op = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+(op|d)<<2)))
	if ia == -1 {
		dt = h7
		goto K
	}
	ib = ia
be:
	bk = ib + h9
	oq = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	if oq != d {
		goto ad
	}
	or = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if or != 0 {
		goto ad
	}
	bl = bk
ae:
	if bl != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	ot = Fn9111(m, c+304, 64, 9014535, c - -64)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	id = c + 304
bg:
	Fn1689(m, l0, l4, id, d, f, bs, b, e)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ie = 1
	if g == 0 {
		h = ie
		goto c
	}
	dv = ie
	goto J
bh:
	if l4&11 != 3 {
		goto b
	}
	if uint32(d) <= 37499 {
		goto bi
	}
	if uint32(d) <= 40961 {
		goto bj
	}
	switch d - 40962 {
	case 0:
		goto bk
	case 1, 2:
		goto b
	case 3:
		goto L
	default:
	}
	switch d - 41486 {
	case 0:
		goto bl
	default:
		goto b
	case 2:
		goto bm
	}
bn:
	switch d - 256 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22:
		goto b
	case 17:
		goto ah
	case 23:
		goto bo
	default:
	}
	switch d - 513 {
	case 0:
		goto ah
	case 1:
		goto bp
	default:
	}
	switch d - 40962 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		goto b
	}
ai:
	if Y != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8932287
	er = 0
	Fn1686(m, er, l0, 2, 8580213, c+224)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	h = er
	goto c
bs:
	jv = *(*int32)(unsafe.Add(a, uint32(l0)))
	jw = Fn9248(m, jv, ed, 0)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto ai
E:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	ei = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = eh | ei
	if l4 != ei {
		goto bh
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if jj != 0 {
		goto b
	}
	if q != 0 {
		goto bn
	}
	if g != 0 {
		goto bt
	}
bu:
	ej = 0
	au = Fn1683(m, l6)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	ek = 0
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if jm&4 != 0 {
		goto bv
	}
	em = *(*int32)(unsafe.Add(a, uint32(au)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	en = *(*int32)(unsafe.Add(a, uint32(em+(jq|d)<<2)))
	if en == -1 {
		bG = ek
		goto M
	}
	eo = en
bw:
	aS = eo + em
	jr = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if jr != d {
		goto aj
	}
	js = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if js != 0 {
		goto aj
	}
	aT = aS
ak:
	if aT != 0 {
		goto bx
	}
	bH = ej
by:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	if bH != 0 {
		goto bz
	}
	eq = 8767397
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eq
	Fn1686(m, 8893361, l0, 2, 8391525, c+48)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	h = ej
	goto c
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d0 = 8
	N = int32(uint32((bx^base.I32_rotr(bx, int32(16)))&-16711936)>>(uint(d0)%32)) ^ base.I32_rotr(bx, d0)
	goto aN
aO:
	if 33 <= uint64(q) {
		goto bB
	}
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = bm
	bC = c + 272
	Y = aI
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+104))
	bD = 0
	bE = l3 + N
	i9 = Fn9248(m, ec, bE, bD)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = *(*int32)(unsafe.Add(a, uint32(jb)+104))
	if bE != ee {
		goto bD
	}
	je = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = bD
bE:
	ef = Fn9235(m, je, at+bC, e-at)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	switch ef + 1 {
	case 0:
		goto bs
	case 1:
		eg = at
		goto bF
	default:
	}
	bF = at + ef
	if uint32(bF) < uint32(e) {
		at = bF
		goto bE
	}
	eg = bF
bF:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)))
	jh = Fn9248(m, jg, ed, 0)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if eg != e {
		goto ai
	}
	b = bC
	g = Y
	goto E
G:
	aR = bz
	goto X
aP:
	iZ = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if uint32(d) < uint32(iZ) {
		goto bG
	}
bH:
	aR = 0
	goto X
bG:
	i0 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	d5 = i0 + d<<4
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+8)))
	if i1 != 0 {
		bz = d5
		goto G
	}
	goto bH
bI:
	bz = d4
	goto G
W:
	d9 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if d9 != -1 {
		d8 = d9
		goto aQ
	}
	goto bI
aR:
	i5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	bA = i5
	goto aS
aT:
	ea = bA
	goto aU
bB:
	eb = 0
	bB = Fn9499(m, e, 1, eb)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if bB != 0 {
		bC = bB
		Y = bB
		goto bC
	}
	h = eb
	goto c
bD:
	if Y != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ee
	Fn1686(m, 0, l0, 2, 9012272, c+240)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	h = bD
	goto c
bJ:
	Fn9438(m, Y)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto bK
bt:
	Fn9438(m, g)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto bu
M:
	aT = bG
	goto ak
bv:
	jn = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if uint32(d) < uint32(jn) {
		goto bL
	}
bM:
	aT = 0
	goto ak
bL:
	jo = *(*int32)(unsafe.Add(a, uint32(au)+16))
	el = jo + d<<4
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(el)+8)))
	if jp != 0 {
		bG = el
		goto M
	}
	goto bM
bN:
	bG = ek
	goto M
aj:
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if ep != -1 {
		eo = ep
		goto bw
	}
	goto bN
bx:
	jt = *(*int32)(unsafe.Add(a, uint32(aT)))
	bH = jt
	goto by
bz:
	eq = bH
	goto bA
bq:
	Fn9438(m, Y)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	goto br
bp:
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if ky != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 2
	ci = f - 6
	if 4 < uint32(ci) {
		cj = f
		goto al
	}
	if int32(base.Ui32(int32(29))>>(uint(ci)%32))&1 == 0 {
		cj = f
		goto al
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[6]))))
	cj = kz
al:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ad = 0
	switch cj - 1 {
	case 0:
		goto bO
	default:
		S = ad
	case 2:
		goto bP
	case 3:
		goto bQ
	case 4:
		goto bR
	case 5:
		goto bS
	case 7:
		goto bT
	case 8:
		goto bU
	case 9:
		goto bV
	case 10:
		goto bW
	case 11:
		goto bX
	}
q:
	n = S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = n
	goto b
bo:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 2 <= uint32(eW-7) {
		goto bY
	}
	eX = eW
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = eX
	b9 = f - 6
	if 4 < uint32(b9) {
		ca = f
		goto am
	}
	if int32(base.Ui32(int32(29))>>(uint(b9)%32))&1 == 0 {
		ca = f
		goto am
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[6]))))
	ca = kj
am:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ac = 0
	switch ca - 1 {
	case 0:
		goto b0
	default:
		R = ac
	case 2:
		goto b1
	case 3:
		goto b2
	case 4:
		goto b3
	case 5:
		goto b4
	case 7:
		goto b5
	case 8:
		goto b6
	case 9:
		goto b7
	case 10:
		goto b8
	case 11:
		goto b9
	}
r:
	l = R
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = l
	goto b
ah:
	b0 = f - 6
	if 4 < uint32(b0) {
		b1 = f
		goto an
	}
	if int32(base.Ui32(int32(29))>>(uint(b0)%32))&1 == 0 {
		b1 = f
		goto an
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[6]))))
	b1 = j4
an:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ab = 0
	switch b1 - 1 {
	case 0:
		goto ca
	default:
		Q = ab
	case 2:
		goto cb
	case 3:
		goto cc
	case 4:
		goto cd
	case 5:
		goto ce
	case 7:
		goto cf
	case 8:
		goto cg
	case 9:
		goto ch
	case 10:
		goto ci
	case 11:
		goto cj
	}
s:
	k = Q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = k
	goto b
ag:
	bR = f - 6
	if 4 < uint32(bR) {
		bS = f
		goto ao
	}
	if int32(base.Ui32(int32(29))>>(uint(bR)%32))&1 == 0 {
		bS = f
		goto ao
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[6]))))
	bS = jP
ao:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aa = 0
	switch bS - 1 {
	case 0:
		goto ck
	default:
		P = aa
	case 2:
		goto cl
	case 3:
		goto cm
	case 4:
		goto cn
	case 5:
		goto co
	case 7:
		goto cp
	case 8:
		goto cq
	case 9:
		goto cr
	case 10:
		goto cs
	case 11:
		goto ct
	}
t:
	j = P
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = j
	goto b
af:
	bI = f - 6
	if 4 < uint32(bI) {
		bJ = f
		goto ap
	}
	if int32(base.Ui32(int32(29))>>(uint(bI)%32))&1 == 0 {
		bJ = f
		goto ap
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[6]))))
	bJ = jA
ap:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Z = 0
	switch bJ - 1 {
	case 0:
		goto cu
	default:
		O = Z
	case 2:
		goto cv
	case 3:
		goto cw
	case 4:
		goto cx
	case 5:
		goto cy
	case 7:
		goto cz
	case 8:
		goto cA
	case 9:
		goto cB
	case 10:
		goto cC
	case 11:
		goto cD
	}
u:
	i = O
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	goto b
cD:
	dD = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(dD, float64(0)) == 0 {
		O = Z
		goto u
	}
	if base.F64_gt(dD, float64(4.294967295e+09)) != 0 {
		goto cE
	}
	O = base.I32_trunc_sat_f64_u(dD)
	goto u
cC:
	dw = *(*float32)(unsafe.Add(a, uint32(b)))
	if base.F32_ge(dw, float32(0)) == 0 {
		O = Z
		goto u
	}
	if base.F32_gt(dw, float32(4.2949673e+09)) != 0 {
		goto cF
	}
	i = base.I32_trunc_sat_f32_u(dw)
	goto h
cA:
	if A != 0 {
		goto cG
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)))
	i = jO
	goto h
cz:
	eA = 0
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(A != eA)))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(A == eA)))))
	i = jM | jN<<8
	goto h
cB:
	if A != 0 {
		goto cH
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = jJ
	bP = jK
cI:
	if aV == 0 {
		O = Z
		goto u
	}
	if bP != -2147483648 {
		goto aq
	}
	if aV != -1 {
		goto aq
	}
	i = 2147483647
	goto h
cx:
	if A == 0 {
		goto cJ
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = 8
	ew = int32(uint32((bL^base.I32_rotr(bL, int32(16)))&-16711936)>>(uint(ev)%32)) ^ base.I32_rotr(bL, ev)
	if ew == 0 {
		O = Z
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	ex = 8
	jI = base.I32_div_u_s(int32(uint32((bM^base.I32_rotr(bM, int32(16)))&-16711936)>>(uint(ex)%32))^base.I32_rotr(bM, ex), ew)
	i = jI
	goto h
cw:
	if A != 0 {
		goto cK
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)))
	i = jF
	goto h
cv:
	es = 0
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(A != es)))))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(A == es)))))
	i = jD | jE<<8
	goto h
cu:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i = jC
	goto h
cy:
	jB = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	i = jB
	goto h
cK:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	et = 8
	i = int32(uint32((bK^base.I32_rotr(bK, int32(16)))&-16711936)>>(uint(et)%32)) ^ base.I32_rotr(bK, et)
	goto h
cJ:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eu == 0 {
		O = Z
		goto u
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)))
	jH = base.I32_div_u_s(jG, eu)
	i = jH
	goto h
cH:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = 16
	ez = -16711936
	aU = 8
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = int32(uint32((bN^base.I32_rotr(bN, ey))&ez)>>(uint(aU)%32)) ^ base.I32_rotr(bN, aU)
	bP = int32(uint32((bO^base.I32_rotr(bO, ey))&ez)>>(uint(aU)%32)) ^ base.I32_rotr(bO, aU)
	goto cI
aq:
	jL = base.I32_div_s(bP, aV)
	i = jL
	goto h
cG:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	eB = 8
	i = int32(uint32((bQ^base.I32_rotr(bQ, int32(16)))&-16711936)>>(uint(eB)%32)) ^ base.I32_rotr(bQ, eB)
	goto h
cF:
	i = -1
	goto h
cE:
	i = -1
	goto h
ct:
	dE = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(dE, float64(0)) == 0 {
		P = aa
		goto t
	}
	if base.F64_gt(dE, float64(4.294967295e+09)) != 0 {
		goto cL
	}
	P = base.I32_trunc_sat_f64_u(dE)
	goto t
cs:
	dx = *(*float32)(unsafe.Add(a, uint32(b)))
	if base.F32_ge(dx, float32(0)) == 0 {
		P = aa
		goto t
	}
	if base.F32_gt(dx, float32(4.2949673e+09)) != 0 {
		goto cM
	}
	j = base.I32_trunc_sat_f32_u(dx)
	goto g
cq:
	if B != 0 {
		goto cN
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b)))
	j = j3
	goto g
cp:
	eK = 0
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(B != eK)))))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(B == eK)))))
	j = j1 | j2<<8
	goto g
cr:
	if B != 0 {
		goto cO
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = jY
	bY = jZ
cP:
	if aX == 0 {
		P = aa
		goto t
	}
	if bY != -2147483648 {
		goto ar
	}
	if aX != -1 {
		goto ar
	}
	j = 2147483647
	goto g
cn:
	if B == 0 {
		goto cQ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = 8
	eG = int32(uint32((bU^base.I32_rotr(bU, int32(16)))&-16711936)>>(uint(eF)%32)) ^ base.I32_rotr(bU, eF)
	if eG == 0 {
		P = aa
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)))
	eH = 8
	jX = base.I32_div_u_s(int32(uint32((bV^base.I32_rotr(bV, int32(16)))&-16711936)>>(uint(eH)%32))^base.I32_rotr(bV, eH), eG)
	j = jX
	goto g
cm:
	if B != 0 {
		goto cR
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)))
	j = jU
	goto g
cl:
	eC = 0
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(B != eC)))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(B == eC)))))
	j = jS | jT<<8
	goto g
ck:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = jR
	goto g
co:
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = jQ
	goto g
cR:
	bT = *(*int32)(unsafe.Add(a, uint32(b)))
	eD = 8
	j = int32(uint32((bT^base.I32_rotr(bT, int32(16)))&-16711936)>>(uint(eD)%32)) ^ base.I32_rotr(bT, eD)
	goto g
cQ:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eE == 0 {
		P = aa
		goto t
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)))
	jW = base.I32_div_u_s(jV, eE)
	j = jW
	goto g
cO:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eI = 16
	eJ = -16711936
	aW = 8
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = int32(uint32((bW^base.I32_rotr(bW, eI))&eJ)>>(uint(aW)%32)) ^ base.I32_rotr(bW, aW)
	bY = int32(uint32((bX^base.I32_rotr(bX, eI))&eJ)>>(uint(aW)%32)) ^ base.I32_rotr(bX, aW)
	goto cP
ar:
	j0 = base.I32_div_s(bY, aX)
	j = j0
	goto g
cN:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	eL = 8
	j = int32(uint32((bZ^base.I32_rotr(bZ, int32(16)))&-16711936)>>(uint(eL)%32)) ^ base.I32_rotr(bZ, eL)
	goto g
cM:
	j = -1
	goto g
cL:
	j = -1
	goto g
cj:
	dF = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(dF, float64(0)) == 0 {
		Q = ab
		goto s
	}
	if base.F64_gt(dF, float64(4.294967295e+09)) != 0 {
		goto cS
	}
	Q = base.I32_trunc_sat_f64_u(dF)
	goto s
ci:
	dy = *(*float32)(unsafe.Add(a, uint32(b)))
	if base.F32_ge(dy, float32(0)) == 0 {
		Q = ab
		goto s
	}
	if base.F32_gt(dy, float32(4.2949673e+09)) != 0 {
		goto cT
	}
	k = base.I32_trunc_sat_f32_u(dy)
	goto f
cg:
	if C != 0 {
		goto cU
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ki
	goto f
cf:
	eU = 0
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(C != eU)))))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(C == eU)))))
	k = kg | kh<<8
	goto f
ch:
	if C != 0 {
		goto cV
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = kd
	b7 = ke
cW:
	if aZ == 0 {
		Q = ab
		goto s
	}
	if b7 != -2147483648 {
		goto as
	}
	if aZ != -1 {
		goto as
	}
	k = 2147483647
	goto f
cd:
	if C == 0 {
		goto cX
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eP = 8
	eQ = int32(uint32((b3^base.I32_rotr(b3, int32(16)))&-16711936)>>(uint(eP)%32)) ^ base.I32_rotr(b3, eP)
	if eQ == 0 {
		Q = ab
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	eR = 8
	kc = base.I32_div_u_s(int32(uint32((b4^base.I32_rotr(b4, int32(16)))&-16711936)>>(uint(eR)%32))^base.I32_rotr(b4, eR), eQ)
	k = kc
	goto f
cc:
	if C != 0 {
		goto cY
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)))
	k = j9
	goto f
cb:
	eM = 0
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(C != eM)))))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(C == eM)))))
	k = j7 | j8<<8
	goto f
ca:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = j6
	goto f
ce:
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j5
	goto f
cY:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = 8
	k = int32(uint32((b2^base.I32_rotr(b2, int32(16)))&-16711936)>>(uint(eN)%32)) ^ base.I32_rotr(b2, eN)
	goto f
cX:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eO == 0 {
		Q = ab
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)))
	kb = base.I32_div_u_s(ka, eO)
	k = kb
	goto f
cV:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eS = 16
	eT = -16711936
	aY = 8
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = int32(uint32((b5^base.I32_rotr(b5, eS))&eT)>>(uint(aY)%32)) ^ base.I32_rotr(b5, aY)
	b7 = int32(uint32((b6^base.I32_rotr(b6, eS))&eT)>>(uint(aY)%32)) ^ base.I32_rotr(b6, aY)
	goto cW
as:
	kf = base.I32_div_s(b7, aZ)
	k = kf
	goto f
cU:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	eV = 8
	k = int32(uint32((b8^base.I32_rotr(b8, int32(16)))&-16711936)>>(uint(eV)%32)) ^ base.I32_rotr(b8, eV)
	goto f
cT:
	k = -1
	goto f
cS:
	k = -1
	goto f
bY:
	eX = 8
	goto bZ
b9:
	dG = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(dG, float64(0)) == 0 {
		R = ac
		goto r
	}
	if base.F64_gt(dG, float64(4.294967295e+09)) != 0 {
		goto cZ
	}
	R = base.I32_trunc_sat_f64_u(dG)
	goto r
b8:
	dz = *(*float32)(unsafe.Add(a, uint32(b)))
	if base.F32_ge(dz, float32(0)) == 0 {
		R = ac
		goto r
	}
	if base.F32_gt(dz, float32(4.2949673e+09)) != 0 {
		goto c0
	}
	l = base.I32_trunc_sat_f32_u(dz)
	goto e
b6:
	if D != 0 {
		goto c1
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)))
	l = kx
	goto e
b5:
	e6 = 0
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(D != e6)))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(D == e6)))))
	l = kv | kw<<8
	goto e
b7:
	if D != 0 {
		goto c2
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = ks
	cg = kt
c3:
	if a1 == 0 {
		R = ac
		goto r
	}
	if cg != -2147483648 {
		goto at
	}
	if a1 != -1 {
		goto at
	}
	l = 2147483647
	goto e
b3:
	if D == 0 {
		goto c4
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = 8
	e2 = int32(uint32((cc^base.I32_rotr(cc, int32(16)))&-16711936)>>(uint(e1)%32)) ^ base.I32_rotr(cc, e1)
	if e2 == 0 {
		R = ac
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	e3 = 8
	kr = base.I32_div_u_s(int32(uint32((cd^base.I32_rotr(cd, int32(16)))&-16711936)>>(uint(e3)%32))^base.I32_rotr(cd, e3), e2)
	l = kr
	goto e
b2:
	if D != 0 {
		goto c5
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)))
	l = ko
	goto e
b1:
	eY = 0
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(D != eY)))))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(D == eY)))))
	l = km | kn<<8
	goto e
b0:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = kl
	goto e
b4:
	kk = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	l = kk
	goto e
c5:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	eZ = 8
	l = int32(uint32((cb^base.I32_rotr(cb, int32(16)))&-16711936)>>(uint(eZ)%32)) ^ base.I32_rotr(cb, eZ)
	goto e
c4:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e0 == 0 {
		R = ac
		goto r
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)))
	kq = base.I32_div_u_s(kp, e0)
	l = kq
	goto e
c2:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e4 = 16
	e5 = -16711936
	a0 = 8
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = int32(uint32((ce^base.I32_rotr(ce, e4))&e5)>>(uint(a0)%32)) ^ base.I32_rotr(ce, a0)
	cg = int32(uint32((cf^base.I32_rotr(cf, e4))&e5)>>(uint(a0)%32)) ^ base.I32_rotr(cf, a0)
	goto c3
at:
	ku = base.I32_div_s(cg, a1)
	l = ku
	goto e
c1:
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	e7 = 8
	l = int32(uint32((ch^base.I32_rotr(ch, int32(16)))&-16711936)>>(uint(e7)%32)) ^ base.I32_rotr(ch, e7)
	goto e
c0:
	l = -1
	goto e
cZ:
	l = -1
	goto e
bX:
	dH = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(dH, float64(0)) == 0 {
		S = ad
		goto q
	}
	if base.F64_gt(dH, float64(4.294967295e+09)) != 0 {
		goto c6
	}
	S = base.I32_trunc_sat_f64_u(dH)
	goto q
bW:
	dA = *(*float32)(unsafe.Add(a, uint32(b)))
	if base.F32_ge(dA, float32(0)) == 0 {
		S = ad
		goto q
	}
	if base.F32_gt(dA, float32(4.2949673e+09)) != 0 {
		goto c7
	}
	n = base.I32_trunc_sat_f32_u(dA)
	goto d
bU:
	if E != 0 {
		goto c8
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)))
	n = kN
	goto d
bT:
	fg = 0
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(E != fg)))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(E == fg)))))
	n = kL | kM<<8
	goto d
bV:
	if E != 0 {
		goto c9
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = kI
	cp = kJ
da:
	if a3 == 0 {
		S = ad
		goto q
	}
	if cp != -2147483648 {
		goto au
	}
	if a3 != -1 {
		goto au
	}
	n = 2147483647
	goto d
bR:
	if E == 0 {
		goto db
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fb = 8
	fc = int32(uint32((cl^base.I32_rotr(cl, int32(16)))&-16711936)>>(uint(fb)%32)) ^ base.I32_rotr(cl, fb)
	if fc == 0 {
		S = ad
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	fd = 8
	kH = base.I32_div_u_s(int32(uint32((cm^base.I32_rotr(cm, int32(16)))&-16711936)>>(uint(fd)%32))^base.I32_rotr(cm, fd), fc)
	n = kH
	goto d
bQ:
	if E != 0 {
		goto dc
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)))
	n = kE
	goto d
bP:
	e8 = 0
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(E != e8)))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(E == e8)))))
	n = kC | kD<<8
	goto d
bO:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = kB
	goto d
bS:
	kA = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	n = kA
	goto d
dc:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	e9 = 8
	n = int32(uint32((ck^base.I32_rotr(ck, int32(16)))&-16711936)>>(uint(e9)%32)) ^ base.I32_rotr(ck, e9)
	goto d
db:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fa == 0 {
		S = ad
		goto q
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)))
	kG = base.I32_div_u_s(kF, fa)
	n = kG
	goto d
c9:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = 16
	ff = -16711936
	a2 = 8
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = int32(uint32((cn^base.I32_rotr(cn, fe))&ff)>>(uint(a2)%32)) ^ base.I32_rotr(cn, a2)
	cp = int32(uint32((co^base.I32_rotr(co, fe))&ff)>>(uint(a2)%32)) ^ base.I32_rotr(co, a2)
	goto da
au:
	kK = base.I32_div_s(cp, a3)
	n = kK
	goto d
c8:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	fh = 8
	n = int32(uint32((cq^base.I32_rotr(cq, int32(16)))&-16711936)>>(uint(fh)%32)) ^ base.I32_rotr(cq, fh)
	goto d
c7:
	n = -1
	goto d
c6:
	n = -1
	goto d
L:
	if l5 == 0 {
		goto b
	}
	if q == 0 {
		goto dd
	}
	if d == 34665 {
		goto de
	}
	if d != 40965 {
		goto df
	}
	dm = 1028
	dn = 10
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = eh | dm
	h5 = dn
dg:
	od = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if od != 0 {
		goto dh
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)))
	dp = oe
di:
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(dq^-1) < uint32(dp) {
		goto N
	}
	dr = dp + dq
	of = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(dr) < uint32(of) {
		goto N
	}
	if dq == 0 {
		goto N
	}
	og = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(dr) <= uint32(og) {
		goto dj
	}
N:
	ds = 0
	Fn1686(m, 8893361, l0, 2, 8599118, ds)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	if g != 0 {
		dv = ds
		goto J
	}
	h = ds
	goto c
dk:
	if d != 330 {
		goto b
	}
	if f != 13 {
		goto b
	}
	h4 = 0
	Fn1686(m, h4, l0, 8, 9121370, h4)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	goto b
dl:
	hx = 0
	bf = m.G0
	r = bf + -64
	m.G0 = r
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if hy == hx {
		goto O
	}
	y = hx
	bg = aI
dm:
	nO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	nP = Fn27948(m, nO, hy)
	a = m.M
	if nP == 0 {
		goto dn
	}
do:
	hI = 1
	hJ = y + 28
	if hJ != 588 {
		y = hJ
		bg = bg + hI
		goto dm
	}
	z = hI
p:
	m.G0 = r - -64
	if z != 0 {
		goto b
	}
	goto ac
dp:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if hw != 0 {
		goto dq
	}
dr:
	nM = Fn9495(m, b, e)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = nM
	goto b
ds:
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if hv != 0 {
		goto dt
	}
du:
	nJ = Fn9495(m, b, e)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = nJ
	goto b
bm:
	if q == 0 {
		goto dv
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ah = 0
	switch f - 1 {
	case 0:
		goto dw
	default:
		V = ah
	case 2:
		goto dx
	case 3:
		goto dy
	case 4:
		goto dz
	case 5:
		goto dA
	case 7:
		goto dB
	case 8:
		goto dC
	case 9:
		goto dD
	case 10:
		goto dE
	case 11:
		goto dF
	}
v:
	p = V
i:
	switch p - 1 {
	case 0:
		goto dG
	case 1:
		goto dH
	case 2:
		goto dI
	case 3:
		goto dJ
	case 4:
		goto dK
	default:
		goto b
	}
dL:
	if q == 0 {
		goto dM
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aH = float64(0)
	switch f - 1 {
	case 0:
		goto dN
	default:
		ap = aH
	case 2:
		goto dO
	case 3:
		goto dP
	case 4:
		goto dQ
	case 5:
		goto dR
	case 7:
		goto dS
	case 8:
		goto dT
	case 9:
		goto dU
	case 10:
		goto dV
	case 11:
		goto dW
	}
y:
	w = ap
k:
	*(*float32)(unsafe.Add(a, uint32(l0)+88)) = base.F32_demote_f64(w)
	goto b
bl:
	if q == 0 {
		goto dX
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aG = float64(0)
	switch f - 1 {
	case 0:
		goto dY
	default:
		ao = aG
	case 2:
		goto dZ
	case 3:
		goto d0
	case 4:
		goto d1
	case 5:
		goto d2
	case 7:
		goto d3
	case 8:
		goto d4
	case 9:
		goto d5
	case 10:
		goto d6
	case 11:
		goto d7
	}
z:
	v = ao
l:
	*(*float64)(unsafe.Add(a, uint32(l0)+72)) = v
	goto b
bk:
	if q == 0 {
		goto d8
	}
	cQ = f - 6
	if 4 < uint32(cQ) {
		cR = f
		goto aw
	}
	if int32(base.Ui32(int32(29))>>(uint(cQ)%32))&1 == 0 {
		cR = f
		goto aw
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[6]))))
	cR = mJ
aw:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ag = 0
	switch cR - 1 {
	case 0:
		goto d9
	default:
		U = ag
	case 2:
		goto ea
	case 3:
		goto eb
	case 4:
		goto ec
	case 5:
		goto ed
	case 7:
		goto ee
	case 8:
		goto ef
	case 9:
		goto eg
	case 10:
		goto eh
	case 11:
		goto ei
	}
w:
	o = U
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = o
	goto b
ej:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = -1082130432
	goto b
ek:
	oJ = *(*float32)(unsafe.Add(a, uint32(l0)+48))
	if base.F32_ne(oJ, float32(0)) != 0 {
		goto b
	}
	if q == 0 {
		goto el
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aF = float64(0)
	switch f - 1 {
	case 0:
		goto em
	default:
		an = aF
	case 2:
		goto en
	case 3:
		goto eo
	case 4:
		goto ep
	case 5:
		goto eq
	case 7:
		goto er
	case 8:
		goto es
	case 9:
		goto et
	case 10:
		goto eu
	case 11:
		goto ev
	}
A:
	u = an
m:
	X = base.F32_demote_f64(base.F64_mul(u, float64(-0.6931471824645996)))
	gE = int32(uint32(base.I32_reinterpret_f32(X))>>20) & 2047
	if uint32(gE) < 1067 {
		goto ax
	}
	if base.F32_eq(X, math.Float32frombits(uint32(0xff800000))) != 0 {
		ij = float32(0)
		goto ay
	}
	if 2040 <= uint32(gE) {
		goto ew
	}
	if base.F32_gt(X, float32(88.72283)) != 0 {
		goto ex
	}
	if base.F32_lt(X, float32(-103.97208)) == 0 {
		goto ax
	}
	oM = Fn27837(m, float32(2.524355e-29))
	a = m.M
	bo = oM
P:
	*(*float32)(unsafe.Add(a, uint32(l0)+48)) = bo
	goto b
ey:
	oF = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	if base.F32_ne(oF, float32(0)) != 0 {
		goto b
	}
	if q == 0 {
		goto ez
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aE = float64(0)
	switch f - 1 {
	case 0:
		goto eA
	default:
		am = aE
	case 2:
		goto eB
	case 3:
		goto eC
	case 4:
		goto eD
	case 5:
		goto eE
	case 7:
		goto eF
	case 8:
		goto eG
	case 9:
		goto eH
	case 10:
		goto eI
	case 11:
		goto eJ
	}
B:
	t = am
n:
	W = base.F32_demote_f64(base.F64_mul(base.F64_mul(t, float64(0.6931471824645996)), float64(0.5)))
	gm = int32(uint32(base.I32_reinterpret_f32(W))>>20) & 2047
	if uint32(gm) < 1067 {
		goto az
	}
	if base.F32_eq(W, math.Float32frombits(uint32(0xff800000))) != 0 {
		ii = float32(0)
		goto aA
	}
	if 2040 <= uint32(gm) {
		goto eK
	}
	if base.F32_gt(W, float32(88.72283)) != 0 {
		goto eL
	}
	if base.F32_lt(W, float32(-103.97208)) == 0 {
		goto az
	}
	oI = Fn27837(m, float32(2.524355e-29))
	a = m.M
	bn = oI
Q:
	*(*float32)(unsafe.Add(a, uint32(l0)+44)) = bn
	goto b
eM:
	if q == 0 {
		goto eN
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aD = float64(0)
	switch f - 1 {
	case 0:
		goto eO
	default:
		al = aD
	case 2:
		goto eP
	case 3:
		goto eQ
	case 4:
		goto eR
	case 5:
		goto eS
	case 7:
		goto eT
	case 8:
		goto eU
	case 9:
		goto eV
	case 10:
		goto eW
	case 11:
		goto eX
	}
C:
	s = al
o:
	*(*float32)(unsafe.Add(a, uint32(l0)+44)) = base.F32_demote_f64(s)
	goto b
eY:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	fK = Fn9490(m, lD, lE+1, 12, 0)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fK
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = lG | 4096
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fL + 1
	az = fK + fL*12
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	fM = az + 4
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	lI = Fn11525(m, lH)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if lK != 0 {
		goto eZ
	}
	fN = 116
e0:
	lL = *(*int32)(unsafe.Add(a, uint32(l0+fN)))
	lM = Fn11525(m, lL)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = Fn11529(m, az, fM, b, e, lI, lM)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO != -1 {
		goto b
	}
	if q != 0 {
		goto e1
	}
	fP = 0
e2:
	*(*int32)(unsafe.Add(a, uint32(fM))) = fP
	goto b
e3:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if fo != 0 {
		goto e4
	}
e5:
	aw = l0 + 96
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	a4 = l0 + 104
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if fp != 0 {
		goto e6
	}
e7:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fq
	k2 = m.G0
	ae = k2 - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(a4))) = fq
	if 8 <= uint32(e) {
		goto e8
	}
	ct = b
	a7 = e
e9:
	if uint32(a7) < 2 {
		ay = ct
		ba = a7
		goto aB
	}
	a8 = ct
	a9 = a7
fa:
	cu = a9 - 1
fb:
	fH = a8 + cu
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if lw != 32 {
		ay = a8
		ba = a9
		goto aB
	}
	lx = 0
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(lx)
	fI = cu - 1
	if fI != 0 {
		cu = fI
		goto fb
	}
	ay = a8
	ba = a9
aB:
	fJ = Fn27941(m, ay, 0, ba)
	a = m.M
	if fJ != 0 {
		goto fc
	}
	cv = ba
fd:
	if cv != 0 {
		goto fe
	}
	lA = Fn9495(m, 9355702, 1)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	cw = lA
ff:
	*(*int32)(unsafe.Add(a, uint32(aw))) = cw
	lC = Fn27955(m, cw)
	a = m.M
	T = lC
x:
	m.G0 = ae + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = T
	goto b
fg:
	if uint64(q) < 2 {
		goto b
	}
	fi = Fn27941(m, b, 0, e)
	a = m.M
	if fi != 0 {
		goto fh
	}
	av = e
fi:
	if av == 0 {
		goto b
	}
	if uint32(av) < uint32(e-1) {
		goto fj
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if fn != 0 {
		goto fk
	}
fl:
	kY = Fn9495(m, b, e)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = kY
	goto b
bi:
	if uint32(d) <= 34664 {
		goto fm
	}
	switch d - 37377 {
	case 0:
		goto ek
	case 1, 4:
		goto ey
	case 2, 3:
		goto b
	case 5:
		goto dL
	default:
	}
	if d == 34665 {
		goto L
	}
	if d != 34853 {
		goto b
	}
	goto L
fm:
	switch d - 33432 {
	case 0:
		goto fg
	case 1, 3, 4:
		goto b
	case 2:
		goto ej
	case 5:
		goto eM
	default:
	}
	switch d - 271 {
	case 0:
		goto ds
	case 1:
		goto dp
	default:
		goto dk
	}
bj:
	if uint32(d-40091) < 5 {
		goto eY
	}
	switch d - 37500 {
	case 0:
		goto dl
	default:
		goto b
	case 10:
		goto e3
	}
fh:
	av = fi - b
	goto fi
fj:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if fj != 0 {
		goto fn
	}
fo:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if fk != 0 {
		goto fp
	}
fq:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if fl != 0 {
		goto fr
	}
fs:
	kR = Fn9494(m, b)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = kR
	fm = Fn9495(m, av+b+1, av^-1+e)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fm
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fm
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kU
	kV = Fn11843(m, l0+132, 0, 8578963, c+80)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto b
fn:
	Fn9438(m, fj)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto fo
fp:
	Fn9438(m, fk)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	goto fq
fr:
	Fn9438(m, fl)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto fs
fk:
	Fn9438(m, fn)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto fl
e4:
	Fn9438(m, fo)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto e5
e6:
	Fn9438(m, fp)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	goto e7
e8:
	oy = *(*int64)(unsafe.Add(a, uint32(b)))
	if oy == 19496880615018069 {
		goto ft
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)))
	if oz != 314761761601 {
		goto fu
	}
	fF = b
fv:
	lu = Fn9494(m, fF)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = lu
	fG = 8
	ct = b + fG
	a7 = e - fG
	goto e9
ft:
	k3 = Fn9494(m, b)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = k3
	a5 = b + 8
	if uint32(e) < 10 {
		goto aC
	}
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if k5 == 65534 {
		goto fw
	}
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if k6 != 65279 {
		goto aC
	}
	fs = 10
	x = e - fs
	ax = b + fs
	a6 = 9113367
R:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fu = Fn11525(m, la)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	fv = Fn11525(m, a6)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if fu == 0 {
		goto S
	}
	if fv == 0 {
		goto S
	}
	ld = Fn11529(m, aw, ae+12, ax, x, fu, fv)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld == -1 {
		goto S
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	T = lf
	goto x
aC:
	ft = e - 8
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if k7 != 0 {
		goto fx
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = ft
	ax = a5
	a6 = k9
	goto R
fw:
	fr = 10
	x = e - fr
	ax = b + fr
	a6 = 9117528
	goto R
fx:
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = ft
	ax = a5
	a6 = k8
	goto R
S:
	fw = 0
	if x == fw {
		T = fw
		goto x
	}
	fx = 1
	cr = Fn9488(m, x, fx, fx)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cr
	if x != 0 {
		goto fy
	}
fz:
	lh = 0
	*(*uint8)(unsafe.Add(a, uint32(x+cr))) = uint8(lh)
	T = x + 1
	goto x
fy:
	base.MemoryCopy(m, cr, ax, x)
	goto fz
fu:
	oA = *(*int64)(unsafe.Add(a, uint32(b)))
	if oA == 5458250 {
		goto fA
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)))
	if oB != 0 {
		a8 = b
		a9 = e
		goto fa
	}
	fF = 9123375
	goto fv
fA:
	li = Fn9494(m, b)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = li
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fy = Fn11525(m, lk)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	fz = 8
	af = e - fz
	fA = b + fz
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if lm != 0 {
		goto fB
	}
	fB = 128
fC:
	ln = *(*int32)(unsafe.Add(a, uint32(l0+fB)))
	fC = Fn11525(m, ln)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	if fy == 0 {
		goto T
	}
	if fC == 0 {
		goto T
	}
	lp = Fn11529(m, aw, ae+12, fA, af, fy, fC)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp == -1 {
		goto T
	}
	lr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	T = lr
	goto x
fB:
	fB = 124
	goto fC
T:
	fD = 0
	if af == fD {
		T = fD
		goto x
	}
	fE = 1
	cs = Fn9488(m, af, fE, fE)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cs
	if af != 0 {
		goto fD
	}
fE:
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(af+cs))) = uint8(lt)
	T = e - 7
	goto x
fD:
	base.MemoryCopy(m, cs, fA, af)
	goto fE
fc:
	cv = fJ - ay
	goto fd
fe:
	ly = Fn9495(m, ay, cv)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	cw = ly
	goto ff
eZ:
	fN = 112
	goto e0
e1:
	fO = 1
	cx = Fn9488(m, e, fO, fO)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cx
	if e != 0 {
		goto fF
	}
fG:
	lR = 0
	*(*uint8)(unsafe.Add(a, uint32(cx+e))) = uint8(lR)
	fP = e + 1
	goto e2
fF:
	base.MemoryCopy(m, cx, b, e)
	goto fG
eN:
	if g != 0 {
		goto fH
	}
fI:
	lT = Fn1695(m, 33437, l6)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = lT
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 33437
	Fn1686(m, 8893361, l0, 2, 8391525, c+96)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	h = 0
	goto c
fH:
	Fn9438(m, g)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto fI
eX:
	oP = *(*float64)(unsafe.Add(a, uint32(b)))
	al = oP
	goto C
eW:
	oE = *(*float32)(unsafe.Add(a, uint32(b)))
	s = base.F64_promote_f32(oE)
	goto o
eU:
	if F != 0 {
		goto fJ
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)))
	s = base.F64_convert_i32_u(mc)
	goto o
eT:
	f4 = 0
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(F != f4)))))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(F == f4)))))
	s = base.F64_convert_i32_s(base.I32_extend16_s(ma | mb<<8))
	goto o
eV:
	if F == 0 {
		goto fK
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fZ = 8
	f0 = int32(uint32((cB^base.I32_rotr(cB, int32(16)))&-16711936)>>(uint(fZ)%32)) ^ base.I32_rotr(cB, fZ)
	if f0 == 0 {
		al = aD
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	f1 = 8
	f2 = f0
	f3 = int32(uint32((cC^base.I32_rotr(cC, int32(16)))&-16711936)>>(uint(f1)%32)) ^ base.I32_rotr(cC, f1)
fL:
	s = base.F64_div(base.F64_convert_i32_u(f3), base.F64_convert_i32_s(f2))
	goto o
eR:
	if F == 0 {
		goto fM
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fT = 8
	fU = int32(uint32((cz^base.I32_rotr(cz, int32(16)))&-16711936)>>(uint(fT)%32)) ^ base.I32_rotr(cz, fT)
	if fU == 0 {
		al = aD
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	fV = 8
	fW = fU
	fX = int32(uint32((cA^base.I32_rotr(cA, int32(16)))&-16711936)>>(uint(fV)%32)) ^ base.I32_rotr(cA, fV)
fN:
	s = base.F64_div(base.F64_convert_i32_u(fX), base.F64_convert_i32_u(fW))
	goto o
eQ:
	if F != 0 {
		goto fO
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(b)))
	s = base.F64_convert_i32_u(l7)
	goto o
eP:
	fQ = 0
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(F != fQ)))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(F == fQ)))))
	s = base.F64_convert_i32_u(lY | lZ<<8)
	goto o
eO:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = base.F64_convert_i32_u(lX)
	goto o
eS:
	lW = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	s = base.F64_convert_i32_s(lW)
	goto o
fO:
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	fR = 8
	s = base.F64_convert_i32_u(int32(uint32((cy^base.I32_rotr(cy, int32(16)))&-16711936)>>(uint(fR)%32)) ^ base.I32_rotr(cy, fR))
	goto o
fM:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fS == 0 {
		al = aD
		goto C
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)))
	fW = fS
	fX = l8
	goto fN
fK:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fY == 0 {
		al = aD
		goto C
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)))
	f2 = fY
	f3 = l9
	goto fL
fJ:
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	f5 = 8
	s = base.F64_convert_i32_u(int32(uint32((cD^base.I32_rotr(cD, int32(16)))&-16711936)>>(uint(f5)%32)) ^ base.I32_rotr(cD, f5))
	goto o
ez:
	if g != 0 {
		goto fP
	}
fQ:
	me = Fn1695(m, d, l6)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = me
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	Fn1686(m, 8893361, l0, 2, 8391525, c+112)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	h = 0
	goto c
fP:
	Fn9438(m, g)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto fQ
eJ:
	oQ = *(*float64)(unsafe.Add(a, uint32(b)))
	am = oQ
	goto B
eI:
	oG = *(*float32)(unsafe.Add(a, uint32(b)))
	t = base.F64_promote_f32(oG)
	goto n
eG:
	if G != 0 {
		goto fR
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)))
	t = base.F64_convert_i32_u(mq)
	goto n
eF:
	gk = 0
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(G != gk)))))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(G == gk)))))
	t = base.F64_convert_i32_s(base.I32_extend16_s(mo | mp<<8))
	goto n
eH:
	if G == 0 {
		goto fS
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gf = 8
	gg = int32(uint32((cH^base.I32_rotr(cH, int32(16)))&-16711936)>>(uint(gf)%32)) ^ base.I32_rotr(cH, gf)
	if gg == 0 {
		am = aE
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	gh = 8
	gi = gg
	gj = int32(uint32((cI^base.I32_rotr(cI, int32(16)))&-16711936)>>(uint(gh)%32)) ^ base.I32_rotr(cI, gh)
fT:
	t = base.F64_div(base.F64_convert_i32_u(gj), base.F64_convert_i32_s(gi))
	goto n
eD:
	if G == 0 {
		goto fU
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f9 = 8
	ga = int32(uint32((cF^base.I32_rotr(cF, int32(16)))&-16711936)>>(uint(f9)%32)) ^ base.I32_rotr(cF, f9)
	if ga == 0 {
		am = aE
		goto B
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	gb = 8
	gc = ga
	gd = int32(uint32((cG^base.I32_rotr(cG, int32(16)))&-16711936)>>(uint(gb)%32)) ^ base.I32_rotr(cG, gb)
fV:
	t = base.F64_div(base.F64_convert_i32_u(gd), base.F64_convert_i32_u(gc))
	goto n
eC:
	if G != 0 {
		goto fW
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)))
	t = base.F64_convert_i32_u(ml)
	goto n
eB:
	f6 = 0
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(G != f6)))))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(G == f6)))))
	t = base.F64_convert_i32_u(mj | mk<<8)
	goto n
eA:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.F64_convert_i32_u(mi)
	goto n
eE:
	mh = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	t = base.F64_convert_i32_s(mh)
	goto n
fW:
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	f7 = 8
	t = base.F64_convert_i32_u(int32(uint32((cE^base.I32_rotr(cE, int32(16)))&-16711936)>>(uint(f7)%32)) ^ base.I32_rotr(cE, f7))
	goto n
fU:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f8 == 0 {
		am = aE
		goto B
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)))
	gc = f8
	gd = mm
	goto fV
fS:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ge == 0 {
		am = aE
		goto B
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)))
	gi = ge
	gj = mn
	goto fT
fR:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)))
	gl = 8
	t = base.F64_convert_i32_u(int32(uint32((cJ^base.I32_rotr(cJ, int32(16)))&-16711936)>>(uint(gl)%32)) ^ base.I32_rotr(cJ, gl))
	goto n
aA:
	bn = ii
	goto Q
az:
	oR = *(*float64)(unsafe.Add(a, _consts[8]))
	oS = *(*float64)(unsafe.Add(a, _consts[9]))
	ik = base.F64_mul(oS, base.F64_promote_f32(W))
	il = *(*float64)(unsafe.Add(a, _consts[10]))
	im = base.F64_add(ik, il)
	bp = base.F64_sub(ik, base.F64_sub(im, il))
	oT = *(*float64)(unsafe.Add(a, _consts[11]))
	oU = *(*float64)(unsafe.Add(a, _consts[12]))
	ig = base.I64_reinterpret_f64(im)
	oC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(ig)&31<<3)+uint32(_consts[13])))
	ii = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(oR, bp), oT), base.F64_mul(bp, bp)), base.F64_add(base.F64_mul(oU, bp), float64(1))), base.F64_reinterpret_i64(ig<<47+oC)))
	goto aA
eK:
	bn = base.F32_add(W, W)
	goto Q
eL:
	oH = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	bn = oH
	goto Q
el:
	if g != 0 {
		goto fX
	}
fY:
	ms = Fn1695(m, 37377, l6)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ms
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 37377
	Fn1686(m, 8893361, l0, 2, 8391525, c+128)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	h = 0
	goto c
fX:
	Fn9438(m, g)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto fY
ev:
	oV = *(*float64)(unsafe.Add(a, uint32(b)))
	an = oV
	goto A
eu:
	oK = *(*float32)(unsafe.Add(a, uint32(b)))
	u = base.F64_promote_f32(oK)
	goto m
es:
	if H != 0 {
		goto fZ
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)))
	u = base.F64_convert_i32_u(mE)
	goto m
er:
	gC = 0
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(H != gC)))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(H == gC)))))
	u = base.F64_convert_i32_s(base.I32_extend16_s(mC | mD<<8))
	goto m
et:
	if H == 0 {
		goto f0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gx = 8
	gy = int32(uint32((cN^base.I32_rotr(cN, int32(16)))&-16711936)>>(uint(gx)%32)) ^ base.I32_rotr(cN, gx)
	if gy == 0 {
		an = aF
		goto A
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	gz = 8
	gA = gy
	gB = int32(uint32((cO^base.I32_rotr(cO, int32(16)))&-16711936)>>(uint(gz)%32)) ^ base.I32_rotr(cO, gz)
f1:
	u = base.F64_div(base.F64_convert_i32_u(gB), base.F64_convert_i32_s(gA))
	goto m
ep:
	if H == 0 {
		goto f2
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gr = 8
	gs = int32(uint32((cL^base.I32_rotr(cL, int32(16)))&-16711936)>>(uint(gr)%32)) ^ base.I32_rotr(cL, gr)
	if gs == 0 {
		an = aF
		goto A
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	gt = 8
	gu = gs
	gv = int32(uint32((cM^base.I32_rotr(cM, int32(16)))&-16711936)>>(uint(gt)%32)) ^ base.I32_rotr(cM, gt)
f3:
	u = base.F64_div(base.F64_convert_i32_u(gv), base.F64_convert_i32_u(gu))
	goto m
eo:
	if H != 0 {
		goto f4
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)))
	u = base.F64_convert_i32_u(mz)
	goto m
en:
	gn = 0
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(H != gn)))))
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(H == gn)))))
	u = base.F64_convert_i32_u(mx | my<<8)
	goto m
em:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.F64_convert_i32_u(mw)
	goto m
eq:
	mv = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	u = base.F64_convert_i32_s(mv)
	goto m
f4:
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	gp = 8
	u = base.F64_convert_i32_u(int32(uint32((cK^base.I32_rotr(cK, int32(16)))&-16711936)>>(uint(gp)%32)) ^ base.I32_rotr(cK, gp))
	goto m
f2:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gq == 0 {
		an = aF
		goto A
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = gq
	gv = mA
	goto f3
f0:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gw == 0 {
		an = aF
		goto A
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)))
	gA = gw
	gB = mB
	goto f1
fZ:
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	gD = 8
	u = base.F64_convert_i32_u(int32(uint32((cP^base.I32_rotr(cP, int32(16)))&-16711936)>>(uint(gD)%32)) ^ base.I32_rotr(cP, gD))
	goto m
ay:
	bo = ij
	goto P
ax:
	oW = *(*float64)(unsafe.Add(a, _consts[8]))
	oX = *(*float64)(unsafe.Add(a, _consts[9]))
	in = base.F64_mul(oX, base.F64_promote_f32(X))
	io = *(*float64)(unsafe.Add(a, _consts[10]))
	ip = base.F64_add(in, io)
	bq = base.F64_sub(in, base.F64_sub(ip, io))
	oY = *(*float64)(unsafe.Add(a, _consts[11]))
	oZ = *(*float64)(unsafe.Add(a, _consts[12]))
	ih = base.I64_reinterpret_f64(ip)
	oD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(ih)&31<<3)+uint32(_consts[13])))
	ij = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(oW, bq), oY), base.F64_mul(bq, bq)), base.F64_add(base.F64_mul(oZ, bq), float64(1))), base.F64_reinterpret_i64(ih<<47+oD)))
	goto ay
ew:
	bo = base.F32_add(X, X)
	goto P
ex:
	oL = Fn27837(m, float32(1.5845633e+29))
	a = m.M
	bo = oL
	goto P
d8:
	if g != 0 {
		goto f5
	}
f6:
	mG = Fn1695(m, 40962, l6)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = mG
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 40962
	Fn1686(m, 8893361, l0, 2, 8391525, c+144)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	h = 0
	goto c
f5:
	Fn9438(m, g)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto f6
ei:
	dI = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(dI, float64(0)) == 0 {
		U = ag
		goto w
	}
	if base.F64_gt(dI, float64(4.294967295e+09)) != 0 {
		goto f7
	}
	U = base.I32_trunc_sat_f64_u(dI)
	goto w
eh:
	dB = *(*float32)(unsafe.Add(a, uint32(b)))
	if base.F32_ge(dB, float32(0)) == 0 {
		U = ag
		goto w
	}
	if base.F32_gt(dB, float32(4.2949673e+09)) != 0 {
		goto f8
	}
	o = base.I32_trunc_sat_f32_u(dB)
	goto j
ef:
	if I != 0 {
		goto f9
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b)))
	o = mX
	goto j
ee:
	gN = 0
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(I != gN)))))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(I == gN)))))
	o = mV | mW<<8
	goto j
eg:
	if I != 0 {
		goto ga
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = mS
	cX = mT
gb:
	if bc == 0 {
		U = ag
		goto w
	}
	if cX != -2147483648 {
		goto aD
	}
	if bc != -1 {
		goto aD
	}
	o = 2147483647
	goto j
ec:
	if I == 0 {
		goto gc
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = 8
	gJ = int32(uint32((cT^base.I32_rotr(cT, int32(16)))&-16711936)>>(uint(gI)%32)) ^ base.I32_rotr(cT, gI)
	if gJ == 0 {
		U = ag
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	gK = 8
	mR = base.I32_div_u_s(int32(uint32((cU^base.I32_rotr(cU, int32(16)))&-16711936)>>(uint(gK)%32))^base.I32_rotr(cU, gK), gJ)
	o = mR
	goto j
eb:
	if I != 0 {
		goto gd
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)))
	o = mO
	goto j
ea:
	gF = 0
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(I != gF)))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(I == gF)))))
	o = mM | mN<<8
	goto j
d9:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = mL
	goto j
ed:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	o = mK
	goto j
gd:
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	gG = 8
	o = int32(uint32((cS^base.I32_rotr(cS, int32(16)))&-16711936)>>(uint(gG)%32)) ^ base.I32_rotr(cS, gG)
	goto j
gc:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gH == 0 {
		U = ag
		goto w
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)))
	mQ = base.I32_div_u_s(mP, gH)
	o = mQ
	goto j
ga:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gL = 16
	gM = -16711936
	bb = 8
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = int32(uint32((cV^base.I32_rotr(cV, gL))&gM)>>(uint(bb)%32)) ^ base.I32_rotr(cV, bb)
	cX = int32(uint32((cW^base.I32_rotr(cW, gL))&gM)>>(uint(bb)%32)) ^ base.I32_rotr(cW, bb)
	goto gb
aD:
	mU = base.I32_div_s(cX, bc)
	o = mU
	goto j
f9:
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	gO = 8
	o = int32(uint32((cY^base.I32_rotr(cY, int32(16)))&-16711936)>>(uint(gO)%32)) ^ base.I32_rotr(cY, gO)
	goto j
f8:
	o = -1
	goto j
f7:
	o = -1
	goto j
dX:
	if g != 0 {
		goto ge
	}
gf:
	mZ = Fn1695(m, 41486, l6)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = mZ
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 41486
	Fn1686(m, 8893361, l0, 2, 8391525, c+160)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	h = 0
	goto c
ge:
	Fn9438(m, g)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	goto gf
d7:
	o0 = *(*float64)(unsafe.Add(a, uint32(b)))
	ao = o0
	goto z
d6:
	oN = *(*float32)(unsafe.Add(a, uint32(b)))
	v = base.F64_promote_f32(oN)
	goto l
d4:
	if J != 0 {
		goto gg
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)))
	v = base.F64_convert_i32_u(nb)
	goto l
d3:
	g3 = 0
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(J != g3)))))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(J == g3)))))
	v = base.F64_convert_i32_s(base.I32_extend16_s(m9 | na<<8))
	goto l
d5:
	if J == 0 {
		goto gh
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gY = 8
	gZ = int32(uint32((c2^base.I32_rotr(c2, int32(16)))&-16711936)>>(uint(gY)%32)) ^ base.I32_rotr(c2, gY)
	if gZ == 0 {
		ao = aG
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	g0 = 8
	g1 = gZ
	g2 = int32(uint32((c3^base.I32_rotr(c3, int32(16)))&-16711936)>>(uint(g0)%32)) ^ base.I32_rotr(c3, g0)
gi:
	v = base.F64_div(base.F64_convert_i32_u(g2), base.F64_convert_i32_s(g1))
	goto l
d1:
	if J == 0 {
		goto gj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = 8
	gT = int32(uint32((c0^base.I32_rotr(c0, int32(16)))&-16711936)>>(uint(gS)%32)) ^ base.I32_rotr(c0, gS)
	if gT == 0 {
		ao = aG
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	gU = 8
	gV = gT
	gW = int32(uint32((c1^base.I32_rotr(c1, int32(16)))&-16711936)>>(uint(gU)%32)) ^ base.I32_rotr(c1, gU)
gk:
	v = base.F64_div(base.F64_convert_i32_u(gW), base.F64_convert_i32_u(gV))
	goto l
d0:
	if J != 0 {
		goto gl
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)))
	v = base.F64_convert_i32_u(m6)
	goto l
dZ:
	gP = 0
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(J != gP)))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(J == gP)))))
	v = base.F64_convert_i32_u(m4 | m5<<8)
	goto l
dY:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = base.F64_convert_i32_u(m3)
	goto l
d2:
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	v = base.F64_convert_i32_s(m2)
	goto l
gl:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	gQ = 8
	v = base.F64_convert_i32_u(int32(uint32((cZ^base.I32_rotr(cZ, int32(16)))&-16711936)>>(uint(gQ)%32)) ^ base.I32_rotr(cZ, gQ))
	goto l
gj:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gR == 0 {
		ao = aG
		goto z
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b)))
	gV = gR
	gW = m7
	goto gk
gh:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gX == 0 {
		ao = aG
		goto z
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)))
	g1 = gX
	g2 = m8
	goto gi
gg:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	g4 = 8
	v = base.F64_convert_i32_u(int32(uint32((c4^base.I32_rotr(c4, int32(16)))&-16711936)>>(uint(g4)%32)) ^ base.I32_rotr(c4, g4))
	goto l
dM:
	if g != 0 {
		goto gm
	}
gn:
	nd = Fn1695(m, 37382, l6)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = nd
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 37382
	Fn1686(m, 8893361, l0, 2, 8391525, c+176)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	h = 0
	goto c
gm:
	Fn9438(m, g)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto gn
dW:
	o1 = *(*float64)(unsafe.Add(a, uint32(b)))
	ap = o1
	goto y
dV:
	oO = *(*float32)(unsafe.Add(a, uint32(b)))
	w = base.F64_promote_f32(oO)
	goto k
dT:
	if K != 0 {
		goto gp
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)))
	w = base.F64_convert_i32_u(np)
	goto k
dS:
	hj = 0
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(K != hj)))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(K == hj)))))
	w = base.F64_convert_i32_s(base.I32_extend16_s(nn | no<<8))
	goto k
dU:
	if K == 0 {
		goto gq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	he = 8
	hf = int32(uint32((c8^base.I32_rotr(c8, int32(16)))&-16711936)>>(uint(he)%32)) ^ base.I32_rotr(c8, he)
	if hf == 0 {
		ap = aH
		goto y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	hg = 8
	hh = hf
	hi = int32(uint32((c9^base.I32_rotr(c9, int32(16)))&-16711936)>>(uint(hg)%32)) ^ base.I32_rotr(c9, hg)
gr:
	w = base.F64_div(base.F64_convert_i32_u(hi), base.F64_convert_i32_s(hh))
	goto k
dQ:
	if K == 0 {
		goto gs
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g8 = 8
	g9 = int32(uint32((c6^base.I32_rotr(c6, int32(16)))&-16711936)>>(uint(g8)%32)) ^ base.I32_rotr(c6, g8)
	if g9 == 0 {
		ap = aH
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	ha = 8
	hb = g9
	hc = int32(uint32((c7^base.I32_rotr(c7, int32(16)))&-16711936)>>(uint(ha)%32)) ^ base.I32_rotr(c7, ha)
gt:
	w = base.F64_div(base.F64_convert_i32_u(hc), base.F64_convert_i32_u(hb))
	goto k
dP:
	if K != 0 {
		goto gu
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)))
	w = base.F64_convert_i32_u(nk)
	goto k
dO:
	g5 = 0
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(K != g5)))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(K == g5)))))
	w = base.F64_convert_i32_u(ni | nj<<8)
	goto k
dN:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = base.F64_convert_i32_u(nh)
	goto k
dR:
	ng = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	w = base.F64_convert_i32_s(ng)
	goto k
gu:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	g6 = 8
	w = base.F64_convert_i32_u(int32(uint32((c5^base.I32_rotr(c5, int32(16)))&-16711936)>>(uint(g6)%32)) ^ base.I32_rotr(c5, g6))
	goto k
gs:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g7 == 0 {
		ap = aH
		goto y
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)))
	hb = g7
	hc = nl
	goto gt
gq:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hd == 0 {
		ap = aH
		goto y
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b)))
	hh = hd
	hi = nm
	goto gr
gp:
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	hk = 8
	w = base.F64_convert_i32_u(int32(uint32((da^base.I32_rotr(da, int32(16)))&-16711936)>>(uint(hk)%32)) ^ base.I32_rotr(da, hk))
	goto k
dv:
	if g != 0 {
		goto gv
	}
gw:
	nr = Fn1695(m, 41488, l6)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = nr
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 41488
	Fn1686(m, 8893361, l0, 2, 8391525, c+192)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	h = 0
	goto c
gv:
	Fn9438(m, g)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto gw
dK:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 4562254508917369340
	goto b
dJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 4607182418800017408
	goto b
dI:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 4621819117588971520
	goto b
dH:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 4627842682090579558
	goto b
dG:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 4627842682090579558
	goto b
dF:
	dJ = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ge(dJ, float64(0)) == 0 {
		V = ah
		goto v
	}
	if base.F64_gt(dJ, float64(4.294967295e+09)) != 0 {
		goto gx
	}
	V = base.I32_trunc_sat_f64_u(dJ)
	goto v
dE:
	dC = *(*float32)(unsafe.Add(a, uint32(b)))
	if base.F32_ge(dC, float32(0)) == 0 {
		V = ah
		goto v
	}
	if base.F32_gt(dC, float32(4.2949673e+09)) != 0 {
		goto gy
	}
	p = base.I32_trunc_sat_f32_u(dC)
	goto i
dC:
	if L != 0 {
		goto gz
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)))
	p = nH
	goto i
dB:
	ht = 0
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(L != ht)))))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(L == ht)))))
	p = nF | nG<<8
	goto i
dD:
	if L != 0 {
		goto gA
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(b)))
	be = nC
	dg = nD
gB:
	if be == 0 {
		V = ah
		goto v
	}
	if dg != -2147483648 {
		goto aE
	}
	if be != -1 {
		goto aE
	}
	p = 2147483647
	goto i
dz:
	if L == 0 {
		goto gC
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = 8
	hp = int32(uint32((dc^base.I32_rotr(dc, int32(16)))&-16711936)>>(uint(ho)%32)) ^ base.I32_rotr(dc, ho)
	if hp == 0 {
		V = ah
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)))
	hq = 8
	nB = base.I32_div_u_s(int32(uint32((dd^base.I32_rotr(dd, int32(16)))&-16711936)>>(uint(hq)%32))^base.I32_rotr(dd, hq), hp)
	p = nB
	goto i
dy:
	if L != 0 {
		goto gD
	}
	ny = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ny
	goto i
dx:
	hl = 0
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(L != hl)))))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.B2i32(L == hl)))))
	p = nw | nx<<8
	goto i
dw:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = nv
	goto i
dA:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	p = nu
	goto i
gD:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	hm = 8
	p = int32(uint32((db^base.I32_rotr(db, int32(16)))&-16711936)>>(uint(hm)%32)) ^ base.I32_rotr(db, hm)
	goto i
gC:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if hn == 0 {
		V = ah
		goto v
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)))
	nA = base.I32_div_u_s(nz, hn)
	p = nA
	goto i
gA:
	de = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hr = 16
	hs = -16711936
	bd = 8
	df = *(*int32)(unsafe.Add(a, uint32(b)))
	be = int32(uint32((de^base.I32_rotr(de, hr))&hs)>>(uint(bd)%32)) ^ base.I32_rotr(de, bd)
	dg = int32(uint32((df^base.I32_rotr(df, hr))&hs)>>(uint(bd)%32)) ^ base.I32_rotr(df, bd)
	goto gB
aE:
	nE = base.I32_div_s(dg, be)
	p = nE
	goto i
gz:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	hu = 8
	p = int32(uint32((dh^base.I32_rotr(dh, int32(16)))&-16711936)>>(uint(hu)%32)) ^ base.I32_rotr(dh, hu)
	goto i
gy:
	p = -1
	goto i
gx:
	p = -1
	goto i
dt:
	Fn9438(m, hv)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto du
dq:
	Fn9438(m, hw)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	goto dr
O:
	z = 1
	goto p
gE:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	if base.B2i32(aj < e-1)&base.B2i32(2 <= uint32(e)) == 0 {
		goto gF
	}
	if y == 224 {
		z = 1
		goto p
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = nS | 8192
	ak = b + aj
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	nT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	switch nT {
	case 0:
		goto gG
	case 1:
		goto gH
	default:
	}
	if hK == 0 {
		goto aF
	}
gI:
	hL = ak
	hM = ak + 1
gJ:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	hN = nU | nV<<8
	hO = hN*12 | 2
	if uint32(e) < uint32(hO) {
		goto gK
	}
	aB = hO
	bj = hN
gL:
	if uint32(e) < uint32(aB) {
		goto gM
	}
	if e-aB < aj {
		goto gN
	}
	switch bg - 2 {
	case 0, 14:
		goto gO
	default:
		hU = l2
	}
gP:
	if bj == 0 {
		goto aG
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	hV = b + aj - 10
	hW = bj
gQ:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = hX + 1
	if 1001 <= hX {
		goto gR
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 11 <= hZ {
		goto gS
	}
	n4 = *(*int32)(unsafe.Add(a, _consts[4]))
	if n4 == 0 {
		goto gT
	}
	z = 0
	goto p
U:
	goto gE
dn:
	if int32(1)<<(uint(bg)%32)&10835 != 0 {
		goto U
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17])))
	if e < di {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	if di == 0 {
		goto gU
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	if hA == 0 {
		goto gV
	}
	hB = 1
	dj = hz + hB
	ai = b
	dk = di - hB
	aA = hA
gW:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aA != hC {
		bh = ai
		bi = aA
		goto V
	}
	if hC == 0 {
		bh = ai
		bi = aA
		goto V
	}
	if dk == 0 {
		bh = ai
		bi = aA
		goto V
	}
	dl = 1
	hD = ai + dl
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if hE != 0 {
		dj = dj + dl
		ai = hD
		dk = dk - dl
		aA = hE
		goto gW
	}
	bh = hD
	bi = 0
V:
	hF = bh
	hG = bi
gX:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	hH = hG - nQ
gY:
	if hH == 0 {
		goto U
	}
	goto do
gU:
	hH = 0
	goto gY
gV:
	hF = b
	hG = 0
	goto gX
gF:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = e
	Fn1686(m, 8893361, l0, 2, 9014555, bf+-32)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	goto O
aF:
	hL = ak + 1
	hM = ak
	goto gJ
gG:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto aF
gH:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 1
	goto gI
gK:
	hP = 0
	Fn1686(m, hP, l0, 8, 9221509, hP)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hR = 0
	hS = base.B2i32(hQ == hR)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = hS
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ak+hS))))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(ak+base.B2i32(hQ != hR)))))
	hT = nX | nY<<8
	aB = hT*12 | 2
	bj = hT
	goto gL
gM:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	Fn1686(m, 8893361, l0, 2, 9014596, r)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	z = 0
	goto p
gN:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aB + aj
	Fn1686(m, 8893361, l0, 2, 9014646, bf+-48)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	z = 0
	goto p
gO:
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = e + b
	hU = bf + -12
	goto gP
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = hK
	goto O
gR:
	hY = 0
	Fn1686(m, 8893361, l0, 2, 8932012, hY)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	z = hY
	goto p
gS:
	h0 = 0
	Fn1686(m, 8893361, l0, 2, 8932175, h0)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	z = h0
	goto p
gT:
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = hZ + 1
	h1 = 0
	h2 = hV + 12
	n5 = Fn1702(m, l0, h2, hU, l3, 13, h1, n1)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = n7 - 1
	if n5 == 0 {
		z = h1
		goto p
	}
	h3 = hW - 1
	if h3 == 0 {
		goto aG
	}
	hV = h2
	hW = h3
	goto gQ
dd:
	if g != 0 {
		goto gZ
	}
g0:
	oa = Fn1695(m, d, l6)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = oa
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = d
	Fn1686(m, 8893361, l0, 2, 8391525, c+208)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	h = 0
	goto c
gZ:
	Fn9438(m, g)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	goto g0
de:
	dm = 132
	dn = 7
	goto av
df:
	if d != 34853 {
		h5 = 0
		goto dg
	}
	dm = 516
	dn = 9
	goto av
dj:
	oi = Fn1701(m, l0, dr, l2, l3, h5, d)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi == 0 {
		goto ac
	}
	goto b
dh:
	do = *(*int32)(unsafe.Add(a, uint32(b)))
	h6 = 8
	dp = int32(uint32((do^base.I32_rotr(do, int32(16)))&-16711936)>>(uint(h6)%32)) ^ base.I32_rotr(do, h6)
	goto di
K:
	bl = dt
	goto ae
bd:
	om = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if uint32(d) < uint32(om) {
		goto g1
	}
g2:
	bl = 0
	goto ae
g1:
	on = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	h8 = on + d<<4
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+8)))
	if oo != 0 {
		dt = h8
		goto K
	}
	goto g2
g3:
	dt = h7
	goto K
ad:
	ic = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if ic != -1 {
		ib = ic
		goto be
	}
	goto g3
bf:
	os = *(*int32)(unsafe.Add(a, uint32(bl)))
	id = os
	goto bg
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, gw, x, am, cC, gx, b, c, gy, cD, q, gz, d, gA, gB, gC int32
	var gD, cE, cF, gE, a3, aa, gF, gG, a4, a5, gH, gI, gJ, gK, gL, gM int32
	var a6, gN, gO, cG, gP, cH, g, gQ, gR, cI, y, cJ, cK, ab, P, gS int32
	var cL, cM, cN, gT, gU, ac, an, gV, a7, a8, gW, Q, gX, cO, a9, ao int32
	var cP, cQ, ba, cR, cS, cT, bb, cU, bc, bd, gY, gZ, g0, ap, cV, cW int32
	var g1, cX, cY, g2, g3, aq, cZ, c0, g4, c1, g5, g6, g7, g8, g9, be int32
	var ha, hb, hc, c2, hd, he, R, c3, hf, hg, hh, c4, hi, c5, hj, c6 int32
	var c7, ar, hk, hl, c8, bf, as, hm, hn, ho, hp, hq, hr, bg, hs, ht int32
	var hu, hv, hw, at, hx, bh, bi, hy, bj, bk, hz, S, hA, c9, bl, au int32
	var da, db, bm, dc, dd, de, bn, df, bo, bp, hB, hC, u, hD, bq, hE int32
	var hF, hG, hH, dg, hI, dh, hJ, di, br, hK, bs, dj, dk, hL, dl, hM int32
	var hN, dm, hO, dn, hP, hQ, hR, hS, bt, hT, bu, bv, hU, T, hV, do int32
	var bw, av, dp, dq, bx, dr, ds, dt, by, du, bz, bA, hW, hX, bB, i int32
	var hY, bC, hZ, h0, h1, h2, dv, dw, h3, dx, h4, dy, bD, h5, bE, dz int32
	var h6, dA, h7, aw, h8, h9, ia, dB, bF, j, ib, bG, ic, id, ie, ig int32
	var dC, dD, ih, dE, ii, dF, bH, ij, bI, dG, ik, dH, il, ax, im, in int32
	var io, bJ, r, ip, bK, iq, ir, is, it, dI, dJ, iu, dK, bL, iv, bM int32
	var dL, iw, dM, ix, iy, iz, iA, bN, iB, iC, iD, iE, iF, v, iG, bO int32
	var iH, iI, iJ, iK, dN, iL, dO, iM, dP, bP, iN, bQ, dQ, dR, iO, dS int32
	var iP, iQ, dT, iR, bR, k, iS, bS, iT, iU, iV, iW, dU, dV, iX, dW int32
	var iY, dX, bT, iZ, bU, dY, i0, dZ, i1, ay, i2, i3, i4, i5, i6, i7 int32
	var d0, bV, l, i8, bW, i9, ja, jb, jc, d1, d2, jd, d3, je, d4, bX int32
	var jf, bY, d5, jg, d6, jh, az, bZ, n, ji, b0, jj, jk, jl, jm, d7 int32
	var d8, jn, d9, jo, ea, b1, jp, b2, eb, jq, ec, jr, aA, b3, o, js int32
	var b4, jt, ju, jv, jw, ed, ee, jx, ef, jy, eg, b5, jz, b6, eh, jA int32
	var ei, jB, aB, jC, jD, jE, ej, ek, jF, jG, jH, el, jI, jJ, jK, jL int32
	var jM, jN, jO, aC, jP, jQ, ad, b7, em, jR, ae, af, en, jS, b8, aD int32
	var jT, jU, s, jV, jW, jX, eo, jY, jZ, ep, j0, j1, eq, aE, er, j2 int32
	var ag, b9, ca, es, cb, j3, cc, et, j4, aF, j5, j6, j7, j8, j9, ka int32
	var kb, cd, aG, eu, ev, ew, kc, U, aH, kd, ke, kf, h, H, ce, kg int32
	var ex, ey, ez, cf, kh, ki, eA, kj, kk, eB, eC, aI, kl, km, eD, cg int32
	var eE, ch, kn, ko, eF, ah, ai, eG, eH, eI, aJ, kp, kq, eJ, eK, aK int32
	var eL, kr, ks, kt, ku, eM, eN, eO, I, kv, kw, kx, ky, eP, kz, kA int32
	var kB, kC, eQ, kD, kE, kF, kG, eR, kH, kI, kJ, kK, eS, kL, ci, kM int32
	var cj, eT, eU, eV, aL, eW, kN, kO, kP, kQ, eX, eY, kR, kS, kT, kU int32
	var p, z, ck, kV, eZ, e0, e1, aM, kW, e2, kX, e3, e4, aN, cl, kY int32
	var e5, e6, aO, kZ, e7, aj, cm, aP, J, B, aQ, e8, e9, k0, k1, k2 int32
	var k3, fa, fb, fc, aR, fd, k4, k5, k6, k7, fe, ff, fg, fh, K, k8 int32
	var k9, la, lb, fi, lc, ld, le, lf, fj, lg, lh, li, lj, fk, lk, ll int32
	var lm, ln, fl, lo, cn, fm, fn, fo, fp, fq, aS, fr, lp, lq, lr, ls int32
	var fs, ft, lt, lu, lv, fu, lw, co, fv, w, C, aT, fw, lx, ly, lz int32
	var ak, L, fx, fy, lA, lB, e, lC, lD, D, lE, f, lF, fz, lG, lH int32
	var fA, lI, fB, lJ, fC, fD, lK, lL, lM, lN, fE, lO, lP, lQ, fF, lR int32
	var fG, lS, fH, fI, aU, lT, lU, fJ, cp, aV, lV, fK, lW, lX, lY, lZ int32
	var l3, l4, l5, l6, l7, l8, l9, fL, cq, ma, cr, mb, fM, fN, mc, fO int32
	var md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, mu, mv, mw, mx, my, mz, mA, mB, V, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, fP, mK, mL, mM, mN, fQ, mO, mP, mQ, mR, W, mS, fR, mT int32
	var mU, mV, mW, mX, mY, fS, mZ, m0, m1, m2, fT, m3, fU, m4, t, cs int32
	var X, m5, m6, fV, m7, m8, m9, na, nb, nc, nd, ne, fW, nf, ng, nh int32
	var ni, nj, nk, nl, nm, nn, no, np, nq, fX, nr, N, fY, fZ, ns, nt int32
	var f0, nu, f1, nv, nw, f2, nx, E, ny, aW, nz, f3, nA, nB, f4, ct int32
	var f5, nC, cu, f6, nD, aX, nE, aY, al, nF, Y, nG, cv, nH, aZ, nI int32
	var nJ, f7, nK, nL, nM, nN, O, f8, f9, ga, cw, gb, a0, gc, nO, nP int32
	var nQ, nR, gd, ge, gf, gg, F, gh, nS, nT, nU, nV, gi, nW, nX, nY int32
	var nZ, gj, n0, n1, n2, n3, n4, n5, n6, n7, n8, cx, Z, a1, gk, gl int32
	var a2, gm, n9, oa, ob, oc, gn, gp, gq, G, gr, od, oe, of, og, gs int32
	var oh, oi, oj, ok, gt, ol, om, on, oo, op, oq, or, os, ot, cy, ou int32
	var cz, ov, ow, ox, cA, oy, oz, oA, oB, oC, oD, oE int32
	var gu, oF, oG int64
	var oH, oI, cB, gv, oJ, oK float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gN, gY, hd, hB, hP, hW, h8, im, ix, iy, iB, iD, i2, i5, jC, jF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jI, jM, jP, jV, kp, kt, kx, kB, kF, kJ, kP, k6, la, le, li, lm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lr, lK, lM, lX, l3, mD, mT, m8, nb, nI, nL, nQ, nU, nY, n2, n6
	_, _, _, _, _ = ob, of, oj, on, or
	A = 0
	gw = m.G0
	x = gw - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = A
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = x + 8
	gx = m.G0
	b = gx - 560
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(am)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gu
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A < gy {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = Fn25600(m, b+168, cD+112)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	d = l0 + 4
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gA {
		s = A
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gC = int32(*(*int8)(unsafe.Add(a, uint32(gB)+208)))
	if gC == 0 {
		goto ai
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cH != 0 {
		s = cH
		goto d
	}
	g = Fn9462(m)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	Fn11252(m, g, 32, 1876, 0)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if 3 <= cI {
		goto aj
	}
ak:
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jS {
		aD = g
		goto i
	}
	b8 = g
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8
	s = b8
d:
	jV = Fn25602(m, q)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jX != 0 {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(eo)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+88))
	ep = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, eo, b+168)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if ep == 0 {
		goto am
	}
an:
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = 0
	er = base.B2i32(eq <= aE)
	if aE < eq {
		U = aE
		aH = er
		goto j
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if j2 <= 0 {
		U = aE
		aH = er
		goto j
	}
	ag = 0
	b9 = ep
	ca = 1
ao:
	es = *(*int32)(unsafe.Add(a, uint32(b9)))
	if es == 0 {
		cd = ag
		goto B
	}
	cb = Fn12103(m, es, 23895640, 23891244, 0)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if cb == 0 {
		cd = ag
		goto B
	}
	if ag == 0 {
		goto ap
	}
	aF = ag
aq:
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+48))
	j7 = m.T0[j6].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cb)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+92))
	m.T0[ka].(func(*base.Module, int32, int32))(m, cb, j7)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	cd = aF
B:
	aG = cd
ar:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	ev = 0
	ew = base.B2i32(eu <= ev)
	if ev < eu {
		U = aG
		aH = ew
		goto j
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ca < kc {
		ag = aG
		b9 = b9 + 4
		ca = ca + 1
		goto ao
	}
	U = aG
	aH = ew
j:
	if aH != 0 {
		goto as
	}
at:
	if U == 0 {
		goto A
	}
	kd = *(*int32)(unsafe.Add(a, uint32(U)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	m.T0[ke].(func(*base.Module, int32))(m, U)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
A:
	h = b + 156
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(H) < uint32(c) {
		goto au
	}
	if uint32(H) <= uint32(c) {
		goto e
	}
	cj = 96
	eT = c * cj
	eU = H * cj
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = eV + eU - cj
	eW = eT - eU
av:
	kN = *(*int32)(unsafe.Add(a, uint32(aL)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.T0[kO].(func(*base.Module, int32) int32)(m, aL)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	eX = 96
	eY = eW + eX
	if eY != 0 {
		aL = aL - eX
		eW = eY
		goto av
	}
	kR = *(*int32)(unsafe.Add(a, uint32(h)))
	kS = base.I32_div_s(eV+eT-kR, int32(96))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = kS
e:
	p = b + 144
	z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(z) < uint32(c) {
		goto aw
	}
	if uint32(z) <= uint32(c) {
		goto f
	}
	fn = 6
	fo = c << (uint(fn) % 32)
	fp = z << (uint(fn) % 32)
	fq = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = fp + fq + -64
	fr = fo - fp
ax:
	lp = *(*int32)(unsafe.Add(a, uint32(aS)))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.T0[lq].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	fs = -64
	ft = fr - fs
	if ft != 0 {
		aS = aS + fs
		fr = ft
		goto ax
	}
	lt = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = (fq + fo - lt) >> 6
f:
	fu = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if fu != 0 {
		goto ay
	}
az:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ns = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ns {
		O = fZ
		goto aA
	}
	nt = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(nt)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 24307284
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 23895588
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = f0
	nu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if nu != 0 {
		goto aB
	}
	f1 = f0
aC:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if nw != 0 {
		goto aD
	}
	f2 = 0
aE:
	nx = m.G0
	E = nx - 16
	m.G0 = E
	ny = *(*int32)(unsafe.Add(a, uint32(d)))
	if ny <= 0 {
		goto aF
	}
aG:
	m.G0 = E + 16
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < f3 {
		goto aH
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	f4 = int32(*(*int16)(unsafe.Add(a, uint32(b)+172)))
	if f4 < 0 {
		goto aI
	}
	ct = f4 >> 5
aJ:
	*(*int32)(unsafe.Add(a, uint32(cC))) = ct
	f5 = Fn9488(m, ct+1, 2, 0)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x+12))) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f5
	cu = b + 168
	f6 = b + 140
	nD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aX = nD + 1
	nE = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(cu)+4)))
	if aY < 0 {
		goto aK
	}
	al = aY >> 5
aL:
	nF = *(*int32)(unsafe.Add(a, uint32(d)))
	if nF <= 0 {
		goto aM
	}
C:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nJ
	f7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if f7 <= 0 {
		goto D
	}
	Fn2377(m, l0, f7, 8471824)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
D:
	nL = Fn26647(m, b+168)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
aN:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	O = nN
aA:
	if O == 0 {
		goto z
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f8 != 0 {
		goto aO
	}
	cx = O
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = (O - cx) >> 6
	Fn27978(m, cx)
	a = m.M
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Z != 0 {
		goto aQ
	}
aR:
	m.G0 = b + 560
	cz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < ov {
		goto aS
	}
	ox = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cA = l0 + 4
	oy = Fn2365(m, cz, ox, cA)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn9438(m, oA)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, _consts[19])) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 0 < oD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = oy
E:
	m.G0 = x + 16
	return
a:
	return
i:
	Fn11312(m, aD)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	Fn9438(m, aD)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	s = 0
	goto d
ai:
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gD {
		s = A
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cE != 0 {
		s = cE
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(cF)+220))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+224))
	aa = Fn9462(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn11252(m, aa, a3, 1876, 0)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if 0 < a3 {
		goto aU
	}
aV:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if gP <= 0 {
		b8 = aa
		goto al
	}
	aD = aa
	goto i
aU:
	a4 = gE
	a5 = 0
aW:
	gH = *(*int32)(unsafe.Add(a, uint32(a4)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if gI&128 != 0 {
		goto aX
	}
	gL = Fn9457(m)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	a6 = gL
aY:
	*(*int32)(unsafe.Add(a, uint32(a6))) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = a6
	gN = Fn11302(m, aa, a5, b+496)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	cG = a5 + 1
	if a3 != cG {
		a4 = a4 + 4
		a5 = cG
		goto aW
	}
	goto aV
aX:
	gJ = Fn9436(m, 4)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	a6 = gJ
	goto aY
aj:
	y = q + 8
	cJ = b + 438
	cK = b + 502
	ab = 0
	P = A
aZ:
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gS {
		aD = g
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+76))
	cM = ab << 4
	cN = cL + cM
	gT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gT != 5 {
		goto a0
	}
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(cN)+10)))
	ac = ab + 1
	an = cL + ac<<4
	gV = *(*int32)(unsafe.Add(a, uint32(an)))
	switch gV - 7 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	Fn2377(m, l0, 3, 8918106)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	ae = ac
	af = P
g:
	en = ae + 1
	if en < cI-2 {
		ab = en
		P = af
		goto aZ
	}
	goto ak
a0:
	ae = ab
	af = P
	goto g
k:
	switch gU - 1 {
	case 0:
		goto a3
	case 1, 2, 4:
		goto a4
	default:
		ad = 3
		b7 = ac
	}
F:
	em = *(*int32)(unsafe.Add(a, uint32(at)))
	if em == 6 {
		goto G
	}
	if ad == em {
		goto G
	}
	Fn2377(m, l0, 65804, 8463806)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
a5:
	ae = b7
	af = ad
	goto g
a1:
	R = int32(*(*int16)(unsafe.Add(a, uint32(an)+10)))
	if 0 <= R {
		goto a6
	}
	Fn2377(m, l0, 3, 8617739)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	ae = ac
	af = P
	goto g
a2:
	a7 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(an)+8)))
	gW = m.G0
	Q = gW - 16
	m.G0 = Q
	gX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	a9 = base.I32_extend16_s(cO)
	if a9 < 0 {
		goto a7
	}
	ao = a9 >> 5
a8:
	if a7 < ao {
		goto a9
	}
	cP = ao
ba:
	cQ = 0
	if cQ <= a7 {
		goto bb
	}
	ba = cQ
bc:
	if cO&17 == 0 {
		goto bd
	}
be:
	bc = -2
	bd = q + 14
H:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bd + ba<<1
	gY = Fn26636(m, b+496, 0, Q+12, bc)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = gZ
	m.G0 = Q + 16
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(b)+500)))
	if ap&2 != 0 {
		goto bf
	}
	cV = g0
bg:
	if ap&17 != 0 {
		goto bh
	}
	cW = cV
bi:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if ap < 0 {
		goto bj
	}
	cX = ap >> 5
bk:
	cY = Fn11250(m, g, cW, cX<<1)
	a = m.M
	if cY != 0 {
		goto bl
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(b)+500)))
	if aq&2 != 0 {
		goto bm
	}
	cZ = g3
bn:
	if aq&17 != 0 {
		goto bo
	}
	c0 = cZ
bp:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aq < 0 {
		goto bq
	}
	c1 = aq >> 5
br:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if g5&128 != 0 {
		goto bs
	}
	g8 = Fn9457(m)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	be = g8
bt:
	*(*int32)(unsafe.Add(a, uint32(be))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = be
	ha = Fn11292(m, g, c0, c1<<1, b+432)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ha)))
	c2 = hc
bu:
	hd = Fn26647(m, b+496)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	at = c2
	goto k
a7:
	ao = gX
	goto a8
a9:
	cP = a7
	goto ba
bb:
	ba = cP
	goto bc
bd:
	cR = ao - ba
	if a8 < cR {
		goto bv
	}
	cS = cR
bw:
	cT = 0
	if cT <= a8 {
		goto bx
	}
	bb = cT
by:
	if a9&2 != 0 {
		goto bz
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cU != 0 {
		bc = bb
		bd = cU
		goto H
	}
	goto be
bv:
	cS = a8
	goto bw
bx:
	bb = cS
	goto by
bz:
	bc = bb
	bd = q + 14
	goto H
bf:
	cV = cK
	goto bg
bh:
	cW = 0
	goto bi
bj:
	cX = g1
	goto bk
bl:
	g2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	c2 = g2
	goto bu
bm:
	cZ = cK
	goto bn
bo:
	c0 = 0
	goto bp
bq:
	c1 = g4
	goto br
bs:
	g6 = Fn9436(m, 4)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	be = g6
	goto bt
a6:
	c3 = 0
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if hf&4 != 0 {
		goto bA
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+(hj|R)<<2)))
	if c6 == -1 {
		bf = c3
		goto l
	}
	c7 = c6
bB:
	ar = c7 + c5
	hk = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if hk != R {
		goto I
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if hl != 0 {
		goto I
	}
	as = ar
J:
	if as != 0 {
		goto bC
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if hn&128 != 0 {
		goto bD
	}
	hq = Fn9457(m)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	bg = hq
bE:
	*(*int32)(unsafe.Add(a, uint32(bg))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bg
	hs = Fn11302(m, g, R, b+496)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(hs)))
	at = hu
	goto k
l:
	as = bf
	goto J
bA:
	hg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(R) < uint32(hg) {
		goto bF
	}
bG:
	as = 0
	goto J
bF:
	hh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c4 = hh + R<<4
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+8)))
	if hi != 0 {
		bf = c4
		goto l
	}
	goto bG
bH:
	bf = c3
	goto l
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if c8 != -1 {
		c7 = c8
		goto bB
	}
	goto bH
bC:
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	at = hm
	goto k
bD:
	ho = Fn9436(m, 4)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	bg = ho
	goto bE
h:
	jP = Fn26647(m, b+496)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	ad = aC
	b7 = bh
	goto F
K:
	aC = 0
	goto h
L:
	jM = Fn26647(m, v)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jO
	goto K
a4:
	ad = 1
	b7 = ac
	goto F
a3:
	hx = *(*int32)(unsafe.Add(a, uint32(q)+76))
	bh = ab + 2
	bi = hx + bh<<4
	hy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if hy == 9 {
		goto bI
	}
	Fn2377(m, l0, 9, 8450633)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	ae = bh
	af = P
	goto g
bI:
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+8)))
	hz = m.G0
	S = hz - 16
	m.G0 = S
	hA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	bl = base.I32_extend16_s(c9)
	if bl < 0 {
		goto bJ
	}
	au = bl >> 5
bK:
	if bj < au {
		goto bL
	}
	da = au
bM:
	db = 0
	if db <= bj {
		goto bN
	}
	bm = db
bO:
	if c9&17 == 0 {
		goto bP
	}
bQ:
	bo = -2
	bp = q + 14
M:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bp + bm<<1
	hB = Fn26636(m, b+496, 0, S+12, bo)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = hC
	m.G0 = S + 16
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 20832670
	u = b + 432
	hD = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(u))) = 24307284
	bq = *(*int32)(unsafe.Add(a, uint32(b+428)))
	if bq == 0 {
		goto bR
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(bq+12))))
	if hF != 0 {
		goto bS
	}
	hH = 200
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bq
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(hH)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 7
N:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+500)))
	if dg&1 != 0 {
		goto bT
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+436)))
	if dh&1 != 0 {
		goto O
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	di = base.I32_extend16_s(dg)
	if di < 0 {
		goto bU
	}
	br = di >> 5
bV:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+440))
	bs = base.I32_extend16_s(dh)
	if bs < 0 {
		goto bW
	}
	dj = bs >> 5
bX:
	if br != dj {
		goto O
	}
	dk = b + 496
	hL = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if bs&2 != 0 {
		goto bY
	}
	dl = hL
bZ:
	hM = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(dk)+4)))
	if hN&2 != 0 {
		goto b0
	}
	dm = hM
b1:
	hO = Fn27942(m, dm, dl, br<<1)
	a = m.M
	dn = base.B2i32(base.B2i32(hO == 0) != 0)
b2:
	hP = Fn26647(m, u)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hR
	if dn&1 == 0 {
		goto P
	}
	hS = *(*int32)(unsafe.Add(a, uint32(q)+76))
	bt = hS + cM
	hT = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	if hT != 10 {
		goto b3
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bt+56))))
	hU = m.G0
	T = hU - 16
	m.G0 = T
	hV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	bw = base.I32_extend16_s(do)
	if bw < 0 {
		goto b4
	}
	av = bw >> 5
b5:
	if bu < av {
		goto b6
	}
	dp = av
b7:
	dq = 0
	if dq <= bu {
		goto b8
	}
	bx = dq
b9:
	if do&17 == 0 {
		goto ca
	}
cb:
	bz = -2
	bA = q + 14
Q:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bA + bx<<1
	hW = Fn26636(m, b+432, 0, T+12, bz)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = hX
	m.G0 = T + 16
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 20832684
	bB = b + 432
	i = b + 364
	hY = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(hY)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24307284
	bC = *(*int32)(unsafe.Add(a, uint32(b+360)))
	if bC == 0 {
		goto cc
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(bC+14))))
	if h0 != 0 {
		goto cd
	}
	h2 = 232
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bC
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(h2)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 8
R:
	dv = 0
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+4)))
	if dw&1 != 0 {
		goto ce
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if dx&1 != 0 {
		aw = dv
		goto m
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	dy = base.I32_extend16_s(dw)
	if dy < 0 {
		goto cf
	}
	bD = dy >> 5
cg:
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bE = base.I32_extend16_s(dx)
	if bE < 0 {
		goto ch
	}
	dz = bE >> 5
ci:
	if bD != dz {
		aw = dv
		goto m
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bE&2 != 0 {
		goto cj
	}
	dA = h6
ck:
	h7 = Fn26659(m, bB, dA, bD)
	a = m.M
	aw = base.B2i32(h7 != 0)
m:
	h8 = Fn26647(m, i)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ia
	if aw&1 != 0 {
		bN = 5
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 20832700
	dB = 1
	bF = b + 432
	j = b + 364
	ib = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ib)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	bG = *(*int32)(unsafe.Add(a, uint32(b+356)))
	if bG == 0 {
		goto cl
	}
	id = int32(*(*uint16)(unsafe.Add(a, uint32(bG+16))))
	if id != 0 {
		goto cm
	}
	ig = 264
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bG
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ig)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 9
T:
	dC = 0
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+4)))
	if dD&1 != 0 {
		goto cn
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if dE&1 != 0 {
		ax = dC
		goto n
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	dF = base.I32_extend16_s(dD)
	if dF < 0 {
		goto co
	}
	bH = dF >> 5
cp:
	ij = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bI = base.I32_extend16_s(dE)
	if bI < 0 {
		goto cq
	}
	dG = bI >> 5
cr:
	if bH != dG {
		ax = dC
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bI&2 != 0 {
		goto cs
	}
	dH = ik
ct:
	il = Fn26659(m, bF, dH, bH)
	a = m.M
	ax = base.B2i32(il != 0)
n:
	im = Fn26647(m, j)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = io
	if ax&1 != 0 {
		bN = dB
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 20832718
	bJ = b + 432
	r = b + 364
	ip = 8
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(ip)
	*(*int32)(unsafe.Add(a, uint32(r))) = 24307284
	bK = *(*int32)(unsafe.Add(a, uint32(b+352)))
	if bK == 0 {
		goto cu
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(bK+14))))
	if ir != 0 {
		goto cv
	}
	it = 232
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bK
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(it)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 8
U:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+4)))
	if dI&1 != 0 {
		goto o
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if dJ&1 != 0 {
		goto o
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	dK = base.I32_extend16_s(dI)
	if dK < 0 {
		goto cw
	}
	bL = dK >> 5
cx:
	iv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = base.I32_extend16_s(dJ)
	if bM < 0 {
		goto cy
	}
	dL = bM >> 5
cz:
	if bL != dL {
		goto o
	}
	iw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bM&2 != 0 {
		goto cA
	}
	dM = iw
cB:
	ix = Fn26659(m, bJ, dM, bL)
	a = m.M
o:
	iy = Fn26647(m, r)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iA
	bN = dB
S:
	iB = Fn26647(m, b+432)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	aC = bN
	goto h
bJ:
	au = hA
	goto bK
bL:
	da = bj
	goto bM
bN:
	bm = da
	goto bO
bP:
	dc = au - bm
	if bk < dc {
		goto cC
	}
	dd = dc
cD:
	de = 0
	if de <= bk {
		goto cE
	}
	bn = de
cF:
	if bl&2 != 0 {
		goto cG
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if df != 0 {
		bo = bn
		bp = df
		goto M
	}
	goto bQ
cC:
	dd = bk
	goto cD
cE:
	bn = dd
	goto cF
cG:
	bo = bn
	bp = q + 14
	goto M
bR:
	hE = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(hE)
	goto N
bS:
	hG = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(hG)
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 20832734
	v = b + 432
	iG = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(iG)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24307284
	bO = *(*int32)(unsafe.Add(a, uint32(b+348)))
	if bO == 0 {
		goto cH
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(bO+8))))
	if iI != 0 {
		goto cI
	}
	iK = 136
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bO
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(iK)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 5
V:
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+500)))
	if dN&1 != 0 {
		goto cJ
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+436)))
	if dO&1 != 0 {
		goto p
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+504))
	dP = base.I32_extend16_s(dN)
	if dP < 0 {
		goto cK
	}
	bP = dP >> 5
cL:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+440))
	bQ = base.I32_extend16_s(dO)
	if bQ < 0 {
		goto cM
	}
	dQ = bQ >> 5
cN:
	if bP != dQ {
		goto p
	}
	dR = b + 496
	iO = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if bQ&2 != 0 {
		goto cO
	}
	dS = iO
cP:
	iP = *(*int32)(unsafe.Add(a, uint32(dR)+16))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+4)))
	if iQ&2 != 0 {
		goto cQ
	}
	dT = iP
cR:
	iR = Fn27942(m, dT, dS, bP<<1)
	a = m.M
	if iR == 0 {
		goto L
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 20832744
	bR = b + 496
	k = b + 364
	iS = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(iS)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24307284
	bS = *(*int32)(unsafe.Add(a, uint32(b+344)))
	if bS == 0 {
		goto cS
	}
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(bS+8))))
	if iU != 0 {
		goto cT
	}
	iW = 136
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bS
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(iW)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 5
W:
	dU = 0
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+4)))
	if dV&1 != 0 {
		goto cU
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if dW&1 != 0 {
		ay = dU
		goto q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	dX = base.I32_extend16_s(dV)
	if dX < 0 {
		goto cV
	}
	bT = dX >> 5
cW:
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bU = base.I32_extend16_s(dW)
	if bU < 0 {
		goto cX
	}
	dY = bU >> 5
cY:
	if bT != dY {
		ay = dU
		goto q
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bU&2 != 0 {
		goto cZ
	}
	dZ = i0
c0:
	i1 = Fn26659(m, bR, dZ, bT)
	a = m.M
	ay = base.B2i32(i1 != 0)
q:
	i2 = Fn26647(m, k)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i4
	i5 = Fn26647(m, v)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i7
	if ay&1 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 20832754
	d0 = 1
	bV = b + 496
	l = b + 432
	i8 = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(i8)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	bW = *(*int32)(unsafe.Add(a, uint32(b+340)))
	if bW == 0 {
		goto c1
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(bW+16))))
	if ja != 0 {
		goto c2
	}
	jc = 264
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bW
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(jc)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 9
X:
	d1 = 0
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(bV)+4)))
	if d2&1 != 0 {
		goto c3
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if d3&1 != 0 {
		az = d1
		goto r
	}
	je = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	d4 = base.I32_extend16_s(d2)
	if d4 < 0 {
		goto c4
	}
	bX = d4 >> 5
c5:
	jf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bY = base.I32_extend16_s(d3)
	if bY < 0 {
		goto c6
	}
	d5 = bY >> 5
c7:
	if bX != d5 {
		az = d1
		goto r
	}
	jg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bY&2 != 0 {
		goto c8
	}
	d6 = jg
c9:
	jh = Fn26659(m, bV, d6, bX)
	a = m.M
	az = base.B2i32(jh != 0)
r:
	if az&1 == 0 {
		goto da
	}
	el = d0
db:
	jI = Fn26647(m, l)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jK
	aC = el
	goto h
O:
	iD = Fn26647(m, u)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b)+428))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = iF
	goto P
bT:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+436)))
	dn = hI
	goto b2
bU:
	br = hJ
	goto bV
bW:
	dj = hK
	goto bX
bY:
	dl = cJ
	goto bZ
b0:
	dm = b + 502
	goto b1
b3:
	aC = 1
	goto h
b4:
	av = hV
	goto b5
b6:
	dp = bu
	goto b7
b8:
	bx = dp
	goto b9
ca:
	dr = av - bx
	if bv < dr {
		goto dc
	}
	ds = dr
dd:
	dt = 0
	if dt <= bv {
		goto de
	}
	by = dt
df:
	if bw&2 != 0 {
		goto dg
	}
	du = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if du != 0 {
		bz = by
		bA = du
		goto Q
	}
	goto cb
dc:
	ds = bv
	goto dd
de:
	by = ds
	goto df
dg:
	bz = by
	bA = q + 14
	goto Q
cc:
	hZ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(hZ)
	goto R
cd:
	h1 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(h1)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto R
ce:
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	aw = h3
	goto m
cf:
	bD = h4
	goto cg
ch:
	dz = h5
	goto ci
cj:
	dA = b + 370
	goto ck
cl:
	ic = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ic)
	goto T
cm:
	ie = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ie)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	goto T
cn:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ax = ih
	goto n
co:
	bH = ii
	goto cp
cq:
	dG = ij
	goto cr
cs:
	dH = b + 370
	goto ct
cu:
	iq = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(iq)
	goto U
cv:
	is = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(is)
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = 0
	goto U
cw:
	bL = iu
	goto cx
cy:
	dL = iv
	goto cz
cA:
	dM = b + 370
	goto cB
cH:
	iH = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(iH)
	goto V
cI:
	iJ = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(iJ)
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	goto V
cJ:
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+436)))
	if iL&1 == 0 {
		goto p
	}
	goto L
cK:
	bP = iM
	goto cL
cM:
	dQ = iN
	goto cN
cO:
	dS = cJ
	goto cP
cQ:
	dT = b + 502
	goto cR
cS:
	iT = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(iT)
	goto W
cT:
	iV = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(iV)
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	goto W
cU:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	ay = iX
	goto q
cV:
	bT = iY
	goto cW
cX:
	dY = iZ
	goto cY
cZ:
	dZ = b + 370
	goto c0
c1:
	i9 = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(i9)
	goto X
c2:
	jb = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(jb)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto X
c3:
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	az = jd
	goto r
c4:
	bX = je
	goto c5
c6:
	d5 = jf
	goto c7
c8:
	d6 = b + 438
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 20832772
	bZ = b + 496
	n = b + 364
	ji = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ji)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24307284
	b0 = *(*int32)(unsafe.Add(a, uint32(b+336)))
	if b0 == 0 {
		goto dh
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(b0+14))))
	if jk != 0 {
		goto di
	}
	jm = 232
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = b0
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(jm)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8
Y:
	d7 = 0
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+4)))
	if d8&1 != 0 {
		goto dj
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if d9&1 != 0 {
		aA = d7
		goto s
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	ea = base.I32_extend16_s(d8)
	if ea < 0 {
		goto dk
	}
	b1 = ea >> 5
dl:
	jp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b2 = base.I32_extend16_s(d9)
	if b2 < 0 {
		goto dm
	}
	eb = b2 >> 5
dn:
	if b1 != eb {
		aA = d7
		goto s
	}
	jq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if b2&2 != 0 {
		goto do
	}
	ec = jq
dp:
	jr = Fn26659(m, bZ, ec, b1)
	a = m.M
	aA = base.B2i32(jr != 0)
s:
	if aA&1 == 0 {
		goto dq
	}
	ek = d0
dr:
	jF = Fn26647(m, n)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jH
	el = ek
	goto db
dh:
	jj = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(jj)
	goto Y
di:
	jl = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(jl)
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	goto Y
dj:
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	aA = jn
	goto s
dk:
	b1 = jo
	goto dl
dm:
	eb = jp
	goto dn
do:
	ec = b + 370
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 20832788
	b3 = b + 496
	o = b + 272
	js = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(js)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24307284
	b4 = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if b4 == 0 {
		goto ds
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(b4+16))))
	if ju != 0 {
		goto dt
	}
	jw = 264
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b4
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(jw)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 9
Z:
	ed = 0
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+4)))
	if ee&1 != 0 {
		goto du
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if ef&1 != 0 {
		aB = ed
		goto t
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	eg = base.I32_extend16_s(ee)
	if eg < 0 {
		goto dv
	}
	b5 = eg >> 5
dw:
	jz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b6 = base.I32_extend16_s(ef)
	if b6 < 0 {
		goto dx
	}
	eh = b6 >> 5
dy:
	if b5 != eh {
		aB = ed
		goto t
	}
	jA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if b6&2 != 0 {
		goto dz
	}
	ei = jA
dA:
	jB = Fn26659(m, b3, ei, b5)
	a = m.M
	aB = base.B2i32(jB != 0)
t:
	jC = Fn26647(m, o)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jE
	if aB&1 != 0 {
		goto dB
	}
	ej = P
dC:
	ek = ej
	goto dr
ds:
	jt = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(jt)
	goto Z
dt:
	jv = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(jv)
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	goto Z
du:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	aB = jx
	goto t
dv:
	b5 = jy
	goto dw
dx:
	eh = jz
	goto dy
dz:
	ei = b + 278
	goto dA
dB:
	ej = 1
	goto dC
G:
	*(*int32)(unsafe.Add(a, uint32(at))) = ad
	goto a5
am:
	Fn2377(m, l0, 7, 8508998)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto an
ap:
	cc = 0
	et = Fn2559(m, cc, cc, l0, 1)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	if et == 0 {
		aG = cc
		goto ar
	}
	aF = et
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	goto at
dD:
	Fn2548(m)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	Fn2547(m)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(c) <= uint32(ce) {
		goto dF
	}
	if 44739243 <= uint32(c) {
		goto dE
	}
	eB = ce << 1
	if uint32(c) < uint32(eB) {
		goto dG
	}
	eC = c
dH:
	if 22369621 <= uint32(ce) {
		goto dI
	}
	aI = eC
dJ:
	if 44739243 <= uint32(aI) {
		goto dD
	}
	kl = Fn12113(m, aI*96)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	eD = 96
	cg = kl + H*eD
	eE = (c - H) * eD
	ch = cg
dK:
	kn = Fn23174(m, ch)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	eF = 96
	if kn+eF != cg+eE {
		ch = ch + eF
		goto dK
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = ai * -96
	eH = cg + eG
	if ai != 0 {
		goto dL
	}
	ci = ah
dM:
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	kM = base.I32_div_s(eE-eG, int32(96))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = kM
	if ci == 0 {
		goto e
	}
	Fn27978(m, ci)
	a = m.M
	goto e
dF:
	kg = *(*int32)(unsafe.Add(a, uint32(h)))
	ex = 96
	ey = kg + H*ex
	ez = ey + (c-H)*ex
	cf = ey
dN:
	kh = Fn23174(m, cf)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	eA = 96
	if kh+eA != ez {
		cf = cf + eA
		goto dN
	}
	kj = *(*int32)(unsafe.Add(a, uint32(h)))
	kk = base.I32_div_s(ez-kj, int32(96))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = kk
	goto e
dG:
	eC = eB
	goto dH
dI:
	aI = 44739242
	goto dJ
dL:
	eI = ai * 96
	aJ = 0
dO:
	kp = Fn23179(m, aJ+eH, ah+aJ)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	eJ = aJ + 96
	if eI != eJ {
		aJ = eJ
		goto dO
	}
	eK = ai & 3
	if eK != 0 {
		goto dP
	}
	eO = ah
dQ:
	if 3 <= uint32((ai-1)&134217727) {
		goto dR
	}
dS:
	kL = *(*int32)(unsafe.Add(a, uint32(h)))
	ci = kL
	goto dM
dP:
	aK = ah
	eL = eK
dT:
	kr = *(*int32)(unsafe.Add(a, uint32(aK)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.T0[ks].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	eM = aK + 96
	eN = eL - 1
	if eN != 0 {
		aK = eM
		eL = eN
		goto dT
	}
	eO = eM
	goto dQ
dR:
	I = eO
dU:
	kv = *(*int32)(unsafe.Add(a, uint32(I)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.T0[kw].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	eP = I + 96
	kz = *(*int32)(unsafe.Add(a, uint32(eP)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.T0[kA].(func(*base.Module, int32) int32)(m, eP)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	eQ = I + 192
	kD = *(*int32)(unsafe.Add(a, uint32(eQ)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.T0[kE].(func(*base.Module, int32) int32)(m, eQ)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	eR = I + 288
	kH = *(*int32)(unsafe.Add(a, uint32(eR)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.T0[kI].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	eS = I + 384
	if eS != ah+eI {
		I = eS
		goto dU
	}
	goto dS
dV:
	Fn2548(m)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn2547(m)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ck = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(c) <= uint32(ck) {
		goto dX
	}
	if 67108864 <= uint32(c) {
		goto dW
	}
	e3 = ck << 1
	if uint32(c) < uint32(e3) {
		goto dY
	}
	e4 = c
dZ:
	if 33554431 <= uint32(ck) {
		goto d0
	}
	aN = e4
d1:
	if 67108864 <= uint32(aN) {
		goto dV
	}
	cl = Fn12113(m, aN<<6)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	e5 = 6
	e6 = cl + z<<(uint(e5)%32)
	aO = e6
d2:
	kZ = 2
	*(*uint16)(unsafe.Add(a, uint32(aO+4))) = uint16(kZ)
	*(*int32)(unsafe.Add(a, uint32(aO))) = 24307284
	e7 = aO - -64
	if e7 != e6+(c-z)<<(uint(e5)%32) {
		aO = e7
		goto d2
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if z != 0 {
		goto d3
	}
	cn = aj
d4:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	fm = 6
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c << (uint(fm) % 32) >> (uint(fm) % 32)
	if cn == 0 {
		goto f
	}
	Fn27978(m, cn)
	a = m.M
	goto f
dX:
	kV = *(*int32)(unsafe.Add(a, uint32(p)))
	eZ = 6
	e0 = kV + z<<(uint(eZ)%32)
	e1 = e0 + (c-z)<<(uint(eZ)%32)
	aM = e0
d5:
	kW = 2
	*(*uint16)(unsafe.Add(a, uint32(aM+4))) = uint16(kW)
	*(*int32)(unsafe.Add(a, uint32(aM))) = 24307284
	e2 = aM - -64
	if e2 != e1 {
		aM = e2
		goto d5
	}
	kX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = (e1 - kX) >> 6
	goto f
dY:
	e4 = e3
	goto dZ
d0:
	aN = 67108863
	goto d1
d3:
	cm = z << 6
	aP = 0
d6:
	J = aP + cl
	B = aj + aP
	*(*int32)(unsafe.Add(a, uint32(J))) = 24307284
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(B)+4)))
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(aQ)
	if aQ&2 != 0 {
		goto d7
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k1
	if aQ < 0 {
		goto d8
	}
d9:
	k3 = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(k3)
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
u:
	fa = aP - -64
	if cm != fa {
		aP = fa
		goto d6
	}
	fb = cm + -64
	fc = (int32(uint32(fb)>>6) + 1) & 3
	if fc != 0 {
		goto ea
	}
	fh = aj
eb:
	if 192 <= uint32(fb) {
		goto ec
	}
ed:
	lo = *(*int32)(unsafe.Add(a, uint32(p)))
	cn = lo
	goto d4
d7:
	if J == B {
		goto u
	}
	e8 = aQ >> 5 << 1
	if e8 == 0 {
		goto u
	}
	e9 = 6
	base.MemoryCopy(m, J+e9, B+e9, e8)
	goto u
d8:
	k2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = k2
	goto d9
ea:
	aR = aj
	fd = fc << 6
ee:
	k4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.T0[k5].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	fe = -64
	ff = aR - fe
	fg = fd + fe
	if fg != 0 {
		aR = ff
		fd = fg
		goto ee
	}
	fh = ff
	goto eb
ec:
	K = fh
ef:
	k8 = *(*int32)(unsafe.Add(a, uint32(K)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.T0[k9].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	fi = K - -64
	lc = *(*int32)(unsafe.Add(a, uint32(fi)))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.T0[ld].(func(*base.Module, int32) int32)(m, fi)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	fj = K + 128
	lg = *(*int32)(unsafe.Add(a, uint32(fj)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.T0[lh].(func(*base.Module, int32) int32)(m, fj)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	fk = K + 192
	lk = *(*int32)(unsafe.Add(a, uint32(fk)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.T0[ll].(func(*base.Module, int32) int32)(m, fk)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	fl = K + 256
	if fl != aj+cm {
		K = fl
		goto ef
	}
	goto ed
ay:
	lw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	co = 0
	fv = co
	w = co
	C = lw
	aT = co
	fw = fu
eg:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if lx&4 != 0 {
		goto eh
	}
	ly = *(*int32)(unsafe.Add(a, uint32(C)+20))
	lz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ak = ly
	L = lz
	fx = aT
	fy = C + 24
ei:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	switch lA {
	case 0:
		N = w
		goto c
	default:
		e = C
	case 10:
		goto ej
	}
ek:
	lC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lC {
		goto aN
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	D = lD + w<<6
	lE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f = lE + w*96
	if ak == 0 {
		goto el
	}
	fK = ak + 16
	lW = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	lX = Fn2390(m, D, fK, lW, d)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lZ {
		goto em
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	cq = base.I32_extend16_s(fL)
	if fL&17 != 0 {
		cr = 0
		goto aa
	}
	if cq&2 != 0 {
		cr = D + 6
		goto aa
	}
	ma = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cr = ma
aa:
	mb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cq < 0 {
		goto en
	}
	fM = cq >> 5
eo:
	fN = Fn11250(m, s, cr, fM<<1)
	a = m.M
	if fN == 0 {
		goto v
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = mc
ep:
	md = *(*int32)(unsafe.Add(a, uint32(fO)))
	switch md {
	case 0:
		goto eq
	case 1:
		goto er
	case 2:
		goto es
	case 3:
		goto et
	default:
	case 5:
		goto eu
	case 6:
		goto v
	}
	Fn2377(m, l0, 1, 8810202)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
b:
	N = w + 1
c:
	fY = fw - 1
	if fY != 0 {
		fv = ak
		w = N
		C = fy
		aT = fx
		fw = fY
		goto eg
	}
	goto az
eh:
	ak = fv
	L = aT
	fx = aT + 1
	fy = C + 16
	goto ei
ej:
	lB = *(*int32)(unsafe.Add(a, uint32(C)))
	e = lB + 8
	goto ek
ab:
	if fT&255 == 6 {
		goto ev
	}
	fU = Fn11646(m, e)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	t = fU
	cs = fU
ew:
	X = Fn25405(m, 64)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = 2
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(m6)
	*(*int32)(unsafe.Add(a, uint32(X))) = 24307284
	fV = cs + 16
	m7 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	m8 = Fn2390(m, X, fV, m7, d)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	na = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < na {
		goto ex
	}
	Fn23177(m, f)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3
	if t == 0 {
		goto b
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if np&64 != 0 {
		goto b
	}
	nq = *(*int32)(unsafe.Add(a, uint32(t)))
	fX = nq - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fX
	if fX != 0 {
		goto b
	}
	Fn9438(m, t)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto b
ey:
	Fn23190(m, f, oJ)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto b
v:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch fQ - 1 {
	case 0, 1:
		goto ez
	case 2:
		goto eA
	case 3:
		goto eB
	case 4:
		goto eC
	case 5, 7:
		fT = fQ
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	W = Fn2391(m, D, b+496)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	fR = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W + fR
	mT = Fn11843(m, b+168, 0, 8838815, b+fR)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2377(m, l0, 1, mV)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if mX&64 != 0 {
		goto ac
	}
	mY = *(*int32)(unsafe.Add(a, uint32(W)))
	fS = mY - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = fS
	if fS != 0 {
		goto ac
	}
	Fn9438(m, W)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
ac:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9438(m, m0)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto b
eq:
	oJ = Fn2441(m, e, l0)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if mB <= 0 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 0
	V = Fn2391(m, D, b+496)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if V == 0 {
		N = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V + 16
	mD = Fn11843(m, b+168, 0, 8820244, b+48)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2377(m, l0, mF, mG)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if mI&64 != 0 {
		goto ad
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(V)))
	fP = mJ - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto ad
	}
	Fn9438(m, V)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
ad:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9438(m, mL)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	N = w
	goto c
eu:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ms - 4 {
	case 0:
		goto eD
	case 1:
		goto eE
	default:
	}
	mx = Fn11633(m, e, 0)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	Fn23189(m, f, base.I64_extend_i32_s(mx))
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto b
es:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch mj - 4 {
	case 0:
		goto eF
	case 1:
		goto eG
	default:
	}
	mp = Fn11633(m, e, 0)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	Fn23188(m, f, mp)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto b
er:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if mf == 5 {
		goto eH
	}
	oI = Fn11645(m, e)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	Fn23187(m, f, oI)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto b
et:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	fT = me
	goto ab
el:
	if L < 0 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	fz = b + 496
	lG = Fn9109(m, fz, 16, 8433155, b - -64)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	fA = Fn26638(m, b+168, fz, lG)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	fB = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fC = int32(*(*int16)(unsafe.Add(a, uint32(b)+172)))
	if fC < fB {
		goto eJ
	}
	fD = fC >> 5
eK:
	lK = Fn26686(m, D, fA, fB, fD)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = Fn26647(m, fA)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	fE = 0
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if lO&4 != 0 {
		goto eL
	}
	fG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+(lS|L)<<2)))
	if fH == -1 {
		cp = fE
		goto w
	}
	fI = fH
eM:
	aU = fI + fG
	lT = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if lT != L {
		goto ae
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if lU != 0 {
		goto ae
	}
	aV = aU
af:
	if aV == 0 {
		goto v
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aV)))
	fO = lV
	goto ep
eI:
	Fn2377(m, l0, 1, 8407771)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	N = w
	goto c
eJ:
	fD = lJ
	goto eK
w:
	aV = cp
	goto af
eL:
	lP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(L) < uint32(lP) {
		goto eN
	}
eO:
	aV = 0
	goto af
eN:
	lQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fF = lQ + L<<4
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+8)))
	if lR != 0 {
		cp = fF
		goto w
	}
	goto eO
eP:
	cp = fE
	goto w
ae:
	fJ = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if fJ != -1 {
		fI = fJ
		goto eM
	}
	goto eP
em:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fK
	l3 = Fn11843(m, b+168, 0, 9264656, b+80)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2377(m, l0, l5, l6)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9438(m, l8)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	N = w
	goto c
en:
	fM = mb
	goto eo
eH:
	oH = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn23187(m, f, oH)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto b
eF:
	mn = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn23188(m, f, mn)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto b
eG:
	cB = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_gt(cB, float64(2.147483647e+09))|base.F64_lt(cB, float64(-2.147483648e+09)) != 0 {
		goto eQ
	}
	Fn23188(m, f, base.I32_trunc_sat_f64_s(cB))
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	goto b
eQ:
	Fn2377(m, l0, 1, 8463708)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	Fn23188(m, f, 0)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto b
eD:
	oF = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	Fn23189(m, f, oF)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto b
eE:
	gv = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_gt(base.F64_abs(gv), float64(9.223372036854776e+18)) != 0 {
		goto eR
	}
	Fn23189(m, f, base.I64_trunc_sat_f64_s(gv))
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto b
eR:
	Fn2377(m, l0, 1, 8463634)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	Fn23189(m, f, 0)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto b
eA:
	Fn23189(m, f, 1)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto b
ez:
	Fn23189(m, f, 0)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto b
eB:
	oG = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	Fn23189(m, f, oG)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto b
eC:
	oK = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn23187(m, f, oK)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	goto b
ev:
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 0
	cs = m3
	goto ew
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fV
	nb = Fn11843(m, b+168, 0, 9264730, b+32)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if t == 0 {
		goto x
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if nd&64 != 0 {
		goto x
	}
	ne = *(*int32)(unsafe.Add(a, uint32(t)))
	fW = ne - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		goto x
	}
	Fn9438(m, t)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
x:
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2377(m, l0, ng, nh)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9438(m, nj)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = *(*int32)(unsafe.Add(a, uint32(X)))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	m.T0[nm].(func(*base.Module, int32))(m, X)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	N = w
	goto c
aB:
	f1 = fZ
	goto aC
aD:
	f2 = nv
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 24307336
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 8
	Fn23470(m, cD, aW, aW, f2, f1, c, E, aW, d)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	goto aG
aH:
	Fn2377(m, l0, f3, 8923256)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto D
aI:
	ct = nB
	goto aJ
aK:
	al = nE
	goto aL
aM:
	if aX < 0 {
		goto ag
	}
	if aY&1 != 0 {
		goto ag
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f6)))
	if aX == 0 {
		goto ah
	}
	if Y != 0 {
		goto ah
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto C
ah:
	if al <= 0 {
		aZ = Y
		goto y
	}
	if aX < al {
		aZ = Y
		goto y
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if aY&2 != 0 {
		goto eS
	}
	cv = nG
eT:
	if cv == Y {
		aZ = Y
		goto y
	}
	Fn26902(m, Y, cv, al)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(f6)))
	aZ = nH
y:
	nI = Fn26906(m, aZ, aX, al, d)
	a = m.M
	goto C
eS:
	cv = b + 174
	goto eT
aO:
	f9 = 6
	ga = f8 << (uint(f9) % 32)
	cw = ga + -64
	gb = (int32(uint32(cw)>>(uint(f9)%32)) + 1) & 3
	if gb == 0 {
		goto eU
	}
	a0 = O + cw
	gc = gb << 6
eV:
	nO = *(*int32)(unsafe.Add(a, uint32(a0)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.T0[nP].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	gd = -64
	ge = a0 + gd
	gf = gc + gd
	if gf != 0 {
		a0 = ge
		gc = gf
		goto eV
	}
	gg = ge - -64
eW:
	if 192 <= uint32(cw) {
		goto eX
	}
eY:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cx = n8
	goto aP
eU:
	gg = ga + O
	goto eW
eX:
	F = gg - 256
eZ:
	gh = F + 192
	nS = *(*int32)(unsafe.Add(a, uint32(gh)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.T0[nT].(func(*base.Module, int32) int32)(m, gh)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	gi = F + 128
	nW = *(*int32)(unsafe.Add(a, uint32(gi)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.T0[nX].(func(*base.Module, int32) int32)(m, gi)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	gj = F - -64
	n0 = *(*int32)(unsafe.Add(a, uint32(gj)))
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.T0[n1].(func(*base.Module, int32) int32)(m, gj)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(F)))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.T0[n5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if F != O {
		F = F - 256
		goto eZ
	}
	goto eY
aQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a1 != 0 {
		goto e0
	}
	cy = Z
e1:
	ou = base.I32_div_s(Z-cy, int32(96))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ou
	Fn27978(m, cy)
	a = m.M
	goto aR
e0:
	gk = a1 * 96
	gl = a1 & 3
	if gl != 0 {
		goto e2
	}
	gq = gk + Z
e3:
	if 3 <= uint32((a1-1)&134217727) {
		goto e4
	}
e5:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cy = ot
	goto e1
e2:
	a2 = gk + Z - 96
	gm = gl
e6:
	n9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.T0[oa].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	gn = a2 - 96
	gp = gm - 1
	if gp != 0 {
		a2 = gn
		gm = gp
		goto e6
	}
	gq = gn + 96
	goto e3
e4:
	G = gq - 384
e7:
	gr = G + 288
	od = *(*int32)(unsafe.Add(a, uint32(gr)))
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.T0[oe].(func(*base.Module, int32) int32)(m, gr)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	gs = G + 192
	oh = *(*int32)(unsafe.Add(a, uint32(gs)))
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.T0[oi].(func(*base.Module, int32) int32)(m, gs)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	gt = G + 96
	ol = *(*int32)(unsafe.Add(a, uint32(gt)))
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.T0[om].(func(*base.Module, int32) int32)(m, gt)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(G)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.T0[oq].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	if G != Z {
		G = G - 384
		goto e7
	}
	goto e5
aS:
	if cz != 0 {
		goto e8
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto E
e8:
	Fn9438(m, cz)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	goto e9
aT:
	Fn2379(m, l0, 9163981)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto E
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aV, fT, w, aW, fU, aX, h, g, k, W, b, c, l, fV, i, fW int32
	var aY, aZ, c1, x, c2, c3, c4, c5, fX, a0, fY, c6, c7, fZ, am, f0 int32
	var G, c8, c9, da, a1, a2, db, t, dc, dd, de, df, f1, a3, f2, dg int32
	var dh, f3, a4, di, an, f4, H, dj, dk, dl, a5, a6, dm, u, dn, do int32
	var dp, dq, f5, a7, f6, dr, ds, f7, a8, dt, ao, f8, I, du, dv, dw int32
	var ap, a9, aq, e, dx, dy, dz, dA, f9, ba, ga, dB, dC, gb, bb, dD int32
	var ar, gc, bc, dE, dF, dG, gd, dH, dI, ge, dJ, dK, dL, dM, gf, bd int32
	var gg, dN, dO, gh, dP, as, gi, y, be, bf, dQ, bg, gj, gk, bh, bi int32
	var bj, bk, dR, bl, gl, gm, bm, bn, X, dS, dT, bo, Y, z, dU, dV int32
	var dW, dX, gn, bp, gp, dY, dZ, gq, O, bq, d0, d1, d2, br, d3, d4 int32
	var bs, gr, d5, d6, at, d7, d8, au, d9, av, aw, ea, eb, ec, P, ax int32
	var ed, Z, Q, aa, B, A, J, E, R, ay, S, K, d, bt, ee, az int32
	var bu, bv, ef, bw, gs, gt, bx, by, bz, bA, eg, bB, gu, gv, bC, bD int32
	var bE, eh, ei, ej, gw, ek, el, gx, em, en, eo, ep, gy, bF, gz, eq int32
	var er, gA, es, bG, aA, bH, bI, et, bJ, gB, gC, bK, bL, bM, bN, eu int32
	var bO, gD, gE, bP, bQ, ev, ew, bR, aB, bS, bT, ex, bU, gF, gG, bV int32
	var bW, bX, bY, ey, bZ, gH, gI, b0, b1, ez, gJ, gK, gL, gM, gN, eA int32
	var eB, eC, eD, gO, b2, gP, eE, eF, gQ, b3, eG, eH, C, b4, eI, eJ int32
	var eK, b5, eL, eM, b6, gR, eN, eO, aC, eP, eQ, aD, eR, aE, aF, eS int32
	var eT, eU, D, ab, b7, b8, eV, b9, gS, gT, ca, cb, cc, cd, eW, ce int32
	var gU, gV, cf, cg, ac, ad, ae, af, ag, ah, ai, aj, aG, aH, eX, ch int32
	var ak, v, eY, eZ, e0, e1, gW, ci, gX, e2, e3, gY, cj, e4, T, ck int32
	var e5, e6, e7, cl, e8, e9, cm, gZ, fa, fb, aI, fc, fd, aJ, fe, aK int32
	var aL, ff, fg, fh, U, aM, fi, fj, L, V, s, cn, fk, aN, co, cp int32
	var fl, cq, g0, g1, cr, cs, ct, cu, fm, cv, g2, g3, cw, cx, cy, aO int32
	var cz, cA, fn, cB, g4, g5, cC, cD, cE, cF, fo, cG, g6, g7, cH, cI int32
	var fp, fq, cJ, aP, cK, cL, fr, cM, g8, g9, cN, cO, cP, cQ, fs, cR int32
	var ha, hb, cS, cT, ft, hc, hd, he, hf, hg, fu, fv, fw, fx, hh, cU int32
	var hi, fy, fz, hj, cV, fA, fB, N, cW, fC, fD, fE, fF, cX, fG, cY int32
	var hk, fH, fI, fJ, aQ, fK, aR, fL, aS, aT, fM, fN, fO, al, aU, fP int32
	var o, p, j, n, f, q, r, fQ, hl, hm, hn, ho, hp, hq, F, fR int32
	var cZ, c0, fS, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	aV = 0
	fT = m.G0
	w = fT - 1088
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+1084)) = l2
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = 0
	aW = Fn9485(m, l2+18)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = aW
	aX = aW + 16
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l2 + aX + 1
	if l2 != 0 {
		goto y
	}
	F = aW
	fR = l4
	cZ = aX
	c0 = w
z:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = fS
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cZ - F - 16
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(fS)
	if fR != 22730240 {
		goto p
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c0)+32))
	if hr == 4 {
		goto p
	}
	hs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hs | 512
p:
	m.G0 = c0 + 1088
	return F
k:
	return 0
y:
	h = l0
	g = l3
	k = l4
	W = aV
	b = w
	c = base.B2i32(l3 == 22724080)
	l = aV
A:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	i = m.T0[fV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+40, b+1084, b+816, 64, b+44)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto k
	}
	switch h - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	default:
	}
	if i != 0 {
		goto I
	}
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
a:
	fQ = f + 48
	hl = *(*int32)(unsafe.Add(a, uint32(f)+1084))
	hm = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.T0[hm].(func(*base.Module, int32, int32, int32, int32))(m, fQ, (n-fQ)>>2, f+12, base.B2i32(hl == 0))
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto k
	}
	ho = *(*int32)(unsafe.Add(a, uint32(f)+1084))
	if ho != 0 {
		h = o
		g = p
		k = j
		W = n
		b = f
		c = q
		l = r
		goto A
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(f)+36))
	F = hq
	fR = j
	cZ = hp
	c0 = f
	goto z
J:
	fj = W - 4
	L = b + 48
	V = 0
K:
	s = *(*int32)(unsafe.Add(a, uint32(b+816+V<<2)))
	if 16777215 < uint32(s) {
		al = s
		goto l
	}
	if s != 931 {
		goto e
	}
	if V != 0 {
		goto L
	}
M:
	if W == 0 {
		goto e
	}
	if uint32(fj) < uint32(L) {
		goto e
	}
	cy = fj
N:
	aO = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = 9684
	cA = 10009
O:
	fn = int32(uint32(cz+cA) >> 1)
	cB = fn & 2147483646
	g4 = *(*int32)(unsafe.Add(a, uint32(fn<<2|4)+uint32(_consts[20])))
	if uint32(g4) < uint32(aO) {
		goto P
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[20])))
	if uint32(g5) <= uint32(aO) {
		goto q
	}
	cC = cz
	cD = cB - 2
Q:
	if cC <= cD {
		cz = cC
		cA = cD
		goto O
	}
	cE = 10010
	cF = 10945
R:
	fo = int32(uint32(cE+cF) >> 1)
	cG = fo & 2147483646
	g6 = *(*int32)(unsafe.Add(a, uint32(fo<<2|4)+uint32(_consts[20])))
	if uint32(g6) < uint32(aO) {
		goto S
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cG<<2)+uint32(_consts[20])))
	if uint32(g7) <= uint32(aO) {
		goto T
	}
	cH = cE
	cI = cG - 2
U:
	if cH <= cI {
		cE = cH
		cF = cI
		goto R
	}
e:
	if uint32(s) <= 191 {
		goto V
	}
	fx = int32(uint32(s)>>16) ^ s
	hh = base.I32_rem_u_s(fx*73244475, int32(838))
	cU = int32(*(*int16)(unsafe.Add(a, uint32(hh<<1)+uint32(_consts[21]))))
	if cU <= 0 {
		goto W
	}
	hi = base.I32_rem_u_s((cU^fx)*73244475, int32(1508))
	fy = hi
X:
	fz = fy << 3
	hj = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[22])))
	if hj != s {
		N = s
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[23])))
	if cV == -1 {
		N = s
		goto r
	}
	if s == 304 {
		goto Y
	}
	fA = cV
Z:
	if c != 0 {
		goto aa
	}
	fB = cV
ab:
	N = fB
r:
	if uint32(N) < 16777216 {
		al = N
		goto l
	}
	cW = int32(uint32(N) >> 24)
	fC = N&16777215<<2 + 22008000
	fD = cW & 7
	if fD != 0 {
		goto ac
	}
	fJ = fC
	aQ = L
	fK = cW
ad:
	if uint32(cW-1) < 7 {
		aU = aQ
		goto s
	}
	aR = 0
	fL = fK
ae:
	aS = aR + aQ
	aT = aR + fJ
	hF = *(*int64)(unsafe.Add(a, uint32(aT+28)))
	*(*int64)(unsafe.Add(a, uint32(aS+24))) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(aT+20)))
	*(*int64)(unsafe.Add(a, uint32(aS+16))) = hG
	fM = 8
	hH = *(*int64)(unsafe.Add(a, uint32(aT+12)))
	*(*int64)(unsafe.Add(a, uint32(aS+fM))) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(aT+4)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = hI
	fN = aR + 32
	fO = fL - fM
	if fO != 0 {
		aR = fN
		fL = fO
		goto ae
	}
	aU = fN + aQ
s:
	fP = V + 1
	if fP != i {
		L = aU
		V = fP
		goto K
	}
	o = h
	p = g
	j = k
	n = aU
	f = b
	q = c
	r = l
	goto a
af:
	ch = 0
	ak = b + 48
ag:
	v = *(*int32)(unsafe.Add(a, uint32(b+816+ch<<2)))
	if 16777215 < uint32(v) {
		U = v
		goto f
	}
	if uint32(v) <= 180 {
		goto ah
	}
	e1 = int32(uint32(v)>>16) ^ v
	gW = base.I32_rem_u_s(e1*73244475, int32(308))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(gW<<1)+uint32(_consts[24]))))
	if ci <= 0 {
		goto ai
	}
	gX = base.I32_rem_u_s((ci^e1)*73244475, int32(1606))
	e2 = gX
aj:
	e3 = e2 << 3
	gY = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[25])))
	if gY != v {
		U = v
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[26])))
	if cj == -1 {
		U = v
		goto f
	}
	if v == 304 {
		goto ak
	}
	e4 = cj
al:
	if c != 0 {
		goto am
	}
	T = cj
an:
	if uint32(T) < 16777216 {
		U = T
		goto f
	}
	ck = int32(uint32(T) >> 24)
	e5 = T&16777215<<2 + 22008000
	e6 = ck & 7
	if e6 != 0 {
		goto ao
	}
	aI = ak
	fc = e5
	fd = ck
ap:
	if uint32(ck-1) < 7 {
		aM = aI
		goto t
	}
	aJ = 0
	fe = fd
aq:
	aK = aJ + aI
	aL = aJ + fc
	hB = *(*int64)(unsafe.Add(a, uint32(aL+28)))
	*(*int64)(unsafe.Add(a, uint32(aK+24))) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(aL+20)))
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = hC
	ff = 8
	hD = *(*int64)(unsafe.Add(a, uint32(aL+12)))
	*(*int64)(unsafe.Add(a, uint32(aK+ff))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(aL+4)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = hE
	fg = aJ + 32
	fh = fe - ff
	if fh != 0 {
		aJ = fg
		fe = fh
		goto aq
	}
	aM = fg + aI
t:
	fi = ch + 1
	if fi != i {
		ch = fi
		ak = aM
		goto ag
	}
	o = h
	p = g
	j = k
	n = aM
	f = b
	q = c
	r = l
	goto a
ar:
	Z = h
	Q = g
	aa = k
	B = b + 48
	A = b
	J = i
	E = c
	R = 0
	ay = l
	S = W
	K = W - 4
as:
	d = *(*int32)(unsafe.Add(a, uint32(A+816+R<<2)))
	if 16777216 <= uint32(d) {
		goto at
	}
	if ay != 0 {
		goto au
	}
	bE = int32(uint32(d)>>16) ^ d
	eh = bE * 73244475
	ei = base.I32_rem_u_s(eh, int32(40))
	ej = int32(*(*int16)(unsafe.Add(a, uint32(ei<<1)+uint32(_consts[27]))))
	if int64(1)<<(uint(base.I64_extend_i32_u(ei))%64)&602940739091 != 0 {
		goto av
	}
	gw = base.I32_rem_u_s((ej^bE)*73244475, int32(136))
	ek = gw
aw:
	el = ek << 3
	gx = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[28])))
	if d == gx {
		goto ax
	}
ay:
	if uint32(d) <= 180 {
		goto az
	}
	gy = base.I32_rem_u_s(eh, int32(306))
	bF = int32(*(*int16)(unsafe.Add(a, uint32(gy<<1)+uint32(_consts[29]))))
	if bF <= 0 {
		goto aA
	}
	gz = base.I32_rem_u_s((bF^bE)*73244475, int32(1601))
	eq = gz
aB:
	er = eq << 3
	gA = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[30])))
	if gA != d {
		D = d
		goto c
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[31])))
	if es == -1 {
		D = d
		goto c
	}
	C = es
m:
	if uint32(C) < 16777216 {
		goto aC
	}
	b4 = int32(uint32(C) >> 24)
	eI = C&16777215<<2 + 22008000
	eJ = b4 & 7
	if eJ != 0 {
		goto aD
	}
	aC = B
	eP = eI
	eQ = b4
aE:
	if uint32(b4-1) < 7 {
		ab = aC
		goto u
	}
	aD = 0
	eR = eQ
aF:
	aE = aD + aC
	aF = aD + eP
	hx = *(*int64)(unsafe.Add(a, uint32(aF+28)))
	*(*int64)(unsafe.Add(a, uint32(aE+24))) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(aF+20)))
	*(*int64)(unsafe.Add(a, uint32(aE+16))) = hy
	eS = 8
	hz = *(*int64)(unsafe.Add(a, uint32(aF+12)))
	*(*int64)(unsafe.Add(a, uint32(aE+eS))) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(aF+4)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = hA
	eT = aD + 32
	eU = eR - eS
	if eU != 0 {
		aD = eT
		eR = eU
		goto aF
	}
	ab = eT + aC
u:
	b7 = 10010
	b8 = 10945
aG:
	eV = int32(uint32(b7+b8) >> 1)
	b9 = eV & 2147483646
	gS = *(*int32)(unsafe.Add(a, uint32(eV<<2|4)+uint32(_consts[20])))
	if uint32(gS) < uint32(d) {
		goto aH
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b9<<2)+uint32(_consts[20])))
	if uint32(gT) <= uint32(d) {
		ac = Z
		ad = Q
		ae = aa
		af = ab
		ag = A
		ah = J
		ai = E
		aj = ay
		aG = S
		aH = K
		goto n
	}
	ca = b7
	cb = b9 - 2
aI:
	if ca <= cb {
		b7 = ca
		b8 = cb
		goto aG
	}
	cc = 9684
	cd = 10009
aJ:
	eW = int32(uint32(cc+cd) >> 1)
	ce = eW & 2147483646
	gU = *(*int32)(unsafe.Add(a, uint32(eW<<2|4)+uint32(_consts[20])))
	if uint32(gU) < uint32(d) {
		goto aK
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ce<<2)+uint32(_consts[20])))
	if uint32(gV) <= uint32(d) {
		goto aL
	}
	cf = cc
	cg = ce - 2
aM:
	if cf <= cg {
		cc = cf
		cd = cg
		goto aJ
	}
	ac = Z
	ad = Q
	ae = aa
	af = ab
	ag = A
	ah = J
	ai = E
	aj = 0
	aG = S
	aH = K
n:
	eX = R + 1
	if eX != ah {
		Z = ac
		Q = ad
		aa = ae
		B = af
		A = ag
		J = ah
		E = ai
		R = eX
		ay = aj
		S = aG
		K = aH
		goto as
	}
	o = ac
	p = ad
	j = ae
	n = af
	f = ag
	q = ai
	r = aj
	goto a
I:
	bo = 0
	Y = b + 48
aN:
	z = *(*int32)(unsafe.Add(a, uint32(b+816+bo<<2)))
	if 16777215 < uint32(z) {
		P = z
		goto g
	}
	if uint32(z) <= 180 {
		goto aO
	}
	dX = int32(uint32(z)>>16) ^ z
	gn = base.I32_rem_u_s(dX*73244475, int32(306))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(gn<<1)+uint32(_consts[29]))))
	if bp <= 0 {
		goto aP
	}
	gp = base.I32_rem_u_s((bp^dX)*73244475, int32(1601))
	dY = gp
aQ:
	dZ = dY << 3
	gq = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[30])))
	if gq != z {
		P = z
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[31])))
	if O == -1 {
		P = z
		goto g
	}
	if uint32(O) < 16777216 {
		P = O
		goto g
	}
	bq = int32(uint32(O) >> 24)
	d0 = O&16777215<<2 + 22008000
	d1 = bq & 7
	if d1 != 0 {
		goto aR
	}
	at = Y
	d7 = d0
	d8 = bq
aS:
	if uint32(bq-1) < 7 {
		ax = at
		goto v
	}
	au = 0
	d9 = d8
aT:
	av = au + at
	aw = au + d7
	ht = *(*int64)(unsafe.Add(a, uint32(aw+28)))
	*(*int64)(unsafe.Add(a, uint32(av+24))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(aw+20)))
	*(*int64)(unsafe.Add(a, uint32(av+16))) = hu
	ea = 8
	hv = *(*int64)(unsafe.Add(a, uint32(aw+12)))
	*(*int64)(unsafe.Add(a, uint32(av+ea))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(aw+4)))
	*(*int64)(unsafe.Add(a, uint32(av))) = hw
	eb = au + 32
	ec = d9 - ea
	if ec != 0 {
		au = eb
		d9 = ec
		goto aT
	}
	ax = eb + at
v:
	ed = bo + 1
	if ed != i {
		bo = ed
		Y = ax
		goto aN
	}
	o = h
	p = g
	j = k
	n = ax
	f = b
	q = c
	r = l
	goto a
aU:
	ap = b + 48
	a9 = 0
	aq = l
aV:
	e = *(*int32)(unsafe.Add(a, uint32(b+816+a9<<2)))
	if 16777216 <= uint32(e) {
		goto aW
	}
	if aq != 0 {
		goto aX
	}
	bc = int32(uint32(e)>>16) ^ e
	dE = bc * 73244475
	dF = base.I32_rem_u_s(dE, int32(40))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(dF<<1)+uint32(_consts[27]))))
	if int64(1)<<(uint(base.I64_extend_i32_u(dF))%64)&602940739091 != 0 {
		goto aY
	}
	gd = base.I32_rem_u_s((dG^bc)*73244475, int32(136))
	dH = gd
aZ:
	dI = dH << 3
	ge = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[28])))
	if e == ge {
		goto a0
	}
a1:
	if uint32(e) <= 180 {
		goto a2
	}
	gf = base.I32_rem_u_s(dE, int32(306))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(gf<<1)+uint32(_consts[29]))))
	if bd <= 0 {
		goto a3
	}
	gg = base.I32_rem_u_s((bd^bc)*73244475, int32(1601))
	dN = gg
a4:
	dO = dN << 3
	gh = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[30])))
	if gh != e {
		y = e
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[31])))
	if dP == -1 {
		y = e
		goto b
	}
	as = dP
a5:
	if uint32(as) < 16777216 {
		goto a6
	}
	gi = *(*int32)(unsafe.Add(a, uint32(as&16777215<<2)+uint32(_consts[32])))
	y = gi
b:
	*(*int32)(unsafe.Add(a, uint32(ap))) = y
	be = 10010
	bf = 10945
a7:
	dQ = int32(uint32(be+bf) >> 1)
	bg = dQ & 2147483646
	gj = *(*int32)(unsafe.Add(a, uint32(dQ<<2|4)+uint32(_consts[20])))
	if uint32(gj) < uint32(e) {
		goto a8
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[20])))
	if uint32(gk) <= uint32(e) {
		X = aq
		goto o
	}
	bh = be
	bi = bg - 2
a9:
	if bh <= bi {
		be = bh
		bf = bi
		goto a7
	}
	bj = 9684
	bk = 10009
ba:
	dR = int32(uint32(bj+bk) >> 1)
	bl = dR & 2147483646
	gl = *(*int32)(unsafe.Add(a, uint32(dR<<2|4)+uint32(_consts[20])))
	if uint32(gl) < uint32(e) {
		goto bb
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bl<<2)+uint32(_consts[20])))
	if uint32(gm) <= uint32(e) {
		goto bc
	}
	bm = bj
	bn = bl - 2
bd:
	if bm <= bn {
		bj = bm
		bk = bn
		goto ba
	}
	X = 0
o:
	dS = ap + 4
	dT = a9 + 1
	if dT != i {
		ap = dS
		a9 = dT
		aq = X
		goto aV
	}
	o = h
	p = g
	j = k
	n = dS
	f = b
	q = c
	r = X
	goto a
be:
	a5 = b + 816
	a6 = b + 48
	dm = i
bf:
	u = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 16777215 < uint32(u) {
		I = u
		goto h
	}
	if uint32(u) <= 180 {
		goto bg
	}
	dq = int32(uint32(u)>>16) ^ u
	f5 = base.I32_rem_u_s(dq*73244475, int32(308))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(f5<<1)+uint32(_consts[24]))))
	if a7 <= 0 {
		goto bh
	}
	f6 = base.I32_rem_u_s((a7^dq)*73244475, int32(1606))
	dr = f6
bi:
	ds = dr << 3
	f7 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[25])))
	if f7 != u {
		I = u
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[26])))
	if a8 == -1 {
		I = u
		goto h
	}
	if u == 304 {
		goto bj
	}
	dt = a8
bk:
	if c != 0 {
		goto bl
	}
	ao = a8
bm:
	if uint32(ao) < 16777216 {
		I = ao
		goto h
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ao&16777215<<2)+uint32(_consts[32])))
	I = f8
h:
	*(*int32)(unsafe.Add(a, uint32(a6))) = I
	du = 4
	dv = a6 + du
	dw = dm - 1
	if dw != 0 {
		a5 = a5 + du
		a6 = dv
		dm = dw
		goto bf
	}
	o = h
	p = g
	j = k
	n = dv
	f = b
	q = c
	r = l
	goto a
bn:
	a1 = b + 816
	a2 = b + 48
	db = i
bo:
	t = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 16777215 < uint32(t) {
		H = t
		goto i
	}
	if uint32(t) <= 191 {
		goto bp
	}
	df = int32(uint32(t)>>16) ^ t
	f1 = base.I32_rem_u_s(df*73244475, int32(838))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(f1<<1)+uint32(_consts[21]))))
	if a3 <= 0 {
		goto bq
	}
	f2 = base.I32_rem_u_s((a3^df)*73244475, int32(1508))
	dg = f2
br:
	dh = dg << 3
	f3 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[22])))
	if f3 != t {
		H = t
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[23])))
	if a4 == -1 {
		H = t
		goto i
	}
	if t == 304 {
		goto bs
	}
	di = a4
bt:
	if c != 0 {
		goto bu
	}
	an = a4
bv:
	if uint32(an) < 16777216 {
		H = an
		goto i
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(an&16777215<<2)+uint32(_consts[32])))
	H = f4
i:
	*(*int32)(unsafe.Add(a, uint32(a2))) = H
	dj = 4
	dk = a2 + dj
	dl = db - 1
	if dl != 0 {
		a1 = a1 + dj
		a2 = dk
		db = dl
		goto bo
	}
	o = h
	p = g
	j = k
	n = dk
	f = b
	q = c
	r = l
	goto a
E:
	if i == 0 {
		goto bw
	}
	aY = b + 816
	aZ = b + 48
	c1 = i
bx:
	x = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 16777215 < uint32(x) {
		G = x
		goto j
	}
	if uint32(x) <= 180 {
		goto by
	}
	c5 = int32(uint32(x)>>16) ^ x
	fX = base.I32_rem_u_s(c5*73244475, int32(306))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(fX<<1)+uint32(_consts[29]))))
	if a0 <= 0 {
		goto bz
	}
	fY = base.I32_rem_u_s((a0^c5)*73244475, int32(1601))
	c6 = fY
bA:
	c7 = c6 << 3
	fZ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[30])))
	if fZ != x {
		G = x
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[31])))
	if am == -1 {
		G = x
		goto j
	}
	if uint32(am) < 16777216 {
		G = am
		goto j
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am&16777215<<2)+uint32(_consts[32])))
	G = f0
j:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = G
	c8 = 4
	c9 = aZ + c8
	da = c1 - 1
	if da != 0 {
		aY = aY + c8
		aZ = c9
		c1 = da
		goto bx
	}
	o = h
	p = g
	j = k
	n = c9
	f = b
	q = c
	r = l
	goto a
F:
	if i != 0 {
		goto bn
	}
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
	goto a
H:
	if i != 0 {
		goto be
	}
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
	goto a
G:
	if i != 0 {
		goto aU
	}
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
	goto a
B:
	if i != 0 {
		goto J
	}
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
	goto a
D:
	if i != 0 {
		goto af
	}
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
	goto a
C:
	if i != 0 {
		goto ar
	}
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
	goto a
bw:
	o = h
	p = g
	j = k
	n = b + 48
	f = b
	q = c
	r = l
	goto a
by:
	if 25 < uint32(x-97) {
		G = x
		goto j
	}
	c2 = x - 32
	if x == 105 {
		goto bB
	}
	c3 = c2
bC:
	if c != 0 {
		goto bD
	}
	c4 = c2
bE:
	G = c4
	goto j
bB:
	c3 = 304
	goto bC
bD:
	c4 = c3
	goto bE
bz:
	c6 = 0 - a0
	goto bA
bp:
	if 25 < uint32(t-65) {
		H = t
		goto i
	}
	dc = t | 32
	if t == 73 {
		goto bF
	}
	dd = dc
bG:
	if c != 0 {
		goto bH
	}
	de = dc
bI:
	H = de
	goto i
bF:
	dd = 305
	goto bG
bH:
	de = dd
	goto bI
bq:
	dg = 0 - a3
	goto br
bs:
	di = 105
	goto bt
bu:
	an = di
	goto bv
bg:
	if 25 < uint32(u-65) {
		I = u
		goto h
	}
	dn = u | 32
	if u == 73 {
		goto bJ
	}
	do = dn
bK:
	if c != 0 {
		goto bL
	}
	dp = dn
bM:
	I = dp
	goto h
bJ:
	do = 305
	goto bK
bL:
	dp = do
	goto bM
bh:
	dr = 0 - a7
	goto bi
bj:
	dt = 105
	goto bk
bl:
	ao = dt
	goto bm
aW:
	*(*int32)(unsafe.Add(a, uint32(ap))) = e
	X = aq
	goto o
aX:
	if uint32(e) <= 191 {
		goto bN
	}
	dA = int32(uint32(e)>>16) ^ e
	f9 = base.I32_rem_u_s(dA*73244475, int32(838))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(f9<<1)+uint32(_consts[21]))))
	if ba <= 0 {
		goto bO
	}
	ga = base.I32_rem_u_s((ba^dA)*73244475, int32(1508))
	dB = ga
bP:
	dC = dB << 3
	gb = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[22])))
	if gb != e {
		y = e
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[23])))
	if bb == -1 {
		y = e
		goto b
	}
	if e == 304 {
		goto bQ
	}
	dD = bb
bR:
	if c != 0 {
		goto bS
	}
	ar = bb
bT:
	if uint32(ar) < 16777216 {
		y = ar
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ar&16777215<<2)+uint32(_consts[32])))
	y = gc
	goto b
bN:
	if 25 < uint32(e-65) {
		y = e
		goto b
	}
	dx = e | 32
	if e == 73 {
		goto bU
	}
	dy = dx
bV:
	if c != 0 {
		goto bW
	}
	dz = dx
bX:
	y = dz
	goto b
bU:
	dy = 305
	goto bV
bW:
	dz = dy
	goto bX
bO:
	dB = 0 - ba
	goto bP
bQ:
	dD = 105
	goto bR
bS:
	ar = dD
	goto bT
aY:
	dH = 0 - dG
	goto aZ
a0:
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[33])))
	if dJ != -1 {
		as = dJ
		goto a5
	}
	goto a1
a2:
	if 25 < uint32(e-97) {
		y = e
		goto b
	}
	dK = e - 32
	if e == 105 {
		goto bY
	}
	dL = dK
bZ:
	if c != 0 {
		goto b0
	}
	dM = dK
b1:
	y = dM
	goto b
bY:
	dL = 304
	goto bZ
b0:
	dM = dL
	goto b1
a3:
	dN = 0 - bd
	goto a4
a6:
	y = as
	goto b
a8:
	bh = bg + 2
	bi = bf
	goto a9
bb:
	bm = bl + 2
	bn = bk
	goto bd
bc:
	X = 1
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(Y))) = P
	ax = Y + 4
	goto v
aO:
	if 25 < uint32(z-97) {
		P = z
		goto g
	}
	dU = z - 32
	if z == 105 {
		goto b2
	}
	dV = dU
b3:
	if c != 0 {
		goto b4
	}
	dW = dU
b5:
	P = dW
	goto g
b2:
	dV = 304
	goto b3
b4:
	dW = dV
	goto b5
aP:
	dY = 0 - bp
	goto aQ
aR:
	d2 = d1
	br = Y
	d3 = d0
b6:
	d4 = 4
	bs = d3 + d4
	gr = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = gr
	d5 = br + d4
	d6 = d2 - 1
	if d6 != 0 {
		d2 = d6
		br = d5
		d3 = bs
		goto b6
	}
	at = d5
	d7 = bs
	d8 = int32(uint32(O)>>24) & 248
	goto aS
at:
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	ac = Z
	ad = Q
	ae = aa
	af = B + 4
	ag = A
	ah = J
	ai = E
	aj = ay
	aG = S
	aH = K
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	ab = B + 4
	goto u
d:
	if uint32(d) <= 191 {
		goto b7
	}
	eD = int32(uint32(d)>>16) ^ d
	gO = base.I32_rem_u_s(eD*73244475, int32(838))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(gO<<1)+uint32(_consts[21]))))
	if b2 <= 0 {
		goto b8
	}
	gP = base.I32_rem_u_s((b2^eD)*73244475, int32(1508))
	eE = gP
b9:
	eF = eE << 3
	gQ = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[22])))
	if gQ != d {
		C = d
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[23])))
	if b3 != -1 {
		goto ca
	}
	C = d
	goto m
w:
	ew = R + 1
	if uint32(ew) < uint32(J) {
		goto cb
	}
cc:
	gJ = *(*int32)(unsafe.Add(a, uint32(A)+40))
	gK = *(*int32)(unsafe.Add(a, uint32(A)+1084))
	gL = *(*int32)(unsafe.Add(a, uint32(A)+44))
	gM = Fn3692(m, gJ, gK, gL, Q)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto k
	}
	if gM == 0 {
		D = 962
		goto c
	}
	goto d
x:
	if S == 0 {
		goto d
	}
	if uint32(K) < uint32(B) {
		goto d
	}
	bG = K
cd:
	aA = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = 9684
	bI = 10009
ce:
	et = int32(uint32(bH+bI) >> 1)
	bJ = et & 2147483646
	gB = *(*int32)(unsafe.Add(a, uint32(et<<2|4)+uint32(_consts[20])))
	if uint32(gB) < uint32(aA) {
		goto cf
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bJ<<2)+uint32(_consts[20])))
	if uint32(gC) <= uint32(aA) {
		goto w
	}
	bK = bH
	bL = bJ - 2
cg:
	if bK <= bL {
		bH = bK
		bI = bL
		goto ce
	}
	bM = 10010
	bN = 10945
ch:
	eu = int32(uint32(bM+bN) >> 1)
	bO = eu & 2147483646
	gD = *(*int32)(unsafe.Add(a, uint32(eu<<2|4)+uint32(_consts[20])))
	if uint32(gD) < uint32(aA) {
		goto ci
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[20])))
	if uint32(gE) <= uint32(aA) {
		goto cj
	}
	bP = bM
	bQ = bO - 2
ck:
	if bP <= bQ {
		bM = bP
		bN = bQ
		goto ch
	}
	goto d
au:
	if d != 931 {
		goto d
	}
	if R == 0 {
		goto x
	}
	bt = R
cl:
	ee = bt - 1
	az = *(*int32)(unsafe.Add(a, uint32(A+816+ee<<2)))
	bu = 10010
	bv = 10945
cm:
	ef = int32(uint32(bu+bv) >> 1)
	bw = ef & 2147483646
	gs = *(*int32)(unsafe.Add(a, uint32(ef<<2|4)+uint32(_consts[20])))
	if uint32(gs) < uint32(az) {
		goto cn
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[20])))
	if uint32(gt) <= uint32(az) {
		goto co
	}
	bx = bu
	by = bw - 2
cp:
	if bx <= by {
		bu = bx
		bv = by
		goto cm
	}
	bz = 9684
	bA = 10009
cq:
	eg = int32(uint32(bz+bA) >> 1)
	bB = eg & 2147483646
	gu = *(*int32)(unsafe.Add(a, uint32(eg<<2|4)+uint32(_consts[20])))
	if uint32(gu) < uint32(az) {
		goto cr
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB<<2)+uint32(_consts[20])))
	if uint32(gv) <= uint32(az) {
		goto w
	}
	bC = bz
	bD = bB - 2
cs:
	if bC <= bD {
		bz = bC
		bA = bD
		goto cq
	}
	goto d
co:
	if 2 <= bt {
		bt = ee
		goto cl
	}
	goto x
cn:
	bx = bw + 2
	by = bv
	goto cp
cr:
	bC = bB + 2
	bD = bA
	goto cs
av:
	ek = 0 - ej
	goto aw
ax:
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[33])))
	if em != -1 {
		C = em
		goto m
	}
	goto ay
az:
	if 25 < uint32(d-97) {
		D = d
		goto c
	}
	en = d - 32
	if d == 105 {
		goto ct
	}
	eo = en
cu:
	if E != 0 {
		goto cv
	}
	ep = en
cw:
	D = ep
	goto c
ct:
	eo = 304
	goto cu
cv:
	ep = eo
	goto cw
aA:
	eq = 0 - bF
	goto aB
cf:
	bK = bJ + 2
	bL = bI
	goto cg
cj:
	ev = bG - 4
	if uint32(B) <= uint32(ev) {
		bG = ev
		goto cd
	}
	goto d
ci:
	bP = bO + 2
	bQ = bN
	goto ck
cb:
	bR = ew
cx:
	aB = *(*int32)(unsafe.Add(a, uint32(A+816+bR<<2)))
	bS = 10010
	bT = 10945
cy:
	ex = int32(uint32(bS+bT) >> 1)
	bU = ex & 2147483646
	gF = *(*int32)(unsafe.Add(a, uint32(ex<<2|4)+uint32(_consts[20])))
	if uint32(gF) < uint32(aB) {
		goto cz
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[20])))
	if uint32(gG) <= uint32(aB) {
		goto cA
	}
	bV = bS
	bW = bU - 2
cB:
	if bV <= bW {
		bS = bV
		bT = bW
		goto cy
	}
	bX = 9684
	bY = 10009
cC:
	ey = int32(uint32(bX+bY) >> 1)
	bZ = ey & 2147483646
	gH = *(*int32)(unsafe.Add(a, uint32(ey<<2|4)+uint32(_consts[20])))
	if uint32(gH) < uint32(aB) {
		goto cD
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[20])))
	if uint32(gI) <= uint32(aB) {
		goto d
	}
	b0 = bX
	b1 = bZ - 2
cE:
	if b0 <= b1 {
		bX = b0
		bY = b1
		goto cC
	}
	D = 962
	goto c
cA:
	ez = bR + 1
	if ez != J {
		bR = ez
		goto cx
	}
	goto cc
cz:
	bV = bU + 2
	bW = bT
	goto cB
cD:
	b0 = bZ + 2
	b1 = bY
	goto cE
b7:
	if 25 < uint32(d-65) {
		D = d
		goto c
	}
	eA = d | 32
	if d == 73 {
		goto cF
	}
	eB = eA
cG:
	if E != 0 {
		goto cH
	}
	eC = eA
cI:
	D = eC
	goto c
cF:
	eB = 305
	goto cG
cH:
	eC = eB
	goto cI
b8:
	eE = 0 - b2
	goto b9
ca:
	if d == 304 {
		goto cJ
	}
	eG = b3
cK:
	if E != 0 {
		goto cL
	}
	eH = b3
cM:
	C = eH
	goto m
cJ:
	eG = 105
	goto cK
cL:
	eH = eG
	goto cM
aC:
	D = C
	goto c
aD:
	eK = eJ
	b5 = B
	eL = eI
cN:
	eM = 4
	b6 = eL + eM
	gR = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = gR
	eN = b5 + eM
	eO = eK - 1
	if eO != 0 {
		eK = eO
		b5 = eN
		eL = b6
		goto cN
	}
	aC = eN
	eP = b6
	eQ = int32(uint32(C)>>24) & 248
	goto aE
aH:
	ca = b9 + 2
	cb = b8
	goto aI
aK:
	cf = ce + 2
	cg = cd
	goto aM
aL:
	ac = Z
	ad = Q
	ae = aa
	af = ab
	ag = A
	ah = J
	ai = E
	aj = 1
	aG = S
	aH = K
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(ak))) = U
	aM = ak + 4
	goto t
ah:
	if 25 < uint32(v-65) {
		U = v
		goto f
	}
	eY = v | 32
	if v == 73 {
		goto cO
	}
	eZ = eY
cP:
	if c != 0 {
		goto cQ
	}
	e0 = eY
cR:
	U = e0
	goto f
cO:
	eZ = 305
	goto cP
cQ:
	e0 = eZ
	goto cR
ai:
	e2 = 0 - ci
	goto aj
ak:
	e4 = 105
	goto al
am:
	T = e4
	goto an
ao:
	e7 = e6
	cl = ak
	e8 = e5
cS:
	e9 = 4
	cm = e8 + e9
	gZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = gZ
	fa = cl + e9
	fb = e7 - 1
	if fb != 0 {
		e7 = fb
		cl = fa
		e8 = cm
		goto cS
	}
	aI = fa
	fc = cm
	fd = int32(uint32(T)>>24) & 248
	goto ap
l:
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	aU = L + 4
	goto s
q:
	fq = V + 1
	if uint32(fq) < uint32(i) {
		goto cT
	}
cU:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hf = Fn3692(m, hc, hd, he, g)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto k
	}
	if hf != 0 {
		goto e
	}
cV:
	al = 962
	goto l
L:
	cn = V
cW:
	fk = cn - 1
	aN = *(*int32)(unsafe.Add(a, uint32(b+816+fk<<2)))
	co = 10010
	cp = 10945
cX:
	fl = int32(uint32(co+cp) >> 1)
	cq = fl & 2147483646
	g0 = *(*int32)(unsafe.Add(a, uint32(fl<<2|4)+uint32(_consts[20])))
	if uint32(g0) < uint32(aN) {
		goto cY
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[20])))
	if uint32(g1) <= uint32(aN) {
		goto cZ
	}
	cr = co
	cs = cq - 2
c0:
	if cr <= cs {
		co = cr
		cp = cs
		goto cX
	}
	ct = 9684
	cu = 10009
c1:
	fm = int32(uint32(ct+cu) >> 1)
	cv = fm & 2147483646
	g2 = *(*int32)(unsafe.Add(a, uint32(fm<<2|4)+uint32(_consts[20])))
	if uint32(g2) < uint32(aN) {
		goto c2
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cv<<2)+uint32(_consts[20])))
	if uint32(g3) <= uint32(aN) {
		goto q
	}
	cw = ct
	cx = cv - 2
c3:
	if cw <= cx {
		ct = cw
		cu = cx
		goto c1
	}
	goto e
cZ:
	if 2 <= cn {
		cn = fk
		goto cW
	}
	goto M
cY:
	cr = cq + 2
	cs = cp
	goto c0
c2:
	cw = cv + 2
	cx = cu
	goto c3
P:
	cC = cB + 2
	cD = cA
	goto Q
T:
	fp = cy - 4
	if uint32(L) <= uint32(fp) {
		cy = fp
		goto N
	}
	goto e
S:
	cH = cG + 2
	cI = cF
	goto U
cT:
	cJ = fq
c4:
	aP = *(*int32)(unsafe.Add(a, uint32(b+816+cJ<<2)))
	cK = 10010
	cL = 10945
c5:
	fr = int32(uint32(cK+cL) >> 1)
	cM = fr & 2147483646
	g8 = *(*int32)(unsafe.Add(a, uint32(fr<<2|4)+uint32(_consts[20])))
	if uint32(g8) < uint32(aP) {
		goto c6
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(cM<<2)+uint32(_consts[20])))
	if uint32(g9) <= uint32(aP) {
		goto c7
	}
	cN = cK
	cO = cM - 2
c8:
	if cN <= cO {
		cK = cN
		cL = cO
		goto c5
	}
	cP = 9684
	cQ = 10009
c9:
	fs = int32(uint32(cP+cQ) >> 1)
	cR = fs & 2147483646
	ha = *(*int32)(unsafe.Add(a, uint32(fs<<2|4)+uint32(_consts[20])))
	if uint32(ha) < uint32(aP) {
		goto da
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cR<<2)+uint32(_consts[20])))
	if uint32(hb) <= uint32(aP) {
		goto e
	}
	cS = cP
	cT = cR - 2
db:
	if cS <= cT {
		cP = cS
		cQ = cT
		goto c9
	}
	goto cV
c7:
	ft = cJ + 1
	if ft != i {
		cJ = ft
		goto c4
	}
	goto cU
c6:
	cN = cM + 2
	cO = cL
	goto c8
da:
	cS = cR + 2
	cT = cQ
	goto db
V:
	if 25 < uint32(s-65) {
		al = s
		goto l
	}
	fu = s | 32
	if s == 73 {
		goto dc
	}
	fv = fu
dd:
	if c != 0 {
		goto de
	}
	fw = fu
df:
	al = fw
	goto l
dc:
	fv = 305
	goto dd
de:
	fw = fv
	goto df
W:
	fy = 0 - cU
	goto X
Y:
	fA = 105
	goto Z
aa:
	fB = fA
	goto ab
ac:
	fE = fD
	fF = fC
	cX = L
dg:
	fG = 4
	cY = fF + fG
	hk = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = hk
	fH = cX + fG
	fI = fE - 1
	if fI != 0 {
		fE = fI
		fF = cY
		cX = fH
		goto dg
	}
	fJ = cY
	aQ = fH
	fK = int32(uint32(N)>>24) & 248
	goto ad
}
func Fn4418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cg, b, ch, K, ci, L, cj, ck, cl, cm, cn, co, cp, N, cq, O int32
	var d, cr, cs, ct, cu, P, cv, Q, cw, cx, cy, cz, R, S, cA, T int32
	var cB, cC, cD, cE, cF, cG, cH, U, cI, V, e, cJ, cK, cL, cM, W int32
	var cN, X, cO, cP, cQ, cR, Y, Z, cS, aa, cT, cU, cV, cW, cX, cY int32
	var cZ, ab, c0, ac, f, c1, c2, c3, c4, ad, c5, ae, c6, c7, c8, c9 int32
	var af, ag, da, ah, db, dc, dd, de, df, dg, dh, ai, di, aj, g, dj int32
	var dk, dl, dm, ak, dn, al, do, dp, dq, dr, am, an, ds, ao, dt, du int32
	var dv, dw, dx, dy, dz, ap, dA, aq, h, dB, dC, dD, dE, ar, dF, as int32
	var dG, dH, dI, dJ, at, au, dK, av, dL, dM, dN, dO, dP, dQ, dR, aw int32
	var dS, ax, i, dT, dU, dV, dW, ay, dX, az, dY, dZ, d0, d1, aA, aB int32
	var d2, aC, d3, d4, d5, d6, d7, d8, d9, aD, ea, aE, j, eb, ec, ed int32
	var ee, aF, ef, aG, eg, eh, ei, ej, aH, aI, ek, aJ, el, em, en, eo int32
	var ep, eq, er, aK, es, aL, k, et, eu, ev, ew, aM, ex, aN, ey, ez int32
	var eA, eB, aO, aP, eC, aQ, eD, eE, eF, eG, eH, eI, eJ, aR, eK, aS int32
	var l, eL, eM, eN, eO, aT, eP, aU, eQ, eR, eS, eT, aV, aW, eU, aX int32
	var eV, eW, eX, eY, eZ, e0, e1, aY, e2, aZ, n, e3, e4, e5, e6, a0 int32
	var e7, a1, e8, e9, fa, fb, a2, a3, fc, a4, fd, fe, ff, fg, fh, fi int32
	var fj, a5, fk, a6, o, fl, fm, fn, fo, a7, fp, a8, fq, fr, fs, ft int32
	var a9, ba, fu, bb, fv, fw, fx, fy, fz, fA, fB, bc, fC, bd, p, fD int32
	var fE, fF, fG, be, fH, bf, fI, fJ, fK, fL, bg, bh, fM, bi, fN, fO int32
	var fP, fQ, fR, fS, fT, bj, fU, bk, q, fV, fW, fX, fY, bl, fZ, bm int32
	var f0, f1, f2, f3, bn, bo, f4, bp, f5, f6, f7, f8, f9, ga, gb, bq int32
	var gc, br, r, gd, ge, gf, gg, bs, gh, bt, gi, gj, gk, gl, bu, bv int32
	var gm, bw, gn, gp, gq, gr, gs, gt, gu, bx, gv, by, s, gw, gx, gy int32
	var gz, bz, gA, bA, gB, gC, gD, gE, bB, bC, gF, bD, gG, gH, gI, gJ int32
	var gK, gL, gM, bE, gN, bF, t, gO, gP, gQ, gR, bG, gS, bH, gT, gU int32
	var gV, gW, bI, gX, gY, gZ, g0, g1, c, g2, g3, u, g4, bJ, g5, g6 int32
	var g7, g8, bK, g9, v, ha, hb, hc, hd, he, bL, hf, w, hg, hh, hi int32
	var hj, hk, bM, hl, x, hm, hn, ho, hp, hq, bN, hr, y, hs, ht, hu int32
	var hv, hw, bO, hx, z, hy, hz, hA, hB, hC, bP, hD, A, hE, hF, hG int32
	var hH, hI, bQ, hJ, B, hK, hL, hM, hN, hO, bR, hP, C, hQ, hR, hS int32
	var hT, hU, bS, hV, D, hW, hX, hY, hZ, h0, bT, h1, E, h2, h3, h4 int32
	var h5, h6, bU, h7, F, h8, h9, ia, ib, ic, bV, id, G, ie, ig, ih int32
	var ii, ij, bW, ik, H, il, im, in, io, ip, bX, iq, I, ir, is, it int32
	var iu, iv, bY, iw, J, ix, iy, iz, iA, iB, bZ, iC, iD, iE, iF, iG int32
	var b0 int32
	var iH, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g5, hb, hh, hn, ht, hz, hF, hL, hR, hX, h3, h9, ig, im, is, iy
	cg = m.G0
	b = cg - 848
	m.G0 = b
	Fn11404(m, 22759536, l1, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[34]))
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
	L = *(*int32)(unsafe.Add(a, uint32(ci)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1000
	cj = *(*int32)(unsafe.Add(a, _consts[36]))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, 9007982, 29, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn9643(m, K, ck, b+512, 2049, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+336))
	N = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	O = 0
	d = Fn9722(m, cm+20, cp, N, base.B2i32(cq != N), O, O)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[35]))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if cu&64 != 0 {
		goto r
	}
	P = 262
s:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = P
	cv = *(*int32)(unsafe.Add(a, _consts[36]))
	Q = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, 8941596, 46, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[35]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if cz&64 != 0 {
		goto t
	}
	R = 262
u:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = R
	S = *(*int32)(unsafe.Add(a, _consts[34]))
	cA = *(*int32)(unsafe.Add(a, _consts[35]))
	T = *(*int32)(unsafe.Add(a, uint32(cA)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1001
	cB = *(*int32)(unsafe.Add(a, _consts[36]))
	cC = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, 9112145, 23, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn9643(m, S, cC, b+512, 2049, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[35]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+336))
	U = 2
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = 0
	e = Fn9722(m, cE+20, cH, U, base.B2i32(cI != U), V, V)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[35]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+340))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if cM&64 != 0 {
		goto v
	}
	W = 262
w:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = W
	cN = *(*int32)(unsafe.Add(a, _consts[36]))
	X = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, 8942351, 40, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[35]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if cR&64 != 0 {
		goto x
	}
	Y = 262
y:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[34]))
	cS = *(*int32)(unsafe.Add(a, _consts[35]))
	aa = *(*int32)(unsafe.Add(a, uint32(cS)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1002
	cT = *(*int32)(unsafe.Add(a, _consts[36]))
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, 9119586, 23, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn9643(m, Z, cU, b+512, 2049, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[35]))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+336))
	ab = 2
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ac = 0
	f = Fn9722(m, cW+20, cZ, ab, base.B2i32(c0 != ab), ac, ac)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[35]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+340))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if c4&64 != 0 {
		goto z
	}
	ad = 262
A:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ad
	c5 = *(*int32)(unsafe.Add(a, _consts[36]))
	ae = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, 8942433, 40, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[35]))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if c9&64 != 0 {
		goto B
	}
	af = 262
C:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[34]))
	da = *(*int32)(unsafe.Add(a, _consts[35]))
	ah = *(*int32)(unsafe.Add(a, uint32(da)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1003
	db = *(*int32)(unsafe.Add(a, _consts[36]))
	dc = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, 9038839, 19, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9643(m, ag, dc, b+512, 2049, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[35]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+336))
	ai = 2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aj = 0
	g = Fn9722(m, de+20, dh, ai, base.B2i32(di != ai), aj, aj)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, _consts[35]))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if dm&64 != 0 {
		goto D
	}
	ak = 262
E:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ak
	dn = *(*int32)(unsafe.Add(a, _consts[36]))
	al = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, 8941983, 36, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, _consts[35]))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if dr&64 != 0 {
		goto F
	}
	am = 262
G:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = am
	an = *(*int32)(unsafe.Add(a, _consts[34]))
	ds = *(*int32)(unsafe.Add(a, _consts[35]))
	ao = *(*int32)(unsafe.Add(a, uint32(ds)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 20
	dt = *(*int32)(unsafe.Add(a, _consts[36]))
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, 9007918, 23, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn9643(m, an, du, b+512, 2049, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, _consts[35]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+336))
	ap = 2
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	aq = 0
	h = Fn9722(m, dw+20, dz, ap, base.B2i32(dA != ap), aq, aq)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[35]))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+340))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if dE&64 != 0 {
		goto H
	}
	ar = 262
I:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ar
	dF = *(*int32)(unsafe.Add(a, _consts[36]))
	as = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, 8941555, 40, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, _consts[35]))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if dJ&64 != 0 {
		goto J
	}
	at = 262
K:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = at
	au = *(*int32)(unsafe.Add(a, _consts[34]))
	dK = *(*int32)(unsafe.Add(a, _consts[35]))
	av = *(*int32)(unsafe.Add(a, uint32(dK)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1004
	dL = *(*int32)(unsafe.Add(a, _consts[36]))
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, 9036808, 21, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn9643(m, au, dM, b+512, 2049, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[35]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+336))
	aw = 2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ax = 0
	i = Fn9722(m, dO+20, dR, aw, base.B2i32(dS != aw), ax, ax)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, _consts[35]))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+340))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dW&64 != 0 {
		goto L
	}
	ay = 262
M:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ay
	dX = *(*int32)(unsafe.Add(a, _consts[36]))
	az = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, 8941899, 38, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[35]))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if d1&64 != 0 {
		goto N
	}
	aA = 262
O:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[34]))
	d2 = *(*int32)(unsafe.Add(a, _consts[35]))
	aC = *(*int32)(unsafe.Add(a, uint32(d2)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1005
	d3 = *(*int32)(unsafe.Add(a, _consts[36]))
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, 9116663, 23, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = Fn9643(m, aB, d4, b+512, 2049, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[35]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+336))
	aD = 2
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aE = 0
	j = Fn9722(m, d6+20, d9, aD, base.B2i32(ea != aD), aE, aE)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, _consts[35]))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+340))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aC
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if ee&64 != 0 {
		goto P
	}
	aF = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = aF
	ef = *(*int32)(unsafe.Add(a, _consts[36]))
	aG = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, 8942392, 40, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, _consts[35]))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if ej&64 != 0 {
		goto R
	}
	aH = 262
S:
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	ek = *(*int32)(unsafe.Add(a, _consts[35]))
	aJ = *(*int32)(unsafe.Add(a, uint32(ek)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1006
	el = *(*int32)(unsafe.Add(a, _consts[36]))
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, 9009490, 18, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn9643(m, aI, em, b+512, 2049, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, _consts[35]))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+336))
	aK = 2
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aL = 0
	k = Fn9722(m, eo+20, er, aK, base.B2i32(es != aK), aL, aL)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, _consts[35]))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+340))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if ew&64 != 0 {
		goto T
	}
	aM = 262
U:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aM
	ex = *(*int32)(unsafe.Add(a, _consts[36]))
	aN = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, 8941681, 35, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, _consts[35]))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if eB&64 != 0 {
		goto V
	}
	aO = 262
W:
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	eC = *(*int32)(unsafe.Add(a, _consts[35]))
	aQ = *(*int32)(unsafe.Add(a, uint32(eC)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1007
	eD = *(*int32)(unsafe.Add(a, _consts[36]))
	eE = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, 9021145, 19, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = Fn9643(m, aP, eE, b+512, 2049, 0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, _consts[35]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+336))
	aR = 2
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aS = 0
	l = Fn9722(m, eG+20, eJ, aR, base.B2i32(eK != aR), aS, aS)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[35]))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+340))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if eO&64 != 0 {
		goto X
	}
	aT = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aT
	eP = *(*int32)(unsafe.Add(a, _consts[36]))
	aU = m.T0[eP].(func(*base.Module, int32, int32, int32) int32)(m, 8941814, 36, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, _consts[35]))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if eT&64 != 0 {
		goto Z
	}
	aV = 262
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[34]))
	eU = *(*int32)(unsafe.Add(a, _consts[35]))
	aX = *(*int32)(unsafe.Add(a, uint32(eU)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1008
	eV = *(*int32)(unsafe.Add(a, _consts[36]))
	eW = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, 9135863, 17, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = Fn9643(m, aW, eW, b+512, 2049, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[35]))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+336))
	aY = 2
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aZ = 0
	n = Fn9722(m, eY+20, e1, aY, base.B2i32(e2 != aY), aZ, aZ)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[35]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+340))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if e6&64 != 0 {
		goto ab
	}
	a0 = 262
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a0
	e7 = *(*int32)(unsafe.Add(a, _consts[36]))
	a1 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, 8942512, 34, 1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[35]))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if fb&64 != 0 {
		goto ad
	}
	a2 = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	fc = *(*int32)(unsafe.Add(a, _consts[35]))
	a4 = *(*int32)(unsafe.Add(a, uint32(fc)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1009
	fd = *(*int32)(unsafe.Add(a, _consts[36]))
	fe = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, 9090509, 21, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = Fn9643(m, a3, fe, b+512, 2049, 0)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, _consts[35]))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+336))
	a5 = 2
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a6 = 0
	o = Fn9722(m, fg+20, fj, a5, base.B2i32(fk != a5), a6, a6)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, _consts[35]))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+340))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if fo&64 != 0 {
		goto af
	}
	a7 = 262
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = a7
	fp = *(*int32)(unsafe.Add(a, _consts[36]))
	a8 = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, 8942237, 38, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, _consts[35]))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if ft&64 != 0 {
		goto ah
	}
	a9 = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[34]))
	fu = *(*int32)(unsafe.Add(a, _consts[35]))
	bb = *(*int32)(unsafe.Add(a, uint32(fu)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1010
	fv = *(*int32)(unsafe.Add(a, _consts[36]))
	fw = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, 9059615, 21, 1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = Fn9643(m, ba, fw, b+512, 2049, 0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[35]))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+336))
	bc = 2
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bd = 0
	p = Fn9722(m, fy+20, fB, bc, base.B2i32(fC != bc), bd, bd)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, _consts[35]))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+340))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if fG&64 != 0 {
		goto aj
	}
	be = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = be
	fH = *(*int32)(unsafe.Add(a, _consts[36]))
	bf = m.T0[fH].(func(*base.Module, int32, int32, int32) int32)(m, 8942198, 38, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[35]))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if fL&64 != 0 {
		goto al
	}
	bg = 262
am:
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[34]))
	fM = *(*int32)(unsafe.Add(a, _consts[35]))
	bi = *(*int32)(unsafe.Add(a, uint32(fM)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1011
	fN = *(*int32)(unsafe.Add(a, _consts[36]))
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, 9009605, 28, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = Fn9643(m, bh, fO, b+512, 2049, 0)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, _consts[35]))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+336))
	bj = 2
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bk = 0
	q = Fn9722(m, fQ+20, fT, bj, base.B2i32(fU != bj), bk, bk)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, _consts[35]))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+340))
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if fY&64 != 0 {
		goto an
	}
	bl = 262
ao:
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = bl
	fZ = *(*int32)(unsafe.Add(a, _consts[36]))
	bm = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, 8941717, 45, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[35]))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = bm
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if f3&64 != 0 {
		goto ap
	}
	bn = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = bn
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
	f4 = *(*int32)(unsafe.Add(a, _consts[35]))
	bp = *(*int32)(unsafe.Add(a, uint32(f4)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1012
	f5 = *(*int32)(unsafe.Add(a, _consts[36]))
	f6 = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, 9037817, 27, 1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = Fn9643(m, bo, f6, b+512, 2049, 0)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, _consts[35]))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+336))
	bq = 2
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	br = 0
	r = Fn9722(m, f8+20, gb, bq, base.B2i32(gc != bq), br, br)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, _consts[35]))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+340))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = bp
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if gg&64 != 0 {
		goto ar
	}
	bs = 262
as:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = bs
	gh = *(*int32)(unsafe.Add(a, _consts[36]))
	bt = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8941938, 44, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, _consts[35]))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bt
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if gl&64 != 0 {
		goto at
	}
	bu = 262
au:
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = bu
	bv = *(*int32)(unsafe.Add(a, _consts[34]))
	gm = *(*int32)(unsafe.Add(a, _consts[35]))
	bw = *(*int32)(unsafe.Add(a, uint32(gm)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1013
	gn = *(*int32)(unsafe.Add(a, _consts[36]))
	gp = m.T0[gn].(func(*base.Module, int32, int32, int32) int32)(m, 9021111, 33, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = Fn9643(m, bv, gp, b+512, 2049, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, _consts[35]))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+336))
	bx = 2
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	by = 0
	s = Fn9722(m, gr+20, gu, bx, base.B2i32(gv != bx), by, by)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, _consts[35]))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+340))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bw
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if gz&64 != 0 {
		goto av
	}
	bz = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = bz
	gA = *(*int32)(unsafe.Add(a, _consts[36]))
	bA = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, 8941763, 50, 1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, _consts[35]))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = bA
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if gE&64 != 0 {
		goto ax
	}
	bB = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[34]))
	gF = *(*int32)(unsafe.Add(a, _consts[35]))
	bD = *(*int32)(unsafe.Add(a, uint32(gF)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1014
	gG = *(*int32)(unsafe.Add(a, _consts[36]))
	gH = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, 9007578, 33, 1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = Fn9643(m, bC, gH, b+512, 2049, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, _consts[35]))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+336))
	bE = 2
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bF = 0
	t = Fn9722(m, gJ+20, gM, bE, base.B2i32(gN != bE), bF, bF)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, _consts[35]))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+340))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = bD
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if gR&64 != 0 {
		goto az
	}
	bG = 262
aA:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bG
	gS = *(*int32)(unsafe.Add(a, _consts[36]))
	bH = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, 8941504, 50, 1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, _consts[35]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+112))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bH
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if gW&64 != 0 {
		goto aB
	}
	bI = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = bI
	Fn8827(m, 22759520)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, _consts[34]))
	base.MemoryFill(m, b+512, int32(0), int32(332))
	gZ = *(*int32)(unsafe.Add(a, _consts[36]))
	g0 = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, 8703505, 9, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 22759616
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g0
	c = Fn9617(m, b+512, gY, 536879104)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 1000
	g3 = *(*int32)(unsafe.Add(a, _consts[36]))
	u = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, 9007988, 23, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 16
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bJ
	iH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iH
	g5 = Fn9642(m, c, u, b+496, 1, bJ, b+120)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if g7&64 != 0 {
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = g8 - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto b
	}
	Fn27978(m, u)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 1001
	g9 = *(*int32)(unsafe.Add(a, _consts[36]))
	v = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, 9112151, 17, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	b1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	hb = Fn9642(m, c, v, b+472, 1, 0, b+112)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if hd&64 != 0 {
		goto c
	}
	he = *(*int32)(unsafe.Add(a, uint32(v)))
	bL = he - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto c
	}
	Fn27978(m, v)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 1002
	hf = *(*int32)(unsafe.Add(a, _consts[36]))
	w = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, 9119592, 17, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	b2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b2
	hh = Fn9642(m, c, w, b+448, 1, 0, b+104)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if hj&64 != 0 {
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(w)))
	bM = hk - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		goto d
	}
	Fn27978(m, w)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1003
	hl = *(*int32)(unsafe.Add(a, _consts[36]))
	x = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, 9038845, 13, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	b3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	hn = Fn9642(m, c, x, b+424, 1, 0, b+96)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if hp&64 != 0 {
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(x)))
	bN = hq - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto e
	}
	Fn27978(m, x)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 20
	hr = *(*int32)(unsafe.Add(a, _consts[36]))
	y = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, 9007924, 17, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	b4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	ht = Fn9642(m, c, y, b+400, 1, 0, b+88)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if hv&64 != 0 {
		goto f
	}
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = hw - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bO
	if bO != 0 {
		goto f
	}
	Fn27978(m, y)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 1004
	hx = *(*int32)(unsafe.Add(a, _consts[36]))
	z = m.T0[hx].(func(*base.Module, int32, int32, int32) int32)(m, 9036814, 15, 1)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	b5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	hz = Fn9642(m, c, z, b+376, 1, 0, b+80)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if hB&64 != 0 {
		goto g
	}
	hC = *(*int32)(unsafe.Add(a, uint32(z)))
	bP = hC - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto g
	}
	Fn27978(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 1005
	hD = *(*int32)(unsafe.Add(a, _consts[36]))
	A = m.T0[hD].(func(*base.Module, int32, int32, int32) int32)(m, 9116669, 17, 1)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	b6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	hF = Fn9642(m, c, A, b+352, 1, 0, b+72)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if hH&64 != 0 {
		goto h
	}
	hI = *(*int32)(unsafe.Add(a, uint32(A)))
	bQ = hI - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto h
	}
	Fn27978(m, A)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1006
	hJ = *(*int32)(unsafe.Add(a, _consts[36]))
	B = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, 9009496, 12, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	b7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	hL = Fn9642(m, c, B, b+328, 1, 0, b - -64)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if hN&64 != 0 {
		goto i
	}
	hO = *(*int32)(unsafe.Add(a, uint32(B)))
	bR = hO - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto i
	}
	Fn27978(m, B)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 1007
	hP = *(*int32)(unsafe.Add(a, _consts[36]))
	C = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, 9021151, 13, 1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	b8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	hR = Fn9642(m, c, C, b+304, 1, 0, b+56)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if hT&64 != 0 {
		goto j
	}
	hU = *(*int32)(unsafe.Add(a, uint32(C)))
	bS = hU - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto j
	}
	Fn27978(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1008
	hV = *(*int32)(unsafe.Add(a, _consts[36]))
	D = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, 9135869, 11, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	b9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	hX = Fn9642(m, c, D, b+280, 1, 0, b+48)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hZ&64 != 0 {
		goto k
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(D)))
	bT = h0 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto k
	}
	Fn27978(m, D)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1009
	h1 = *(*int32)(unsafe.Add(a, _consts[36]))
	E = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, 9090515, 15, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	ca = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	h3 = Fn9642(m, c, E, b+256, 1, 0, b+40)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if h5&64 != 0 {
		goto l
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(E)))
	bU = h6 - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bU
	if bU != 0 {
		goto l
	}
	Fn27978(m, E)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1010
	h7 = *(*int32)(unsafe.Add(a, _consts[36]))
	F = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, 9059621, 15, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	cb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	h9 = Fn9642(m, c, F, b+232, 1, 0, b+32)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if ib&64 != 0 {
		goto m
	}
	ic = *(*int32)(unsafe.Add(a, uint32(F)))
	bV = ic - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto m
	}
	Fn27978(m, F)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 1011
	id = *(*int32)(unsafe.Add(a, _consts[36]))
	G = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, 9009611, 22, 1)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	cc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	ig = Fn9642(m, c, G, b+208, 1, 0, b+24)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ii&64 != 0 {
		goto n
	}
	ij = *(*int32)(unsafe.Add(a, uint32(G)))
	bW = ij - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto n
	}
	Fn27978(m, G)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1012
	ik = *(*int32)(unsafe.Add(a, _consts[36]))
	H = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, 9037823, 21, 1)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	im = Fn9642(m, c, H, b+184, 1, 0, b+16)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if io&64 != 0 {
		goto o
	}
	ip = *(*int32)(unsafe.Add(a, uint32(H)))
	bX = ip - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		goto o
	}
	Fn27978(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1013
	iq = *(*int32)(unsafe.Add(a, _consts[36]))
	I = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, 9021117, 27, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	ce = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	is = Fn9642(m, c, I, b+160, 1, 0, b+8)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if iu&64 != 0 {
		goto p
	}
	iv = *(*int32)(unsafe.Add(a, uint32(I)))
	bY = iv - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	if bY != 0 {
		goto p
	}
	Fn27978(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1014
	iw = *(*int32)(unsafe.Add(a, _consts[36]))
	J = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, 9007776, 27, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	cf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	iy = Fn9642(m, c, J, b+136, 1, 0, b)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if iA&64 != 0 {
		goto q
	}
	iB = *(*int32)(unsafe.Add(a, uint32(J)))
	bZ = iB - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ
	if bZ != 0 {
		goto q
	}
	Fn27978(m, J)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3242
	*(*int32)(unsafe.Add(a, _consts[37])) = c
	iC = Fn4321(m, 22759696)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if iC != -1 {
		goto aD
	}
	b0 = -1
aE:
	m.G0 = b + 848
	return b0
a:
	return 0
r:
	P = 6
	goto s
t:
	R = 6
	goto u
v:
	W = 6
	goto w
x:
	Y = 6
	goto y
z:
	ad = 6
	goto A
B:
	af = 6
	goto C
D:
	ak = 6
	goto E
F:
	am = 6
	goto G
H:
	ar = 6
	goto I
J:
	at = 6
	goto K
L:
	ay = 6
	goto M
N:
	aA = 6
	goto O
P:
	aF = 6
	goto Q
R:
	aH = 6
	goto S
T:
	aM = 6
	goto U
V:
	aO = 6
	goto W
X:
	aT = 6
	goto Y
Z:
	aV = 6
	goto aa
ab:
	a0 = 6
	goto ac
ad:
	a2 = 6
	goto ae
af:
	a7 = 6
	goto ag
ah:
	a9 = 6
	goto ai
aj:
	be = 6
	goto ak
al:
	bg = 6
	goto am
an:
	bl = 6
	goto ao
ap:
	bn = 6
	goto aq
ar:
	bs = 6
	goto as
at:
	bu = 6
	goto au
av:
	bz = 6
	goto aw
ax:
	bB = 6
	goto ay
az:
	bG = 6
	goto aA
aB:
	bI = 6
	goto aC
aD:
	iE = *(*int32)(unsafe.Add(a, _consts[37]))
	iF = Fn4323(m, 22759696, iE)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	b0 = iF
	goto aE
}
func Fn12267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var be, L, b, du, bf, dv, P, dw, dx, dy, dz, dA, dB, N, bg, bh int32
	var bi, dC, ae, dD, dE, Q, as, dF, bj, bk, c, d, at, af, bl, ag int32
	var dG, dH, dI, dJ, dK, dL, l, F, au, dM, t, dN, bm, dO, dP, dQ int32
	var dR, dS, bn, dT, dU, bo, bp, av, dV, aw, dW, dX, dY, bq, br, dZ int32
	var bs, n, G, d0, d1, d2, d3, d4, d5, bt, bu, ax, d6, ay, d7, d8 int32
	var bv, bw, bx, d9, ea, eb, H, by, ec, bz, ed, ee, I, bA, ef, bB int32
	var eg, eh, bC, ei, bD, bE, ah, ej, u, ek, bF, el, em, en, eo, ep int32
	var bG, eq, er, bH, bI, az, es, aA, et, eu, ev, bJ, bK, ew, bL, o int32
	var v, ex, ey, ez, eA, eB, eC, bM, bN, aB, eD, aC, eE, eF, bO, bP int32
	var bQ, eG, eH, eI, eJ, eK, R, bR, eL, eM, eN, bS, eO, eP, bT, bU int32
	var aD, eQ, aE, eR, eS, bV, bW, eT, ai, w, eU, bX, eV, eW, eX, bY int32
	var eY, eZ, bZ, b0, aF, e0, aG, e1, e2, e3, b1, b2, e4, b3, p, k int32
	var e5, e6, e7, e8, e9, fa, b4, b5, aH, fb, aI, fc, fd, b6, b7, fe int32
	var ff, q, r, b8, b9, fg, fh, fi, S, ca, fj, fk, fl, cb, fm, fn int32
	var cc, cd, aJ, fo, aK, fp, fq, ce, cf, fr, g, h, fs, ft, T, fu int32
	var fv, fw, fx, fy, cg, ch, aL, fz, aM, fA, fB, ci, cj, ck, fC, fD int32
	var fE, fF, U, fG, fH, fI, fJ, fK, fL, cl, cm, aN, fM, aO, fN, fO int32
	var cn, co, fP, fQ, fR, V, fS, fT, fU, fV, fW, cp, cq, aP, fX, aQ int32
	var fY, fZ, cr, cs, j, O, f0, aR, aS, aT, W, f1, f2, f3, f4, aj int32
	var ak, ct, f5, f6, X, cu, f7, f8, f9, cv, ga, gb, cw, cx, aU, gc int32
	var aV, gd, ge, cy, cz, gf, f, cA, gg, s, gh, gi, cB, gj, gk, Y int32
	var gl, gm, gn, gp, gq, cC, cD, aW, gr, aX, gs, gt, cE, cF, cG, gu int32
	var gv, gw, C, gx, Z, gy, gz, gA, gB, cH, cI, aY, gC, cJ, gD, gE int32
	var aZ, gF, gG, cK, gH, gI, gJ, gK, cL, gL, gM, gN, gO, al, am, gP int32
	var gQ, cM, a0, cN, cO, cP, a1, cQ, aa, cR, gR, cS, gS, gT, cT, a2 int32
	var cU, cV, an, gU, gV, gW, ab, gX, gY, gZ, g0, g1, g2, cW, cX, a3 int32
	var g3, a4, g4, g5, cY, cZ, g6, g7, a5, c0, c1, c2, y, g8, z, g9 int32
	var ha, hb, hc, c3, c4, a6, hd, c5, he, hf, hg, a7, hh, hi, c6, c7 int32
	var x, hj, hk, hl, hm, hn, ho, c8, c9, a8, hp, a9, hq, hr, da, db int32
	var hs, ht, e, hu, hv, hw, ao, dc, hx, hy, hz, hA, hB, i, hC, ac int32
	var hD, hE, hF, hG, dd, de, ba, hH, df, hI, hJ, bb, hK, hL, dg, ad int32
	var hM, dh, ap, aq, di, hN, bc, hO, hP, hQ, dj, hR, hS, hT, hU, dk int32
	var hV, dl, hW, hX, hY, ar, dm, dn, do, J, dp, hZ, dq, h0, h1, A int32
	var B, K, dr, h2, ds, h3, h4, D, E, h5, dt, h6, h7, h8, h9, ia int32
	var bd int32
	_, _, _ = dz, dI, f0
	be = 0
	L = m.G0
	b = L + -64
	m.G0 = b
	du = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	if du&524288 != 0 {
		goto O
	}
	bf = 10000000
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+52)))
	if dw&64 != 0 {
		N = P
		goto x
	}
	dx = *(*int32)(unsafe.Add(a, uint32(P)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if 249 < dx-dy {
		N = P
		goto x
	}
	dz = Fn12331(m, l0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = dB
x:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	switch bh - 34 {
	case 0, 5:
		goto Q
	default:
	}
	bi = 0
	Fn12329(m, l0, 39, bi)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bd = bi
y:
	m.G0 = b - -64
	return bd
O:
	bf = 1000000000
	goto P
a:
	return 0
Q:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bg + ae
	dD = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = dD + ae
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if ae < dE {
		goto i
	}
	Q = l3 & 1048574
	as = l4 | dv
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if dF != 0 {
		goto R
	}
	bj = -7
S:
	bk = 0
	c = bk
	d = bk
z:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	af = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if uint32(bl) <= uint32(af) {
		goto T
	}
	if 9 < bl-af {
		l = af
		goto A
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(at)+52)))
	if dH&64 != 0 {
		l = af
		goto A
	}
	dI = Fn12331(m, l0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	l = dL
A:
	F = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if F < 0 {
		goto U
	}
	if F != 38 {
		goto V
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fh == 35 {
		goto W
	}
	if c <= 0 {
		f = c
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(f6-X) < uint32(c) {
		goto X
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c) < uint32(f8-X) {
		goto Y
	}
	if uint32(X^2147483647) <= uint32(c) {
		goto Z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cw = 240
	cx = (X + c) << 1
	if uint32(cx) <= uint32(cw) {
		goto aa
	}
	aU = cx
ab:
	gc = *(*int32)(unsafe.Add(a, _consts[38]))
	aV = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, gb, aU)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if aV == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	ge = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cy = ge
	cz = aV
ad:
	if c != 0 {
		goto ae
	}
af:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf + c
ag:
	f = 0
j:
	cA = Fn12268(m, l0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if cA == 0 {
		goto B
	}
	s = Fn12266(m, l0, cA, 1)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if s == 0 {
		goto B
	}
	gi = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if gi == 6 {
		goto ah
	}
	if as != 0 {
		goto ai
	}
	gL = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if gL|bj != -1 {
		goto aj
	}
ak:
	gO = *(*int32)(unsafe.Add(a, uint32(s)+76))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	am = *(*int32)(unsafe.Add(a, uint32(al)+64))
	if am != 0 {
		goto al
	}
am:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	cM = *(*int32)(unsafe.Add(a, uint32(al)+36))
	if am != 0 {
		goto an
	}
	a0 = l0 + 468
ao:
	cN = -1
	cO = *(*int32)(unsafe.Add(a, uint32(a0)))
	cP = cO + gO
	if uint32(cP) < uint32(cO) {
		goto ap
	}
	a1 = cP
aq:
	cQ = a1 + 20
	if uint32(cQ) < uint32(a1) {
		goto ar
	}
	aa = cQ
as:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aa
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if cR == 0 {
		goto p
	}
	if uint32(aa) < 1000001 {
		goto p
	}
	if aa != -1 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9340168
	an = 0
	Fn12326(m, l0, 1, 114, 3, an, an, an, an, 8580213, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(s)+40))
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(gV))) = uint8(gW)
i:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch dt {
	case 0:
		goto q
	default:
	case 2:
		goto av
	}
	Fn12329(m, l0, dt, 8750545)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
q:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h9 = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[h9].(func(*base.Module, int32))(m, h8)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bd = 0
	goto y
R:
	bj = -5
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9323215
	ag = 0
	Fn12326(m, l0, 1, 40, 3, ag, ag, ag, ag, 8580213, L+-32)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto i
d:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if h5 <= 1 {
		c = D
		d = E
		goto z
	}
	goto i
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+16))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if h2 == 10 {
		goto aw
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(K)+32))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = h4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = dr + 1
	D = A
	E = B
	goto d
C:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if hZ == 10 {
		goto ay
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(J)+32))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = h1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = dp + 1
	bd = do
	goto y
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = dn
	do = dm
	goto C
r:
	if l2 == 0 {
		do = ar
		goto C
	}
	dm = ar
	dn = aq | 1
	goto D
E:
	dl = 0
	hW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hX = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[hX].(func(*base.Module, int32))(m, hW)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if l1 == 0 {
		ar = dl
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ar = dl
	goto r
F:
	Fn12324(m, l0)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto E
aA:
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk
	A = c + dk
	B = d
	goto c
B:
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if hU <= 1 {
		c = f
		goto z
	}
	goto i
aB:
	if l2 == 0 {
		goto G
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if hu != 0 {
		goto G
	}
	if l1 != 0 {
		goto aC
	}
aD:
	if Q == 0 {
		ao = d
		goto s
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hv == 0 {
		ao = d
		goto s
	}
	if c <= 0 {
		ao = d
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = hw - 1
	ao = d | 2
s:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch dc {
	case 0:
		goto H
	default:
	case 2:
		goto aE
	}
	Fn12329(m, l0, dc, 8750545)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
H:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hA = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[hA].(func(*base.Module, int32))(m, hz)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dm = l - c
	dn = ao
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	D = e
	E = d
	goto d
U:
	au = Fn12263(m, l0, l, 9318624)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if au == 0 {
		goto aF
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ef == 10 {
		goto aG
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)+32))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = eh + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = au + bA
	e = au + c
	goto b
aF:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c <= 0 {
		n = t
		G = c
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(dN-t) < uint32(c) {
		goto aI
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c) < uint32(dR-t) {
		goto aJ
	}
	if uint32(t^2147483647) <= uint32(c) {
		goto aK
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = 240
	bp = (t + c) << 1
	if uint32(bp) <= uint32(bo) {
		goto aL
	}
	av = bp
aM:
	dV = *(*int32)(unsafe.Add(a, _consts[38]))
	aw = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, dU, av)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if aw == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	dY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bq = aw
	br = dY
aO:
	if c != 0 {
		goto aP
	}
aQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bs = dZ + c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs
	n = bs
	G = 0
f:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(d0-n) <= 2 {
		goto aR
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 4 <= uint32(d2-n) {
		goto aS
	}
	if n&-4 == 2147483644 {
		goto aT
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = 240
	bu = n<<1 + 6
	if uint32(bu) <= uint32(bt) {
		goto aU
	}
	ax = bu
aV:
	d6 = *(*int32)(unsafe.Add(a, _consts[38]))
	ay = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, d5, ax)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if ay == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bv = ay
	bw = d8
aX:
	bx = bv + bw
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(bx)+2)) = uint8(d9)
	ea = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eb + 3
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	by = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ec == 10 {
		goto aY
	}
	ee = *(*int32)(unsafe.Add(a, uint32(H)+32))
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = ee + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = by + 1
	e = G
	goto b
aI:
	bm = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dO != 0 {
		n = t
		G = bm
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	n = t
	G = bm
	goto f
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bq = dS
	br = t
	goto aO
aK:
	bn = 0
	dT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dT != 0 {
		n = t
		G = bn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	n = t
	G = bn
	goto f
aL:
	av = bo
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	dX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = dX
	G = 0
	goto f
aP:
	base.MemoryCopy(m, bq+br, dQ-c, c)
	goto aQ
aR:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	goto k
aS:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bv = d3
	bw = n
	goto aX
aT:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d4 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	goto k
aU:
	ax = bt
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	goto k
aY:
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = bz
	ed = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = ed + bz
	goto aZ
aG:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = bB
	eg = *(*int32)(unsafe.Add(a, uint32(I)+28))
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = eg + bB
	goto aH
V:
	bC = F & 255
	if 33 <= uint32(F) {
		goto a0
	}
	bD = bC - 9
	if int32(1)<<(uint(bD)%32)&8388627 != 0 {
		goto a1
	}
	bE = 0
a2:
	if bE == 0 {
		goto a3
	}
	if Q == 0 {
		goto I
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eJ == 0 {
		goto I
	}
	if c <= 0 {
		ai = c
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(eK-R) < uint32(c) {
		goto a4
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c) < uint32(eM-R) {
		goto a5
	}
	if uint32(R^2147483647) <= uint32(c) {
		goto a6
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bT = 240
	bU = (R + c) << 1
	if uint32(bU) <= uint32(bT) {
		goto a7
	}
	aD = bU
a8:
	eQ = *(*int32)(unsafe.Add(a, _consts[38]))
	aE = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, eP, aD)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if aE == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	eS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bV = eS
	bW = aE
ba:
	if c != 0 {
		goto bb
	}
bc:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eT + c
bd:
	ai = 0
t:
	q = ai
	r = d | 2
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	if F != 13 {
		A = q
		B = r
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	if fg != 10 {
		A = q
		B = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+16)) = b9 + 1
	A = q
	B = r
	goto c
a0:
	if bC == bh {
		goto aB
	}
	if F == 60 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	A = c + 1
	B = d
	goto c
be:
	Fn12329(m, l0, 38, 0)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bf
a1:
	bE = base.B2i32(uint32(bD) <= 23)
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9318624
	ah = 0
	Fn12326(m, l0, 1, 9, 3, ah, ah, ah, ah, 8580213, L+-48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c <= 0 {
		o = u
		v = c
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(ek-u) < uint32(c) {
		goto bg
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	en = *(*int32)(unsafe.Add(a, uint32(em)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c) < uint32(eo-u) {
		goto bh
	}
	if uint32(u^2147483647) <= uint32(c) {
		goto bi
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bH = 240
	bI = (u + c) << 1
	if uint32(bI) <= uint32(bH) {
		goto bj
	}
	az = bI
bk:
	es = *(*int32)(unsafe.Add(a, _consts[38]))
	aA = m.T0[es].(func(*base.Module, int32, int32) int32)(m, er, az)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if aA == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	ev = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bJ = aA
	bK = ev
bm:
	if c != 0 {
		goto bn
	}
bo:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bL = ew + c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	o = bL
	v = 0
g:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(ex-o) <= 2 {
		goto bp
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 4 <= uint32(ez-o) {
		goto bq
	}
	if o&-4 == 2147483644 {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bM = 240
	bN = o<<1 + 6
	if uint32(bN) <= uint32(bM) {
		goto bs
	}
	aB = bN
bt:
	eD = *(*int32)(unsafe.Add(a, _consts[38]))
	aC = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, eC, aB)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if aC == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	eF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bO = aC
	bP = eF
bv:
	bQ = bO + bP
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2)) = uint8(eG)
	eH = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI + 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	A = v
	B = d
	goto c
bg:
	bF = 0
	el = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if el != 0 {
		o = u
		v = bF
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	o = u
	v = bF
	goto g
bh:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bJ = ep
	bK = u
	goto bm
bi:
	bG = 0
	eq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eq != 0 {
		o = u
		v = bG
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	o = u
	v = bG
	goto g
bj:
	az = bH
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	eu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = eu
	v = 0
	goto g
bn:
	base.MemoryCopy(m, bJ+bK, en-c, c)
	goto bo
bp:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ey != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	A = v
	B = d
	goto c
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bO = eA
	bP = o
	goto bv
br:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eB != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	A = v
	B = d
	goto c
bs:
	aB = bM
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	A = v
	B = d
	goto c
I:
	if F == 32 {
		goto aA
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c <= 0 {
		p = w
		k = c
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(eU-w) < uint32(c) {
		goto bw
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c) < uint32(eW-w) {
		goto bx
	}
	if uint32(w^2147483647) <= uint32(c) {
		goto by
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = 240
	b0 = (w + c) << 1
	if uint32(b0) <= uint32(bZ) {
		goto bz
	}
	aF = b0
bA:
	e0 = *(*int32)(unsafe.Add(a, _consts[38]))
	aG = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, eZ, aF)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if aG == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b1 = e3
	b2 = aG
bC:
	if c != 0 {
		goto bD
	}
bE:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b3 = e4 + c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
	p = b3
	k = 0
h:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == e5 {
		goto bF
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 <= uint32(e7-p) {
		goto bG
	}
	if p&-2 == 2147483646 {
		goto bH
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b4 = 240
	b5 = p<<1 + 2
	if uint32(b5) <= uint32(b4) {
		goto bI
	}
	aH = b5
bJ:
	fb = *(*int32)(unsafe.Add(a, _consts[38]))
	aI = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, fa, aH)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if aI == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	fd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b6 = fd
	b7 = aI
bL:
	fe = 32
	*(*uint8)(unsafe.Add(a, uint32(b6+b7))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ff + 1
	q = k
	r = d
	goto e
a4:
	bR = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eL != 0 {
		ai = bR
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	q = bR
	r = d | 2
	goto e
a5:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bV = R
	bW = eN
	goto ba
a6:
	bS = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eO != 0 {
		ai = bS
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	q = bS
	r = d | 2
	goto e
a7:
	aD = bT
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	goto bd
bb:
	base.MemoryCopy(m, bV+bW, l-c, c)
	goto bc
bw:
	bX = 0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eV != 0 {
		p = w
		k = bX
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	p = w
	k = bX
	goto h
bx:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b1 = w
	b2 = eX
	goto bC
by:
	bY = 0
	eY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eY != 0 {
		p = w
		k = bY
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	p = w
	k = bY
	goto h
bz:
	aF = bZ
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = e2
	k = 0
	goto h
bD:
	base.MemoryCopy(m, b1+b2, l-c, c)
	goto bE
bF:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e6 != 0 {
		q = k
		r = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	q = k
	r = d
	goto e
bG:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b6 = p
	b7 = e8
	goto bL
bH:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e9 != 0 {
		q = k
		r = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	q = k
	r = d
	goto e
bI:
	aH = b4
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	q = k
	r = d
	goto e
W:
	if c <= 0 {
		g = c
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(fi-S) < uint32(c) {
		goto bM
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c) < uint32(fk-S) {
		goto bN
	}
	if uint32(S^2147483647) <= uint32(c) {
		goto bO
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cc = 240
	cd = (S + c) << 1
	if uint32(cd) <= uint32(cc) {
		goto bP
	}
	aJ = cd
bQ:
	fo = *(*int32)(unsafe.Add(a, _consts[38]))
	aK = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, fn, aJ)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if aK == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	fq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ce = fq
	cf = aK
bS:
	if c != 0 {
		goto bT
	}
bU:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fr + c
bV:
	g = 0
l:
	h = Fn12250(m, l0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if h != 38 {
		goto K
	}
	if as != 0 {
		goto K
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(ft-T) <= 4 {
		goto bW
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 6 <= uint32(fv-T) {
		goto bX
	}
	if 2147483642 <= T {
		goto bY
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cg = 240
	ch = T<<1 + 10
	if uint32(ch) <= uint32(cg) {
		goto bZ
	}
	aL = ch
b0:
	fz = *(*int32)(unsafe.Add(a, _consts[38]))
	aM = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, fy, aL)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if aM == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	fB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ci = aM
	cj = fB
b2:
	ck = ci + cj
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(ck)+4)) = uint8(fC)
	fD = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ck))) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE + 5
	e = g
	goto b
bM:
	ca = 0
	fj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fj != 0 {
		g = ca
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	g = ca
	goto l
bN:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ce = S
	cf = fl
	goto bS
bO:
	cb = 0
	fm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fm != 0 {
		g = cb
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	g = cb
	goto l
bP:
	aJ = cc
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	goto bV
bT:
	base.MemoryCopy(m, ce+cf, l-c, c)
	goto bU
K:
	if h == 32 {
		goto b3
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(fR-V) <= 3 {
		goto b4
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 5 <= uint32(fT-V) {
		goto b5
	}
	if 2147483643 <= V {
		goto b6
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cp = 240
	cq = V<<1 + 8
	if uint32(cq) <= uint32(cp) {
		goto b7
	}
	aP = cq
b8:
	fX = *(*int32)(unsafe.Add(a, _consts[38]))
	aQ = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, fW, aP)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if aQ == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cr = fZ
	cs = aQ
ca:
	j = cr + cs
	if h <= 127 {
		goto cb
	}
	O = 0
	if j == O {
		aj = O
		goto u
	}
	if h < 0 {
		aj = O
		goto u
	}
	if 128 <= uint32(h) {
		goto cc
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(h)
	aj = 1
u:
	ak = aj
v:
	ct = ak
cd:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct + f5
	e = g
	goto b
bW:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fu != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = g
	goto b
bX:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ci = fw
	cj = T
	goto b2
bY:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fx != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = g
	goto b
bZ:
	aL = cg
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	e = g
	goto b
b3:
	if Q == 0 {
		goto ce
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fF != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
		D = g
		E = d | 2
		goto d
	}
ce:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == fG {
		goto cf
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 <= uint32(fI-U) {
		goto cg
	}
	if U&-2 == 2147483646 {
		goto ch
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = 240
	cm = U<<1 + 2
	if uint32(cm) <= uint32(cl) {
		goto ci
	}
	aN = cm
cj:
	fM = *(*int32)(unsafe.Add(a, _consts[38]))
	aO = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, fL, aN)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if aO == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	fO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cn = aO
	co = fO
cl:
	fP = 32
	*(*uint8)(unsafe.Add(a, uint32(cn+co))) = uint8(fP)
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fQ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = g
	E = d
	goto d
cf:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fH != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = g
	E = d
	goto d
cg:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = fJ
	co = U
	goto cl
ch:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fK != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = g
	E = d
	goto d
ci:
	aN = cl
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = g
	E = d
	goto d
b4:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fS != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = g
	goto b
b5:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cr = V
	cs = fU
	goto ca
b6:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fV != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = g
	goto b
b7:
	aP = cp
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	e = g
	goto b
cb:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(h)
	ct = 1
	goto cd
cc:
	f0 = base.B2i32(uint32(h) < 2048)
	if uint32(h) < 2048 {
		goto cm
	}
	if uint32(h) < 65536 {
		goto cn
	}
	if 1114111 < uint32(h) {
		aj = O
		goto u
	}
	aR = 1
	aS = 240
	aT = 18
	W = 12
M:
	f1 = aS | int32(uint32(h)>>(uint(aT)%32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(f1)
	f2 = int32(uint32(h)>>(uint(W)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(f2)
	if uint32(h) < 2048 {
		goto co
	}
	f3 = int32(uint32(h)>>(uint(W-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(f3)
	if aR == 0 {
		goto cp
	}
	f4 = int32(uint32(h)>>(uint(W-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(f4)
	ak = j + 4 - j
	goto v
cm:
	aR = O
	aS = 192
	aT = 6
	W = 0
	goto M
cn:
	aR = O
	aS = 224
	aT = 12
	W = 6
	goto M
co:
	ak = j + 2 - j
	goto v
cp:
	ak = j + 3 - j
	goto v
X:
	cu = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f7 != 0 {
		f = cu
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	f = cu
	goto j
Y:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cy = X
	cz = f9
	goto ad
Z:
	cv = 0
	ga = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ga != 0 {
		f = cv
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	f = cv
	goto j
aa:
	aU = cw
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	goto ag
ae:
	base.MemoryCopy(m, cy+cz, l-c, c)
	goto af
ah:
	cB = *(*int32)(unsafe.Add(a, uint32(s)+40))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if gj != 38 {
		goto N
	}
	if as != 0 {
		goto N
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(gk-Y) <= 4 {
		goto cq
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 6 <= uint32(gm-Y) {
		goto cr
	}
	if 2147483642 <= Y {
		goto cs
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cC = 240
	cD = Y<<1 + 10
	if uint32(cD) <= uint32(cC) {
		goto ct
	}
	aW = cD
cu:
	gr = *(*int32)(unsafe.Add(a, _consts[38]))
	aX = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, gq, aW)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if aX == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	gt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cE = aX
	cF = gt
cw:
	cG = cE + cF
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(cG)+4)) = uint8(gu)
	gv = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(cG))) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gw + 5
	e = f
	goto b
N:
	C = *(*int32)(unsafe.Add(a, uint32(s)+44))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(gx-Z) < uint32(C) {
		goto cx
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(gz-Z) <= uint32(C) {
		goto cy
	}
	aZ = Z
cz:
	if C != 0 {
		goto cA
	}
	cK = aZ
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK + C
	e = f
	goto b
cq:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gl != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = f
	goto b
cr:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cE = gn
	cF = Y
	goto cw
cs:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gp != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = f
	goto b
ct:
	aW = cC
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	e = f
	goto b
cx:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gy != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = f
	goto b
cy:
	if uint32(Z^2147483647) <= uint32(C) {
		goto cC
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cH = 240
	cI = (Z + C) << 1
	if uint32(cI) <= uint32(cH) {
		goto cD
	}
	aY = cI
cE:
	gC = *(*int32)(unsafe.Add(a, _consts[38]))
	cJ = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, gB, aY)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if cJ == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cJ
	gE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aZ = gE
	goto cz
cC:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gA != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = f
	goto b
cD:
	aY = cH
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	e = f
	goto b
cA:
	if C != 0 {
		goto cG
	}
cH:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cK = gG
	goto cB
cG:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, gF+aZ, cB, C)
	goto cH
ai:
	gH = *(*int32)(unsafe.Add(a, uint32(s)+40))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gJ = Fn12256(m, l0, L+-20, gH, s, base.B2i32(Q != 0), L+-24, gI, 1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ != 0 {
		goto cI
	}
	cL = d
cJ:
	D = f
	E = cL
	goto d
cI:
	cL = d | 2
	goto cJ
aj:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn12269(m, l0, s, gM)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto ak
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == gX {
		goto cK
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 <= uint32(gZ-ab) {
		goto cL
	}
	if ab&-2 == 2147483646 {
		goto cM
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = 240
	cX = ab<<1 + 2
	if uint32(cX) <= uint32(cW) {
		goto cN
	}
	a3 = cX
cO:
	g3 = *(*int32)(unsafe.Add(a, _consts[38]))
	a4 = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, g2, a3)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if a4 == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cY = g5
	cZ = a4
cQ:
	g6 = 38
	*(*uint8)(unsafe.Add(a, uint32(cY+cZ))) = uint8(g6)
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g7 + 1
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a5 == 0 {
		goto cR
	}
	c0 = Fn27955(m, a5)
	a = m.M
	c1 = 0
	if c1 < c0 {
		goto cS
	}
	c2 = c1
cT:
	y = c2
cU:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(g8-z) < uint32(y) {
		goto cV
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(ha-z) <= uint32(y) {
		goto cW
	}
	a7 = z
cX:
	if y != 0 {
		goto cY
	}
	c6 = a7
cZ:
	c7 = c6 + y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	x = c7
n:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == hj {
		goto c0
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2 <= uint32(hl-x) {
		goto c1
	}
	if x&-2 == 2147483646 {
		goto c2
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c8 = 240
	c9 = x<<1 + 2
	if uint32(c9) <= uint32(c8) {
		goto c3
	}
	a8 = c9
c4:
	hp = *(*int32)(unsafe.Add(a, _consts[38]))
	a9 = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, ho, a8)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if a9 == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	hr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	da = a9
	db = hr
c6:
	hs = 59
	*(*uint8)(unsafe.Add(a, uint32(da+db))) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ht + 1
	e = f
	goto b
al:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+72)))
	if gP&2 != 0 {
		goto p
	}
	goto am
an:
	a0 = am + 76
	goto ao
ap:
	a1 = cN
	goto aq
ar:
	aa = cN
	goto as
at:
	gR = base.I32_div_u_s(aa, cR)
	cS = -1
	gS = *(*int32)(unsafe.Add(a, uint32(al)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(al)+12))
	cT = cM + (gS - gT)
	if uint32(cT) < uint32(cM) {
		goto c7
	}
	a2 = cT
c8:
	cU = a2 + gQ
	if uint32(cU) < uint32(a2) {
		goto c9
	}
	cV = cU
da:
	if uint32(gR) <= uint32(cV) {
		goto p
	}
	goto au
c7:
	a2 = cS
	goto c8
c9:
	cV = cS
	goto da
cK:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gY != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	goto m
cL:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cY = ab
	cZ = g0
	goto cQ
cM:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	goto m
cN:
	a3 = cW
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	goto m
cR:
	y = 0
	goto cU
cS:
	c2 = c0
	goto cT
cV:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g9 != 0 {
		x = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	x = z
	goto n
cW:
	if uint32(z^2147483647) <= uint32(y) {
		goto db
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c3 = 240
	c4 = (y + z) << 1
	if uint32(c4) <= uint32(c3) {
		goto dc
	}
	a6 = c4
dd:
	hd = *(*int32)(unsafe.Add(a, _consts[38]))
	c5 = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, hc, a6)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if c5 == 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c5
	hg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a7 = hg
	goto cX
db:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hb != 0 {
		x = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	x = z
	goto n
dc:
	a6 = c3
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	hf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = hf
	goto n
cY:
	if y != 0 {
		goto df
	}
dg:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c6 = hi
	goto cZ
df:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, hh+a7, a5, y)
	goto dg
c0:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hk != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = f
	goto b
c1:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	da = hm
	db = x
	goto c6
c2:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hn != 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 114
	e = f
	goto b
c3:
	a8 = c8
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	e = f
	goto b
G:
	if 0 < c {
		goto dh
	}
di:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Q == 0 {
		ap = ad
		aq = d
		goto w
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hM == 0 {
		ap = ad
		aq = d
		goto w
	}
	if ad == 0 {
		ap = ad
		aq = d
		goto w
	}
	dh = ad - 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh
	ap = dh
	aq = d | 2
w:
	di = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if di == 0 {
		goto dj
	}
	hQ = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+di))) = uint8(hQ)
dk:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch dj {
	case 0:
		goto dl
	default:
	case 2:
		goto F
	}
	Fn12329(m, l0, dj, 8750545)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto E
aC:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto aD
aE:
	Fn12324(m, l0)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto H
dh:
	i = L + -20
	hC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(hC-ac) < uint32(c) {
		goto dm
	}
	hE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(hE-ac) <= uint32(c) {
		goto dn
	}
	bb = ac
do:
	if c != 0 {
		goto dp
	}
	dg = bb
dq:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dg + c
o:
	goto di
dm:
	hD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if hD != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 114
	goto o
dn:
	if uint32(ac^2147483647) <= uint32(c) {
		goto dr
	}
	hG = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = 240
	de = (ac + c) << 1
	if uint32(de) <= uint32(dd) {
		goto ds
	}
	ba = de
dt:
	hH = *(*int32)(unsafe.Add(a, _consts[38]))
	df = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, hG, ba)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if df == 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = hJ
	goto do
dr:
	hF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if hF != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 114
	goto o
ds:
	ba = dd
	goto dt
du:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 2
	goto o
dp:
	if c != 0 {
		goto dv
	}
dw:
	hL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = hL
	goto dq
dv:
	hK = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, hK+bb, l-c, c)
	goto dw
dj:
	hN = *(*int32)(unsafe.Add(a, _consts[44]))
	bc = m.T0[hN].(func(*base.Module, int32) int32)(m, 1)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	if bc != 0 {
		hP = 0
		*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(hP)
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2
	goto F
dl:
	if l1 != 0 {
		goto dx
	}
dy:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = hS
	goto r
dx:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l1))) = hR
	goto dy
ay:
	dq = 1
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = dq
	h0 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = h0 + dq
	goto az
aw:
	ds = 1
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = ds
	h3 = *(*int32)(unsafe.Add(a, uint32(K)+28))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = h3 + ds
	goto ax
av:
	Fn12324(m, l0)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn12706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, P, p, q, Q, d, f, x, y, z, R, S, T, U, A, B int32
	var C, V, r, W, X, Y, Z, j, k, aa, ab, D, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var s, E, F, l, aw, G, ax, H, n, g, h, t, ay, az, aA, u int32
	var aB, aC, aD, c, I, J, v, K, i, aE, aF, aG, aH, aI, L, w int32
	var e, aJ, aK, N, aL, aM, aN, aO, O, o int32
	_, _, _, _, _, _, _, _, _, _, _, _ = aa, ac, ae, ag, ai, ak, am, ap, ar, at, aH, aJ
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12395(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch q - 9 {
	case 0, 4:
		goto i
	default:
		o = p
	}
c:
	return o
a:
	return 0
i:
	if l2 == 0 {
		goto j
	}
	d = l2
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(f&48 == 0)&base.B2i32(q == 13)|f&64 != 0 {
		goto l
	}
	if q == 9 {
		goto e
	}
	if f&48 != 0 {
		goto e
	}
	return 0
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	d = Q
	goto k
d:
	if w == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = Fn12597(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != 0 {
		goto n
	}
o:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	o = O
	goto c
l:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == x {
		goto p
	}
	A = f
	B = x
	C = y
q:
	Fn12698(m, b, l1, C, A&1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = B
	goto d
p:
	if d != 0 {
		goto r
	}
	z = 9080330
s:
	R = Fn12707(m, l0, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		o = p
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = U
	B = 1
	C = T
	goto q
r:
	z = d
	goto s
e:
	r = 0
	if d == r {
		j = f
		k = r
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 0 {
		j = f
		k = r
		goto f
	}
	X = Fn12707(m, l0, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		o = p
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Z
	k = 1
f:
	if j&2 == 0 {
		goto t
	}
	s = j
u:
	E = int32(uint32(s)>>4) & 1
	if s&8 != 0 {
		v = E
		goto g
	}
	if l1 == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != 0 {
		goto w
	}
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	H = ax
y:
	n = H
z:
	if n == 0 {
		v = E
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+56))
	h = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if g|h == 0 {
		c = -1
		goto b
	}
	if h != 0 {
		goto A
	}
B:
	if g != 0 {
		goto C
	}
D:
	c = 0
b:
	I = 0
	if I < c {
		goto E
	}
	J = I
F:
	v = J
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if K == 0 {
		w = k
		goto d
	}
	i = K
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if v != 0 {
		goto H
	}
	Fn12709(m, l0, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
I:
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 2 <= uint32(aG-19) {
		goto J
	}
K:
	L = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if L != 0 {
		i = L
		goto G
	}
	w = k
	goto d
t:
	aa = Fn12586(m, b, 15, 9283813)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if D != 0 {
		goto L
	}
	ae = Fn12586(m, b, 3, 9210684)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
M:
	ag = Fn12586(m, b, 1, 9286291)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if d != 0 {
		goto N
	}
O:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch ao {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
h:
	at = Fn12586(m, b, 3, 9335944)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = av
	goto u
L:
	ac = Fn12618(m, b, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto M
N:
	ai = Fn12586(m, b, 11, 9283829)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn12618(m, b, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn12586(m, b, 1, 9286291)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto O
Q:
	ar = Fn12586(m, b, 17, 9273068)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto h
P:
	ap = Fn12586(m, b, 16, 9282024)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto h
v:
	n = 0
	goto z
w:
	l = F
R:
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aw == 14 {
		H = l
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if G != 0 {
		l = G
		goto R
	}
	goto x
A:
	t = 1
	ay = Fn12625(m, h, 9074237)
	a = m.M
	if ay != 0 {
		c = t
		goto b
	}
	az = Fn12625(m, h, 9074202)
	a = m.M
	if az != 0 {
		c = t
		goto b
	}
	aA = Fn12625(m, h, 9074308)
	a = m.M
	if aA != 0 {
		c = t
		goto b
	}
	goto B
C:
	u = 1
	aB = Fn12625(m, g, 8875906)
	a = m.M
	if aB != 0 {
		c = u
		goto b
	}
	aC = Fn12625(m, g, 8875854)
	a = m.M
	if aC != 0 {
		c = u
		goto b
	}
	aD = Fn12625(m, g, 8876015)
	a = m.M
	if aD != 0 {
		c = u
		goto b
	}
	goto D
E:
	J = c
	goto F
H:
	Fn12708(m, l0, i)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto I
J:
	aH = Fn12586(m, b, 1, 9355080)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto K
m:
	return 0
n:
	Fn12184(m, N)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn12135(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	goto o
}
func Fn12708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b8, ev, y, b, ew, ex, b9, ey, i, q, c, r, z, A, ca, ez int32
	var eA, eB, eC, eD, eE, cb, eF, eG, eH, eI, cc, eJ, eK, eL, cd, ce int32
	var cf, eM, eN, eO, eP, eQ, eR, eS, cg, ch, eT, eU, eV, eW, eX, eY int32
	var eZ, ci, as, e0, e1, cj, at, ck, au, av, cl, e2, cm, E, e3, e4 int32
	var e5, e6, aw, f, B, F, e, s, u, v, w, e7, ax, cn, ay, az int32
	var co, e8, cp, G, e9, aA, cq, aB, aC, cr, fa, cs, H, fb, aD, ct int32
	var aE, aF, cu, fc, cv, I, fd, aG, cw, aH, aI, cx, fe, cy, J, ff int32
	var aJ, cz, aK, aL, cA, fg, cB, K, cC, j, t, k, n, fh, cD, L int32
	var cE, aM, aN, cF, fi, cG, N, aO, cH, aP, aQ, cI, fj, cJ, O, aR int32
	var cK, aS, aT, cL, fk, cM, P, aU, cN, aV, aW, cO, fl, cP, Q, aX int32
	var cQ, aY, aZ, cR, fm, cS, R, a0, cT, a1, a2, cU, fn, cV, S, a3 int32
	var cW, a4, a5, cX, fo, cY, T, a6, cZ, a7, a8, c0, fp, c1, U, a9 int32
	var c2, ba, bb, c3, fq, c4, V, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var c5, fA, fB, fC, fD, fE, bc, c6, bd, be, c7, fF, c8, W, bf, c9 int32
	var bg, bh, da, fG, db, X, dc, bi, dd, de, Y, bj, df, bk, bl, dg int32
	var fH, dh, Z, di, fI, aa, fJ, bm, dj, bn, bo, fK, fL, dk, fM, dl int32
	var dm, dn, do, fN, fO, fP, dp, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var dq, fZ, f0, f1, bp, bq, dr, f2, x, f3, ds, br, dt, bs, bt, du int32
	var f4, dv, ab, f5, d, f6, dw, bu, bv, dx, f7, dy, ac, dz, dA, bw int32
	var bx, dB, f8, dC, ad, by, dD, bz, bA, dE, f9, dF, ae, bB, dG, bC int32
	var bD, dH, ga, dI, af, dJ, bE, bF, dK, gb, dL, ag, dM, bG, bH, dN int32
	var gc, dO, ah, dP, bI, bJ, dQ, gd, dR, ai, dS, dT, bK, bL, dU, ge int32
	var dV, aj, bM, dW, bN, bO, dX, gf, dY, ak, bP, dZ, bQ, bR, d0, gg int32
	var d1, al, d2, bS, bT, d3, gh, d4, am, d5, bU, bV, d6, gi, d7, an int32
	var d8, bW, bX, d9, gj, ea, ao, g, h, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, eb, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, ec int32
	var ed, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var bY, gV, ee, bZ, gW, ef, gX, gY, b0, eg, gZ, ap, g0, eh, g1, g2 int32
	var g3, ei, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, aq, ej, hC, hD, ek, o, p, el, hE, hF, hG, hH int32
	var b1, hI, hJ, hK, hL, C, ar, hM, hN, hO, hP, hQ, hR, hS, hT, em int32
	var b2, l, b3, D, b4, hU, hV, hW, en, hX, hY, b5, eo, ep, hZ, eq int32
	var h0, h1, b6, h2, h3, er, es, h4, h5, h6, h7, et, eu, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, b7 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eA, eM, eR, eT, eV, eY, e5, fr, fu, fw, fy, fB, fR, fU, fX, fZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gk, gm, gq, gt, gv, gx, gz, gC, gE, gG, gI, gL, gN, gP, gR, gT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gX, g5, g8, hb, he, hh, hj, hl, ho, hr, ht, hv, hy, hA, hC, hG
	_, _, _, _, _, _, _, _, _, _, _, _ = hI, hK, hN, hP, hR, hV, h4, h6, h8, ia, id, ig
	b8 = 0
	ev = m.G0
	y = ev - 16
	m.G0 = y
	if l1 == b8 {
		goto X
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ex | 16
	b9 = l0 + 24
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = ey
	r = l1
	A = b8
	i = q
	c = r
	z = A
j:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ca != 11 {
		goto ah
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eE != i {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cb != 0 {
		q = c
		r = cb
		i = q
		c = r
		goto j
	}
b:
	if l1 == c {
		goto X
	}
	b2 = c
	b3 = i
	b4 = z
	em = b2
	l = b3
	D = b4
ai:
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hU == 1 {
		goto aj
	}
ak:
	en = *(*int32)(unsafe.Add(a, uint32(em)+24))
	if en != 0 {
		q = l
		r = en
		A = D
		i = q
		c = r
		z = A
		goto j
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if hY != 1 {
		b7 = D
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < b5 {
		goto al
	}
	ep = b5
am:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hZ != 1 {
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if eq&512 != 0 {
		goto k
	}
	if eq&1024 == 0 {
		goto an
	}
	b6 = ep
ao:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if b6 < er {
		goto ap
	}
	es = er
aq:
	h4 = Fn12586(m, h2, h3*es, b9)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
k:
	h6 = Fn12586(m, b, 2, 9212657)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if et == 0 {
		goto Z
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+12))
	if eu == 0 {
		goto Z
	}
	h8 = Fn12618(m, b, eu)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = Fn12586(m, b, 1, 9158226)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
Z:
	ic = *(*int32)(unsafe.Add(a, uint32(l)+8))
	id = Fn12618(m, b, ic)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = Fn12586(m, b, 1, 9154849)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if l != D {
		b7 = D
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ew
	b7 = 0
Y:
	if l1 != l {
		b2 = l
		b3 = hX
		b4 = b7
		em = b2
		l = b3
		D = b4
		goto ai
	}
X:
	m.G0 = y + 16
	return
ar:
	Fn12714(m, l0, c)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto b
as:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aq != 0 {
		goto at
	}
au:
	hC = Fn12586(m, b, 12, 9154423)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto b
av:
	hv = Fn12586(m, b, 1, 9272114)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = Fn12618(m, b, hx)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = Fn12586(m, b, 1, 9156674)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto b
aw:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hn == 0 {
		goto b
	}
	ho = Fn12586(m, b, 4, 9225754)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hr = Fn12618(m, b, hq)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = Fn12586(m, b, 3, 9154651)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto b
ax:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g8 = Fn12586(m, b, 2, 9137938)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hb = Fn12618(m, b, ha)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if g7 != 0 {
		goto ay
	}
	hl = Fn12586(m, b, 2, 9154474)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto b
az:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ap == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g0 != 23247717 {
		goto aA
	}
	g5 = Fn12618(m, b, ap)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto b
aB:
	if l1 == c {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if eI != 1 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cc&512 != 0 {
		goto i
	}
	if cc&1024 == 0 {
		goto aC
	}
aD:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cd < ce {
		goto aE
	}
	cf = ce
aF:
	eM = Fn12586(m, eK, eL*cf, b9)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
i:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eO == i {
		goto aa
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eP == 0 {
		goto aa
	}
	Fn12708(m, l0, c)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto b
aG:
	Fn12713(m, b, c)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto b
aH:
	Fn12712(m, l0, c)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto b
aI:
	Fn12711(m, b, c)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto b
ah:
	switch ca - 1 {
	case 0:
		goto aB
	case 1:
		goto ar
	case 2:
		goto az
	case 3:
		goto as
	case 4:
		goto av
	default:
		goto b
	case 6:
		goto ax
	case 7:
		goto aw
	case 8, 12:
		goto aJ
	case 13:
	case 14:
		goto aI
	case 15:
		goto aH
	case 16:
		goto aG
	case 17:
		goto aK
	}
	Fn12710(m, l0, c)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto b
aK:
	Fn12701(m, b, c, l0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
aJ:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = Fn12706(m, l0, c, ez)
	a = m.M
	eB = m.ExcPending
	if eB == 0 {
		goto b
	}
a:
	return
aC:
	eJ = *(*int32)(unsafe.Add(a, _consts[45]))
	if eJ == 0 {
		goto i
	}
	goto aD
aE:
	cf = cd
	goto aF
aa:
	eR = Fn12586(m, b, 1, 9155420)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cg == 0 {
		goto ab
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	if ch == 0 {
		goto ab
	}
	eT = Fn12618(m, b, ch)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn12586(m, b, 1, 9158226)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
ab:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eY = Fn12618(m, b, eX)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ci != 0 {
		goto aL
	}
aM:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ck = 8708661
	if at == ck {
		goto aN
	}
	if at == 0 {
		goto aO
	}
	au = at
	av = ck
aP:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cl != e2 {
		goto aQ
	}
	cm = 1
	if cl != 0 {
		au = au + cm
		av = av + cm
		goto aP
	}
	E = 1
l:
	if E == 0 {
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e3 != 0 {
		goto m
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e4 != 0 {
		goto m
	}
	e5 = Fn12618(m, b, 9282134)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aw == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = 0
	e = aw
	s = F
	u = F
	v = F
	w = F
aR:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if e7 != 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cn = 8893217
	if ax == cn {
		goto aS
	}
	if ax == 0 {
		goto aT
	}
	ay = ax
	az = cn
aU:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if co != e8 {
		goto aV
	}
	cp = 1
	if co != 0 {
		ay = ay + cp
		az = az + cp
		goto aU
	}
	G = 1
p:
	if G != 0 {
		goto aW
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if e9 != 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cq = 8826753
	if aA == cq {
		goto aX
	}
	if aA == 0 {
		goto aY
	}
	aB = aA
	aC = cq
aZ:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cr != fa {
		goto a0
	}
	cs = 1
	if cr != 0 {
		aB = aB + cs
		aC = aC + cs
		goto aZ
	}
	H = 1
q:
	if H != 0 {
		goto a1
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if fb != 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = 8764604
	if aD == ct {
		goto a2
	}
	if aD == 0 {
		goto a3
	}
	aE = aD
	aF = ct
a4:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cu != fc {
		goto a5
	}
	cv = 1
	if cu != 0 {
		aE = aE + cv
		aF = aF + cv
		goto a4
	}
	I = 1
r:
	if I != 0 {
		goto a6
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if fd == 0 {
		j = s
		t = u
		k = v
		n = w
		goto f
	}
o:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cw = 8764604
	if aG == cw {
		goto a7
	}
	if aG == 0 {
		goto a8
	}
	aH = aG
	aI = cw
a9:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cx != fe {
		goto ba
	}
	cy = 1
	if cx != 0 {
		aH = aH + cy
		aI = aI + cy
		goto a9
	}
	J = 1
s:
	if J == 0 {
		j = s
		t = u
		k = v
		n = w
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	cz = 8708488
	if aJ == cz {
		goto bb
	}
	if aJ == 0 {
		goto bc
	}
	aK = aJ
	aL = cz
bd:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cA != fg {
		goto be
	}
	cB = 1
	if cA != 0 {
		aK = aK + cB
		aL = aL + cB
		goto bd
	}
	K = 1
t:
	if K != 0 {
		goto bf
	}
	cC = s
bg:
	j = cC
	t = u
	k = v
	n = w
f:
	Fn12714(m, l0, e)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cD != 0 {
		e = cD
		s = j
		u = t
		v = k
		w = n
		goto aR
	}
	if n == 0 {
		goto g
	}
	if t != 0 {
		goto g
	}
	if f == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L == 0 {
		goto g
	}
	cE = 9004428
	if L == cE {
		goto bh
	}
	if L == 0 {
		goto bi
	}
	aM = L
	aN = cE
bj:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cF != fi {
		goto bk
	}
	cG = 1
	if cF != 0 {
		aM = aM + cG
		aN = aN + cG
		goto bj
	}
	N = 1
u:
	if N != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cH = 8631466
	if aO == cH {
		goto bl
	}
	if aO == 0 {
		goto bm
	}
	aP = aO
	aQ = cH
bn:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cI != fj {
		goto bo
	}
	cJ = 1
	if cI != 0 {
		aP = aP + cJ
		aQ = aQ + cJ
		goto bn
	}
	O = 1
v:
	if O != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cK = 8426781
	if aR == cK {
		goto bp
	}
	if aR == 0 {
		goto bq
	}
	aS = aR
	aT = cK
br:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cL != fk {
		goto bs
	}
	cM = 1
	if cL != 0 {
		aS = aS + cM
		aT = aT + cM
		goto br
	}
	P = 1
w:
	if P != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cN = 8764668
	if aU == cN {
		goto bt
	}
	if aU == 0 {
		goto bu
	}
	aV = aU
	aW = cN
bv:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cO != fl {
		goto bw
	}
	cP = 1
	if cO != 0 {
		aV = aV + cP
		aW = aW + cP
		goto bv
	}
	Q = 1
x:
	if Q != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cQ = 8630687
	if aX == cQ {
		goto bx
	}
	if aX == 0 {
		goto by
	}
	aY = aX
	aZ = cQ
bz:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cR != fm {
		goto bA
	}
	cS = 1
	if cR != 0 {
		aY = aY + cS
		aZ = aZ + cS
		goto bz
	}
	R = 1
y:
	if R != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cT = 8483688
	if a0 == cT {
		goto bB
	}
	if a0 == 0 {
		goto bC
	}
	a1 = a0
	a2 = cT
bD:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cU != fn {
		goto bE
	}
	cV = 1
	if cU != 0 {
		a1 = a1 + cV
		a2 = a2 + cV
		goto bD
	}
	S = 1
z:
	if S != 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cW = 8693778
	if a3 == cW {
		goto bF
	}
	if a3 == 0 {
		goto bG
	}
	a4 = a3
	a5 = cW
bH:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cX != fo {
		goto bI
	}
	cY = 1
	if cX != 0 {
		a4 = a4 + cY
		a5 = a5 + cY
		goto bH
	}
	T = 1
A:
	if T != 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cZ = 8822255
	if a6 == cZ {
		goto bJ
	}
	if a6 == 0 {
		goto bK
	}
	a7 = a6
	a8 = cZ
bL:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if c0 != fp {
		goto bM
	}
	c1 = 1
	if c0 != 0 {
		a7 = a7 + c1
		a8 = a8 + c1
		goto bL
	}
	U = 1
B:
	if U != 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c2 = 8822085
	if a9 == c2 {
		goto bN
	}
	if a9 == 0 {
		goto bO
	}
	ba = a9
	bb = c2
bP:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if c3 != fq {
		goto bQ
	}
	c4 = 1
	if c3 != 0 {
		ba = ba + c4
		bb = bb + c4
		goto bP
	}
	V = 1
C:
	if V == 0 {
		goto g
	}
e:
	fr = Fn12586(m, B, 5, 9284005)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	Fn12715(m, l0, n)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = Fn12586(m, B, 1, 9286291)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
g:
	if k == 0 {
		goto ac
	}
	if j != 0 {
		goto ac
	}
	fw = Fn12586(m, B, 11, 9283841)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	c5 = k
bR:
	Fn12715(m, l0, c5)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = Fn12586(m, B, 1, 9286291)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
n:
	if i == 0 {
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fD != fE {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = 8948223
	if bc == c6 {
		goto bS
	}
	if bc == 0 {
		goto bT
	}
	bd = bc
	be = c6
bU:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if c7 != fF {
		goto bV
	}
	c8 = 1
	if c7 != 0 {
		bd = bd + c8
		be = be + c8
		goto bU
	}
	W = 1
D:
	if W == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c9 = 8708661
	if bf == c9 {
		goto bW
	}
	if bf == 0 {
		goto bX
	}
	bg = bf
	bh = c9
bY:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if da != fG {
		goto bZ
	}
	db = 1
	if da != 0 {
		bg = bg + db
		bh = bh + db
		goto bY
	}
	X = 1
E:
	if X == 0 {
		goto h
	}
	dc = 1
	bi = 0
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dd == bi {
		bp = dc
		bq = bi
		goto F
	}
	de = c + 12
	Y = dd
b0:
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	df = 8994063
	if bj == df {
		goto b1
	}
	if bj == 0 {
		goto b2
	}
	bk = bj
	bl = df
b3:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dg != fH {
		goto b4
	}
	dh = 1
	if dg != 0 {
		bk = bk + dh
		bl = bl + dh
		goto b3
	}
	Z = 1
G:
	if Z == 0 {
		goto H
	}
	di = Fn12469(m, Y, 8426594, 0, y+12)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if di < 0 {
		goto b5
	}
	if di != 0 {
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dj = 8815322
	if bm != dj {
		goto b6
	}
b7:
	dn = 0
b8:
	do = dn
b9:
	fN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fO = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[fO].(func(*base.Module, int32))(m, fN)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if do == 0 {
		goto h
	}
H:
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if dp != 0 {
		Y = dp
		goto b0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if fQ == 0 {
		bp = dc
		bq = bi
		goto F
	}
	fR = Fn12586(m, b, 1, 9154849)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if fT == 1 {
		goto ca
	}
cb:
	fX = Fn12618(m, b, 9154898)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dq == 0 {
		goto cc
	}
	fZ = Fn12618(m, b, dq)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
cd:
	gT = Fn12586(m, b, 4, 9154642)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bY = de
ce:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if gV != 1 {
		b0 = z
		goto ad
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bY)))
	if ee != 0 {
		goto cf
	}
cg:
	gX = Fn12586(m, b, 1, 9355080)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	b0 = z
ad:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 <= eg {
		goto ch
	}
ci:
	gZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	q = c
	r = gZ
	A = b0
	i = q
	c = r
	z = A
	goto j
aL:
	as = ci
cj:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12701(m, e0, as, l0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if cj != 0 {
		as = cj
		goto cj
	}
	goto aM
aN:
	E = 1
	goto l
aO:
	E = 0
	goto l
aQ:
	E = 0
	goto l
aS:
	G = 1
	goto p
aT:
	G = 0
	goto p
aV:
	G = 0
	goto p
aW:
	j = s
	t = e
	k = v
	n = w
	goto f
aX:
	H = 1
	goto q
aY:
	H = 0
	goto q
a0:
	H = 0
	goto q
a1:
	j = s
	t = u
	k = v
	n = e
	goto f
a2:
	I = 1
	goto r
a3:
	I = 0
	goto r
a5:
	I = 0
	goto r
a6:
	j = s
	t = u
	k = e
	n = w
	goto f
a7:
	J = 1
	goto s
a8:
	J = 0
	goto s
ba:
	J = 0
	goto s
bb:
	K = 1
	goto t
bc:
	K = 0
	goto t
be:
	K = 0
	goto t
bf:
	cC = e
	goto bg
bh:
	N = 1
	goto u
bi:
	N = 0
	goto u
bk:
	N = 0
	goto u
bl:
	O = 1
	goto v
bm:
	O = 0
	goto v
bo:
	O = 0
	goto v
bp:
	P = 1
	goto w
bq:
	P = 0
	goto w
bs:
	P = 0
	goto w
bt:
	Q = 1
	goto x
bu:
	Q = 0
	goto x
bw:
	Q = 0
	goto x
bx:
	R = 1
	goto y
by:
	R = 0
	goto y
bA:
	R = 0
	goto y
bB:
	S = 1
	goto z
bC:
	S = 0
	goto z
bE:
	S = 0
	goto z
bF:
	T = 1
	goto A
bG:
	T = 0
	goto A
bI:
	T = 0
	goto A
bJ:
	U = 1
	goto B
bK:
	U = 0
	goto B
bM:
	U = 0
	goto B
bN:
	V = 1
	goto C
bO:
	V = 0
	goto C
bQ:
	V = 0
	goto C
ac:
	if j == 0 {
		goto n
	}
	if k != 0 {
		goto n
	}
	fy = Fn12586(m, B, 7, 9283853)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	c5 = j
	goto bR
cc:
	gR = Fn12586(m, b, 5, 9164328)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto cd
ck:
	gP = Fn12586(m, b, 1, 9154849)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	bY = c + 12
	goto ce
F:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dr != 0 {
		goto cl
	}
cm:
	x = 0
	if c == x {
		h = -1
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f3 != 1 {
		g = x
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ds != 0 {
		goto cn
	}
co:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f5 != 0 {
		g = x
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		g = x
		goto d
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch f6 - 97 {
	case 0:
		goto cp
	case 1:
		goto cq
	case 2:
		goto cr
	default:
		g = x
	case 5:
		goto cs
	case 7:
		goto ct
	case 8:
		goto cu
	case 11:
		goto cv
	case 12:
		goto cw
	case 15:
		goto cx
	}
d:
	h = g
c:
	if bq^1|base.B2i32(h != 1) != 0 {
		goto ae
	}
	gk = Fn12586(m, b, 3, 9154643)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b
h:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f1 != 0 {
		goto ck
	}
	bp = 0
	bq = 1
	goto F
bS:
	W = 1
	goto D
bT:
	W = 0
	goto D
bV:
	W = 0
	goto D
bW:
	X = 1
	goto E
bX:
	X = 0
	goto E
bZ:
	X = 0
	goto E
b1:
	Z = 1
	goto G
b2:
	Z = 0
	goto G
b4:
	Z = 0
	goto G
b5:
	if b != 0 {
		goto cy
	}
cz:
	aa = 0
	Fn12202(m, aa, aa, aa, 7, aa)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto H
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	goto cz
b6:
	if bm == 0 {
		goto cA
	}
	bn = bm
	bo = dj
cB:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+uint32(_consts[46]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[46]))))
	dl = fL - fM
	if dl != 0 {
		dn = dl
		goto b8
	}
	dm = 1
	if dk != 0 {
		bn = bn + dm
		bo = bo + dm
		goto cB
	}
	goto b7
cA:
	do = -1
	goto b9
ca:
	fU = Fn12586(m, b, 1, 9355080)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn12716(m, l0)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto cb
ae:
	gm = Fn12586(m, b, 1, 9154849)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if bp == 0 {
		goto af
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if gp == 1 {
		goto cC
	}
cD:
	gt = Fn12618(m, b, 9154898)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eb != 0 {
		goto cE
	}
	gx = Fn12586(m, b, 5, 9164328)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
cF:
	gz = Fn12586(m, b, 4, 9154642)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if gB != 1 {
		goto af
	}
	gC = Fn12586(m, b, 1, 9355080)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
af:
	gE = Fn12586(m, b, 2, 9212657)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ec == 0 {
		goto ag
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if ed == 0 {
		goto ag
	}
	gG = Fn12618(m, b, ed)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = Fn12586(m, b, 1, 9158226)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
ag:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gL = Fn12618(m, b, gK)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = Fn12586(m, b, 1, 9154849)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto b
cl:
	f2 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	if f2 != 0 {
		goto ae
	}
	goto cm
cn:
	br = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	dt = 8708595
	if br == dt {
		goto cG
	}
	if br == 0 {
		goto cH
	}
	bs = br
	bt = dt
cI:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if du != f4 {
		goto cJ
	}
	dv = 1
	if du != 0 {
		bs = bs + dv
		bt = bt + dv
		goto cI
	}
	ab = 1
I:
	if ab == 0 {
		g = x
		goto d
	}
	goto co
cG:
	ab = 1
	goto I
cH:
	ab = 0
	goto I
cJ:
	ab = 0
	goto I
cx:
	d8 = 8699761
	if d == d8 {
		goto cK
	}
	if d == 0 {
		goto cL
	}
	bW = d
	bX = d8
cM:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if d9 != gj {
		goto cN
	}
	ea = 1
	if d9 != 0 {
		bW = bW + ea
		bX = bX + ea
		goto cM
	}
	ao = 1
J:
	g = base.B2i32(ao != 0)
	goto d
cw:
	d5 = 8994063
	if d == d5 {
		goto cO
	}
	if d == 0 {
		goto cP
	}
	bU = d
	bV = d5
cQ:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if d6 != gi {
		goto cR
	}
	d7 = 1
	if d6 != 0 {
		bU = bU + d7
		bV = bV + d7
		goto cQ
	}
	an = 1
K:
	h = base.B2i32(an != 0)
	goto c
cv:
	d2 = 8721464
	if d == d2 {
		goto cS
	}
	if d == 0 {
		goto cT
	}
	bS = d
	bT = d2
cU:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if d3 != gh {
		goto cV
	}
	d4 = 1
	if d3 != 0 {
		bS = bS + d4
		bT = bT + d4
		goto cU
	}
	am = 1
L:
	h = base.B2i32(am != 0)
	goto c
cu:
	dS = 1
	dT = 8764668
	if d == dT {
		goto cW
	}
	if d == 0 {
		goto cX
	}
	bK = d
	bL = dT
cY:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dU != ge {
		goto cZ
	}
	dV = 1
	if dU != 0 {
		bK = bK + dV
		bL = bL + dV
		goto cY
	}
	aj = 1
M:
	if aj != 0 {
		g = dS
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = 8436948
	if bM == dW {
		goto c0
	}
	if bM == 0 {
		goto c1
	}
	bN = bM
	bO = dW
c2:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if dX != gf {
		goto c3
	}
	dY = 1
	if dX != 0 {
		bN = bN + dY
		bO = bO + dY
		goto c2
	}
	ak = 1
N:
	if ak != 0 {
		g = dS
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = 8418305
	if bP == dZ {
		goto c4
	}
	if bP == 0 {
		goto c5
	}
	bQ = bP
	bR = dZ
c6:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if d0 != gg {
		goto c7
	}
	d1 = 1
	if d0 != 0 {
		bQ = bQ + d1
		bR = bR + d1
		goto c6
	}
	al = 1
O:
	h = base.B2i32(al != 0)
	goto c
ct:
	dP = 8594918
	if d == dP {
		goto c8
	}
	if d == 0 {
		goto c9
	}
	bI = d
	bJ = dP
da:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dQ != gd {
		goto db
	}
	dR = 1
	if dQ != 0 {
		bI = bI + dR
		bJ = bJ + dR
		goto da
	}
	ai = 1
P:
	h = base.B2i32(ai != 0)
	goto c
cs:
	dM = 8822255
	if d == dM {
		goto dc
	}
	if d == 0 {
		goto dd
	}
	bG = d
	bH = dM
de:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dN != gc {
		goto df
	}
	dO = 1
	if dN != 0 {
		bG = bG + dO
		bH = bH + dO
		goto de
	}
	ah = 1
Q:
	h = base.B2i32(ah != 0)
	goto c
cr:
	dJ = 8704718
	if d == dJ {
		goto dg
	}
	if d == 0 {
		goto dh
	}
	bE = d
	bF = dJ
di:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dK != gb {
		goto dj
	}
	dL = 1
	if dK != 0 {
		bE = bE + dL
		bF = bF + dL
		goto di
	}
	ag = 1
R:
	h = base.B2i32(ag != 0)
	goto c
cq:
	dz = 1
	dA = 8619687
	if d == dA {
		goto dk
	}
	if d == 0 {
		goto dl
	}
	bw = d
	bx = dA
dm:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dB != f8 {
		goto dn
	}
	dC = 1
	if dB != 0 {
		bw = bw + dC
		bx = bx + dC
		goto dm
	}
	ad = 1
S:
	if ad != 0 {
		g = dz
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = 8801599
	if by == dD {
		goto do
	}
	if by == 0 {
		goto dp
	}
	bz = by
	bA = dD
dq:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dE != f9 {
		goto dr
	}
	dF = 1
	if dE != 0 {
		bz = bz + dF
		bA = bA + dF
		goto dq
	}
	ae = 1
T:
	if ae != 0 {
		g = dz
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dG = 8456680
	if bB == dG {
		goto ds
	}
	if bB == 0 {
		goto dt
	}
	bC = bB
	bD = dG
du:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dH != ga {
		goto dv
	}
	dI = 1
	if dH != 0 {
		bC = bC + dI
		bD = bD + dI
		goto du
	}
	af = 1
U:
	h = base.B2i32(af != 0)
	goto c
cp:
	dw = 9003668
	if d == dw {
		goto dw
	}
	if d == 0 {
		goto dx
	}
	bu = d
	bv = dw
dy:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dx != f7 {
		goto dz
	}
	dy = 1
	if dx != 0 {
		bu = bu + dy
		bv = bv + dy
		goto dy
	}
	ac = 1
V:
	h = base.B2i32(ac != 0)
	goto c
dw:
	ac = 1
	goto V
dx:
	ac = 0
	goto V
dz:
	ac = 0
	goto V
dk:
	ad = 1
	goto S
dl:
	ad = 0
	goto S
dn:
	ad = 0
	goto S
do:
	ae = 1
	goto T
dp:
	ae = 0
	goto T
dr:
	ae = 0
	goto T
ds:
	af = 1
	goto U
dt:
	af = 0
	goto U
dv:
	af = 0
	goto U
dg:
	ag = 1
	goto R
dh:
	ag = 0
	goto R
dj:
	ag = 0
	goto R
dc:
	ah = 1
	goto Q
dd:
	ah = 0
	goto Q
df:
	ah = 0
	goto Q
c8:
	ai = 1
	goto P
c9:
	ai = 0
	goto P
db:
	ai = 0
	goto P
cW:
	aj = 1
	goto M
cX:
	aj = 0
	goto M
cZ:
	aj = 0
	goto M
c0:
	ak = 1
	goto N
c1:
	ak = 0
	goto N
c3:
	ak = 0
	goto N
c4:
	al = 1
	goto O
c5:
	al = 0
	goto O
c7:
	al = 0
	goto O
cS:
	am = 1
	goto L
cT:
	am = 0
	goto L
cV:
	am = 0
	goto L
cO:
	an = 1
	goto K
cP:
	an = 0
	goto K
cR:
	an = 0
	goto K
cK:
	ao = 1
	goto J
cL:
	ao = 0
	goto J
cN:
	ao = 0
	goto J
cC:
	gq = Fn12586(m, b, 1, 9355080)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn12716(m, l0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto cD
cE:
	gv = Fn12618(m, b, eb)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto cF
cf:
	bZ = ee
dA:
	gW = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	switch gW - 3 {
	case 0, 2:
		goto dB
	default:
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bZ)+24))
	if ef != 0 {
		bZ = ef
		goto dA
	}
	goto cg
dB:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	b0 = c
	goto ad
ch:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eg + 1
	goto ci
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if eh != 0 {
		goto dC
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g3 != 0 {
		goto dD
	}
	ei = 2
dE:
	Fn12585(m, g2, ap, -1, ei)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto b
dC:
	Fn12617(m, b, ap, eh)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto b
dD:
	ei = 0
	goto dE
ay:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hd != 0 {
		goto dF
	}
dG:
	hj = Fn12586(m, b, 2, 9154474)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto b
dF:
	he = Fn12586(m, b, 1, 9298503)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hh = Fn12618(m, b, hg)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto dG
dH:
	ek = ej
	o = aq
	p = aq
dI:
	el = ek & 255
	if el != 93 {
		goto dJ
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if hE != 93 {
		goto dK
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if hF != 62 {
		goto dL
	}
	hG = Fn12586(m, b, 9, 9006245)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	b1 = o + 2
	hI = Fn12586(m, b, b1-p, p)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = Fn12586(m, b, 3, 9154432)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	C = b1
	ar = b1
W:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	ek = hM
	o = C + 1
	p = ar
	goto dI
at:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ej != 0 {
		goto dH
	}
	goto au
dM:
	if o == p {
		goto b
	}
	hN = Fn12586(m, b, 9, 9006245)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = Fn12618(m, b, p)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = Fn12586(m, b, 3, 9154432)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto b
dJ:
	if el == 0 {
		goto dM
	}
	C = o
	ar = p
	goto W
dK:
	C = o
	ar = p
	goto W
dL:
	C = o
	ar = p
	goto W
aj:
	hV = Fn12586(m, b, 1, 9355080)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto ak
al:
	eo = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eo
	ep = eo
	goto am
an:
	h0 = *(*int32)(unsafe.Add(a, _consts[45]))
	if h0 == 0 {
		goto k
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b6 = h1
	goto ao
ap:
	es = b6
	goto aq
}
func Fn12709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, aE, aF, aG, k, aH, b, c, g, i, h, j, l, H, aI, aJ int32
	var aK, aL, aM, I, aN, aO, aP, aQ, J, aR, aS, aT, K, L, N, aU int32
	var aV, aW, aX, aY, aZ, a0, O, P, a1, a2, a3, a4, a5, a6, a7, Q int32
	var t, a8, a9, R, S, u, ba, T, U, V, bb, bc, bd, be, bf, bg int32
	var bh, W, X, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, Y, v int32
	var bt, Z, bu, p, bv, bw, bx, by, bz, aa, bA, q, bB, ab, bC, bD int32
	var bE, ac, bF, bG, bH, bI, ad, bJ, bK, bL, ae, af, ag, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, ah, b9, ca, cb, ai, aj, ak, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, r, al, ct, cu int32
	var am, e, f, an, cv, cw, cx, cy, w, cz, cA, cB, cC, n, s, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, x, y, d, z, o, A, cM, cN int32
	var cO, cP, ao, cQ, cR, B, ap, aq, cS, ar, cT, cU, C, cV, cW, as int32
	var at, cX, cY, cZ, c0, au, av, c1, c2, c3, c4, c5, c6, c7, c8, aw int32
	var c9, da, ax, db, D, E, ay, dc, dd, az, aA, de, df, aB, aC, aD int32
	var dg, dh, F, di int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJ, aU, aZ, a1, a3, a6, bd, bg, bi, bk, bn, br, bv, by, bG, bM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bP, bS, bX, b0, b2, b6, cc, cf, ci, ck, cm, cp, cr, ct, cx, cz
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cE, cG, cI, cO, cX, cZ, c1, c3, c6, c9, de, dg
	G = 0
	aE = m.G0
	m.G0 = aE - 32
	aF = m.G0
	if aF < G {
		goto s
	}
	if l1 == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = l0 + 24
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = l1
	h = aH
	l = G
	c = g
	i = h
	j = l
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H != 11 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aM != i {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 0 {
		g = I
		h = c
		c = g
		i = h
		goto f
	}
b:
	if l1 == c {
		goto k
	}
	y = c
	z = i
	A = j
	x = y
	d = z
	o = A
u:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cM != 1 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(cN-19) < 2 {
		goto l
	}
	cO = Fn12586(m, b, 1, 9355080)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ao != 0 {
		g = ao
		h = d
		l = o
		c = g
		i = h
		j = l
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cR != 1 {
		F = o
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < B {
		goto v
	}
	aq = B
w:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cS != 1 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ar&512 != 0 {
		goto g
	}
	if ar&1024 == 0 {
		goto x
	}
	C = aq
y:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if C < as {
		goto z
	}
	at = as
A:
	cX = Fn12586(m, cV, cW*at, k)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
g:
	cZ = Fn12586(m, b, 2, 9212657)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if au == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if av == 0 {
		goto n
	}
	c1 = Fn12618(m, b, av)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = Fn12586(m, b, 1, 9158226)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
n:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c6 = Fn12618(m, b, c5)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c8 != 2 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == 0 {
		goto h
	}
	c9 = Fn12586(m, aw, 1, 9355080)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax <= 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = 0
	E = db
	ay = ax
B:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	az = ay - D
	if az < E {
		goto C
	}
	aA = E
D:
	de = Fn12586(m, dc, dd*aA, k)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = aB + D
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC < aD {
		D = aC
		E = aB
		ay = aD
		goto B
	}
h:
	dg = Fn12586(m, b, 1, 9154849)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if d != o {
		F = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG
	F = 0
m:
	if d != l1 {
		y = d
		z = cQ
		A = F
		x = y
		d = z
		o = A
		goto u
	}
k:
	di = m.G0
	m.G0 = di + 32
	return
s:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn12701(m, b, c, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
F:
	Fn12714(m, l0, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
G:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r != 0 {
		goto H
	}
I:
	ct = Fn12586(m, b, 12, 9154423)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
J:
	cm = Fn12586(m, b, 1, 9272114)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cp = Fn12618(m, b, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn12586(m, b, 1, 9156674)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto b
K:
	if l1 == c {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b8 != 1 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ah&512 != 0 {
		goto c
	}
	if ah&1024 == 0 {
		goto L
	}
M:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ai < aj {
		goto N
	}
	ak = aj
O:
	cc = Fn12586(m, ca, cb*ak, k)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
c:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ce == 0 {
		goto b
	}
	cf = Fn12586(m, b, 4, 9225754)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ci = Fn12618(m, b, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn12586(m, b, 3, 9154651)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
P:
	if l1 == c {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bI != 1 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad&512 != 0 {
		goto d
	}
	if ad&1024 == 0 {
		goto Q
	}
R:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ae < af {
		goto S
	}
	ag = af
T:
	bM = Fn12586(m, bK, bL*ag, k)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
d:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bP = Fn12586(m, b, 2, 9137938)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = Fn12618(m, b, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bO != 0 {
		goto U
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b4 == 2 {
		goto V
	}
W:
	b6 = Fn12586(m, b, 2, 9154474)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
X:
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if q == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bB != 23247717 {
		goto Y
	}
	bG = Fn12618(m, b, q)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
Z:
	if l1 == c {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aQ != 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J&512 != 0 {
		goto e
	}
	if J&1024 == 0 {
		goto aa
	}
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if K < L {
		goto ac
	}
	N = L
ad:
	aU = Fn12586(m, aS, aT*N, k)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aW == i {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX == 0 {
		goto o
	}
	Fn12709(m, l0, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
ae:
	Fn12713(m, b, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
af:
	Fn12712(m, l0, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
ag:
	Fn12711(m, b, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
t:
	switch H - 1 {
	case 0:
		goto Z
	case 1:
		goto F
	case 2:
		goto X
	case 3:
		goto G
	case 4:
		goto J
	default:
		goto b
	case 6:
		goto P
	case 7:
		goto K
	case 8, 12:
		goto ah
	case 13:
	case 14:
		goto ag
	case 15:
		goto af
	case 16:
		goto ae
	case 17:
		goto E
	}
	Fn12710(m, l0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = Fn12706(m, l0, c, aI)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	return
aa:
	aR = *(*int32)(unsafe.Add(a, _consts[45]))
	if aR == 0 {
		goto e
	}
	goto ab
ac:
	N = K
	goto ad
o:
	aZ = Fn12586(m, b, 1, 9155420)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if O == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		goto p
	}
	a1 = Fn12618(m, b, P)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn12586(m, b, 1, 9158226)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = Fn12618(m, b, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Q != 0 {
		goto ai
	}
aj:
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if S != 0 {
		goto ak
	}
al:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		goto am
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch Y - 1 {
	case 0:
		goto an
	case 1:
		goto q
	default:
		p = j
	}
i:
	bv = Fn12586(m, b, 1, 9154849)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bx == 1 {
		goto ao
	}
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 <= aa {
		goto aq
	}
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = bA
	h = c
	l = p
	c = g
	i = h
	j = l
	goto f
ai:
	t = Q
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12701(m, a8, t, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if R != 0 {
		t = R
		goto as
	}
	goto aj
ak:
	u = S
at:
	Fn12714(m, l0, u)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if T != 0 {
		u = T
		goto at
	}
	goto al
am:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bb&4 == 0 {
		goto au
	}
	if V == 2 {
		goto av
	}
aw:
	bg = Fn12586(m, b, 3, 9212656)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if W == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X == 0 {
		goto r
	}
	bi = Fn12618(m, b, X)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn12586(m, b, 1, 9158226)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
r:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bn = Fn12618(m, b, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bp == 2 {
		goto ax
	}
ay:
	br = Fn12586(m, b, 1, 9154849)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
au:
	if V == 2 {
		goto az
	}
aA:
	bd = Fn12586(m, b, 2, 9154644)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
az:
	Fn12702(m, l0, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto aA
av:
	Fn12702(m, l0, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto aw
ax:
	Fn12702(m, l0, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ay
q:
	Fn12702(m, l0, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	p = j
	goto i
an:
	v = U
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(bt-3) <= 2 {
		goto aC
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if Z != 0 {
		v = Z
		goto aB
	}
	if Y != 2 {
		p = j
		goto i
	}
	goto q
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = c
	goto i
ao:
	by = Fn12586(m, b, 1, 9355080)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa + 1
	goto ar
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ab != 0 {
		goto aD
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bE != 0 {
		goto aE
	}
	ac = 2
aF:
	Fn12585(m, bD, q, -1, ac)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
aD:
	Fn12617(m, b, q, ab)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
aE:
	ac = 0
	goto aF
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[45]))
	if bJ == 0 {
		goto d
	}
	goto R
S:
	ag = ae
	goto T
U:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bU != 0 {
		goto aG
	}
aH:
	b2 = Fn12586(m, b, 2, 9154474)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bV == 2 {
		goto aI
	}
	bX = Fn12586(m, b, 1, 9298503)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b0 = Fn12618(m, b, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto aH
aI:
	Fn12702(m, l0, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto aJ
V:
	Fn12702(m, l0, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto W
L:
	b9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b9 == 0 {
		goto c
	}
	goto M
N:
	ak = ai
	goto O
aK:
	am = al
	e = r
	f = r
aL:
	an = am & 255
	if an != 93 {
		goto aM
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cv != 93 {
		goto aN
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cw != 62 {
		goto aO
	}
	cx = Fn12586(m, b, 9, 9006245)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	w = e + 2
	cz = Fn12586(m, b, w-f, f)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn12586(m, b, 3, 9154432)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	n = w
	s = w
j:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	am = cD
	e = n + 1
	f = s
	goto aL
H:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if al != 0 {
		goto aK
	}
	goto I
aP:
	if e == f {
		goto b
	}
	cE = Fn12586(m, b, 9, 9006245)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn12618(m, b, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn12586(m, b, 3, 9154432)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
aM:
	if an == 0 {
		goto aP
	}
	n = e
	s = f
	goto j
aN:
	n = e
	s = f
	goto j
aO:
	n = e
	s = f
	goto j
v:
	ap = B - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = ap
	goto w
x:
	cT = *(*int32)(unsafe.Add(a, _consts[45]))
	if cT == 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = cU
	goto y
z:
	at = C
	goto A
C:
	aA = az
	goto D
}
func Fn12710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var d, y, z, A, B, C, D, E, F, G, H, I, e, f, J, K int32
	var L, N, g, c, O, h, P, Q int32
	_, _, _, _, _, _, _, _ = i, l, p, t, w, F, H, P
	if l1 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto c
	}
	i = Fn12586(m, b, 10, 9294725)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn12618(m, b, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if o != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if v == 0 {
		goto g
	}
	w = Fn12586(m, b, 8, 9294045)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = l1 + 56
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12619(m, b, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if E != 0 {
		goto b
	}
	F = Fn12586(m, b, 1, 9154849)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
c:
	return
a:
	return
f:
	p = Fn12586(m, b, 8, 9294959)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Fn12619(m, b, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn12586(m, b, 1, 9298503)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = l1 + 56
	goto h
b:
	H = Fn12586(m, b, 3, 9326545)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f != 0 {
		goto i
	}
j:
	Fn12233(m, e, 8855, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 4294967295
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	P = Fn12586(m, b, 2, 9154433)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if J != l1 {
		goto d
	}
	goto j
k:
	c = g
l:
	Fn12709(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		c = h
		goto l
	}
	goto e
	goto e
}
func Fn13504(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, dU, dV, bz, dW, dX, dY, dZ, d0, b, d1, bA, d2, K, aC, d3 int32
	var w, d4, bB, d5, x, d6, ab, d7, d8, d9, bC, ea, eb, ec, ed, ee int32
	var ef, aD, ac, aE, bD, eg, eh, ei, ej, bE, ek, el, em, bF, ad, ae int32
	var en, eo, ep, eq, er, es, et, aF, eu, ev, ew, ex, ey, bG, ez, bH int32
	var eA, eB, eC, eD, bI, eE, eF, eG, eH, eI, bJ, eJ, eK, eL, eM, eN int32
	var bK, eO, eP, eQ, eR, eS, bL, eT, eU, eV, eW, eX, eY, bM, eZ, e0 int32
	var e1, bN, e2, e3, e4, e5, e6, bO, bP, e7, e8, e9, fa, fb, fc, fd int32
	var bQ, fe, ff, aG, bR, aH, fg, aI, bS, bT, fh, aJ, fi, fj, fk, bU int32
	var bV, bW, fl, af, bX, B, ag, fm, fn, fo, fp, L, N, q, fq, y int32
	var fr, fs, ft, h, o, fu, fv, fw, fx, fy, fz, fA, fB, fC, bY, fD int32
	var fE, bZ, fF, ah, aK, aL, k, fG, ai, b0, b1, fH, aM, fI, fJ, i int32
	var g, fK, fL, fM, fN, b2, fO, fP, fQ, b3, aN, z, b4, aj, aO, b5 int32
	var C, b6, fR, fS, fT, aP, b7, A, b8, t, aQ, O, fU, fV, b9, fW int32
	var D, fX, fY, ca, fZ, P, cb, Q, cc, aR, f0, f1, cd, f2, E, R int32
	var S, f3, f4, f5, f6, f7, ce, f8, cf, aS, r, f9, aT, ga, gb, aU int32
	var aV, cg, gc, ch, gd, ge, gf, ci, gg, cj, ck, gh, gi, gj, cl, gk int32
	var gl, cm, gm, gn, gp, gq, ak, gr, al, gs, gt, gu, cn, gv, gw, gx int32
	var gy, gz, co, gA, gB, cp, gC, gD, gE, cq, gF, cr, gG, gH, cs, gI int32
	var gJ, ct, u, aW, gK, j, gL, gM, cu, gN, gO, cv, gP, gQ, gR, gS int32
	var gT, T, aX, cw, cx, aY, aZ, gU, gV, cy, cz, cA, gW, am, cB, cC int32
	var a0, gX, gY, gZ, an, c, g0, a1, cD, cE, g1, a2, cF, g2, g3, g4 int32
	var cG, g5, g6, g7, g8, g9, cH, ha, hb, cI, cJ, hc, a3, hd, a4, he int32
	var a5, a6, a7, cK, hf, hg, hh, cL, a8, cM, cN, hi, hj, cO, ao, hk int32
	var p, hl, hm, a9, hn, cP, ba, s, ap, ho, F, cQ, cR, cS, bb, G int32
	var bc, U, cT, bd, cU, cV, aq, ar, cW, cX, hp, cY, be, as, cZ, hq int32
	var hr, hs, ht, c0, bf, hu, c1, bg, c2, hv, hw, c3, c4, c5, hx, hy int32
	var c6, hz, c7, at, V, bh, au, H, bi, bj, c8, W, c9, da, db, dc int32
	var dd, de, hA, df, av, bk, hB, bl, hC, dg, dh, hD, di, dj, dk, dl int32
	var I, hE, bm, hF, hG, bn, hH, X, Y, dm, dn, bo, do, dp, dq, dr int32
	var ds, hI, dt, hJ, du, dv, bp, hK, hL, hM, dw, hN, dx, hO, hP, hQ int32
	var hR, hS, l, dy, dz, hT, dA, dB, bq, hU, dC, dD, hV, dE, br, bs int32
	var aw, dF, hW, bt, hX, hY, hZ, dG, h0, h1, dH, dI, h2, h3, dJ, h4 int32
	var Z, dK, ax, aa, h5, h6, h7, bu, h8, h9, ia, dL, bv, ay, n, az int32
	var aA, aB, ib, ic, dM, id, dN, bw, ie, ig, ih, dO, ii, ij, ik, il int32
	var im, in, io, ip, dP, dQ, d, e, f, iq, ir, dR, is, dS, it, bx int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int64
	var v, iK, dT, by, iL, iM int64
	_, _, _, _, _, _, _, _, _ = eo, ev, eA, eW, fs, fP, gi, gp, ib
	J = 0
	if l0 == J {
		goto I
	}
	dX = Fn13445(m, 2097152)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		bx = J
		goto t
	}
	dZ = Fn13396(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ < 0 {
		goto J
	}
	b = Fn15839(m, 1032, 8987124, 4234)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if b == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	bA = Fn16041(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bA
	K = 524303
	if bA == 0 {
		goto L
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 20480
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iu = m.T0[d3].(func(*base.Module) int64)(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 102400
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iu
	w = Fn15732(m, 9065, 9066)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if w != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w == 0 {
		goto O
	}
	bB = Fn16853(m)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	if bB == 0 {
		goto P
	}
	x = Fn15839(m, 12, 8983120, 102)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if x != 0 {
		goto Q
	}
R:
	aD = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aD
	if aD == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = 0
	ac = -208
	aE = b + 736
U:
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
	if bD == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)))
	eh = Fn16069(m, bD)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bE = Fn13540(m, eg, eh, ej)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE
	if bE != 0 {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	em = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = el | em
u:
	bF = ac + 8
	if bF != 0 {
		ac = bF
		aE = aE + 4
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = 0
	ad = b + 840
	ae = -120
V:
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	eo = Fn14963(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)))
	er = Fn16069(m, en)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+672))
	aF = Fn15034(m, eq, er, et)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn14964(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF
	if aF == 0 {
		goto W
	}
	bG = Fn15111(m, aF)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if bG <= 0 {
		bN = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ad+60))) = bG
Y:
	bH = ae + 8
	if bH != 0 {
		ad = ad + 4
		ae = bH
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	eA = Fn14963(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bI = Fn15667(m, eC, 9132865, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if bI == 0 {
		goto Z
	}
	Fn15666(m, bI)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
aa:
	eH = *(*int32)(unsafe.Add(a, uint32(b)))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bJ = Fn15425(m, eH, 9092375, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if bJ == 0 {
		goto ab
	}
	Fn15424(m, bJ)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
ac:
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bK = Fn15425(m, eM, 9091681, eN)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if bK == 0 {
		goto ad
	}
	Fn15424(m, bK)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
ae:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bL = Fn15667(m, eR, 9132863, eS)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if bL == 0 {
		goto af
	}
	Fn15666(m, bL)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
ag:
	eW = Fn14964(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+684)) = iv
	iw = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = iw
	ix = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = ix
	eY = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = eY
	iy = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = iy
	iz = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = iz
	iA = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = iA
	iB = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+676)) = iB
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = bM
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = eZ | 3336
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+1012))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = e0 | 160
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = e1 | 528
	bN = 1
X:
	if bN == 0 {
		goto ah
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	e3 = Fn15989(m, e2, 9114, b)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 != 0 {
		goto ai
	}
	bO = 0
aj:
	if bO == 0 {
		goto ak
	}
	bP = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)))
	e8 = Fn15989(m, e7, 9116, b)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		af = bP
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+992))
	if fa == 0 {
		bX = 1
		goto al
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn15841(m, fb, 8987455, 705)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+992))
	bQ = Fn15744(m, fd, 8, 8987455, 706)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bQ
	if bQ == 0 {
		af = bP
		goto m
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+992))
	if ff == 0 {
		af = 1
		goto m
	}
	aG = 4
	bR = J
	aH = 32
am:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+988))
	aI = fg + aH
	bS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bS != 0 {
		aJ = bS
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aI-16)))
	if bT != 0 {
		aJ = bT
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aI-24)))
	aJ = fh
v:
	fi = Fn16078(m, aJ)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bU = fk + aG
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	*(*int32)(unsafe.Add(a, uint32(bU-4))) = fi
	bV = 1
	bW = bR + bV
	fl = *(*int32)(unsafe.Add(a, uint32(b)+992))
	if uint32(bW) < uint32(fl) {
		aG = aG + 8
		bR = bW
		aH = aH + 60
		goto am
	}
	af = bV
m:
	bX = af
al:
	if bX == 0 {
		goto an
	}
	B = 0
	ag = Fn15594(m)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if b == 0 {
		R = B
		S = B
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+116))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+992))
	N = L + 31
	q = Fn15744(m, N, 60, 8987455, 2329)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if q == 0 {
		R = B
		S = q
		goto h
	}
	if ag == 0 {
		R = B
		S = q
		goto h
	}
	y = Fn15744(m, N, 2, 8987455, 2333)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if y == 0 {
		R = B
		S = q
		goto h
	}
	fs = Fn14963(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	h = B
ao:
	o = h + q
	fu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = fu
	iC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(o))) = iI
	fv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	if fv == 0 {
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	fx = *(*int32)(unsafe.Add(a, uint32(b+840+fw<<2)))
	if fx != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o+36))) = 0
x:
	bZ = h + 60
	if bZ != 1860 {
		h = bZ
		goto ao
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+992))
	if fF != 0 {
		goto ap
	}
aq:
	fP = Fn14964(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	b3 = 0
	aN = b3
	z = b3
ar:
	b4 = 1
	aj = aN + b4
	aO = aN<<(uint(b4)%32) + 23321600
as:
	if N != 0 {
		goto at
	}
	b8 = aj + 1
	if b8 != 35 {
		aj = b8
		aO = aO + 2
		goto as
	}
	E = z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = E
	R = 1
	S = 0
h:
	Fn15841(m, S, 8987455, 2429)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	Fn15841(m, 0, 8987455, 2430)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn15598(m, ag)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if R == 0 {
		goto au
	}
	f6 = Fn13432(m, b, 9167977)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		goto av
	}
	ce = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+992))
	cf = 9
	aS = f8 + cf
	if uint32(aS) < uint32(cf) {
		aU = ce
		goto y
	}
	r = Fn15839(m, 96, 8975150, 71)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if r == 0 {
		aU = ce
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aS
	aT = Fn15744(m, aS, 20, 8975150, 76)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aT
	if aT == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r)+92)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+80)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = 9036
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	aU = r
y:
	aV = aU
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
	if aV == 0 {
		goto ay
	}
	cg = 4332
	gc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ch = b + 8
	gd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ge = Fn13436(m, b, gc, ch, b+12, 9080352, gd)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		goto az
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci == 0 {
		goto aA
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = gg
aB:
	if cj <= 0 {
		goto aC
	}
	ck = Fn16940(m)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ck
	if ck == 0 {
		goto aD
	}
	gi = Fn14963(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cl = 0
	gk = Fn15034(m, cl, 9175069, cl)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gk
	cm = 0
	gm = Fn15034(m, cm, 9201853, cm)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gm
	gp = Fn14964(m)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	ak = Fn16444(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if ak != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	if ak == 0 {
		goto aG
	}
	al = Fn16444(m)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if al != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = al
	if al == 0 {
		goto aJ
	}
	gt = Fn15809(m, 1, b, b+152)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto aK
	}
	cn = Fn15839(m, 64, 8987124, 4366)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cn
	if cn == 0 {
		dS = b
		goto aL
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+40)))
	if gx&8 == 0 {
		goto aM
	}
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 70368744194048
	co = 0
	gA = Fn16293(m, co, b+344, 16, co)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA <= 0 {
		goto z
	}
	cp = 0
	gC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	gD = Fn16289(m, cp, gC, 32, cp)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD <= 0 {
		goto z
	}
	cq = 0
	gF = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cr = 32
	gG = Fn16289(m, cq, gF+cr, cr, cq)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if 0 < gG {
		goto aO
	}
z:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iJ | 16384
aO:
	cs = 0
	gI = Fn16289(m, cs, b+452, 32, cs)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI <= 0 {
		goto aP
	}
	if b != 0 {
		goto aQ
	}
	ct = 0
aR:
	if ct == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = 70368744177664
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = -1
	iK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iK | 1179648
	u = 0
	aW = 1
	gK = m.G0
	j = gK - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	if b == u {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 8472173
	gO = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = Fn15762(m, gO, 23)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if cv == 0 {
		goto aU
	}
	T = cv
aV:
	if T == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aX == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cw == 0 {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if cx == 0 {
		goto i
	}
	aY = u
	aZ = cw
aW:
	gU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gV = Fn27948(m, gU, 8472173)
	a = m.M
	if gV == 0 {
		goto aX
	}
	cy = aY + 1
	if cx != cy {
		aY = cy
		aZ = aZ + 12
		goto aW
	}
i:
	cz = 0
aY:
	if cz == 0 {
		goto aZ
	}
	gW = *(*int32)(unsafe.Add(a, uint32(j)+24))
	am = 0
	if T == am {
		an = am
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cB == 0 {
		an = am
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cC == 0 {
		an = am
		goto n
	}
	a0 = cC + gW*12
	gX = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(j+28))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	an = gZ
n:
	c = Fn15839(m, 60, 8983775, 1059)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if c == 0 {
		goto a0
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g1 != 0 {
		goto a1
	}
a2:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn15841(m, g6, 8983775, 1109)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if b != 0 {
		goto a3
	}
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dT
A:
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = Fn15765(m, cI)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if cJ != 0 {
		goto a4
	}
	a3 = 2
a5:
	hd = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	if hd == 9009 {
		goto a6
	}
	a4 = a3 | 8
a7:
	he = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	if he == 9009 {
		goto a8
	}
	a5 = a4 | 4
a9:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&1 != 0 {
		goto ba
	}
	a7 = a5
bb:
	if a6&2 != 0 {
		goto bc
	}
	cK = a7
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = cK | a6
	hf = Fn15760(m, cI)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if hh == 0 {
		goto be
	}
	cL = 0
	a8 = cL
	cM = cL
bf:
	cN = an + a8<<3
	hi = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = hj
	cO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hk = m.G0
	p = hk - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cO
	if cO == 0 {
		goto bg
	}
	cP = 0
	ba = p + 28
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	if s == cP {
		V = cP
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap != 0 {
		goto bh
	}
	c5 = 1
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hx&c5 == 0 {
		at = c5
		goto o
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if hy != 45 {
		V = 0
		goto j
	}
	c6 = 0
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hz == c6 {
		at = c6
		goto o
	}
	c7 = s + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(ba))) = c7
	at = 1
o:
	V = at
j:
	if V == 0 {
		goto B
	}
	bh = 0
	au = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if au == bh {
		I = bh
		goto C
	}
	H = bh
	bi = 23318320
bj:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[67]))))
	c8 = 8
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&c8 != 0 {
		goto bk
	}
	c9 = bj & c8
bl:
	if c9 != 0 {
		goto f
	}
	da = 4
	if W&da != 0 {
		goto bm
	}
	db = bj & da
bn:
	if db != 0 {
		goto f
	}
	dc = 32
	if W&dc != 0 {
		goto bo
	}
	dd = bj & dc
bp:
	if dd != 0 {
		goto f
	}
	if W&1 == 0 {
		goto D
	}
	de = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	if de == 0 {
		goto D
	}
	hA = Fn27948(m, de, au)
	a = m.M
	if hA == 0 {
		dl = bi
		goto E
	}
D:
	if W&2 == 0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	if df == 0 {
		goto f
	}
	av = df
	bk = au
bq:
	hB = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bl = Fn15801(m, hB)
	a = m.M
	hC = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	dg = Fn15801(m, hC)
	a = m.M
	if bl != dg {
		di = dg
		goto br
	}
	dh = 1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if hD != 0 {
		av = av + dh
		bk = bk + dh
		goto bq
	}
	di = bl
br:
	if bl-di == 0 {
		goto bs
	}
f:
	dj = 16
	dk = H + dj
	if dk != 976 {
		H = dk
		bi = bi + dj
		goto bj
	}
	I = 0
C:
	if I == 0 {
		goto B
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(I)+14)))
	if hE == 4 {
		goto bt
	}
	if ao != 0 {
		goto bu
	}
	bp = -3
bv:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hK&16 == 0 {
		l = bp
		goto d
	}
	Fn14959(m)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	Fn14960(m, 8983775, 999, 8884924)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if ao != 0 {
		goto bw
	}
	dw = 9154436
bx:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = au
	Fn14961(m, 20, 384, 8560230, p+16)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	l = bp
d:
	m.G0 = p + 32
	dy = cM + base.B2i32(l <= 0)
	dz = a8 + 1
	hT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(dz) < uint32(hT) {
		a8 = dz
		cM = dy
		goto bf
	}
	dA = dy
by:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dB != 0 {
		goto bz
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bq == 0 {
		goto g
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if hU != 0 {
		goto g
	}
	dC = bq + 1784
bA:
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD == 0 {
		goto g
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hV&64 == 0 {
		goto g
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dE == 0 {
		goto g
	}
	br = 4
	bs = 0
	aw = dE
	dF = 0
bB:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(hW+bs)))
	if bt == 0 {
		Z = aw
		goto p
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(hX+br)))
	if hY != 0 {
		Z = aw
		goto p
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hZ&32 == 0 {
		Z = aw
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dG != 0 {
		goto bC
	}
	dH = 1
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dI != 0 {
		goto bE
	}
	dJ = dH
bF:
	if dJ <= 0 {
		dL = 0
		goto bG
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Z = h4
p:
	dK = dF + 1
	if uint32(dK) < uint32(Z) {
		br = br + 20
		bs = bs + 4
		aw = Z
		dF = dK
		goto bB
	}
g:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ax != 0 {
		goto bH
	}
bI:
	dL = 1
bG:
	bv = 0
	ay = hf
	n = c
	az = base.B2i32(dA|base.B2i32(dL == bv) == bv)
	aA = aW
	aB = base.B2i32(cJ == bv)
q:
	ib = Fn15760(m, ay)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	dM = 0
	if n != 0 {
		goto bJ
	}
bK:
	m.G0 = j + 32
	if aA != 0 {
		goto bL
	}
	dP = 0
bM:
	if az != 0 {
		goto bN
	}
	dQ = dP
bO:
	if dQ != 0 {
		bx = b
		goto t
	}
	d = 4485
	e = b
	f = 419
b:
	Fn14959(m)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	Fn14960(m, 8987124, d, 8419131)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	dR = 0
	Fn14961(m, 20, f, dR, dR)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	dS = e
aL:
	Fn13463(m, dS)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
K:
	bx = 0
t:
	return bx
I:
	Fn14959(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn14960(m, 8987124, 4221, 8419131)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bz = 0
	Fn14961(m, 20, 196, bz, bz)
	a = m.M
	dW = m.ExcPending
	if dW == 0 {
		return 0
	}
a:
	return 0
J:
	d = 4230
	e = J
	f = 269
	goto b
L:
	d = 4246
	e = b
	f = K
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 9070
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 9069
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 9067
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 9068
	goto N
O:
	d = 4278
	e = b
	f = K
	goto b
P:
	d = 4283
	e = b
	f = 524299
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	ab = Fn16444(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if ab != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ab
	if ab != 0 {
		aD = x
		goto S
	}
	Fn14959(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn14960(m, 8983120, 116, 8419170)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bC = 0
	Fn14961(m, 50, 524303, bC, bC)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn15841(m, eb, 8983120, 134)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn16460(m, ed, 9596)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn15841(m, x, 8983120, 136)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto R
bP:
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 9595
	goto bQ
T:
	d = 4289
	e = b
	f = 524338
	goto b
W:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	ey = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = ex | ey
	goto Y
Z:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+1012))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = eF | 2
	goto aa
ab:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = eK | 258
	goto ac
ad:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = eP | 132
	goto ae
af:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+1012))
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = eU | 8
	goto ag
ah:
	d = 4296
	e = b
	f = 524308
	goto b
ai:
	e5 = Fn13498(m, b, 92, 0, 9190732)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bO = e5
	goto aj
ak:
	d = 4301
	e = b
	f = 524308
	goto b
an:
	d = 4307
	e = b
	f = 524308
	goto b
w:
	fy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	fz = Fn15595(m, ag, fy)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz == 0 {
		goto bR
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bY = Fn15646(m, fB, ag, fC)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if bY == 0 {
		goto bS
	}
bT:
	Fn15645(m, bY)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto x
bR:
	*(*int32)(unsafe.Add(a, uint32(o+36))) = 0
	goto x
bS:
	*(*int32)(unsafe.Add(a, uint32(o+36))) = 0
	goto bT
ap:
	ah = 0
	aK = J
	aL = y + 62
bU:
	k = ah + q
	fG = *(*int32)(unsafe.Add(a, uint32(b)+988))
	ai = fG + ah
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(ai+4))))
	*(*uint16)(unsafe.Add(a, uint32(k+1868))) = uint16(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(ai+24)))
	fH = *(*int32)(unsafe.Add(a, uint32(ai)))
	aM = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	*(*int32)(unsafe.Add(a, uint32(k+1864))) = aM
	*(*int32)(unsafe.Add(a, uint32(k+1860))) = fH
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(b0)
	if b1 != 0 {
		goto bV
	}
	i = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(k+1872))) = i
	if i <= 808 {
		goto bX
	}
	if i <= 1016 {
		goto bY
	}
	if i == 1017 {
		goto bZ
	}
	if i == 1143 {
		goto b0
	}
	if i == 1192 {
		goto b1
	}
k:
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(k+1876))) = g
	fK = Fn16078(m, aM)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+1884))) = aK + 9
	*(*int32)(unsafe.Add(a, uint32(k+1880))) = fK
	fM = Fn16078(m, aM)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+1916))) = -1
	*(*int64)(unsafe.Add(a, uint32(k+1908))) = -4294966524
	*(*int32)(unsafe.Add(a, uint32(k+1892))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+1888))) = fM
	*(*int64)(unsafe.Add(a, uint32(k+1900))) = 3315714752512
	*(*int32)(unsafe.Add(a, uint32(k+1896))) = int32(uint32(fp^-1)>>3) & 1
	b2 = aK + 1
	fO = *(*int32)(unsafe.Add(a, uint32(b)+992))
	if uint32(b2) < uint32(fO) {
		ah = ah + 60
		aK = b2
		aL = aL + 2
		goto bU
	}
	goto aq
bV:
	fI = Fn16078(m, b1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	i = fI
	goto bW
b0:
	g = 14
	goto c
bZ:
	g = 13
	goto c
b1:
	g = 12
	goto c
b2:
	g = 11
	goto c
b3:
	g = 10
	goto c
b4:
	g = 8
	goto c
b5:
	g = 7
	goto c
b6:
	g = 6
	goto c
b7:
	g = 5
	goto c
b8:
	g = 4
	goto c
b9:
	g = 3
	goto c
ca:
	g = 2
	goto c
cb:
	g = 1
	goto c
bX:
	if i <= 671 {
		goto cc
	}
	switch i - 672 {
	case 0:
		goto b8
	case 1:
		goto b7
	case 2:
		goto b2
	case 3:
		goto b3
	default:
		goto k
	}
cc:
	if i == 4 {
		g = 0
		goto c
	}
	if i == 64 {
		goto cb
	}
	if i != 114 {
		goto k
	}
	g = 9
	goto c
bY:
	switch i - 976 {
	case 0:
		goto b5
	case 1, 2, 3, 4, 5:
		goto k
	case 6:
		goto b6
	case 7:
		goto b4
	default:
	}
	switch i - 809 {
	case 0:
		goto ca
	default:
		goto k
	case 6:
		goto b9
	}
cd:
	if uint32(N) < 32 {
		E = A
		goto e
	}
	if L != 1 {
		goto ce
	}
	Q = A
	cc = 31
cf:
	aR = q + cc*60
	f0 = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	if f0 == 0 {
		E = Q
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aR)+40))
	if f1 != 0 {
		E = Q
		goto e
	}
	cd = 1
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+8)))
	*(*uint16)(unsafe.Add(a, uint32(y+Q<<(uint(cd)%32)))) = uint16(f2)
	E = Q + cd
	goto e
at:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	C = q + 40
	b6 = -31
cg:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(C-32))))
	if b5 == fR {
		goto ch
	}
	b7 = b6 + 1
	if L != b7 {
		C = C + 60
		b6 = b7
		goto cg
	}
	A = z
r:
	if aj == 34 {
		goto cd
	}
	aN = aj
	z = A
	goto ar
ch:
	fS = *(*int32)(unsafe.Add(a, uint32(C-4)))
	if fS == 0 {
		A = z
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	if fT != 0 {
		A = z
		goto r
	}
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	*(*uint16)(unsafe.Add(a, uint32(y+z<<(uint(aP)%32)))) = uint16(b5)
	A = z + aP
	goto r
ce:
	t = q
	aQ = 0
	O = A
ci:
	fU = *(*int32)(unsafe.Add(a, uint32(t+1896)))
	if fU == 0 {
		D = O
		goto F
	}
	fV = *(*int32)(unsafe.Add(a, uint32(t+1900)))
	if fV != 0 {
		D = O
		goto F
	}
	b9 = 1
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(t+1868))))
	*(*uint16)(unsafe.Add(a, uint32(y+O<<(uint(b9)%32)))) = uint16(fW)
	D = O + b9
F:
	fX = *(*int32)(unsafe.Add(a, uint32(t+1956)))
	if fX == 0 {
		P = D
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(t+1960)))
	if fY != 0 {
		P = D
		goto G
	}
	ca = 1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(t+1928))))
	*(*uint16)(unsafe.Add(a, uint32(y+D<<(uint(ca)%32)))) = uint16(fZ)
	P = D + ca
G:
	cb = aQ + 2
	if L&-2 != cb {
		t = t + 120
		aQ = cb
		O = P
		goto ci
	}
	if L&1 == 0 {
		E = P
		goto e
	}
	Q = P
	cc = aQ + 33
	goto cf
au:
	d = 4313
	e = b
	f = 524308
	goto b
av:
	d = 4318
	e = b
	f = 524308
	goto b
aw:
	Fn15841(m, r, 8975150, 78)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	aV = 0
	goto ax
ay:
	d = 4323
	e = b
	f = 524308
	goto b
az:
	d = cg
	e = b
	f = 161
	goto b
aA:
	cj = -1
	goto aB
aC:
	d = cg
	e = b
	f = 161
	goto b
aD:
	d = 4338
	e = b
	f = 524299
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 9071
	goto aF
aG:
	d = 4352
	e = b
	f = K
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 9071
	goto aI
aJ:
	d = 4357
	e = b
	f = K
	goto b
aK:
	d = 4362
	e = b
	f = K
	goto b
aM:
	gy = Fn13429(m)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gy
	goto aN
aP:
	d = 4391
	e = b
	f = 524324
	goto b
aQ:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = 1024
	ct = 1
	goto aR
aS:
	d = 4397
	e = b
	f = 524308
	goto b
cj:
	ay = 0
	n = u
	az = u
	aA = aW
	aB = 1
	goto q
aT:
	Fn14959(m)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	Fn14960(m, 8983812, 49, 8765479)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cu = 0
	Fn14961(m, 20, 786690, cu, cu)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto cj
aU:
	gQ = Fn15759(m)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = Fn15762(m, gQ, 23)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	T = gS
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(j+24))) = aY
	cz = 1
	goto aY
aZ:
	cA = 0
	ay = cA
	n = cA
	az = u
	aA = aW
	aB = 1
	goto q
a0:
	a1 = 0
	ay = a1
	n = a1
	az = u
	aA = a1
	aB = 1
	goto q
a1:
	a2 = cE
	cF = u
ck:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2+a2)))
	Fn15841(m, g3, 8983775, 1108)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cG = cF + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(cG) < uint32(g5) {
		a2 = a2 + 4
		cF = cG
		goto ck
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b + 204
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b + 236
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g8 + 16
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+992))
	cH = Fn15839(m, g9<<2+36, 8983775, 1201)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cH
	if cH == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+992))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hb + 9
	goto A
a4:
	a3 = 18
	goto a5
a6:
	a4 = a3
	goto a7
a8:
	a5 = a4
	goto a9
ba:
	a7 = a5 & -3
	goto bb
bc:
	cK = a7 & -2
	goto bd
be:
	dA = 0
	goto by
bg:
	Fn14959(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn14960(m, 8983775, 974, 8884924)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	a9 = 0
	Fn14961(m, 20, 385, a9, a9)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	l = a9
	goto d
B:
	dx = -2
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hO&16 == 0 {
		l = dx
		goto d
	}
	Fn14959(m)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	Fn14960(m, 8983775, 1007, 8884924)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p))) = hR
	Fn14961(m, 20, 386, 8560369, p)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	l = dx
	goto d
bh:
	ho = Fn27955(m, s)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ho) <= uint32(F) {
		V = 0
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cQ&1 == 0 {
		goto cl
	}
	if F == 0 {
		goto cm
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cR == 0 {
		goto cn
	}
	cS = 1
	bb = s + cS
	G = ap
	bc = F - cS
	U = cR
co:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if U != cT {
		aq = G
		ar = U
		goto s
	}
	if cT == 0 {
		aq = G
		ar = U
		goto s
	}
	if bc == 0 {
		aq = G
		ar = U
		goto s
	}
	bd = 1
	cU = G + bd
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cV != 0 {
		bb = bb + bd
		G = cU
		bc = bc - bd
		U = cV
		goto co
	}
	aq = cU
	ar = 0
s:
	cW = aq
	cX = ar
cp:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	cY = cX - hp
cq:
	if cY != 0 {
		V = 0
		goto j
	}
cl:
	if cQ&2 != 0 {
		goto cr
	}
	c3 = F
	c4 = s
cs:
	c7 = c4 + c3
	goto bi
cm:
	cY = 0
	goto cq
cn:
	cW = ap
	cX = 0
	goto cp
cr:
	be = 0
	if F == be {
		goto ct
	}
	as = be
cu:
	cZ = s + as
	hq = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	hr = Fn15801(m, hq)
	a = m.M
	hs = int32(*(*int8)(unsafe.Add(a, uint32(ap+as))))
	ht = Fn15801(m, hs)
	a = m.M
	c0 = hr - ht
	if c0 != 0 {
		bg = c0
		goto H
	}
	bf = 0
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if hu == bf {
		bg = bf
		goto H
	}
	c1 = as + 1
	if uint32(c1) < uint32(F) {
		as = c1
		goto cu
	}
	bg = bf
H:
	c2 = bg
cv:
	if c2 != 0 {
		at = be
		goto o
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(ba)))
	c3 = hv
	c4 = hw
	goto cs
ct:
	c2 = 0
	goto cv
E:
	I = dl
	goto C
bs:
	dl = H + 23318320
	goto E
bk:
	c9 = 0
	goto bl
bm:
	db = 0
	goto bn
bo:
	dd = 0
	goto bp
bt:
	bm = I - 23318320
	if 481 <= uint32(bm) {
		goto cw
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X == 0 {
		goto cx
	}
	by = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[72])))
	Y = 1
	dm = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[73])))
	dn = dm & Y
	bo = dm & 3840
	if bo != 0 {
		goto cy
	}
	if dn == 0 {
		goto cz
	}
	iM = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = iM & (by ^ -1)
	l = Y
	goto d
cw:
	Fn14959(m)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	Fn14960(m, 8983775, 961, 8645662)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	bn = 0
	Fn14961(m, 20, 786691, bn, bn)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	l = bn
	goto d
cx:
	l = 1
	goto d
cy:
	if bo == 256 {
		goto cA
	}
	if bo != 512 {
		l = Y
		goto d
	}
	do = 36
cB:
	dp = *(*int32)(unsafe.Add(a, uint32(do+c)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = base.I32_wrap_i64(by)
	if dn != 0 {
		goto cC
	}
	ds = dq | dr
cD:
	*(*int32)(unsafe.Add(a, uint32(dp))) = ds
	l = Y
	goto d
cA:
	do = 32
	goto cB
cC:
	ds = dq & (dr ^ -1)
	goto cD
cz:
	iL = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = iL | by
	l = Y
	goto d
bu:
	hI = *(*int32)(unsafe.Add(a, uint32(I)))
	dt = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if 0 < dt {
		goto cE
	}
	du = -2
	if dt == du {
		goto cF
	}
	dv = 0
cG:
	bp = dv
	goto bv
cE:
	l = 2
	goto d
cF:
	dv = du
	goto cG
bw:
	dw = ao
	goto bx
bz:
	dC = dB + 216
	goto bA
bC:
	h0 = Fn13577(m, dG, bt, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	dH = h0
	goto bD
bE:
	h2 = Fn13574(m, dI, bt, 1)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	dJ = h2
	goto bF
bH:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa != 0 {
		goto cH
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bu != 0 {
		goto cI
	}
	Fn16460(m, ax, 9020)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	goto bI
cH:
	if aa == 0 {
		goto l
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if h5 != 0 {
		goto l
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+1996))
	Fn16460(m, h6, 9020)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+1996)) = ax
	goto l
cI:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)+180))
	Fn16460(m, h8, 9020)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+180)) = ax
	goto l
bJ:
	id = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if id != 0 {
		goto cJ
	}
cK:
	ij = *(*int32)(unsafe.Add(a, uint32(n)+24))
	Fn15841(m, ij, 8983775, 1109)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	il = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn15841(m, il, 8983775, 1118)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(n)+56))
	Fn16460(m, in, 9020)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	Fn15841(m, n, 8983775, 1120)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto bK
cJ:
	dN = dM
	bw = dM
cL:
	ie = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(ie+bw)))
	Fn15841(m, ig, 8983775, 1108)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dO = dN + 1
	ii = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(dO) < uint32(ii) {
		dN = dO
		bw = bw + 4
		goto cL
	}
	goto cK
bL:
	dP = aB
	goto bM
bN:
	dQ = 1
	goto bO
}
func Fn20090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ab, b, D, E, ac, ad, ae, af, ag, ah, ai, e, F, f, G int32
	var n, aj, ak, o, al, am, p, H, q, an, ao, r, s, ap, I, J int32
	var t, u, aq, g, ar, v, h, as, w, K, at, au, L, av, i, N int32
	var O, x, aw, y, j, ax, z, k, ay, A, P, az, aA, Q, R, B int32
	var S, aB, aC, aD, T, aE, C, U, V, aF, W, X, c, aG, Y, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, Z, aT, aU, aa, aV int32
	var l int32
	_, _, _ = ah, aN, aP
	d = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	if l0 == d {
		l = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch D - 109 {
	case 0, 9:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto j
	default:
	}
	if D == 186 {
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8891348
	E = 21
	Fn19851(m, E, 8598610, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 188644
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796037
	Fn19851(m, 21, 9005116, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = E
b:
	m.G0 = b + 32
	return l
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if ae&8 != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < e {
		goto m
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if O != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if R != 0 {
		goto q
	}
r:
	Fn20091(m, l0, 68)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T <= 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = aE + 4
	U = T
s:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if V != 0 {
		goto t
	}
u:
	W = U - 1
	if W != 0 {
		C = C + 16
		U = W
		goto s
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if X != 0 {
		goto v
	}
w:
	aT = 167
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(aT)
	Fn19929(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		l = d
		goto b
	}
a:
	return 0
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, af, l0, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 1 {
		goto x
	}
	H = d
y:
	q = *(*int32)(unsafe.Add(a, uint32(F+H<<4)+4))
	if q == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = ao
h:
	r = e
	s = 0
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(ap+s<<4)+12))
	if I == 0 {
		i = r
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if J == 0 {
		i = r
		goto i
	}
	t = J
A:
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+43)))
	if aq != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if g == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == ar {
		goto B
	}
	v = g
C:
	h = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if h == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as != l0 {
		v = h
		goto C
	}
	w = h
	K = v + 24
D:
	at = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(K))) = at
	Fn19954(m, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if L != 0 {
		t = L
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = av
i:
	N = s + 1
	if N < i {
		r = i
		s = N
		goto z
	}
	goto n
x:
	f = F + 20
	G = d
E:
	n = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if n != 0 {
		goto F
	}
G:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto H
	}
I:
	p = G + 2
	if e&2147483646 != p {
		f = f + 32
		G = p
		goto E
	}
	if e&1 == 0 {
		goto h
	}
	H = p
	goto y
F:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ak
	goto G
H:
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = am
	goto I
B:
	w = g
	K = u + 52
	goto D
o:
	x = O
J:
	aw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if y == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if j == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == ax {
		goto K
	}
	z = j
L:
	k = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if k == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if ay != l0 {
		z = k
		goto L
	}
	A = k
	P = z + 24
M:
	az = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = az
	Fn19954(m, A)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q != 0 {
		x = Q
		goto J
	}
	goto p
K:
	A = j
	P = y + 52
	goto M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = 0
	B = R
N:
	S = *(*int32)(unsafe.Add(a, uint32(B)+24))
	Fn19954(m, B)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if S != 0 {
		B = S
		goto N
	}
	goto r
g:
	aa = 5
	Fn19930(m, l0, aa, 8522611, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	l = aa
	goto b
t:
	aF = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aF != 0 {
		goto g
	}
	goto u
v:
	c = X
O:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = aG
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y != 0 {
		goto P
	}
Q:
	aJ = *(*int32)(unsafe.Add(a, _consts[74]))
	if aJ != 0 {
		goto R
	}
S:
	aR = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[aR].(func(*base.Module, int32))(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if Z != 0 {
		c = Z
		goto O
	}
	goto w
P:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[Y].(func(*base.Module, int32))(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto Q
R:
	aK = *(*int32)(unsafe.Add(a, _consts[76]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25702016
	aO = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = aO - aL
	aP = 25702052
	aQ = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = aQ - 1
	goto S
}
func Fn21872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, ep, c, eq, er, b, cc, es, et, cd, eu, ev, ew, n, an, ex int32
	var ce, ey, cf, ez, eA, eB, cg, eC, eD, eE, bi, eF, eG, eH, eI, eJ int32
	var eK, ch, eL, eM, ci, eN, eO, eP, eQ, cj, bj, ck, cl, eR, eS, eT int32
	var az, eU, eV, bk, eW, eX, cm, eY, aA, eZ, e0, cn, e1, e2, e3, bl int32
	var e4, e5, e6, co, cp, e7, e8, e9, cq, fa, cr, fb, cs, fc, fd, fe int32
	var ff, fg, ct, fh, fi, bm, N, U, fj, fk, fl, cu, fm, cv, cw, cx int32
	var fn, fo, cy, y, fp, fq, cz, fr, ao, bn, cA, bo, cB, fs, cC, ft int32
	var cD, cE, fu, fv, cF, fw, fx, fy, cG, fz, fA, cH, fB, fC, fD, cI int32
	var cJ, fE, fF, fG, fH, fI, fJ, fK, fL, fM, bp, fN, cK, fO, fP, fQ int32
	var fR, cL, fS, bq, fT, fU, fV, fW, fX, fY, cM, fZ, cN, ap, f0, f1 int32
	var f2, f3, br, cO, aB, f4, aC, f5, f6, f7, bs, f8, cP, cQ, bt, aD int32
	var cR, f9, ga, gb, gc, gd, bu, ge, gf, gg, cS, gh, gi, gj, gk, cT int32
	var gl, cU, gm, gn, gp, bv, gq, cV, gr, gs, gt, aE, gu, bw, gv, gw int32
	var cW, gx, aF, gy, gz, cX, gA, gB, gC, bx, gD, gE, gF, gG, j, cY int32
	var gH, gI, gJ, gK, l, gL, gM, cZ, gN, c0, gO, gP, gQ, gR, c1, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, hd, c2, he, hf, hg, hh, hi, hj, hk, hl, I, c3 int32
	var hm, c4, aq, ar, as, hn, O, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, by, hF, hG, c5, hH, aG, hI, hJ int32
	var c6, hK, hL, D, hM, hN, bz, hO, hP, hQ, hR, hS, hT, hU, c7, c8 int32
	var hV, hW, bA, hX, hY, hZ, h0, h1, c9, h2, h3, h4, h5, h6, Z, bB int32
	var V, h7, r, bC, da, aH, db, bD, aI, aa, ab, at, dc, dd, aJ, de int32
	var bE, bF, bG, bH, aK, bI, df, h8, aL, h9, dg, o, bJ, E, s, dh int32
	var di, w, v, ia, bK, aM, dj, ib, bL, aN, dk, ic, bM, aO, dl, id int32
	var dm, bN, bO, dn, aP, au, ie, bP, aQ, ig, bQ, aR, ih, bR, aS, ii int32
	var do, bS, dp, aT, aU, ac, ad, ae, ij, dq, dr, z, A, F, av, ik int32
	var bT, ds, bU, dt, af, ag, aV, aW, aX, du, aY, dv, aZ, bV, bW, a0 int32
	var bX, bY, dw, il, J, a1, ah, aw, im, W, ai, bZ, dx, b0, a2, a3 int32
	var a4, dy, dz, in, a5, dA, io, dB, ip, dC, iq, b1, b2, b3, dD, a6 int32
	var ir, is, b4, dE, k, dF, it, dG, iu, dH, b5, dI, b6, iv, iw, ix int32
	var dJ, iy, iz, iA, iB, dK, dL, iC, iD, iE, iF, iG, dM, iH, iI, iJ int32
	var dN, iK, iL, iM, dO, iN, iO, iP, iQ, b7, dP, a7, iR, a8, iS, iT int32
	var iU, b8, iV, dQ, dR, b9, a9, dS, iW, iX, iY, iZ, i0, ba, i1, i2 int32
	var i3, i4, i5, i6, i7, i8, dT, i9, ja, jb, jc, jd, je, dU, aj, jf int32
	var jg, jh, dV, ji, jj, jk, jl, dW, dX, jm, jn, jo, jp, jq, jr, K int32
	var G, P, B, x, X, ak, ca, js, jt, dY, ju, bb, jv, jw, dZ, jx int32
	var jy, jz, C, t, Y, p, u, bc, al, d0, jA, jB, jC, jD, jE, bd int32
	var jF, be, jG, jH, jI, jJ, d1, jK, jL, bf, d2, jM, jN, jO, jP, jQ int32
	var jR, d3, jS, jT, jU, jV, jW, jX, bg, bh, jY, am, jZ, H, j0, j1 int32
	var d4, Q, R, S, T, L, d5, f, e, h, d, g, i, d6, d7, d8 int32
	var d9, ea, j2, j3, j4, j5, j6, eb, j7, j8, j9, ka, kb, ec, ed, kc int32
	var kd, ee, ke, kf, kg, kh, ef, ki, eg, kj, kk, eh, kl, km, ei, ej int32
	var ek, cb, el, em, en, kn, ax, ay int32
	var eo, ko, kp int64
	q = 0
	ep = m.G0
	c = ep - 432
	m.G0 = c
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if eq&1 != 0 {
		goto an
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(cc)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+16))
	cd = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, cc, l1, l2)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if cd != 0 {
		ax = c
		ay = cd
		goto v
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ev != 1 {
		ax = c
		ay = 0
		goto v
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	switch ew - 4 {
	case 0, 2:
		goto ao
	case 1, 3:
		goto ap
	default:
		d6 = l0
		d7 = l2
		d8 = c
		d9 = b
		ea = 7
	}
aq:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+17)))
	j3 = j2 & 1
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(j3)
	el = d8
	em = d9
	en = ea
ar:
	Fn21558(m, em+40)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	ax = el
	ay = en
v:
	m.G0 = ax + 432
	return ay
an:
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(er)
	ax = c
	ay = q
	goto v
a:
	return 0
as:
	j4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if j4 != 16 {
		goto at
	}
	if e == 0 {
		goto g
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1032)))
	if j6&8 == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+2024))
	if eb != 0 {
		goto au
	}
av:
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j9 = Fn21316(m, j8, e, d+424, d+320)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(e)+1029))
	ec = kb & 134217728
	if j9 == 0 {
		goto aw
	}
	if ec == 0 {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+2024))
	if eg != 0 {
		goto ax
	}
ay:
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if kk == 1 {
		goto az
	}
	eh = 9355702
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = eh
	Fn21450(m, e, 8654173, d+32)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
g:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	ei = km | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ei)
	ej = ei
aB:
	ek = ej & 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ek)
	cb = 0
	if ek == cb {
		ax = d
		ay = cb
		goto v
	}
	el = d
	em = g
	en = cb
	goto ar
b:
	if i == 0 {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+2280)) = uint8(i)
	d6 = f
	d7 = h
	d8 = d
	d9 = g
	ea = 97
	goto aq
h:
	d5 = 29
	*(*int32)(unsafe.Add(a, uint32(L)+44)) = d5
	f = Q
	e = R
	h = S
	d = T
	g = L
	i = d5
	goto b
w:
	d4 = 30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d4
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = d4
	goto b
i:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if j1 == 17 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto w
e:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if j0 != 17 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = H
	goto b
o:
	jZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if jZ != 17 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = am
	f = C
	e = t
	h = Y
	d = p
	g = u
	i = am
	goto b
x:
	Fn21447(m, t, bh, 0)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	am = bg
	goto o
K:
	bg = 15
	bh = 9220872
	goto x
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + 320
	Fn21447(m, l1, 8900199, c+128)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	H = 27
	goto e
L:
	d0 = Fn21873(m, u, C, t, 8, p+419)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if d0 != 0 {
		am = d0
		goto o
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+419)))
	if jB != 1 {
		f = C
		e = t
		h = Y
		d = p
		g = u
		i = al
		goto b
	}
	jC = Fn21281(m, bc, p+320, p+424)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if jC == 0 {
		goto K
	}
	jE = *(*int32)(unsafe.Add(a, uint32(p)+424))
	if uint32(jE) < 8 {
		goto K
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)+320))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if jF != 5 {
		goto aH
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	if be != 0 {
		goto aI
	}
	d1 = 1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+3)))
	switch jK - d1 {
	case 0:
		bf = 10
		goto M
	default:
		bg = d1
		bh = 9221763
		goto x
	case 2:
		goto aJ
	case 3:
		goto aK
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if ca == 0 {
		goto aL
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	dY = base.B2i32(uint32(jt) <= uint32(js))
aM:
	if dY != 0 {
		goto aN
	}
	ju = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bb = Fn21300(m, ju, G, X, B+320)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if bb == 0 {
		goto p
	}
	if bb != 81 {
		goto aO
	}
	f = K
	e = G
	h = P
	d = B
	g = x
	i = ak
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	K = l0
	G = l1
	P = l2
	B = c
	x = b
	X = n
	ak = q
	goto p
N:
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iP = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b7 = 2
	dP = *(*int32)(unsafe.Add(a, uint32(iO+iP<<(uint(b7)%32)+192)))
	if dP == 0 {
		b9 = b7
		goto O
	}
	a7 = dP
aP:
	iR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if iR != 25519080 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	iT = Fn21690(m, iS, iQ)
	a = m.M
	if iT == 0 {
		goto P
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+28)))
	if iU&3 == 0 {
		goto P
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if iV != 0 {
		b9 = b8
		goto O
	}
	if b8 != 0 {
		goto aQ
	}
	dQ = 81
aR:
	a9 = dQ
aS:
	if a9 != 0 {
		goto aT
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i0 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	ba = Fn21984(m, l1, iZ, i0, 1, 0)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if ba == 0 {
		goto aU
	}
	Fn22005(m, ba, c+320, 46)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if i6 != 1 {
		goto aG
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	if l1 == 0 {
		goto y
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if i8&8 == 0 {
		goto y
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dT != 0 {
		goto aV
	}
aW:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+8))
	if jb <= 0 {
		goto y
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(jc)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = jd
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 320
	Fn21452(m, l1, l0, 9238868, c+112)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
y:
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+420)) = uint8(dU)
	aj = 30
	jf = Fn21277(m, n, c+420, dU, c+424)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if jf != 0 {
		H = aj
		goto e
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if jh != 1 {
		H = aj
		goto e
	}
	dV = 4
	ji = Fn21277(m, n, i7+dV, dV, c+424)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if ji != 0 {
		H = aj
		goto e
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if jk != 4 {
		H = aj
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(jl)+20)))
	dX = 8
	jm = dW<<(uint(dX)%32) | int32(uint32(dW)>>(uint(dX)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+420)) = uint16(jm)
	jn = Fn21277(m, n, c+420, 2, c+424)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn != 0 {
		H = aj
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if jp != 2 {
		H = aj
		goto e
	}
	jq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+419)) = uint8(jq)
	jr = *(*int32)(unsafe.Add(a, uint32(b)))
	if jr == 14 {
		K = l0
		G = l1
		P = l2
		B = c
		x = b
		X = n
		ak = q
		goto p
	}
	goto aa
q:
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+426)) = uint8(h0)
	h1 = 261
	*(*uint16)(unsafe.Add(a, uint32(c)+424)) = uint16(h1)
	c9 = 1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if h2&c9 != 0 {
		goto aX
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	bB = c + 320
	V = 0
	h7 = m.G0
	r = h7 - 16
	m.G0 = r
	switch V {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
		k = -1
	}
c:
	m.G0 = r + 16
	if k == 1 {
		goto a0
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(it)+4))
	iu = Fn27955(m, dG)
	a = m.M
	dH = 3
	b5 = 5
	dI = dG
	b6 = iu
a1:
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(c)+427)) = uint8(dH)
	iv = Fn21277(m, n, c+424, b5, c+420)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv != 0 {
		goto i
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if ix != b5 {
		goto i
	}
	dJ = b6 & 255
	iy = Fn21277(m, n, dI, dJ, c+420)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if iy != 0 {
		goto i
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if iA != dJ {
		goto i
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(iB)+20)))
	dL = 8
	iC = dK<<(uint(dL)%32) | int32(uint32(dK)>>(uint(dL)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+424)) = uint16(iC)
	iD = Fn21277(m, n, c+424, 2, c+420)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if iD != 0 {
		goto i
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if iF != 2 {
		goto i
	}
	if l1 == 0 {
		goto r
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if iG&8 == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dM != 0 {
		goto a2
	}
a3:
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+8))
	if iJ <= 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iK = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = iL
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = iK
	Fn21452(m, l1, l0, 9238956, c+144)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
r:
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if iN&1 == 0 {
		goto a4
	}
	if dO == 13 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 13
	goto N
Q:
	bz = Fn21873(m, b, l0, l1, 2, c+419)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if bz != 0 {
		goto a5
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+419)))
	if hQ != 1 {
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	}
	hR = Fn21281(m, n, c+320, c+424)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR != 0 {
		goto a6
	}
a7:
	Fn21447(m, l1, 9220903, 0)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	bA = 15
a8:
	hX = *(*int32)(unsafe.Add(a, uint32(b)))
	if hX != 17 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = bA
	goto b
bb:
	hN = *(*int32)(unsafe.Add(a, uint32(b)))
	if hN == 11 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 11
	goto Q
f:
	hM = *(*int32)(unsafe.Add(a, uint32(b)))
	if hM != 17 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = D
	goto b
z:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if by == 0 {
		goto be
	}
	hF = *(*int32)(unsafe.Add(a, uint32(by)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(by)+12))
	c5 = base.B2i32(uint32(hG) <= uint32(hF))
bf:
	if c5 != 0 {
		goto bb
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = Fn21300(m, hH, l1, n, c+320)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if aG == 0 {
		goto z
	}
	if aG == 81 {
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	}
	if uint32(aG) <= 101 {
		goto bg
	}
	c6 = 8589576
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c6
	Fn21447(m, l1, 8569870, c+176)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	if hL == 17 {
		Q = l0
		R = l1
		S = l2
		T = c
		L = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	Q = l0
	R = l1
	S = l2
	T = c
	L = b
	goto h
ab:
	*(*uint8)(unsafe.Add(a, uint32(c)+425)) = uint8(ar)
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(hn)
	O = 30
	ho = Fn21277(m, n, c+424, 2, c+320)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 0 {
		D = O
		goto f
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if hq != 2 {
		D = O
		goto f
	}
	if ar != 0 {
		goto bi
	}
bj:
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(as)
	hw = Fn21277(m, n, c+424, 1, c+320)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if hw != 0 {
		D = O
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if hy != 1 {
		D = O
		goto f
	}
	if as != 0 {
		goto bk
	}
bl:
	hE = *(*int32)(unsafe.Add(a, uint32(b)))
	if hE == 10 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	goto z
ao:
	y = b + 4
	fp = *(*int32)(unsafe.Add(a, uint32(b)))
	switch fp {
	case 0:
		goto bm
	case 1:
		goto ac
	case 2:
		goto R
	case 3:
		goto l
	case 4:
		goto S
	default:
	case 16:
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	case 17:
		goto bn
	}
	c4 = 30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c4
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = c4
	goto b
ap:
	n = b + 4
	an = b + 40
	ex = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ex {
	case 0:
		goto bo
	default:
	case 5:
		goto ad
	case 6:
		goto A
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto z
	case 11:
		goto Q
	case 12:
		goto q
	case 13:
		goto N
	case 14:
		K = l0
		G = l1
		P = l2
		B = c
		x = b
		X = n
		ak = q
		goto p
	case 15:
		C = l0
		t = l1
		Y = l2
		p = c
		u = b
		bc = n
		al = q
		goto L
	case 16:
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	case 17:
		goto bp
	}
	cy = 30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cy
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = cy
	goto b
bp:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = fo
	goto b
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(bm)))
	cu = Fn27955(m, fl)
	a = m.M
	if 255 < uint32(cu) {
		goto br
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cv = Fn27955(m, fm)
	a = m.M
	if uint32(cv) <= 255 {
		ar = cu
		as = cv
		goto ab
	}
	cw = 8733654
	cx = 10
bs:
	Fn21447(m, l1, cw, 0)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	D = cx
	goto f
k:
	Fn21447(m, l1, U, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)))
	if fk != 17 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = N
	goto b
bv:
	N = 32
	U = 9217278
	goto k
V:
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	if bm != 0 {
		goto bq
	}
	ar = 0
	as = q
	goto ab
bw:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+719)))
	if fh&1 == 0 {
		goto bx
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	if fi == 9 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 9
	goto V
U:
	Fn21447(m, l1, 9222644, 0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)))
	if fg != 17 {
		goto by
	}
bz:
	ct = 5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = ct
	goto b
T:
	bl = Fn21873(m, b, l0, l1, 2, c+419)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if bl != 0 {
		goto bA
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+419)))
	if e6 != 1 {
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	}
	co = 15
	cp = 9220808
	e7 = Fn21281(m, n, c+320, c+424)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		N = co
		U = cp
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if uint32(e9) < 2 {
		N = co
		U = cp
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+320))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if fa != 5 {
		goto bB
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+1)))
	Fn21282(m, n, 2)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cs = 12
	switch cr {
	case 0:
		goto bC
	case 1:
		goto bD
	case 2:
		goto bw
	default:
	}
	if cr != 255 {
		goto bv
	}
	N = cs
	U = 9222084
	goto k
A:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if bk == 0 {
		goto bE
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	cm = base.B2i32(uint32(eX) <= uint32(eW))
bF:
	if cm != 0 {
		goto bG
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = Fn21300(m, eY, l1, n, c+320)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if aA == 0 {
		goto A
	}
	if aA != 81 {
		goto bH
	}
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = q
	goto b
ad:
	if l1 == 0 {
		goto B
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ey&8 == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cf != 0 {
		goto bI
	}
bJ:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	if eB <= 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eC = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = eC
	Fn21452(m, l1, l0, 8430963, c+224)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
B:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+719)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if eF&1 != 0 {
		goto ae
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eI = Fn27955(m, eH)
	a = m.M
	if uint32(eI) < 256 {
		goto ae
	}
	Fn21447(m, l1, 9215202, 0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	az = 9
af:
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	if eU != 17 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = az
	goto b
bo:
	ce = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(ce)
	goto ad
bI:
	ez = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if ez <= 0 {
		goto B
	}
	goto bJ
bM:
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	if eV == 6 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	goto A
ae:
	if bi&250 == 0 {
		goto W
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if eK&8 == 0 {
		goto W
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ch != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bi
	Fn21450(m, l1, 8433097, c+208)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
W:
	ci = 1
	if bi&ci == 0 {
		goto bP
	}
bQ:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+322)) = uint8(eO)
	eP = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(eP)
	eQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if eQ != 0 {
		goto bR
	}
	bj = ci
bS:
	*(*uint8)(unsafe.Add(a, uint32(c)+321)) = uint8(bj)
	ck = 30
	cl = bj + 2
	eR = Fn21277(m, n, c+320, cl, c+424)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		az = ck
		goto af
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if eT == cl {
		goto bM
	}
	az = ck
	goto af
bN:
	eL = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if eL <= 0 {
		goto W
	}
	goto bO
bP:
	Fn21558(m, an)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto bQ
bR:
	cj = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+323)) = uint8(cj)
	bj = cj
	goto bS
bK:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto bL
bG:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if e3 == 7 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	goto T
bE:
	cm = 1
	goto bF
bH:
	if uint32(aA) <= 101 {
		goto bT
	}
	cn = 8589576
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cn
	Fn21447(m, l1, 8569870, c+192)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if e2 == 17 {
		Q = l0
		R = l1
		S = l2
		T = c
		L = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	Q = l0
	R = l1
	S = l2
	T = c
	L = b
	goto h
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[79])))
	cn = e0
	goto bU
bA:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if e5 != 17 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = bl
	goto b
bV:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto bW
bB:
	N = 2
	U = 9221456
	goto k
bD:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+719)))
	if fd&4 == 0 {
		goto bX
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)))
	if fe == 8 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8
	goto U
bC:
	fc = *(*int32)(unsafe.Add(a, uint32(b)))
	if fc == 12 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 12
	goto q
bX:
	N = 5
	U = 9223276
	goto k
by:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto bz
bx:
	N = cs
	U = 9223229
	goto k
bt:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto bu
br:
	cw = 8733613
	cx = 11
	goto bs
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = aq
	goto b
bn:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = hm
	goto b
S:
	bx = Fn21873(m, b, l0, l1, 8, c+320)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if bx != 0 {
		goto bY
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+320)))
	if gF != 1 {
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	}
	gG = m.G0
	j = gG - 144
	m.G0 = j
	cY = b + 4
	gH = Fn21281(m, cY, j+140, j+136)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH != 0 {
		goto bZ
	}
b0:
	Fn21447(m, l1, 9220844, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	I = 15
m:
	m.G0 = j + 144
	c3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto b1
	}
	if c3 == 16 {
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = q
	goto b
l:
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if bw == 0 {
		goto b2
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	cW = base.B2i32(uint32(gw) <= uint32(gv))
b3:
	if cW != 0 {
		goto b4
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = Fn21300(m, gx, l1, y, c+320)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if aF == 0 {
		goto l
	}
	if aF != 81 {
		goto b5
	}
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = q
	goto b
R:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = 2
	cO = *(*int32)(unsafe.Add(a, uint32(f1+f2<<(uint(br)%32)+192)))
	if cO == 0 {
		bt = br
		goto X
	}
	aB = cO
b6:
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if f4 != 25519080 {
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	f6 = Fn21690(m, f5, f3)
	a = m.M
	if f6 == 0 {
		goto Y
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+28)))
	if f7&3 == 0 {
		goto Y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if f8 != 0 {
		bt = bs
		goto X
	}
	if bs != 0 {
		goto b7
	}
	cP = 81
b8:
	aD = cP
b9:
	if aD != 0 {
		goto ca
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gd = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	bu = Fn21984(m, l1, gc, gd, 1, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if bu != 0 {
		goto cb
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = gs
	Fn21447(m, l1, 8900237, c+272)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
cc:
	aE = 27
ag:
	gu = *(*int32)(unsafe.Add(a, uint32(b)))
	if gu != 17 {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = aE
	goto b
ac:
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if cz != 0 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 0
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(fs)
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	if cD == 6 {
		goto ch
	}
	cE = cC
ci:
	fu = ft&253 | cE
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(fu)
	if l1 == 0 {
		goto D
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fv&8 == 0 {
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cF != 0 {
		goto cj
	}
ck:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if fy <= 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(cG)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = fz
	if cD == 6 {
		goto cl
	}
	cH = 9355702
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = cH
	Fn21452(m, l1, l0, 8430934, c+304)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
D:
	fC = 260
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(fC)
	fD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(fD)+20)))
	cJ = 8
	fE = cI<<(uint(cJ)%32) | int32(uint32(cI)>>(uint(cJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+322)) = uint16(fE)
	fF = Fn21277(m, y, c+320, 4, c+424)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF == 0 {
		goto cn
	}
co:
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	if fI == 17 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto w
bm:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	fq = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(fq)
	goto ac
cf:
	fr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bn = cz
	bo = fr
	ao = bn
	cA = bo
cp:
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA
	if cB != 0 {
		bn = cB
		bo = ao
		ao = bn
		cA = bo
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto cg
ch:
	cE = 2
	goto ci
cj:
	fw = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if fw <= 0 {
		goto D
	}
	goto ck
cl:
	cH = 9004428
	goto cm
cq:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if fJ&1 == 0 {
		goto cr
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if f0 == 2 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	goto R
cn:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if fH == 4 {
		goto cq
	}
	goto co
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 16777216
	fK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fM = Fn27955(m, fL)
	a = m.M
	bp = fM + 1
	if 256 <= uint32(bp) {
		goto cs
	}
	fP = Fn21277(m, y, c+320, 4, c+424)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		goto ct
	}
cu:
	cL = 30
	fS = *(*int32)(unsafe.Add(a, uint32(b)))
	if fS != 17 {
		aq = cL
		goto C
	}
	ap = cL
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = ap
	goto b
cv:
	if cM == 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	goto l
cs:
	Fn21447(m, l1, 8822428, 0)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cK = 9
	fO = *(*int32)(unsafe.Add(a, uint32(b)))
	if fO != 17 {
		aq = cK
		goto C
	}
	ap = cK
	goto Z
cw:
	bq = Fn21874(m, b, l1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if bq != 0 {
		goto cx
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	fX = Fn21277(m, y, fW, bp, c+424)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if fX == 0 {
		goto cy
	}
cz:
	cN = 30
	if cM != 17 {
		aq = cN
		goto C
	}
	ap = cN
	goto Z
ct:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if fR == 4 {
		goto cw
	}
	goto cu
cx:
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	if fU == 17 {
		ap = bq
		goto Z
	}
	aq = bq
	goto C
cy:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if fZ == bp {
		goto cv
	}
	goto cz
cA:
	if cV == 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	goto l
X:
	aD = bt
	goto b9
cB:
	bt = br
	goto X
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cQ != 0 {
		aB = cQ
		goto b6
	}
	goto cB
b7:
	cP = bs
	goto b8
ca:
	if aD == 81 {
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f9 = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(cR)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = ga
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = f9
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = aD
	Fn21447(m, l1, 8431034, c+256)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto cc
cb:
	Fn22005(m, bu, c+320, 64)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if l1 == 0 {
		goto E
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gg&8 == 0 {
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cS != 0 {
		goto cC
	}
cD:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	if gj <= 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = c + 320
	Fn21452(m, l1, l0, 9238911, c+288)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
E:
	cT = 30
	gl = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	cU = 4
	gm = Fn21277(m, y, gl+cU, cU, c+424)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 0 {
		aE = cT
		goto ag
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if gp != 4 {
		aE = cT
		goto ag
	}
	bv = Fn21874(m, b, l1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	if bv == 0 {
		goto cA
	}
	if cV != 17 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = bv
	goto b
cC:
	gh = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if gh <= 0 {
		goto E
	}
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto cF
cd:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto ce
b4:
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	if gC == 4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	goto S
b2:
	cW = 1
	goto b3
b5:
	if uint32(aF) <= 101 {
		goto cG
	}
	cX = 8589576
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = cX
	Fn21447(m, l1, 8569870, c+240)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)))
	if gB == 17 {
		Q = l0
		R = l1
		S = l2
		T = c
		L = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	Q = l0
	R = l1
	S = l2
	T = c
	L = b
	goto h
cG:
	gz = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[79])))
	cX = gz
	goto cH
bY:
	gE = *(*int32)(unsafe.Add(a, uint32(b)))
	if gE != 17 {
		goto cI
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = bx
	goto b
cI:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto cJ
cK:
	l = *(*int32)(unsafe.Add(a, uint32(j)+140))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if gL != 0 {
		goto cL
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch cZ - 90 {
	case 0:
		goto cM
	case 1:
		goto cN
	case 2:
		goto cO
	case 3:
		goto cP
	default:
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = cZ
	*(*int32)(unsafe.Add(a, uint32(j+16))) = hj | hk<<8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = hi
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = hh
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = hg
	*(*int32)(unsafe.Add(a, uint32(j))) = hf
	Fn21447(m, l1, 9217528, j)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	I = 31
	goto m
bZ:
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+136))
	if 7 < uint32(gJ) {
		goto cK
	}
	goto b0
cL:
	Fn21447(m, l1, 9224756, 0)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	I = 2
	goto m
cP:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	*(*int32)(unsafe.Add(a, uint32(j+132))) = 93
	c2 = 8
	*(*int32)(unsafe.Add(a, uint32(j+128))) = hc | hd<<(uint(c2)%32)
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = hb
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = ha
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = g9
	*(*int32)(unsafe.Add(a, uint32(j)+112)) = g8
	Fn21447(m, l1, 9216868, j+112)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	I = c2
	goto m
cO:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	*(*int32)(unsafe.Add(a, uint32(j+100))) = 92
	*(*int32)(unsafe.Add(a, uint32(j+96))) = g5 | g6<<8
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = g4
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = g3
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = g2
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = g1
	Fn21447(m, l1, 9216143, j+80)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	I = 7
	goto m
cN:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	*(*int32)(unsafe.Add(a, uint32(j+68))) = 91
	*(*int32)(unsafe.Add(a, uint32(j - -64))) = gY | gZ<<8
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = gX
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = gW
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = gV
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = gU
	Fn21447(m, l1, 9223134, j+48)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	I = 26
	goto m
cM:
	if l1 == 0 {
		goto n
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if gN&8 == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if c0 != 0 {
		goto cQ
	}
	if l0 == 0 {
		goto n
	}
cR:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+8))
	if gQ <= 0 {
		goto n
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if gR&2 != 0 {
		goto cS
	}
	c1 = 9355702
cT:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c1
	Fn21452(m, l1, l0, 9222703, j+32)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
n:
	Fn21282(m, cY, 8)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	I = 0
	goto m
cQ:
	if l0 == 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if 0 < gO {
		goto cR
	}
	goto n
cS:
	c1 = 9004428
	goto cT
b1:
	if c3 != 17 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = I
	goto b
cU:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto cV
bi:
	hr = *(*int32)(unsafe.Add(a, uint32(an)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = Fn21277(m, n, hs, ar, c+320)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht != 0 {
		D = O
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if hv != ar {
		D = O
		goto f
	}
	goto bj
bk:
	hz = *(*int32)(unsafe.Add(a, uint32(an)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	hB = Fn21277(m, n, hA, as, c+320)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if hB != 0 {
		D = O
		goto f
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if hD != as {
		D = O
		goto f
	}
	goto bl
be:
	c5 = 1
	goto bf
bg:
	hJ = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[79])))
	c6 = hJ
	goto bh
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto bd
a5:
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	if hP != 17 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz
	f = l0
	e = l1
	h = l2
	d = c
	g = b
	i = bz
	goto b
cW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto cX
cY:
	Fn21282(m, n, 2)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if hZ == 12 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 12
	goto q
cZ:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+1)))
	if c8 == 0 {
		goto cY
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = c8
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hV
	Fn21447(m, l1, 9224917, c+160)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	bA = 33
	goto a8
a6:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+424))
	if 1 < uint32(hT) {
		goto cZ
	}
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto ba
aX:
	h3 = Fn21277(m, n, c+424, 3, c+420)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 != 0 {
		goto i
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if h5 == 3 {
		goto r
	}
	goto i
aZ:
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eo
	*(*int64)(unsafe.Add(a, uint32(r))) = eo
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aL == 0 {
		k = aL
		goto c
	}
	if aL == 58 {
		goto c0
	}
	dg = Z
c1:
	o = dg
	bJ = aL
	E = V
	s = V
c2:
	dh = 255
	di = bJ & dh
	w = E + r
	if uint32((bJ-48)&dh) < 10 {
		goto ah
	}
	v = 0
	switch di - 46 {
	case 0:
		z = v
		A = o
		F = s
		goto d
	default:
		k = v
		goto c
	case 12:
		goto c3
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto ah
	}
aY:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bC)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if da == bC {
		k = bC
		goto c
	}
	aH = da
	db = V
	bD = Z + 1
	aI = V
	aa = r
	ab = V
c4:
	if uint32((aH-48)&255) <= 9 {
		goto c5
	}
	bE = 0
	if aH&255 != 46 {
		k = bE
		goto c
	}
	if aI == 0 {
		k = bE
		goto c
	}
	if ab == 4 {
		k = bE
		goto c
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+1)) = uint8(bF)
	bG = bF
	bH = aa + 1
	aK = ab
	bI = bF
ai:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if df != 0 {
		aH = df
		db = bG
		bD = bD + 1
		aI = bI
		aa = bH
		ab = aK
		goto c4
	}
	if aK < 4 {
		k = 0
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = h8
	k = 1
	goto c
c5:
	at = 0
	dc = db & 255
	if base.B2i32(dc == at)&base.B2i32(aI != at) != 0 {
		k = at
		goto c
	}
	dd = 255
	aJ = dc*10 + aH&dd - 48
	if uint32(dd) < uint32(aJ) {
		k = at
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aJ)
	if aI != 0 {
		bG = aJ
		bH = aa
		aK = ab
		bI = 1
		goto ai
	}
	if 3 < ab {
		k = at
		goto c
	}
	de = 1
	bG = aJ
	bH = aa
	aK = ab + de
	bI = de
	goto ai
F:
	ko = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = kp
	k = 1
	goto c
s:
	k = 0
	goto c
c0:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if h9 != 58 {
		goto s
	}
	dg = Z + 1
	goto c1
G:
	if ai != 0 {
		goto c6
	}
	if W == 16 {
		goto F
	}
	goto s
c7:
	W = E
	ai = E + r
	goto G
t:
	if 14 < uint32(E) {
		goto s
	}
	im = int32(uint32(ah) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(im)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(ah)
	W = E + 2
	ai = aw
	goto G
H:
	ah = a1
	aw = w
	goto t
d:
	if 12 < uint32(E) {
		k = z
		goto c
	}
	av = 0
	ik = m.G0
	bT = ik - 16
	*(*uint8)(unsafe.Add(a, uint32(bT)+12)) = uint8(av)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ds == av {
		J = av
		goto j
	}
	bU = A + 1
	dt = av
	af = av
	ag = bT + 12
	aV = V
	aW = ds
c8:
	if uint32((aW-48)&255) <= 9 {
		goto c9
	}
	aZ = 0
	if aV == aZ {
		J = aZ
		goto j
	}
	if aW != 46 {
		J = aZ
		goto j
	}
	if af == 4 {
		J = aZ
		goto j
	}
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(bV)
	bW = bV
	a0 = af
	bX = ag + 1
	bY = bV
aj:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dw != 0 {
		bU = bU + 1
		dt = bW
		af = a0
		ag = bX
		aV = bY
		aW = dw
		goto c8
	}
	if a0 < 4 {
		J = 0
		goto j
	}
	il = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = il
	J = 1
j:
	if J == 0 {
		k = z
		goto c
	}
	W = E + 4
	ai = F
	goto G
da:
	if dp != 46 {
		k = v
		goto c
	}
	z = v
	A = au
	F = w
	goto d
u:
	if 14 < uint32(E) {
		goto s
	}
	ij = int32(uint32(ac) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ij)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(ac)
	dq = E + 2
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dr != 0 {
		o = ad
		bJ = dr
		E = dq
		s = ae
		goto c2
	}
	W = dq
	ai = ae
	goto G
c3:
	if s != 0 {
		k = v
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if aP == 0 {
		goto c7
	}
	au = o + 1
	if uint32((aP-48)&255) < 10 {
		goto ak
	}
	switch aP&255 - 46 {
	case 0:
		z = v
		A = au
		F = w
		goto d
	default:
		k = v
		goto c
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto ak
	}
ah:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[80]))))
	bK = ia & 15
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if aM == 0 {
		ah = bK
		aw = s
		goto t
	}
	if uint32((aM-48)&255) < 10 {
		goto db
	}
	dj = 0
	switch aM&255 - 46 {
	case 0:
		z = dj
		A = o
		F = s
		goto d
	default:
		k = dj
		goto c
	case 12:
		ac = bK
		ad = o + 2
		ae = s
		goto u
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
db:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[80]))))
	bL = ib&15 | bK<<4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if aN == 0 {
		ah = bL
		aw = s
		goto t
	}
	if uint32((aN-48)&255) < 10 {
		goto dc
	}
	dk = 0
	switch aN&255 - 46 {
	case 0:
		z = dk
		A = o
		F = s
		goto d
	default:
		k = dk
		goto c
	case 12:
		ac = bL
		ad = o + 3
		ae = s
		goto u
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
dc:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[80]))))
	bM = ic&15 | bL<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if aO == 0 {
		ah = bM
		aw = s
		goto t
	}
	if uint32((aO-48)&255) < 10 {
		goto dd
	}
	dl = 0
	switch aO&255 - 46 {
	case 0:
		z = dl
		A = o
		F = s
		goto d
	default:
		k = dl
		goto c
	case 12:
		ac = bM
		ad = o + 4
		ae = s
		goto u
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
dd:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[80]))))
	dm = id&15 | bM<<4
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bN == 0 {
		ah = dm
		aw = s
		goto t
	}
	bO = 0
	if uint32((bN-48)&255) < 10 {
		k = bO
		goto c
	}
	dn = bN & 255
	if dn == 58 {
		goto de
	}
	if dn == 46 {
		z = bO
		A = o
		F = s
		goto d
	}
	k = bO
	goto c
de:
	ac = dm
	ad = o + 5
	ae = s
	goto u
ak:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[80]))))
	bP = ie & 15
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if aQ == 0 {
		a1 = bP
		goto H
	}
	if uint32((aQ-48)&255) < 10 {
		goto al
	}
	switch aQ&255 - 46 {
	case 0:
		z = v
		A = au
		F = w
		goto d
	default:
		k = v
		goto c
	case 12:
		goto df
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto al
	}
I:
	ac = aT
	ad = aU
	ae = w
	goto u
df:
	aT = bP
	aU = o + 3
	goto I
al:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[80]))))
	bQ = ig&15 | bP<<4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if aR == 0 {
		a1 = bQ
		goto H
	}
	if uint32((aR-48)&255) < 10 {
		goto dg
	}
	switch aR&255 - 46 {
	case 0:
		z = v
		A = au
		F = w
		goto d
	default:
		k = v
		goto c
	case 12:
		goto dh
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
dg:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[80]))))
	bR = ih&15 | bQ<<4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aS == 0 {
		a1 = bR
		goto H
	}
	if uint32((aS-48)&255) < 10 {
		goto am
	}
	switch aS&255 - 46 {
	case 0:
		z = v
		A = au
		F = w
		goto d
	default:
		k = v
		goto c
	case 12:
		goto di
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto am
	}
dh:
	aT = bQ
	aU = o + 4
	goto I
am:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[80]))))
	do = ii&15 | bR<<4
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if bS == 0 {
		a1 = do
		goto H
	}
	if uint32((bS-48)&255) < 10 {
		k = v
		goto c
	}
	dp = bS & 255
	if dp != 58 {
		goto da
	}
	aT = do
	aU = o + 6
	goto I
di:
	aT = bR
	aU = o + 5
	goto I
c9:
	aX = 0
	du = dt & 255
	if aV&base.B2i32(du == aX) != 0 {
		J = aX
		goto j
	}
	aY = aW + du*10 - 48
	if 255 < uint32(aY) {
		J = aX
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aY)
	if aV != 0 {
		bW = aY
		a0 = af
		bX = ag
		bY = 1
		goto aj
	}
	if 3 < af {
		J = aX
		goto j
	}
	dv = 1
	bW = aY
	a0 = af + dv
	bX = ag
	bY = dv
	goto aj
c6:
	if W == 16 {
		goto s
	}
	bZ = W + r - ai
	if bZ <= 0 {
		goto F
	}
	dx = bZ & 3
	b0 = W + r
	if uint32(ai-b0) <= 4294967292 {
		goto dj
	}
	b2 = 1
dk:
	b3 = r - b2 + 16
	dD = dx
	a6 = b0 - b2
dl:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(ir)
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(is)
	b4 = 1
	dE = dD - b4
	if dE != 0 {
		b3 = b3 - b4
		dD = dE
		a6 = a6 - b4
		goto dl
	}
	goto F
dj:
	a2 = -1
dm:
	a3 = a2 + r
	a4 = a2 + (b0 - 4)
	dy = 4
	dz = a4 + dy
	in = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	*(*uint8)(unsafe.Add(a, uint32(a3+16))) = uint8(in)
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(a5)
	dA = a4 + 3
	io = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	*(*uint8)(unsafe.Add(a, uint32(a3+15))) = uint8(io)
	*(*uint8)(unsafe.Add(a, uint32(dA))) = uint8(a5)
	dB = a4 + 2
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	*(*uint8)(unsafe.Add(a, uint32(a3+14))) = uint8(ip)
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(a5)
	dC = a4 + 1
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(a3+13))) = uint8(iq)
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(a5)
	b1 = a2 - dy
	if bZ&2147483644+b1 != -1 {
		a2 = b1
		goto dm
	}
	if dx == 0 {
		goto F
	}
	b2 = 0 - b1
	goto dk
a0:
	dF = 4
	dH = c9
	b5 = dF
	dI = c + 320
	b6 = dF
	goto a1
a2:
	iH = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if iH <= 0 {
		goto r
	}
	goto a3
a4:
	if dO != 14 {
		goto aa
	}
	K = l0
	G = l1
	P = l2
	B = c
	x = b
	X = n
	ak = q
	goto p
O:
	a9 = b9
	goto aS
dn:
	b9 = b7
	goto O
P:
	dR = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if dR != 0 {
		a7 = dR
		goto aP
	}
	goto dn
aQ:
	dQ = b8
	goto aR
aT:
	if a9 == 81 {
		f = l0
		e = l1
		h = l2
		d = c
		g = b
		i = q
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iW = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(dS)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = iX
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = iW
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a9
	Fn21447(m, l1, 8431034, c+80)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	H = 27
	goto e
aU:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i3
	Fn21447(m, l1, 9216350, c+96)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	H = 27
	goto e
aV:
	i9 = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if i9 <= 0 {
		goto y
	}
	goto aW
aN:
	jz = *(*int32)(unsafe.Add(a, uint32(x)))
	if jz == 15 {
		C = K
		t = G
		Y = P
		p = B
		u = x
		bc = X
		al = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 15
	C = K
	t = G
	Y = P
	p = B
	u = x
	bc = X
	al = ak
	goto L
aL:
	dY = 1
	goto aM
aO:
	if uint32(bb) <= 101 {
		goto do
	}
	dZ = 8589576
dp:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = dZ
	Fn21447(m, G, 8569870, B - -64)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(x)))
	if jy == 17 {
		Q = K
		R = G
		S = P
		T = B
		L = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 17
	Q = K
	R = G
	S = P
	T = B
	L = x
	goto h
do:
	jw = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[79])))
	dZ = jw
	goto dp
aH:
	bg = 2
	bh = 9224429
	goto x
aI:
	jG = *(*int32)(unsafe.Add(a, uint32(u)+36))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = jH
	Fn21447(m, t, 9242316, p+48)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if 9 <= uint32(be) {
		am = 25
		goto o
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[81])))
	am = jJ
	goto o
M:
	d2 = Fn21873(m, u, C, t, bf, p+419)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	if d2 != 0 {
		am = d2
		goto o
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+419)))
	if jN != 1 {
		f = C
		e = t
		h = Y
		d = p
		g = u
		i = al
		goto b
	}
	jO = Fn21281(m, bc, p+320, p+424)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if jO == 0 {
		goto K
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(p)+424))
	if uint32(jQ) < uint32(bf) {
		bg = 15
		bh = 9220872
		goto x
	}
	if t == 0 {
		goto J
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1032)))
	if jR&8 == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+2024))
	if d3 != 0 {
		goto dq
	}
dr:
	jT = *(*int32)(unsafe.Add(a, uint32(C)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+8))
	if jU <= 0 {
		goto J
	}
	Fn21452(m, t, C, 9222729, 0)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
J:
	jW = *(*int32)(unsafe.Add(a, uint32(u)))
	if jW == 16 {
		f = C
		e = t
		h = Y
		d = p
		g = u
		i = al
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 16
	f = C
	e = t
	h = Y
	d = p
	g = u
	i = al
	goto b
aK:
	bf = 22
	goto M
aJ:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	bf = jL + 7
	goto M
dq:
	jS = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if jS <= 0 {
		goto J
	}
	goto dr
aE:
	*(*int32)(unsafe.Add(a, uint32(u))) = 17
	goto aF
aC:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto aD
at:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	ej = j5
	goto aB
au:
	j7 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if j7 <= 0 {
		goto g
	}
	goto av
aw:
	if ec == 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+2024))
	if ed != 0 {
		goto ds
	}
dt:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ke = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+20)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = kf
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+412)))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = kg
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 366
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+414)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kh
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ke
	*(*int32)(unsafe.Add(a, uint32(d+20))) = d + 320
	if kd == 1 {
		goto du
	}
	ef = 9355702
dv:
	*(*int32)(unsafe.Add(a, uint32(d))) = ef
	Fn21450(m, e, 9228858, d)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto g
ds:
	kc = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if kc <= 0 {
		goto g
	}
	goto dt
du:
	ef = 9293117
	goto dv
ax:
	kj = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if kj <= 0 {
		goto g
	}
	goto ay
az:
	eh = 9293117
	goto aA
}
func Fn27597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, hn, g, dd, de, df, r, dg, dh, ho, hp, aT, hq, hr, di, j int32
	var dj, W, dk, aU, v, dl, dm, hs, ht, dn, hu, hv, do, k, dp, X int32
	var dq, aV, y, dr, hw, d, hx, hy, ds, hz, hA, dt, hB, l, du, Y int32
	var dv, aW, f, aA, dw, hC, dx, aX, hD, hE, hF, aY, hG, hH, dy, hI int32
	var hJ, ag, dz, dA, hK, hL, dB, hM, z, b, hN, hO, hP, aZ, A, a0 int32
	var hQ, aB, w, a1, hR, hS, dC, dD, hT, hU, hV, hW, hX, a2, a3, c int32
	var a4, hY, dE, a5, hZ, h0, dF, dG, dH, h1, a6, h2, dI, dJ, dK, h3 int32
	var a7, h4, dL, dM, dN, h5, a8, h6, dO, dP, dQ, h7, a9, h8, dR, dS int32
	var h9, ba, ia, dT, dU, ib, bb, ic, id, ie, ig, ih, ah, ii, ij, ik int32
	var il, im, dV, dW, in, ai, io, ip, dX, iq, dY, dZ, ir, bc, is, it int32
	var bd, iu, be, iv, bf, iw, ix, iy, iz, iA, aj, d0, iB, iC, d1, iD int32
	var d2, iE, e, N, iF, d3, d4, bg, iG, bh, iH, iI, iJ, iK, iL, d5 int32
	var bi, iM, iN, iO, iP, iQ, iR, iS, d6, d7, iT, aC, iU, d8, d9, iV int32
	var bj, bk, iW, iX, iY, iZ, i0, ea, i1, i2, eb, bl, i3, i4, i5, i6 int32
	var i7, ec, i8, i9, ed, ja, bm, jb, jc, jd, je, jf, bn, jg, bo, jh int32
	var ee, ef, bp, ji, jj, bq, br, eg, jk, jl, jm, jn, jo, jp, jq, jr int32
	var js, bs, jt, bt, ju, jv, bu, jw, jx, jy, jz, eh, ei, ej, jA, bv int32
	var bw, bx, jB, jC, jD, jE, jF, jG, by, jH, bz, O, jI, ek, el, bA int32
	var bB, em, en, eo, ep, s, eq, aD, er, jJ, jK, jL, P, jM, jN, jO int32
	var jP, es, et, Z, bC, jQ, bD, bE, eu, ev, Q, ew, jR, aE, bF, bG int32
	var jS, ex, jT, jU, jV, bH, ak, ey, jW, jX, ez, jY, jZ, bI, j0, i int32
	var eA, j1, bJ, j2, bK, bL, j3, j4, eB, j5, bM, j6, eC, h, al, j7 int32
	var j8, j9, ka, aF, eD, kb, kc, kd, eE, bN, ke, kf, eF, kg, kh, am int32
	var eG, eH, ki, kj, eI, kk, bO, kl, km, kn, q, an, ko, kp, B, kq int32
	var bP, bQ, kr, eJ, ks, eK, bR, kt, ku, kv, kw, kx, ky, bS, ao, eL int32
	var kz, kA, eM, kB, eN, kC, kD, kE, kF, aG, kG, n, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, bT, eO, kS, eP, kT, kU, x, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, aH, aI, eQ, eR, eS, k3, k4, k5, k6, eT int32
	var eU, bU, eV, k7, k8, bV, o, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var li, lj, bW, eW, lk, eX, ll, lm, ln, aJ, bX, bY, eY, t, bZ, eZ int32
	var lo, R, lp, b0, lq, e0, lr, ls, e1, lt, lu, e2, e3, lv, e4, e5 int32
	var p, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, b1, e6, lH, e7 int32
	var e8, lI, aK, lJ, e9, fa, ap, b2, lK, lL, lM, lN, fb, lO, fc, lP int32
	var b3, fd, fe, b4, aa, b5, aq, ff, b6, fg, fh, aL, aM, fi, fj, lQ int32
	var b7, fk, fl, b8, b9, fm, fn, ca, cb, fo, fp, cc, cd, fq, fr, ce int32
	var cf, fs, ft, cg, ch, fu, fv, ci, cj, fw, fx, ck, cl, fy, fz, cm int32
	var S, cn, co, lR, ar, cp, lS, as, lT, lU, lV, fA, lW, lX, lY, lZ int32
	var at, l3, l4, l5, au, fB, cq, fC, fD, fE, fF, fG, T, cr, fH, fI int32
	var fJ, fK, av, ab, l6, fL, cs, fM, aw, fN, l7, l8, fO, l9, fP, ct int32
	var ma, mb, mc, cu, fQ, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn int32
	var mo, fR, mp, mq, mr, ms, mt, mu, mv, ac, cv, cw, mw, mx, aN, C int32
	var D int32
	var fS, fT, fU, fV, aO, my, E, F, fW, aP, ax, G, mz, mA, fX, cx int64
	var mB, u, fY, mC, mD, fZ, mE, mF, U, mG, mH, f0, aQ, mI, f1, f2 int64
	var cy, mJ, cz, f3, mK, cA, f4, mL, cB, f5, mM, cC, f6, mN, cD, f7 int64
	var mO, cE, f8, mP, f9, mQ, mR, ga, gb, cF, mS, cG, gc, mT, cH, gd int64
	var mU, mV, H, cI, ge, mW, gf, gg, mX, gh, mY, cJ, cK, mZ, cL, gi int64
	var m0, m1, cM, gj, cN, m2, cO, gk, m3, cP, gl, m4, cQ, gm, m5, m6 int64
	var I, cR, gn, m7, m8, cS, cT, gp, m9, na, ad, cU, gq, nb, nc, ae int64
	var nd, gr, gs, gt, gu, ne, nf, ng, gv, nh, gw, ni, cV, nj, nk, gx int64
	var nl, gy, nm, gz, nn, cW, gA, no, np, nq, gB, nr, ns, nt, aR, cX int64
	var gC, cY, cZ, nu, c0, gD, nv, nw, c1, c2, nx, c3, ny, nz, gE, c4 int64
	var gF, gG, gH, gI, gJ, gK, J, c5, gL, c6, gM, gN, gO, gP, gQ, af int64
	var gR, gS, gT, gU, gV, gW, gX, gY, nA, nB, nC, gZ, nD, nE, V, nF int64
	var g0, c7, c8, K, c9, da, nG, nH, g1, db, nI, nJ, nK, nL, g2, g3 int64
	var nM, nN, nO, nP, g4, nQ, g5, nR, g6, g7, ay, g8, g9, nS, ha, hb int64
	var hc, nT, nU, nV, L, hd, aS, he, nW, nX, hf, hg, hh, hi, nY, nZ int64
	var dc, n0, hj, n1, n2, n3, n4 int64
	var hk, hl, hm float64
	_ = mw
	az = 0
	hn = m.G0
	g = hn + -64
	m.G0 = g
	if az <= l1 {
		goto aZ
	}
	dd = az
a0:
	if dd == 0 {
		goto a1
	}
	fS = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	fT = 16639
	if fS&fT != fT {
		goto a2
	}
	fU = 65535
	if fS&fU == fU {
		goto a3
	}
	r = l1 | 16
a4:
	dg = 24
	if r&dg == dg {
		goto a5
	}
	fV = -1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fV
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = aO
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = aO
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fV
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aO
	ho = Fn27656(m, l0, g)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho != 0 {
		goto a6
	}
	if r&2 != 0 {
		goto a7
	}
	hs = Fn27642(m, l0)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs < 0 {
		goto a8
	}
	if r&8 != 0 {
		goto a9
	}
	hw = m.G0
	d = hw - 640
	m.G0 = d
	fW = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fW
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = fW
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aP
	hx = Fn27656(m, l0, d)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx < 0 {
		goto ba
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if hB&4 == 0 {
		goto bb
	}
	ax = *(*int64)(unsafe.Add(a, uint32(d)+24))
	l = Fn27977(m, 112)
	a = m.M
	if l == 0 {
		goto bc
	}
	Y = Fn27977(m, 24)
	a = m.M
	if Y == 0 {
		goto bd
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = dv
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv
be:
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = Y
	if Y == 0 {
		goto bf
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = G
	Fn1626(m, l+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+104)) = G
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l)+96)) = aW
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = G
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = G
	*(*int64)(unsafe.Add(a, uint32(l)+33)) = G
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aW
	f = l
B:
	if f == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	if r&16 != 0 {
		goto bh
	}
bi:
	if ax == 0 {
		goto bj
	}
	if 21 < uint64(ax) {
		goto bk
	}
bl:
	aX = f + 8
	if aX != 0 {
		goto bm
	}
i:
	fR = f + 8
	if l2 != 0 {
		goto bn
	}
bo:
	mp = *(*int32)(unsafe.Add(a, uint32(fR)))
	if mp != 19 {
		goto f
	}
	mq = Fn27653(m, l0, 0, 0)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq < 0 {
		goto f
	}
	n4 = Fn27651(m, l0, d - -64, 4)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if n4 != 4 {
		goto f
	}
	mt = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if mt != 67324752 {
		goto f
	}
	if l2 != 0 {
		goto bp
	}
f:
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mu + 1
	Fn27545(m, f)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	ac = 0
j:
	m.G0 = d + 640
	cv = g
	cw = ac
bq:
	if cw != 0 {
		C = cw
		D = cv
		goto d
	}
	mw = Fn27610(m, l0)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	aN = cv
o:
	C = 0
	D = aN
d:
	m.G0 = D - -64
	return C
aZ:
	dd = l0
	goto a0
a1:
	de = 0
	if l2 != 0 {
		goto br
	}
bs:
	C = de
	D = g
	goto d
br:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto bs
a2:
	df = 0
	if l2 != 0 {
		goto bt
	}
bu:
	C = df
	D = g
	goto d
bt:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(l2))) = 28
	goto bu
a3:
	r = l1
	goto a4
a5:
	dh = 0
	if l2 != 0 {
		goto bv
	}
bw:
	C = dh
	D = g
	goto d
bv:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(l2))) = 25
	goto bw
a:
	return 0
a6:
	aT = l0 + 12
	hq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if hq == 5 {
		goto bx
	}
by:
	if l2 != 0 {
		goto bz
	}
bA:
	aN = g
	goto o
bB:
	if r&1 == 0 {
		goto bC
	}
	j = Fn27977(m, 112)
	a = m.M
	if j == 0 {
		goto bD
	}
	W = Fn27977(m, 24)
	a = m.M
	if W == 0 {
		goto bE
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dk
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = dk
bF:
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = W
	if W == 0 {
		goto bG
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = E
	Fn1626(m, j+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(j)+104)) = E
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = aU
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = E
	*(*int64)(unsafe.Add(a, uint32(j)+33)) = E
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aU
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = aU
	v = j
C:
	if v == 0 {
		aN = g
		goto o
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(v)+100)) = dl
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	if r&16 == dl {
		C = v
		D = g
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 8589934594
	C = v
	D = g
	goto d
bx:
	hr = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if hr == 44 {
		goto bB
	}
	goto by
bz:
	my = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = my
	goto bA
bC:
	di = 0
	if l2 != 0 {
		goto bH
	}
bI:
	C = di
	D = g
	goto d
bH:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto bI
bD:
	dj = 0
	Fn27552(m, l2, 14, dj)
	a = m.M
	v = dj
	goto C
bE:
	Fn27552(m, l2, 14, 0)
	a = m.M
	goto bF
bG:
	Fn27978(m, j)
	a = m.M
	v = 0
	goto C
a7:
	dm = 0
	if l2 != 0 {
		goto bJ
	}
bK:
	C = dm
	D = g
	goto d
bJ:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	goto bK
a8:
	if l0 == 0 {
		goto bL
	}
	dn = Fn27625(m, l0)
	a = m.M
	if l2 == 0 {
		goto D
	}
	hu = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = hv
bM:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = do
D:
	aN = g
	goto o
bL:
	if l2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	do = 0
	goto bM
a9:
	k = Fn27977(m, 112)
	a = m.M
	if k == 0 {
		goto bN
	}
	X = Fn27977(m, 24)
	a = m.M
	if X == 0 {
		goto bO
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dq
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = dq
bP:
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = X
	if X == 0 {
		goto bQ
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = F
	Fn1626(m, k+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(k)+104)) = F
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+33)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aV
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(k)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = aV
	y = k
E:
	if y == 0 {
		goto F
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(y)+100)) = dr
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(y))) = l0
	if r&16 == dr {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = 8589934594
F:
	cv = g
	cw = y
	goto bq
bN:
	dp = 0
	Fn27552(m, l2, 14, dp)
	a = m.M
	y = dp
	goto E
bO:
	Fn27552(m, l2, 14, 0)
	a = m.M
	goto bP
bQ:
	Fn27978(m, k)
	a = m.M
	y = 0
	goto E
ba:
	if l0 == 0 {
		goto bR
	}
	ds = Fn27625(m, l0)
	a = m.M
	if l2 == 0 {
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	dt = hA
bS:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dt
G:
	ac = az
	goto j
bR:
	if l2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	dt = 0
	goto bS
bb:
	if l2 != 0 {
		goto bT
	}
bU:
	ac = az
	goto j
bT:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 58
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	goto bU
bc:
	du = 0
	Fn27552(m, l2, 14, du)
	a = m.M
	f = du
	goto B
bd:
	Fn27552(m, l2, 14, 0)
	a = m.M
	goto be
bf:
	Fn27978(m, l)
	a = m.M
	f = 0
	goto B
bg:
	ac = 0
	goto j
bh:
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 8589934594
	goto bi
bk:
	fX = 65578
	if uint64(fX) <= uint64(ax) {
		goto bV
	}
	cx = ax
bW:
	hD = Fn27653(m, l0, 0-cx, 2)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if 0 <= hD {
		goto H
	}
	hF = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = hF + 12
	hG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if hG == 4 {
		goto bX
	}
bY:
	dy = f + 8
	if dy != 0 {
		goto bZ
	}
b0:
	goto i
bj:
	aA = l0
b1:
	mz = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	if mz&262144 != 0 {
		goto b2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dw != 0 {
		aA = dw
		goto b1
	}
	dx = 1
b3:
	if dx == 0 {
		goto bl
	}
	ac = f
	goto j
b2:
	mA = Fn27609(m, aA, 0, 0, 18)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	dx = base.B2i32(mA != 0)
	goto b3
bm:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = 19
	goto i
H:
	hI = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Fn27658(m, hI)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if u < 0 {
		goto b4
	}
	hM = *(*int32)(unsafe.Add(a, uint32(f)))
	z = f + 8
	b = Fn27517(m, hM, cx, 0, z)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	if 65578 <= uint64(ax) {
		goto b5
	}
b6:
	aZ = d + 576
	if aZ != 0 {
		goto b7
	}
b8:
	A = 0
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A == 0 {
		goto b9
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A == hQ {
		goto b
	}
	aB = A - 1
ca:
	if uint32(aB) < uint32(a0) {
		goto b
	}
	w = aB
	a1 = aB
cb:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if hR == 80 {
		goto cc
	}
cd:
	dC = 1
	dD = w - dC
	if uint32(a0) <= uint32(dD) {
		w = dD
		a1 = a1 - dC
		goto cb
	}
b:
	if b != 0 {
		goto ce
	}
cf:
	if z != 0 {
		goto cg
	}
ch:
	goto i
bV:
	cx = fX
	goto bW
bX:
	hH = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if hH == 22 {
		goto H
	}
	goto bY
bZ:
	mB = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(dy))) = mB
	goto b0
b4:
	ag = f + 8
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if dz == 0 {
		goto ci
	}
	dA = Fn27625(m, dz)
	a = m.M
	if ag == 0 {
		goto I
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = hL
cj:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = dB
I:
	goto i
ci:
	if ag == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 18
	dB = 0
	goto cj
b5:
	fY = 20
	mC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(mC) < uint64(fY) {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fY
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hP)
cl:
	goto b6
ck:
	hO = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hO)
	goto cl
b7:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 19
	goto b8
p:
	nj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	nk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if nj != nk {
		goto J
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if jr != 0 {
		goto J
	}
	js = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if js == 0 {
		goto cm
	}
J:
	bs = d + 576
	if bs != 0 {
		goto cn
	}
co:
	Fn27531(m, c)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto b
cp:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ad
	jq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(jq)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	goto p
b9:
	mD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aB = a0 + base.I32_wrap_i64(mD) - 4
	goto ca
cq:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fZ = base.I64_extend_i32_s(a1 - hT)
	mE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(mE) < uint64(fZ) {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fZ
	hV = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hV)
cs:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hW == 1 {
		goto ct
	}
	U = 0
cu:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hX == 1 {
		goto cv
	}
	f0 = 0
cw:
	if uint64(f0) <= 21 {
		goto cx
	}
	a3 = d + 576
	c = Fn27977(m, 80)
	a = m.M
	if c == 0 {
		goto cy
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aQ
cz:
	if c == 0 {
		A = w
		goto h
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if hY == 1 {
		goto cA
	}
	f1 = 0
cB:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f1 + u
	dE = 0
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cy = f2 + 4
	if uint64(cy) < uint64(f2) {
		a5 = dE
		goto K
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(mJ) < uint64(cy) {
		a5 = dE
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cy
	a5 = 1
K:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a5)
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(hZ)
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h0 != 1 {
		goto L
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(cz) {
		goto L
	}
	f3 = cz + 2
	mK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(f3) <= uint64(mK) {
		goto cC
	}
L:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dF)
	a6 = dF
M:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a6 & 65535
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h2 != 1 {
		goto N
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(cA) {
		goto N
	}
	f4 = cA + 2
	mL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(f4) <= uint64(mL) {
		goto cD
	}
N:
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dI)
	a7 = dI
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7 & 65535
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h4 != 1 {
		goto P
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(cB) {
		goto P
	}
	f5 = cB + 2
	mM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(f5) <= uint64(mM) {
		goto cE
	}
P:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dL)
	a8 = dL
Q:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(a8 & 65535)
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h6 != 1 {
		goto R
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(cC) {
		goto R
	}
	f6 = cC + 2
	mN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(f6) <= uint64(mN) {
		goto cF
	}
R:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dO)
	a9 = dO
S:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(a9 & 65535)
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h8 != 1 {
		goto T
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(cD) {
		goto T
	}
	f7 = cD + 4
	mO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(f7) <= uint64(mO) {
		goto cG
	}
T:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dR)
	ba = dR
U:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_extend_i32_u(ba)
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ia != 1 {
		goto V
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(cE) {
		goto V
	}
	f8 = cE + 4
	mP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(f8) <= uint64(mP) {
		goto cH
	}
V:
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dT)
	bb = dT
W:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(bb)
	if uint64(U) < 20 {
		goto X
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic+base.I32_wrap_i64(U)-20)))
	if id != 117853008 {
		goto X
	}
	f9 = U - 20
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(mQ) < uint64(f9) {
		goto cI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ig)
cJ:
	ih = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ii == 1 {
		goto cK
	}
	ga = 0
cL:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ij != 1 {
		goto Y
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cF = gb + 4
	if uint64(cF) < uint64(gb) {
		goto Y
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cF) <= uint64(mS) {
		goto cM
	}
Y:
	ik = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ik)
Z:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if im != 1 {
		goto aa
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(cG) {
		goto aa
	}
	gc = cG + 4
	mT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(gc) <= uint64(mT) {
		goto cN
	}
aa:
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dV)
	ai = dV
ab:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if io != 1 {
		goto ac
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551607 < uint64(cH) {
		goto ac
	}
	gd = cH + 8
	mU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(gd) <= uint64(mU) {
		goto cO
	}
ac:
	ip = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ip)
	H = 0
ad:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if iq != 1 {
		goto ae
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(cI) {
		goto ae
	}
	ge = cI + 4
	mW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ge) <= uint64(mW) {
		goto cP
	}
ae:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dY)
	bc = dY
af:
	is = Fn27598(m, H, b, u, ah, 9355652)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if is != 0 {
		goto cQ
	}
	Fn27531(m, c)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	A = w
	goto h
cc:
	hS = *(*int32)(unsafe.Add(a, uint32(w)))
	if hS == 101010256 {
		goto cq
	}
	goto cd
cr:
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(hU)
	goto cs
ct:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	U = mF
	goto cu
cv:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	mH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f0 = mG - mH
	goto cw
cx:
	a2 = d + 576
	if a2 != 0 {
		goto cR
	}
cS:
	A = w
	goto h
cR:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(a2))) = 21
	goto cS
cy:
	if a3 != 0 {
		goto cT
	}
cU:
	goto cz
cT:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a3))) = 14
	goto cU
cA:
	mI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f1 = mI
	goto cB
cC:
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dH == dG {
		a6 = dG
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f3
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(dH+base.I32_wrap_i64(cz)))))
	a6 = h1
	goto M
cD:
	dJ = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dK == dJ {
		a7 = dJ
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f4
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(dK+base.I32_wrap_i64(cA)))))
	a7 = h3
	goto O
cE:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dN == dM {
		a8 = dM
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f5
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(dN+base.I32_wrap_i64(cB)))))
	a8 = h5
	goto Q
cF:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dQ == dP {
		a9 = dP
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f6
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(dQ+base.I32_wrap_i64(cC)))))
	a9 = h7
	goto S
cG:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dS != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f7
		h9 = *(*int32)(unsafe.Add(a, uint32(dS+base.I32_wrap_i64(cD))))
		ba = h9
		goto U
	}
	ba = 0
	goto U
cH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dU != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f8
		ib = *(*int32)(unsafe.Add(a, uint32(dU+base.I32_wrap_i64(cE))))
		bb = ib
		goto W
	}
	bb = 0
	goto W
ag:
	goto cp
X:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eg = bq | br
	if eg == 0 {
		goto q
	}
	if br == bq {
		goto q
	}
	if uint32(br) < uint32(bq) {
		goto cV
	}
	ne = *(*int64)(unsafe.Add(a, uint32(c)+48))
	nf = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if uint64(nf) < uint64(ne) {
		goto q
	}
	Fn27531(m, c)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	A = w
	goto h
cI:
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ie)
	goto cJ
cK:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ga = mR
	goto cL
cM:
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if il == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	goto Z
cN:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dW != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = gc
		in = *(*int32)(unsafe.Add(a, uint32(dW+base.I32_wrap_i64(cG))))
		ai = in
		goto ab
	}
	ai = 0
	goto ab
cO:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dX != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = gd
		mV = *(*int64)(unsafe.Add(a, uint32(dX+base.I32_wrap_i64(cH))))
		H = mV
		goto ad
	}
	H = 0
	goto ad
cP:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dZ != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
		ir = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_wrap_i64(cI))))
		bc = ir
		goto af
	}
	bc = 0
	goto af
cQ:
	if bc != 1 {
		goto cW
	}
	if H < 0 {
		goto cX
	}
	gf = H + 56
	gg = u + ga
	if uint64(gg) < uint64(gf) {
		goto cY
	}
	if uint64(H) < uint64(u) {
		goto ah
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(u+mX) < uint64(gf) {
		goto ah
	}
	gh = H - u
	mY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(mY) < uint64(gh) {
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gh
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(iy)
c0:
	e = b
	N = 0
c1:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iF != 1 {
		goto ai
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cK = cJ + 4
	if uint64(cK) < uint64(cJ) {
		goto ai
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(cK) <= uint64(mZ) {
		goto c2
	}
ai:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d3)
	bg = d3
aj:
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if iG != 101075792 {
		goto c3
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iK != 1 {
		goto ak
	}
	cL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(cL) {
		goto ak
	}
	gi = cL + 8
	m0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(gi) <= uint64(m0) {
		goto c4
	}
ak:
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iL)
	cM = 0
al:
	if ih&4 == 0 {
		goto am
	}
	if H+cM+12 == gg {
		goto am
	}
	bi = d + 576
	if bi != 0 {
		goto c5
	}
c6:
	if N == 0 {
		goto g
	}
	if e != 0 {
		goto c7
	}
c8:
	Fn27531(m, c)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto b
cW:
	bd = d + 576
	if bd != 0 {
		goto c9
	}
da:
	Fn27531(m, c)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto b
c9:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	goto da
cX:
	be = d + 576
	if be != 0 {
		goto db
	}
dc:
	Fn27531(m, c)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
db:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(be))) = 4
	goto dc
cY:
	bf = d + 576
	if bf != 0 {
		goto dd
	}
de:
	Fn27531(m, c)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto b
dd:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(bf))) = 21
	goto de
g:
	Fn27531(m, c)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto b
ah:
	iz = Fn27653(m, ah, H, 0)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz < 0 {
		goto df
	}
	d2 = Fn27517(m, ah, 56, d - -64, d+576)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if d2 == 0 {
		goto g
	}
	e = d2
	N = 1
	goto c1
cZ:
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ix)
	goto c0
df:
	aj = d + 576
	if ah == 0 {
		goto dg
	}
	d0 = Fn27625(m, ah)
	a = m.M
	if aj == 0 {
		goto an
	}
	iB = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = iC
dh:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = d1
an:
	Fn27531(m, c)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto b
dg:
	if aj == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 18
	d1 = 0
	goto dh
c2:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d4 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = cK
		bg = d4 + base.I32_wrap_i64(cJ)
		goto aj
	}
	bg = 0
	goto aj
c3:
	bh = d + 576
	if bh != 0 {
		goto di
	}
dj:
	if N == 0 {
		goto g
	}
	if e != 0 {
		goto dk
	}
dl:
	Fn27531(m, c)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto b
di:
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(bh))) = 21
	goto dj
dk:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iH == 1 {
		goto dm
	}
dn:
	Fn27978(m, e)
	a = m.M
	goto dl
dm:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, iI)
	a = m.M
	goto dn
c4:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d5 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gi
		m1 = *(*int64)(unsafe.Add(a, uint32(d5+base.I32_wrap_i64(cL))))
		cM = m1
		goto al
	}
	cM = 0
	goto al
am:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iP != 1 {
		goto ao
	}
	gj = *(*int64)(unsafe.Add(a, uint32(e)+16))
	cN = gj + 4
	if uint64(cN) < uint64(gj) {
		goto ao
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(cN) <= uint64(m2) {
		goto do
	}
ao:
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(iQ)
ap:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iS != 1 {
		goto aq
	}
	cO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cO) {
		goto aq
	}
	gk = cO + 4
	m3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(gk) <= uint64(m3) {
		goto dp
	}
aq:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d6)
	aC = d6
ar:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iU != 1 {
		goto as
	}
	cP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551611 < uint64(cP) {
		goto as
	}
	gl = cP + 4
	m4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(gl) <= uint64(m4) {
		goto dq
	}
as:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d8)
	bj = d8
at:
	if bj != ai {
		goto dr
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if iZ != 1 {
		goto au
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(cQ) {
		goto au
	}
	gm = cQ + 8
	m5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(gm) <= uint64(m5) {
		goto ds
	}
au:
	i0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i0)
	I = 0
av:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i1 != 1 {
		goto aw
	}
	cR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(cR) {
		goto aw
	}
	gn = cR + 8
	m7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(gn) <= uint64(m7) {
		goto dt
	}
aw:
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i2)
	cS = 0
ax:
	if I != cS {
		goto du
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i6 != 1 {
		goto ay
	}
	cT = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(cT) {
		goto ay
	}
	gp = cT + 8
	m9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(gp) <= uint64(m9) {
		goto dv
	}
ay:
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i7)
	ad = 0
az:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i8 != 1 {
		goto aA
	}
	cU = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if 18446744073709551607 < uint64(cU) {
		goto aA
	}
	gq = cU + 8
	nb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(gq) <= uint64(nb) {
		goto dw
	}
aA:
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i9)
	ae = 0
aB:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ja == 0 {
		goto dx
	}
	if N != 0 {
		goto dy
	}
dz:
	if base.B2i32(uint64(ad) <= uint64(ae^-1))&base.B2i32(0 <= ae) == 0 {
		goto dA
	}
	nd = base.I64_div_u_s(ad, int64(46))
	if uint64(nd) < uint64(I) {
		goto dB
	}
	gr = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(gr != 4294967295)&base.B2i32(gr != ad) != 0 {
		goto k
	}
	gs = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(gs != 4294967295)&base.B2i32(ae != gs) != 0 {
		goto k
	}
	gt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(gt != 65535)&base.B2i32(I != gt) != 0 {
		goto k
	}
	gu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(gu != 65535)&base.B2i32(I != gu) != 0 {
		goto k
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(ee != 65535)&base.B2i32(ee != aC) != 0 {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ef == 65535 {
		goto ag
	}
	if ef == ai {
		goto ag
	}
k:
	bp = d + 576
	if bp != 0 {
		goto dC
	}
dD:
	goto g
c5:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(bi))) = 21
	goto c6
c7:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iM == 1 {
		goto dE
	}
dF:
	Fn27978(m, e)
	a = m.M
	goto c8
dE:
	iN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, iN)
	a = m.M
	goto dF
do:
	iR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if iR == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cN
	goto ap
dp:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d7 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gk
		iT = *(*int32)(unsafe.Add(a, uint32(d7+base.I32_wrap_i64(cO))))
		aC = iT
		goto ar
	}
	aC = 0
	goto ar
dq:
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d9 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gl
		iV = *(*int32)(unsafe.Add(a, uint32(d9+base.I32_wrap_i64(cP))))
		bj = iV
		goto at
	}
	bj = 0
	goto at
dr:
	bk = d + 576
	if bk != 0 {
		goto dG
	}
dH:
	if N == 0 {
		goto g
	}
	if e != 0 {
		goto dI
	}
dJ:
	Fn27531(m, c)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto b
dG:
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(bk))) = 21
	goto dH
dI:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if iW == 1 {
		goto dK
	}
dL:
	Fn27978(m, e)
	a = m.M
	goto dJ
dK:
	iX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, iX)
	a = m.M
	goto dL
ds:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ea != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gm
		m6 = *(*int64)(unsafe.Add(a, uint32(ea+base.I32_wrap_i64(cQ))))
		I = m6
		goto av
	}
	I = 0
	goto av
dt:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eb != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gn
		m8 = *(*int64)(unsafe.Add(a, uint32(eb+base.I32_wrap_i64(cR))))
		cS = m8
		goto ax
	}
	cS = 0
	goto ax
du:
	bl = d + 576
	if bl != 0 {
		goto dM
	}
dN:
	if N == 0 {
		goto g
	}
	if e != 0 {
		goto dO
	}
dP:
	Fn27531(m, c)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto b
dM:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	goto dN
dO:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if i3 == 1 {
		goto dQ
	}
dR:
	Fn27978(m, e)
	a = m.M
	goto dP
dQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, i4)
	a = m.M
	goto dR
dv:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ec != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gp
		na = *(*int64)(unsafe.Add(a, uint32(ec+base.I32_wrap_i64(cT))))
		ad = na
		goto az
	}
	ad = 0
	goto az
dw:
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ed != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = gq
		nc = *(*int64)(unsafe.Add(a, uint32(ed+base.I32_wrap_i64(cU))))
		ae = nc
		goto aB
	}
	ae = 0
	goto aB
dx:
	bm = d + 576
	if bm != 0 {
		goto dS
	}
dT:
	if N == 0 {
		goto g
	}
	if e != 0 {
		goto dU
	}
dV:
	Fn27531(m, c)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto b
dS:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = 20
	goto dT
dU:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if jb == 1 {
		goto dW
	}
dX:
	Fn27978(m, e)
	a = m.M
	goto dV
dW:
	jc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, jc)
	a = m.M
	goto dX
dy:
	if e != 0 {
		goto dY
	}
dZ:
	goto dz
dY:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if je == 1 {
		goto d0
	}
d1:
	Fn27978(m, e)
	a = m.M
	goto dZ
d0:
	jf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn27978(m, jf)
	a = m.M
	goto d1
dA:
	bn = d + 576
	if bn != 0 {
		goto d2
	}
d3:
	Fn27531(m, c)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto b
d2:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(bn))) = 4
	goto d3
dB:
	bo = d + 576
	if bo != 0 {
		goto d4
	}
d5:
	Fn27531(m, c)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto b
d4:
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(bo))) = 21
	goto d5
dC:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 10
	*(*int32)(unsafe.Add(a, uint32(bp))) = 21
	goto dD
q:
	if eg != 0 {
		goto d6
	}
	gv = *(*int64)(unsafe.Add(a, uint32(c)+56))
	nh = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if gv|nh != 0 {
		cV = gv
		goto aC
	}
	gw = 0
	ni = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if ni == gw {
		goto p
	}
	cV = gw
aC:
	jm = *(*int32)(unsafe.Add(a, uint32(f)))
	jn = Fn27598(m, cV, b, u, jm, 9355682)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn != 0 {
		goto p
	}
	Fn27531(m, c)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	A = w
	goto h
cV:
	Fn27531(m, c)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	A = w
	goto h
d6:
	ng = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cV = ng
	goto aC
cm:
	gx = *(*int64)(unsafe.Add(a, uint32(c)+48))
	nl = *(*int64)(unsafe.Add(a, uint32(c)+56))
	gy = gx + nl
	if uint64(gy) < uint64(gx) {
		goto d7
	}
	jv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if jv&4 == 0 {
		goto aD
	}
	nm = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if gy == nm {
		goto aD
	}
	bu = d + 576
	if bu != 0 {
		goto d8
	}
d9:
	Fn27531(m, c)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	goto b
cn:
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = 1
	goto co
d7:
	bt = d + 576
	if bt != 0 {
		goto ea
	}
eb:
	Fn27531(m, c)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto b
ea:
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(bt))) = 4
	goto eb
aD:
	gz = U + 20
	nn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(nn) < uint64(gz) {
		goto ec
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gz
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(jy)
ed:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if jz != 1 {
		goto aE
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(cW) {
		goto aE
	}
	gA = cW + 2
	no = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(gA) <= uint64(no) {
		goto ee
	}
aE:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(eh)
	bv = eh
aF:
	bw = bv & 65535
	np = *(*int64)(unsafe.Add(a, uint32(c)+48))
	nq = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(U+u) < uint64(np+nq) {
		goto ef
	}
	if bw == 0 {
		goto eg
	}
eh:
	gB = U + 22
	nr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(nr) < uint64(gB) {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gB
	jE = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(jE)
ej:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if jF == 1 {
		goto ek
	}
	aR = 0
el:
	cX = base.I64_extend_i32_u(bw)
	if aR != cX {
		goto em
	}
	bz = bw
en:
	O = bz & 65535
	if O == 0 {
		goto r
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if jI != 1 {
		goto aG
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cZ = cY + base.I64_extend_i32_u(bz)&65535
	if uint64(cZ) < uint64(cY) {
		goto aG
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cZ) <= uint64(nu) {
		goto eo
	}
aG:
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ek)
	bA = ek
aH:
	bB = d + 576
	if O != 0 {
		goto ep
	}
eq:
	P = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = P
	if P != 0 {
		goto r
	}
	Fn27531(m, c)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto b
d8:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bu))) = 21
	goto d9
ec:
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(jx)
	goto ed
ee:
	ei = 0
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ej == ei {
		bv = ei
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gA
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(ej+base.I32_wrap_i64(cW)))))
	bv = jA
	goto aF
ef:
	bx = d + 576
	if bx != 0 {
		goto er
	}
es:
	Fn27531(m, c)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b
er:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = 21
	goto es
r:
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(u) <= uint64(c0) {
		goto et
	}
	ex = 0
	jT = *(*int32)(unsafe.Add(a, uint32(f)))
	jU = Fn27653(m, jT, c0, ex)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if jU < 0 {
		goto eu
	}
	ny = Fn27658(m, bH)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if ny == nz {
		i = ex
		goto aI
	}
	bI = d + 576
	if bI != 0 {
		goto ev
	}
ew:
	Fn27531(m, c)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	goto b
eg:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if jC&4 == 0 {
		goto r
	}
	goto eh
ei:
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(jD)
	goto ej
ek:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+8))
	nt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aR = ns - nt
	goto el
em:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if jG&4 != 0 {
		goto ex
	}
	if uint64(aR) < uint64(cX) {
		goto ey
	}
	gC = cX
ez:
	bz = base.I32_wrap_i64(gC)
	goto en
ex:
	by = d + 576
	if by != 0 {
		goto eA
	}
eB:
	Fn27531(m, c)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto b
eA:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(by))) = 21
	goto eB
ey:
	gC = aR
	goto ez
eo:
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if el != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
		bA = el + base.I32_wrap_i64(cY)
		goto aH
	}
	bA = 0
	goto aH
ep:
	switch int32(-1) {
	case 0:
		goto eC
	case 1:
		goto eD
	case 2:
		goto eE
	default:
		eo = 1
		ep = 0
	}
eF:
	s = Fn27977(m, 20)
	a = m.M
	if s == 0 {
		goto eG
	}
	aD = Fn27977(m, O+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD == 0 {
		goto eH
	}
	if O != 0 {
		goto eI
	}
eJ:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = er
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(O)
	*(*uint8)(unsafe.Add(a, uint32(O+aD))) = uint8(er)
	if eo != 0 {
		goto eK
	}
	jJ = Fn27679(m, s, ep)
	a = m.M
	if jJ != 5 {
		goto eL
	}
	jK = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn27978(m, jK)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn27978(m, jL)
	a = m.M
	Fn27978(m, s)
	a = m.M
	Fn27552(m, bB, 18, 0)
	a = m.M
	goto eq
aJ:
	eo = 0
	ep = en
	goto eF
eC:
	en = 2
	goto aJ
eE:
	em = 0
	Fn27552(m, bB, 18, em)
	a = m.M
	P = em
	goto l
eD:
	en = 4
	goto aJ
eG:
	eq = 0
	Fn27552(m, bB, 14, eq)
	a = m.M
	P = eq
	goto l
eH:
	Fn27978(m, s)
	a = m.M
	P = 0
	goto l
eI:
	base.MemoryCopy(m, aD, bA, O)
	goto eJ
eK:
	P = s
	goto l
eL:
	P = s
	goto l
aI:
	gE = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if gE == 0 {
		bK = 1
		goto aK
	}
	eA = 0
	j1 = Fn27601(m, c, c+16, 16, gE, d+576)
	a = m.M
	if j1 == eA {
		bK = eA
		goto aK
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	gF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(c4) < uint64(gF) {
		goto eM
	}
	gJ = gF
eN:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gJ
	bK = 1
aK:
	if bK == 0 {
		goto m
	}
	gK = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if gK == 0 {
		goto eO
	}
	bL = 0
	J = 0
	c5 = gK
eP:
	gL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j3 = base.B2i32(J != gL)
	if j3 == 0 {
		goto eQ
	}
eR:
	h = Fn27977(m, 104)
	a = m.M
	if h != 0 {
		goto eS
	}
eT:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j7+bL))) = h
	if h != 0 {
		goto eU
	}
eV:
	aF = d + 576
	eD = 21
	kb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if kb == eD {
		goto eW
	}
	if J != gL {
		goto m
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d+576)))
	if kd != 19 {
		goto m
	}
	gU = 8388607
	if uint64(gU) <= uint64(J) {
		goto eX
	}
	gV = J
eY:
	eE = base.I32_wrap_i64(gV)<<8 | 4
eZ:
	if aF != 0 {
		goto e0
	}
m:
	Fn27531(m, c)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if i != 0 {
		goto e1
	}
e2:
	goto b
et:
	gD = c0 - u
	nv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(nv) < uint64(gD) {
		goto e3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gD
	jO = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(jO)
e4:
	nw = *(*int64)(unsafe.Add(a, uint32(c)+48))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if jP != 1 {
		goto aL
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	c2 = c1 + nw
	if uint64(c2) < uint64(c1) {
		goto aL
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(c2) <= uint64(nx) {
		goto e5
	}
aL:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(es)
	Z = es
aM:
	if Z == 0 {
		goto e6
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bD = 0
	if 4294967295 < uint64(c3) {
		aE = bD
		goto s
	}
	if Z == 0 {
		goto e7
	}
	ev = Fn27977(m, 24)
	a = m.M
	if ev == 0 {
		aE = bD
		goto s
	}
	Q = ev
	ew = Z
e8:
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ew
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(jR)
	*(*uint8)(unsafe.Add(a, uint32(Q)+1)) = uint8(base.B2i32(Z == 0))
	aE = Q
s:
	bF = aE
e9:
	if bF != 0 {
		i = bF
		goto aI
	}
	bG = d + 576
	if bG != 0 {
		goto fa
	}
fb:
	Fn27531(m, c)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto b
e3:
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(jN)
	goto e4
e5:
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if et != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2
		Z = et + base.I32_wrap_i64(c1)
		goto aM
	}
	Z = 0
	goto aM
e6:
	bC = d + 576
	if bC != 0 {
		goto fc
	}
fd:
	Fn27531(m, c)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto b
fc:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bC))) = 21
	goto fd
e7:
	bE = Fn27977(m, base.I32_wrap_i64(c3))
	a = m.M
	if bE == 0 {
		aE = bD
		goto s
	}
	eu = Fn27977(m, 24)
	a = m.M
	if eu != 0 {
		Q = eu
		ew = bE
		goto e8
	}
	Fn27978(m, bE)
	a = m.M
	bF = 0
	goto e9
fa:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = 14
	goto fb
eu:
	ak = d + 576
	if bH == 0 {
		goto fe
	}
	ey = Fn27625(m, bH)
	a = m.M
	if ak == 0 {
		goto aN
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	ez = jX
ff:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ez
aN:
	Fn27531(m, c)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto b
fe:
	if ak == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 18
	ez = 0
	goto ff
ev:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bI))) = 19
	goto ew
eM:
	gG = c4
	bJ = base.I32_wrap_i64(c4) << 4
fg:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27547(m, j2+bJ)
	a = m.M
	gH = gG + 1
	gI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(gH) < uint64(gI) {
		gG = gH
		bJ = bJ + 16
		goto fg
	}
	gJ = gI
	goto eN
aO:
	if i != 0 {
		goto fh
	}
fi:
	Fn27531(m, c)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto b
fj:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ke&4 == 0 {
		goto t
	}
	if i != 0 {
		goto fk
	}
	kg = *(*int32)(unsafe.Add(a, uint32(f)))
	gZ = Fn27658(m, kg)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if gZ < 0 {
		goto fl
	}
	nD = *(*int64)(unsafe.Add(a, uint32(c)+48))
	nE = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if gZ == nD+nE {
		goto t
	}
fm:
	bO = d + 576
	if bO != 0 {
		goto fn
	}
fo:
	goto aO
u:
	bN = d + 576
	if bN != 0 {
		goto fp
	}
fq:
	goto aO
aP:
	nA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if gY == nA {
		goto fj
	}
	goto u
eO:
	gY = 0
	goto aP
fr:
	gY = gW
	goto aP
eQ:
	if uint64(c5) < 46 {
		goto u
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if j4&1 != 0 {
		goto u
	}
	eB = 0
	j5 = Fn27601(m, c, c+16, 16, 65536, d+576)
	a = m.M
	if j5 == eB {
		eC = eB
		goto fs
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(c6) < uint64(gM) {
		goto ft
	}
	gQ = gM
fu:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gQ
	eC = 1
fs:
	if eC == 0 {
		goto m
	}
	goto eR
ft:
	gN = c6
	bM = base.I32_wrap_i64(c6) << 4
fv:
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27547(m, j6+bM)
	a = m.M
	gO = gN + 1
	gP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(gO) < uint64(gP) {
		gN = gO
		bM = bM + 16
		goto fv
	}
	gQ = gP
	goto fu
eS:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = af
	*(*uint16)(unsafe.Add(a, uint32(h)+64)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = al
	*(*uint16)(unsafe.Add(a, uint32(h)+84)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = al
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = -2118778880
	goto eT
fw:
	gW = J + 1
	gX = c5 - gR
	if gX != 0 {
		bL = bL + 16
		J = gW
		c5 = gX
		goto eP
	}
	goto fr
eU:
	j8 = *(*int32)(unsafe.Add(a, uint32(f)))
	j9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gR = Fn27539(m, h, j8, i, 0, 0, int32(uint32(j9&4)>>2), d+576)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	if 0 <= gR {
		goto fw
	}
	goto eV
eW:
	kc = *(*int32)(unsafe.Add(a, uint32(d+576)+4))
	gS = 8388607
	if uint64(gS) <= uint64(J) {
		goto fx
	}
	gT = J
fy:
	eE = kc&255 | base.I32_wrap_i64(gT)<<8
	goto eZ
fx:
	gT = gS
	goto fy
eX:
	gV = gU
	goto eY
e0:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	goto m
fp:
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(bN))) = 21
	goto fq
t:
	if i != 0 {
		goto fz
	}
fA:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if kn&4 == 0 {
		goto v
	}
	q = d - -64
	V = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = -1
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 656191
	*(*int64)(unsafe.Add(a, uint32(q))) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = V
	*(*uint16)(unsafe.Add(a, uint32(q)+64)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = an
	*(*uint16)(unsafe.Add(a, uint32(q)+84)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = an
	*(*int64)(unsafe.Add(a, uint32(q)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = -2118778880
	nF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if nF == V {
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(c)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	g0 = *(*int64)(unsafe.Add(a, uint32(kp)+72))
	B = 0
	c7 = g0
	c8 = g0
	K = 0
fB:
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = *(*int32)(unsafe.Add(a, uint32(kq+B)))
	c9 = *(*int64)(unsafe.Add(a, uint32(bP)+72))
	if uint64(c9) < uint64(c7) {
		goto fC
	}
	da = c7
fD:
	nG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(nG) < uint64(da) {
		goto fE
	}
	nH = *(*int64)(unsafe.Add(a, uint32(bP)+32))
	eJ = *(*int32)(unsafe.Add(a, uint32(bP)+48))
	if eJ != 0 {
		goto fF
	}
	eK = 0
fG:
	g1 = c9 + nH + base.I64_extend_i32_u(eK&65535) + 30
	if uint64(c8) < uint64(g1) {
		goto fH
	}
	db = c8
fI:
	nI = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(nI) < uint64(db) {
		goto fJ
	}
	ku = *(*int32)(unsafe.Add(a, uint32(f)))
	kv = *(*int32)(unsafe.Add(a, uint32(c)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv+B)))
	nJ = *(*int64)(unsafe.Add(a, uint32(kw)+72))
	kx = Fn27653(m, ku, nJ, 0)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if kx < 0 {
		goto fK
	}
	eN = 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC+B)))
	nK = *(*int64)(unsafe.Add(a, uint32(kD)+32))
	nL = Fn27539(m, d - -64, bS, 0, eN, nK, eN, d+576)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if nL == -1 {
		goto fL
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(kU+B)))
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	if uint32(kV) < uint32(kW) {
		goto e
	}
	kX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if kX != kY {
		goto e
	}
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+20)))
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if kZ != k0 {
		goto e
	}
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+22)))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+86)))
	if k1 != k2 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+48))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+112))
	eQ = 0
	if aI != 0 {
		goto fM
	}
	eR = eQ
fN:
	if eR == 0 {
		goto fO
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+4)))
	if eS == k3 {
		goto fP
	}
	eT = eQ
fQ:
	eU = eT
fR:
	if eU == 0 {
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+88))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+24))
	k7 = base.B2i32(bU != eV)
	if bU != eV {
		goto aQ
	}
	nM = *(*int64)(unsafe.Add(a, uint32(x)+32))
	nN = *(*int64)(unsafe.Add(a, uint32(d)+96))
	if nM != nN {
		goto aQ
	}
	nO = *(*int64)(unsafe.Add(a, uint32(x)+40))
	nP = *(*int64)(unsafe.Add(a, uint32(d)+104))
	if nO == nP {
		goto w
	}
aQ:
	if base.B2i32(bU != 0)&k7 != 0 {
		goto e
	}
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+76)))
	if k8&8 == 0 {
		goto e
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(d)+96))
	if g4 != 0 {
		goto fS
	}
fT:
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+104))
	if g5 == 0 {
		goto w
	}
	nR = *(*int64)(unsafe.Add(a, uint32(x)+40))
	if nR == g5 {
		goto w
	}
e:
	bV = d + 576
	g6 = 8388607
	if uint64(g6) <= uint64(K) {
		goto fU
	}
	g7 = K
fV:
	if bV != 0 {
		goto fW
	}
fX:
	o = d - -64
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if k9 == 1 {
		goto fY
	}
fZ:
	lb = *(*int32)(unsafe.Add(a, uint32(o)+48))
	Fn27670(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 0
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if lc != 1 {
		goto f0
	}
f1:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ld&8 == 0 {
		goto f2
	}
f0:
	le = *(*int32)(unsafe.Add(a, uint32(o)+52))
	Fn27558(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = 0
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if lf != 1 {
		goto f3
	}
f2:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if lg&4 == 0 {
		goto f4
	}
f3:
	lh = *(*int32)(unsafe.Add(a, uint32(o)+56))
	Fn27670(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = 0
	li = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if li != 1 {
		goto f5
	}
f4:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if lj&128 == 0 {
		goto f6
	}
f5:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if bW != 0 {
		goto f7
	}
	eX = 0
f8:
	Fn27978(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
f6:
	Fn27531(m, c)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	goto b
fk:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if kf == 1 {
		goto f9
	}
	eF = 0
ga:
	if eF == 0 {
		goto fm
	}
	goto t
f9:
	nB = *(*int64)(unsafe.Add(a, uint32(i)+16))
	nC = *(*int64)(unsafe.Add(a, uint32(i)+8))
	eF = base.B2i32(nB == nC)
	goto ga
fl:
	am = d + 576
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if eG == 0 {
		goto gb
	}
	eH = Fn27625(m, eG)
	a = m.M
	if am == 0 {
		goto aR
	}
	ki = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eI = kj
gc:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = eI
aR:
	Fn27531(m, c)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto b
gb:
	if am == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 18
	eI = 0
	goto gc
fn:
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(bO))) = 21
	goto fo
fz:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if kl == 1 {
		goto gd
	}
ge:
	Fn27978(m, i)
	a = m.M
	goto fA
gd:
	km = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn27978(m, km)
	a = m.M
	goto ge
v:
	if b != 0 {
		goto gf
	}
gg:
	lN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = lN
	nU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = nV
	fb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if fb != 0 {
		goto gh
	}
	fc = 0
gi:
	if fc&65535 != 22 {
		goto c
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	b3 = *(*int32)(unsafe.Add(a, uint32(lP)))
	fd = 9225508
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if fe == 0 {
		goto gj
	}
	b4 = b3 + 1
	aa = fd
	b5 = 13
	aq = fe
gk:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aq != ff {
		aL = aa
		aM = aq
		goto x
	}
	if ff == 0 {
		aL = aa
		aM = aq
		goto x
	}
	if b5 == 0 {
		aL = aa
		aM = aq
		goto x
	}
	b6 = 1
	fg = aa + b6
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fh != 0 {
		b4 = b4 + b6
		aa = fg
		b5 = b5 - b6
		aq = fh
		goto gk
	}
	aL = fg
	aM = 0
x:
	fi = aL
	fj = aM
gl:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if fj-lQ != 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(b3)+14))
	b7 = base.I32_wrap_i64(L)
	fk = base.I32_extend8_s(b7)
	if uint32((b7-48)&255) <= 9 {
		goto gm
	}
	if 6 <= uint32((b7-65)&255) {
		goto gn
	}
	fl = fk - 55
gp:
	b8 = fl
gq:
	b9 = base.I32_wrap_i64(int64(uint64(L) >> 8))
	fm = base.I32_extend8_s(b9)
	if uint32((b9-48)&255) <= 9 {
		goto gr
	}
	if 6 <= uint32((b9-65)&255) {
		goto gs
	}
	fn = fm - 55
gt:
	ca = fn
gu:
	if b8 < 0 {
		goto c
	}
	if ca < 0 {
		goto c
	}
	cb = base.I32_wrap_i64(int64(uint64(L) >> 16))
	fo = base.I32_extend8_s(cb)
	if 10 <= uint32((cb-48)&255) {
		goto gv
	}
	cc = fo - 48
gw:
	cd = base.I32_wrap_i64(int64(uint64(L) >> 24))
	fq = base.I32_extend8_s(cd)
	if 10 <= uint32((cd-48)&255) {
		goto gx
	}
	ce = fq - 48
gy:
	if cc < 0 {
		goto c
	}
	if ce < 0 {
		goto c
	}
	cf = base.I32_wrap_i64(int64(uint64(L) >> 32))
	fs = base.I32_extend8_s(cf)
	if 10 <= uint32((cf-48)&255) {
		goto gz
	}
	cg = fs - 48
gA:
	ch = base.I32_wrap_i64(int64(uint64(L) >> 40))
	fu = base.I32_extend8_s(ch)
	if 10 <= uint32((ch-48)&255) {
		goto gB
	}
	ci = fu - 48
gC:
	if cg < 0 {
		goto c
	}
	if ci < 0 {
		goto c
	}
	cj = base.I32_wrap_i64(int64(uint64(L) >> 48))
	fw = base.I32_extend8_s(cj)
	if 10 <= uint32((cj-48)&255) {
		goto gD
	}
	ck = fw - 48
gE:
	cl = base.I32_wrap_i64(int64(uint64(L) >> 56))
	fy = base.I32_extend8_s(cl)
	if 10 <= uint32((cl-48)&255) {
		goto gF
	}
	cm = fy - 48
gG:
	if ck < 0 {
		goto c
	}
	if cm < 0 {
		goto c
	}
	S = d + 576
	hd = -1
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = hd
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = aS
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = aS
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = hd
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = aS
	cn = 4
	co = 8
	*(*int32)(unsafe.Add(a, uint32(d)+624)) = ck<<(uint(cn)%32) + (cg<<(uint(cn)%32)+(ca<<(uint(co)%32)+b8<<12+cc<<(uint(cn)%32)+ce)<<(uint(co)%32)+ci)<<(uint(co)%32) + cm
	he = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+600)) = he
	nW = *(*int64)(unsafe.Add(a, uint32(d)+576))
	*(*int64)(unsafe.Add(a, uint32(d)+576)) = nW | 36
	lR = *(*int32)(unsafe.Add(a, uint32(f)))
	nX = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hf = 0
	ar = 0
	cp = Fn27660(m, lR, nX, he, d+576, hf, ar, ar, ar, hf, ar, ar)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if cp == 0 {
		goto c
	}
	as = Fn27623(m, cp, 1, 0)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if as != 0 {
		goto gH
	}
	fA = cp
gI:
	Fn27633(m, fA)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
c:
	at = *(*int32)(unsafe.Add(a, uint32(c)+72))
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if l3&4 != 0 {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = at
gK:
	Fn27978(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(f)+92))
	hh = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if hh == 0 {
		goto y
	}
	hk = float64(4.294967295e+09)
	hl = base.F64_div(base.F64_convert_i64_u(hh), float64(0.75))
	if base.F64_ge(hl, hk) != 0 {
		goto gL
	}
	hm = hl
gM:
	fB = base.I32_trunc_sat_f64_u(hm)
	if uint32(fB) <= 2147483648 {
		goto gN
	}
	T = -2147483648
gO:
	cr = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(T) <= uint32(cr) {
		goto y
	}
	fH = 4
	fI = 0
	if T == fI {
		av = fI
		goto aS
	}
	hi = base.I64_extend_i32_u(T) * base.I64_extend_i32_u(fH)
	fJ = base.I32_wrap_i64(hi)
	if uint32(T|fH) < 65536 {
		av = fJ
		goto aS
	}
	if base.I32_wrap_i64(int64(uint64(hi)>>32)) != 0 {
		goto gP
	}
	fK = fJ
gQ:
	av = fK
aS:
	ab = Fn27977(m, av)
	a = m.M
	if ab == 0 {
		goto z
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab-4))))
	if l6&3 == 0 {
		goto z
	}
	if av == 0 {
		goto z
	}
	base.MemoryFill(m, ab, int32(0), av)
z:
	if ab == 0 {
		goto gR
	}
	fL = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if cr == 0 {
		goto aT
	}
	nY = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if nY == 0 {
		goto aT
	}
	cs = 0
gS:
	fM = *(*int32)(unsafe.Add(a, uint32(fL+cs<<2)))
	if fM != 0 {
		goto gT
	}
gU:
	fP = cs + 1
	if fP != cr {
		cs = fP
		goto gS
	}
aT:
	Fn27978(m, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = T
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = ab
y:
	nZ = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if nZ != 0 {
		goto gV
	}
gW:
	mg = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = mg
	ac = f
	goto j
fC:
	da = c9
	goto fD
fE:
	bQ = d + 576
	if bQ != 0 {
		goto gX
	}
gY:
	Fn27531(m, c)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto b
gX:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 19
	goto gY
fF:
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(eJ)+4)))
	eK = ks
	goto fG
fH:
	db = g1
	goto fI
fJ:
	bR = d + 576
	if bR != 0 {
		goto gZ
	}
g0:
	Fn27531(m, c)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto b
gZ:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(bR))) = 19
	goto g0
fK:
	ao = d + 576
	if bS == 0 {
		goto g1
	}
	eL = Fn27625(m, bS)
	a = m.M
	if ao == 0 {
		goto aU
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	eM = kA
g2:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = eM
aU:
	Fn27531(m, c)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	goto b
g1:
	if ao == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 18
	eM = 0
	goto g2
fL:
	kF = *(*int32)(unsafe.Add(a, uint32(d+576)))
	if kF == 21 {
		goto g3
	}
g4:
	n = d - -64
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if kH == 1 {
		goto g5
	}
g6:
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+48))
	Fn27670(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if kK != 1 {
		goto g7
	}
g8:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kL&8 == 0 {
		goto g9
	}
g7:
	kM = *(*int32)(unsafe.Add(a, uint32(n)+52))
	Fn27558(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = 0
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if kN != 1 {
		goto ha
	}
g9:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kO&4 == 0 {
		goto hb
	}
ha:
	kP = *(*int32)(unsafe.Add(a, uint32(n)+56))
	Fn27670(m, kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if kQ != 1 {
		goto hc
	}
hb:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kR&128 == 0 {
		goto hd
	}
hc:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if bT != 0 {
		goto he
	}
	eP = 0
hf:
	Fn27978(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
hd:
	Fn27531(m, c)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto b
g3:
	aG = d + 576
	kG = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	g2 = 8388607
	if uint64(g2) <= uint64(K) {
		goto hg
	}
	g3 = K
hh:
	if aG != 0 {
		goto hi
	}
hj:
	goto g4
hg:
	g3 = g2
	goto hh
hi:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = kG&255 | base.I32_wrap_i64(g3)<<8
	*(*int32)(unsafe.Add(a, uint32(aG))) = 21
	goto hj
g5:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kI&2 == 0 {
		goto g8
	}
	goto g6
he:
	eO = Fn27955(m, bT)
	a = m.M
	if eO != 0 {
		goto hk
	}
hl:
	kS = *(*int32)(unsafe.Add(a, uint32(n)+88))
	eP = kS
	goto hf
hk:
	base.MemoryFill(m, bT, int32(0), eO)
	goto hl
w:
	lm = *(*int32)(unsafe.Add(a, uint32(c)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm+B)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ln)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if aJ != 0 {
		goto hm
	}
	e3 = bX
hn:
	lv = *(*int32)(unsafe.Add(a, uint32(c)))
	e4 = *(*int32)(unsafe.Add(a, uint32(lv+B)))
	*(*int32)(unsafe.Add(a, uint32(e4)+52)) = e3
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e4)+4)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = 0
	p = d - -64
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if lw == e5 {
		goto ho
	}
hp:
	ly = *(*int32)(unsafe.Add(a, uint32(p)+48))
	Fn27670(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if lz != 1 {
		goto hq
	}
hr:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lA&8 == 0 {
		goto hs
	}
hq:
	lB = *(*int32)(unsafe.Add(a, uint32(p)+52))
	Fn27558(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = 0
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if lC != 1 {
		goto ht
	}
hs:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lD&4 == 0 {
		goto hu
	}
ht:
	lE = *(*int32)(unsafe.Add(a, uint32(p)+56))
	Fn27670(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = 0
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if lF != 1 {
		goto hv
	}
hu:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lG&128 == 0 {
		goto hw
	}
hv:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if b1 != 0 {
		goto hx
	}
	e7 = 0
hy:
	Fn27978(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
hw:
	e8 = 0
	lI = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(lI+B)))
	lJ = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if lJ != 0 {
		ap = e8
		goto A
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+84)))
	switch e9 - 257 {
	case 0:
		goto hz
	case 1:
		goto hA
	case 2:
		goto hB
	default:
	}
	switch e9 {
	case 0:
		ay = 0
		goto n
	case 1:
		goto hC
	default:
		ap = e8
	}
A:
	if ap != 0 {
		goto hD
	}
	hc = K + 1
	nT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(hc) < uint64(nT) {
		B = B + 16
		c7 = da
		c8 = db
		K = hc
		goto fB
	}
	goto v
fM:
	eR = aH
	goto fN
fO:
	eU = base.B2i32(aH == aI)
	goto fR
fP:
	k4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	k5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	k6 = Fn27942(m, k4, k5, eS)
	a = m.M
	eT = base.B2i32(k6 == 0)
	goto fQ
fS:
	nQ = *(*int64)(unsafe.Add(a, uint32(x)+32))
	if nQ != g4 {
		goto e
	}
	goto fT
fU:
	g7 = g6
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = base.I32_wrap_i64(g7)<<8 | 6
	*(*int32)(unsafe.Add(a, uint32(bV))) = 21
	goto fX
fY:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if la&2 == 0 {
		goto f1
	}
	goto fZ
f7:
	eW = Fn27955(m, bW)
	a = m.M
	if eW != 0 {
		goto hE
	}
hF:
	lk = *(*int32)(unsafe.Add(a, uint32(o)+88))
	eX = lk
	goto f8
hE:
	base.MemoryFill(m, bW, int32(0), eW)
	goto hF
hm:
	bY = aJ
hG:
	eY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if eY != 0 {
		bY = eY
		goto hG
	}
	if bX != 0 {
		goto hH
	}
hI:
	e3 = aJ
	goto hn
hH:
	t = bX
	bZ = bY
hJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(t)+8)))
	R = aJ
hK:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(R)+8)))
	if lp != lo {
		goto aV
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+10)))
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(t)+10)))
	if b0 != lq {
		goto aV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if b0 == 0 {
		goto aW
	}
	lr = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ls = Fn27942(m, lr, e0, b0)
	a = m.M
	if ls == 0 {
		goto aW
	}
aV:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if e1 != 0 {
		R = e1
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(bZ))) = t
	e2 = t
hL:
	if eZ != 0 {
		t = eZ
		bZ = e2
		goto hJ
	}
	goto hI
aW:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = lt | lu&768
	Fn27978(m, e0)
	a = m.M
	Fn27978(m, t)
	a = m.M
	e2 = bZ
	goto hL
ho:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lx&2 == 0 {
		goto hr
	}
	goto hp
hx:
	e6 = Fn27955(m, b1)
	a = m.M
	if e6 != 0 {
		goto hM
	}
hN:
	lH = *(*int32)(unsafe.Add(a, uint32(p)+88))
	e7 = lH
	goto hy
hM:
	base.MemoryFill(m, b1, int32(0), e6)
	goto hN
n:
	g8 = *(*int64)(unsafe.Add(a, uint32(aK)+40))
	g9 = g8 + ay
	if uint64(g9) < uint64(g8) {
		ap = 20
		goto A
	}
	nS = *(*int64)(unsafe.Add(a, uint32(aK)+32))
	if nS != g9 {
		goto hO
	}
	fa = 0
hP:
	ap = fa
	goto A
hB:
	ay = 28
	goto n
hA:
	ay = 24
	goto n
hz:
	ay = 20
	goto n
hC:
	ay = 12
	goto n
hO:
	fa = 20
	goto hP
hD:
	b2 = d + 576
	ha = 8388607
	if uint64(ha) <= uint64(K) {
		goto hQ
	}
	hb = K
hR:
	if b2 != 0 {
		goto hS
	}
hT:
	Fn27531(m, c)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto b
hQ:
	hb = ha
	goto hR
hS:
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = ap | base.I32_wrap_i64(hb)<<8
	*(*int32)(unsafe.Add(a, uint32(b2))) = 21
	goto hT
gf:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if lL == 1 {
		goto hU
	}
hV:
	Fn27978(m, b)
	a = m.M
	goto gg
hU:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, lM)
	a = m.M
	goto hV
gh:
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(fb)+4)))
	fc = lO
	goto gi
gj:
	fi = fd
	fj = 0
	goto gl
gm:
	b8 = fk - 48
	goto gq
gn:
	fl = -1
	goto gp
gr:
	ca = fm - 48
	goto gu
gs:
	fn = -1
	goto gt
gv:
	if 6 <= uint32((cb-65)&255) {
		goto hW
	}
	fp = fo - 55
hX:
	cc = fp
	goto gw
hW:
	fp = -1
	goto hX
gx:
	if 6 <= uint32((cd-65)&255) {
		goto hY
	}
	fr = fq - 55
hZ:
	ce = fr
	goto gy
hY:
	fr = -1
	goto hZ
gz:
	if 6 <= uint32((cf-65)&255) {
		goto h0
	}
	ft = fs - 55
h1:
	cg = ft
	goto gA
h0:
	ft = -1
	goto h1
gB:
	if 6 <= uint32((ch-65)&255) {
		goto h2
	}
	fv = fu - 55
h3:
	ci = fv
	goto gC
h2:
	fv = -1
	goto h3
gD:
	if 6 <= uint32((cj-65)&255) {
		goto h4
	}
	fx = fw - 55
h5:
	ck = fx
	goto gE
h4:
	fx = -1
	goto h5
gF:
	if 6 <= uint32((cl-65)&255) {
		goto h6
	}
	fz = fy - 55
h7:
	cm = fz
	goto gG
h6:
	fz = -1
	goto h7
aX:
	hg = Fn27651(m, as, d - -64, 512)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if 0 < hg {
		goto aX
	}
	Fn27633(m, as)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if hg != 0 {
		goto c
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lZ | 4
	goto c
gH:
	lU = Fn27642(m, as)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	if lU == 0 {
		goto aX
	}
	fA = as
	goto gI
gJ:
	if at != 0 {
		goto h8
	}
h9:
	goto gK
h8:
	l4 = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn27978(m, l4)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn27978(m, l5)
	a = m.M
	Fn27978(m, at)
	a = m.M
	goto h9
gL:
	hm = hk
	goto gM
gN:
	cq = 1
	fC = fB - cq
	fD = int32(uint32(fC)>>(uint(cq)%32)) | fC
	fE = int32(uint32(fD)>>2) | fD
	fF = int32(uint32(fE)>>4) | fE
	fG = int32(uint32(fF)>>8) | fF
	T = int32(uint32(fG)>>16) | fG + cq
	goto gO
gP:
	fK = -1
	goto gQ
gR:
	if z != 0 {
		goto ia
	}
ib:
	goto y
ia:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = 14
	goto ib
gT:
	aw = fM
ic:
	fN = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	l7 = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	l8 = base.I32_rem_u_s(l7, T)
	fO = ab + l8<<2
	l9 = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = l9
	*(*int32)(unsafe.Add(a, uint32(fO))) = aw
	if fN != 0 {
		aw = fN
		goto ic
	}
	goto gU
gV:
	ct = 0
	dc = 0
id:
	ma = *(*int32)(unsafe.Add(a, uint32(f)+64))
	mb = *(*int32)(unsafe.Add(a, uint32(ma+ct)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+48))
	cu = 0
	fQ = Fn27671(m, mc, cu, cu, l2)
	a = m.M
	if fQ == cu {
		goto f
	}
	md = *(*int32)(unsafe.Add(a, uint32(f)+92))
	me = Fn27586(m, md, fQ, dc, 8, z)
	a = m.M
	if me != 0 {
		goto aY
	}
	if r&4 == 0 {
		goto ie
	}
ig:
	if l2 != 0 {
		goto ih
	}
ii:
	goto f
aY:
	hj = dc + 1
	n1 = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if uint64(hj) < uint64(n1) {
		ct = ct + 16
		dc = hj
		goto id
	}
	goto gW
ie:
	mf = *(*int32)(unsafe.Add(a, uint32(z)))
	if mf == 10 {
		goto aY
	}
	goto ig
ih:
	n0 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = n0
	goto ii
fh:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mh == 1 {
		goto ij
	}
ik:
	Fn27978(m, i)
	a = m.M
	goto fi
ij:
	mi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn27978(m, mi)
	a = m.M
	goto ik
e1:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ml == 1 {
		goto il
	}
im:
	Fn27978(m, i)
	a = m.M
	goto e2
il:
	mm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn27978(m, mm)
	a = m.M
	goto im
ce:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if mn == 1 {
		goto in
	}
io:
	Fn27978(m, b)
	a = m.M
	goto cf
in:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, mo)
	a = m.M
	goto io
cg:
	n2 = *(*int64)(unsafe.Add(a, uint32(d+576)))
	*(*int64)(unsafe.Add(a, uint32(z))) = n2
	goto ch
bn:
	n3 = *(*int64)(unsafe.Add(a, uint32(fR)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = n3
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 35
	goto f
}
func Fn27977(m *base.Module, l0 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, _consts[82]))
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
	D = *(*int32)(unsafe.Add(a, _consts[83]))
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
	cv = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[84])))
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
	e5 = *(*int32)(unsafe.Add(a, _consts[85]))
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
	fS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[84])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[84])))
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
	bS = *(*int32)(unsafe.Add(a, _consts[86]))
	if bS == 0 {
		goto au
	}
	bW = bS
av:
	bX = 25712560
	*(*int32)(unsafe.Add(a, _consts[87])) = bX
	*(*int32)(unsafe.Add(a, _consts[88])) = bX
	*(*int32)(unsafe.Add(a, _consts[89])) = bW
	*(*int32)(unsafe.Add(a, _consts[90])) = -1
	aM = 43088
	*(*int32)(unsafe.Add(a, _consts[91])) = aM
	*(*int32)(unsafe.Add(a, _consts[92])) = aM
	*(*int32)(unsafe.Add(a, _consts[93])) = aM
	k = -256
aw:
	bY = k + 25712364
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94]))) = bY
	bZ = k + 25712356
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))) = bZ
	b0 = k + 25712372
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97]))) = bY
	b1 = k + 25712380
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98]))) = b1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = b0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100]))) = b1
	b2 = k + 32
	if b2 != 0 {
		k = b2
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 56
	eU = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[103])) = eU
	b3 = 25712568
	*(*int32)(unsafe.Add(a, _consts[82])) = b3
	*(*int32)(unsafe.Add(a, _consts[104])) = 43024
	*(*int32)(unsafe.Add(a, _consts[105])) = 43025
	A = b3
	goto K
au:
	bT = 65536
	*(*int32)(unsafe.Add(a, _consts[106])) = bT
	*(*int64)(unsafe.Add(a, _consts[107])) = -1
	*(*int32)(unsafe.Add(a, _consts[108])) = bT
	bU = (at+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[86])) = bU
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = bV
	*(*int32)(unsafe.Add(a, _consts[110])) = bV
	bW = bU
	goto av
l:
	if af == 0 {
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eO = eN << 2
	fY = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, _consts[111])) = bO
	*(*int32)(unsafe.Add(a, _consts[85])) = u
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
	fC = *(*int32)(unsafe.Add(a, _consts[82]))
	if fC == i {
		goto aI
	}
	fF = *(*int32)(unsafe.Add(a, _consts[111]))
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
	es = *(*int32)(unsafe.Add(a, _consts[83]))
	et = int32(1) << (uint(Z) % 32)
	if es&et == 0 {
		goto aP
	}
	if Z != 31 {
		goto aQ
	}
	eu = 0
aR:
	fQ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
	w = 0
	goto a
e:
	fg = 25712492
	fh = *(*int32)(unsafe.Add(a, _consts[93]))
	bl = fh + l
	*(*int32)(unsafe.Add(a, _consts[93])) = bl
	fi = *(*int32)(unsafe.Add(a, _consts[92]))
	if uint32(fi) < uint32(bl) {
		goto aU
	}
aV:
	c = *(*int32)(unsafe.Add(a, _consts[82]))
	if c != 0 {
		goto aW
	}
	dt = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(dt) <= uint32(f) {
		goto aX
	}
	du = 0
aY:
	if du == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[91])) = l
	*(*int32)(unsafe.Add(a, _consts[87])) = f
	*(*int32)(unsafe.Add(a, _consts[90])) = -1
	fj = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[89])) = fj
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
	n = -256
a1:
	dv = n + 25712364
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94]))) = dv
	dw = n + 25712356
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = dw
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95]))) = dw
	dx = n + 25712372
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97]))) = dv
	dy = n + 25712380
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))) = dy
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))) = dy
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
	fk = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[103])) = fk
	*(*int32)(unsafe.Add(a, _consts[104])) = dE
	*(*int32)(unsafe.Add(a, _consts[82])) = dB
	*(*int32)(unsafe.Add(a, uint32(dD+f)+4)) = dC
m:
	d4 = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(d4) <= uint32(d) {
		goto d
	}
	fA = 25712084
	bw = *(*int32)(unsafe.Add(a, _consts[82]))
	d5 = bw + d
	d6 = d4 - d
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = d6 | 1
	*(*int32)(unsafe.Add(a, _consts[104])) = d6
	*(*int32)(unsafe.Add(a, _consts[82])) = d5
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
	fe = 25712504
	ff = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = ff | 4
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
	ao = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(d) <= uint32(ao) {
		goto a6
	}
	bg = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(d) < uint32(bg) {
		goto a7
	}
	cV = d + 71
	e7 = *(*int32)(unsafe.Add(a, _consts[86]))
	if e7 != 0 {
		goto a8
	}
	bh = 65536
	*(*int32)(unsafe.Add(a, _consts[106])) = bh
	*(*int64)(unsafe.Add(a, _consts[107])) = -1
	*(*int32)(unsafe.Add(a, _consts[108])) = bh
	*(*int32)(unsafe.Add(a, _consts[86])) = (at+12)&-16 ^ 1431655768
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = cW
	*(*int32)(unsafe.Add(a, _consts[110])) = cW
	bi = bh
a9:
	cX = cV + bi
	cY = 0 - bi
	z = cX & cY
	if uint32(z) <= uint32(d) {
		goto ba
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[114]))
	if cZ == 0 {
		goto t
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[93]))
	c1 = c0 + z
	if base.B2i32(uint32(c0) < uint32(c1))&base.B2i32(uint32(c1) <= uint32(cZ)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
	w = 0
	goto a
L:
	P = *(*int32)(unsafe.Add(a, _consts[115]))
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
	B = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(o) <= uint32(B) {
		d = o
		goto c
	}
	if av != 0 {
		goto be
	}
	aT = *(*int32)(unsafe.Add(a, _consts[83]))
	if aT == 0 {
		d = o
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(aT)<<2)+uint32(_consts[84])))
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
	b7 = ac + 25712100
	aw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	aN = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if b7 == aN {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116]))) = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = b7
bn:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ac | 3
	b8 = ac + aw
	eV = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = eV | 1
	w = aw + 8
	goto a
bm:
	*(*int32)(unsafe.Add(a, _consts[115])) = P & base.I32_rotl(int32(-2), b6)
	goto bn
be:
	b9 = int32(2) << (uint(au) % 32)
	ca = base.I32_ctz(av << (uint(au) % 32) & int32(int64(b9)|int64(0-b9)))
	ad = ca << 3
	cb = ad + 25712100
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if cb == aO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116]))) = aO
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
	*(*int32)(unsafe.Add(a, _consts[111])) = cd
	*(*int32)(unsafe.Add(a, _consts[85])) = aQ
	w = ae + 8
	goto a
bo:
	cc = P & base.I32_rotl(int32(-2), ca)
	*(*int32)(unsafe.Add(a, _consts[115])) = cc
	aP = cc
	goto bp
bq:
	aR = B & -8
	ce = aR + 25712100
	ax = *(*int32)(unsafe.Add(a, _consts[111]))
	cf = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if aP&cf == 0 {
		goto bs
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[116])))
	aS = eW
bt:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[116]))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = aS
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[115])) = int32(int64(cf) | int64(aP))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cB)<<2)+uint32(_consts[84])))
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
	Q = *(*int32)(unsafe.Add(a, _consts[111]))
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
	*(*int32)(unsafe.Add(a, _consts[85])) = cR
	*(*int32)(unsafe.Add(a, _consts[111])) = cS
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
	*(*int32)(unsafe.Add(a, _consts[82])) = cT
	*(*int32)(unsafe.Add(a, _consts[104])) = cU
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d | 3
	w = A + 8
	goto a
a8:
	e8 = *(*int32)(unsafe.Add(a, _consts[106]))
	bi = e8
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
	w = 0
	goto a
t:
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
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
	c4 = *(*int32)(unsafe.Add(a, _consts[108]))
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
	c6 = *(*int32)(unsafe.Add(a, _consts[114]))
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
	df = *(*int32)(unsafe.Add(a, _consts[106]))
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
	R = 25712508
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
	c7 = *(*int32)(unsafe.Add(a, _consts[93]))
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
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
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
	goto C
a2:
	W = base.MemorySize(m) << 16
	goto s
r:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[112])) = 48
	W = -1
	goto s
aU:
	*(*int32)(unsafe.Add(a, _consts[92])) = bl
	goto aV
k:
	fp = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(f) < uint32(fp) {
		goto b0
	}
b1:
	I = 25712508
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
	aG = 25712508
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
	fm = 25712072
	fn = *(*int32)(unsafe.Add(a, _consts[104]))
	dH = fn + l
	dI = dH - dF
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = dI | 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dr + l
	fo = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[103])) = fo
	*(*int32)(unsafe.Add(a, _consts[104])) = dI
	*(*int32)(unsafe.Add(a, _consts[82])) = dG
	*(*int32)(unsafe.Add(a, uint32(c+dH)+4)) = 56
	goto m
aW:
	X = 25712508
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
	*(*int32)(unsafe.Add(a, _consts[88])) = f
	goto a0
b0:
	*(*int32)(unsafe.Add(a, _consts[88])) = f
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
	ft = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[103])) = ft
	*(*int32)(unsafe.Add(a, _consts[104])) = dQ
	*(*int32)(unsafe.Add(a, _consts[82])) = dN
	fu = 25712516
	f2 = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = f2
	fv = 25712508
	f3 = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[117])) = v + 8
	*(*int32)(unsafe.Add(a, _consts[91])) = l
	*(*int32)(unsafe.Add(a, _consts[87])) = f
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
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
	dY = *(*int32)(unsafe.Add(a, _consts[83]))
	dZ = int32(1) << (uint(Y) % 32)
	if dY&dZ == 0 {
		goto ch
	}
	if Y != 31 {
		goto ci
	}
	d0 = 0
cj:
	fy = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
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
	dT = bo + 25712100
	dU = *(*int32)(unsafe.Add(a, _consts[115]))
	dV = int32(1) << (uint(int32(uint32(y)>>3)) % 32)
	if dU&dV == 0 {
		goto cn
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[116])))
	bp = fx
co:
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[116]))) = c
	bs = bp
	bt = dT
	bu = 12
	bv = 8
	goto G
cn:
	*(*int32)(unsafe.Add(a, _consts[115])) = int32(int64(dU) | int64(dV))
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
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84]))) = c
	*(*int32)(unsafe.Add(a, _consts[83])) = int32(int64(dY) | int64(dZ))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bq + 25712364
	goto cm
ci:
	d0 = 25 - int32(uint32(Y)>>1)
	goto cj
aI:
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	fD = 25712072
	fE = *(*int32)(unsafe.Add(a, _consts[104]))
	d9 = fE + aI
	*(*int32)(unsafe.Add(a, _consts[104])) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9 | 1
	goto g
aJ:
	*(*int32)(unsafe.Add(a, _consts[111])) = b
	fG = 25712068
	fH = *(*int32)(unsafe.Add(a, _consts[85]))
	aJ = fH + aI
	*(*int32)(unsafe.Add(a, _consts[85])) = aJ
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
	fK = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[84])))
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
	fI = 25712060
	fJ = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = fJ & base.I32_rotl(int32(-2), int32(uint32(ap)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[84]))) = q
	if q != 0 {
		goto cx
	}
	fL = 25712064
	fM = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = fM & base.I32_rotl(int32(-2), ei)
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
	en = bC + 25712100
	eo = *(*int32)(unsafe.Add(a, _consts[115]))
	ep = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if eo&ep == 0 {
		goto cA
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[116])))
	bD = fP
cB:
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[116]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	goto g
cA:
	*(*int32)(unsafe.Add(a, _consts[115])) = int32(int64(ep) | int64(eo))
	bD = en
	goto cB
aN:
	eq = base.I32_clz(int32(uint32(r) >> 8))
	er = 1
	Z = int32(uint32(r)>>(uint(38-eq)%32))&er | eq<<(uint(er)%32) ^ 62
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[84]))) = b
	*(*int32)(unsafe.Add(a, _consts[83])) = int32(int64(es) | int64(et))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE + 25712364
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
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[84]))) = s
	if s != 0 {
		goto ai
	}
	eA = D & base.I32_rotl(int32(-2), ey)
	*(*int32)(unsafe.Add(a, _consts[83])) = eA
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
	eD = bI + 25712100
	eE = *(*int32)(unsafe.Add(a, _consts[115]))
	eF = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if eE&eF == 0 {
		goto cC
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[116])))
	bJ = fV
cD:
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[116]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ
	goto i
cC:
	*(*int32)(unsafe.Add(a, _consts[115])) = int32(int64(eF) | int64(eE))
	bJ = eD
	goto cD
an:
	eG = base.I32_clz(int32(uint32(j) >> 8))
	eH = 1
	ab = int32(uint32(j)>>(uint(38-eG)%32))&eH | eG<<(uint(eH)%32) ^ 62
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[84]))) = e
	*(*int32)(unsafe.Add(a, _consts[83])) = int32(int64(eI) | int64(aa))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bK + 25712364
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
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[84]))) = t
	if t != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = aT & base.I32_rotl(int32(-2), eN)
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
	eR = bP + 25712100
	aK = *(*int32)(unsafe.Add(a, _consts[111]))
	eS = int32(1) << (uint(int32(uint32(B)>>3)) % 32)
	if eS&P == 0 {
		goto cE
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[116])))
	bQ = f1
cF:
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[116]))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bQ
	goto aF
cE:
	*(*int32)(unsafe.Add(a, _consts[115])) = int32(int64(eS) | int64(P))
	bQ = eR
	goto cF
}
