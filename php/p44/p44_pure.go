//go:build !arm64 && !amd64

package p44

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p43"
	"math"
	"unsafe"
)

func Fn491(m *base.Module, l0 int32, l1 int32) {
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
	ck = Fn9547(m, U, 3)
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
	Fn9530(m, 5, 3, eH+16, 0, U)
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
	lV = Fn14297(m, S)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = Fn14297(m, R)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if H != 0 {
		goto av
	}
D:
	Fn15665(m, Q)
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
	Fn17095(m, G)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	o = D
	goto e
E:
	bu = 0
	b = Fn531(m, l0+96, bu, 9357320, bu, 4)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if b == 0 {
		goto aw
	}
	f = Fn521(m, aS, k, 3)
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
	Fn8929(m, bw, 2, 8763515, bw)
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
	Fn9530(m, bt, bs, cz, cz, br)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	o = d
	goto e
am:
	Fn9529(m, 5, 8)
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
	es = Fn28022(m, aM+16)
	a = m.M
	if b4 == es {
		b5 = b4
		b6 = aM
		goto ao
	}
	Fn9530(m, 9, 1, 0, 16, aL)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	o = d
	goto e
an:
	b2 = Fn9547(m, aL, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if b2 != 0 {
		aM = b2
		goto A
	}
	Fn9530(m, 9, 1, 0, 16, aL)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	o = d
	goto e
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ey = Fn28022(m, aO+16)
	a = m.M
	if b9 == ey {
		ca = b9
		cb = aO
		goto aq
	}
	Fn9530(m, 9, 2, 0, 16, aN)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	o = d
	goto e
ap:
	b7 = Fn9547(m, aN, 2)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if b7 != 0 {
		aO = b7
		goto B
	}
	Fn9530(m, 9, 2, 0, 16, aN)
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
	eM = Fn9553(m, bo, aJ+-4, cq)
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
	eQ = Fn9553(m, bp, aJ+-8, cr)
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
	eU = Fn28022(m, cw)
	a = m.M
	if cv != eU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	cx = 8
	cy = Fn524(m, cw, cv, cx)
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
	Fn9530(m, 9, 3, 0, 34, U)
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
	Fn9530(m, 9, 5, 0, 7, cn)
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
	ct = Fn9547(m, aT, 8)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if ct != 0 {
		bq = ct
		goto aG
	}
	Fn9530(m, 9, 8, 0, 17, aT)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	o = d
	goto e
aH:
	Fn9530(m, 9, 8, 0, 17, aT)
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
	Fn8929(m, cA, 2, 8408800, cA)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto H
ax:
	bv = 0
	Fn8929(m, bv, 2, 8898850, bv)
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
	E = Fn536(m, cB, b5, 1, 8623239)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if E == 0 {
		goto aO
	}
	cD = cb + 16
	N = Fn536(m, cD, ca, 2, 8425811)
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
	j = Fn14623(m, aU, aU)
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
	fa = Fn14652(m, j)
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
	cG = Fn16134(m, 787)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	bx = Fn14629(m, j)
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
	Fn15026(m)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	Fn15027(m, 8986514, av, 8419840)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	dD = 0
	Fn15028(m, 46, aD, dD, dD)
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
	Fn14619(m, dF)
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
	k7 = Fn14304(m, B, 1, dV, dV)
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
	ln = Fn14335(m, x, 9315432, l+32)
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
	Fn9443(m, C)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
q:
	if 0 <= d8 {
		goto N
	}
	eb = Fn15016(m)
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
	ef = Fn15016(m)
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
	Fn14619(m, w)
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
	Fn8929(m, cC, 2, 9288882, d)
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
	Fn8929(m, cE, 2, 9288852, aJ+-48)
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
	fi = Fn16903(m, f, b)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		goto a9
	}
	u = Fn14652(m, j)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if u == 0 {
		e = s
		goto b
	}
	c = Fn14198(m, 23346516)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if c == 0 {
		goto ba
	}
	cJ = -1
	fs = Fn16787(m, f, cJ, cJ)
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
	cM = Fn15082(m)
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
	fC = Fn14637(m, cP+4, f)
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
	fE = Fn15679(m, b, 9182750)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE != 0 {
		h = 23351296
		goto c
	}
	fG = Fn15679(m, b, 9176886)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG != 0 {
		h = 23351316
		goto c
	}
	fI = Fn15679(m, b, 9166652)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI != 0 {
		h = 23351336
		goto c
	}
	fK = Fn15679(m, b, 9160673)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK != 0 {
		h = 23351356
		goto c
	}
	fM = Fn15679(m, b, 9163849)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM != 0 {
		h = 23351376
		goto c
	}
	fO = Fn15679(m, b, 8772594)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO != 0 {
		h = 23351396
		goto c
	}
	fQ = Fn15679(m, b, 8557369)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ != 0 {
		h = 23351416
		goto c
	}
	fS = Fn15679(m, b, 8772860)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != 0 {
		h = 23351436
		goto c
	}
	fU = Fn15679(m, b, 8557588)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU != 0 {
		h = 23351456
		goto c
	}
	fW = Fn15679(m, b, 8772716)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW != 0 {
		h = 23351476
		goto c
	}
	fY = Fn15679(m, b, 8557476)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != 0 {
		h = 23351496
		goto c
	}
	f0 = Fn15679(m, b, 8772548)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		h = 23351516
		goto c
	}
	f2 = Fn15679(m, b, 8557323)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 != 0 {
		h = 23351536
		goto c
	}
	f4 = Fn15679(m, b, 8772814)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 != 0 {
		h = 23351556
		goto c
	}
	f6 = Fn15679(m, b, 8557542)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 != 0 {
		h = 23351576
		goto c
	}
	f8 = Fn15679(m, b, 8772670)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 != 0 {
		h = 23351596
		goto c
	}
	ga = Fn15679(m, b, 8557430)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		goto r
	}
	h = 23351616
c:
	gc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ge = Fn16136(m, gd)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bC = Fn15572(m, ge)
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
	g5 = Fn14243(m, g4, z)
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
	hd = Fn16143(m, g+48, 50, hc, 0)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = Fn15168(m, z, g+48)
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
	aX = Fn14198(m, 23330696)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if aX == 0 {
		goto S
	}
	hk = Fn14243(m, aX, z)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		goto S
	}
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hn = Fn16524(m, hm, aX)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if hn != 0 {
		goto R
	}
S:
	Fn14239(m, aX)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn15027(m, 8987065, 656, 8603875)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	c1 = 0
	Fn15028(m, 46, 524303, c1, c1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	e = c
b:
	Fn14193(m, e, 23346516)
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
	cH = Fn16151(m, cG)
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
	Fn14113(m, ff)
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
	kQ = Fn14632(m, F, bb)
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
	Fn15026(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn15027(m, 8987065, 588, 8603875)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cI = 0
	Fn15028(m, 46, 136, cI, cI)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bV = s
	goto T
ba:
	Fn15026(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn15027(m, 8987065, 596, 8603875)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bz = 0
	Fn15028(m, 46, 524301, bz, bz)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	e = bz
	goto b
bb:
	Fn17095(m, f)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	e = c
	goto b
bc:
	Fn15026(m)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	Fn15027(m, 8987065, 617, 8603875)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cN = 0
	Fn15028(m, 46, 524294, cN, cN)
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
	fA = Fn14638(m, cO+4, f)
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
	Fn15026(m)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn15027(m, 8987065, 513, 8886165)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = g2
	Fn15028(m, 46, 128, 8952705, g+16)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto W
X:
	gT = Fn16136(m, cS)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cT = Fn15572(m, gT)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if cT != 0 {
		bE = cT
		goto V
	}
	Fn15026(m)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	Fn15027(m, 8987065, 519, 8886165)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = gY
	Fn15028(m, 46, 128, 8952717, g+32)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto W
Y:
	gQ = Fn15681(m, b, g+48)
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
	gh = Fn15679(m, b, 9182750)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh != 0 {
		i = 23351296
		goto d
	}
	gj = Fn15679(m, b, 9176886)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj != 0 {
		i = 23351316
		goto d
	}
	gl = Fn15679(m, b, 9166652)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl != 0 {
		i = 23351336
		goto d
	}
	gn = Fn15679(m, b, 9160673)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn != 0 {
		i = 23351356
		goto d
	}
	gq = Fn15679(m, b, 9163849)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq != 0 {
		i = 23351376
		goto d
	}
	gs = Fn15679(m, b, 8772594)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs != 0 {
		i = 23351396
		goto d
	}
	gu = Fn15679(m, b, 8557369)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu != 0 {
		i = 23351416
		goto d
	}
	gw = Fn15679(m, b, 8772860)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw != 0 {
		i = 23351436
		goto d
	}
	gy = Fn15679(m, b, 8557588)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if gy != 0 {
		i = 23351456
		goto d
	}
	gA = Fn15679(m, b, 8772716)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA != 0 {
		i = 23351476
		goto d
	}
	gC = Fn15679(m, b, 8557476)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC != 0 {
		i = 23351496
		goto d
	}
	gE = Fn15679(m, b, 8772548)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE != 0 {
		i = 23351516
		goto d
	}
	gG = Fn15679(m, b, 8557323)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		i = 23351536
		goto d
	}
	gI = Fn15679(m, b, 8772814)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI != 0 {
		i = 23351556
		goto d
	}
	gK = Fn15679(m, b, 8557542)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		i = 23351576
		goto d
	}
	gM = Fn15679(m, b, 8772670)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 0 {
		i = 23351596
		goto d
	}
	gO = Fn15679(m, b, 8557430)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO == 0 {
		goto Y
	}
	i = 23351616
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
	ht = Fn14655(m, c, 0)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht != 0 {
		goto Z
	}
	Fn15026(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	Fn15027(m, 8987065, 661, 8603875)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = hx
	Fn15028(m, 46, 195, 8952705, g)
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
	aY = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	Fn15027(m, 8987065, 673, 8603875)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	c3 = 0
	Fn15028(m, 46, 524303, c3, c3)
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
	kj = Fn14632(m, j, f)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 0 {
		goto ab
	}
	Fn15026(m)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	Fn15027(m, 8987065, 733, 8603875)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	dq = 0
	Fn15028(m, 46, 524334, dq, dq)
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
	iL = Fn15168(m, z, 9203405)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		goto bE
	}
	bK = 524342
	X = Fn14198(m, 23373488)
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
	aZ = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	Fn15027(m, 8988309, a2, 8473922)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	c7 = 0
	Fn15028(m, 54, a3, c7, c7)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	Fn15038(m, X)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	Fn15036(m, a1)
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
	bL = Fn15037(m, ae, 0)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if bL <= 0 {
		a5 = y
		goto v
	}
	af = Fn15905(m, bL, 8987065, 302)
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
	i2 = Fn15037(m, ae, a4+12)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	ag = Fn14150(m)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if ag != 0 {
		goto bJ
	}
bK:
	Fn14151(m, ag)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	Fn15908(m, af, 8987065, 309)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	a5 = y
v:
	m.G0 = a4 + 16
	Fn15038(m, ae)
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
	jI = Fn16144(m, jH)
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
	Fn15026(m)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	Fn15027(m, 8987065, 169, 8445708)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	dp = 0
	Fn15028(m, 46, 131, dp, dp)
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
	kf = Fn14644(m, c, 50, 6, ke, -1)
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
	kh = Fn14656(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = 9574
	goto by
bE:
	c9 = 524342
	a6 = Fn14198(m, 23373560)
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
	bM = Fn15044(m, z, f)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if bM == 0 {
		goto bR
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a6)))
	jl = Fn16524(m, jk, bM)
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
	bQ = Fn15041(m, ah, 0)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if bQ <= 0 {
		a8 = y
		goto x
	}
	ai = Fn15905(m, bQ, 8987065, 327)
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
	jv = Fn15041(m, ah, a7+12)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	aj = Fn14150(m)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if aj != 0 {
		goto bU
	}
bV:
	Fn14151(m, aj)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	Fn15908(m, ai, 8987065, 334)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	a8 = y
x:
	m.G0 = a7 + 16
	Fn15042(m, ah)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	db = a8
	goto bL
af:
	Fn15026(m)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	Fn15027(m, 8987065, 685, 8603875)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	c8 = 0
	Fn15028(m, 46, 524334, c8, c8)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	e = c
	goto b
bW:
	Fn16527(m, bJ, 9575)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto af
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	p = g + 48
	hE = Fn16136(m, 427)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = Fn15569(m, hE)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if hG == 0 {
		goto ag
	}
	hI = Fn14658(m, p, 427, -1)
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
	c4 = Fn14188(m, bJ, W+12, 23330776)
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
	Fn16527(m, bJ, 9575)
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
	hK = Fn16136(m, 982)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = Fn15572(m, hK)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM == 0 {
		goto bZ
	}
	hO = Fn14658(m, p, 982, -1)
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
	hQ = Fn16136(m, 983)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = Fn15572(m, hQ)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS == 0 {
		goto b0
	}
	hU = Fn14658(m, p, 983, -1)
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
	hW = Fn16136(m, 809)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = Fn15572(m, hW)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY == 0 {
		goto b1
	}
	h0 = Fn14658(m, p, 809, -1)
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
	h2 = Fn16136(m, 813)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = Fn15569(m, h2)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if h4 == 0 {
		goto b2
	}
	h6 = Fn14658(m, p, 813, -1)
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
	h8 = Fn16136(m, 423)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ia = Fn15569(m, h8)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ia == 0 {
		goto b3
	}
	ic = Fn14658(m, p, 423, -1)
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
	ie = Fn16136(m, 419)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = Fn15569(m, ie)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == 0 {
		goto b4
	}
	ij = Fn14658(m, p, 419, -1)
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
	il = Fn16136(m, 44)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = Fn15569(m, il)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in == 0 {
		goto b5
	}
	ip = Fn14658(m, p, 44, -1)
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
	ir = Fn16136(m, 37)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = Fn15569(m, ir)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it == 0 {
		goto b6
	}
	iv = Fn14658(m, p, 37, 128)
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
	ix = Fn14659(m, p, 37, 64)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		bI = y
		goto ah
	}
	iz = Fn14659(m, p, 31, -1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz == 0 {
		bI = y
		goto ah
	}
	iB = Fn14659(m, p, 37, 40)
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
	iG = Fn14644(m, c, 167, 16, iF, c4)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn15908(m, iI, 8987065, 1552)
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
	a0 = Fn15043(m, f)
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
	iS = Fn16524(m, iR, a0)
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
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = 9786
	goto bH
b7:
	Fn15908(m, af, 8987065, 312)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = Fn14644(m, c, 223, 16, ag, -1)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	Fn14151(m, ag)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	a5 = ja
	goto v
bJ:
	i5 = Fn14148(m, ag, af, bL)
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
	Fn15026(m)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	Fn15027(m, 8988309, bP, 8473974)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	da = 0
	Fn15028(m, 54, bO, da, da)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	Fn15042(m, a6)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	Fn15040(m, bN)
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
	Fn15908(m, ai, 8987065, 337)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	jD = Fn14644(m, c, 1086, 16, aj, -1)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	Fn14151(m, aj)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	a8 = jD
	goto x
bU:
	jy = Fn14148(m, aj, ai, bQ)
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
	Fn15026(m)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	Fn15027(m, 8987065, 30, 8922858)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dd = 0
	Fn15028(m, 46, 108, dd, dd)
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
	jT = Fn16528(m, jS)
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
	jZ = Fn28009(m, jX, jY, bR)
	a = m.M
	dj = jZ
cc:
	dk = dj
cd:
	if dk != 0 {
		goto z
	}
	j0 = Fn16134(m, 51)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	dl = Fn14645(m, O, j0, 4)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if dl == 0 {
		goto ce
	}
	j6 = Fn14644(m, c, 51, 4, dl, -1)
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
	Fn15026(m)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	Fn15027(m, 8987065, 158, 8445708)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	dm = 0
	Fn15028(m, 46, 114, dm, dm)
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
	ky = Fn15176(m, z)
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
	kC = Fn15542(m, kx, bT, ky, dt, du, b, 0)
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
	kG = Fn16524(m, dx, c)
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
	bU = Fn15713(m, dr, kp, ds)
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
	ks = Fn15737(m, bU)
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
	kv = Fn15727(m, ku, z)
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
	Fn15026(m)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	Fn15027(m, 8987065, 763, 8603875)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	dy = 0
	Fn15028(m, 46, 524303, dy, dy)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	e = c
	goto b
cn:
	al = Fn16511(m)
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
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 9576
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
	kU = Fn14665(m, F, Y, n)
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
	Fn14625(m, F)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	goto cw
aT:
	dP = Fn15016(m)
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
	Fn8929(m, dU, 2, 9289616, dU)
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
	dT = Fn15016(m)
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
	dR = Fn9519(m, 1, 72)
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
	dW = Fn15016(m)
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
	d0 = Fn15016(m)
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
	dY = Fn9519(m, 1, 72)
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
	Fn8929(m, ej, 2, 8763490, ej)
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
	lK = Fn14665(m, w, B, lJ)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK == 1 {
		goto ak
	}
	Fn446(m)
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
	lD = Fn14665(m, w, B, lC)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD == 1 {
		goto al
	}
	Fn446(m)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto f
L:
	ly = *(*int32)(unsafe.Add(a, uint32(l)+60))
	lz = Fn14579(m, x, w, B, ly)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz != 0 {
		goto m
	}
	Fn446(m)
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
	d6 = Fn11650(m, P)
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
	ll = Fn14335(m, x, 9313836, l+48)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	d8 = ll
	goto a0
a1:
	Fn28045(m, C)
	a = m.M
	goto q
a2:
	ed = Fn9519(m, 1, 72)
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
	lG = Fn14576(m, x, w)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 1 {
		goto m
	}
	Fn446(m)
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
	lQ = Fn14577(m, x, w)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ != 0 {
		goto m
	}
	Fn446(m)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto f
cP:
	lN = Fn14578(m, x, w, B, ei)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if lN != 0 {
		goto m
	}
	Fn446(m)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto f
av:
	Fn16527(m, H, 219)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bI, b, bJ, bK, bL, bM, bN, bO, bP, U, V, X, bQ, bR, bS, c int32
	var bT, bU, e, bV, bW, bX, bY, bZ, Y, Z, aa, b0, f, b1, b2, b3 int32
	var b4, b5, ab, b6, g, b7, b8, b9, ca, cb, ac, ad, cc, h, cd, ce int32
	var cf, cg, ch, ae, ci, i, cj, ck, cl, cm, cn, af, co, j, cp, cq int32
	var cr, cs, ct, ag, ah, cu, k, cv, cw, cx, cy, cz, ai, cA, l, cB int32
	var cC, cD, cE, cF, aj, cG, n, cH, cI, cJ, cK, cL, ak, cM, o, cN int32
	var cO, cP, cQ, cR, al, cS, p, cT, cU, cV, cW, cX, am, cY, q, cZ int32
	var c0, c1, c2, c3, an, ao, c4, r, c5, c6, c7, c8, c9, ap, da, s int32
	var db, dc, dd, de, df, aq, dg, t, dh, di, dj, dk, dl, ar, dm, u int32
	var dn, do, dp, dq, dr, as, ds, v, dt, du, dv, dw, dx, at, dy, w int32
	var dz, dA, dB, dC, dD, au, dE, x, dF, dG, dH, dI, dJ, av, dK, y int32
	var dL, dM, dN, dO, dP, aw, dQ, z, dR, dS, dT, dU, dV, ax, dW, A int32
	var dX, dY, dZ, d0, d1, ay, az, d2, B, d3, d4, d5, d6, d7, aA, d8 int32
	var C, d9, ea, eb, ec, ed, aB, ee, D, ef, eg, eh, ei, ej, aC, ek int32
	var E, el, em, en, eo, ep, aD, eq, F, er, es, et, eu, ev, aE, ew int32
	var G, ex, ey, ez, eA, eB, aF, eC, H, eD, eE, eF, eG, eH, aG, eI int32
	var I, eJ, eK, eL, eM, eN, aH, eO, J, eP, eQ, eR, eS, eT, aI, eU int32
	var K, eV, eW, eX, eY, eZ, aJ, e0, L, e1, e2, e3, e4, e5, aK, e6 int32
	var N, e7, e8, e9, fa, fb, aL, fc, O, fd, fe, ff, fg, fh, aM, aN int32
	var fi, P, fj, fk, fl, fm, fn, aO, fo, Q, fp, fq, fr, fs, ft, aP int32
	var aQ, fu, aR, fv, fw, aS, fx, fy, fz, fA, aT, fB, fC, aU, fD, fE int32
	var fF, aV, fG, fH, fI, d, fJ, fK, R, fL, fM, fN, fO, fP, aW, aX int32
	var fQ, S, fR, fS, fT, fU, fV, aY, fW, T, fX, fY, fZ, f0, f1, aZ int32
	var a0, f2, f3, f4, W, f5, f6, a1, f7, f8, f9, ga, gb, gc, a2, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, a3, gn, gp, gq, gr, gs, gt int32
	var gu, gv int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bW, b2, b8, ce, ck, cq, cw, cC, cI, cO, cU, c0, c6, dc, di, do
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = du, dA, dG, dM, dS, dY, d4, ea, eg, em, es, ey, eE, eK, eQ, eW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e2, e8, fe, fk, fq, fy, fE, fM, fS, fY, f7, f9, gb, gd, gf, gh
	_, _, _, _, _, _ = gj, gl, gn, gq, gs, gu
	bI = m.G0
	b = bI - 1552
	m.G0 = b
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, b+1220, int32(0), int32(332))
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, 8648843, 16, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = bL
	bN = Fn9623(m, b+1220, bJ, 8192)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = bN
	bP = 25533244
	U = 23223184
	V = 104
	base.MemoryCopy(m, bP, U, V)
	base.MemoryCopy(m, int32(25533348), U, V)
	base.MemoryCopy(m, int32(25533452), U, V)
	*(*int32)(unsafe.Add(a, _consts[6])) = 72
	*(*int32)(unsafe.Add(a, _consts[7])) = 370
	*(*int32)(unsafe.Add(a, _consts[8])) = 371
	X = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = X
	base.MemoryFill(m, b+1220, X, int32(332))
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, 9187228, 7, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = 9893232
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = bR
	c = Fn9623(m, b+1220, 0, 536870912)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 0
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	e = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, 9087067, 2, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a4
	bW = Fn9648(m, c, e, b+1200, 1, 0, b+320)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bY&64 != 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto b
	}
	Fn28045(m, e)
	a = m.M
b:
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = Z
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = aa
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	f = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, 9009961, Z, aa)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a5
	b2 = Fn9648(m, c, f, b+1184, 1, 0, b+312)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b4&64 != 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto c
	}
	Fn28045(m, f)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 2
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	g = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, 9108426, 6, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	b8 = Fn9648(m, c, g, b+1168, 1, 0, b+304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ca&64 != 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = cb - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto d
	}
	Fn28045(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = 4
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = ad
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	h = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, 9015010, 12, ad)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = a7
	ce = Fn9648(m, c, h, b+1128, 1, 0, b+296)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cg&64 != 0 {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = ch - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto e
	}
	Fn28045(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 2
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	i = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, 9114255, 12, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a8
	ck = Fn9648(m, c, i, b+1104, 1, 0, b+288)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cm&64 != 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	af = cn - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto f
	}
	Fn28045(m, i)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 3
	co = *(*int32)(unsafe.Add(a, _consts[4]))
	j = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, 9014992, 17, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a9
	cq = Fn9648(m, c, j, b+1080, 1, 0, b+280)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cs&64 != 0 {
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = ct - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto g
	}
	Fn28045(m, j)
	a = m.M
g:
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = ah
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	k = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, 9114237, 17, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ba = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ba
	cw = Fn9648(m, c, k, b+1056, 1, 0, b+272)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cy&64 != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = cz - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto h
	}
	Fn28045(m, k)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = 5
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	l = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, 9061237, 19, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bb
	cC = Fn9648(m, c, l, b+1032, 1, 0, b+264)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cE&64 != 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = cF - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto i
	}
	Fn28045(m, l)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = 6
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	n = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, 9017654, 16, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bc
	cI = Fn9648(m, c, n, b+1008, 1, 0, b+256)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cK&64 != 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = cL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto j
	}
	Fn28045(m, n)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = 7
	cM = *(*int32)(unsafe.Add(a, _consts[4]))
	o = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, 9061257, 14, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bd
	cO = Fn9648(m, c, o, b+984, 1, 0, b+248)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if cQ&64 != 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	al = cR - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto k
	}
	Fn28045(m, o)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = 8
	cS = *(*int32)(unsafe.Add(a, _consts[4]))
	p = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, 9017671, 11, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	be = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = be
	cU = Fn9648(m, c, p, b+960, 1, 0, b+240)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cW&64 != 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	am = cX - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto l
	}
	Fn28045(m, p)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+936)) = 9
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	q = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, 9105740, 6, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bf
	c0 = Fn9648(m, c, q, b+936, 1, 0, b+232)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if c2&64 != 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	an = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto m
	}
	Fn28045(m, q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = 4
	ao = 10
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = ao
	c4 = *(*int32)(unsafe.Add(a, _consts[4]))
	r = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, 9014965, ao, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bg
	c6 = Fn9648(m, c, r, b+912, 1, 0, b+224)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if c8&64 != 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto n
	}
	Fn28045(m, r)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = 11
	da = *(*int32)(unsafe.Add(a, _consts[4]))
	s = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, 9114210, 10, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bh
	dc = Fn9648(m, c, s, b+888, 1, 0, b+216)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if de&64 != 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = df - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto o
	}
	Fn28045(m, s)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = 12
	dg = *(*int32)(unsafe.Add(a, _consts[4]))
	t = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, 9014976, 15, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	di = Fn9648(m, c, t, b+864, 1, 0, b+208)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if dk&64 != 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = dl - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto p
	}
	Fn28045(m, t)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = 13
	dm = *(*int32)(unsafe.Add(a, _consts[4]))
	u = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, 9114221, 15, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	do = Fn9648(m, c, u, b+840, 1, 0, b+200)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dq&64 != 0 {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	as = dr - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto q
	}
	Fn28045(m, u)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 14
	ds = *(*int32)(unsafe.Add(a, _consts[4]))
	v = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, 9061219, 17, 1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bk
	du = Fn9648(m, c, v, b+816, 1, 0, b+192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dw&64 != 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	at = dx - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto r
	}
	Fn28045(m, v)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = 15
	dy = *(*int32)(unsafe.Add(a, _consts[4]))
	w = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, 9017639, 14, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bl
	dA = Fn9648(m, c, w, b+792, 1, 0, b+184)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if dC&64 != 0 {
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)))
	au = dD - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto s
	}
	Fn28045(m, w)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = 16
	dE = *(*int32)(unsafe.Add(a, _consts[4]))
	x = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, 9061206, 12, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bm
	dG = Fn9648(m, c, x, b+768, 1, 0, b+176)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if dI&64 != 0 {
		goto t
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(x)))
	av = dJ - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto t
	}
	Fn28045(m, x)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 17
	dK = *(*int32)(unsafe.Add(a, _consts[4]))
	y = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, 9017629, 9, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bn
	dM = Fn9648(m, c, y, b+744, 1, 0, b+168)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if dO&64 != 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = dP - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto u
	}
	Fn28045(m, y)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 18
	dQ = *(*int32)(unsafe.Add(a, _consts[4]))
	z = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, 9022385, 6, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bo = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bo
	dS = Fn9648(m, c, z, b+720, 1, 0, b+160)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dU&64 != 0 {
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = dV - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto v
	}
	Fn28045(m, z)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 19
	dW = *(*int32)(unsafe.Add(a, _consts[4]))
	A = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, 9134677, 6, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bp
	dY = Fn9648(m, c, A, b+696, 1, 0, b+152)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if d0&64 != 0 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	ay = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto w
	}
	Fn28045(m, A)
	a = m.M
w:
	az = 4
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 20
	d2 = *(*int32)(unsafe.Add(a, _consts[4]))
	B = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, 9126655, az, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bq
	d4 = Fn9648(m, c, B, b+672, 1, 0, b+144)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if d6&64 != 0 {
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	aA = d7 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		goto x
	}
	Fn28045(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = 21
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	C = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, 9030557, 6, 1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	br = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = br
	ea = Fn9648(m, c, C, b+648, 1, 0, b+136)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ec&64 != 0 {
		goto y
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	aB = ed - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto y
	}
	Fn28045(m, C)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 22
	ee = *(*int32)(unsafe.Add(a, _consts[4]))
	D = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, 9071797, 11, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bs
	eg = Fn9648(m, c, D, b+624, 1, 0, b+128)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if ei&64 != 0 {
		goto z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(D)))
	aC = ej - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		goto z
	}
	Fn28045(m, D)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 23
	ek = *(*int32)(unsafe.Add(a, _consts[4]))
	E = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, 9106687, 6, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bt = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bt
	em = Fn9648(m, c, E, b+600, 1, 0, b+120)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if eo&64 != 0 {
		goto A
	}
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	aD = ep - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto A
	}
	Fn28045(m, E)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 24
	eq = *(*int32)(unsafe.Add(a, _consts[4]))
	F = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, 9094494, 6, 1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	es = Fn9648(m, c, F, b+576, 1, 0, b+112)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if eu&64 != 0 {
		goto B
	}
	ev = *(*int32)(unsafe.Add(a, uint32(F)))
	aE = ev - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aE
	if aE != 0 {
		goto B
	}
	Fn28045(m, F)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 25
	ew = *(*int32)(unsafe.Add(a, _consts[4]))
	G = m.T0[ew].(func(*base.Module, int32, int32, int32) int32)(m, 9094501, 6, 1)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bv
	ey = Fn9648(m, c, G, b+552, 1, 0, b+104)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if eA&64 != 0 {
		goto C
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	aF = eB - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto C
	}
	Fn28045(m, G)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 26
	eC = *(*int32)(unsafe.Add(a, _consts[4]))
	H = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, 9114198, 11, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bw
	eE = Fn9648(m, c, H, b+528, 1, 0, b+96)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if eG&64 != 0 {
		goto D
	}
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	aG = eH - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	if aG != 0 {
		goto D
	}
	Fn28045(m, H)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 27
	eI = *(*int32)(unsafe.Add(a, _consts[4]))
	I = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, 9015030, 7, 1)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	eK = Fn9648(m, c, I, b+504, 1, 0, b+88)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if eM&64 != 0 {
		goto E
	}
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	aH = eN - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	if aH != 0 {
		goto E
	}
	Fn28045(m, I)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 28
	eO = *(*int32)(unsafe.Add(a, _consts[4]))
	J = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, 9102208, 7, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	by = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = by
	eQ = Fn9648(m, c, J, b+480, 1, 0, b+80)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if eS&64 != 0 {
		goto F
	}
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	aI = eT - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aI
	if aI != 0 {
		goto F
	}
	Fn28045(m, J)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 29
	eU = *(*int32)(unsafe.Add(a, _consts[4]))
	K = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, 9114280, 13, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bz
	eW = Fn9648(m, c, K, b+456, 1, 0, b+72)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if eY&64 != 0 {
		goto G
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	aJ = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto G
	}
	Fn28045(m, K)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 30
	e0 = *(*int32)(unsafe.Add(a, _consts[4]))
	L = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, 9114268, 11, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bA
	e2 = Fn9648(m, c, L, b+432, 1, 0, b - -64)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if e4&64 != 0 {
		goto H
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	aK = e5 - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aK
	if aK != 0 {
		goto H
	}
	Fn28045(m, L)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 31
	e6 = *(*int32)(unsafe.Add(a, _consts[4]))
	N = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, 9071613, 8, 1)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bB
	e8 = Fn9648(m, c, N, b+408, 1, 0, b+56)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if fa&64 != 0 {
		goto I
	}
	fb = *(*int32)(unsafe.Add(a, uint32(N)))
	aL = fb - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aL
	if aL != 0 {
		goto I
	}
	Fn28045(m, N)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 32
	fc = *(*int32)(unsafe.Add(a, _consts[4]))
	O = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, 9024457, 9, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	bC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	fe = Fn9648(m, c, O, b+384, 1, 0, b+48)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if fg&64 != 0 {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	aM = fh - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aM
	if aM != 0 {
		goto J
	}
	Fn28045(m, O)
	a = m.M
J:
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	fi = *(*int32)(unsafe.Add(a, _consts[4]))
	P = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, 9009897, aN, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bD
	fk = Fn9648(m, c, P, b+360, 1, 0, b+40)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if fm&64 != 0 {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	aO = fn - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aO
	if aO != 0 {
		goto K
	}
	Fn28045(m, P)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 33
	fo = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, 9104155, 9, 1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	bE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bE
	fq = Fn9648(m, c, Q, b+336, 1, 0, b+32)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if fs&64 != 0 {
		goto L
	}
	ft = *(*int32)(unsafe.Add(a, uint32(Q)))
	aP = ft - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP
	if aP != 0 {
		goto L
	}
	Fn28045(m, Q)
	a = m.M
L:
	aQ = c + 44
	fu = Fn11258(m, aQ, 8487986, 11)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, _consts[10]))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+328))
	aS = 0
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fy = Fn9728(m, aR+32, fw, aS, base.B2i32(fx != 2), 3, aS)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = Fn11258(m, aQ, 8686069, 4)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, _consts[10]))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+328))
	aU = 0
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	fE = Fn9728(m, aT+32, fC, aU, base.B2i32(fD != 2), 3, aU)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 372
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25533244
	*(*int32)(unsafe.Add(a, _consts[12])) = 16
	*(*int32)(unsafe.Add(a, _consts[13])) = 373
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = aV
	base.MemoryFill(m, b+1220, aV, int32(332))
	fG = *(*int32)(unsafe.Add(a, _consts[4]))
	fH = m.T0[fG].(func(*base.Module, int32, int32, int32) int32)(m, 8471333, 11, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = 9894864
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = fH
	d = Fn9623(m, b+1220, 0, 536870912)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = 0
	fK = *(*int32)(unsafe.Add(a, _consts[4]))
	R = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, 9124781, 21, 1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bF
	fM = Fn9648(m, d, R, b+1200, 1, 0, b+24)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if fO&64 != 0 {
		goto M
	}
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = fP - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aW
	if aW != 0 {
		goto M
	}
	Fn28045(m, R)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = 4
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1184)) = aX
	fQ = *(*int32)(unsafe.Add(a, _consts[4]))
	S = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, 9074779, 20, aX)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	bG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bG
	fS = Fn9648(m, d, S, b+1184, 1, 0, b+16)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if fU&64 != 0 {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = fV - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aY
	if aY != 0 {
		goto N
	}
	Fn28045(m, S)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+1176)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+1168)) = 2
	fW = *(*int32)(unsafe.Add(a, _consts[4]))
	T = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, 9076302, 31, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bH
	fY = Fn9648(m, d, T, b+1168, 1, 0, b+8)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if f0&64 != 0 {
		goto O
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(T)))
	aZ = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ
	if aZ != 0 {
		goto O
	}
	Fn28045(m, T)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, _consts[15])) = d
	*(*int32)(unsafe.Add(a, _consts[16])) = 24
	*(*int32)(unsafe.Add(a, _consts[17])) = 374
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 375
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 25533348
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = a0
	base.MemoryFill(m, b+1220, a0, int32(332))
	f2 = *(*int32)(unsafe.Add(a, _consts[4]))
	f3 = m.T0[f2].(func(*base.Module, int32, int32, int32) int32)(m, 8472025, 13, 1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = 9895616
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+1224)) = f3
	W = Fn9623(m, b+1220, 0, 536870912)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = W
	*(*int32)(unsafe.Add(a, uint32(W)+252)) = 376
	*(*int32)(unsafe.Add(a, uint32(W)+240)) = 25533452
	Fn11412(m, 9896048, l1, l0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	a1 = 1
	f7 = Fn9955(m, 9127714, 13, a1, a1, l1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = Fn9955(m, 9077111, 11, 2, 1, l1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = Fn9955(m, 9091242, 12, 3, 1, l1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	a2 = 1
	gd = Fn9955(m, 9061362, 15, a2, a2, l1)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = Fn9955(m, 9031009, 13, 2, 1, l1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = Fn9955(m, 9019498, 12, 3, 1, l1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = Fn9955(m, 9131388, 12, 4, 1, l1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = Fn9955(m, 9082205, 12, 5, 1, l1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	a3 = 1
	gn = Fn9955(m, 9010627, 21, a3, a3, l1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = Fn9955(m, 9105634, 22, 2, 1, l1)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = Fn9955(m, 9106540, 19, 4, 1, l1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = Fn9955(m, 9128108, 21, 2048, 1, l1)
	a = m.M
	gv = m.ExcPending
	if gv == 0 {
		m.G0 = b + 1552
		return 0
	}
a:
	return 0
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn1691(m, 8894595, l0, 2, 8774726, 0)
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
	Fn1691(m, 8894595, l0, 2, 8480823, J)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		b = J
		goto c
	}
b:
	return 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[20])))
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
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	if X != 0 {
		b = d
		goto c
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = z + A
	B = w + 12
	Y = Fn1707(m, l0, B, l2, l3, l4, A, U)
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
	Fn1691(m, 8894595, l0, u, 9016232, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = d
	goto c
p:
	Fn1691(m, 8894595, l0, 2, 8933497, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	b = d
	goto c
q:
	Fn1691(m, 8894595, l0, 2, 8933660, 0)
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
	ae = Fn1706(m, l0, q, l2, l3, 4, K)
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
	Fn1691(m, L, l0, 2, 8480358, L)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
d:
	m.G0 = j + 16
	goto a
r:
	Fn1691(m, 8992878, l0, 2, 8532690, 0)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 8933721
	Fn1691(m, 0, l0, 2, 8580673, j)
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
	as = Fn9500(m, l, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = as
	Fn1705(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ox = int64(*(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[22]))))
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
	as = Fn1688(m, l6)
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
	ea = 8768318
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Fn1691(m, 8894595, l0, 2, 9245169, c+16)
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
	aq = Fn1688(m, l6)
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
	dQ = 8768318
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = dQ
	Fn1691(m, 8894595, l0, 2, 9104984, c+256)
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
	ar = Fn1688(m, l6)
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
	dY = 8768318
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dY
	Fn1691(m, 8894595, l0, 2, 8456094, c)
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
	Fn9443(m, g)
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
	aC = Fn1688(m, l6)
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
	ot = Fn9116(m, c+304, 64, 9016087, c - -64)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	id = c + 304
bg:
	Fn1694(m, l0, l4, id, d, f, bs, b, e)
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
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 8933772
	er = 0
	Fn1691(m, er, l0, 2, 8580673, c+224)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	h = er
	goto c
bs:
	jv = *(*int32)(unsafe.Add(a, uint32(l0)))
	jw = Fn9253(m, jv, ed, 0)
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
	au = Fn1688(m, l6)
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
	eq = 8768318
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eq
	Fn1691(m, 8894595, l0, 2, 8391535, c+48)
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
	i9 = Fn9253(m, ec, bE, bD)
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
	ef = Fn9240(m, je, at+bC, e-at)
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
	jh = Fn9253(m, jg, ed, 0)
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
	bB = Fn9504(m, e, 1, eb)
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
	Fn1691(m, 0, l0, 2, 9013824, c+240)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	h = bD
	goto c
bJ:
	Fn9443(m, Y)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto bK
bt:
	Fn9443(m, g)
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
	Fn9443(m, Y)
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
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[23]))))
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
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[23]))))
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
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[23]))))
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
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[23]))))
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
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[23]))))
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
	Fn1691(m, 8894595, l0, 2, 8599705, ds)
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
	Fn1691(m, h4, l0, 8, 9122922, h4)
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
	nO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	nP = Fn28015(m, nO, hy)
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
	nM = Fn9500(m, b, e)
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
	nJ = Fn9500(m, b, e)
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
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[23]))))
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
	oM = Fn27904(m, float32(2.524355e-29))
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
	oI = Fn27904(m, float32(2.524355e-29))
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
	fK = Fn9495(m, lD, lE+1, 12, 0)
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
	lI = Fn11533(m, lH)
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
	lM = Fn11533(m, lL)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = Fn11537(m, az, fM, b, e, lI, lM)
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
	fJ = Fn28008(m, ay, 0, ba)
	a = m.M
	if fJ != 0 {
		goto fc
	}
	cv = ba
fd:
	if cv != 0 {
		goto fe
	}
	lA = Fn9500(m, 9357320, 1)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	cw = lA
ff:
	*(*int32)(unsafe.Add(a, uint32(aw))) = cw
	lC = Fn28022(m, cw)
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
	fi = Fn28008(m, b, 0, e)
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
	kY = Fn9500(m, b, e)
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
	kR = Fn9499(m, b)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = kR
	fm = Fn9500(m, av+b+1, av^-1+e)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fm
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fm
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kU
	kV = Fn11852(m, l0+132, 0, 8579423, c+80)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto b
fn:
	Fn9443(m, fj)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto fo
fp:
	Fn9443(m, fk)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	goto fq
fr:
	Fn9443(m, fl)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto fs
fk:
	Fn9443(m, fn)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto fl
e4:
	Fn9443(m, fo)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto e5
e6:
	Fn9443(m, fp)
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
	lu = Fn9499(m, fF)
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
	k3 = Fn9499(m, b)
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
	a6 = 9114919
R:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fu = Fn11533(m, la)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	fv = Fn11533(m, a6)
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
	ld = Fn11537(m, aw, ae+12, ax, x, fu, fv)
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
	a6 = 9119080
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
	cr = Fn9493(m, x, fx, fx)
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
	fF = 9124927
	goto fv
fA:
	li = Fn9499(m, b)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = li
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	fy = Fn11533(m, lk)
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
	fC = Fn11533(m, ln)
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
	lp = Fn11537(m, aw, ae+12, fA, af, fy, fC)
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
	cs = Fn9493(m, af, fE, fE)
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
	ly = Fn9500(m, ay, cv)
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
	cx = Fn9493(m, e, fO, fO)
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
	lT = Fn1700(m, 33437, l6)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = lT
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 33437
	Fn1691(m, 8894595, l0, 2, 8391535, c+96)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	h = 0
	goto c
fH:
	Fn9443(m, g)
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
	me = Fn1700(m, d, l6)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = me
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	Fn1691(m, 8894595, l0, 2, 8391535, c+112)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	h = 0
	goto c
fP:
	Fn9443(m, g)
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
	oR = *(*float64)(unsafe.Add(a, _consts[25]))
	oS = *(*float64)(unsafe.Add(a, _consts[26]))
	ik = base.F64_mul(oS, base.F64_promote_f32(W))
	il = *(*float64)(unsafe.Add(a, _consts[27]))
	im = base.F64_add(ik, il)
	bp = base.F64_sub(ik, base.F64_sub(im, il))
	oT = *(*float64)(unsafe.Add(a, _consts[28]))
	oU = *(*float64)(unsafe.Add(a, _consts[29]))
	ig = base.I64_reinterpret_f64(im)
	oC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(ig)&31<<3)+uint32(_consts[30])))
	ii = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(oR, bp), oT), base.F64_mul(bp, bp)), base.F64_add(base.F64_mul(oU, bp), float64(1))), base.F64_reinterpret_i64(ig<<47+oC)))
	goto aA
eK:
	bn = base.F32_add(W, W)
	goto Q
eL:
	oH = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	bn = oH
	goto Q
el:
	if g != 0 {
		goto fX
	}
fY:
	ms = Fn1700(m, 37377, l6)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ms
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 37377
	Fn1691(m, 8894595, l0, 2, 8391535, c+128)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	h = 0
	goto c
fX:
	Fn9443(m, g)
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
	oW = *(*float64)(unsafe.Add(a, _consts[25]))
	oX = *(*float64)(unsafe.Add(a, _consts[26]))
	in = base.F64_mul(oX, base.F64_promote_f32(X))
	io = *(*float64)(unsafe.Add(a, _consts[27]))
	ip = base.F64_add(in, io)
	bq = base.F64_sub(in, base.F64_sub(ip, io))
	oY = *(*float64)(unsafe.Add(a, _consts[28]))
	oZ = *(*float64)(unsafe.Add(a, _consts[29]))
	ih = base.I64_reinterpret_f64(ip)
	oD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(ih)&31<<3)+uint32(_consts[30])))
	ij = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(oW, bq), oY), base.F64_mul(bq, bq)), base.F64_add(base.F64_mul(oZ, bq), float64(1))), base.F64_reinterpret_i64(ih<<47+oD)))
	goto ay
ew:
	bo = base.F32_add(X, X)
	goto P
ex:
	oL = Fn27904(m, float32(1.5845633e+29))
	a = m.M
	bo = oL
	goto P
d8:
	if g != 0 {
		goto f5
	}
f6:
	mG = Fn1700(m, 40962, l6)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = mG
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 40962
	Fn1691(m, 8894595, l0, 2, 8391535, c+144)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	h = 0
	goto c
f5:
	Fn9443(m, g)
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
	mZ = Fn1700(m, 41486, l6)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = mZ
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 41486
	Fn1691(m, 8894595, l0, 2, 8391535, c+160)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	h = 0
	goto c
ge:
	Fn9443(m, g)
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
	nd = Fn1700(m, 37382, l6)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = nd
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 37382
	Fn1691(m, 8894595, l0, 2, 8391535, c+176)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	h = 0
	goto c
gm:
	Fn9443(m, g)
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
	nr = Fn1700(m, 41488, l6)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = nr
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 41488
	Fn1691(m, 8894595, l0, 2, 8391535, c+192)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	h = 0
	goto c
gv:
	Fn9443(m, g)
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
	Fn9443(m, hv)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto du
dq:
	Fn9443(m, hw)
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
	aj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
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
	n1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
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
	n4 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	di = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	if e < di {
		goto U
	}
	hz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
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
	Fn1691(m, 8894595, l0, 2, 9016107, bf+-32)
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
	Fn1691(m, hP, l0, 8, 9223061, hP)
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
	Fn1691(m, 8894595, l0, 2, 9016148, r)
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
	Fn1691(m, 8894595, l0, 2, 9016198, bf+-48)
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
	Fn1691(m, 8894595, l0, 2, 8933497, hY)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	z = hY
	goto p
gS:
	h0 = 0
	Fn1691(m, 8894595, l0, 2, 8933660, h0)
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
	n5 = Fn1707(m, l0, h2, hU, l3, 13, h1, n1)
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
	oa = Fn1700(m, d, l6)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = oa
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = d
	Fn1691(m, 8894595, l0, 2, 8391535, c+208)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	h = 0
	goto c
gZ:
	Fn9443(m, g)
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
	oi = Fn1706(m, l0, dr, l2, l3, h5, d)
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
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn25667(m, b+168, cD+112)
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
	g = Fn9467(m)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	Fn11260(m, g, 32, 1876, 0)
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
	jV = Fn25669(m, q)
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
	cb = Fn12170(m, es, 23897672, 23893276, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 24309316
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 23897620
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
	f5 = Fn9493(m, ct+1, 2, 0)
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
	Fn2382(m, l0, f7, 8471982)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
D:
	nL = Fn26714(m, b+168)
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
	Fn28045(m, cx)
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
	oy = Fn2370(m, cz, ox, cA)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn9443(m, oA)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, _consts[36])) = oC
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
	Fn11320(m, aD)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	Fn9443(m, aD)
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
	aa = Fn9467(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn11260(m, aa, a3, 1876, 0)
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
	gL = Fn9462(m)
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
	gN = Fn11310(m, aa, a5, b+496)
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
	gJ = Fn9441(m, 4)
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
	Fn2382(m, l0, 3, 8919464)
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
	Fn2382(m, l0, 65804, 8463964)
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
	Fn2382(m, l0, 3, 8618326)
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
	gY = Fn26703(m, b+496, 0, Q+12, bc)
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
	cY = Fn11258(m, g, cW, cX<<1)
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
	g8 = Fn9462(m)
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
	ha = Fn11300(m, g, c0, c1<<1, b+432)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ha)))
	c2 = hc
bu:
	hd = Fn26714(m, b+496)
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
	g6 = Fn9441(m, 4)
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
	hq = Fn9462(m)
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
	hs = Fn11310(m, g, R, b+496)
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
	ho = Fn9441(m, 4)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	bg = ho
	goto bE
h:
	jP = Fn26714(m, b+496)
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
	jM = Fn26714(m, v)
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
	Fn2382(m, l0, 9, 8450791)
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
	hB = Fn26703(m, b+496, 0, S+12, bo)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = hC
	m.G0 = S + 16
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 20834334
	u = b + 432
	hD = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(u))) = 24309316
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
	hO = Fn28009(m, dm, dl, br<<1)
	a = m.M
	dn = base.B2i32(base.B2i32(hO == 0) != 0)
b2:
	hP = Fn26714(m, u)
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
	hW = Fn26703(m, b+432, 0, T+12, bz)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = hX
	m.G0 = T + 16
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 20834348
	bB = b + 432
	i = b + 364
	hY = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(hY)
	*(*int32)(unsafe.Add(a, uint32(i))) = 24309316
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
	h7 = Fn26726(m, bB, dA, bD)
	a = m.M
	aw = base.B2i32(h7 != 0)
m:
	h8 = Fn26714(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 20834364
	dB = 1
	bF = b + 432
	j = b + 364
	ib = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ib)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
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
	il = Fn26726(m, bF, dH, bH)
	a = m.M
	ax = base.B2i32(il != 0)
n:
	im = Fn26714(m, j)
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
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 20834382
	bJ = b + 432
	r = b + 364
	ip = 8
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(ip)
	*(*int32)(unsafe.Add(a, uint32(r))) = 24309316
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
	ix = Fn26726(m, bJ, dM, bL)
	a = m.M
o:
	iy = Fn26714(m, r)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iA
	bN = dB
S:
	iB = Fn26714(m, b+432)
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
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 20834398
	v = b + 432
	iG = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(iG)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24309316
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
	iR = Fn28009(m, dT, dS, bP<<1)
	a = m.M
	if iR == 0 {
		goto L
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 20834408
	bR = b + 496
	k = b + 364
	iS = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(iS)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24309316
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
	i1 = Fn26726(m, bR, dZ, bT)
	a = m.M
	ay = base.B2i32(i1 != 0)
q:
	i2 = Fn26714(m, k)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i4
	i5 = Fn26714(m, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 20834418
	d0 = 1
	bV = b + 496
	l = b + 432
	i8 = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(i8)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24309316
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
	jh = Fn26726(m, bV, d6, bX)
	a = m.M
	az = base.B2i32(jh != 0)
r:
	if az&1 == 0 {
		goto da
	}
	el = d0
db:
	jI = Fn26714(m, l)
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
	iD = Fn26714(m, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 20834436
	bZ = b + 496
	n = b + 364
	ji = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ji)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24309316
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
	jr = Fn26726(m, bZ, ec, b1)
	a = m.M
	aA = base.B2i32(jr != 0)
s:
	if aA&1 == 0 {
		goto dq
	}
	ek = d0
dr:
	jF = Fn26714(m, n)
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
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 20834452
	b3 = b + 496
	o = b + 272
	js = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(js)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24309316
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
	jB = Fn26726(m, b3, ei, b5)
	a = m.M
	aB = base.B2i32(jB != 0)
t:
	jC = Fn26714(m, o)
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
	Fn2382(m, l0, 7, 8509156)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto an
ap:
	cc = 0
	et = Fn2564(m, cc, cc, l0, 1)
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
	Fn2553(m)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	Fn2552(m)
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
	kl = Fn12180(m, aI*96)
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
	kn = Fn23241(m, ch)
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
	Fn28045(m, ci)
	a = m.M
	goto e
dF:
	kg = *(*int32)(unsafe.Add(a, uint32(h)))
	ex = 96
	ey = kg + H*ex
	ez = ey + (c-H)*ex
	cf = ey
dN:
	kh = Fn23241(m, cf)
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
	kp = Fn23246(m, aJ+eH, ah+aJ)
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
	Fn2553(m)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn2552(m)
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
	cl = Fn12180(m, aN<<6)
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
	*(*int32)(unsafe.Add(a, uint32(aO))) = 24309316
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
	Fn28045(m, cn)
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
	*(*int32)(unsafe.Add(a, uint32(aM))) = 24309316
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
	*(*int32)(unsafe.Add(a, uint32(J))) = 24309316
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
	lX = Fn2395(m, D, fK, lW, d)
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
	fN = Fn11258(m, s, cr, fM<<1)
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
	Fn2382(m, l0, 1, 8811123)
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
	fU = Fn11655(m, e)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	t = fU
	cs = fU
ew:
	X = Fn25472(m, 64)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m6 = 2
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(m6)
	*(*int32)(unsafe.Add(a, uint32(X))) = 24309316
	fV = cs + 16
	m7 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	m8 = Fn2395(m, X, fV, m7, d)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	na = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < na {
		goto ex
	}
	Fn23244(m, f)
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
	Fn9443(m, t)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto b
ey:
	Fn23257(m, f, oJ)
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
	W = Fn2396(m, D, b+496)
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
	mT = Fn11852(m, b+168, 0, 8839958, b+fR)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2382(m, l0, 1, mV)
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
	Fn9443(m, W)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
ac:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9443(m, m0)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto b
eq:
	oJ = Fn2446(m, e, l0)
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
	V = Fn2396(m, D, b+496)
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
	mD = Fn11852(m, b+168, 0, 8821165, b+48)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2382(m, l0, mF, mG)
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
	Fn9443(m, V)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
ad:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9443(m, mL)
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
	mx = Fn11642(m, e, 0)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	Fn23256(m, f, base.I64_extend_i32_s(mx))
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
	mp = Fn11642(m, e, 0)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	Fn23255(m, f, mp)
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
	oI = Fn11654(m, e)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	Fn23254(m, f, oI)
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
	lG = Fn9114(m, fz, 16, 8433263, b - -64)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	fA = Fn26705(m, b+168, fz, lG)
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
	lK = Fn26753(m, D, fA, fB, fD)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = Fn26714(m, fA)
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
	Fn2382(m, l0, 1, 8407781)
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
	l3 = Fn11852(m, b+168, 0, 9266274, b+80)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2382(m, l0, l5, l6)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9443(m, l8)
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
	Fn23254(m, f, oH)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto b
eF:
	mn = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn23255(m, f, mn)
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
	Fn23255(m, f, base.I32_trunc_sat_f64_s(cB))
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	goto b
eQ:
	Fn2382(m, l0, 1, 8463866)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	Fn23255(m, f, 0)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto b
eD:
	oF = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	Fn23256(m, f, oF)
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
	Fn23256(m, f, base.I64_trunc_sat_f64_s(gv))
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto b
eR:
	Fn2382(m, l0, 1, 8463792)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	Fn23256(m, f, 0)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto b
eA:
	Fn23256(m, f, 1)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto b
ez:
	Fn23256(m, f, 0)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto b
eB:
	oG = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	Fn23256(m, f, oG)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto b
eC:
	oK = *(*float64)(unsafe.Add(a, uint32(e)))
	Fn23254(m, f, oK)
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
	nb = Fn11852(m, b+168, 0, 9266348, b+32)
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
	Fn9443(m, t)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
x:
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2382(m, l0, ng, nh)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9443(m, nj)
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
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 24309368
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 8
	Fn23537(m, cD, aW, aW, f2, f1, c, E, aW, d)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	goto aG
aH:
	Fn2382(m, l0, f3, 8924741)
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
	Fn26969(m, Y, cv, al)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(f6)))
	aZ = nH
y:
	nI = Fn26973(m, aZ, aX, al, d)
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
	Fn28045(m, cy)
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
	Fn9443(m, cz)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	goto e9
aT:
	Fn2384(m, l0, 9165533)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto E
}
func Fn4423(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11412(m, 22761200, l1, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[37]))
	ci = *(*int32)(unsafe.Add(a, _consts[10]))
	L = *(*int32)(unsafe.Add(a, uint32(ci)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1000
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, 9009534, 29, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn9649(m, K, ck, b+512, 2049, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[10]))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+336))
	N = 2
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	O = 0
	d = Fn9728(m, cm+20, cp, N, base.B2i32(cq != N), O, O)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[10]))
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
	cv = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, 8943081, 46, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[10]))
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
	S = *(*int32)(unsafe.Add(a, _consts[37]))
	cA = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, uint32(cA)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1001
	cB = *(*int32)(unsafe.Add(a, _consts[4]))
	cC = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, 9113697, 23, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn9649(m, S, cC, b+512, 2049, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[10]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+336))
	U = 2
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	V = 0
	e = Fn9728(m, cE+20, cH, U, base.B2i32(cI != U), V, V)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[10]))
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
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	X = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, 8943836, 40, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, uint32(cS)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1002
	cT = *(*int32)(unsafe.Add(a, _consts[4]))
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, 9121138, 23, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn9649(m, Z, cU, b+512, 2049, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[10]))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+336))
	ab = 2
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ac = 0
	f = Fn9728(m, cW+20, cZ, ab, base.B2i32(c0 != ab), ac, ac)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	c5 = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, 8943918, 40, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[37]))
	da = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = *(*int32)(unsafe.Add(a, uint32(da)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1003
	db = *(*int32)(unsafe.Add(a, _consts[4]))
	dc = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, 9040391, 19, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9649(m, ag, dc, b+512, 2049, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, _consts[10]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+336))
	ai = 2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aj = 0
	g = Fn9728(m, de+20, dh, ai, base.B2i32(di != ai), aj, aj)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, _consts[10]))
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
	dn = *(*int32)(unsafe.Add(a, _consts[4]))
	al = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, 8943468, 36, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, _consts[10]))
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
	an = *(*int32)(unsafe.Add(a, _consts[37]))
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = *(*int32)(unsafe.Add(a, uint32(ds)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 20
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, 9009470, 23, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn9649(m, an, du, b+512, 2049, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, _consts[10]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+336))
	ap = 2
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	aq = 0
	h = Fn9728(m, dw+20, dz, ap, base.B2i32(dA != ap), aq, aq)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[10]))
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
	dF = *(*int32)(unsafe.Add(a, _consts[4]))
	as = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, 8943040, 40, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, _consts[10]))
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
	au = *(*int32)(unsafe.Add(a, _consts[37]))
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	av = *(*int32)(unsafe.Add(a, uint32(dK)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1004
	dL = *(*int32)(unsafe.Add(a, _consts[4]))
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, 9038360, 21, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn9649(m, au, dM, b+512, 2049, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[10]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+336))
	aw = 2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ax = 0
	i = Fn9728(m, dO+20, dR, aw, base.B2i32(dS != aw), ax, ax)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, _consts[10]))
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
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	az = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, 8943384, 38, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[37]))
	d2 = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = *(*int32)(unsafe.Add(a, uint32(d2)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1005
	d3 = *(*int32)(unsafe.Add(a, _consts[4]))
	d4 = m.T0[d3].(func(*base.Module, int32, int32, int32) int32)(m, 9118215, 23, 1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = Fn9649(m, aB, d4, b+512, 2049, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[10]))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+336))
	aD = 2
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aE = 0
	j = Fn9728(m, d6+20, d9, aD, base.B2i32(ea != aD), aE, aE)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ef = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, 8943877, 40, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[37]))
	ek = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = *(*int32)(unsafe.Add(a, uint32(ek)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1006
	el = *(*int32)(unsafe.Add(a, _consts[4]))
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, 9011042, 18, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn9649(m, aI, em, b+512, 2049, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, _consts[10]))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+336))
	aK = 2
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aL = 0
	k = Fn9728(m, eo+20, er, aK, base.B2i32(es != aK), aL, aL)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ex = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, 8943166, 35, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[37]))
	eC = *(*int32)(unsafe.Add(a, _consts[10]))
	aQ = *(*int32)(unsafe.Add(a, uint32(eC)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1007
	eD = *(*int32)(unsafe.Add(a, _consts[4]))
	eE = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, 9022697, 19, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = Fn9649(m, aP, eE, b+512, 2049, 0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, _consts[10]))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+336))
	aR = 2
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aS = 0
	l = Fn9728(m, eG+20, eJ, aR, base.B2i32(eK != aR), aS, aS)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[10]))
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
	eP = *(*int32)(unsafe.Add(a, _consts[4]))
	aU = m.T0[eP].(func(*base.Module, int32, int32, int32) int32)(m, 8943299, 36, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[37]))
	eU = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = *(*int32)(unsafe.Add(a, uint32(eU)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1008
	eV = *(*int32)(unsafe.Add(a, _consts[4]))
	eW = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, 9137415, 17, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = Fn9649(m, aW, eW, b+512, 2049, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[10]))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+336))
	aY = 2
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aZ = 0
	n = Fn9728(m, eY+20, e1, aY, base.B2i32(e2 != aY), aZ, aZ)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	e7 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, 8943997, 34, 1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[37]))
	fc = *(*int32)(unsafe.Add(a, _consts[10]))
	a4 = *(*int32)(unsafe.Add(a, uint32(fc)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1009
	fd = *(*int32)(unsafe.Add(a, _consts[4]))
	fe = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, 9092061, 21, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = Fn9649(m, a3, fe, b+512, 2049, 0)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, _consts[10]))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+336))
	a5 = 2
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a6 = 0
	o = Fn9728(m, fg+20, fj, a5, base.B2i32(fk != a5), a6, a6)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, _consts[10]))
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
	fp = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, 8943722, 38, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ba = *(*int32)(unsafe.Add(a, _consts[37]))
	fu = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = *(*int32)(unsafe.Add(a, uint32(fu)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1010
	fv = *(*int32)(unsafe.Add(a, _consts[4]))
	fw = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, 9061167, 21, 1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = Fn9649(m, ba, fw, b+512, 2049, 0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[10]))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+336))
	bc = 2
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bd = 0
	p = Fn9728(m, fy+20, fB, bc, base.B2i32(fC != bc), bd, bd)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, _consts[10]))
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
	fH = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = m.T0[fH].(func(*base.Module, int32, int32, int32) int32)(m, 8943683, 38, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[37]))
	fM = *(*int32)(unsafe.Add(a, _consts[10]))
	bi = *(*int32)(unsafe.Add(a, uint32(fM)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1011
	fN = *(*int32)(unsafe.Add(a, _consts[4]))
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, 9011157, 28, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = Fn9649(m, bh, fO, b+512, 2049, 0)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, _consts[10]))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+336))
	bj = 2
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bk = 0
	q = Fn9728(m, fQ+20, fT, bj, base.B2i32(fU != bj), bk, bk)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, _consts[10]))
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
	fZ = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, 8943202, 45, 1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	f4 = *(*int32)(unsafe.Add(a, _consts[10]))
	bp = *(*int32)(unsafe.Add(a, uint32(f4)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1012
	f5 = *(*int32)(unsafe.Add(a, _consts[4]))
	f6 = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, 9039369, 27, 1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = Fn9649(m, bo, f6, b+512, 2049, 0)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, _consts[10]))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+336))
	bq = 2
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	br = 0
	r = Fn9728(m, f8+20, gb, bq, base.B2i32(gc != bq), br, br)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, _consts[10]))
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
	gh = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = m.T0[gh].(func(*base.Module, int32, int32, int32) int32)(m, 8943423, 44, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bv = *(*int32)(unsafe.Add(a, _consts[37]))
	gm = *(*int32)(unsafe.Add(a, _consts[10]))
	bw = *(*int32)(unsafe.Add(a, uint32(gm)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1013
	gn = *(*int32)(unsafe.Add(a, _consts[4]))
	gp = m.T0[gn].(func(*base.Module, int32, int32, int32) int32)(m, 9022663, 33, 1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = Fn9649(m, bv, gp, b+512, 2049, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, _consts[10]))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+336))
	bx = 2
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	by = 0
	s = Fn9728(m, gr+20, gu, bx, base.B2i32(gv != bx), by, by)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, _consts[10]))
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
	gA = *(*int32)(unsafe.Add(a, _consts[4]))
	bA = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, 8943248, 50, 1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bC = *(*int32)(unsafe.Add(a, _consts[37]))
	gF = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = *(*int32)(unsafe.Add(a, uint32(gF)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 1014
	gG = *(*int32)(unsafe.Add(a, _consts[4]))
	gH = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, 9009130, 33, 1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = Fn9649(m, bC, gH, b+512, 2049, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, _consts[10]))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+336))
	bE = 2
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bF = 0
	t = Fn9728(m, gJ+20, gM, bE, base.B2i32(gN != bE), bF, bF)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, _consts[10]))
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
	gS = *(*int32)(unsafe.Add(a, _consts[4]))
	bH = m.T0[gS].(func(*base.Module, int32, int32, int32) int32)(m, 8942989, 50, 1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn8832(m, 22761184)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, b+512, int32(0), int32(332))
	gZ = *(*int32)(unsafe.Add(a, _consts[4]))
	g0 = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, 8704426, 9, 1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 22761280
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g0
	c = Fn9623(m, b+512, gY, 536879104)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 1000
	g3 = *(*int32)(unsafe.Add(a, _consts[4]))
	u = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, 9009540, 23, 1)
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
	g5 = Fn9648(m, c, u, b+496, 1, bJ, b+120)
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
	Fn28045(m, u)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 1001
	g9 = *(*int32)(unsafe.Add(a, _consts[4]))
	v = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, 9113703, 17, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	b1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b1
	hb = Fn9648(m, c, v, b+472, 1, 0, b+112)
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
	Fn28045(m, v)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 1002
	hf = *(*int32)(unsafe.Add(a, _consts[4]))
	w = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, 9121144, 17, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	b2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b2
	hh = Fn9648(m, c, w, b+448, 1, 0, b+104)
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
	Fn28045(m, w)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 1003
	hl = *(*int32)(unsafe.Add(a, _consts[4]))
	x = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, 9040397, 13, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	b3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	hn = Fn9648(m, c, x, b+424, 1, 0, b+96)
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
	Fn28045(m, x)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 20
	hr = *(*int32)(unsafe.Add(a, _consts[4]))
	y = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, 9009476, 17, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	b4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b4
	ht = Fn9648(m, c, y, b+400, 1, 0, b+88)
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
	Fn28045(m, y)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 1004
	hx = *(*int32)(unsafe.Add(a, _consts[4]))
	z = m.T0[hx].(func(*base.Module, int32, int32, int32) int32)(m, 9038366, 15, 1)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	b5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b5
	hz = Fn9648(m, c, z, b+376, 1, 0, b+80)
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
	Fn28045(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 1005
	hD = *(*int32)(unsafe.Add(a, _consts[4]))
	A = m.T0[hD].(func(*base.Module, int32, int32, int32) int32)(m, 9118221, 17, 1)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	b6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	hF = Fn9648(m, c, A, b+352, 1, 0, b+72)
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
	Fn28045(m, A)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 1006
	hJ = *(*int32)(unsafe.Add(a, _consts[4]))
	B = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, 9011048, 12, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	b7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b7
	hL = Fn9648(m, c, B, b+328, 1, 0, b - -64)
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
	Fn28045(m, B)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 1007
	hP = *(*int32)(unsafe.Add(a, _consts[4]))
	C = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, 9022703, 13, 1)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	b8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	hR = Fn9648(m, c, C, b+304, 1, 0, b+56)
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
	Fn28045(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1008
	hV = *(*int32)(unsafe.Add(a, _consts[4]))
	D = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, 9137421, 11, 1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	b9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	hX = Fn9648(m, c, D, b+280, 1, 0, b+48)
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
	Fn28045(m, D)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1009
	h1 = *(*int32)(unsafe.Add(a, _consts[4]))
	E = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, 9092067, 15, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	ca = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ca
	h3 = Fn9648(m, c, E, b+256, 1, 0, b+40)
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
	Fn28045(m, E)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1010
	h7 = *(*int32)(unsafe.Add(a, _consts[4]))
	F = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, 9061173, 15, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	cb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	h9 = Fn9648(m, c, F, b+232, 1, 0, b+32)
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
	Fn28045(m, F)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 1011
	id = *(*int32)(unsafe.Add(a, _consts[4]))
	G = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, 9011163, 22, 1)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	cc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	ig = Fn9648(m, c, G, b+208, 1, 0, b+24)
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
	Fn28045(m, G)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1012
	ik = *(*int32)(unsafe.Add(a, _consts[4]))
	H = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, 9039375, 21, 1)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	im = Fn9648(m, c, H, b+184, 1, 0, b+16)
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
	Fn28045(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1013
	iq = *(*int32)(unsafe.Add(a, _consts[4]))
	I = m.T0[iq].(func(*base.Module, int32, int32, int32) int32)(m, 9022669, 27, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	ce = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	is = Fn9648(m, c, I, b+160, 1, 0, b+8)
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
	Fn28045(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1014
	iw = *(*int32)(unsafe.Add(a, _consts[4]))
	J = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, 9009328, 27, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	cf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cf
	iy = Fn9648(m, c, J, b+136, 1, 0, b)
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
	Fn28045(m, J)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 3242
	*(*int32)(unsafe.Add(a, _consts[38])) = c
	iC = Fn4326(m, 22761360)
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
	iE = *(*int32)(unsafe.Add(a, _consts[38]))
	iF = Fn4328(m, 22761360, iE)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	b0 = iF
	goto aE
}
func Fn8934(m *base.Module) {
	a := m.M
	var b, q, h, C, D, i, r, j, s, E, t, k, c, l, f, F int32
	var n, u, G, v, w, x, y, d, H, o, z, p, A, g, I, J int32
	var K, L, N, B, O int32
	var e int64
	b = *(*int32)(unsafe.Add(a, _consts[39]))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = b + 16
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, b+256, h, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
d:
	r = i << 2
	j = *(*int32)(unsafe.Add(a, uint32(b+20+r)))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	k = j
	l = s
	t = k
	c = l
e:
	f = t + E - 4
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	n = q ^ F ^ f
	u = 8
	if int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(u)%32))^base.I32_rotr(n, u) != c {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	v = 8
	*(*int32)(unsafe.Add(a, uint32(f))) = G ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(c, v)) ^ f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		k = c
		l = w
		t = k
		c = l
		goto e
	}
b:
	x = i + 1
	if x != 30 {
		i = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if y != 0 {
		goto g
	}
c:
	B = 0
	Fn7456(m, 1, B, B)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return
	}
a:
	return
f:
	Fn9440(m, 8904480)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9440(m, 8904480)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9440(m, 8904480)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = y
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = q ^ H
	z = d + 12
	p = o ^ z
	A = 8
	g = int32(uint32((p^base.I32_rotr(p, int32(16)))&-16711936)>>(uint(A)%32)) ^ base.I32_rotr(p, A)
	if g&2097151 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I != g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J ^ o
	if o != z {
		d = g
		goto j
	}
	goto c
	goto c
}
func Fn12334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dz = Fn12398(m, l0)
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
	Fn12396(m, l0, 39, bi)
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
	dI = Fn12398(m, l0)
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
	gc = *(*int32)(unsafe.Add(a, _consts[42]))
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
	cA = Fn12335(m, l0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if cA == 0 {
		goto B
	}
	s = Fn12333(m, l0, cA, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 9341786
	an = 0
	Fn12393(m, l0, 1, 114, 3, an, an, an, an, 8580673, b)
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
	Fn12396(m, l0, dt, 8751466)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
q:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h9 = *(*int32)(unsafe.Add(a, _consts[43]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9324833
	ag = 0
	Fn12393(m, l0, 1, 40, 3, ag, ag, ag, ag, 8580673, L+-32)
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
	hX = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn12391(m, l0)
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
	Fn12396(m, l0, dc, 8751466)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
H:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hA = *(*int32)(unsafe.Add(a, _consts[43]))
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
	au = Fn12330(m, l0, l, 9320242)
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
	dV = *(*int32)(unsafe.Add(a, _consts[42]))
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
	d6 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(bx)+2)) = uint8(d9)
	ea = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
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
	eQ = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn12396(m, l0, 38, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9320242
	ah = 0
	Fn12393(m, l0, 1, 9, 3, ah, ah, ah, ah, 8580673, L+-48)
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
	es = *(*int32)(unsafe.Add(a, _consts[42]))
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
	eD = *(*int32)(unsafe.Add(a, _consts[42]))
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
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2)) = uint8(eG)
	eH = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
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
	e0 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	fb = *(*int32)(unsafe.Add(a, _consts[42]))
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
	fo = *(*int32)(unsafe.Add(a, _consts[42]))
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
	h = Fn12317(m, l0)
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
	fz = *(*int32)(unsafe.Add(a, _consts[42]))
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
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(ck)+4)) = uint8(fC)
	fD = *(*int32)(unsafe.Add(a, _consts[47]))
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
	fX = *(*int32)(unsafe.Add(a, _consts[42]))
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
	fM = *(*int32)(unsafe.Add(a, _consts[42]))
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
	gr = *(*int32)(unsafe.Add(a, _consts[42]))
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
	gu = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(cG)+4)) = uint8(gu)
	gv = *(*int32)(unsafe.Add(a, _consts[47]))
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
	gC = *(*int32)(unsafe.Add(a, _consts[42]))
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
	gJ = Fn12323(m, l0, L+-20, gH, s, base.B2i32(Q != 0), L+-24, gI, 1)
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
	Fn12336(m, l0, s, gM)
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
	g3 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	c0 = Fn28022(m, a5)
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
	hp = *(*int32)(unsafe.Add(a, _consts[42]))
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
	hd = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn12396(m, l0, dj, 8751466)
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
	Fn12391(m, l0)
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
	hH = *(*int32)(unsafe.Add(a, _consts[42]))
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
	hN = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn12391(m, l0)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn13571(m *base.Module, l0 int32) int32 {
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
	dX = Fn13512(m, 2097152)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		bx = J
		goto t
	}
	dZ = Fn13463(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ < 0 {
		goto J
	}
	b = Fn15906(m, 1032, 8988676, 4234)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if b == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	bA = Fn16108(m)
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
	w = Fn15799(m, 9088, 9089)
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
	bB = Fn16920(m)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	if bB == 0 {
		goto P
	}
	x = Fn15906(m, 12, 8984672, 102)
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
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[49])))
	if bD == 0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)))
	eh = Fn16136(m, bD)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bE = Fn13607(m, eg, eh, ej)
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
	em = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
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
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	eo = Fn15030(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)))
	er = Fn16136(m, en)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+672))
	aF = Fn15101(m, eq, er, et)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn15031(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF
	if aF == 0 {
		goto W
	}
	bG = Fn15178(m, aF)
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
	eA = Fn15030(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bI = Fn15734(m, eC, 9134417, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if bI == 0 {
		goto Z
	}
	Fn15733(m, bI)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
aa:
	eH = *(*int32)(unsafe.Add(a, uint32(b)))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bJ = Fn15492(m, eH, 9093927, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if bJ == 0 {
		goto ab
	}
	Fn15491(m, bJ)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
ac:
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bK = Fn15492(m, eM, 9093233, eN)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if bK == 0 {
		goto ad
	}
	Fn15491(m, bK)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
ae:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+672))
	bL = Fn15734(m, eR, 9134415, eS)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if bL == 0 {
		goto af
	}
	Fn15733(m, bL)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
ag:
	eW = Fn15031(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+684)) = iv
	iw = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = iw
	ix = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = ix
	eY = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = eY
	iy = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = iy
	iz = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = iz
	iA = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = iA
	iB = *(*int64)(unsafe.Add(a, _consts[59]))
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
	e3 = Fn16056(m, e2, 9137, b)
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
	e8 = Fn16056(m, e7, 9139, b)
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
	Fn15908(m, fb, 8989007, 705)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+992))
	bQ = Fn15811(m, fd, 8, 8989007, 706)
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
	fi = Fn16145(m, aJ)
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
	ag = Fn15661(m)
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
	q = Fn15811(m, N, 60, 8989007, 2329)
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
	y = Fn15811(m, N, 2, 8989007, 2333)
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
	fs = Fn15030(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	h = B
ao:
	o = h + q
	fu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = fu
	iC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(o))) = iI
	fv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	if fv == 0 {
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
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
	fP = Fn15031(m)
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
	aO = aN<<(uint(b4)%32) + 23323632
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
	Fn15908(m, S, 8989007, 2429)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	Fn15908(m, 0, 8989007, 2430)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn15665(m, ag)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if R == 0 {
		goto au
	}
	f6 = Fn13499(m, b, 9169529)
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
	r = Fn15906(m, 96, 8976676, 71)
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
	aT = Fn15811(m, aS, 20, 8976676, 76)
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
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = 9059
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
	ge = Fn13503(m, b, gc, ch, b+12, 9081904, gd)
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
	ck = Fn17007(m)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ck
	if ck == 0 {
		goto aD
	}
	gi = Fn15030(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cl = 0
	gk = Fn15101(m, cl, 9176621, cl)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gk
	cm = 0
	gm = Fn15101(m, cm, 9203405, cm)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gm
	gp = Fn15031(m)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	ak = Fn16511(m)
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
	al = Fn16511(m)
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
	gt = Fn15876(m, 1, b, b+152)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto aK
	}
	cn = Fn15906(m, 64, 8988676, 4366)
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
	gA = Fn16360(m, co, b+344, 16, co)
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
	gD = Fn16356(m, cp, gC, 32, cp)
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
	gG = Fn16356(m, cq, gF+cr, cr, cq)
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
	gI = Fn16356(m, cs, b+452, 32, cs)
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
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 8472331
	gO = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = Fn15829(m, gO, 23)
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
	gV = Fn28015(m, gU, 8472331)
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
	c = Fn15906(m, 60, 8985327, 1059)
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
	Fn15908(m, g6, 8985327, 1109)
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
	cJ = Fn15832(m, cI)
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
	if hd == 9032 {
		goto a6
	}
	a4 = a3 | 8
a7:
	he = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	if he == 9032 {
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
	hf = Fn15827(m, cI)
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
	bi = 23320352
bj:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[69]))))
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
	de = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	if de == 0 {
		goto D
	}
	hA = Fn28015(m, de, au)
	a = m.M
	if hA == 0 {
		dl = bi
		goto E
	}
D:
	if W&2 == 0 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	if df == 0 {
		goto f
	}
	av = df
	bk = au
bq:
	hB = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bl = Fn15868(m, hB)
	a = m.M
	hC = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	dg = Fn15868(m, hC)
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
	Fn15026(m)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	Fn15027(m, 8985327, 999, 8886152)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if ao != 0 {
		goto bw
	}
	dw = 9155988
bx:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = au
	Fn15028(m, 20, 384, 8560426, p+16)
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
	ib = Fn15827(m, ay)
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
	Fn15026(m)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	Fn15027(m, 8988676, d, 8419192)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	dR = 0
	Fn15028(m, 20, f, dR, dR)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	dS = e
aL:
	Fn13530(m, dS)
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
	Fn15026(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn15027(m, 8988676, 4221, 8419192)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bz = 0
	Fn15028(m, 20, 196, bz, bz)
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
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 9093
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 9092
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 9090
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 9091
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
	ab = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn15027(m, 8984672, 116, 8419231)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bC = 0
	Fn15028(m, 50, 524303, bC, bC)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn15908(m, eb, 8984672, 134)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Fn16527(m, ed, 9619)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn15908(m, x, 8984672, 136)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto R
bP:
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 9618
	goto bQ
T:
	d = 4289
	e = b
	f = 524338
	goto b
W:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	ey = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[72])))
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
	e5 = Fn13565(m, b, 92, 0, 9192284)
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
	fy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	fz = Fn15662(m, ag, fy)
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
	bY = Fn15713(m, fB, ag, fC)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if bY == 0 {
		goto bS
	}
bT:
	Fn15712(m, bY)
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
	fK = Fn16145(m, aM)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+1884))) = aK + 9
	*(*int32)(unsafe.Add(a, uint32(k+1880))) = fK
	fM = Fn16145(m, aM)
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
	fI = Fn16145(m, b1)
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
	Fn15908(m, r, 8976676, 78)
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
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 9094
	goto aF
aG:
	d = 4352
	e = b
	f = K
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = 9094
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
	gy = Fn13496(m)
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
	Fn15026(m)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	Fn15027(m, 8985364, 49, 8766400)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	cu = 0
	Fn15028(m, 20, 786690, cu, cu)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto cj
aU:
	gQ = Fn15826(m)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = Fn15829(m, gQ, 23)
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
	Fn15908(m, g3, 8985327, 1108)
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
	cH = Fn15906(m, g9<<2+36, 8985327, 1201)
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
	Fn15026(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn15027(m, 8985327, 974, 8886152)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	a9 = 0
	Fn15028(m, 20, 385, a9, a9)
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
	Fn15026(m)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	Fn15027(m, 8985327, 1007, 8886152)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p))) = hR
	Fn15028(m, 20, 386, 8560565, p)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	l = dx
	goto d
bh:
	ho = Fn28022(m, s)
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
	hr = Fn15868(m, hq)
	a = m.M
	hs = int32(*(*int8)(unsafe.Add(a, uint32(ap+as))))
	ht = Fn15868(m, hs)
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
	dl = H + 23320352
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
	bm = I - 23320352
	if 481 <= uint32(bm) {
		goto cw
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if X == 0 {
		goto cx
	}
	by = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[74])))
	Y = 1
	dm = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[75])))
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
	Fn15026(m)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	Fn15027(m, 8985327, 961, 8646367)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	bn = 0
	Fn15028(m, 20, 786691, bn, bn)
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
	h0 = Fn13644(m, dG, bt, 1)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	dH = h0
	goto bD
bE:
	h2 = Fn13641(m, dI, bt, 1)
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
	Fn16527(m, ax, 9043)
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
	Fn16527(m, h6, 9043)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+1996)) = ax
	goto l
cI:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)+180))
	Fn16527(m, h8, 9043)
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
	Fn15908(m, ij, 8985327, 1109)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	il = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn15908(m, il, 8985327, 1118)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(n)+56))
	Fn16527(m, in, 9043)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	Fn15908(m, n, 8985327, 1120)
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
	Fn15908(m, ig, 8985327, 1108)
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
func Fn21939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn21625(m, em+40)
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
	j9 = Fn21383(m, j8, e, d+424, d+320)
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
	eh = 9357320
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = eh
	Fn21517(m, e, 8654928, d+32)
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
	Fn21514(m, t, bh, 0)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	am = bg
	goto o
K:
	bg = 15
	bh = 9222424
	goto x
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + 320
	Fn21514(m, l1, 8901433, c+128)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	H = 27
	goto e
L:
	d0 = Fn21940(m, u, C, t, 8, p+419)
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
	jC = Fn21348(m, bc, p+320, p+424)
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
		bh = 9223315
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
	bb = Fn21367(m, ju, G, X, B+320)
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
	if iR != 25521112 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	iT = Fn21757(m, iS, iQ)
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
	ba = Fn22051(m, l1, iZ, i0, 1, 0)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if ba == 0 {
		goto aU
	}
	Fn22072(m, ba, c+320, 46)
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
	Fn21519(m, l1, l0, 9240420, c+112)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
y:
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+420)) = uint8(dU)
	aj = 30
	jf = Fn21344(m, n, c+420, dU, c+424)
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
	ji = Fn21344(m, n, i7+dV, dV, c+424)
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
	jn = Fn21344(m, n, c+420, 2, c+424)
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
	iu = Fn28022(m, dG)
	a = m.M
	dH = 3
	b5 = 5
	dI = dG
	b6 = iu
a1:
	*(*uint8)(unsafe.Add(a, uint32(c)+428)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(c)+427)) = uint8(dH)
	iv = Fn21344(m, n, c+424, b5, c+420)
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
	iy = Fn21344(m, n, dI, dJ, c+420)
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
	iD = Fn21344(m, n, c+424, 2, c+420)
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
	Fn21519(m, l1, l0, 9240508, c+144)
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
	bz = Fn21940(m, b, l0, l1, 2, c+419)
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
	hR = Fn21348(m, n, c+320, c+424)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if hR != 0 {
		goto a6
	}
a7:
	Fn21514(m, l1, 9222455, 0)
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
	aG = Fn21367(m, hH, l1, n, c+320)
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
	c6 = 8590163
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c6
	Fn21514(m, l1, 8570206, c+176)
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
	ho = Fn21344(m, n, c+424, 2, c+320)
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
	hw = Fn21344(m, n, c+424, 1, c+320)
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
	cu = Fn28022(m, fl)
	a = m.M
	if 255 < uint32(cu) {
		goto br
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cv = Fn28022(m, fm)
	a = m.M
	if uint32(cv) <= 255 {
		ar = cu
		as = cv
		goto ab
	}
	cw = 8734575
	cx = 10
bs:
	Fn21514(m, l1, cw, 0)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	D = cx
	goto f
k:
	Fn21514(m, l1, U, 0)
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
	U = 9218830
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
	Fn21514(m, l1, 9224196, 0)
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
	bl = Fn21940(m, b, l0, l1, 2, c+419)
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
	cp = 9222360
	e7 = Fn21348(m, n, c+320, c+424)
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
	Fn21349(m, n, 2)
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
	U = 9223636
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
	aA = Fn21367(m, eY, l1, n, c+320)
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
	Fn21519(m, l1, l0, 8431071, c+224)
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
	eI = Fn28022(m, eH)
	a = m.M
	if uint32(eI) < 256 {
		goto ae
	}
	Fn21514(m, l1, 9216754, 0)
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
	Fn21517(m, l1, 8433205, c+208)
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
	eR = Fn21344(m, n, c+320, cl, c+424)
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
	Fn21625(m, an)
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
	cn = 8590163
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cn
	Fn21514(m, l1, 8570206, c+192)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(aA<<2)+uint32(_consts[76])))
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
	U = 9223008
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
	U = 9224828
	goto k
by:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto bz
bx:
	N = cs
	U = 9224781
	goto k
bt:
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	goto bu
br:
	cw = 8734534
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
	bx = Fn21940(m, b, l0, l1, 8, c+320)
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
	gH = Fn21348(m, cY, j+140, j+136)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH != 0 {
		goto bZ
	}
b0:
	Fn21514(m, l1, 9222396, 0)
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
	aF = Fn21367(m, gx, l1, y, c+320)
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
	if f4 != 25521112 {
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	f6 = Fn21757(m, f5, f3)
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
	bu = Fn22051(m, l1, gc, gd, 1, 0)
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
	Fn21514(m, l1, 8901471, c+272)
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
	cH = 9357320
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = cH
	Fn21519(m, l1, l0, 8431042, c+304)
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
	fF = Fn21344(m, y, c+320, 4, c+424)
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
	cH = 9005980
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
	fM = Fn28022(m, fL)
	a = m.M
	bp = fM + 1
	if 256 <= uint32(bp) {
		goto cs
	}
	fP = Fn21344(m, y, c+320, 4, c+424)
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
	Fn21514(m, l1, 8823349, 0)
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
	bq = Fn21941(m, b, l1)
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
	fX = Fn21344(m, y, fW, bp, c+424)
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
	Fn21514(m, l1, 8431142, c+256)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto cc
cb:
	Fn22072(m, bu, c+320, 64)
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
	Fn21519(m, l1, l0, 9240463, c+288)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
E:
	cT = 30
	gl = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	cU = 4
	gm = Fn21344(m, y, gl+cU, cU, c+424)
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
	bv = Fn21941(m, b, l1)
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
	cX = 8590163
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = cX
	Fn21514(m, l1, 8570206, c+240)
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
	gz = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[76])))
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
	Fn21514(m, l1, 9219080, j)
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
	Fn21514(m, l1, 9226308, 0)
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
	Fn21514(m, l1, 9218420, j+112)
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
	Fn21514(m, l1, 9217695, j+80)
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
	Fn21514(m, l1, 9224686, j+48)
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
	c1 = 9357320
cT:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c1
	Fn21519(m, l1, l0, 9224255, j+32)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
n:
	Fn21349(m, cY, 8)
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
	c1 = 9005980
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
	ht = Fn21344(m, n, hs, ar, c+320)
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
	hB = Fn21344(m, n, hA, as, c+320)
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
	hJ = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[76])))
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
	Fn21349(m, n, 2)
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
	Fn21514(m, l1, 9226469, c+160)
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
	h3 = Fn21344(m, n, c+424, 3, c+420)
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
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[77]))))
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
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[77]))))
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
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[77]))))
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
	id = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[77]))))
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
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[77]))))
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
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[77]))))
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
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[77]))))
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
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[77]))))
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
	Fn21514(m, l1, 8431142, c+80)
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
	Fn21514(m, l1, 9217902, c+96)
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
	dZ = 8590163
dp:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = dZ
	Fn21514(m, G, 8570206, B - -64)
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
	jw = *(*int32)(unsafe.Add(a, uint32(bb<<2)+uint32(_consts[76])))
	dZ = jw
	goto dp
aH:
	bg = 2
	bh = 9225981
	goto x
aI:
	jG = *(*int32)(unsafe.Add(a, uint32(u)+36))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = jH
	Fn21514(m, t, 9243868, p+48)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if 9 <= uint32(be) {
		am = 25
		goto o
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[78])))
	am = jJ
	goto o
M:
	d2 = Fn21940(m, u, C, t, bf, p+419)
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
	jO = Fn21348(m, bc, p+320, p+424)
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
		bh = 9222424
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
	Fn21519(m, t, C, 9224281, 0)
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
	ef = 9357320
dv:
	*(*int32)(unsafe.Add(a, uint32(d))) = ef
	Fn21517(m, e, 9230410, d)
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
	ef = 9294735
	goto dv
ax:
	kj = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if kj <= 0 {
		goto g
	}
	goto ay
az:
	eh = 9294735
	goto aA
}
func Fn22486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, hB, f, hC, ae, hD, e, hE, af, hF, hG, hH, hI, hJ, ag, hK int32
	var hL, hM, hN, hO, hP, ba, bb, bc, hQ, hR, c, bd, be, q, r, hS int32
	var ah, ai, hT, hU, hV, aj, hW, hX, bf, bg, s, ak, t, al, am, bh int32
	var bi, an, u, bj, bk, hY, hZ, ao, bl, bm, bn, h0, bo, h1, bp, bq int32
	var h2, h3, ap, br, bs, h4, h5, bt, h6, bu, v, bv, aq, w, bw, bx int32
	var h7, h8, by, bz, bA, h9, ia, ib, bB, bC, ic, id, bD, bE, bF, ie int32
	var ig, bG, bH, bI, ih, ii, ij, bJ, bK, ik, il, bL, bM, bN, im, bO int32
	var bP, bQ, x, in, io, bR, bS, ar, bT, bU, y, bV, bW, ip, iq, bX int32
	var bY, bZ, ir, is, it, b0, b1, iu, iv, b2, b3, b4, iw, ix, b5, b6 int32
	var b7, iy, iz, iA, b8, b9, iB, iC, ca, cb, as, iD, cc, cd, ce, cf int32
	var cg, ch, iE, at, ci, iF, iG, iH, z, cj, ck, A, cl, cm, iI, iJ int32
	var cn, co, cp, iK, iL, iM, cq, cr, iN, iO, cs, ct, cu, iP, iQ, cv int32
	var cw, cx, iR, iS, iT, cy, cz, iU, iV, cA, cB, au, cC, cD, cE, cF int32
	var cG, iW, cH, iX, cI, iY, iZ, av, cJ, cK, i0, i1, i2, i3, cL, B int32
	var cM, aw, C, cN, cO, i4, i5, cP, cQ, cR, i6, i7, i8, cS, cT, i9 int32
	var ja, cU, cV, cW, jb, jc, cX, cY, cZ, jd, je, jf, c0, c1, jg, jh int32
	var c2, c3, c4, ji, c5, c6, c7, c8, c9, ax, jj, jk, D, da, db, E int32
	var dc, dd, jl, jm, de, df, dg, jn, jo, jp, dh, di, jq, jr, dj, dk int32
	var dl, js, jt, dm, dn, do, ju, jv, jw, dp, dq, jx, jy, dr, ds, ay int32
	var dt, du, dv, jz, dw, dx, dy, F, h, k, dz, dA, dB, jA, az, jB int32
	var dC, jC, dD, jD, dE, jE, dF, dG, jF, jG, jH, dH, jI, jJ, dI, dJ int32
	var aA, jK, jL, G, dK, dL, H, dM, dN, jM, jN, dO, dP, dQ, jO, jP int32
	var jQ, dR, dS, jR, jS, dT, dU, dV, jT, jU, dW, dX, dY, jV, jW, jX int32
	var dZ, d0, jY, jZ, d1, d2, aB, d3, d4, d5, j0, j1, d6, aC, aD, aE int32
	var d7, d8, d9, ea, eb, aF, I, ec, ed, l, ee, ef, eg, eh, ei, ej int32
	var ek, aG, aH, el, em, en, eo, ep, eq, er, es, j2, aI, n, b, j3 int32
	var et, aJ, g, o, aK, aL, i, aM, J, aN, eu, j4, K, aO, L, aP int32
	var N, aQ, aR, aS, j5, j6, j7, j8, O, ev, ew, ex, aT, aU, ey, ez int32
	var aV, P, eA, eB, j9, ka, aW, eC, eD, eE, kb, eF, kc, eG, eH, kd int32
	var ke, aX, eI, eJ, kf, kg, eK, kh, eL, Q, eM, aY, R, eN, eO, ki int32
	var kj, eP, eQ, eR, kk, kl, km, eS, eT, kn, ko, eU, eV, eW, kp, kq int32
	var eX, eY, eZ, kr, ks, kt, e0, e1, ku, kv, e2, e3, e4, kw, e5, e6 int32
	var e7, S, kx, ky, e8, e9, aZ, fa, fb, T, fc, fd, kz, kA, fe, ff int32
	var fg, kB, kC, kD, fh, fi, kE, kF, fj, fk, fl, kG, kH, fm, fn, fo int32
	var kI, kJ, kK, fp, fq, kL, kM, fr, fs, a0, kN, ft, fu, fv, fw, fx int32
	var fy, kO, a1, fz, kP, kQ, kR, U, fA, fB, V, fC, fD, kS, kT, fE int32
	var fF, fG, kU, kV, kW, fH, fI, kX, kY, fJ, fK, fL, kZ, k0, fM, fN int32
	var fO, k1, k2, k3, fP, fQ, k4, k5, fR, fS, a2, fT, fU, fV, fW, fX int32
	var k6, fY, k7, fZ, k8, k9, a3, f0, f1, la, lb, lc, ld, f2, W, f3 int32
	var a4, X, f4, f5, le, lf, f6, f7, f8, lg, lh, li, f9, ga, lj, lk int32
	var gb, gc, gd, ll, lm, ge, gf, gg, ln, lo, lp, gh, gi, lq, lr, gj int32
	var gk, gl, ls, gm, gn, gp, gq, gr, a5, lt, lu, Y, gs, gt, Z, gu int32
	var gv, lv, lw, gw, gx, gy, lx, ly, lz, gz, gA, lA, lB, gB, gC, gD int32
	var lC, lD, gE, gF, gG, lE, lF, lG, gH, gI, lH, lI, gJ, gK, a6, gL int32
	var gM, gN, lJ, gO, gP, gQ, aa, j, p, gR, gS, ab, lK, a7, lL, gT int32
	var lM, gU, lN, gV, lO, gW, gX, lP, lQ, lR, gY, lS, lT, gZ, g0, a8 int32
	var lU, lV, ac, g1, g2, ad, g3, g4, lW, lX, g5, g6, g7, lY, lZ, l2 int32
	var g8, g9, l3, l4, ha, hb, hc, l5, l6, hd, he, hf, l7, l8, l9, hg int32
	var hh, ma, mb, hi, hj, a9, hk, hl, hm, mc, hn, md, ho, hp, hq, me int32
	var hr, mf, hs, mg, mh, ht, hu, mi, hv, hw, hx, hy, hz, hA int32
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int64
	var mz, mA, mB, mC, mD, mE, mF, mG, mH, mI int64
	d = 0
	hB = m.G0
	f = hB - 176
	m.G0 = f
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	mj = *(*int64)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = mj
	af = hD - ae + 1
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if hF == d {
		ag = ae
		goto j
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if hG != 0 {
		ag = ae
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(e)+88))
	Fn22489(m, e, hH)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	ag = hJ
j:
	hK = *(*int32)(unsafe.Add(a, uint32(l1)))
	hL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hM = m.T0[hL].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, hK, ag<<2+23883680, af, hC, f+16, f)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(e)+80))
	hP = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ba = hO + hP
	bb = f + 16 + hM<<1
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc == 0 {
		goto D
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hR = l0
	c = e
	bd = 0
	be = f + 16
	q = d
	r = ba
	hS = f
	ah = e + 92
	ai = e + 108
	hT = d
	hU = d
	hV = d
	aj = bc
	hW = d
	hX = af
	bf = bb
	bg = hQ
E:
	s = base.I32_ctz(aj)
	ak = be + s<<1
	t = bd + s
	if t < 16 {
		F = t
		h = q
		k = r
		goto d
	}
	if uint32(bf) < uint32(ak) {
		F = t
		h = q
		k = r
		goto d
	}
	al = t
	am = q
	bh = r
F:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bi != 0 {
		goto G
	}
H:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iW != 0 {
		goto I
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ah+cG<<2)))
	iY = *(*int32)(unsafe.Add(a, uint32(cI)+960))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = int32(*(*int8)(unsafe.Add(a, uint32(cI)+1264)))
	if av == 0 {
		goto J
	}
K:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cL = -1
	B = iZ + av
	cM = int32(int64(i3) | int64(iY&int32(int64(cL<<(uint(av)%32))^int64(cL))<<(uint(24-B)%32)))
	if 8 <= B {
		goto L
	}
	c5 = 1
	c6 = B
	c7 = cM
M:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c6
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c7
	if am == 0 {
		goto b
	}
	if c5 == 0 {
		goto b
	}
	c8 = 0
	c9 = am
	ax = bh
N:
	if c8 == 0 {
		goto O
	}
P:
	dv = c9 - 1
	if dv == 0 {
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = jz
	c9 = dv
	ax = ax + 1
	goto N
a:
	return 0
k:
	ek = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aG != 0 {
		goto Q
	}
	en = aF
	eo = ef
	ep = eg
	eq = eh
	er = 0
R:
	j2 = ea
	n = er
	j3 = eb
	aJ = ek
	o = en
	aL = I
	aM = ec
	aN = ed
	j4 = l
	aO = ee
	aP = eo
	aQ = ep
	aS = eq
	j6 = ei
	j8 = ej
	es = j2
	aI = n
	b = j3
	et = aJ
	g = o
	aK = aL
	i = aM
	J = aN
	eu = j4
	K = aO
	L = aP
	N = aQ
	aR = aS
	j5 = j6
	j7 = j8
l:
	if aI == 0 {
		goto S
	}
	if g < 16 {
		aa = g
		j = i
		p = J
		goto e
	}
	if uint32(j7) < uint32(N) {
		aa = g
		j = i
		p = J
		goto e
	}
	ew = b + 92
	ex = b + 108
	aT = g
	aU = i
	ey = J
T:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ez != 0 {
		goto U
	}
V:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k6 != 0 {
		goto W
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ew+fX<<2)))
	k8 = *(*int32)(unsafe.Add(a, uint32(fZ)+960))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(fZ)+1264)))
	if a3 == 0 {
		goto X
	}
Y:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f2 = -1
	W = k9 + a3
	f3 = int32(int64(ld) | int64(k8&int32(int64(f2<<(uint(a3)%32))^int64(f2))<<(uint(24-W)%32)))
	if 8 <= W {
		goto Z
	}
	gm = 1
	gn = W
	gp = f3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gp
	if aU == 0 {
		goto c
	}
	if gm == 0 {
		goto c
	}
	gq = 0
	gr = aU
	a5 = ey
ab:
	if gq == 0 {
		goto ac
	}
ad:
	gN = gr - 1
	if gN == 0 {
		goto c
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gq = lJ
	gr = gN
	a5 = a5 + 1
	goto ab
D:
	ea = l0
	eb = e
	aF = 0
	I = f + 16
	ec = d
	ed = ba
	l = f
	ee = d
	ef = d
	eg = d
	eh = d
	ei = af
	ej = bb
	goto k
ae:
	ea = hR
	eb = c
	aF = aC
	I = d7
	ec = aE
	ed = aD
	l = hS
	ee = hT
	ef = hU
	eg = hV
	eh = hW
	ei = hX
	ej = bf
	goto k
d:
	dz = int32(uint32(bg) >> (uint(s) % 32))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if 2 <= uint32(dA) {
		goto af
	}
	az = F<<4 | 1
	Fn22491(m, c)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jC != 0 {
		goto ag
	}
	dF = 2
	dG = *(*int32)(unsafe.Add(a, uint32(ah+dC<<(uint(dF)%32))))
	jF = *(*int32)(unsafe.Add(a, uint32(dG+az<<(uint(dF)%32))))
	jG = int32(*(*int8)(unsafe.Add(a, uint32(dG+az+1024))))
	Fn22490(m, c, jF, jG)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
ah:
	dH = 1
	Fn22490(m, c, dz&dH, dH)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jJ != 0 {
		goto f
	}
	dI = 0
	dJ = h
	aA = k
ai:
	if dI == 0 {
		goto aj
	}
ak:
	d5 = dJ - 1
	if d5 == 0 {
		goto f
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dI = j0
	dJ = d5
	aA = aA + 1
	goto ai
al:
	F = dw
	h = dy
	k = dx
	goto d
G:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[79]))))
	u = an - 1
	if 16 <= uint32(an) {
		goto am
	}
an:
	ao = u << 4
	bl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bm != 0 {
		goto ao
	}
	bp = 2
	bq = *(*int32)(unsafe.Add(a, uint32(ah+bl<<(uint(bp)%32))))
	h2 = *(*int32)(unsafe.Add(a, uint32(bq+ao<<(uint(bp)%32))))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(bq+ao+1024))))
	if ap == 0 {
		goto ap
	}
aq:
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bu = -1
	v = ap + h3
	bv = int32(int64(h6) | int64(h2&int32(int64(bu<<(uint(ap)%32))^int64(bu))<<(uint(24-v)%32)))
	if 8 <= v {
		goto ar
	}
	bO = 0
	bP = v
	bQ = bv
as:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	x = bO
m:
	if u != 0 {
		goto at
	}
	cf = x
au:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ch == cg {
		goto g
	}
	if cf != 0 {
		goto g
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	at = iE
	ci = ch
av:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iF == 0 {
		goto aw
	}
ax:
	cE = 1
	cF = ci - cE
	if cF != 0 {
		at = at + cE
		ci = cF
		goto av
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	goto H
am:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = 40
	hY = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.T0[hY].(func(*base.Module, int32))(m, bj)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto an
ao:
	bn = 2
	h0 = *(*int32)(unsafe.Add(a, uint32(ai+bl<<(uint(bn)%32))))
	bo = h0 + ao<<(uint(bn)%32)
	h1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = h1 + 1
	x = bm
	goto m
ap:
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs)+20)) = 40
	h4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	m.T0[h4].(func(*base.Module, int32))(m, br)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bt != 0 {
		x = bt
		goto m
	}
	goto aq
ar:
	aq = v
	w = bv
ay:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw + bx
	h7 = int32(uint32(w) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(h7)
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = h8 - bx
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = by
	if by == 0 {
		goto az
	}
aA:
	bD = 16711680
	if w&bD != bD {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bE + bF
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(ie)
	ig = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bG = ig - bF
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bG
	if bG != 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+24))
	ih = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, bH)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	if ii == 0 {
		goto aB
	}
aC:
	ml = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ml
n:
	bL = 8
	bM = aq - bL
	bN = w << (uint(bL) % 32)
	if 15 < aq {
		aq = bM
		w = bN
		goto ay
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bO = im
	bP = bM
	bQ = bN
	goto as
az:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ia = m.T0[h9].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ia == 0 {
		goto aD
	}
aE:
	mk = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mk
	goto aA
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = 24
	ic = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.T0[ic].(func(*base.Module, int32))(m, bB)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto aE
aB:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = 24
	ik = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.T0[ik].(func(*base.Module, int32))(m, bJ)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto aC
at:
	if x != 0 {
		goto aF
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+40))
	io = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bR = -1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ar = bS + u
	bT = int32(int64(in) | int64(io&int32(int64(bR<<(uint(u)%32))^int64(bR))<<(uint(24-ar)%32)))
	if 8 <= ar {
		goto aG
	}
	cc = 0
	cd = ar
	ce = bT
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ce
	cf = cc
	goto au
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto g
aG:
	bU = an + bS + 7
	y = bT
aI:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bV + bW
	ip = int32(uint32(y) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(ip)
	iq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bX = iq - bW
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bX
	if bX == 0 {
		goto aJ
	}
aK:
	b2 = 16711680
	if y&b2 != b2 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b3 + b4
	iw = 0
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(iw)
	ix = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b5 = ix - b4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b5
	if b5 != 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+24))
	iy = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	iz = m.T0[iy].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz == 0 {
		goto aL
	}
aM:
	mn = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mn
o:
	ca = 8
	cb = y << (uint(ca) % 32)
	as = bU - ca
	if 15 < as {
		bU = as
		y = cb
		goto aI
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cc = iD
	cd = as - 8
	ce = cb
	goto aH
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+24))
	ir = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	is = m.T0[ir].(func(*base.Module, int32) int32)(m, bY)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if is == 0 {
		goto aN
	}
aO:
	mm = *(*int64)(unsafe.Add(a, uint32(bZ)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mm
	goto aK
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = 24
	iu = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.T0[iu].(func(*base.Module, int32))(m, b0)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto aO
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = 24
	iB = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.T0[iB].(func(*base.Module, int32))(m, b8)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto aM
aw:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cj = int32(int64(iG) | int64(iH&1<<(uint(23-z)%32)))
	if z < 7 {
		goto aP
	}
	ck = z + 9
	A = cj
aQ:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cl + cm
	iI = int32(uint32(A) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(iI)
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = iJ - cm
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cn
	if cn == 0 {
		goto aR
	}
aS:
	cs = 16711680
	if A&cs != cs {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ct + cu
	iP = 0
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(iP)
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cv = iQ - cu
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cv
	if cv != 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	iR = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	iS = m.T0[iR].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if iS == 0 {
		goto aT
	}
aU:
	mp = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mp
p:
	cA = 8
	cB = A << (uint(cA) % 32)
	au = ck - cA
	if 15 < au {
		ck = au
		A = cB
		goto aQ
	}
	cC = cB
	cD = au - 8
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cC
	goto ax
aP:
	cC = cj
	cD = z + 1
	goto aV
aR:
	co = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+24))
	iK = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	iL = m.T0[iK].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		goto aW
	}
aX:
	mo = *(*int64)(unsafe.Add(a, uint32(cp)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mo
	goto aS
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr)+20)) = 24
	iN = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.T0[iN].(func(*base.Module, int32))(m, cq)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto aX
aT:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz)+20)) = 24
	iU = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.T0[iU].(func(*base.Module, int32))(m, cy)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto aU
b:
	dw = al - 16
	dx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dy = 0
	if 31 < al {
		al = dw
		am = dy
		bh = dx
		goto F
	}
	goto al
I:
	cH = *(*int32)(unsafe.Add(a, uint32(ai+cG<<2)))
	iX = *(*int32)(unsafe.Add(a, uint32(cH)+960))
	*(*int32)(unsafe.Add(a, uint32(cH)+960)) = iX + 1
	goto b
J:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = 40
	i0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.T0[i0].(func(*base.Module, int32))(m, cJ)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i2 != 0 {
		goto b
	}
	goto K
L:
	aw = B
	C = cM
aY:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cN + cO
	i4 = int32(uint32(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(i4)
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cP = i5 - cO
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cP
	if cP == 0 {
		goto aZ
	}
a0:
	cU = 16711680
	if C&cU != cU {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cV + cW
	jb = 0
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(jb)
	jc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cX = jc - cW
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cX
	if cX != 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+24))
	jd = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	je = m.T0[jd].(func(*base.Module, int32) int32)(m, cY)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je == 0 {
		goto a1
	}
a2:
	mr = *(*int64)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mr
q:
	c2 = 8
	c3 = aw - c2
	c4 = C << (uint(c2) % 32)
	if 15 < aw {
		aw = c3
		C = c4
		goto aY
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c5 = base.B2i32(ji == 0)
	c6 = c3
	c7 = c4
	goto M
aZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+24))
	i6 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	i7 = m.T0[i6].(func(*base.Module, int32) int32)(m, cQ)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 == 0 {
		goto a3
	}
a4:
	mq = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mq
	goto a0
a3:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT)+20)) = 24
	i9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.T0[i9].(func(*base.Module, int32))(m, cS)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto a4
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1)+20)) = 24
	jg = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.T0[jg].(func(*base.Module, int32))(m, c0)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto a2
O:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	da = int32(int64(jj) | int64(jk&1<<(uint(23-D)%32)))
	if D < 7 {
		goto a5
	}
	db = D + 9
	E = da
a6:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dd = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dc + dd
	jl = int32(uint32(E) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(jl)
	jm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	de = jm - dd
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = de
	if de == 0 {
		goto a7
	}
a8:
	dj = 16711680
	if E&dj != dj {
		goto r
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dk + dl
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(js)
	jt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dm = jt - dl
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dm
	if dm != 0 {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+24))
	ju = *(*int32)(unsafe.Add(a, uint32(do)+12))
	jv = m.T0[ju].(func(*base.Module, int32) int32)(m, dn)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if jv == 0 {
		goto a9
	}
ba:
	mt = *(*int64)(unsafe.Add(a, uint32(do)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mt
r:
	dr = 8
	ds = E << (uint(dr) % 32)
	ay = db - dr
	if 15 < ay {
		db = ay
		E = ds
		goto a6
	}
	dt = ds
	du = ay - 8
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = du
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dt
	goto P
a5:
	dt = da
	du = D + 1
	goto bb
a7:
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+24))
	jn = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	jo = m.T0[jn].(func(*base.Module, int32) int32)(m, df)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if jo == 0 {
		goto bc
	}
bd:
	ms = *(*int64)(unsafe.Add(a, uint32(dg)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ms
	goto a8
bc:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di)+20)) = 24
	jq = *(*int32)(unsafe.Add(a, uint32(di)))
	m.T0[jq].(func(*base.Module, int32))(m, dh)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto bd
a9:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq)+20)) = 24
	jx = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.T0[jx].(func(*base.Module, int32))(m, dp)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	goto ba
s:
	d7 = ak + 2
	d8 = 1
	d9 = int32(uint32(int32(uint32(aj)>>(uint(s)%32))) >> (uint(d8) % 32))
	if d9 != 0 {
		bd = aC
		be = d7
		q = aE
		r = aD
		aj = d9
		bg = int32(uint32(dz) >> (uint(d8) % 32))
		goto E
	}
	goto ae
af:
	dB = 1
	jA = dA & dB
	*(*uint8)(unsafe.Add(a, uint32(h+k))) = uint8(jA)
	aC = F
	aD = k
	aE = h + dB
	goto s
ag:
	dD = 2
	jD = *(*int32)(unsafe.Add(a, uint32(ai+dC<<(uint(dD)%32))))
	dE = jD + az<<(uint(dD)%32)
	jE = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = jE + 1
	goto ah
f:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d6 = 0
	aC = d6
	aD = j1
	aE = d6
	goto s
aj:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dK = int32(int64(jK) | int64(jL&1<<(uint(23-G)%32)))
	if G < 7 {
		goto be
	}
	dL = G + 9
	H = dK
bf:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dM + dN
	jM = int32(uint32(H) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(jM)
	jN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dO = jN - dN
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dO
	if dO == 0 {
		goto bg
	}
bh:
	dT = 16711680
	if H&dT != dT {
		goto t
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dU + dV
	jT = 0
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(jT)
	jU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dW = jU - dV
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dW
	if dW != 0 {
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+24))
	jV = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	jW = m.T0[jV].(func(*base.Module, int32) int32)(m, dX)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW == 0 {
		goto bi
	}
bj:
	mv = *(*int64)(unsafe.Add(a, uint32(dY)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mv
t:
	d1 = 8
	d2 = H << (uint(d1) % 32)
	aB = dL - d1
	if 15 < aB {
		dL = aB
		H = d2
		goto bf
	}
	d3 = d2
	d4 = aB - 8
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d3
	goto ak
be:
	d3 = dK
	d4 = G + 1
	goto bk
bg:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+24))
	jO = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	jP = m.T0[jO].(func(*base.Module, int32) int32)(m, dP)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if jP == 0 {
		goto bl
	}
bm:
	mu = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mu
	goto bh
bl:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS)+20)) = 24
	jR = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.T0[jR].(func(*base.Module, int32))(m, dR)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	goto bm
bi:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0)+20)) = 24
	jY = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.T0[jY].(func(*base.Module, int32))(m, dZ)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto bj
bn:
	en = em + aF
	eo = int32(uint32(ek) >> (uint(aH) % 32))
	ep = I + em<<(uint(el)%32)
	eq = int32(uint32(aG) >> (uint(aH) % 32))
	er = 1
	goto R
Q:
	aH = base.I32_ctz(aG)
	el = 1
	em = aH + (l-I+80)>>(uint(el)%32)
	goto bn
u:
	n = 0
	aJ = hw
	o = hx
	aL = N + gR
	aM = hy
	aN = hz
	aO = hA
	aI = n
	et = aJ
	g = o
	aK = aL
	i = aM
	J = aN
	K = aO
	goto l
bo:
	if i != 0 {
		goto bp
	}
	hp = 1
	hq = base.B2i32((eu+16+j5<<(uint(hp)%32)-aK)>>(uint(hp)%32)|g <= 0)
bq:
	if hq != 0 {
		goto v
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hr = me + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hr
	mf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hs = mf + i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hs
	if base.B2i32(hr != 32767)&base.B2i32(uint32(hs) < 938) != 0 {
		goto v
	}
	Fn22491(m, b)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
v:
	mh = *(*int32)(unsafe.Add(a, uint32(es)+24))
	mI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(mh))) = mI
	ht = *(*int32)(unsafe.Add(a, uint32(es)+200))
	if ht != 0 {
		goto br
	}
bs:
	m.G0 = eu + 176
	return 1
S:
	if K == 0 {
		goto bo
	}
	O = base.I32_ctz(K)
	ev = 1
	n = ev
	o = O + g
	aP = int32(uint32(et) >> (uint(O) % 32))
	aQ = aK + O<<(uint(ev)%32)
	aS = int32(uint32(K) >> (uint(O) % 32))
	aI = n
	g = o
	L = aP
	N = aQ
	aR = aS
	goto l
e:
	gR = 2
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32(gR) <= uint32(gS) {
		goto bt
	}
	a7 = aa<<4 | 1
	Fn22491(m, b)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if lM != 0 {
		goto bu
	}
	gW = 2
	gX = *(*int32)(unsafe.Add(a, uint32(b+gT<<(uint(gW)%32)+92)))
	lP = *(*int32)(unsafe.Add(a, uint32(gX+a7<<(uint(gW)%32))))
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(gX+a7+1024))))
	Fn22490(m, b, lP, lQ)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
bv:
	gY = 1
	Fn22490(m, b, L&gY, gY)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	lT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if lT != 0 {
		goto h
	}
	gZ = 0
	g0 = j
	a8 = p
bw:
	if gZ == 0 {
		goto bx
	}
by:
	hm = g0 - 1
	if hm == 0 {
		goto h
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gZ = mc
	g0 = hm
	a8 = a8 + 1
	goto bw
bz:
	aa = gO
	j = gQ
	p = gP
	goto e
U:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[79]))))
	P = aV - 1
	if 16 <= uint32(aV) {
		goto bA
	}
bB:
	aW = P << 4
	eC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eD != 0 {
		goto bC
	}
	eG = 2
	eH = *(*int32)(unsafe.Add(a, uint32(ew+eC<<(uint(eG)%32))))
	kd = *(*int32)(unsafe.Add(a, uint32(eH+aW<<(uint(eG)%32))))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(eH+aW+1024))))
	if aX == 0 {
		goto bD
	}
bE:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eL = -1
	Q = aX + ke
	eM = int32(int64(kh) | int64(kd&int32(int64(eL<<(uint(aX)%32))^int64(eL))<<(uint(24-Q)%32)))
	if 8 <= Q {
		goto bF
	}
	e5 = 0
	e6 = Q
	e7 = eM
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e7
	S = e5
w:
	if P != 0 {
		goto bH
	}
	fw = S
bI:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fy == fx {
		goto i
	}
	if fw != 0 {
		goto i
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a1 = kO
	fz = fy
bJ:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if kP == 0 {
		goto bK
	}
bL:
	fV = 1
	fW = fz - fV
	if fW != 0 {
		a1 = a1 + fV
		fz = fW
		goto bJ
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto V
bA:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB)+20)) = 40
	j9 = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.T0[j9].(func(*base.Module, int32))(m, eA)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto bB
bC:
	eE = 2
	kb = *(*int32)(unsafe.Add(a, uint32(ex+eC<<(uint(eE)%32))))
	eF = kb + aW<<(uint(eE)%32)
	kc = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = kc + 1
	S = eD
	goto w
bD:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ)+20)) = 40
	kf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	m.T0[kf].(func(*base.Module, int32))(m, eI)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if eK != 0 {
		S = eK
		goto w
	}
	goto bE
bF:
	aY = Q
	R = eM
bM:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eN + eO
	ki = int32(uint32(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(ki)
	kj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eP = kj - eO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eP
	if eP == 0 {
		goto bN
	}
bO:
	eU = 16711680
	if R&eU != eU {
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eV + eW
	kp = 0
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(kp)
	kq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eX = kq - eW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eX
	if eX != 0 {
		goto x
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+24))
	kr = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	ks = m.T0[kr].(func(*base.Module, int32) int32)(m, eY)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks == 0 {
		goto bP
	}
bQ:
	mx = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mx
x:
	e2 = 8
	e3 = aY - e2
	e4 = R << (uint(e2) % 32)
	if 15 < aY {
		aY = e3
		R = e4
		goto bM
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e5 = kw
	e6 = e3
	e7 = e4
	goto bG
bN:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+24))
	kk = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	kl = m.T0[kk].(func(*base.Module, int32) int32)(m, eQ)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if kl == 0 {
		goto bR
	}
bS:
	mw = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mw
	goto bO
bR:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT)+20)) = 24
	kn = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.T0[kn].(func(*base.Module, int32))(m, eS)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto bS
bP:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1)+20)) = 24
	ku = *(*int32)(unsafe.Add(a, uint32(e1)))
	m.T0[ku].(func(*base.Module, int32))(m, e0)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto bQ
bH:
	if S != 0 {
		goto bT
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e8 = -1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aZ = e9 + P
	fa = int32(int64(kx) | int64(ky&int32(int64(e8<<(uint(P)%32))^int64(e8))<<(uint(24-aZ)%32)))
	if 8 <= aZ {
		goto bU
	}
	ft = 0
	fu = aZ
	fv = fa
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	fw = ft
	goto bI
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto i
bU:
	fb = aV + e9 + 7
	T = fa
bW:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc + fd
	kz = int32(uint32(T) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(kz)
	kA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fe = kA - fd
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fe
	if fe == 0 {
		goto bX
	}
bY:
	fj = 16711680
	if T&fj != fj {
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fk + fl
	kG = 0
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(kG)
	kH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fm = kH - fl
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fm
	if fm != 0 {
		goto y
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+24))
	kI = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	kJ = m.T0[kI].(func(*base.Module, int32) int32)(m, fn)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if kJ == 0 {
		goto bZ
	}
b0:
	mz = *(*int64)(unsafe.Add(a, uint32(fo)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mz
y:
	fr = 8
	fs = T << (uint(fr) % 32)
	a0 = fb - fr
	if 15 < a0 {
		fb = a0
		T = fs
		goto bW
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ft = kN
	fu = a0 - 8
	fv = fs
	goto bV
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+24))
	kB = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, ff)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC == 0 {
		goto b1
	}
b2:
	my = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = my
	goto bY
b1:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi)+20)) = 24
	kE = *(*int32)(unsafe.Add(a, uint32(fi)))
	m.T0[kE].(func(*base.Module, int32))(m, fh)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto b2
bZ:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq)+20)) = 24
	kL = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.T0[kL].(func(*base.Module, int32))(m, fp)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto b0
bK:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fA = int32(int64(kQ) | int64(kR&1<<(uint(23-U)%32)))
	if U < 7 {
		goto b3
	}
	fB = U + 9
	V = fA
b4:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fC + fD
	kS = int32(uint32(V) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(kS)
	kT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fE = kT - fD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fE
	if fE == 0 {
		goto b5
	}
b6:
	fJ = 16711680
	if V&fJ != fJ {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fK + fL
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(fK))) = uint8(kZ)
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fM = k0 - fL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fM
	if fM != 0 {
		goto z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+24))
	k1 = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, fN)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if k2 == 0 {
		goto b7
	}
b8:
	mB = *(*int64)(unsafe.Add(a, uint32(fO)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mB
z:
	fR = 8
	fS = V << (uint(fR) % 32)
	a2 = fB - fR
	if 15 < a2 {
		fB = a2
		V = fS
		goto b4
	}
	fT = fS
	fU = a2 - 8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fT
	goto bL
b3:
	fT = fA
	fU = U + 1
	goto b9
b5:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+24))
	kU = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	kV = m.T0[kU].(func(*base.Module, int32) int32)(m, fF)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV == 0 {
		goto ca
	}
cb:
	mA = *(*int64)(unsafe.Add(a, uint32(fG)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mA
	goto b6
ca:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI)+20)) = 24
	kX = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.T0[kX].(func(*base.Module, int32))(m, fH)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto cb
b7:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ)+20)) = 24
	k4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	m.T0[k4].(func(*base.Module, int32))(m, fP)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	goto b8
c:
	gO = aT - 16
	gP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gQ = 0
	if 31 < aT {
		aT = gO
		aU = gQ
		ey = gP
		goto T
	}
	goto bz
W:
	fY = *(*int32)(unsafe.Add(a, uint32(ex+fX<<2)))
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+960))
	*(*int32)(unsafe.Add(a, uint32(fY)+960)) = k7 + 1
	goto c
X:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1)+20)) = 40
	la = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.T0[la].(func(*base.Module, int32))(m, f0)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if lc != 0 {
		goto c
	}
	goto Y
Z:
	a4 = W
	X = f3
cc:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4 + f5
	le = int32(uint32(X) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(le)
	lf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f6 = lf - f5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	if f6 == 0 {
		goto cd
	}
ce:
	gb = 16711680
	if X&gb != gb {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gc + gd
	ll = 0
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(ll)
	lm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ge = lm - gd
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ge
	if ge != 0 {
		goto A
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+24))
	ln = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	lo = m.T0[ln].(func(*base.Module, int32) int32)(m, gf)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if lo == 0 {
		goto cf
	}
cg:
	mD = *(*int64)(unsafe.Add(a, uint32(gg)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mD
A:
	gj = 8
	gk = a4 - gj
	gl = X << (uint(gj) % 32)
	if 15 < a4 {
		a4 = gk
		X = gl
		goto cc
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gm = base.B2i32(ls == 0)
	gn = gk
	gp = gl
	goto aa
cd:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+24))
	lg = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	lh = m.T0[lg].(func(*base.Module, int32) int32)(m, f7)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh == 0 {
		goto ch
	}
ci:
	mC = *(*int64)(unsafe.Add(a, uint32(f8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mC
	goto ce
ch:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga)+20)) = 24
	lj = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.T0[lj].(func(*base.Module, int32))(m, f9)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto ci
cf:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi)+20)) = 24
	lq = *(*int32)(unsafe.Add(a, uint32(gi)))
	m.T0[lq].(func(*base.Module, int32))(m, gh)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	goto cg
ac:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gs = int32(int64(lt) | int64(lu&1<<(uint(23-Y)%32)))
	if Y < 7 {
		goto cj
	}
	gt = Y + 9
	Z = gs
ck:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gv = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu + gv
	lv = int32(uint32(Z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(gu))) = uint8(lv)
	lw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gw = lw - gv
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gw
	if gw == 0 {
		goto cl
	}
cm:
	gB = 16711680
	if Z&gB != gB {
		goto B
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC + gD
	lC = 0
	*(*uint8)(unsafe.Add(a, uint32(gC))) = uint8(lC)
	lD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gE = lD - gD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	if gE != 0 {
		goto B
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+24))
	lE = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, gF)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if lF == 0 {
		goto cn
	}
co:
	mF = *(*int64)(unsafe.Add(a, uint32(gG)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mF
B:
	gJ = 8
	gK = Z << (uint(gJ) % 32)
	a6 = gt - gJ
	if 15 < a6 {
		gt = a6
		Z = gK
		goto ck
	}
	gL = gK
	gM = a6 - 8
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gL
	goto ad
cj:
	gL = gs
	gM = Y + 1
	goto cp
cl:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+24))
	lx = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	ly = m.T0[lx].(func(*base.Module, int32) int32)(m, gx)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly == 0 {
		goto cq
	}
cr:
	mE = *(*int64)(unsafe.Add(a, uint32(gy)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mE
	goto cm
cq:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA)+20)) = 24
	lA = *(*int32)(unsafe.Add(a, uint32(gA)))
	m.T0[lA].(func(*base.Module, int32))(m, gz)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	goto cr
cn:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI)+20)) = 24
	lH = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.T0[lH].(func(*base.Module, int32))(m, gH)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto co
bt:
	ab = 1
	lK = gS & ab
	*(*uint8)(unsafe.Add(a, uint32(j+p))) = uint8(lK)
	hw = int32(uint32(L) >> (uint(ab) % 32))
	hx = aa
	hy = j + ab
	hz = p
	hA = int32(uint32(aR) >> (uint(ab) % 32))
	goto u
bu:
	gU = 2
	lN = *(*int32)(unsafe.Add(a, uint32(b+gT<<(uint(gU)%32)+108)))
	gV = lN + a7<<(uint(gU)%32)
	lO = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = lO + 1
	goto bv
h:
	hn = 1
	md = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ho = 0
	hw = int32(uint32(L) >> (uint(hn) % 32))
	hx = ho
	hy = ho
	hz = md
	hA = int32(uint32(aR) >> (uint(hn) % 32))
	goto u
bx:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g1 = int32(int64(lU) | int64(lV&1<<(uint(23-ac)%32)))
	if ac < 7 {
		goto cs
	}
	g2 = ac + 9
	ad = g1
ct:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g3 + g4
	lW = int32(uint32(ad) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g3))) = uint8(lW)
	lX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g5 = lX - g4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g5
	if g5 == 0 {
		goto cu
	}
cv:
	ha = 16711680
	if ad&ha != ha {
		goto C
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hb + hc
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(hb))) = uint8(l5)
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hd = l6 - hc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hd
	if hd != 0 {
		goto C
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+24))
	l7 = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	l8 = m.T0[l7].(func(*base.Module, int32) int32)(m, he)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if l8 == 0 {
		goto cw
	}
cx:
	mH = *(*int64)(unsafe.Add(a, uint32(hf)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mH
C:
	hi = 8
	hj = ad << (uint(hi) % 32)
	a9 = g2 - hi
	if 15 < a9 {
		g2 = a9
		ad = hj
		goto ct
	}
	hk = hj
	hl = a9 - 8
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hk
	goto by
cs:
	hk = g1
	hl = ac + 1
	goto cy
cu:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+24))
	lY = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	lZ = m.T0[lY].(func(*base.Module, int32) int32)(m, g6)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	if lZ == 0 {
		goto cz
	}
cA:
	mG = *(*int64)(unsafe.Add(a, uint32(g7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mG
	goto cv
cz:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9)+20)) = 24
	l3 = *(*int32)(unsafe.Add(a, uint32(g9)))
	m.T0[l3].(func(*base.Module, int32))(m, g8)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto cA
cw:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh)+20)) = 24
	ma = *(*int32)(unsafe.Add(a, uint32(hh)))
	m.T0[ma].(func(*base.Module, int32))(m, hg)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto cx
bp:
	hq = 0
	goto bq
br:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if hu != 0 {
		goto cB
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = (mi + 1) & 7
	hv = ht
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv - 1
	goto bs
cB:
	hv = hu
	goto cC
}
func Fn27415(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var C, w, x, y, z, A, B int32
	var f, g, h, i, j, k, mi, D, E, mj, a, F, G, b, H, I int64
	var c, J, K, d, L, l, N, n, O, P, mk, Q, R, S, T, o int64
	var U, p, V, q, W, X, ml, Y, Z, aa, ab, ac, ad, r, mm, s int64
	var ae, af, mn, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, t int64
	var as, u, at, au, av, aw, ax, ay, az, aA, aB, v, aC, aD, aE, aF int64
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int64
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int64
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int64
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int64
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL int64
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN int64
	var lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5 int64
	var l6, l7, l8, l9, ma, mb, mc, md, mo, me, mf, mg, mp, mq, mh, mr int64
	var ms, mt int64
	C = l0 + 8
	f = *(*int64)(unsafe.Add(e, uint32(l1)+40))
	g = *(*int64)(unsafe.Add(e, uint32(l1)+104))
	h = *(*int64)(unsafe.Add(e, uint32(l1)+64))
	i = *(*int64)(unsafe.Add(e, uint32(l1)+32))
	j = *(*int64)(unsafe.Add(e, uint32(l1)+120))
	k = *(*int64)(unsafe.Add(e, uint32(l1)+88))
	w = l0 + 16
	mi = *(*int64)(unsafe.Add(e, uint32(w)))
	x = l0 + 48
	D = *(*int64)(unsafe.Add(e, uint32(x)))
	E = mi + (i + D)
	mj = *(*int64)(unsafe.Add(e, uint32(l0+80)))
	a = 32
	F = base.I64_rotl(mj^E^2270897969802886507, a)
	G = F + 4354685564936845355
	b = 40
	H = base.I64_rotl(G^D, b)
	I = f + E + H
	c = 48
	J = base.I64_rotl(I^F, c)
	K = J + G
	d = 1
	L = base.I64_rotl(K^H, d)
	l = *(*int64)(unsafe.Add(e, uint32(l1)+24))
	N = *(*int64)(unsafe.Add(e, uint32(C)))
	n = *(*int64)(unsafe.Add(e, uint32(l1)+16))
	y = l0 + 40
	O = *(*int64)(unsafe.Add(e, uint32(y)))
	P = N + (n + O)
	mk = *(*int64)(unsafe.Add(e, uint32(l0+72)))
	Q = base.I64_rotl(mk^P^-7276294671716946913, a)
	R = Q - 4942790177534073029
	S = base.I64_rotl(R^O, b)
	T = l + P + S
	o = *(*int64)(unsafe.Add(e, uint32(l1)+80))
	U = L + T + o
	p = *(*int64)(unsafe.Add(e, uint32(l1)+8))
	V = *(*int64)(unsafe.Add(e, uint32(l0)))
	q = *(*int64)(unsafe.Add(e, uint32(l1)))
	z = l0 + 32
	W = *(*int64)(unsafe.Add(e, uint32(z)))
	X = V + (q + W)
	ml = *(*int64)(unsafe.Add(e, uint32(l0 - -64)))
	Y = base.I64_rotl(ml^X^5840696475078001361, a)
	Z = Y + 7640891576956012808
	aa = base.I64_rotl(Z^W, b)
	ab = p + X + aa
	ac = base.I64_rotl(ab^Y, c)
	ad = base.I64_rotl(U^ac, a)
	r = *(*int64)(unsafe.Add(e, uint32(l1)+56))
	A = l0 + 24
	mm = *(*int64)(unsafe.Add(e, uint32(A)))
	s = *(*int64)(unsafe.Add(e, uint32(l1)+48))
	B = l0 + 56
	ae = *(*int64)(unsafe.Add(e, uint32(B)))
	af = mm + (s + ae)
	mn = *(*int64)(unsafe.Add(e, uint32(l0+88)))
	ag = base.I64_rotl(mn^af^6620516959819538809, a)
	ah = ag - 6534734903238641935
	ai = base.I64_rotl(ah^ae, b)
	aj = r + af + ai
	ak = base.I64_rotl(aj^ag, c)
	al = ak + ah
	am = ad + al
	an = base.I64_rotl(am^L, b)
	ao = k + U + an
	ap = base.I64_rotl(ao^ad, c)
	aq = ap + am
	ar = base.I64_rotl(aq^an, d)
	t = *(*int64)(unsafe.Add(e, uint32(l1)+72))
	as = base.I64_rotl(ai^al, d)
	u = *(*int64)(unsafe.Add(e, uint32(l1)+96))
	at = as + I + u
	au = base.I64_rotl(T^Q, c)
	av = base.I64_rotl(at^au, a)
	aw = ac + Z
	ax = av + aw
	ay = base.I64_rotl(ax^as, b)
	az = g + at + ay
	aA = ar + t + az
	aB = base.I64_rotl(aa^aw, d)
	v = *(*int64)(unsafe.Add(e, uint32(l1)+112))
	aC = aj + aB + v
	aD = base.I64_rotl(J^aC, a)
	aE = R + au
	aF = aD + aE
	aG = base.I64_rotl(aF^aB, b)
	aH = j + aC + aG
	aI = base.I64_rotl(aH^aD, c)
	aJ = base.I64_rotl(aI^aA, a)
	aK = base.I64_rotl(aE^S, d)
	aL = h + (aK + ab)
	aM = base.I64_rotl(aL^ak, a)
	aN = aM + K
	aO = base.I64_rotl(aN^aK, b)
	aP = t + aL + aO
	aQ = base.I64_rotl(aP^aM, c)
	aR = aQ + aN
	aS = aJ + aR
	aT = base.I64_rotl(aS^ar, b)
	aU = j + aA + aT
	aV = base.I64_rotl(az^av, c)
	aW = aV + ax
	aX = base.I64_rotl(aW^ay, d)
	aY = g + aX + aH
	aZ = base.I64_rotl(aQ^aY, a)
	a0 = aZ + aq
	a1 = base.I64_rotl(a0^aX, b)
	a2 = aY + s + a1
	a3 = base.I64_rotl(a2^aZ, c)
	a4 = a3 + a0
	a5 = base.I64_rotl(a4^a1, d)
	a6 = aU + k + a5
	a7 = aI + aF
	a8 = base.I64_rotl(a7^aG, d)
	a9 = a8 + (aP + v)
	ba = base.I64_rotl(ap^a9, a)
	bb = ba + aW
	bc = base.I64_rotl(bb^a8, b)
	bd = a9 + o + bc
	be = base.I64_rotl(bd^ba, c)
	bf = be + bb
	bg = base.I64_rotl(aO^aR, d)
	bh = i + bg + ao
	bi = base.I64_rotl(bh^aV, a)
	bj = a7 + bi
	bk = base.I64_rotl(bj^bg, b)
	bl = h + bh + bk
	bm = base.I64_rotl(bl^bi, c)
	bn = base.I64_rotl(a6^bm, a)
	bo = bf + bn
	bp = base.I64_rotl(bo^a5, b)
	bq = a6 + r + bp
	br = base.I64_rotl(bq^bn, c)
	bs = br + bo
	bt = base.I64_rotl(bs^bp, d)
	bu = base.I64_rotl(bf^bc, d)
	bv = f + (bu + a2)
	bw = base.I64_rotl(aU^aJ, c)
	bx = base.I64_rotl(bv^bw, a)
	by = bm + bj
	bz = bx + by
	bA = base.I64_rotl(bz^bu, b)
	bB = l + bv + bA
	bC = bt + j + bB
	bD = base.I64_rotl(bk^by, d)
	bE = bD + p + bd
	bF = base.I64_rotl(bE^a3, a)
	bG = aS + bw
	bH = bF + bG
	bI = base.I64_rotl(bH^bD, b)
	bJ = bE + u + bI
	bK = base.I64_rotl(bJ^bF, c)
	bL = base.I64_rotl(bC^bK, a)
	bM = base.I64_rotl(bG^aT, d)
	bN = bM + bl + q
	bO = base.I64_rotl(bN^be, a)
	bP = bO + a4
	bQ = base.I64_rotl(bP^bM, b)
	bR = n + bN + bQ
	bS = base.I64_rotl(bR^bO, c)
	bT = bS + bP
	bU = bL + bT
	bV = base.I64_rotl(bU^bt, b)
	bW = g + (bV + bC)
	bX = base.I64_rotl(bx^bB, c)
	bY = bX + bz
	bZ = base.I64_rotl(bY^bA, d)
	b0 = bZ + (bJ + k)
	b1 = base.I64_rotl(bS^b0, a)
	b2 = b1 + bs
	b3 = base.I64_rotl(b2^bZ, b)
	b4 = h + b0 + b3
	b5 = base.I64_rotl(b4^b1, c)
	b6 = b5 + b2
	b7 = base.I64_rotl(b6^b3, d)
	b8 = bW + b7 + t
	b9 = base.I64_rotl(bQ^bT, d)
	ca = f + (b9 + bq)
	cb = base.I64_rotl(bX^ca, a)
	cc = bK + bH
	cd = cb + cc
	ce = base.I64_rotl(cd^b9, b)
	cf = ca + n + ce
	cg = base.I64_rotl(cf^cb, c)
	ch = base.I64_rotl(b8^cg, a)
	ci = base.I64_rotl(cc^bI, d)
	cj = ci + u + bR
	ck = base.I64_rotl(cj^br, a)
	cl = bY + ck
	cm = base.I64_rotl(cl^ci, b)
	cn = cj + q + cm
	co = base.I64_rotl(cn^ck, c)
	cp = co + cl
	cq = ch + cp
	cr = base.I64_rotl(cq^b7, b)
	cs = i + b8 + cr
	ct = base.I64_rotl(bW^bL, c)
	cu = ct + bU
	cv = base.I64_rotl(cu^bV, d)
	cw = cv + cf + r
	cx = base.I64_rotl(co^cw, a)
	cy = cx + b6
	cz = base.I64_rotl(cy^cv, b)
	cA = p + cw + cz
	cB = base.I64_rotl(cA^cx, c)
	cC = cB + cy
	cD = base.I64_rotl(cC^cz, d)
	cE = cs + cD + k
	cF = base.I64_rotl(cp^cm, d)
	cG = b4 + cF + o
	cH = base.I64_rotl(cG^ct, a)
	cI = cg + cd
	cJ = cH + cI
	cK = base.I64_rotl(cJ^cF, b)
	cL = v + cG + cK
	cM = base.I64_rotl(cL^cH, c)
	cN = base.I64_rotl(cE^cM, a)
	cO = base.I64_rotl(cI^ce, d)
	cP = cO + (cn + l)
	cQ = base.I64_rotl(b5^cP, a)
	cR = cu + cQ
	cS = base.I64_rotl(cR^cO, b)
	cT = cS + cP + s
	cU = base.I64_rotl(cT^cQ, c)
	cV = cU + cR
	cW = cN + cV
	cX = base.I64_rotl(cW^cD, b)
	cY = cE + v + cX
	cZ = base.I64_rotl(cs^ch, c)
	c0 = cZ + cq
	c1 = base.I64_rotl(c0^cr, d)
	c2 = cL + r + c1
	c3 = base.I64_rotl(cU^c2, a)
	c4 = c3 + cC
	c5 = base.I64_rotl(c4^c1, b)
	c6 = c2 + t + c5
	c7 = base.I64_rotl(c6^c3, c)
	c8 = c7 + c4
	c9 = base.I64_rotl(c8^c5, d)
	da = cY + c9 + j
	db = base.I64_rotl(cS^cV, d)
	dc = g + db + cA
	dd = base.I64_rotl(cZ^dc, a)
	de = cM + cJ
	df = dd + de
	dg = base.I64_rotl(df^db, b)
	dh = dg + dc + u
	di = base.I64_rotl(dh^dd, c)
	dj = base.I64_rotl(da^di, a)
	dk = base.I64_rotl(de^cK, d)
	dl = dk + l + cT
	dm = base.I64_rotl(dl^cB, a)
	dn = c0 + dm
	do = base.I64_rotl(dn^dk, b)
	dp = p + dl + do
	dq = base.I64_rotl(dp^dm, c)
	dr = dq + dn
	ds = dj + dr
	dt = base.I64_rotl(ds^c9, b)
	du = h + da + dt
	dv = base.I64_rotl(cY^cN, c)
	dw = dv + cW
	dx = base.I64_rotl(dw^cX, d)
	dy = dh + i + dx
	dz = base.I64_rotl(dy^dq, a)
	dA = dz + c8
	dB = base.I64_rotl(dA^dx, b)
	dC = dB + dy + q
	dD = base.I64_rotl(dC^dz, c)
	dE = dD + dA
	dF = base.I64_rotl(dE^dB, d)
	dG = du + dF + o
	dH = base.I64_rotl(dr^do, d)
	dI = c6 + dH + n
	dJ = base.I64_rotl(dI^dv, a)
	dK = di + df
	dL = dJ + dK
	dM = base.I64_rotl(dL^dH, b)
	dN = dI + s + dM
	dO = base.I64_rotl(dN^dJ, c)
	dP = base.I64_rotl(dG^dO, a)
	dQ = base.I64_rotl(dg^dK, d)
	dR = f + (dQ + dp)
	dS = base.I64_rotl(dR^c7, a)
	dT = dS + dw
	dU = base.I64_rotl(dT^dQ, b)
	dV = dR + o + dU
	dW = base.I64_rotl(dV^dS, c)
	dX = dW + dT
	dY = dP + dX
	dZ = base.I64_rotl(dY^dF, b)
	d0 = dG + j + dZ
	d1 = base.I64_rotl(dj^du, c)
	d2 = d1 + ds
	d3 = base.I64_rotl(d2^dt, d)
	d4 = dN + t + d3
	d5 = base.I64_rotl(dW^d4, a)
	d6 = d5 + dE
	d7 = base.I64_rotl(d6^d3, b)
	d8 = d4 + q + d7
	d9 = base.I64_rotl(d8^d5, c)
	ea = d9 + d6
	eb = base.I64_rotl(ea^d7, d)
	ec = d0 + eb + l
	ed = base.I64_rotl(dU^dX, d)
	ee = ed + n + dC
	ef = base.I64_rotl(ee^d1, a)
	eg = dO + dL
	eh = ef + eg
	ei = base.I64_rotl(eh^ed, b)
	ej = ee + i + ei
	ek = base.I64_rotl(ej^ef, c)
	el = base.I64_rotl(ec^ek, a)
	em = base.I64_rotl(eg^dM, d)
	en = f + em + dV
	eo = base.I64_rotl(en^dD, a)
	ep = d2 + eo
	eq = base.I64_rotl(ep^em, b)
	er = en + r + eq
	es = base.I64_rotl(er^eo, c)
	et = es + ep
	eu = el + et
	ev = base.I64_rotl(eu^eb, b)
	ew = g + ec + ev
	ex = base.I64_rotl(ew^el, c)
	ey = ek + eh
	ez = base.I64_rotl(ey^ei, d)
	eA = ez + (er + k)
	eB = base.I64_rotl(d0^dP, c)
	eC = eB + dY
	eD = base.I64_rotl(d9^eA, a)
	eE = eC + eD
	eF = base.I64_rotl(eE^ez, b)
	eG = eA + u + eF
	eH = base.I64_rotl(eG^eD, c)
	eI = eH + eE
	eJ = base.I64_rotl(eI^eF, d)
	eK = base.I64_rotl(dZ^eC, d)
	eL = eK + ej + s
	eM = base.I64_rotl(es^eL, a)
	eN = eM + ea
	eO = base.I64_rotl(eN^eK, b)
	eP = eL + h + eO
	eQ = eJ + q + eP
	eR = base.I64_rotl(ex^eQ, a)
	eS = base.I64_rotl(et^eq, d)
	eT = d8 + eS + v
	eU = base.I64_rotl(eT^eB, a)
	eV = eU + ey
	eW = base.I64_rotl(eV^eS, b)
	eX = p + eT + eW
	eY = base.I64_rotl(eX^eU, c)
	eZ = eY + eV
	e0 = eR + eZ
	e1 = base.I64_rotl(e0^eJ, b)
	e2 = e1 + eQ + k
	e3 = base.I64_rotl(e2^eR, c)
	e4 = e3 + e0
	e5 = base.I64_rotl(e4^e1, d)
	e6 = base.I64_rotl(eW^eZ, d)
	e7 = e6 + eG + s
	e8 = eu + ex
	e9 = base.I64_rotl(eM^eP, c)
	fa = base.I64_rotl(e9^e7, a)
	fb = e8 + fa
	fc = base.I64_rotl(fb^e6, b)
	fd = e7 + o + fc
	fe = e5 + fd + r
	ff = base.I64_rotl(ev^e8, d)
	fg = ff + (eX + n)
	fh = base.I64_rotl(eH^fg, a)
	fi = e9 + eN
	fj = fh + fi
	fk = base.I64_rotl(fj^ff, b)
	fl = fg + u + fk
	fm = base.I64_rotl(fl^fh, c)
	fn = base.I64_rotl(fe^fm, a)
	fo = base.I64_rotl(fi^eO, d)
	fp = fo + h + ew
	fq = base.I64_rotl(eY^fp, a)
	fr = fq + eI
	fs = base.I64_rotl(fr^fo, b)
	ft = fp + l + fs
	fu = base.I64_rotl(ft^fq, c)
	fv = fu + fr
	fw = fn + fv
	fx = base.I64_rotl(fw^e5, b)
	fy = f + fe + fx
	fz = base.I64_rotl(fy^fn, c)
	fA = fz + fw
	fB = base.I64_rotl(fA^fx, d)
	fC = base.I64_rotl(fa^fd, c)
	fD = fC + fb
	fE = base.I64_rotl(fD^fc, d)
	fF = fl + fE + i
	fG = base.I64_rotl(fu^fF, a)
	fH = fG + e4
	fI = base.I64_rotl(fH^fE, b)
	fJ = fF + g + fI
	fK = base.I64_rotl(fJ^fG, c)
	fL = fK + fH
	fM = fm + fj
	fN = base.I64_rotl(fM^fk, d)
	fO = fN + (ft + p)
	fP = base.I64_rotl(e3^fO, a)
	fQ = fP + fD
	fR = base.I64_rotl(fQ^fN, b)
	fS = fR + fO + t
	fT = base.I64_rotl(fS^fP, c)
	fU = base.I64_rotl(fs^fv, d)
	fV = e2 + fU + j
	fW = base.I64_rotl(fV^fC, a)
	fX = fW + fM
	fY = base.I64_rotl(fX^fU, b)
	fZ = fV + v + fY
	f0 = fB + v + fZ
	f1 = base.I64_rotl(fT^f0, a)
	f2 = fL + f1
	f3 = base.I64_rotl(fB^f2, b)
	f4 = f3 + g + f0
	f5 = base.I64_rotl(f1^f4, c)
	f6 = f2 + f5
	f7 = base.I64_rotl(f3^f6, d)
	f8 = base.I64_rotl(fW^fZ, c)
	f9 = f8 + fX
	ga = base.I64_rotl(f9^fY, d)
	gb = i + ga + fS
	gc = base.I64_rotl(fK^gb, a)
	gd = fA + gc
	ge = base.I64_rotl(ga^gd, b)
	gf = ge + o + gb
	gg = base.I64_rotl(gc^gf, c)
	gh = gd + gg
	gi = fT + fQ
	gj = base.I64_rotl(gi^fR, d)
	gk = gj + (fJ + u)
	gl = base.I64_rotl(gk^fz, a)
	gm = f9 + gl
	gn = base.I64_rotl(gm^gj, b)
	gp = gn + f + gk
	gq = base.I64_rotl(gl^gp, c)
	gr = base.I64_rotl(fI^fL, d)
	gs = gr + p + fy
	gt = base.I64_rotl(f8^gs, a)
	gu = gi + gt
	gv = base.I64_rotl(gr^gu, b)
	gw = gv + j + gs
	gx = gw + (f7 + s)
	gy = base.I64_rotl(gq^gx, a)
	gz = gh + gy
	gA = base.I64_rotl(f7^gz, b)
	gB = gA + l + gx
	gC = base.I64_rotl(gy^gB, c)
	gD = gz + gC
	gE = base.I64_rotl(gA^gD, d)
	gF = base.I64_rotl(gt^gw, c)
	gG = gu + gF
	gH = base.I64_rotl(gv^gG, d)
	gI = q + gH + gp
	gJ = base.I64_rotl(gg^gI, a)
	gK = f6 + gJ
	gL = base.I64_rotl(gH^gK, b)
	gM = gL + r + gI
	gN = base.I64_rotl(gJ^gM, c)
	gO = gK + gN
	gP = gm + gq
	gQ = base.I64_rotl(gn^gP, d)
	gR = h + gQ + gf
	gS = base.I64_rotl(f5^gR, a)
	gT = gG + gS
	gU = base.I64_rotl(gQ^gT, b)
	gV = gU + k + gR
	gW = base.I64_rotl(gS^gV, c)
	gX = base.I64_rotl(ge^gh, d)
	gY = gX + t + f4
	gZ = base.I64_rotl(gF^gY, a)
	g0 = gP + gZ
	g1 = base.I64_rotl(gX^g0, b)
	g2 = g1 + n + gY
	g3 = g2 + (gE + u)
	g4 = base.I64_rotl(gW^g3, a)
	g5 = gO + g4
	g6 = base.I64_rotl(gE^g5, b)
	g7 = g6 + p + g3
	g8 = base.I64_rotl(g4^g7, c)
	g9 = g5 + g8
	ha = base.I64_rotl(g6^g9, d)
	hb = base.I64_rotl(g2^gZ, c)
	hc = g0 + hb
	hd = base.I64_rotl(g1^hc, d)
	he = l + hd + gV
	hf = base.I64_rotl(gN^he, a)
	hg = gD + hf
	hh = base.I64_rotl(hd^hg, b)
	hi = hh + t + he
	hj = base.I64_rotl(hf^hi, c)
	hk = hg + hj
	hl = gT + gW
	hm = base.I64_rotl(gU^hl, d)
	hn = hm + g + gM
	ho = base.I64_rotl(gC^hn, a)
	hp = hc + ho
	hq = base.I64_rotl(hm^hp, b)
	hr = hq + k + hn
	hs = base.I64_rotl(ho^hr, c)
	ht = base.I64_rotl(gL^gO, d)
	hu = ht + r + gB
	hv = base.I64_rotl(hb^hu, a)
	hw = hl + hv
	hx = base.I64_rotl(ht^hw, b)
	hy = hx + v + hu
	hz = hy + (ha + j)
	hA = base.I64_rotl(hs^hz, a)
	hB = hk + hA
	hC = base.I64_rotl(ha^hB, b)
	hD = hC + i + hz
	hE = base.I64_rotl(hA^hD, c)
	hF = hB + hE
	hG = base.I64_rotl(hC^hF, d)
	hH = base.I64_rotl(hv^hy, c)
	hI = hw + hH
	hJ = base.I64_rotl(hx^hI, d)
	hK = f + hJ + hr
	hL = base.I64_rotl(hj^hK, a)
	hM = g9 + hL
	hN = base.I64_rotl(hJ^hM, b)
	hO = hN + q + hK
	hP = base.I64_rotl(hL^hO, c)
	hQ = hM + hP
	hR = hp + hs
	hS = base.I64_rotl(hq^hR, d)
	hT = n + hS + hi
	hU = base.I64_rotl(g8^hT, a)
	hV = hI + hU
	hW = base.I64_rotl(hS^hV, b)
	hX = hW + o + hT
	hY = base.I64_rotl(hU^hX, c)
	hZ = base.I64_rotl(hh^hk, d)
	h0 = hZ + h + g7
	h1 = base.I64_rotl(hH^h0, a)
	h2 = hR + h1
	h3 = base.I64_rotl(hZ^h2, b)
	h4 = h3 + s + h0
	h5 = h4 + (hG + k)
	h6 = base.I64_rotl(hY^h5, a)
	h7 = hQ + h6
	h8 = base.I64_rotl(hG^h7, b)
	h9 = h8 + l + h5
	ia = base.I64_rotl(h6^h9, c)
	ib = h7 + ia
	ic = base.I64_rotl(h8^ib, d)
	id = base.I64_rotl(h4^h1, c)
	ie = h2 + id
	ig = base.I64_rotl(h3^ie, d)
	ih = q + ig + hX
	ii = base.I64_rotl(hP^ih, a)
	ij = hF + ii
	ik = base.I64_rotl(ig^ij, b)
	il = ik + h + ih
	im = base.I64_rotl(ii^il, c)
	in = ij + im
	io = hV + hY
	ip = base.I64_rotl(hW^io, d)
	iq = ip + s + hO
	ir = base.I64_rotl(hE^iq, a)
	is = ie + ir
	it = base.I64_rotl(ip^is, b)
	iu = it + j + iq
	iv = base.I64_rotl(ir^iu, c)
	iw = base.I64_rotl(hN^hQ, d)
	ix = iw + v + hD
	iy = base.I64_rotl(id^ix, a)
	iz = io + iy
	iA = base.I64_rotl(iw^iz, b)
	iB = iA + t + ix
	iC = iB + (ic + g)
	iD = base.I64_rotl(iv^iC, a)
	iE = in + iD
	iF = base.I64_rotl(ic^iE, b)
	iG = iF + r + iC
	iH = base.I64_rotl(iD^iG, c)
	iI = iE + iH
	iJ = base.I64_rotl(iF^iI, d)
	iK = base.I64_rotl(iy^iB, c)
	iL = iz + iK
	iM = base.I64_rotl(iA^iL, d)
	iN = u + iM + iu
	iO = base.I64_rotl(im^iN, a)
	iP = ib + iO
	iQ = base.I64_rotl(iM^iP, b)
	iR = iQ + n + iN
	iS = base.I64_rotl(iO^iR, c)
	iT = iP + iS
	iU = is + iv
	iV = base.I64_rotl(it^iU, d)
	iW = o + iV + il
	iX = base.I64_rotl(ia^iW, a)
	iY = iL + iX
	iZ = base.I64_rotl(iV^iY, b)
	i0 = iZ + f + iW
	i1 = base.I64_rotl(iX^i0, c)
	i2 = base.I64_rotl(ik^in, d)
	i3 = i2 + p + h9
	i4 = base.I64_rotl(iK^i3, a)
	i5 = iU + i4
	i6 = base.I64_rotl(i2^i5, b)
	i7 = i6 + i + i3
	i8 = i7 + (iJ + r)
	i9 = base.I64_rotl(i1^i8, a)
	ja = iT + i9
	jb = base.I64_rotl(iJ^ja, b)
	jc = jb + s + i8
	jd = base.I64_rotl(i9^jc, c)
	je = ja + jd
	jf = base.I64_rotl(jb^je, d)
	jg = base.I64_rotl(i7^i4, c)
	jh = i5 + jg
	ji = base.I64_rotl(i6^jh, d)
	jj = p + ji + i0
	jk = base.I64_rotl(iS^jj, a)
	jl = iI + jk
	jm = base.I64_rotl(ji^jl, b)
	jn = jm + f + jj
	jo = base.I64_rotl(jk^jn, c)
	jp = jl + jo
	jq = iY + i1
	jr = base.I64_rotl(iZ^jq, d)
	js = jr + o + iR
	jt = base.I64_rotl(iH^js, a)
	ju = jh + jt
	jv = base.I64_rotl(jr^ju, b)
	jw = jv + n + js
	jx = base.I64_rotl(jt^jw, c)
	jy = base.I64_rotl(iQ^iT, d)
	jz = jy + h + iG
	jA = base.I64_rotl(jg^jz, a)
	jB = jq + jA
	jC = base.I64_rotl(jy^jB, b)
	jD = jC + i + jz
	jE = jD + (jf + t)
	jF = base.I64_rotl(jx^jE, a)
	jG = jp + jF
	jH = base.I64_rotl(jf^jG, b)
	jI = jH + v + jE
	jJ = base.I64_rotl(jF^jI, c)
	jK = jG + jJ
	jL = base.I64_rotl(jH^jK, d)
	jM = base.I64_rotl(jA^jD, c)
	jN = jB + jM
	jO = base.I64_rotl(jC^jN, d)
	jP = j + jO + jw
	jQ = base.I64_rotl(jo^jP, a)
	jR = je + jQ
	jS = base.I64_rotl(jO^jR, b)
	jT = jS + k + jP
	jU = base.I64_rotl(jQ^jT, c)
	jV = jR + jU
	jW = ju + jx
	jX = base.I64_rotl(jv^jW, d)
	jY = g + jX + jn
	jZ = base.I64_rotl(jd^jY, a)
	j0 = jN + jZ
	j1 = base.I64_rotl(jX^j0, b)
	j2 = j1 + q + jY
	j3 = base.I64_rotl(jZ^j2, c)
	j4 = base.I64_rotl(jm^jp, d)
	j5 = j4 + l + jc
	j6 = base.I64_rotl(jM^j5, a)
	j7 = jW + j6
	j8 = base.I64_rotl(j4^j7, b)
	j9 = j8 + u + j5
	ka = j9 + (jL + i)
	kb = base.I64_rotl(j3^ka, a)
	kc = jV + kb
	kd = base.I64_rotl(jL^kc, b)
	ke = kd + f + ka
	kf = base.I64_rotl(kb^ke, c)
	kg = kc + kf
	kh = base.I64_rotl(kd^kg, d)
	ki = base.I64_rotl(j9^j6, c)
	kj = j7 + ki
	kk = base.I64_rotl(j8^kj, d)
	kl = s + kk + j2
	km = base.I64_rotl(jU^kl, a)
	kn = jK + km
	ko = base.I64_rotl(kk^kn, b)
	kp = ko + r + kl
	kq = base.I64_rotl(km^kp, c)
	kr = kn + kq
	ks = j0 + j3
	kt = base.I64_rotl(j1^ks, d)
	ku = kt + q + jT
	kv = base.I64_rotl(jJ^ku, a)
	kw = kj + kv
	kx = base.I64_rotl(kt^kw, b)
	ky = kx + p + ku
	kz = base.I64_rotl(kv^ky, c)
	kA = base.I64_rotl(jS^jV, d)
	kB = kA + n + jI
	kC = base.I64_rotl(ki^kB, a)
	kD = ks + kC
	kE = base.I64_rotl(kA^kD, b)
	kF = kE + l + kB
	kG = kF + (kh + o)
	kH = base.I64_rotl(kz^kG, a)
	kI = kr + kH
	kJ = base.I64_rotl(kh^kI, b)
	kK = kJ + k + kG
	kL = base.I64_rotl(kH^kK, c)
	kM = kI + kL
	kN = base.I64_rotl(kJ^kM, d)
	kO = base.I64_rotl(kC^kF, c)
	kP = kD + kO
	kQ = base.I64_rotl(kE^kP, d)
	kR = h + kQ + ky
	kS = base.I64_rotl(kq^kR, a)
	kT = kg + kS
	kU = base.I64_rotl(kQ^kT, b)
	kV = kU + t + kR
	kW = base.I64_rotl(kS^kV, c)
	kX = kT + kW
	kY = kw + kz
	kZ = base.I64_rotl(kx^kY, d)
	k0 = v + kZ + kp
	k1 = base.I64_rotl(kf^k0, a)
	k2 = kP + k1
	k3 = base.I64_rotl(kZ^k2, b)
	k4 = k3 + j + k0
	k5 = base.I64_rotl(k1^k4, c)
	k6 = base.I64_rotl(ko^kr, d)
	k7 = k6 + u + ke
	k8 = base.I64_rotl(kO^k7, a)
	k9 = kY + k8
	la = base.I64_rotl(k6^k9, b)
	lb = la + g + k7
	lc = kN + t + lb
	ld = base.I64_rotl(k5^lc, a)
	le = kX + ld
	lf = base.I64_rotl(kN^le, b)
	lg = lf + j + lc
	lh = base.I64_rotl(ld^lg, c)
	li = le + lh
	lj = base.I64_rotl(lf^li, d)
	lk = base.I64_rotl(k8^lb, c)
	ll = k9 + lk
	lm = base.I64_rotl(la^ll, d)
	ln = g + lm + k4
	lo = base.I64_rotl(kW^ln, a)
	lp = kM + lo
	lq = base.I64_rotl(lp^lm, b)
	lr = lq + s + ln
	ls = base.I64_rotl(lo^lr, c)
	lt = lp + ls
	lu = k2 + k5
	lv = base.I64_rotl(k3^lu, d)
	lw = lv + v + kV
	lx = base.I64_rotl(kL^lw, a)
	ly = lx + ll
	lz = base.I64_rotl(lv^ly, b)
	lA = lz + o + lw
	lB = base.I64_rotl(lx^lA, c)
	lC = base.I64_rotl(kU^kX, d)
	lD = i + lC + kK
	lE = base.I64_rotl(lk^lD, a)
	lF = lu + lE
	lG = base.I64_rotl(lC^lF, b)
	lH = lG + h + lD
	lI = lj + q + lH
	lJ = base.I64_rotl(lB^lI, a)
	lK = lt + lJ
	lL = base.I64_rotl(lj^lK, b)
	lM = lL + n + lI
	lN = base.I64_rotl(lH^lE, c)
	lO = lF + lN
	lP = ly + lB
	lQ = base.I64_rotl(lz^lP, d)
	lR = f + lQ + lr
	lS = base.I64_rotl(lh^lR, a)
	lT = lO + lS
	lU = base.I64_rotl(lQ^lT, b)
	lV = lU + l + lR
	lW = base.I64_rotl(lS^lV, c)
	lX = lT + lW
	*(*int64)(unsafe.Add(e, uint32(C))) = lM ^ N ^ lX
	lY = base.I64_rotl(lG^lO, d)
	lZ = lY + p + lA
	l2 = base.I64_rotl(ls^lZ, a)
	l3 = li + l2
	l4 = base.I64_rotl(lY^l3, b)
	l5 = u + l4 + lZ
	l6 = base.I64_rotl(lt^lq, d)
	l7 = k + l6 + lg
	l8 = base.I64_rotl(lN^l7, a)
	l9 = lP + l8
	ma = base.I64_rotl(l9^l6, b)
	mb = r + ma + l7
	mc = base.I64_rotl(l8^mb, c)
	md = l9 + mc
	*(*int64)(unsafe.Add(e, uint32(l0))) = V ^ l5 ^ md
	mo = *(*int64)(unsafe.Add(e, uint32(w)))
	me = base.I64_rotl(l5^l2, c)
	mf = l3 + me
	*(*int64)(unsafe.Add(e, uint32(w))) = mb ^ mo ^ mf
	mg = base.I64_rotl(lJ^lM, c)
	mp = *(*int64)(unsafe.Add(e, uint32(z)))
	*(*int64)(unsafe.Add(e, uint32(z))) = mg ^ (mp ^ base.I64_rotl(lU^lX, d))
	mq = *(*int64)(unsafe.Add(e, uint32(A)))
	mh = lK + mg
	*(*int64)(unsafe.Add(e, uint32(A))) = lV ^ mq ^ mh
	mr = *(*int64)(unsafe.Add(e, uint32(y)))
	*(*int64)(unsafe.Add(e, uint32(y))) = mr ^ base.I64_rotl(mf^l4, d) ^ mc
	ms = *(*int64)(unsafe.Add(e, uint32(B)))
	*(*int64)(unsafe.Add(e, uint32(B))) = ms ^ base.I64_rotl(md^ma, d) ^ me
	mt = *(*int64)(unsafe.Add(e, uint32(x)))
	*(*int64)(unsafe.Add(e, uint32(x))) = mt ^ base.I64_rotl(lL^mh, d) ^ lW
	return
}
func Fn27664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ho = Fn27723(m, l0, g)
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
	hs = Fn27709(m, l0)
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
	hx = Fn27723(m, l0, d)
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
	l = Fn28044(m, 112)
	a = m.M
	if l == 0 {
		goto bc
	}
	Y = Fn28044(m, 24)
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
	Fn1631(m, l+8)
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
	mq = Fn27720(m, l0, 0, 0)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	if mq < 0 {
		goto f
	}
	n4 = Fn27718(m, l0, d - -64, 4)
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
	Fn27612(m, f)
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
	mw = Fn27677(m, l0)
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
	j = Fn28044(m, 112)
	a = m.M
	if j == 0 {
		goto bD
	}
	W = Fn28044(m, 24)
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
	Fn1631(m, j+8)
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
	Fn27619(m, l2, 14, dj)
	a = m.M
	v = dj
	goto C
bE:
	Fn27619(m, l2, 14, 0)
	a = m.M
	goto bF
bG:
	Fn28045(m, j)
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
	dn = Fn27692(m, l0)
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
	k = Fn28044(m, 112)
	a = m.M
	if k == 0 {
		goto bN
	}
	X = Fn28044(m, 24)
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
	Fn1631(m, k+8)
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
	Fn27619(m, l2, 14, dp)
	a = m.M
	y = dp
	goto E
bO:
	Fn27619(m, l2, 14, 0)
	a = m.M
	goto bP
bQ:
	Fn28045(m, k)
	a = m.M
	y = 0
	goto E
ba:
	if l0 == 0 {
		goto bR
	}
	ds = Fn27692(m, l0)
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
	Fn27619(m, l2, 14, du)
	a = m.M
	f = du
	goto B
bd:
	Fn27619(m, l2, 14, 0)
	a = m.M
	goto be
bf:
	Fn28045(m, l)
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
	hD = Fn27720(m, l0, 0-cx, 2)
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
	mA = Fn27676(m, aA, 0, 0, 18)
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
	u = Fn27725(m, hI)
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
	b = Fn27584(m, hM, cx, 0, z)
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
	dA = Fn27692(m, dz)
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
	Fn27598(m, c)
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
	c = Fn28044(m, 80)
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
	is = Fn27665(m, H, b, u, ah, 9357270)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	if is != 0 {
		goto cQ
	}
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto b
ah:
	iz = Fn27720(m, ah, H, 0)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz < 0 {
		goto df
	}
	d2 = Fn27584(m, ah, 56, d - -64, d+576)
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
	d0 = Fn27692(m, ah)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn28045(m, e)
	a = m.M
	goto dl
dm:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, iI)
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
	Fn28045(m, e)
	a = m.M
	goto c8
dE:
	iN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, iN)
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
	Fn27598(m, c)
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
	Fn28045(m, e)
	a = m.M
	goto dJ
dK:
	iX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, iX)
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
	Fn27598(m, c)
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
	Fn28045(m, e)
	a = m.M
	goto dP
dQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, i4)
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
	Fn27598(m, c)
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
	Fn28045(m, e)
	a = m.M
	goto dV
dW:
	jc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, jc)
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
	Fn28045(m, e)
	a = m.M
	goto dZ
d0:
	jf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn28045(m, jf)
	a = m.M
	goto d1
dA:
	bn = d + 576
	if bn != 0 {
		goto d2
	}
d3:
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	jn = Fn27665(m, cV, b, u, jm, 9357300)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn != 0 {
		goto p
	}
	Fn27598(m, c)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	A = w
	goto h
cV:
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	jU = Fn27720(m, jT, c0, ex)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if jU < 0 {
		goto eu
	}
	ny = Fn27725(m, bH)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	s = Fn28044(m, 20)
	a = m.M
	if s == 0 {
		goto eG
	}
	aD = Fn28044(m, O+1)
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
	jJ = Fn27746(m, s, ep)
	a = m.M
	if jJ != 5 {
		goto eL
	}
	jK = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn28045(m, jK)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn28045(m, jL)
	a = m.M
	Fn28045(m, s)
	a = m.M
	Fn27619(m, bB, 18, 0)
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
	Fn27619(m, bB, 18, em)
	a = m.M
	P = em
	goto l
eD:
	en = 4
	goto aJ
eG:
	eq = 0
	Fn27619(m, bB, 14, eq)
	a = m.M
	P = eq
	goto l
eH:
	Fn28045(m, s)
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
	j1 = Fn27668(m, c, c+16, 16, gE, d+576)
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
	h = Fn28044(m, 104)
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
	Fn27598(m, c)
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
	ev = Fn28044(m, 24)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	bE = Fn28044(m, base.I32_wrap_i64(c3))
	a = m.M
	if bE == 0 {
		aE = bD
		goto s
	}
	eu = Fn28044(m, 24)
	a = m.M
	if eu != 0 {
		Q = eu
		ew = bE
		goto e8
	}
	Fn28045(m, bE)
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
	ey = Fn27692(m, bH)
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
	Fn27598(m, c)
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
	Fn27614(m, j2+bJ)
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
	Fn27598(m, c)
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
	gZ = Fn27725(m, kg)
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
	j5 = Fn27668(m, c, c+16, 16, 65536, d+576)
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
	Fn27614(m, j6+bM)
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
	gR = Fn27606(m, h, j8, i, 0, 0, int32(uint32(j9&4)>>2), d+576)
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
	kx = Fn27720(m, ku, nJ, 0)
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
	nL = Fn27606(m, d - -64, bS, 0, eN, nK, eN, d+576)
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
	Fn27737(m, lb)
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
	Fn27625(m, le)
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
	Fn27737(m, lh)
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
	Fn28045(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
f6:
	Fn27598(m, c)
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
	eH = Fn27692(m, eG)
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
	Fn27598(m, c)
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
	Fn28045(m, i)
	a = m.M
	goto fA
gd:
	km = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn28045(m, km)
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
	fd = 9227060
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
	cp = Fn27727(m, lR, nX, he, d+576, hf, ar, ar, ar, hf, ar, ar)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if cp == 0 {
		goto c
	}
	as = Fn27690(m, cp, 1, 0)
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
	Fn27700(m, fA)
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
	Fn28045(m, c)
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
	ab = Fn28044(m, av)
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
	Fn28045(m, fL)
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
	Fn27598(m, c)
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
	Fn27598(m, c)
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
	eL = Fn27692(m, bS)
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
	Fn27598(m, c)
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
	Fn27737(m, kJ)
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
	Fn27625(m, kM)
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
	Fn27737(m, kP)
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
	Fn28045(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
hd:
	Fn27598(m, c)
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
	eO = Fn28022(m, bT)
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
	Fn27737(m, ly)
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
	Fn27625(m, lB)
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
	Fn27737(m, lE)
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
	Fn28045(m, e7)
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
	k6 = Fn28009(m, k4, k5, eS)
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
	eW = Fn28022(m, bW)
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
	ls = Fn28009(m, lr, e0, b0)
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
	Fn28045(m, e0)
	a = m.M
	Fn28045(m, t)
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
	e6 = Fn28022(m, b1)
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
	Fn27598(m, c)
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
	Fn28045(m, b)
	a = m.M
	goto gg
hU:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, lM)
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
	hg = Fn27718(m, as, d - -64, 512)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if 0 < hg {
		goto aX
	}
	Fn27700(m, as)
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
	lU = Fn27709(m, as)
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
	Fn28045(m, l4)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn28045(m, l5)
	a = m.M
	Fn28045(m, at)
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
	fQ = Fn27738(m, mc, cu, cu, l2)
	a = m.M
	if fQ == cu {
		goto f
	}
	md = *(*int32)(unsafe.Add(a, uint32(f)+92))
	me = Fn27653(m, md, fQ, dc, 8, z)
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
	Fn28045(m, i)
	a = m.M
	goto fi
ij:
	mi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn28045(m, mi)
	a = m.M
	goto ik
e1:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ml == 1 {
		goto il
	}
im:
	Fn28045(m, i)
	a = m.M
	goto e2
il:
	mm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn28045(m, mm)
	a = m.M
	goto im
ce:
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if mn == 1 {
		goto in
	}
io:
	Fn28045(m, b)
	a = m.M
	goto cf
in:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, mo)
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
