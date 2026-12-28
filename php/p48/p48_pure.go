//go:build !arm64 && !amd64

package p48

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p47"
	"math"
	"unsafe"
)

func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var T, fv, b, fw, cn, fx, e, fy, a6, a7, a8, fz, a9, co, cp, ba int32
	var fA, cq, cr, cs, L, fB, fC, fD, bb, fE, ct, cu, fF, cv, F, G int32
	var bc, ay, U, bd, cw, fG, fH, cx, fI, V, cy, fJ, fK, cz, cA, cB int32
	var N, cC, cD, cE, H, fL, fM, cF, cG, cH, cI, fN, az, cJ, fO, be int32
	var fP, fQ, cK, cL, cM, cN, cO, fR, fS, cP, fT, fU, t, cQ, i, aA int32
	var fV, g, fW, bf, aB, W, bg, cR, fX, fY, cS, fZ, X, cT, cU, f0 int32
	var cV, cW, bh, f1, f2, f3, f4, cX, cY, f5, f6, O, f7, Y, f8, bi int32
	var cZ, c0, bj, f9, c1, c2, Z, aa, aC, ga, c3, c4, I, gb, c5, c6 int32
	var gc, gd, c7, bk, aD, bl, ge, gf, c8, bm, gg, gh, c9, gi, gj, gk int32
	var da, gl, gm, gn, gp, gq, gr, db, bn, gs, gt, dc, gu, bo, gv, j int32
	var z, ab, aE, aF, gw, gx, gy, dd, gz, bp, gA, de, gB, gC, df, gD int32
	var dg, gE, bq, o, gF, dh, gG, gH, gI, gJ, br, P, gK, k, A, ac int32
	var aG, aH, gL, gM, gN, di, gO, bs, gP, dj, gQ, gR, dk, gS, dl, gT int32
	var bt, p, gU, dm, gV, gW, dn, gX, gY, gZ, do, g0, g1, g2, g3, ad int32
	var bu, dp, dq, g4, dr, ds, bv, dt, bw, ae, af, bx, g5, g6, du, dv int32
	var dw, aI, aJ, g7, g8, g9, aK, ha, l, B, ag, aL, aM, hb, hc, hd int32
	var dx, he, by, hf, dy, hg, hh, dz, hi, dA, hj, bz, q, hk, dB, hl int32
	var hm, dC, hn, ho, hp, hq, hr, hs, ht, hu, dD, hv, hw, hx, hy, bA int32
	var hz, hA, dE, hB, hC, hD, hE, bB, dF, dG, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, dH, n, aN, hO, hP, dI, hQ, hR, dJ, dK, dL, hS, bC int32
	var dM, hT, hU, hV, hW, hX, hY, J, hZ, h0, dN, h1, h2, h3, h4, dO int32
	var h5, h6, h7, h8, aO, dP, h9, ia, ib, ic, id, ie, ig, aP, ih, bD int32
	var dQ, dR, bE, ii, dS, dT, ah, ai, aQ, ij, dU, dV, u, ik, dW, dX int32
	var il, im, in, dY, bF, aR, aS, aj, dZ, io, bG, ip, aT, d0, d1, bH int32
	var iq, d2, d3, ak, al, aU, ir, d4, d5, v, is, d6, d7, it, iu, iv int32
	var d8, bI, aV, am, C, d9, ea, eb, bJ, iw, bK, ec, ix, iy, iz, iA int32
	var iB, iC, bL, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, ed, iW, ee, bM, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, ef, i6, i7, i8, i9, ja, jb, eg, jc, jd, je, eh, bN int32
	var jf, jg, jh, ji, jj, jk, jl, Q, R, w, ei, jm, ej, h, ek, bO int32
	var el, an, ao, jn, em, jo, en, jp, jq, jr, js, S, jt, ju, jv, jw int32
	var eo, jx, bP, bQ, s, bR, jy, bS, jz, aW, ep, eq, bT, jA, er, es int32
	var ap, aq, aX, jB, et, eu, x, jC, ev, ew, jD, jE, jF, ex, bU, aY int32
	var K, bV, aZ, ar, bW, ey, jG, jH, ez, jI, as, eA, eB, eC, eD, D int32
	var jJ, jK, eE, eF, bX, jL, jM, eG, jN, eH, jO, jP, bY, jQ, jR, eI int32
	var eJ, eK, jS, a0, eL, jT, bZ, jU, jV, eM, eN, jW, eO, eP, jX, eQ int32
	var at, eR, eS, eT, b0, jY, jZ, j0, b1, j1, j2, j3, j4, j5, j6, a1 int32
	var j7, j8, j9, ka, kb, b2, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int32
	var E, km, kn, ko, kp, kq, kr, b3, b4, b5, ks, b6, eU, kt, ku, eV int32
	var kv, kw, kx, eW, ky, kz, y, kA, b7, a2, au, b8, eX, kB, kC, eY int32
	var kD, av, eZ, f, kE, e0, kF, kG, kH, kI, e1, kJ, kK, kL, kM, kN int32
	var e2, kO, kP, kQ, kR, e3, kS, kT, kU, kV, kW, e4, kX, kY, kZ, k0 int32
	var k1, k2, k3, e5, k4, e6, k5, k6, k7, k8, k9, la, lb, lc, ld, r int32
	var le, lf, lg, lh, li, lj, b9, a3, aw, ca, e7, lk, ll, e8, lm, ax int32
	var e9, cb, fa, cc, cd, fb, ln, fc, a4, fd, ce, fe, ff, lo, cf, lp int32
	var cg, ch, ci, fg, lq, lr, fh, ls, lt, fi, lu, lv, fj, fk, fl, lw int32
	var lx, fm, ly, lz, fn, cj, lA, lB, lC, ck, fo, lD, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, lM, fp, lN, fq, cl, lO, fr, fs, lP, ft, fu, lQ int32
	var cm, a5, lR, c, d int32
	var lS, lT, lU, lV, lW int64
	_, _, _, _ = fT, hZ, iB, ka
	T = 0
	fv = m.G0
	b = fv - 176
	m.G0 = b
	fw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b) <= uint32(fw) {
		goto aQ
	}
	e = -1
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch fy - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	default:
	case 6:
		goto aV
	case 7:
		goto aW
	case 8, 12:
		goto aX
	case 10:
		goto aY
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hM = Fn12597(m, hL)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM < 0 {
		c = e
		d = b
		goto b
	}
	dH = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		aO = dH
		goto D
	}
	if l2 == 0 {
		aO = dH
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aN&16 != 0 {
		goto aZ
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if hP == 18 {
		goto W
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if dI == 0 {
		goto W
	}
	if aN&64 != 0 {
		goto E
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if int32(uint32(aN&32)>>5)|base.B2i32(hQ != 13) == 0 {
		goto E
	}
a0:
	Fn12709(m, n, l2)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
X:
	aO = 0
D:
	dP = aO
a1:
	if dP < 0 {
		c = e
		d = b
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ia = Fn12718(m, h9)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	if ia < 0 {
		c = e
		d = b
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ic != 14 {
		c = 0
		d = b
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ie = Fn12586(m, id, 1, 9355080)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	c = ie
	d = b
b:
	m.G0 = d + 176
	return c
aQ:
	cn = 0
	Fn11869(m, cn, 9136863, cn)
	a = m.M
	fx = m.ExcPending
	if fx == 0 {
		c = -1
		d = b
		goto b
	}
a:
	return 0
F:
	Fn11312(m, a5+8)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	c = cm
	d = a5
	goto b
Y:
	Fn1619(m, b+52)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	cm = fu
	a5 = b
	goto F
c:
	fr = -1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lP = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = lP - 1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft
	if ft != 0 {
		cm = fr
		a5 = b
		goto F
	}
	fu = fr
	goto Y
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = 0
	Fn11252(m, b - -64, 8, ei, ei)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ej != 0 {
		goto a2
	}
a3:
	Fn11312(m, b - -64)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if kz == 0 {
		goto a4
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	li = Fn12586(m, lh, 1, 9154849)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li < 0 {
		goto c
	}
a5:
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aw == a3 {
		ax = a3
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if b9 == ca {
		goto a6
	}
	if ca&1 != 0 {
		goto a7
	}
	e7 = ca
a8:
	if e7 != 0 {
		ax = a3
		goto p
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ll = Fn12625(m, lk, b9)
	a = m.M
	if ll == 0 {
		ax = a3
		goto p
	}
	e8 = 1
	lm = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if lm != 0 {
		ax = e8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = b9
	ax = e8
p:
	e9 = ax
a9:
	if e9 == 0 {
		goto Z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fa = 8790727
	if cb == fa {
		goto ba
	}
	if cb == 0 {
		goto bb
	}
	cc = cb
	cd = fa
bc:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if fb != ln {
		goto bd
	}
	fc = 1
	if fb != 0 {
		cc = cc + fc
		cd = cd + fc
		goto bc
	}
	a4 = 1
G:
	if a4 == 0 {
		goto Z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fd == 0 {
		goto aa
	}
	ce = 0
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+60))
	if fe == ce {
		cf = ce
		goto ab
	}
	ff = Fn11325(m, fe, base.I32_rotl(l2, int32(29)))
	a = m.M
	if ff == 0 {
		cf = ce
		goto ab
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ff)))
	cf = lo
ab:
	cg = cf
be:
	if cg == 0 {
		goto aa
	}
	if L != 0 {
		goto bf
	}
	ch = -1
bg:
	ci = cg
bh:
	if L == 0 {
		goto ac
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lq = Fn12586(m, fg, 1, 9355080)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	if lq < 0 {
		goto c
	}
	if l5 < 0 {
		goto ac
	}
	fh = ch
bi:
	ls = Fn12586(m, fg, 2, 9298496)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls < 0 {
		goto c
	}
	fi = fh - 1
	if fi != 0 {
		fh = fi
		goto bi
	}
ac:
	lu = Fn1618(m, l0, b+52, ci, Q, l4, ch, l6)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu < 0 {
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ci)+24))
	if fj != 0 {
		ci = fj
		goto bh
	}
aa:
	if L != 0 {
		goto bj
	}
bk:
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lB = Fn12586(m, lA, 2, 9212657)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if lB < 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fo != 0 {
		goto bl
	}
ad:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lI = Fn12618(m, ck, lH)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if lI < 0 {
		goto c
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lL = Fn12586(m, lK, 1, 9154849)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if lL < 0 {
		goto c
	}
bm:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lN = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = lN - 1
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	cl = 0
	if fq == cl {
		fu = cl
		goto Y
	}
	cm = cl
	a5 = b
	goto F
q:
	ji = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jk = Fn1624(m, jj, b+56)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if jk < 0 {
		goto c
	}
	Q = g
	R = 0
	goto l
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	jc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jc
	if i == 0 {
		goto bn
	}
	jd = Fn27948(m, i, 8873668)
	a = m.M
	if jd == 0 {
		bN = l3
		goto af
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if je != 0 {
		goto bo
	}
	eh = 0
bp:
	bN = eh
af:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jg = Fn1624(m, jf, b+56)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if 0 <= jg {
		Q = bN
		R = 0
		goto l
	}
	goto c
o:
	iZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i1 = Fn1624(m, i0, b+56)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 < 0 {
		goto c
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i4 = Fn12586(m, i3, 8, 9283804)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if i4 < 0 {
		goto c
	}
	ef = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i7 = Fn1621(m, i6, g, ef)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 < 0 {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ja = Fn12586(m, i9, 1, 9286291)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if 0 <= ja {
		Q = g
		R = ef
		goto l
	}
	goto c
ag:
	iY = Fn27948(m, i, g)
	a = m.M
	if iY == 0 {
		goto q
	}
	goto o
ah:
	if i == 0 {
		goto o
	}
	if g == i {
		goto q
	}
	if g != 0 {
		goto ag
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if iX != 0 {
		goto o
	}
	goto q
ai:
	if bM != 0 {
		eg = bM
		goto ae
	}
	goto ah
aj:
	ea = Fn27948(m, C, 8527451)
	a = m.M
	if ea != 0 {
		goto bq
	}
	eb = l6
br:
	if eb != 0 {
		goto c
	}
	if ea != 0 {
		goto bs
	}
	bJ = C
bt:
	if bJ != 0 {
		eg = bJ
		goto ae
	}
	if g != 0 {
		goto bu
	}
	bK = 0
bv:
	ec = Fn27955(m, C)
	a = m.M
	ix = Fn11250(m, b+8, C, ec)
	a = m.M
	if ix != 0 {
		goto bw
	}
	Fn1617(m, b+52, C, 0, g, bK)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	iB = Fn11290(m, b+8, C, ec, b - -64)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	bL = C
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = Fn1624(m, iE, b+56)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if iF < 0 {
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iI = Fn12586(m, iH, 7, 9157049)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI < 0 {
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iL = Fn12618(m, iK, bL)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL < 0 {
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iO = Fn12586(m, iN, 2, 9284093)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	if iO < 0 {
		goto c
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = Fn1621(m, iQ, g, 1)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if iR < 0 {
		goto c
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iU = Fn12586(m, iT, 1, 9286291)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	if iU < 0 {
		goto c
	}
	if i == 0 {
		goto by
	}
	ed = 0
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if iW != 0 {
		goto bz
	}
	ee = ed
bA:
	Q = ee
	R = ed
	goto l
ak:
	io = Fn27955(m, g)
	a = m.M
	bG = 0
	ip = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if g != 0 {
		goto bB
	}
	aT = 9355702
bC:
	d0 = Fn11250(m, ip, aT, io)
	a = m.M
	if d0 == 0 {
		aV = bG
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bH = *(*int32)(unsafe.Add(a, uint32(d1)+20))
	if bH == 0 {
		aV = bG
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(d1)+16))
	d2 = iq + bH<<4
	d3 = bH
	ak = bG
bD:
	al = d2 - 16
	aU = 1 - d3
bE:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(al+8))))
	if ir == 0 {
		goto bF
	}
	v = *(*int32)(unsafe.Add(a, uint32(al)))
	is = Fn27955(m, v)
	a = m.M
	d6 = Fn11250(m, b+8, v, is)
	a = m.M
	if d6 == 0 {
		goto al
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if d7 == aT {
		goto al
	}
	it = Fn27948(m, d7, aT)
	a = m.M
	if it != 0 {
		bI = ak
		goto am
	}
al:
	if aj == v {
		goto bG
	}
	if aj != 0 {
		goto bH
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if iv != 0 {
		goto an
	}
	am = v
H:
	if dZ != 0 {
		bM = am
		goto ai
	}
	C = aj
	d9 = am
	goto aj
ao:
	aj = 0
	dZ = 1
	goto ak
s:
	c = -1
	d = b
	goto b
bI:
	aP = 0
	ih = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bD = 9355702
	dQ = Fn11250(m, ih, bD, aP)
	a = m.M
	if dQ == 0 {
		aR = aP
		goto t
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bE = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	if bE == 0 {
		aR = aP
		goto t
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dR)+16))
	dS = ii + bE<<4
	dT = bE
	ah = aP
bJ:
	ai = dS - 16
	aQ = 1 - dT
bK:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ai+8))))
	if ij == 0 {
		goto bL
	}
	u = *(*int32)(unsafe.Add(a, uint32(ai)))
	ik = Fn27955(m, u)
	a = m.M
	dW = Fn11250(m, b+8, u, ik)
	a = m.M
	if dW == 0 {
		goto ap
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if dX == bD {
		goto ap
	}
	il = Fn27948(m, dX, bD)
	a = m.M
	if il != 0 {
		bF = ah
		goto aq
	}
ap:
	if O == u {
		goto bM
	}
	if O != 0 {
		goto bN
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if in != 0 {
		goto ar
	}
	aS = u
I:
	C = O
	d9 = aS
	goto aj
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if dF == 0 {
		goto as
	}
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if dG == 0 {
		goto as
	}
	hF = Fn12618(m, bB, dG)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF < 0 {
		c = e
		d = b
		goto b
	}
	hH = Fn12586(m, bB, 1, 9158226)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if hH < 0 {
		c = e
		d = b
		goto b
	}
as:
	hJ = Fn1622(m, bB, l2)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	c = hJ
	d = b
	goto b
aU:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hz = Fn12586(m, bA, 9, 9006245)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if hz < 0 {
		c = e
		d = b
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if dE != 0 {
		goto bO
	}
bP:
	hD = Fn12586(m, bA, 3, 9154432)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	c = hD
	d = b
	goto b
aV:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l6 == 0 {
		goto J
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dp = 58
	dq = Fn27947(m, bu, dp)
	a = m.M
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if g4 == dp {
		goto bQ
	}
	dr = 0
bR:
	if dr != 0 {
		c = e
		d = b
		goto b
	}
	ds = 8708488
	bv = 0
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dt == bv {
		aI = ds
		aJ = bv
		goto K
	}
	bw = bu + 1
	ae = ds
	af = dt
bS:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bx == 0 {
		goto bT
	}
	if af == bx {
		goto at
	}
	g5 = Fn27806(m, af)
	a = m.M
	g6 = Fn27806(m, bx)
	a = m.M
	if g5 == g6 {
		goto at
	}
	aI = ae
	aJ = af
K:
	g7 = Fn27806(m, aJ)
	a = m.M
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	g9 = Fn27806(m, g8)
	a = m.M
	if g7-g9 == 0 {
		c = e
		d = b
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if aK == 0 {
		goto J
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ha != 0 {
		goto bU
	}
	dC = aK
bV:
	hn = Fn27963(m, dC, 9154474)
	a = m.M
	if hn == 0 {
		goto J
	}
	c = e
	d = b
	goto b
aW:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l6 == 0 {
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if P == 0 {
		goto L
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if gK != 0 {
		goto bW
	}
bX:
	gW = Fn27963(m, P, 9225761)
	a = m.M
	if gW != 0 {
		c = e
		d = b
		goto b
	}
	dn = Fn27955(m, P)
	a = m.M
	if dn == 0 {
		goto L
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(P+dn-1))))
	if gX == 45 {
		c = e
		d = b
		goto b
	}
L:
	gY = Fn12586(m, br, 4, 9225754)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY < 0 {
		c = e
		d = b
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if do != 0 {
		goto bY
	}
bZ:
	g2 = Fn12586(m, br, 3, 9154651)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	c = g2
	d = b
	goto b
aT:
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l6 == 0 {
		goto M
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if bo == 0 {
		goto M
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if gv == 0 {
		goto M
	}
	j = bo
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	z = b - -64
	if j == 0 {
		goto au
	}
	if z == 0 {
		goto au
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aE = ab & 255
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 <= ab {
		goto b1
	}
	if aF < 2 {
		goto f
	}
	gw = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if -65 < gw {
		goto f
	}
	if uint32(ab) <= 4294967263 {
		goto b2
	}
	if aF == 2 {
		goto f
	}
	gy = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if -65 < gy {
		goto f
	}
	if uint32(ab) <= 4294967279 {
		goto b3
	}
	if uint32(aF) < 4 {
		goto f
	}
	gB = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if -65 < gB {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 4
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	df = aE<<18&1835008 | gC&63<<12
	if uint32(df-1114112) < 4293918720 {
		goto f
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	dg = 63
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	o = gD&dg | gE&dg<<6 | df
N:
	if o < 0 {
		goto s
	}
	if uint32(o) <= 255 {
		goto b4
	}
	if uint32(o) < 55296 {
		goto u
	}
	if uint32(o-57344) < 8190 {
		goto u
	}
	if 1048575 < uint32(o-65536) {
		goto s
	}
u:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dh = j + gF
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if gG != 0 {
		j = dh
		goto b0
	}
M:
	gH = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	gI = Fn1621(m, gu, gH, 0)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	c = gI
	d = b
	goto b
aX:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gj = Fn12597(m, gi)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj < 0 {
		c = e
		d = b
		goto b
	}
	da = b - -64
	base.MemoryCopy(m, da, l2, int32(96))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	gm = Fn12705(m, gl, da)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm < 0 {
		c = e
		d = b
		goto b
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	gq = Fn12718(m, gp)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq < 0 {
		c = e
		d = b
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if db == 0 {
		goto b5
	}
	bn = db
b6:
	gs = Fn1618(m, l0, l1, bn, l3, l4, l5, l6)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs < 0 {
		c = e
		d = b
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	if dc != 0 {
		bn = dc
		goto b6
	}
	c = 0
	d = b
	goto b
aY:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c8 == 0 {
		goto b7
	}
	bm = c8
b8:
	gg = Fn1618(m, l0, l1, bm, l3, l4, l5, l6)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg < 0 {
		goto b9
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	if c9 != 0 {
		bm = c9
		goto b8
	}
	c = 0
	d = b
	goto b
aR:
	if l6 != 0 {
		goto ca
	}
cb:
	if l5 < 0 {
		L = T
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cp == 0 {
		L = T
		goto O
	}
	ba = cp
cc:
	fA = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cq = fA - 6
	cr = base.B2i32(uint32(cq) < 4294967293)
	if 4294967292 < uint32(cq) {
		L = cr
		goto O
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	if cs != 0 {
		ba = cs
		goto cc
	}
	L = cr
O:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fC = Fn12586(m, fB, 1, 9155420)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC < 0 {
		c = -1
		d = b
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = fE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	ct = 8
	cu = 0
	Fn11252(m, b+ct, ct, cu, cu)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if cv != 0 {
		goto cd
	}
	i = T
ce:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if aA != 0 {
		goto cf
	}
	g = T
cg:
	if l3 != g {
		goto ch
	}
ci:
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = 0
	W = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if W == aB {
		X = aB
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if bf == bg {
		goto cj
	}
	if bg&1 != 0 {
		goto ck
	}
	cR = bg
cl:
	if cR != 0 {
		X = aB
		goto v
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fY = Fn12625(m, fX, bf)
	a = m.M
	if fY == 0 {
		X = aB
		goto v
	}
	cS = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if fZ != 0 {
		X = cS
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bf
	X = cS
v:
	cT = X
cm:
	if cT == 0 {
		goto cn
	}
	cV = 8708488
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = Fn12618(m, bh, cV)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 < 0 {
		goto c
	}
	f3 = Fn12586(m, bh, 1, 9158226)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 < 0 {
		goto c
	}
	cX = bh
	cY = cW
co:
	f5 = Fn12618(m, cX, cY)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 < 0 {
		goto c
	}
	Q = l3
	R = base.B2i32(i != 0)
	goto l
ca:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 == 0 {
		goto cp
	}
	a7 = 1
	a8 = Fn12257(m, a6, -1, a7)
	a = m.M
	if a8 == 0 {
		a9 = a7
		goto av
	}
	if a6 == a8 {
		a9 = a7
		goto av
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = base.B2i32(fz&255 != 0)
av:
	co = a9
cq:
	if co != 0 {
		c = e
		d = b
		goto b
	}
	goto cb
cp:
	co = -1
	goto cq
cd:
	F = cv
	G = T
cr:
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = 0
	U = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if U == ay {
		V = ay
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if bc == bd {
		goto cs
	}
	if bd&1 != 0 {
		goto ct
	}
	cw = bd
cu:
	if cw != 0 {
		V = ay
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fH = Fn12625(m, fG, bc)
	a = m.M
	if fH == 0 {
		V = ay
		goto w
	}
	cx = 1
	fI = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fI != 0 {
		V = cx
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bc
	V = cx
w:
	cy = V
cv:
	if cy == 0 {
		t = G
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+36))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	if fK == 0 {
		goto cw
	}
	N = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cC != 0 {
		goto cx
	}
	H = 9355702
cy:
	fL = Fn27948(m, H, 8873668)
	a = m.M
	if fL == 0 {
		t = G
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cF = Fn27955(m, H)
	a = m.M
	cG = Fn11250(m, fM, H, cF)
	a = m.M
	if cG == 0 {
		goto aw
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if cI == 0 {
		goto aw
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	az = fN
	cJ = cI << 4
cz:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(az+8))))
	if fO == 0 {
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if be == N {
		t = G
		goto j
	}
	if be != 0 {
		goto cA
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if fQ == 0 {
		t = G
		goto j
	}
ax:
	cK = 16
	cL = cJ - cK
	if cL != 0 {
		az = az + cK
		cJ = cL
		goto cz
	}
aw:
	cM = 0
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cN != 0 {
		goto cB
	}
	cO = cM
cC:
	Fn1617(m, b+52, N, cM, cO, cF)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = Fn27955(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 13
	if cN != 0 {
		goto cD
	}
	cP = 9355702
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	fT = Fn11290(m, b+8, N, fS, b - -64)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	t = G
j:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if cQ != 0 {
		F = cQ
		G = t
		goto cr
	}
	i = t
	goto ce
cs:
	cy = 1
	goto cv
ct:
	cw = 0
	goto cu
cw:
	cz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cz == 0 {
		goto cF
	}
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+40))
	if cA != 0 {
		goto cG
	}
	cB = 9355702
cH:
	t = cB
	goto j
cF:
	t = 9355702
	goto j
cG:
	cB = cA
	goto cH
cx:
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+40))
	if cD != 0 {
		goto cI
	}
	cE = 9355702
cJ:
	H = cE
	goto cy
cI:
	cE = cD
	goto cJ
cA:
	fP = Fn27948(m, be, N)
	a = m.M
	if fP != 0 {
		goto ax
	}
	t = G
	goto j
cB:
	cO = H
	goto cC
cD:
	cP = H
	goto cE
cf:
	fV = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	g = fV
	goto cg
P:
	if aA != 0 {
		goto cK
	}
cL:
	if g == i {
		goto ah
	}
	if g == 0 {
		goto cM
	}
	if i == 0 {
		goto cN
	}
	gf = Fn27948(m, g, i)
	a = m.M
	if gf != 0 {
		goto ao
	}
	goto ag
ch:
	if l3 == 0 {
		goto P
	}
	if g == 0 {
		goto P
	}
	fW = Fn27948(m, l3, g)
	a = m.M
	if fW != 0 {
		goto P
	}
	goto ci
cj:
	cT = 1
	goto cm
ck:
	cR = 0
	goto cl
cn:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cX = f0
	cY = cU
	goto co
cO:
	if g == 0 {
		goto bI
	}
	aj = O
	dZ = 0
	goto ak
cK:
	O = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if O != 0 {
		goto cO
	}
	goto cL
cM:
	if i == 0 {
		goto o
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if f7 == 0 {
		goto q
	}
	Y = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bi = 9355702
	cZ = Fn11250(m, f8, bi, Y)
	a = m.M
	if cZ == 0 {
		aD = Y
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bj = *(*int32)(unsafe.Add(a, uint32(c0)+20))
	if bj == 0 {
		aD = Y
		goto x
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c0)+16))
	c1 = f9 + bj<<4
	c2 = bj
	Z = Y
cP:
	aa = c1 - 16
	aC = 1 - c2
cQ:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if ga == 0 {
		goto cR
	}
	I = *(*int32)(unsafe.Add(a, uint32(aa)))
	gb = Fn27955(m, I)
	a = m.M
	c5 = Fn11250(m, b+8, I, gb)
	a = m.M
	if c5 == 0 {
		goto ay
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if c6 == bi {
		goto ay
	}
	gc = Fn27948(m, c6, bi)
	a = m.M
	if gc != 0 {
		bk = Z
		goto az
	}
ay:
	if Y == I {
		goto cS
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if gd != 0 {
		goto cT
	}
	bl = I
aA:
	bM = bl
	goto ai
x:
	bl = aD
	goto aA
cU:
	aD = bk
	goto x
cR:
	c3 = 1
	c4 = aC + c3
	if c4 != c3 {
		aa = aa - 16
		aC = c4
		goto cQ
	}
	aD = Z
	goto x
az:
	if aC != 0 {
		c1 = aa
		c2 = 0 - aC
		Z = bk
		goto cP
	}
	goto cU
cS:
	bl = I
	goto aA
cT:
	if Z != 0 {
		goto cV
	}
	c7 = I
cW:
	bk = c7
	goto az
cV:
	c7 = Z
	goto cW
cN:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ge == 0 {
		goto o
	}
	goto ao
b7:
	c = 0
	d = b
	goto b
b9:
	c = e
	d = b
	goto b
b5:
	c = 0
	d = b
	goto b
Q:
	o = bq
	goto N
aB:
	bq = -1
	goto Q
f:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto aB
au:
	if z == 0 {
		goto aB
	}
	goto f
b1:
	if aF <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	o = aE
	goto N
b2:
	if uint32(ab) < 4294967234 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 2
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	o = aE<<6&1984 | gx&63
	goto N
b3:
	*(*int32)(unsafe.Add(a, uint32(z))) = 3
	dd = aE << 12 & 61440
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bp = dd | gz&63<<6
	if uint32(bp) < 2048 {
		goto f
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	de = bp | gA&63
	if uint32(bp) < 55296 {
		bq = de
		goto Q
	}
	if uint32(dd) < 57344 {
		goto f
	}
	bq = de
	goto Q
b4:
	if 31 < uint32(o) {
		goto u
	}
	if 13 < uint32(o) {
		goto s
	}
	if int32(1)<<(uint(o)%32)&9728 != 0 {
		goto u
	}
	goto s
bW:
	k = P
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	A = b - -64
	if k == 0 {
		goto aC
	}
	if A == 0 {
		goto aC
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	aG = ac & 255
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 0 <= ac {
		goto cY
	}
	if aH < 2 {
		goto g
	}
	gL = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	if -65 < gL {
		goto g
	}
	if uint32(ac) <= 4294967263 {
		goto cZ
	}
	if aH == 2 {
		goto g
	}
	gN = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if -65 < gN {
		goto g
	}
	if uint32(ac) <= 4294967279 {
		goto c0
	}
	if uint32(aH) < 4 {
		goto g
	}
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	if -65 < gQ {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 4
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	dk = aG<<18&1835008 | gR&63<<12
	if uint32(dk-1114112) < 4293918720 {
		goto g
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	dl = 63
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	p = gS&dl | gT&dl<<6 | dk
R:
	if p < 0 {
		c = e
		d = b
		goto b
	}
	if uint32(p) <= 255 {
		goto c1
	}
	if uint32(p) < 55296 {
		goto y
	}
	if uint32(p-57344) < 8190 {
		goto y
	}
	if 1048575 < uint32(p-65536) {
		c = e
		d = b
		goto b
	}
y:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dm = k + gU
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if gV != 0 {
		k = dm
		goto cX
	}
	goto bX
S:
	p = bt
	goto R
aD:
	bt = -1
	goto S
g:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	goto aD
aC:
	if A == 0 {
		goto aD
	}
	goto g
cY:
	if aH <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	p = aG
	goto R
cZ:
	if uint32(ac) < 4294967234 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 2
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	p = aG<<6&1984 | gM&63
	goto R
c0:
	*(*int32)(unsafe.Add(a, uint32(A))) = 3
	di = aG << 12 & 61440
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	bs = di | gO&63<<6
	if uint32(bs) < 2048 {
		goto g
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	dj = bs | gP&63
	if uint32(bs) < 55296 {
		bt = dj
		goto S
	}
	if uint32(di) < 57344 {
		goto g
	}
	bt = dj
	goto S
c1:
	if 31 < uint32(p) {
		goto y
	}
	if 13 < uint32(p) {
		c = e
		d = b
		goto b
	}
	if int32(1)<<(uint(p)%32)&9728 != 0 {
		goto y
	}
	c = e
	d = b
	goto b
bY:
	g0 = Fn12618(m, br, do)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 < 0 {
		c = e
		d = b
		goto b
	}
	goto bZ
J:
	ho = Fn12586(m, ad, 2, 9137938)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if ho < 0 {
		c = e
		d = b
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hr = Fn12618(m, ad, hq)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if hr < 0 {
		c = e
		d = b
		goto b
	}
	ht = Fn12586(m, ad, 1, 9298503)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if ht < 0 {
		c = e
		d = b
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if dD != 0 {
		goto c2
	}
c3:
	hx = Fn12586(m, ad, 2, 9154474)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	c = hx
	d = b
	goto b
bQ:
	dr = dq
	goto bR
c4:
	aI = dv
	aJ = bv
	goto K
bT:
	aI = ae
	aJ = af
	goto K
at:
	du = 1
	dv = ae + du
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if dw != 0 {
		bw = bw + du
		ae = dv
		af = dw
		goto bS
	}
	goto c4
bU:
	l = aK
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	B = b - -64
	if l == 0 {
		goto aE
	}
	if B == 0 {
		goto aE
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	aL = ag & 255
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 0 <= ag {
		goto c6
	}
	if aM < 2 {
		goto h
	}
	hb = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if -65 < hb {
		goto h
	}
	if uint32(ag) <= 4294967263 {
		goto c7
	}
	if aM == 2 {
		goto h
	}
	hd = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if -65 < hd {
		goto h
	}
	if uint32(ag) <= 4294967279 {
		goto c8
	}
	if uint32(aM) < 4 {
		goto h
	}
	hg = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	if -65 < hg {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 4
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dz = aL<<18&1835008 | hh&63<<12
	if uint32(dz-1114112) < 4293918720 {
		goto h
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	dA = 63
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	q = hi&dA | hj&dA<<6 | dz
T:
	if q < 0 {
		c = e
		d = b
		goto b
	}
	if uint32(q) <= 255 {
		goto c9
	}
	if uint32(q) < 55296 {
		goto z
	}
	if uint32(q-57344) < 8190 {
		goto z
	}
	if 1048575 < uint32(q-65536) {
		c = e
		d = b
		goto b
	}
z:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = l + hk
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if hl != 0 {
		l = dB
		goto c5
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	dC = hm
	goto bV
U:
	q = bz
	goto T
aF:
	bz = -1
	goto U
h:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto aF
aE:
	if B == 0 {
		goto aF
	}
	goto h
c6:
	if aM <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	q = aL
	goto T
c7:
	if uint32(ag) < 4294967234 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 2
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	q = aL<<6&1984 | hc&63
	goto T
c8:
	*(*int32)(unsafe.Add(a, uint32(B))) = 3
	dx = aL << 12 & 61440
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	by = dx | he&63<<6
	if uint32(by) < 2048 {
		goto h
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	dy = by | hf&63
	if uint32(by) < 55296 {
		bz = dy
		goto U
	}
	if uint32(dx) < 57344 {
		goto h
	}
	bz = dy
	goto U
c9:
	if 31 < uint32(q) {
		goto z
	}
	if 13 < uint32(q) {
		c = e
		d = b
		goto b
	}
	if int32(1)<<(uint(q)%32)&9728 != 0 {
		goto z
	}
	c = e
	d = b
	goto b
c2:
	hv = Fn12618(m, ad, dD)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv < 0 {
		c = e
		d = b
		goto b
	}
	goto c3
bO:
	hB = Fn12618(m, bA, dE)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	if hB < 0 {
		c = e
		d = b
		goto b
	}
	goto bP
aZ:
	Fn12708(m, n, l2)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto X
E:
	Fn12395(m)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if dJ == 0 {
		goto da
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn12698(m, h5, l2, dJ, h6&1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto X
W:
	if aN&64 == 0 {
		goto a0
	}
	goto E
da:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if dL != 0 {
		goto db
	}
	bC = dK
dc:
	if bC != 0 {
		goto dd
	}
	dM = 9080330
de:
	hT = Fn12707(m, n, dM)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT < 0 {
		aO = dK
		goto D
	}
	hV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(n)))
	hX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn12698(m, hV, l2, hW, hX&1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hZ = Fn12597(m, J)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if dN != 0 {
		goto df
	}
dg:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = dO
	dP = dO
	goto a1
db:
	hS = *(*int32)(unsafe.Add(a, uint32(dL)+60))
	bC = hS
	goto dc
dd:
	dM = bC
	goto de
df:
	Fn12184(m, dN)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	Fn12135(m, h2)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h4
	goto dg
t:
	aS = aR
	goto I
dh:
	aR = bF
	goto t
bL:
	dU = 1
	dV = aQ + dU
	if dV != dU {
		ai = ai - 16
		aQ = dV
		goto bK
	}
	aR = ah
	goto t
aq:
	if aQ != 0 {
		dS = ai
		dT = 0 - aQ
		ah = bF
		goto bJ
	}
	goto dh
bM:
	aS = u
	goto I
ar:
	if ah != 0 {
		goto di
	}
	dY = u
dj:
	bF = dY
	goto aq
bN:
	im = Fn27948(m, O, u)
	a = m.M
	if im != 0 {
		goto ar
	}
	aS = u
	goto I
di:
	dY = ah
	goto dj
r:
	am = aV
	goto H
bB:
	aT = g
	goto bC
dk:
	aV = bI
	goto r
bF:
	d4 = 1
	d5 = aU + d4
	if d5 != d4 {
		al = al - 16
		aU = d5
		goto bE
	}
	aV = ak
	goto r
am:
	if aU != 0 {
		d2 = al
		d3 = 0 - aU
		ak = bI
		goto bD
	}
	goto dk
bG:
	am = v
	goto H
an:
	if ak != 0 {
		goto dl
	}
	d8 = v
dm:
	bI = d8
	goto am
bH:
	iu = Fn27948(m, aj, v)
	a = m.M
	if iu != 0 {
		goto an
	}
	am = v
	goto H
dl:
	d8 = ak
	goto dm
bq:
	eb = 0
	goto br
bs:
	bJ = d9
	goto bt
bu:
	iw = Fn27955(m, g)
	a = m.M
	bK = iw
	goto bv
bw:
	iy = Fn1623(m, b+52, b+8, g, bK, l4)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	bL = iy
	goto bx
by:
	Q = l3
	R = 0
	goto l
bz:
	ee = i
	goto bA
bn:
	bN = l3
	goto af
bo:
	eh = i
	goto bp
e:
	Fn11312(m, b - -64)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto c
a2:
	h = ej
dn:
	if l6 != 0 {
		goto do
	}
dp:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bQ == bP {
		E = bP
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if s == 0 {
		E = bP
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	jy = Fn27955(m, s)
	a = m.M
	bS = 0
	jz = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if s != 0 {
		goto dq
	}
	aW = 9355702
dr:
	ep = Fn11250(m, jz, aW, jy)
	a = m.M
	if ep == 0 {
		aY = bS
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bT = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	if bT == 0 {
		aY = bS
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(eq)+16))
	er = jA + bT<<4
	es = bT
	ap = bS
ds:
	aq = er - 16
	aX = 1 - es
dt:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	if jB == 0 {
		goto du
	}
	x = *(*int32)(unsafe.Add(a, uint32(aq)))
	jC = Fn27955(m, x)
	a = m.M
	ev = Fn11250(m, b+8, x, jC)
	a = m.M
	if ev == 0 {
		goto aG
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew == aW {
		goto aG
	}
	jD = Fn27948(m, ew, aW)
	a = m.M
	if jD != 0 {
		bU = ap
		goto aH
	}
aG:
	if bR == x {
		goto dv
	}
	if bR != 0 {
		goto dw
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if jF != 0 {
		goto aI
	}
	K = x
V:
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ar == aZ {
		as = aZ
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if bV == bW {
		goto dx
	}
	if bW&1 != 0 {
		goto dy
	}
	ey = bW
dz:
	if ey != 0 {
		as = aZ
		goto B
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	jH = Fn12625(m, jG, bV)
	a = m.M
	if jH == 0 {
		as = aZ
		goto B
	}
	ez = 1
	jI = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if jI != 0 {
		as = ez
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = bV
	as = ez
B:
	eA = as
dA:
	if eA != 0 {
		goto dB
	}
	if K != 0 {
		E = K
		goto m
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(j0)+12))
	if b1 != 0 {
		goto dC
	}
dD:
	j3 = Fn27955(m, s)
	a = m.M
	j4 = Fn1623(m, b+52, b+8, s, j3, l4)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	b2 = j4
dE:
	kc = Fn12586(m, w, 7, 9157049)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc < 0 {
		goto e
	}
	ke = Fn12618(m, w, b2)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if ke < 0 {
		goto e
	}
	kg = Fn12586(m, w, 2, 9284093)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if kg < 0 {
		goto e
	}
	ki = Fn1621(m, w, s, 1)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki < 0 {
		goto e
	}
	kk = Fn12586(m, w, 1, 9286291)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk < 0 {
		goto e
	}
	E = b2
m:
	km = Fn12586(m, w, 1, 9298503)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km < 0 {
		goto e
	}
	if E != 0 {
		goto dF
	}
dG:
	if l6 == 0 {
		goto aJ
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b3 == 0 {
		goto dH
	}
	b4 = 1
	b5 = Fn12257(m, b3, -1, b4)
	a = m.M
	if b5 == 0 {
		b6 = b4
		goto aK
	}
	if b3 == b5 {
		b6 = b4
		goto aK
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	b6 = base.B2i32(ks&255 != 0)
aK:
	eU = b6
dI:
	if eU != 0 {
		goto e
	}
	kt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ku = Fn27948(m, kt, 8527451)
	a = m.M
	if ku != 0 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if eV == 0 {
		goto e
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if kv == 0 {
		goto e
	}
aJ:
	kw = Fn1622(m, w, h)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if kw < 0 {
		goto e
	}
n:
	eW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if eW != 0 {
		h = eW
		goto dn
	}
	goto a3
do:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if ek != 0 {
		goto dJ
	}
dK:
	el = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = Fn27955(m, el)
	a = m.M
	ao = Fn9485(m, an&-8+24)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ao))) = 94489280513
	em = ao + 16
	if an != 0 {
		goto dL
	}
dM:
	jo = 0
	*(*uint8)(unsafe.Add(a, uint32(an+em))) = uint8(jo)
	S = ao
dN:
	jt = Fn11297(m, b - -64, S)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if jv&64 != 0 {
		goto aL
	}
	jw = *(*int32)(unsafe.Add(a, uint32(S)))
	eo = jw - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	if eo != 0 {
		goto aL
	}
	Fn9438(m, S)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
aL:
	if jt == 0 {
		goto e
	}
	goto dp
dO:
	en = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jp = Fn27955(m, bO)
	a = m.M
	jq = Fn27955(m, en)
	a = m.M
	jr = Fn11779(m, bO, jp, 9355702, 1, en, jq)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	S = jr
	goto dN
dJ:
	bO = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	if bO != 0 {
		goto dO
	}
	goto dK
dL:
	base.MemoryCopy(m, em, el, an)
	goto dM
A:
	K = aY
	goto V
dq:
	aW = s
	goto dr
dP:
	aY = bU
	goto A
du:
	et = 1
	eu = aX + et
	if eu != et {
		aq = aq - 16
		aX = eu
		goto dt
	}
	aY = ap
	goto A
aH:
	if aX != 0 {
		er = aq
		es = 0 - aX
		ap = bU
		goto ds
	}
	goto dP
dv:
	K = x
	goto V
aI:
	if ap != 0 {
		goto dQ
	}
	ex = x
dR:
	bU = ex
	goto aH
dw:
	jE = Fn27948(m, bR, x)
	a = m.M
	if jE != 0 {
		goto aI
	}
	K = x
	goto V
dQ:
	ex = ap
	goto dR
dx:
	eA = 1
	goto dA
dy:
	ey = 0
	goto dz
dB:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eB != 0 {
		goto dS
	}
	D = 9355702
dT:
	jJ = Fn27948(m, D, 8873668)
	a = m.M
	if jJ == 0 {
		goto n
	}
	jK = *(*int32)(unsafe.Add(a, uint32(h)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(jK)+12))
	if R != 0 {
		goto dU
	}
	if eE == 0 {
		goto k
	}
dV:
	eG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jN = Fn27955(m, eG)
	a = m.M
	eH = Fn11250(m, b+8, eG, jN)
	a = m.M
	if eH != 0 {
		goto dW
	}
dX:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jR = Fn27955(m, D)
	a = m.M
	eI = Fn11250(m, jQ, D, jR)
	a = m.M
	if eI == 0 {
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	if eK == 0 {
		goto k
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eJ)+16))
	a0 = jS
	eL = eK << 4
dY:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(a0+8))))
	if jT == 0 {
		goto aM
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if bZ == bY {
		goto n
	}
	if bZ != 0 {
		goto dZ
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if jV == 0 {
		goto n
	}
aM:
	eM = 16
	eN = eL - eM
	if eN != 0 {
		a0 = a0 + eM
		eL = eN
		goto dY
	}
k:
	jW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	eO = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	if eO != 0 {
		goto d0
	}
	at = K
d1:
	if l6 == 0 {
		E = at
		goto m
	}
	eR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eR != 0 {
		goto d2
	}
	b0 = 9355702
d3:
	jY = Fn27948(m, b0, 9212347)
	a = m.M
	if jY == 0 {
		goto e
	}
	if at == 0 {
		E = at
		goto m
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if jZ != 0 {
		E = at
		goto m
	}
	goto e
dS:
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+40))
	if eC != 0 {
		goto d4
	}
	eD = 9355702
d5:
	D = eD
	goto dT
d4:
	eD = eC
	goto d5
dU:
	if eE != 0 {
		goto dV
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if eF == 0 {
		goto aN
	}
	bX = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if bX == D {
		goto k
	}
	if bX == 0 {
		goto aN
	}
	jL = Fn27948(m, bX, D)
	a = m.M
	if jL == 0 {
		goto k
	}
	goto n
aN:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if jM == 0 {
		goto k
	}
	goto n
dW:
	jO = *(*int32)(unsafe.Add(a, uint32(eH)))
	jP = Fn27948(m, jO, D)
	a = m.M
	if jP == 0 {
		goto k
	}
	goto dX
dZ:
	jU = Fn27948(m, bZ, bY)
	a = m.M
	if jU != 0 {
		goto aM
	}
	goto n
d0:
	eP = 8527451
	jX = Fn27948(m, eO, eP)
	a = m.M
	if jX != 0 {
		goto d6
	}
	eQ = eP
d7:
	at = eQ
	goto d1
d6:
	eQ = K
	goto d7
d2:
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+40))
	if eS != 0 {
		goto d8
	}
	eT = 9355702
d9:
	b0 = eT
	goto d3
d8:
	eT = eS
	goto d9
ea:
	j6 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(j6)+12))
	j7 = Fn27955(m, s)
	a = m.M
	Fn1617(m, b+52, a1, 0, s, j7)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = Fn27955(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s
	ka = Fn11290(m, b+8, a1, j9, b+160)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	b2 = a1
	goto dE
dC:
	j1 = Fn27955(m, b1)
	a = m.M
	j2 = Fn11250(m, b+8, b1, j1)
	a = m.M
	if j2 == 0 {
		goto ea
	}
	goto dD
dF:
	ko = Fn12618(m, w, E)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if ko < 0 {
		goto e
	}
	kq = Fn12586(m, w, 1, 9158226)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq < 0 {
		goto e
	}
	goto dG
dH:
	eU = -1
	goto dI
a4:
	y = 0
	kA = *(*int32)(unsafe.Add(a, _consts[4]))
	if kA != 0 {
		r = y
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = 0
	au = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if au == a2 {
		av = a2
		goto C
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if b7 == b8 {
		goto eb
	}
	if b8&1 != 0 {
		goto ec
	}
	eX = b8
ed:
	if eX != 0 {
		av = a2
		goto C
	}
	kB = *(*int32)(unsafe.Add(a, uint32(au)+8))
	kC = Fn12625(m, kB, b7)
	a = m.M
	if kC == 0 {
		av = a2
		goto C
	}
	eY = 1
	kD = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if kD != 0 {
		av = eY
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = b7
	av = eY
C:
	eZ = av
ee:
	if eZ != 0 {
		goto ef
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lc = Fn12586(m, lb, 1, 9215187)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if lc < 0 {
		goto c
	}
	r = 1
i:
	le = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lf = Fn12586(m, le, 1, 9154849)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if lf < 0 {
		goto c
	}
	if r != 0 {
		goto bm
	}
	goto a5
eb:
	eZ = 1
	goto ee
ec:
	eX = 0
	goto ed
ef:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	kE = Fn27955(m, f)
	a = m.M
	switch kE - 2 {
	case 0:
		goto eg
	case 1:
		goto eh
	case 2:
		goto ei
	case 3:
		goto ej
	case 4:
		goto ek
	case 5:
		goto el
	case 6:
		goto em
	default:
		r = y
		goto i
	}
d:
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k9 = Fn12586(m, k8, 2, 9215186)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if 0 <= k9 {
		r = 1
		goto i
	}
	goto c
ek:
	k4 = *(*int32)(unsafe.Add(a, uint32(f)))
	e6 = f + 3
	k5 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if k4^1736009067|(k5^7234919) == 0 {
		goto d
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(f)))
	k7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if k6^1920298867|(k7^6644594) != 0 {
		r = y
		goto i
	}
	goto d
em:
	e5 = f + 8
	lT = int64(*(*uint8)(unsafe.Add(a, uint32(e5))))
	lU = *(*int64)(unsafe.Add(a, uint32(f)))
	if lT|(lU^8389765641417220450) == 0 {
		goto d
	}
	lV = int64(*(*uint8)(unsafe.Add(a, uint32(e5))))
	lW = *(*int64)(unsafe.Add(a, uint32(f)))
	if lV|(lW^7882834719072478573) == 0 {
		goto d
	}
	r = y
	goto i
eh:
	k1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if k1 == 7106403 {
		goto d
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if k2 == 6778217 {
		goto d
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if k3 == 7496311 {
		goto d
	}
	r = y
	goto i
eg:
	e4 = f + 2
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if kX|(kY^29282) == 0 {
		goto d
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if kZ|(k0^29288) == 0 {
		goto d
	}
	r = y
	goto i
ej:
	kN = *(*int32)(unsafe.Add(a, uint32(f)))
	e2 = f + 4
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(e2))))
	if kN^1700949349|(kO^100) == 0 {
		goto d
	}
	kP = *(*int32)(unsafe.Add(a, uint32(f)))
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(e2))))
	if kP^1835102822|(kQ^101) == 0 {
		goto d
	}
	kR = *(*int32)(unsafe.Add(a, uint32(f)))
	e3 = f + 4
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if kR^1970302569|(kS^116) == 0 {
		goto d
	}
	kT = *(*int32)(unsafe.Add(a, uint32(f)))
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if kT^1634886000|(kU^109) == 0 {
		goto d
	}
	kV = *(*int32)(unsafe.Add(a, uint32(f)))
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if kV^1667330676|(kW^107) == 0 {
		goto d
	}
	r = y
	goto i
el:
	lS = *(*int64)(unsafe.Add(a, uint32(f)))
	if lS == 28268948331128674 {
		goto d
	}
	r = y
	goto i
ei:
	e0 = f + 4
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	kG = *(*int32)(unsafe.Add(a, uint32(f)))
	if kF|(kG^1634038369) == 0 {
		goto d
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	kI = *(*int32)(unsafe.Add(a, uint32(f)))
	if kH|(kI^1702060386) == 0 {
		goto d
	}
	e1 = f + 4
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	kK = *(*int32)(unsafe.Add(a, uint32(f)))
	if kJ|(kK^1802398060) == 0 {
		goto d
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	kM = *(*int32)(unsafe.Add(a, uint32(f)))
	if kL|(kM^1635018093) == 0 {
		goto d
	}
	r = y
	goto i
Z:
	lp = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cg = lp
	goto be
a6:
	e9 = 1
	goto a9
a7:
	e7 = 0
	goto a8
ba:
	a4 = 1
	goto G
bb:
	a4 = 0
	goto G
bd:
	a4 = 0
	goto G
bf:
	ch = l5 + 1
	goto bg
bj:
	fk = 0
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lw = Fn12586(m, fl, 1, 9355080)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw < 0 {
		goto aO
	}
	if l5 <= 0 {
		cj = fk
		goto aP
	}
	fm = l5
en:
	ly = Fn12586(m, fl, 2, 9298496)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	if ly < 0 {
		goto aO
	}
	fn = fm - 1
	if fn != 0 {
		fm = fn
		goto en
	}
	cj = fk
aP:
	if cj < 0 {
		goto c
	}
	goto bk
aO:
	cj = -1
	goto aP
bl:
	lD = Fn12618(m, ck, fo)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if lD < 0 {
		goto c
	}
	lF = Fn12586(m, ck, 1, 9158226)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if lF < 0 {
		goto c
	}
	goto ad
	goto ad
}
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c8, b, B, c9, k, da, aV, db, dc, ar, C, dd, aW, D, aX, de int32
	var aY, df, aZ, dg, dh, a0, di, dj, dk, l, dl, dm, n, dn, a1, do int32
	var dp, as, E, dq, a2, F, a3, dr, a4, ds, a5, dt, du, a6, at, a7 int32
	var au, dv, a8, a9, av, ba, aw, dw, bb, dx, G, dy, o, dz, bc, dA int32
	var dB, ax, H, dC, bd, I, be, dD, bf, dE, bg, dF, J, dG, p, dH int32
	var bh, dI, dJ, ay, K, dK, bi, L, bj, dL, bk, dM, bl, dN, j, bm int32
	var dO, bn, dP, dQ, bo, dR, dS, bp, az, N, bq, q, br, bs, bt, bu int32
	var aA, bv, bw, bx, dT, by, f, bz, dU, bA, O, dV, r, dW, bB, dX int32
	var dY, aB, P, dZ, aC, d0, d1, aD, bC, d2, d3, bD, d4, d5, bE, d6 int32
	var d7, bF, Q, d8, s, d9, bG, ea, eb, aE, R, ec, aF, ed, ee, aG int32
	var bH, ef, eg, bI, eh, ei, bJ, ej, bK, ek, el, bL, g, bM, bN, bO int32
	var S, em, t, en, bP, eo, ep, aH, T, eq, aI, bQ, U, bR, er, es int32
	var bS, et, eu, bT, ev, ew, aJ, bU, V, ex, u, ey, bV, ez, eA, aK int32
	var W, eB, aL, eC, X, bW, eD, eE, bX, eF, eG, bY, eH, bZ, eI, b0 int32
	var aM, b1, b2, aN, c, Y, eJ, v, eK, b3, eL, eM, aO, Z, eN, b4 int32
	var aa, b5, eO, b6, eP, b7, eQ, ab, eR, w, eS, b8, eT, eU, aP, ac int32
	var eV, b9, ad, ca, eW, cb, eX, cc, eY, ae, eZ, x, e0, cd, e1, e2 int32
	var aQ, af, e3, ce, ag, cf, e4, cg, e5, ch, e6, ci, cj, ck, aR, cl int32
	var cm, ah, d, ai, e7, y, e8, cn, e9, fa, aS, aj, fb, co, ak, cp int32
	var fc, cq, fd, cr, fe, al, ff, z, fg, cs, fh, fi, aT, am, fj, ct int32
	var an, cu, fk, cv, fl, cw, fm, fn, i, cx, ao, fo, A, fp, cy, fq int32
	var fr, aU, ap, fs, cz, aq, cA, ft, cB, fu, cC, fv, cD, fw, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, e, cT, cU int32
	var cV, cW, cX, cY, cZ, h, c0, c1, c2, c3, fx, c4, fy, fz, fA, fB int32
	var fC, fD, c5, c6, fE, fF, c7, fG, fH, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl int32
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = l2 + c8
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto d
	}
	if B&1 != 0 {
		goto C
	}
	D = B + l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	aX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if de == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aX | 64
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = df & -257
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dg & -33
d:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dh&4 != 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if di == 0 {
		goto F
	}
	Fn11879(m, a0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		goto b
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dl&8 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + l2
b:
	Fn4184(m, b+44, l1, l2, 3175, 3166)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a6 == 0 {
		goto p
	}
	at = a6 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a7 <= 0 {
		goto p
	}
	au = at
H:
	Fn4193(m, au, l1, l2)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	a8 = au + 16
	if uint32(a8) < uint32(at+a7<<4) {
		au = a8
		goto H
	}
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a9 == 0 {
		goto q
	}
	av = a9 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ba == 0 {
		goto q
	}
	aw = av
I:
	Fn4193(m, aw, l1, l2)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bb = aw + 16
	if uint32(bb) < uint32(av+ba<<4) {
		aw = bb
		goto I
	}
q:
	Fn4184(m, b+132, l1, l2, 3176, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if G == 0 {
		goto e
	}
	if G&1 != 0 {
		goto J
	}
	I = G + l2
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = I
	be = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dD == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = be | 64
	bf = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dE & -257
L:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	dF = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dF & -33
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if J == 0 {
		goto f
	}
	if J&1 != 0 {
		goto M
	}
	L = J + l2
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = L
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dL == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bj | 64
	bk = *(*int32)(unsafe.Add(a, uint32(b)+316))
	dM = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dM & -257
O:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+316))
	dN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dN & -33
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if j == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(bm) <= uint32(j) {
		goto P
	}
Q:
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	dP = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if uint32(dP) <= uint32(j) {
		goto R
	}
S:
	bo = j + l2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bo
	Fn4184(m, bo, l1, l2, 3177, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
g:
	Fn4184(m, b+88, l1, l2, 3178, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bp == 0 {
		goto c
	}
	az = bp + l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = az
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		goto c
	}
	bq = 0
	if N != 1 {
		goto T
	}
	bv = bq
U:
	bw = az + bv<<2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = l2 + bx
c:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dT != 0 {
		goto V
	}
W:
	el = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if el == 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bL != 0 {
		goto X
	}
Y:
	g = 4
	bM = 0
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bO = bN + g - 4
	S = *(*int32)(unsafe.Add(a, uint32(bO)))
	if S == 0 {
		aJ = bN
		goto r
	}
	if S&1 != 0 {
		goto aa
	}
	U = l2 + S
	*(*int32)(unsafe.Add(a, uint32(bO))) = U
	bR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if er == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bR | 64
	es = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bS = *(*int32)(unsafe.Add(a, uint32(es+g-4)))
	et = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = et & -257
ac:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bT = *(*int32)(unsafe.Add(a, uint32(eu+g-4)))
	ev = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = ev & -33
	ew = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aJ = ew
r:
	bU = g + aJ
	V = *(*int32)(unsafe.Add(a, uint32(bU)))
	if V == 0 {
		goto s
	}
	if V&1 != 0 {
		goto ad
	}
	X = l2 + V
	*(*int32)(unsafe.Add(a, uint32(bU))) = X
	bW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if eD == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bW | 64
	eE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bX = *(*int32)(unsafe.Add(a, uint32(eE+g)))
	eF = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = eF & -257
af:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bY = *(*int32)(unsafe.Add(a, uint32(eG+g)))
	eH = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = eH & -33
s:
	bZ = bM + 1
	eI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if uint32(bZ) < uint32(eI) {
		g = g + 8
		bM = bZ
		goto Z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b0 == 0 {
		goto t
	}
	aM = b0 + l2
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aM
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b1 == 0 {
		goto t
	}
	b2 = b1
	aN = aM
ag:
	c = b2 + l2
	*(*int32)(unsafe.Add(a, uint32(aN))) = c
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y == 0 {
		goto i
	}
	if Y&1 != 0 {
		goto ah
	}
	aa = l2 + Y
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if eO == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b5 | 64
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	eP = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = eP & -257
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = eQ & -33
i:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab == 0 {
		goto j
	}
	if ab&1 != 0 {
		goto ak
	}
	ad = l2 + ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if eW == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ca | 64
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = eX & -257
am:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = eY & -33
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae == 0 {
		goto k
	}
	if ae&1 != 0 {
		goto an
	}
	ag = l2 + ae
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	cf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if e4 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cf | 64
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = e5 & -257
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = e6 & -33
k:
	ci = aN + 4
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj != 0 {
		b2 = cj
		aN = ci
		goto ag
	}
t:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ck == 0 {
		goto h
	}
	aR = ck + l2
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aR
	cl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cl == 0 {
		goto h
	}
	cm = cl
	ah = aR
aq:
	d = cm + l2
	*(*int32)(unsafe.Add(a, uint32(ah))) = d
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		goto l
	}
	if ai&1 != 0 {
		goto ar
	}
	ak = ai + l2
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	cp = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if fc == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cp | 64
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	fd = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = fd & -257
at:
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	fe = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = fe & -33
l:
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al == 0 {
		goto m
	}
	if al&1 != 0 {
		goto au
	}
	an = al + l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	cu = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if fk == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cu | 64
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = fl & -257
aw:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = fm & -33
m:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fn != 0 {
		goto ax
	}
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if cE != 0 {
		cm = cE
		ah = ah + 4
		goto aq
	}
h:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cF != 0 {
		goto az
	}
aA:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cG != 0 {
		goto aB
	}
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cH != 0 {
		goto aD
	}
aE:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cI != 0 {
		goto aF
	}
aG:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cJ != 0 {
		goto aH
	}
aI:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cK != 0 {
		goto aJ
	}
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cL != 0 {
		goto aL
	}
aM:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cM != 0 {
		goto aN
	}
aO:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cN != 0 {
		goto aP
	}
aQ:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cO != 0 {
		goto aR
	}
aS:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cP != 0 {
		goto aT
	}
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cQ != 0 {
		goto aV
	}
aW:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cR != 0 {
		goto aX
	}
aY:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cS == 0 {
		goto u
	}
	e = cS + l2
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if cT != 0 {
		goto aZ
	}
a0:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cU != 0 {
		goto a1
	}
a2:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cV != 0 {
		goto a3
	}
a4:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cW != 0 {
		goto a5
	}
a6:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cX != 0 {
		goto a7
	}
a8:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cY == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l2 + cY
u:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cZ == 0 {
		goto v
	}
	h = cZ + l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = h
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c0 != 0 {
		goto a9
	}
ba:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c1 != 0 {
		goto bb
	}
bc:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c2 != 0 {
		goto bd
	}
be:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c3 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2 + c3
v:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c4 = fx & -134217857
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if fy == 0 {
		goto bf
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4 | 134217728
	c6 = c5
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c6
bh:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fE != 0 {
		goto bi
	}
bj:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fF&268435456 != 0 {
		goto bk
	}
	c7 = 23221520
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c7
	return
bm:
	Fn4236(m, 0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, gk, -1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn4236(m, 0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, gh, -1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn4236(m, 0)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, ge, -1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn4236(m, 0)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, gb, -1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn4236(m, 0)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, f8, -1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn4236(m, 0)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, f5, -1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn4236(m, 0)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, f2, -1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn4236(m, 0)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, fZ, -1)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn4236(m, 0)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, fW, -1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn4236(m, 0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, fT, -1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn4236(m, 0)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, fQ, -1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn4236(m, 0)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, fN, -1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn4236(m, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, fK, -1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn4236(m, 0)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn12098(m, fH, -1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c9 = *(*int32)(unsafe.Add(a, _consts[7]))
	k = c9 + B&-2
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if da != 0 {
		goto bA
	}
	aV = Fn4238(m, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if k == aV {
		goto bB
	}
	aW = aV
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	goto d
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	goto d
a:
	return
bB:
	dc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ar = dc + 17
	C = Fn4222(m, ar)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if C == 0 {
		goto bz
	}
	if ar != 0 {
		goto bD
	}
bE:
	*(*int64)(unsafe.Add(a, uint32(C))) = 2018634629121
	aW = C
	goto bC
bD:
	base.MemoryCopy(m, C, k, ar)
	goto bE
D:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aX | 320
	goto E
F:
	Fn4210(m, a0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto o
G:
	if l&1 != 0 {
		goto bF
	}
	F = l + l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dr == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a3 | 64
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ds & -257
bH:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dt & -33
	goto b
bF:
	dm = *(*int32)(unsafe.Add(a, _consts[7]))
	n = dm + l&-2
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dn != 0 {
		goto bI
	}
	a1 = Fn4238(m, n)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if n == a1 {
		goto bJ
	}
	a2 = a1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	goto b
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	goto b
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	as = dp + 17
	E = Fn4222(m, as)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if E == 0 {
		goto by
	}
	if as != 0 {
		goto bL
	}
bM:
	*(*int64)(unsafe.Add(a, uint32(E))) = 2018634629121
	a2 = E
	goto bK
bL:
	base.MemoryCopy(m, E, n, as)
	goto bM
bG:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a3 | 320
	goto bH
J:
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	o = dy + G&-2
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dz != 0 {
		goto bN
	}
	bc = Fn4238(m, o)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if o == bc {
		goto bO
	}
	bd = bc
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bd
	goto e
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = o
	goto e
bO:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ax = dB + 17
	H = Fn4222(m, ax)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if H == 0 {
		goto bx
	}
	if ax != 0 {
		goto bQ
	}
bR:
	*(*int64)(unsafe.Add(a, uint32(H))) = 2018634629121
	bd = H
	goto bP
bQ:
	base.MemoryCopy(m, H, o, ax)
	goto bR
K:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = be | 320
	goto L
M:
	dG = *(*int32)(unsafe.Add(a, _consts[7]))
	p = dG + J&-2
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dH != 0 {
		goto bS
	}
	bh = Fn4238(m, p)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if p == bh {
		goto bT
	}
	bi = bh
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bi
	goto f
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = p
	goto f
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ay = dJ + 17
	K = Fn4222(m, ay)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if K == 0 {
		goto bw
	}
	if ay != 0 {
		goto bV
	}
bW:
	*(*int64)(unsafe.Add(a, uint32(K))) = 2018634629121
	bi = K
	goto bU
bV:
	base.MemoryCopy(m, K, p, ay)
	goto bW
N:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bj | 320
	goto O
P:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(j) <= uint32(bm+dO) {
		goto g
	}
	goto Q
R:
	dQ = *(*int32)(unsafe.Add(a, uint32(bn)+132))
	if uint32(j) < uint32(dQ) {
		goto g
	}
	goto S
T:
	q = az
	br = bq
bX:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if bs != 0 {
		goto bY
	}
bZ:
	bt = q + 4
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		goto b0
	}
b1:
	aA = br + 2
	if N&-2 != aA {
		q = q + 8
		br = aA
		goto bX
	}
	if N&1 == 0 {
		goto c
	}
	bv = aA
	goto U
bY:
	*(*int32)(unsafe.Add(a, uint32(q))) = l2 + bs
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(bt))) = l2 + bu
	goto b1
V:
	by = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if by != 0 {
		goto b2
	}
b3:
	f = 4
	bz = 0
b4:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bA = dU + f - 4
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	if O == 0 {
		goto w
	}
	if O&1 != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = l2 + O
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aD = *(*int32)(unsafe.Add(a, uint32(d1+f-4)))
	bC = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if d2 == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bC | 64
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bD = *(*int32)(unsafe.Add(a, uint32(d3+f-4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = d4 & -257
b7:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bE = *(*int32)(unsafe.Add(a, uint32(d5+f-4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = d6 & -33
w:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bF = d7 + f
	Q = *(*int32)(unsafe.Add(a, uint32(bF)))
	if Q == 0 {
		goto x
	}
	if Q&1 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = l2 + Q
	ee = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aG = *(*int32)(unsafe.Add(a, uint32(ee+f)))
	bH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ef == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bH | 64
	eg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bI = *(*int32)(unsafe.Add(a, uint32(eg+f)))
	eh = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = eh & -257
ca:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bJ = *(*int32)(unsafe.Add(a, uint32(ei+f)))
	ej = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = ej & -33
x:
	bK = bz + 1
	ek = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if uint32(bK) < uint32(ek) {
		f = f + 8
		bz = bK
		goto b4
	}
	goto W
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = by + l2
	goto b3
b5:
	dV = *(*int32)(unsafe.Add(a, _consts[7]))
	r = dV + O&-2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dW != 0 {
		goto cb
	}
	bB = Fn4238(m, r)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bB != r {
		aC = bB
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = dY + 17
	P = Fn4222(m, aB)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if P == 0 {
		goto bv
	}
	if aB != 0 {
		goto cc
	}
cd:
	*(*int64)(unsafe.Add(a, uint32(P))) = 2018634629121
	aC = P
y:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(d0+f-4))) = aC
	goto w
cb:
	aC = r
	goto y
cc:
	base.MemoryCopy(m, P, r, aB)
	goto cd
b6:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bC | 320
	goto b7
b8:
	d8 = *(*int32)(unsafe.Add(a, _consts[7]))
	s = d8 + Q&-2
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if d9 != 0 {
		goto ce
	}
	bG = Fn4238(m, s)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if bG != s {
		aF = bG
		goto z
	}
	eb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aE = eb + 17
	R = Fn4222(m, aE)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if R == 0 {
		goto bu
	}
	if aE != 0 {
		goto cf
	}
cg:
	*(*int64)(unsafe.Add(a, uint32(R))) = 2018634629121
	aF = R
z:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(ed+f))) = aF
	goto x
ce:
	aF = s
	goto z
cf:
	base.MemoryCopy(m, R, s, aE)
	goto cg
b9:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bH | 320
	goto ca
X:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bL + l2
	goto Y
aa:
	em = *(*int32)(unsafe.Add(a, _consts[7]))
	t = em + S&-2
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if en != 0 {
		goto ch
	}
	bP = Fn4238(m, t)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if bP != t {
		aI = bP
		goto A
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aH = ep + 17
	T = Fn4222(m, aH)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if T == 0 {
		goto bt
	}
	if aH != 0 {
		goto ci
	}
cj:
	*(*int64)(unsafe.Add(a, uint32(T))) = 2018634629121
	aI = T
A:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bQ+g-4))) = aI
	aJ = bQ
	goto r
ch:
	aI = t
	goto A
ci:
	base.MemoryCopy(m, T, t, aH)
	goto cj
ab:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bR | 320
	goto ac
ad:
	ex = *(*int32)(unsafe.Add(a, _consts[7]))
	u = ex + V&-2
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ey != 0 {
		goto ck
	}
	bV = Fn4238(m, u)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if bV != u {
		aL = bV
		goto B
	}
	eA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aK = eA + 17
	W = Fn4222(m, aK)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if W == 0 {
		goto bs
	}
	if aK != 0 {
		goto cl
	}
cm:
	*(*int64)(unsafe.Add(a, uint32(W))) = 2018634629121
	aL = W
B:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(eC+g))) = aL
	goto s
ck:
	aL = u
	goto B
cl:
	base.MemoryCopy(m, W, u, aK)
	goto cm
ae:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bW | 320
	goto af
ah:
	eJ = *(*int32)(unsafe.Add(a, _consts[7]))
	v = eJ + Y&-2
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if eK != 0 {
		goto cn
	}
	b3 = Fn4238(m, v)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if v == b3 {
		goto co
	}
	b4 = b3
cp:
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	goto i
co:
	eM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aO = eM + 17
	Z = Fn4222(m, aO)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if Z == 0 {
		goto br
	}
	if aO != 0 {
		goto cq
	}
cr:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 2018634629121
	b4 = Z
	goto cp
cq:
	base.MemoryCopy(m, Z, v, aO)
	goto cr
ai:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b5 | 320
	goto aj
ak:
	eR = *(*int32)(unsafe.Add(a, _consts[7]))
	w = eR + ab&-2
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if eS != 0 {
		goto cs
	}
	b8 = Fn4238(m, w)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if w == b8 {
		goto ct
	}
	b9 = b8
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b9
	goto j
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	goto j
ct:
	eU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aP = eU + 17
	ac = Fn4222(m, aP)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if ac == 0 {
		goto bq
	}
	if aP != 0 {
		goto cv
	}
cw:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 2018634629121
	b9 = ac
	goto cu
cv:
	base.MemoryCopy(m, ac, w, aP)
	goto cw
al:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ca | 320
	goto am
an:
	eZ = *(*int32)(unsafe.Add(a, _consts[7]))
	x = eZ + ae&-2
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if e0 != 0 {
		goto cx
	}
	cd = Fn4238(m, x)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if x == cd {
		goto cy
	}
	ce = cd
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce
	goto k
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	goto k
cy:
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aQ = e2 + 17
	af = Fn4222(m, aQ)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if af == 0 {
		goto bp
	}
	if aQ != 0 {
		goto cA
	}
cB:
	*(*int64)(unsafe.Add(a, uint32(af))) = 2018634629121
	ce = af
	goto cz
cA:
	base.MemoryCopy(m, af, x, aQ)
	goto cB
ao:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cf | 320
	goto ap
ar:
	e7 = *(*int32)(unsafe.Add(a, _consts[7]))
	y = e7 + ai&-2
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if e8 != 0 {
		goto cC
	}
	cn = Fn4238(m, y)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if y == cn {
		goto cD
	}
	co = cn
cE:
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	goto l
cC:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	goto l
cD:
	fa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aS = fa + 17
	aj = Fn4222(m, aS)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if aj == 0 {
		goto bo
	}
	if aS != 0 {
		goto cF
	}
cG:
	*(*int64)(unsafe.Add(a, uint32(aj))) = 2018634629121
	co = aj
	goto cE
cF:
	base.MemoryCopy(m, aj, y, aS)
	goto cG
as:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cp | 320
	goto at
au:
	ff = *(*int32)(unsafe.Add(a, _consts[7]))
	z = ff + al&-2
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if fg != 0 {
		goto cH
	}
	cs = Fn4238(m, z)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if z == cs {
		goto cI
	}
	ct = cs
cJ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ct
	goto m
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	goto m
cI:
	fi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aT = fi + 17
	am = Fn4222(m, aT)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if am == 0 {
		goto bn
	}
	if aT != 0 {
		goto cK
	}
cL:
	*(*int64)(unsafe.Add(a, uint32(am))) = 2018634629121
	ct = am
	goto cJ
cK:
	base.MemoryCopy(m, am, z, aT)
	goto cL
av:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cu | 320
	goto aw
ax:
	i = d + 12
	cx = 0
cM:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao == 0 {
		goto n
	}
	if ao&1 != 0 {
		goto cN
	}
	aq = l2 + ao
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	cA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ft == 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cA | 64
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	fu = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = fu & -257
cP:
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	fv = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = fv & -33
n:
	cD = cx + 1
	fw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cD) < uint32(fw) {
		i = i + 4
		cx = cD
		goto cM
	}
	goto ay
cN:
	fo = *(*int32)(unsafe.Add(a, _consts[7]))
	A = fo + ao&-2
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if fp != 0 {
		goto cQ
	}
	cy = Fn4238(m, A)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if A == cy {
		goto cR
	}
	cz = cy
cS:
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	goto n
cQ:
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	goto n
cR:
	fr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aU = fr + 17
	ap = Fn4222(m, aU)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if ap == 0 {
		goto bm
	}
	if aU != 0 {
		goto cT
	}
cU:
	*(*int64)(unsafe.Add(a, uint32(ap))) = 2018634629121
	cz = ap
	goto cS
cT:
	base.MemoryCopy(m, ap, A, aU)
	goto cU
cO:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cA | 320
	goto cP
az:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cF + l2
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG + l2
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cH + l2
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cI + l2
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ + l2
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cK + l2
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL + l2
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cM + l2
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN + l2
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cO + l2
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cP + l2
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cQ + l2
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cR + l2
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2 + cT
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2 + cU
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2 + cV
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2 + cW
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2 + cX
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(h))) = l2 + c0
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2 + c1
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2 + c2
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c4 | 128
	fz = Fn11877(m)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fz
	fB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fB == 0 {
		goto bh
	}
	fC = Fn11877(m)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	c6 = fC
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 3179
	goto bj
bk:
	c7 = 25637616
	goto bl
}
func Fn4199(m *base.Module, l0 int32) {
	a := m.M
	var dF, a6, dG, a7, dH, aa, dI, dJ, x, dK, dL, dM, dN, a8, dO, a9 int32
	var dP, dQ, ba, dR, ab, dS, dT, dU, bb, dV, l, dW, dX, dY, dZ, d0 int32
	var d1, bc, d2, bd, d3, d4, be, d5, ac, d6, d7, d8, bf, d9, b, bg int32
	var bh, ea, bi, eb, bj, bk, T, bl, ec, bm, ed, n, ee, y, bn, ef int32
	var ad, z, eg, eh, ei, ej, ek, bo, el, bp, em, en, bq, eo, ae, ep int32
	var eq, er, br, es, et, eu, bs, bt, ev, bu, ew, bv, bw, af, bx, ex int32
	var ey, by, ez, eA, bz, eB, ag, bA, ah, bB, bC, eC, bD, eD, eE, eF int32
	var ai, bE, c, bF, bG, eG, bH, eH, bI, bJ, U, bK, eI, bL, eJ, o int32
	var eK, p, bM, eL, aj, A, eM, eN, eO, eP, eQ, bN, eR, bO, eS, eT int32
	var bP, eU, ak, eV, eW, eX, bQ, eY, f, bR, eZ, bS, bT, e0, e1, e2 int32
	var e3, e4, bU, al, bV, e5, am, bW, bX, bY, e6, bZ, b0, e7, b1, e8 int32
	var e9, fa, an, fb, fc, fd, b2, fe, b3, ff, fg, b4, b5, d, b6, b7 int32
	var fh, b8, fi, b9, ca, V, cb, fj, cc, fk, q, fl, B, cd, fm, ao int32
	var C, g, fn, fo, fp, fq, fr, ce, fs, cf, ft, fu, cg, fv, ap, fw int32
	var fx, fy, ch, fz, fA, aq, fB, D, fC, fD, fE, fF, ci, fG, cj, fH int32
	var fI, ck, fJ, ar, fK, fL, fM, cl, fN, fO, fP, as, fQ, fR, fS, cm int32
	var fT, cn, fU, at, co, fV, cp, fW, fX, cq, cr, fY, cs, ct, fZ, cu int32
	var f0, f1, cv, f2, cw, f3, f4, cx, f5, f6, cy, f7, f8, au, f9, ga int32
	var gb, cz, gc, gd, av, ge, gf, gg, cA, gh, cB, gi, gj, gk, gl, cC int32
	var aw, r, cD, gm, E, gn, gp, gq, gr, ax, gs, cE, gt, gu, cF, gv int32
	var gw, cG, ay, gx, gy, gz, gA, az, gB, F, gC, G, gD, gE, gF, gG int32
	var aA, gH, cH, gI, gJ, cI, gK, gL, cJ, aB, gM, gN, gO, gP, aC, gQ int32
	var s, cK, cL, gR, gS, gT, cM, aD, t, cN, gU, H, gV, gW, gX, gY int32
	var aE, gZ, cO, g0, g1, cP, g2, g3, cQ, aF, g4, g5, g6, g7, aG, g8 int32
	var I, g9, J, ha, hb, hc, hd, aH, he, cR, hf, hg, cS, hh, hi, cT int32
	var aI, hj, hk, hl, hm, aJ, hn, e, cU, cV, ho, cW, cX, W, h, cY int32
	var u, hp, hq, hr, hs, aK, ht, cZ, hu, hv, c0, hw, hx, c1, aL, hy int32
	var hz, hA, hB, aM, hC, j, hD, hE, v, hF, hG, hH, hI, aN, hJ, c2 int32
	var hK, hL, c3, hM, hN, c4, aO, hO, hP, hQ, hR, aP, hS, k, hT, hU int32
	var w, hV, hW, hX, hY, aQ, hZ, c5, h0, h1, c6, h2, h3, c7, aR, h4 int32
	var h5, h6, h7, aS, h8, i, h9, c8, c9, da, ia, db, ib, aT, dc, dd int32
	var X, de, df, aU, dg, Y, K, ic, id, ie, ig, aV, ih, dh, ii, ij int32
	var di, ik, il, dj, aW, im, in, io, ip, aX, iq, L, N, ir, is, O int32
	var it, iu, iv, iw, aY, ix, dk, iy, iz, dl, iA, iB, dm, aZ, iC, iD int32
	var iE, iF, a0, iG, P, dn, do, iH, a1, dp, Z, dq, Q, iI, iJ, iK int32
	var iL, a2, iM, dr, iN, iO, ds, iP, iQ, iR, dt, a3, iS, iT, iU, iV int32
	var a4, iW, R, du, dv, dw, dx, S, dy, dz, iX, dA, a5, dB, iY, dC int32
	var dD, dE int32
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dF != 2 {
		goto c
	}
	a6 = Fn11325(m, 25543944, base.I32_rotl(l0, int32(29)))
	a = m.M
	if a6 == 0 {
		goto J
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = dG
K:
	if a7 != 0 {
		goto c
	}
	Fn4231(m, l0, l0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+288))
	*(*int32)(unsafe.Add(a, uint32(aa)+288)) = dI + 336
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if dJ&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+264)))
	if dK == 1 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	dP = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if uint32(dP) <= uint32(x) {
		goto M
	}
N:
	ba = Fn4238(m, x)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ba != ab {
		goto O
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dT = Fn4223(m, ab, dS+17)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	dV = *(*int32)(unsafe.Add(a, uint32(bb)+288))
	*(*int32)(unsafe.Add(a, uint32(bb)+288)) = dT + dV
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dW&8 != 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+264)))
	if dY == 1 {
		goto P
	}
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	d3 = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if uint32(d3) <= uint32(l) {
		goto Q
	}
R:
	be = Fn4238(m, l)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if be != ac {
		goto S
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	d7 = Fn4223(m, ac, d6+17)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	d9 = *(*int32)(unsafe.Add(a, uint32(bf)+288))
	*(*int32)(unsafe.Add(a, uint32(bf)+288)) = d7 + d9
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bg&8 != 0 {
		n = b
		goto e
	}
	if b == 0 {
		goto T
	}
	if bg&4 != 0 {
		goto U
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(b) < 9 {
		goto y
	}
	bk = 0 - bj
	if uint32(int32(uint32(bk)>>2)) <= uint32(b) {
		goto y
	}
	T = bk
V:
	if uint32(b) < uint32(int32(uint32(T)>>2)) {
		T = int32(uint32(T) >> 1)
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	ec = *(*int32)(unsafe.Add(a, uint32(bl)+288))
	*(*int32)(unsafe.Add(a, uint32(bl)+288)) = ec + (b*24+T<<2+4)&-8
	n = b
e:
	if n != 0 {
		goto W
	}
X:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ev == 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	ew = *(*int32)(unsafe.Add(a, uint32(bu)+288))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(bu)+288)) = ew + bv<<4
	if bv <= 0 {
		goto z
	}
	bw = 0
	af = bw
	bx = bw
Y:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn4201(m, ex+af)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	by = bx + 1
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if by < ez {
		af = af + 16
		bx = by
		goto Y
	}
z:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if eA == 0 {
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	eB = *(*int32)(unsafe.Add(a, uint32(bz)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(bz)+288)) = eB + ag<<4
	if ag == 0 {
		goto A
	}
	bA = 0
	ah = bA
	bB = ag
	bC = bA
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bD = eC + ah
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bD+8))))
	if eD != 12 {
		goto aa
	}
	ai = bB
ab:
	bE = bC + 1
	if uint32(bE) < uint32(ai) {
		ah = ah + 16
		bB = ai
		bC = bE
		goto Z
	}
A:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bF&8 != 0 {
		o = c
		goto f
	}
	if c == 0 {
		goto ac
	}
	if bF&4 != 0 {
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(c) < 9 {
		goto B
	}
	bJ = 0 - bI
	if uint32(int32(uint32(bJ)>>2)) <= uint32(c) {
		goto B
	}
	U = bJ
ae:
	if uint32(c) < uint32(int32(uint32(U)>>2)) {
		U = int32(uint32(U) >> 1)
		goto ae
	}
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	eI = *(*int32)(unsafe.Add(a, uint32(bK)+288))
	*(*int32)(unsafe.Add(a, uint32(bK)+288)) = eI + (c*24+U<<2+4)&-8
	o = c
f:
	if o != 0 {
		goto af
	}
ag:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b6&8 != 0 {
		q = d
		goto g
	}
	if d == 0 {
		goto ah
	}
	if b6&4 != 0 {
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(d) < 9 {
		goto C
	}
	ca = 0 - b9
	if uint32(int32(uint32(ca)>>2)) <= uint32(d) {
		goto C
	}
	V = ca
aj:
	if uint32(d) < uint32(int32(uint32(V)>>2)) {
		V = int32(uint32(V) >> 1)
		goto aj
	}
	cb = *(*int32)(unsafe.Add(a, _consts[8]))
	fj = *(*int32)(unsafe.Add(a, uint32(cb)+288))
	*(*int32)(unsafe.Add(a, uint32(cb)+288)) = fj + (d*24+V<<2+4)&-8
	q = d
g:
	if q != 0 {
		goto ak
	}
al:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if fZ != 0 {
		goto am
	}
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if cv == 0 {
		goto D
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f2&8 == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	f3 = *(*int32)(unsafe.Add(a, uint32(cw)+288))
	*(*int32)(unsafe.Add(a, uint32(cw)+288)) = f3 + (cv<<2+4)&-8
D:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if f4 != 0 {
		goto ao
	}
ap:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if f6 != 0 {
		goto aq
	}
ar:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if f8&64 != 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if au != 0 {
		goto as
	}
at:
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if gd != 1 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if av == 0 {
		goto E
	}
	ge = *(*int32)(unsafe.Add(a, uint32(av)+12))
	gf = Fn4223(m, av, ge+17)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, _consts[8]))
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+288))
	*(*int32)(unsafe.Add(a, uint32(cA)+288)) = gf + gh
E:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if cB != 0 {
		goto au
	}
av:
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if gj == 0 {
		goto F
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if gk&8 != 0 {
		goto F
	}
	gl = *(*int32)(unsafe.Add(a, _consts[8]))
	cC = 0
	aw = gl
	r = cC
	cD = cC
aw:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	E = *(*int32)(unsafe.Add(a, uint32(gm+r)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+264)))
	if gn == 1 {
		goto ax
	}
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	gt = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if uint32(gt) <= uint32(E) {
		goto ay
	}
az:
	cF = Fn4238(m, E)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	cG = gw + r
	ay = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cF != ay {
		goto aA
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gz = Fn4223(m, ay, gy+17)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	gB = *(*int32)(unsafe.Add(a, uint32(az)+288))
	*(*int32)(unsafe.Add(a, uint32(az)+288)) = gz + gB
	F = az
m:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	G = *(*int32)(unsafe.Add(a, uint32(gC+r+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(F)+264)))
	if gD == 1 {
		goto aB
	}
	cH = *(*int32)(unsafe.Add(a, _consts[5]))
	gI = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if uint32(gI) <= uint32(G) {
		goto aC
	}
aD:
	cI = Fn4238(m, G)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	cJ = gL + r + 4
	aB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cI != aB {
		goto aE
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gO = Fn4223(m, aB, gN+17)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	gQ = *(*int32)(unsafe.Add(a, uint32(aC)+288))
	*(*int32)(unsafe.Add(a, uint32(aC)+288)) = gO + gQ
	s = aC
n:
	cK = cD + 1
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(cK) < uint32(cL) {
		aw = s
		r = r + 8
		cD = cK
		goto aw
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)+288))
	*(*int32)(unsafe.Add(a, uint32(s)+288)) = gR + cL<<3
F:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if gS == 0 {
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, _consts[8]))
	cM = 0
	aD = gT
	t = cM
	cN = cM
aF:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	H = *(*int32)(unsafe.Add(a, uint32(gU+t)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+264)))
	if gV == 1 {
		goto aG
	}
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	g0 = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	if uint32(g0) <= uint32(H) {
		goto aH
	}
aI:
	cP = Fn4238(m, H)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	cQ = g3 + t
	aF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cP != aF {
		goto aJ
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	g6 = Fn4223(m, aF, g5+17)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	g8 = *(*int32)(unsafe.Add(a, uint32(aG)+288))
	*(*int32)(unsafe.Add(a, uint32(aG)+288)) = g6 + g8
	I = aG
o:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	J = *(*int32)(unsafe.Add(a, uint32(g9+t+4)))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(I)+264)))
	if ha == 1 {
		goto aK
	}
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	hf = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if uint32(hf) <= uint32(J) {
		goto aL
	}
aM:
	cS = Fn4238(m, J)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	cT = hi + t + 4
	aI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cS != aI {
		goto aN
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	hl = Fn4223(m, aI, hk+17)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)+288))
	*(*int32)(unsafe.Add(a, uint32(aJ)+288)) = hl + hn
	e = aJ
p:
	cU = cN + 1
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if uint32(cU) < uint32(cV) {
		aD = e
		t = t + 8
		cN = cU
		goto aF
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = ho + cV<<3
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if cW != 0 {
		goto aO
	}
	X = e
aP:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if de == 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if df != 0 {
		goto aQ
	}
	iY = *(*int32)(unsafe.Add(a, uint32(X)+288))
	dC = X
	dD = iY
	dE = 8
aR:
	*(*int32)(unsafe.Add(a, uint32(dC)+288)) = dE + dD
c:
	return
J:
	a7 = 0
	goto K
a:
	return
L:
	dL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dM = Fn4223(m, x, dL+17)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	dO = *(*int32)(unsafe.Add(a, uint32(a8)+288))
	*(*int32)(unsafe.Add(a, uint32(a8)+288)) = dM + dO
	goto l
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(a9)+132))
	if uint32(x) < uint32(dQ) {
		goto l
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	goto l
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d0 = Fn4223(m, l, dZ+17)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+288))
	*(*int32)(unsafe.Add(a, uint32(bc)+288)) = d0 + d2
	goto b
Q:
	d4 = *(*int32)(unsafe.Add(a, uint32(bd)+132))
	if uint32(l) < uint32(d4) {
		goto b
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	goto b
T:
	n = 0
	goto e
U:
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	ea = *(*int32)(unsafe.Add(a, uint32(bh)+288))
	bi = 4
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(bh)+288)) = ea + (b<<(uint(bi)%32)|bi-eb<<2)&-8
	n = b
	goto e
y:
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	ed = *(*int32)(unsafe.Add(a, uint32(bm)+288))
	*(*int32)(unsafe.Add(a, uint32(bm)+288)) = ed + (b*24|4-bj<<2)&-8
	n = b
	goto e
W:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	y = ee
	bn = n * 24
aS:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(y+8))))
	if ef != 0 {
		goto aT
	}
aU:
	bs = 24
	bt = bn - bs
	if bt != 0 {
		y = y + bs
		bn = bt
		goto aS
	}
	goto X
aT:
	ad = y + 20
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	eg = *(*int32)(unsafe.Add(a, _consts[8]))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+264)))
	if eh == 1 {
		goto aV
	}
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	em = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if uint32(em) <= uint32(z) {
		goto aW
	}
aX:
	bq = Fn4238(m, z)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bq != ae {
		goto aY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eq = Fn4223(m, ae, ep+17)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	es = *(*int32)(unsafe.Add(a, uint32(br)+288))
	*(*int32)(unsafe.Add(a, uint32(br)+288)) = eq + es
q:
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn4200(m, et)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto aU
aV:
	ei = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ej = Fn4223(m, z, ei+17)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[8]))
	el = *(*int32)(unsafe.Add(a, uint32(bo)+288))
	*(*int32)(unsafe.Add(a, uint32(bo)+288)) = ej + el
	goto q
aW:
	en = *(*int32)(unsafe.Add(a, uint32(bp)+132))
	if uint32(z) < uint32(en) {
		goto q
	}
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bq
	goto q
aa:
	Fn4201(m, bD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = eF
	goto ab
ac:
	o = 0
	goto f
ad:
	bG = *(*int32)(unsafe.Add(a, _consts[8]))
	eG = *(*int32)(unsafe.Add(a, uint32(bG)+288))
	bH = 4
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(bG)+288)) = eG + (c<<(uint(bH)%32)|bH-eH<<2)&-8
	o = c
	goto f
B:
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	eJ = *(*int32)(unsafe.Add(a, uint32(bL)+288))
	*(*int32)(unsafe.Add(a, uint32(bL)+288)) = eJ + (c*24|4-bI<<2)&-8
	o = c
	goto f
af:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	p = eK
	bM = o * 24
aZ:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if eL == 0 {
		goto d
	}
	aj = p + 20
	A = *(*int32)(unsafe.Add(a, uint32(aj)))
	eM = *(*int32)(unsafe.Add(a, _consts[8]))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+264)))
	if eN == 1 {
		goto a0
	}
	bO = *(*int32)(unsafe.Add(a, _consts[5]))
	eS = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	if uint32(eS) <= uint32(A) {
		goto a1
	}
a2:
	bP = Fn4238(m, A)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bP != ak {
		goto a3
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eW = Fn4223(m, ak, eV+17)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	eY = *(*int32)(unsafe.Add(a, uint32(bQ)+288))
	*(*int32)(unsafe.Add(a, uint32(bQ)+288)) = eW + eY
r:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	bR = Fn11325(m, 25543944, base.I32_rotl(f, int32(29)))
	a = m.M
	if bR == 0 {
		goto a4
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = eZ
a5:
	if bS != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+16)))
	if e0&128 != 0 {
		goto a6
	}
a7:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if e2 == 1 {
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[8]))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+264)))
	if e4 == 0 {
		goto a8
	}
a9:
	Fn4231(m, f, f)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[8]))
	e8 = *(*int32)(unsafe.Add(a, uint32(b1)+288))
	*(*int32)(unsafe.Add(a, uint32(b1)+288)) = e8 + 40
	Fn4201(m, f)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if fa != 1 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if an == 0 {
		goto G
	}
	fb = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fc = Fn4223(m, an, fb+17)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[8]))
	fe = *(*int32)(unsafe.Add(a, uint32(b2)+288))
	*(*int32)(unsafe.Add(a, uint32(b2)+288)) = fc + fe
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if b3 != 0 {
		goto ba
	}
bb:
	Fn4203(m, f+28)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
d:
	b4 = 24
	b5 = bM - b4
	if b5 != 0 {
		p = p + b4
		bM = b5
		goto aZ
	}
	goto ag
a0:
	eO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eP = Fn4223(m, A, eO+17)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
	eR = *(*int32)(unsafe.Add(a, uint32(bN)+288))
	*(*int32)(unsafe.Add(a, uint32(bN)+288)) = eP + eR
	goto r
a1:
	eT = *(*int32)(unsafe.Add(a, uint32(bO)+132))
	if uint32(A) < uint32(eT) {
		goto r
	}
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(aj))) = bP
	goto r
a4:
	bS = 0
	goto a5
a6:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if e1&8 == 0 {
		goto d
	}
	goto a7
a8:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	if al == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bV <= 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = e5
	bW = bV
bc:
	bX = *(*int32)(unsafe.Add(a, uint32(am)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if uint32(bU) < uint32(bY) {
		goto H
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if uint32(bY+e6) <= uint32(bU) {
		goto H
	}
	b0 = 1
bd:
	if b0 != 0 {
		goto d
	}
	goto a9
s:
	b0 = 0
	goto bd
H:
	bZ = bW - 1
	if bZ != 0 {
		am = am + 4
		bW = bZ
		goto bc
	}
	goto s
ba:
	Fn4202(m, b3)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto bb
ah:
	q = 0
	goto g
ai:
	b7 = *(*int32)(unsafe.Add(a, _consts[8]))
	fh = *(*int32)(unsafe.Add(a, uint32(b7)+288))
	b8 = 4
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(b7)+288)) = fh + (d<<(uint(b8)%32)|b8-fi<<2)&-8
	q = d
	goto g
C:
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	fk = *(*int32)(unsafe.Add(a, uint32(cc)+288))
	*(*int32)(unsafe.Add(a, uint32(cc)+288)) = fk + (d*24|4-b9<<2)&-8
	q = d
	goto g
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	B = fl
	cd = q * 24
be:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(B+8))))
	if fm == 0 {
		goto h
	}
	ao = B + 20
	C = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	fn = *(*int32)(unsafe.Add(a, _consts[8]))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+264)))
	if fo == 1 {
		goto bf
	}
	cf = *(*int32)(unsafe.Add(a, _consts[5]))
	ft = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if uint32(ft) <= uint32(C) {
		goto bg
	}
bh:
	cg = Fn4238(m, C)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cg != ap {
		goto bi
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fx = Fn4223(m, ap, fw+17)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, _consts[8]))
	fz = *(*int32)(unsafe.Add(a, uint32(ch)+288))
	*(*int32)(unsafe.Add(a, uint32(ch)+288)) = fx + fz
t:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if fA != l0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	fB = *(*int32)(unsafe.Add(a, uint32(aq)+288))
	*(*int32)(unsafe.Add(a, uint32(aq)+288)) = fB + 40
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+264)))
	if fC == 1 {
		goto bj
	}
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	fH = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	if uint32(fH) <= uint32(D) {
		goto bk
	}
bl:
	ck = Fn4238(m, D)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ck != ar {
		goto bm
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	fL = Fn4223(m, ar, fK+17)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[8]))
	fN = *(*int32)(unsafe.Add(a, uint32(cl)+288))
	*(*int32)(unsafe.Add(a, uint32(cl)+288)) = fL + fN
u:
	Fn4203(m, g+24)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if fP != 1 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if as == 0 {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fR = Fn4223(m, as, fQ+17)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	fT = *(*int32)(unsafe.Add(a, uint32(cm)+288))
	*(*int32)(unsafe.Add(a, uint32(cm)+288)) = fR + fT
I:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cn != 0 {
		goto bn
	}
bo:
	at = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if at == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, _consts[8]))
	fV = *(*int32)(unsafe.Add(a, uint32(co)+288))
	*(*int32)(unsafe.Add(a, uint32(co)+288)) = fV + 8
	cp = *(*int32)(unsafe.Add(a, uint32(at)))
	if cp != 0 {
		goto bp
	}
	cq = at
bq:
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto h
	}
	Fn4200(m, cr)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
h:
	cs = 24
	ct = cd - cs
	if ct != 0 {
		B = B + cs
		cd = ct
		goto be
	}
	goto al
bf:
	fp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fq = Fn4223(m, C, fp+17)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+288))
	*(*int32)(unsafe.Add(a, uint32(ce)+288)) = fq + fs
	goto t
bg:
	fu = *(*int32)(unsafe.Add(a, uint32(cf)+132))
	if uint32(C) < uint32(fu) {
		goto t
	}
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(ao))) = cg
	goto t
bj:
	fD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fE = Fn4223(m, D, fD+17)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	fG = *(*int32)(unsafe.Add(a, uint32(ci)+288))
	*(*int32)(unsafe.Add(a, uint32(ci)+288)) = fE + fG
	goto u
bk:
	fI = *(*int32)(unsafe.Add(a, uint32(cj)+132))
	if uint32(D) < uint32(fI) {
		goto u
	}
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ck
	goto u
bn:
	Fn4202(m, cn)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto bo
bp:
	Fn4200(m, cp)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cq = fX
	goto bq
am:
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	f0 = *(*int32)(unsafe.Add(a, uint32(cu)+288))
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(cu)+288)) = f0 + (f1<<2+4)&-8
	goto an
ao:
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	f5 = *(*int32)(unsafe.Add(a, uint32(cx)+288))
	*(*int32)(unsafe.Add(a, uint32(cx)+288)) = f5 + 24
	goto ap
aq:
	cy = *(*int32)(unsafe.Add(a, _consts[8]))
	f7 = *(*int32)(unsafe.Add(a, uint32(cy)+288))
	*(*int32)(unsafe.Add(a, uint32(cy)+288)) = f7 + 16
	goto ar
as:
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ga = Fn4223(m, au, f9+17)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	gc = *(*int32)(unsafe.Add(a, uint32(cz)+288))
	*(*int32)(unsafe.Add(a, uint32(cz)+288)) = ga + gc
	goto at
au:
	Fn4202(m, cB)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto av
ax:
	gp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gq = Fn4223(m, E, gp+17)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	gs = *(*int32)(unsafe.Add(a, uint32(ax)+288))
	*(*int32)(unsafe.Add(a, uint32(ax)+288)) = gq + gs
	F = ax
	goto m
ay:
	gu = *(*int32)(unsafe.Add(a, uint32(cE)+132))
	if uint32(E) < uint32(gu) {
		F = aw
		goto m
	}
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF
	gx = *(*int32)(unsafe.Add(a, _consts[8]))
	F = gx
	goto m
aB:
	gE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gF = Fn4223(m, G, gE+17)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	gH = *(*int32)(unsafe.Add(a, uint32(aA)+288))
	*(*int32)(unsafe.Add(a, uint32(aA)+288)) = gF + gH
	s = aA
	goto n
aC:
	gJ = *(*int32)(unsafe.Add(a, uint32(cH)+132))
	if uint32(G) < uint32(gJ) {
		s = F
		goto n
	}
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI
	gM = *(*int32)(unsafe.Add(a, _consts[8]))
	s = gM
	goto n
aG:
	gW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gX = Fn4223(m, H, gW+17)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)+288))
	*(*int32)(unsafe.Add(a, uint32(aE)+288)) = gX + gZ
	I = aE
	goto o
aH:
	g1 = *(*int32)(unsafe.Add(a, uint32(cO)+132))
	if uint32(H) < uint32(g1) {
		I = aD
		goto o
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP
	g4 = *(*int32)(unsafe.Add(a, _consts[8]))
	I = g4
	goto o
aK:
	hb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hc = Fn4223(m, J, hb+17)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	he = *(*int32)(unsafe.Add(a, uint32(aH)+288))
	*(*int32)(unsafe.Add(a, uint32(aH)+288)) = hc + he
	e = aH
	goto p
aL:
	hg = *(*int32)(unsafe.Add(a, uint32(cR)+132))
	if uint32(J) < uint32(hg) {
		e = I
		goto p
	}
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(cT))) = cS
	hj = *(*int32)(unsafe.Add(a, _consts[8]))
	e = hj
	goto p
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if cX != 0 {
		goto br
	}
	ib = *(*int32)(unsafe.Add(a, uint32(e)+288))
	aT = e
	dc = ib
	dd = 8
bs:
	*(*int32)(unsafe.Add(a, uint32(aT)+288)) = dd + dc
	X = aT
	goto aP
br:
	W = e
	h = 0
	cY = cX
bt:
	u = *(*int32)(unsafe.Add(a, uint32(cY)))
	if u == 0 {
		j = W
		goto i
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(W)+264)))
	if hp == 1 {
		goto bu
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[5]))
	hu = *(*int32)(unsafe.Add(a, uint32(cZ)+128))
	if uint32(hu) <= uint32(u) {
		goto bv
	}
bw:
	c0 = Fn4238(m, u)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	c1 = *(*int32)(unsafe.Add(a, uint32(hx+h)))
	aL = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c0 != aL {
		goto bx
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	hA = Fn4223(m, aL, hz+17)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	hC = *(*int32)(unsafe.Add(a, uint32(aM)+288))
	*(*int32)(unsafe.Add(a, uint32(aM)+288)) = hA + hC
	j = aM
i:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	hE = *(*int32)(unsafe.Add(a, uint32(hD+h)))
	v = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	if v == 0 {
		k = j
		goto j
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+264)))
	if hF == 1 {
		goto by
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	hK = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if uint32(hK) <= uint32(v) {
		goto bz
	}
bA:
	c3 = Fn4238(m, v)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	c4 = *(*int32)(unsafe.Add(a, uint32(hN+h)))
	aO = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if c3 != aO {
		goto bB
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	hQ = Fn4223(m, aO, hP+17)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	hS = *(*int32)(unsafe.Add(a, uint32(aP)+288))
	*(*int32)(unsafe.Add(a, uint32(aP)+288)) = hQ + hS
	k = aP
j:
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+h)))
	w = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	if w == 0 {
		i = k
		goto k
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+264)))
	if hV == 1 {
		goto bC
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[5]))
	h0 = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if uint32(h0) <= uint32(w) {
		goto bD
	}
bE:
	c6 = Fn4238(m, w)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	c7 = *(*int32)(unsafe.Add(a, uint32(h3+h)))
	aR = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if c6 != aR {
		goto bF
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	h6 = Fn4223(m, aR, h5+17)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	h8 = *(*int32)(unsafe.Add(a, uint32(aS)+288))
	*(*int32)(unsafe.Add(a, uint32(aS)+288)) = h6 + h8
	i = aS
k:
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+288))
	c8 = h9 + 16
	*(*int32)(unsafe.Add(a, uint32(i)+288)) = c8
	c9 = 4
	da = h + c9
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	db = *(*int32)(unsafe.Add(a, uint32(ia+h+c9)))
	if db != 0 {
		W = i
		h = da
		cY = db
		goto bt
	}
	aT = i
	dc = c8
	dd = da&-8 + 8
	goto bs
bu:
	hq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hr = Fn4223(m, u, hq+17)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	ht = *(*int32)(unsafe.Add(a, uint32(aK)+288))
	*(*int32)(unsafe.Add(a, uint32(aK)+288)) = hr + ht
	j = aK
	goto i
bv:
	hv = *(*int32)(unsafe.Add(a, uint32(cZ)+132))
	if uint32(u) < uint32(hv) {
		j = W
		goto i
	}
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0
	hy = *(*int32)(unsafe.Add(a, _consts[8]))
	j = hy
	goto i
by:
	hG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hH = Fn4223(m, v, hG+17)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	hJ = *(*int32)(unsafe.Add(a, uint32(aN)+288))
	*(*int32)(unsafe.Add(a, uint32(aN)+288)) = hH + hJ
	k = aN
	goto j
bz:
	hL = *(*int32)(unsafe.Add(a, uint32(c2)+132))
	if uint32(v) < uint32(hL) {
		k = j
		goto j
	}
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = c3
	hO = *(*int32)(unsafe.Add(a, _consts[8]))
	k = hO
	goto j
bC:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hX = Fn4223(m, w, hW+17)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[8]))
	hZ = *(*int32)(unsafe.Add(a, uint32(aQ)+288))
	*(*int32)(unsafe.Add(a, uint32(aQ)+288)) = hX + hZ
	i = aQ
	goto k
bD:
	h1 = *(*int32)(unsafe.Add(a, uint32(c5)+132))
	if uint32(w) < uint32(h1) {
		i = k
		goto k
	}
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = c6
	h4 = *(*int32)(unsafe.Add(a, _consts[8]))
	i = h4
	goto k
aQ:
	aU = X
	dg = df
	Y = 0
bG:
	K = *(*int32)(unsafe.Add(a, uint32(dg)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+264)))
	if ic == 1 {
		goto bH
	}
	dh = *(*int32)(unsafe.Add(a, _consts[5]))
	ii = *(*int32)(unsafe.Add(a, uint32(dh)+128))
	if uint32(ii) <= uint32(K) {
		goto bI
	}
bJ:
	di = Fn4238(m, K)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	dj = *(*int32)(unsafe.Add(a, uint32(il+Y<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if di != aW {
		goto bK
	}
	in = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	io = Fn4223(m, aW, in+17)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	iq = *(*int32)(unsafe.Add(a, uint32(aX)+288))
	*(*int32)(unsafe.Add(a, uint32(aX)+288)) = io + iq
	L = aX
v:
	N = Y << 2
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	is = *(*int32)(unsafe.Add(a, uint32(N+ir)))
	O = *(*int32)(unsafe.Add(a, uint32(is)+4))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(L)+264)))
	if it == 1 {
		goto bL
	}
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	iy = *(*int32)(unsafe.Add(a, uint32(dk)+128))
	if uint32(iy) <= uint32(O) {
		goto bM
	}
bN:
	dl = Fn4238(m, O)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	dm = *(*int32)(unsafe.Add(a, uint32(iB+N)))
	aZ = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dl != aZ {
		goto bO
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	iE = Fn4223(m, aZ, iD+17)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	iG = *(*int32)(unsafe.Add(a, uint32(a0)+288))
	*(*int32)(unsafe.Add(a, uint32(a0)+288)) = iE + iG
	P = a0
w:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	do = *(*int32)(unsafe.Add(a, uint32(dn+N)))
	iH = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if iH != 0 {
		goto bP
	}
	S = P
	dy = dn
	dz = 16
bQ:
	iX = *(*int32)(unsafe.Add(a, uint32(S)+288))
	dA = dz + iX
	*(*int32)(unsafe.Add(a, uint32(S)+288)) = dA
	a5 = Y + 1
	dB = *(*int32)(unsafe.Add(a, uint32(dy+a5<<2)))
	if dB != 0 {
		aU = S
		dg = dB
		Y = a5
		goto bG
	}
	dC = S
	dD = dA
	dE = a5<<2&-8 + 8
	goto aR
bH:
	id = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ie = Fn4223(m, K, id+17)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[8]))
	ih = *(*int32)(unsafe.Add(a, uint32(aV)+288))
	*(*int32)(unsafe.Add(a, uint32(aV)+288)) = ie + ih
	L = aV
	goto v
bI:
	ij = *(*int32)(unsafe.Add(a, uint32(dh)+132))
	if uint32(K) < uint32(ij) {
		L = aU
		goto v
	}
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(dj))) = di
	im = *(*int32)(unsafe.Add(a, _consts[8]))
	L = im
	goto v
bL:
	iu = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iv = Fn4223(m, O, iu+17)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[8]))
	ix = *(*int32)(unsafe.Add(a, uint32(aY)+288))
	*(*int32)(unsafe.Add(a, uint32(aY)+288)) = iv + ix
	P = aY
	goto w
bM:
	iz = *(*int32)(unsafe.Add(a, uint32(dk)+132))
	if uint32(O) < uint32(iz) {
		P = L
		goto w
	}
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = dl
	iC = *(*int32)(unsafe.Add(a, _consts[8]))
	P = iC
	goto w
bP:
	a1 = P
	dp = do
	Z = 12
	dq = 0
bR:
	Q = *(*int32)(unsafe.Add(a, uint32(dp+Z)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+264)))
	if iI == 1 {
		goto bS
	}
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	iN = *(*int32)(unsafe.Add(a, uint32(dr)+128))
	if uint32(iN) <= uint32(Q) {
		goto bT
	}
bU:
	ds = Fn4238(m, Q)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+N)))
	dt = iR + Z
	a3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if ds != a3 {
		goto bV
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	iU = Fn4223(m, a3, iT+17)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	iW = *(*int32)(unsafe.Add(a, uint32(a4)+288))
	*(*int32)(unsafe.Add(a, uint32(a4)+288)) = iU + iW
	R = a4
x:
	du = dq + 1
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+N)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if uint32(du) < uint32(dx) {
		a1 = R
		dp = dw
		Z = Z + 4
		dq = du
		goto bR
	}
	S = R
	dy = dv
	dz = dx<<2&-8 + 16
	goto bQ
bS:
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iK = Fn4223(m, Q, iJ+17)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	iM = *(*int32)(unsafe.Add(a, uint32(a2)+288))
	*(*int32)(unsafe.Add(a, uint32(a2)+288)) = iK + iM
	R = a2
	goto x
bT:
	iO = *(*int32)(unsafe.Add(a, uint32(dr)+132))
	if uint32(Q) < uint32(iO) {
		R = a1
		goto x
	}
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(dt))) = ds
	iS = *(*int32)(unsafe.Add(a, _consts[8]))
	R = iS
	goto x
}
func Fn9110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, fx, b, cS, x, bv, cT, K, L, g, aU, aV, C, f, bw, cU int32
	var cV, bx, by, cW, aW, cX, N, aX, D, E, F, G, ad, cY, aY, aZ int32
	var a0, a1, cZ, c0, c1, c2, c3, fy, bz, bA, c4, c5, c6, c7, c8, c9 int32
	var da, db, bB, bC, bD, dc, dd, de, fz, df, dg, dh, di, ae, H, U int32
	var a2, af, ag, bE, bF, dj, bG, dk, dl, dm, dn, do, dp, dq, dr, bH int32
	var bI, ds, dt, du, dv, dw, dx, fA, a3, e, d, ah, c, O, V, W int32
	var y, z, h, ai, aj, fB, dy, fC, fD, j, bJ, a4, A, bK, fE, dz int32
	var fF, dA, i, au, bL, l, bM, n, bN, o, k, bO, X, bP, fG, fH int32
	var dB, fI, dC, bQ, bR, dD, bS, bT, dE, dF, dG, dH, a5, bU, bV, I int32
	var P, ak, dI, bW, fJ, av, aw, dJ, dK, dL, dM, bX, ax, dN, fK, dO int32
	var bY, dP, dQ, ay, az, dR, bZ, fL, aA, aB, dS, dT, dU, dV, b0, a6 int32
	var dW, b1, fM, dX, dY, fN, fO, dZ, b2, b3, d0, d1, al, a7, aC, d2 int32
	var d3, b4, fP, aD, aE, d4, d5, d6, d7, b5, a8, d8, d9, fQ, ea, eb int32
	var fR, fS, ec, Y, b6, b7, ed, b8, ee, ef, eg, b9, eh, Z, am, ei int32
	var ej, fT, ca, aF, ek, el, fU, fV, em, cb, fW, fX, en, cc, eo, an int32
	var aG, ep, eq, er, es, cd, et, fY, ce, cf, eu, fZ, f0, cg, ev, ew int32
	var f1, ex, ch, f2, a9, ci, ey, ez, eA, eB, eC, f3, eD, f4, aa, eE int32
	var f5, ab, eF, f6, ac, f7, B, eG, cj, f8, ba, bb, eH, eI, eJ, eK int32
	var eL, f9, eM, ao, ap, ga, J, gb, gc, eN, gd, ck, cl, cm, cn, eO int32
	var eP, eQ, eR, eS, eT, bc, bd, be, bf, bg, bh, ge, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, eU, gf, eV, p, q, r, s int32
	var t, u, v, w, Q, bi, bj, R, bk, bl, S, aq, bm, gg, gh, eW int32
	var eX, bn, eY, eZ, e0, e1, e2, e3, e4, aH, e5, e6, e7, gi, bo, cB int32
	var cC, bp, T, aI, ar, bq, e8, cD, e9, aJ, fa, gj, cE, cF, fb, fc int32
	var fd, fe, ff, cG, as, fg, aK, gk, aL, fh, gl, aM, gm, aN, gn, cH int32
	var fi, fj, fk, gp, br, bs, cI, fl, fm, aO, fn, fo, fp, gq, cJ, cK int32
	var cL, cM, cN, cO, gr, gs, fq, gt int32
	var gu, gv, gw, gx, gy, gz, gA, aP, fr, fs, aQ, bt, ft, gB, gC, gD int64
	var gE, bu, cP, fu, gF, gG, gH, gI, aR, cQ, fv, gJ, gK, gL, gM, cR int64
	var fw int64
	var gN, gO, aS, gP, gQ, at float64
	_ = fE
	aT = 0
	fx = m.G0
	b = fx - 2080
	m.G0 = b
	if l1 != 0 {
		goto P
	}
	cS = -1
Q:
	if l1 != 0 {
		goto R
	}
	x = -1
S:
	bv = b + 2064
	cT = b + 16 | 1
	K = l2
	L = l3
	g = cS
	aU = aT
	aV = aT
	C = aT
	f = aT
r:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bw != 37 {
		goto T
	}
	bx = 1
	by = 0
	cW = 32
	aW = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	if aW < by {
		goto B
	}
	if uint32((aW-97)&255) < 26 {
		goto B
	}
	cX = 0
	N = K + 2
	aX = aW
	D = by
	E = cX
	F = cX
	G = cW
	ad = bx
U:
	cY = aX & 255
	switch cY - 32 {
	case 0:
		goto V
	default:
	case 3:
		goto W
	case 11:
		goto X
	case 13:
		cZ = 0
		c0 = D
		c1 = E
		c2 = F
		c3 = G
		goto C
	case 16:
		goto Y
	}
	bz = (aX - 48) & 255
	if uint32(bz) <= 9 {
		goto Z
	}
	if cY != 42 {
		goto aa
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	dc = bD >> 31
	dd = 0
	if dd <= bD {
		goto ab
	}
	de = dd
ac:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	df = bD ^ dc - dc
	dg = L + 4
	dh = fz
	di = de
ad:
	ae = df
	H = N
	U = dg
	a2 = dh
	af = di
	ag = 1
D:
	if a2&255 != 46 {
		goto ae
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	bF = bE - 48
	if uint32(bF&255) <= 9 {
		goto af
	}
	dw = 1
	if bE != 42 {
		goto ag
	}
	dx = *(*int32)(unsafe.Add(a, uint32(U)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	e = H + 2
	d = U + 4
	ah = fA
	c = dx | dx>>31
	O = D
	V = E
	W = F
	y = dw
	z = ae
	h = G
	ai = af
	aj = ag
m:
	switch ah&255 - 76 {
	case 0:
		goto ah
	default:
		i = e
		au = ah
	case 28:
		goto ai
	case 30:
		goto aj
	case 32:
		goto ak
	case 36:
		goto al
	case 40:
		goto am
	case 46:
		goto an
	}
ao:
	switch au & 255 {
	case 0:
		goto c
	default:
		J = i
	case 37:
		ab = i
		goto d
	case 69, 70, 101, 102:
		goto ap
	case 71, 72, 103, 107:
		goto aq
	case 88, 120:
		b2 = i
		b3 = au
		goto s
	case 90:
		X = i
		goto e
	case 99:
		aa = i
		goto f
	case 100, 105:
		a5 = i
		goto n
	case 110:
		ac = i
		goto g
	case 111:
		bY = i
		goto t
	case 112:
		B = i
		goto b
	case 115:
		Y = i
		goto h
	case 117:
		bT = i
		goto u
	}
i:
	gb = 37
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(gb)
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	eN = 2
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eN
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(gc)
	ck = b + 14
	cl = J
	cm = d
	cn = eN
E:
	p = ck
	q = cl
	r = cm
	s = cn
	t = c
	u = 0
	v = 32
	w = f
a:
	Q = p
	bi = q
	bj = r
	R = s
	bk = t
	bl = u
	S = 0
	aq = v
	bm = w
v:
	if aj&base.B2i32(ai == 1) == 0 {
		bp = Q
		T = R
		aI = g
		ar = z
		bq = C
		goto F
	}
	if uint32(z) <= uint32(R) {
		bp = Q
		T = R
		aI = g
		ar = z
		bq = C
		goto F
	}
	if bl^1|base.B2i32(aq != 48) == 0 {
		goto ar
	}
	eZ = Q
	e0 = R
	e1 = g
	e2 = z
	e3 = C
as:
	e4 = e0
	aH = e1
	e5 = e2
	e6 = e3
at:
	e7 = e6 + 1
	if uint32(aH) < uint32(x) {
		goto au
	}
	bo = e4
	cB = aH
av:
	cC = e5 - 1
	if uint32(bo) < uint32(cC) {
		e4 = bo
		aH = cB
		e5 = cC
		e6 = e7
		goto at
	}
	bp = eZ
	T = bo
	aI = cB
	ar = cC
	bq = e7
F:
	if T != 0 {
		goto aw
	}
	br = aI
	bs = bq
	cI = 0
ax:
	fl = 0
	if aj&base.B2i32(ai == fl) == fl {
		cM = br
		cN = ar
		cO = bs
		goto G
	}
	if uint32(ar) <= uint32(cI) {
		cM = br
		cN = ar
		cO = bs
		goto G
	}
	fm = cI
	aO = br
	fn = ar
	fo = bs
ay:
	fp = fo + 1
	if uint32(aO) < uint32(x) {
		goto az
	}
	cJ = fm
	cK = aO
aA:
	cL = fn - 1
	if uint32(cJ) < uint32(cL) {
		fm = cJ
		aO = cK
		fn = cL
		fo = fp
		goto ay
	}
	cM = cK
	cN = cL
	cO = fp
G:
	if S == 0 {
		goto w
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if gr&64 != 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(S)))
	fq = gs - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = fq
	if fq != 0 {
		goto w
	}
	Fn9438(m, S)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto j
	}
w:
	K = bi + 1
	L = bj
	g = cM
	aU = bk
	aV = cN
	C = cO
	f = bm
	goto r
P:
	cS = l0
	goto Q
R:
	x = l0 + l1 - 1
	goto S
x:
	cA = 1
	eU = cu - cA
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(cx)
	gf = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	eV = gf + cA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eV
	p = eU
	q = cv
	r = cw
	s = eV
	t = cy
	u = cA
	v = h
	w = cz
	goto a
y:
	cu = co
	cv = cp
	cw = cs
	cx = cq
	cy = cr
	cz = ct
	goto x
z:
	if be != 0 {
		co = bc
		cp = bd
		cq = be
		cr = bf
		cs = bg
		ct = bh
		goto y
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	p = bc
	q = bd
	r = bg
	s = ge
	t = bf
	u = 0
	v = h
	w = bh
	goto a
H:
	p = a6
	q = ay
	r = az
	s = dW
	t = c
	u = b1
	v = h
	w = f
	goto a
I:
	eT = 3
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eT
	p = 9074716
	q = eR
	r = eS
	s = eT
	t = c
	u = 0
	v = h
	w = f
	goto a
J:
	eQ = 3
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eQ
	p = 9099271
	q = eO
	r = eP
	s = eQ
	t = c
	u = 0
	v = h
	w = f
	goto a
c:
	if l1 == 0 {
		goto K
	}
	if uint32(x) < uint32(g) {
		goto K
	}
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gd)
K:
	m.G0 = b + 2080
	return C
T:
	if bw == 0 {
		goto c
	}
	if uint32(g) < uint32(x) {
		goto aB
	}
	cU = g
aC:
	cV = 1
	K = K + cV
	g = cU
	C = C + cV
	goto r
aB:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bw)
	cU = g + 1
	goto aC
B:
	a3 = 0
	e = K + bx
	d = L
	ah = aW
	c = aU
	O = by
	V = a3
	W = a3
	y = a3
	z = aV
	h = cW
	ai = bx
	aj = a3
	goto m
C:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	N = N + 1
	aX = fy
	D = c0
	E = c1
	F = c2
	G = c3
	ad = cZ
	goto U
o:
	cZ = ad
	c0 = aY
	c1 = aZ
	c2 = a0
	c3 = a1
	goto C
Y:
	aY = D
	aZ = E
	a0 = F
	a1 = 48
	goto o
V:
	aY = D
	aZ = E
	a0 = 1
	a1 = G
	goto o
W:
	aY = 1
	aZ = E
	a0 = F
	a1 = G
	goto o
X:
	aY = D
	aZ = 1
	a0 = F
	a1 = G
	goto o
Z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if 9 < uint32((bA-48)&255) {
		df = bz
		dg = L
		dh = bA
		di = ad
		goto ad
	}
	c4 = bz
	c5 = N
	c6 = bA
aD:
	c7 = 10
	c8 = 255
	c9 = 48
	da = c4*c7 + c6&c8 - c9
	db = 1
	bB = c5 + db
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if uint32((bC-c9)&c8) < uint32(c7) {
		c4 = da
		c5 = bB
		c6 = bC
		goto aD
	}
	ae = da
	H = bB
	U = L
	a2 = bC
	af = ad
	ag = db
	goto D
aa:
	ae = aV
	H = N - 1
	U = L
	a2 = aX
	af = ad
	ag = 0
	goto D
ab:
	de = ad
	goto ac
ae:
	e = H
	d = U
	ah = a2
	c = aU
	O = D
	V = E
	W = F
	y = 0
	z = ae
	h = G
	ai = af
	aj = ag
	goto m
af:
	dj = H + 2
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if 9 < uint32((bG-48)&255) {
		goto aE
	}
	dk = bG
	dl = dj
	dm = bF
aF:
	dn = 10
	do = 255
	dp = 48
	dq = dm*dn + dk&do - dp
	dr = 1
	bH = dl + dr
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if uint32((bI-dp)&do) < uint32(dn) {
		dk = bI
		dl = bH
		dm = dq
		goto aF
	}
	ds = bI
	dt = bH
	du = dq
	dv = dr
aG:
	e = dt
	d = U
	ah = ds
	c = du
	O = D
	V = E
	W = F
	y = dv
	z = ae
	h = G
	ai = af
	aj = ag
	goto m
aE:
	ds = bG
	dt = dj
	du = bF
	dv = 1
	goto aG
ag:
	e = H + 1
	d = U
	ah = bE
	c = 0
	O = D
	V = E
	W = F
	y = dw
	z = ae
	h = G
	ai = af
	aj = ag
	goto m
aH:
	co = ax
	cp = I
	cq = 43
	cr = c
	cs = P
	ct = f
	goto y
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	Fn11863(m, 1, 8711937, b)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto j
	}
	J = ao
	goto i
b:
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = 0
	cR = base.I64_extend_i32_u(eG)
aI:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR)&15)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(cj+b+2063))) = uint8(f8)
	ba = cj - 1
	fw = int64(uint64(cR) >> 4)
	if fw != 0 {
		cj = ba
		cR = fw
		goto aI
	}
	bb = 0
	eH = bb - ba
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eH
	eI = d + 4
	eJ = b + 16 + ba
	eK = 32
	if eG == bb {
		goto aJ
	}
	eL = eJ + 2046
	f9 = 30768
	*(*uint16)(unsafe.Add(a, uint32(eL))) = uint16(f9)
	eM = 2 - ba
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eM
	p = eL
	q = B
	r = eI
	s = eM
	t = c
	u = bb
	v = eK
	w = f
	goto a
g:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = C
	K = ac + 1
	L = d + 4
	aU = c
	aV = z
	goto r
d:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eF
	f6 = 37
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f6)
	ck = b + 14
	cl = ab
	cm = d
	cn = eF
	goto E
f:
	eE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eE
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f5)
	ck = b + 14
	cl = aa
	cm = d + 4
	cn = eE
	goto E
L:
	if base.F64_ne(at, at) != 0 {
		eR = an
		eS = aG
		goto I
	}
	if base.F64_eq(base.F64_abs(at), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aK
	}
	er = 1
	if uint32(c) <= uint32(er) {
		goto aL
	}
	es = c
aM:
	if y != 0 {
		goto aN
	}
	cd = 6
aO:
	et = 46
	if f == 0 {
		goto aP
	}
	ce = ep
	cf = f
aQ:
	eu = ce & 255
	if eu == 72 {
		cg = et
		goto M
	}
	if eu == 107 {
		cg = et
		goto M
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	cg = f0
M:
	if uint32((ce-71)&255) < 2 {
		goto aR
	}
	ev = 101
aS:
	ew = Fn11793(m, at, cd, base.I32_extend8_s(cg), ev, cT)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto j
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	ch = 45
	f2 = base.B2i32(ex == ch)
	a9 = ew + f2
	ci = Fn27955(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = ci
	if W&1 != 0 {
		goto aT
	}
	ey = 0
aU:
	if V&1 != 0 {
		goto aV
	}
	ez = ey
aW:
	if ex == ch {
		goto aX
	}
	eA = ez
aY:
	if O&1 == 0 {
		goto N
	}
	eB = 46
	eC = Fn27947(m, a9, eB)
	a = m.M
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if f3 == eB {
		goto aZ
	}
	eD = 0
a0:
	if eD != 0 {
		goto N
	}
	f4 = 46
	*(*uint8)(unsafe.Add(a, uint32(a9+ci))) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = ci + 1
N:
	bc = a9
	bd = an
	be = eA
	bf = cd
	bg = aG
	bh = cf
	goto z
aq:
	eo = (d + 7) & -8
	gQ = *(*float64)(unsafe.Add(a, uint32(eo)))
	an = i
	aG = eo + 8
	ep = au
	at = gQ
	goto L
a1:
	cc = (d + 15) & -16
	gL = *(*int64)(unsafe.Add(a, uint32(cc)))
	gM = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	gP = Fn27985(m, gL, gM)
	a = m.M
	an = A
	aG = cc + 16
	ep = a4
	at = gP
	goto L
O:
	if base.F64_ne(aS, aS) != 0 {
		eR = Z
		eS = am
		goto I
	}
	if base.F64_eq(base.F64_abs(aS), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		eO = Z
		eP = am
		goto J
	}
	if y != 0 {
		goto a2
	}
	ej = 6
a3:
	if f == 0 {
		goto a4
	}
	ca = ei
	aF = f
a5:
	ek = ca & 255
	if ek == 102 {
		goto a6
	}
	el = ca
a7:
	if ek == 102 {
		goto a8
	}
	em = 46
a9:
	cb = Fn9106(m, base.I32_extend8_s(el), aS, O&1, ej, base.I32_extend8_s(em), b+13, cT, b+2076)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto j
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if fX != 0 {
		goto ba
	}
	if V&1 == 0 {
		goto bb
	}
	cu = cb
	cv = Z
	cw = am
	cx = 43
	cy = c
	cz = aF
	goto x
ap:
	eh = (d + 7) & -8
	gO = *(*float64)(unsafe.Add(a, uint32(eh)))
	Z = i
	am = eh + 8
	ei = au
	aS = gO
	goto O
bc:
	b9 = (d + 15) & -16
	gJ = *(*int64)(unsafe.Add(a, uint32(b9)))
	gK = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	gN = Fn27985(m, gJ, gK)
	a = m.M
	Z = A
	am = b9 + 16
	ei = a4
	aS = gN
	goto O
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b6 != 0 {
		goto bd
	}
	ee = 6
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = ee
	ef = 9235638
	eg = ee
be:
	p = ef
	q = Y
	r = d + 4
	s = eg
	t = c
	u = 0
	v = 32
	w = f
	goto a
p:
	if a7&255 == 88 {
		goto bf
	}
	d2 = 23125552
bg:
	d3 = 0
	b4 = d3
	cQ = aR
bh:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(d2+base.I32_wrap_i64(cQ)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b4+b+2063))) = uint8(fP)
	aD = b4 - 1
	fv = int64(uint64(cQ) >> 4)
	if fv != 0 {
		b4 = aD
		cQ = fv
		goto bh
	}
	aE = 0 - aD
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aE
	d4 = aD + b + 2064
	if y != 0 {
		goto bi
	}
	a8 = d4
	d8 = aE
bj:
	d9 = 0
	if (base.B2i32(aR == 0)|(O^-1))&1 != 0 {
		goto bk
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	ea = 2
	eb = a8 - ea
	fR = 48
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(fR)
	*(*uint8)(unsafe.Add(a, uint32(a8-1))) = uint8(fQ)
	fS = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	ec = fS + ea
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = ec
	p = eb
	q = al
	r = aC
	s = ec
	t = c
	u = d9
	v = h
	w = f
	goto a
bl:
	gI = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	al = o
	a7 = bN
	aC = d + 4
	aR = gI
	goto p
bm:
	d1 = (d + 7) & -8
	gH = *(*int64)(unsafe.Add(a, uint32(d1)))
	al = n
	a7 = bM
	aC = d1 + 8
	aR = gH
	goto p
bn:
	d0 = (d + 7) & -8
	gG = *(*int64)(unsafe.Add(a, uint32(d0)))
	al = k
	a7 = bO
	aC = d0 + 8
	aR = gG
	goto p
s:
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	al = b2
	a7 = b3
	aC = d + 4
	aR = gF
	goto p
q:
	dR = 0
	bZ = dR
	cP = bu
bo:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cP)&7)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+b+2063))) = uint8(fL)
	aA = bZ - 1
	fu = int64(uint64(cP) >> 3)
	if fu != 0 {
		bZ = aA
		cP = fu
		goto bo
	}
	aB = 0 - aA
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aB
	dS = aA + b + 2064
	if y != 0 {
		goto bp
	}
	a6 = dS
	dW = aB
bq:
	b1 = 0
	if O&1 == b1 {
		goto H
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if fM == 48 {
		goto H
	}
	dX = 1
	dY = a6 - dX
	fN = 48
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(fN)
	fO = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	dZ = fO + dX
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = dZ
	p = dY
	q = ay
	r = az
	s = dZ
	t = c
	u = b1
	v = h
	w = f
	goto a
br:
	gE = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	ay = o
	az = d + 4
	bu = gE
	goto q
bs:
	dQ = (d + 7) & -8
	gD = *(*int64)(unsafe.Add(a, uint32(dQ)))
	ay = n
	az = dQ + 8
	bu = gD
	goto q
bt:
	dP = (d + 7) & -8
	gC = *(*int64)(unsafe.Add(a, uint32(dP)))
	ay = k
	az = dP + 8
	bu = gC
	goto q
t:
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ay = bY
	az = d + 4
	bu = gB
	goto q
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(ak)
	dI = 0
	bW = dI
	bt = aQ
bu:
	ft = base.I64_div_u_s(bt, int64(10))
	fJ = base.I32_wrap_i64(ft*246+bt) + 48
	*(*uint8)(unsafe.Add(a, uint32(bW+b+2063))) = uint8(fJ)
	av = bW - 1
	if 9 < uint64(bt) {
		bW = av
		bt = ft
		goto bu
	}
	aw = 0 - av
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = aw
	dJ = av + b + 2064
	if y != 0 {
		goto bv
	}
	ax = dJ
	dN = aw
bw:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if fK == 117 {
		goto bx
	}
	if ak != 0 {
		goto by
	}
	if V&1 != 0 {
		goto aH
	}
	if W&1 != 0 {
		goto bz
	}
	dO = 0
bA:
	bc = ax
	bd = I
	be = dO
	bf = c
	bg = P
	bh = f
	goto z
A:
	fr = 63
	fs = aP >> (uint(fr) % 64)
	I = bU
	P = bV
	aQ = fs ^ aP - fs
	ak = base.I32_wrap_i64(int64(uint64(aP) >> (uint(fr) % 64)))
	goto l
n:
	gA = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	bU = a5
	bV = d + 4
	aP = gA
	goto A
bB:
	dH = (d + 7) & -8
	gz = *(*int64)(unsafe.Add(a, uint32(dH)))
	bU = n
	bV = dH + 8
	aP = gz
	goto A
bC:
	dG = (d + 7) & -8
	gy = *(*int64)(unsafe.Add(a, uint32(dG)))
	bU = k
	bV = dG + 8
	aP = gy
	goto A
bD:
	gx = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	I = o
	P = d + 4
	aQ = gx
	ak = 0
	goto l
bE:
	dF = (d + 7) & -8
	gw = *(*int64)(unsafe.Add(a, uint32(dF)))
	I = n
	P = dF + 8
	aQ = gw
	ak = 0
	goto l
bF:
	dE = (d + 7) & -8
	gv = *(*int64)(unsafe.Add(a, uint32(dE)))
	I = k
	P = dE + 8
	aQ = gv
	ak = 0
	goto l
u:
	gu = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	I = bT
	P = d + 4
	aQ = gu
	ak = 0
	goto l
e:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+8)))
	if fG == 6 {
		goto bG
	}
	dB = Fn11646(m, bP)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto j
	}
	dC = dB
	bQ = dB
bH:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if uint32(c) < uint32(bR) {
		goto bI
	}
	dD = bR
bJ:
	if y != 0 {
		goto bK
	}
	bS = bR
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = bS
	Q = bQ + 16
	bi = X
	bj = d + 4
	R = bS
	bk = c
	bl = 0
	S = dC
	aq = h
	bm = f
	goto v
bM:
	k = e + 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bO {
	case 0:
		goto c
	default:
		J = k
		goto i
	case 37:
		ab = k
		goto d
	case 69, 70, 71, 72, 101, 102, 103, 107:
		ao = k
		ap = bO
		goto k
	case 88, 120:
		goto bn
	case 90:
		X = k
		goto e
	case 99:
		aa = k
		goto f
	case 100, 105:
		goto bC
	case 110:
		ac = k
		goto g
	case 111:
		goto bt
	case 112:
		B = k
		goto b
	case 115:
		Y = k
		goto h
	case 117:
		goto bF
	}
am:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	o = e + 1
	switch bN {
	case 0:
		goto c
	default:
		J = o
		goto i
	case 37:
		ab = o
		goto d
	case 69, 70, 71, 72, 101, 102, 103, 107:
		ao = o
		ap = bN
		goto k
	case 88, 120:
		goto bl
	case 90:
		X = o
		goto e
	case 99:
		aa = o
		goto f
	case 100, 105:
		a5 = o
		goto n
	case 110:
		ac = o
		goto g
	case 111:
		goto br
	case 112:
		B = o
		goto b
	case 115:
		Y = o
		goto h
	case 117:
		goto bD
	}
aj:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	n = e + 1
	switch bM {
	case 0:
		goto c
	default:
		J = n
		goto i
	case 37:
		ab = n
		goto d
	case 69, 70, 71, 72, 101, 102, 103, 107:
		ao = n
		ap = bM
		goto k
	case 88, 120:
		goto bm
	case 90:
		X = n
		goto e
	case 99:
		aa = n
		goto f
	case 100, 105:
		goto bB
	case 110:
		ac = n
		goto g
	case 111:
		goto bs
	case 112:
		B = n
		goto b
	case 115:
		Y = n
		goto h
	case 117:
		goto bE
	}
an:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	l = e + 1
	switch bL {
	case 0:
		goto c
	default:
		J = l
		goto i
	case 37:
		ab = l
		goto d
	case 69, 70, 71, 72, 101, 102, 103, 107:
		ao = l
		ap = bL
		goto k
	case 88, 120:
		b2 = l
		b3 = bL
		goto s
	case 90:
		X = l
		goto e
	case 99:
		aa = l
		goto f
	case 100, 105:
		a5 = l
		goto n
	case 110:
		ac = l
		goto g
	case 111:
		bY = l
		goto t
	case 112:
		B = l
		goto b
	case 115:
		Y = l
		goto h
	case 117:
		bT = l
		goto u
	}
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	fE = base.B2i32(bK == 104)
	if bK == 104 {
		goto bN
	}
	dz = 1
bO:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e+dz))))
	if bK == 104 {
		goto bP
	}
	dA = e + 1
bQ:
	i = dA
	au = fF
	goto ao
ah:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	A = e + 1
	switch a4 {
	case 0:
		goto c
	default:
		J = A
		goto i
	case 37:
		ab = A
		goto d
	case 69, 70, 101, 102:
		goto bc
	case 71, 72, 103, 107:
		goto a1
	case 88, 100, 105, 111, 117, 120:
		ao = A
		ap = a4
		goto k
	case 90:
		X = A
		goto e
	case 99:
		aa = A
		goto f
	case 110:
		ac = A
		goto g
	case 112:
		B = A
		goto b
	case 115:
		Y = A
		goto h
	}
ak:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fD == 108 {
		goto bM
	}
	j = e + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch bJ {
	case 0:
		goto c
	default:
		J = j
		goto i
	case 37:
		ab = j
		goto d
	case 69, 70, 71, 72, 101, 102, 103, 107:
		ao = j
		ap = bJ
		goto k
	case 88, 120:
		b2 = j
		b3 = bJ
		goto s
	case 90:
		X = j
		goto e
	case 99:
		aa = j
		goto f
	case 100, 105:
		a5 = j
		goto n
	case 110:
		ac = j
		goto g
	case 111:
		bY = j
		goto t
	case 112:
		B = j
		goto b
	case 115:
		Y = j
		goto h
	case 117:
		bT = j
		goto u
	}
al:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	dy = fB - 100
	if 20 < uint32(dy) {
		B = e
		goto b
	}
	if int32(1)<<(uint(dy)%32)&1181697 == 0 {
		B = e
		goto b
	}
	Fn11865(m, 16, 9025042, 0)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
bN:
	dz = 2
	goto bO
bP:
	dA = e + 2
	goto bQ
bG:
	fH = *(*int32)(unsafe.Add(a, uint32(bP)))
	dC = 0
	bQ = fH
	goto bH
bI:
	dD = c
	goto bJ
bK:
	bS = dD
	goto bL
bv:
	if uint32(aw) < uint32(c) {
		goto bR
	}
	dM = dJ
	bX = aw
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = bX
	ax = dM
	dN = bX
	goto bw
bR:
	dK = dI - c + bv + av + aw
	dL = av + c
	if dL != 0 {
		goto bT
	}
bU:
	dM = dK
	bX = c
	goto bS
bT:
	base.MemoryFill(m, dK, int32(48), dL)
	goto bU
bx:
	Q = ax
	bi = I
	bj = P
	R = dN
	bk = c
	bl = 0
	S = 0
	aq = h
	bm = f
	goto v
by:
	co = ax
	cp = I
	cq = 45
	cr = c
	cs = P
	ct = f
	goto y
bz:
	dO = 32
	goto bA
bp:
	if uint32(aB) < uint32(c) {
		goto bV
	}
	dV = dS
	b0 = aB
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = b0
	a6 = dV
	dW = b0
	goto bq
bV:
	dT = dR - c + bv + aA + aB
	dU = aA + c
	if dU != 0 {
		goto bX
	}
bY:
	dV = dT
	b0 = c
	goto bW
bX:
	base.MemoryFill(m, dT, int32(48), dU)
	goto bY
bf:
	d2 = 23125584
	goto bg
bi:
	if uint32(aE) < uint32(c) {
		goto bZ
	}
	d7 = d4
	b5 = aE
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = b5
	a8 = d7
	d8 = b5
	goto bj
bZ:
	d5 = d3 - c + bv + aD + aE
	d6 = aD + c
	if d6 != 0 {
		goto b1
	}
b2:
	d7 = d5
	b5 = c
	goto b0
b1:
	base.MemoryFill(m, d5, int32(48), d6)
	goto b2
bk:
	Q = a8
	bi = al
	bj = aC
	R = d8
	bk = c
	bl = d9
	S = 0
	aq = h
	bm = f
	goto v
bd:
	b7 = Fn27955(m, b6)
	a = m.M
	if uint32(c) < uint32(b7) {
		goto b3
	}
	ed = b7
b4:
	if y != 0 {
		goto b5
	}
	b8 = b7
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = b8
	ef = b6
	eg = b8
	goto be
b3:
	ed = c
	goto b4
b5:
	b8 = ed
	goto b6
a2:
	ej = c
	goto a3
a4:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ca = fT
	aF = 24599524
	goto a5
a6:
	el = 70
	goto a7
a8:
	fU = *(*int32)(unsafe.Add(a, uint32(aF)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	em = fV
	goto a9
ba:
	cu = cb
	cv = Z
	cw = am
	cx = 45
	cy = c
	cz = aF
	goto x
bb:
	if W&1 != 0 {
		goto b7
	}
	en = 0
b8:
	bc = cb
	bd = Z
	be = en
	bf = c
	bg = am
	bh = aF
	goto z
b7:
	en = 32
	goto b8
aK:
	if base.F64_gt(at, float64(0)) != 0 {
		eO = an
		eP = aG
		goto J
	}
	eq = 4
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eq
	p = 9099270
	q = an
	r = aG
	s = eq
	t = c
	u = 0
	v = h
	w = f
	goto a
aL:
	es = er
	goto aM
aN:
	cd = es
	goto aO
aP:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ce = fY
	cf = 24599524
	goto aQ
aR:
	ev = 69
	goto aS
aT:
	ey = 32
	goto aU
aV:
	ez = 43
	goto aW
aX:
	eA = ch
	goto aY
aZ:
	eD = eC
	goto a0
aJ:
	p = eJ + 2048
	q = B
	r = eI
	s = eH
	t = c
	u = bb
	v = eK
	w = f
	goto a
ar:
	if uint32(g) < uint32(x) {
		goto b9
	}
	eW = g
	eX = R
ca:
	bn = 1
	eY = eX - bn
	*(*int32)(unsafe.Add(a, uint32(b)+2076)) = eY
	eZ = Q + bn
	e0 = eY
	e1 = eW
	e2 = z - bn
	e3 = C + bn
	goto as
b9:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gg)
	gh = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	eW = g + 1
	eX = gh
	goto ca
au:
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aq)
	gi = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	bo = gi
	cB = aH + 1
	goto av
aw:
	e8 = T & 3
	if e8 == 0 {
		goto cb
	}
	cD = bp
	e9 = T
	aJ = aI
	fa = e8
cc:
	if uint32(aJ) < uint32(x) {
		goto cd
	}
	cE = aJ
ce:
	cF = 1
	fb = e9 - cF
	fc = cD + cF
	fd = fa - cF
	if fd != 0 {
		cD = fc
		e9 = fb
		aJ = cE
		fa = fd
		goto cc
	}
	fe = fc
	ff = fb
	cG = cE
cf:
	if 4 <= uint32(T) {
		goto cg
	}
	fk = cG
ch:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	br = fk
	bs = T + bq
	cI = gp
	goto ax
cb:
	fe = bp
	ff = T
	cG = aI
	goto cf
cd:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(gj)
	cE = aJ + 1
	goto ce
cg:
	as = fe
	fg = ff
	aK = cG
ci:
	if uint32(aK) < uint32(x) {
		goto cj
	}
	aL = aK
ck:
	if uint32(aL) < uint32(x) {
		goto cl
	}
	aM = aL
cm:
	if uint32(aM) < uint32(x) {
		goto cn
	}
	aN = aM
co:
	if uint32(aN) < uint32(x) {
		goto cp
	}
	cH = aN
cq:
	fi = 4
	fj = fg - fi
	if fj != 0 {
		as = as + fi
		fg = fj
		aK = cH
		goto ci
	}
	fk = cH
	goto ch
cj:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(gk)
	aL = aK + 1
	goto ck
cl:
	fh = 1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(as+fh))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(gl)
	aM = aL + fh
	goto cm
cn:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(as+2))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(gm)
	aN = aM + 1
	goto co
cp:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(as+3))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(gn)
	cH = aN + 1
	goto cq
az:
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aq)
	gq = *(*int32)(unsafe.Add(a, uint32(b)+2076))
	cJ = gq
	cK = aO + 1
	goto aA
}
func Fn9559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var hB, hC, b, c, j, d, E, dx, bO, hD, dy, hE, hF, dz, dA, hG int32
	var Z, hH, bP, hI, hJ, A, hK, hL, hM, dB, hN, dC, hO, dD, dE, aN int32
	var hP, hQ, dF, bQ, aa, bR, au, bS, hR, hS, hT, dG, hU, dH, hV, dI int32
	var dJ, aO, hW, hX, dK, bT, ab, dL, hY, hZ, dM, dN, h0, aP, bU, h1 int32
	var h2, dO, dP, h3, dQ, dR, h4, h5, dS, bV, h6, dT, dU, h7, bW, dV int32
	var h8, h9, ia, ib, ic, bX, id, dW, s, bY, bZ, F, aQ, N, b0, aR int32
	var ie, dX, aS, b1, ig, b2, ih, ii, b3, b4, dY, ij, y, ik, B, il int32
	var im, in, dZ, io, d0, b5, av, ip, iq, b6, ir, is, d1, aw, aT, it int32
	var d2, iu, b7, b8, d3, d4, d5, aU, d6, aV, d7, ac, iv, d8, iw, b9 int32
	var ca, d9, ea, eb, aW, ec, aX, ed, ee, ax, ix, iy, iz, iA, cb, iB int32
	var iC, ef, iD, iE, iF, eg, eh, ei, iG, ej, iH, iI, ek, iJ, el, em int32
	var iK, iL, cc, iM, iN, iO, cd, iP, iQ, iR, iS, iT, iU, en, iV, S int32
	var iW, eo, iX, ce, cf, ep, eq, er, aY, es, aZ, et, iY, iZ, i0, eu int32
	var ev, i1, i2, i3, i4, ay, T, i5, ew, ex, ey, ez, i6, eA, i7, ad int32
	var G, a0, cg, eB, i8, eC, h, e, ae, af, eD, i9, ja, ch, ci, jb int32
	var eE, cj, eF, a1, a2, jc, eG, jd, je, eH, ck, eI, cl, a3, cm, eJ int32
	var jf, eK, H, a4, jg, eL, jh, cn, co, eM, eN, eO, a5, eP, a6, eQ int32
	var eR, eS, ji, jj, cp, cq, jk, eT, cr, eU, a7, a8, jl, eV, jm, jn int32
	var eW, cs, eX, ct, a9, cu, jo, jp, ag, ba, eY, cv, jq, jr, js, eZ int32
	var e0, e1, jt, ah, ju, e2, e3, cw, cx, e4, cy, e5, e6, cz, e7, az int32
	var e8, e9, jv, jw, jx, jy, aA, jz, jA, U, jB, fa, jC, cA, cB, fb int32
	var fc, fd, bb, fe, bc, ff, jD, cC, jE, fg, jF, jG, jH, jI, bd, jJ int32
	var be, jK, aB, jL, jM, cD, jN, jO, fh, bf, bg, ai, jP, fi, jQ, cE int32
	var cF, fj, fk, fl, bh, fm, bi, fn, jR, I, V, fo, jS, fp, fq, jT int32
	var jU, fr, jV, jW, fs, ft, u, v, O, aC, cG, aj, bj, jX, jY, fu int32
	var fv, jZ, j0, j1, j2, j3, fw, fx, j4, j5, cH, fy, j6, ak, j7, fz int32
	var fA, cI, cJ, fB, cK, fC, fD, cL, fE, j8, j9, fF, fG, fH, ka, kb int32
	var kc, kd, fI, fJ, ke, kf, k, l, n, kg, kh, fK, ki, kj, kk, fL int32
	var kl, fM, km, fN, kn, t, P, aD, Q, cM, bk, ko, fO, bl, cN, kp int32
	var cO, kq, kr, cP, cQ, fP, ks, z, fQ, kt, C, ku, kv, kw, fR, kx int32
	var fS, cR, aE, ky, kz, cS, kA, kB, fT, aF, bm, kC, fU, kD, cT, cU int32
	var fV, fW, fX, bn, fY, bo, fZ, al, kE, f0, kF, cV, cW, f1, f2, f3 int32
	var bp, f4, bq, f5, f6, aG, kG, kH, kI, kJ, cX, kK, kL, f7, kM, kN int32
	var kO, f8, kP, kQ, f9, kR, kS, kT, kU, ga, kV, W, kW, gb, kX, cY int32
	var cZ, gc, gd, ge, br, gf, bs, gg, kY, kZ, k0, gh, gi, k1, k2, k3 int32
	var k4, aH, D, k5, gj, gk, gl, bt, k6, J, k7, c0, gm, k8, gn, i int32
	var f, am, an, gp, k9, la, c1, c2, lb, gq, c3, gr, bu, bv, lc, gs int32
	var ld, le, gt, c4, gu, c5, bw, c6, gv, lf, gw, K, bx, lg, gx, lh int32
	var c7, c8, gy, gz, gA, by, gB, bz, gC, gD, gE, li, lj, c9, da, lk int32
	var gF, db, gG, bA, bB, ll, gH, lm, ln, gI, dc, gJ, dd, bC, de, lo int32
	var lp, ao, bD, gK, df, lq, lr, ls, gL, gM, gN, lt, ap, lu, gO, gP int32
	var dg, dh, gQ, di, gR, gS, dj, gT, aI, gU, gV, lv, lw, lx, ly, aJ int32
	var lz, lA, X, lB, gW, lC, dk, dl, gX, gY, gZ, bE, g0, bF, g1, lD int32
	var dm, lE, g2, lF, lG, lH, lI, bG, lJ, bH, lK, aK, lL, lM, dn, lN int32
	var lO, g3, bI, bJ, aq, lP, g4, lQ, do, dp, g5, g6, g7, bK, g8, bL int32
	var g9, lR, L, Y, ha, lS, dq, hb, lT, lU, hc, lV, lW, hd, he, w int32
	var x, R, aL, dr, ar, bM, lX, lY, hf, hg, lZ, l6, l7, l8, l9, hh int32
	var hi, ma, mb, ds, hj, mc, as, md, hk, hl, dt, du, hm, dv, hn, ho int32
	var dw, hp, me, mf, hq, hr, hs, mg, mh, mi, mj, ht, hu, mk, ml, o int32
	var p, q, mm, mn, hv, mo, mp, mq, hw, mr, hx, ms, hy, mt, g, at int32
	var mu, aM, mv, mw, hz, mx, my, bN, mz, r int32
	var hA, mA, mB, mC, mD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iH, i1, i9, ji, jT, jV, jZ, j4, ke, kR, k1, k9, li, lT, lV, lZ
	_, _ = ma, mk
	hB = 0
	hC = m.G0
	b = hC - 272
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(hB)
	if l5 != 0 {
		goto aS
	}
aT:
	if l4 != 0 {
		goto aU
	}
	c = b + 248
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = hA
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = hA
	j = c + 12
	d = c + 4
	E = l0
aW:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if dx != 10 {
		goto aX
	}
	iO = *(*int32)(unsafe.Add(a, uint32(E)))
	E = iO + 8
	goto aW
aS:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto aT
aU:
	c = l4
	goto aV
c:
	m.G0 = b + 272
	return r
b:
	if c != b+248 {
		r = g
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		r = g
		goto c
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(at)+6)))
	if mu&4 == 0 {
		r = g
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if aM == 0 {
		bN = at
		goto p
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if mv&64 != 0 {
		bN = at
		goto p
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aM)))
	hz = mw - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hz
	if hz != 0 {
		bN = at
		goto p
	}
	Fn9438(m, aM)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = my
p:
	Fn11569(m, bN)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	r = g
	goto c
S:
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(aD)
	Q = P + 16
	cM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if cM == aD {
		bl = aD
		goto T
	}
	bk = cM
aY:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(bk+(Q-1)))))
	if 58 != ko {
		goto aZ
	}
	bl = Q + bk - 1
T:
	if uint32(bl) <= uint32(Q) {
		goto U
	}
	cN = bl - 1
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if kp != 58 {
		goto U
	}
	if Q == cN {
		goto a0
	}
	cP = cN - Q
	if t != 0 {
		z = t
		goto q
	}
	cQ = 0
	if l2 == cQ {
		z = cQ
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if fP == 0 {
		z = cQ
		goto q
	}
	ks = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	z = ks
q:
	fQ = l3 & 2
	kt = *(*int32)(unsafe.Add(a, _consts[12]))
	C = m.T0[kt].(func(*base.Module, int32, int32, int32) int32)(m, Q, cP, 0)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if kv&32 == 0 {
		goto r
	}
	kw = *(*int32)(unsafe.Add(a, _consts[13]))
	fR = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(kw) <= uint32(int32(uint32(fR-1)>>2)) {
		goto r
	}
	kx = *(*int32)(unsafe.Add(a, _consts[14]))
	fS = *(*int32)(unsafe.Add(a, uint32(kx+fR)))
	if fS == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto V
	}
	if cR != 0 {
		goto V
	}
	if l2 == 0 {
		goto s
	}
	aE = l2
a1:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+24)))
	if ky == 8 {
		goto a2
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cS != 0 {
		goto a3
	}
a4:
	fT = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	if fT != 0 {
		aE = fT
		goto a1
	}
s:
	aF = 0
a5:
	if aF == 0 {
		aG = d
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if z != bm {
		goto a6
	}
a7:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != z {
		goto a8
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	aG = aF + 16
n:
	kG = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kG
	kH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(kH)
ba:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if kT&64 != 0 {
		goto W
	}
	kU = *(*int32)(unsafe.Add(a, uint32(C)))
	ga = kU - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ga
	if ga != 0 {
		goto W
	}
	Fn9438(m, C)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
W:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		goto t
	}
	if t == W {
		goto X
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if kW&1 != 0 {
		goto bb
	}
	ge = t
bc:
	br = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	gf = base.B2i32(br == W)
	if br == W {
		bs = gf
		goto u
	}
	if br != 0 {
		ge = br
		goto bc
	}
	bs = gf
u:
	gg = bs
bd:
	if gg != 0 {
		goto X
	}
	if l5 == 0 {
		goto be
	}
	kY = *(*int32)(unsafe.Add(a, uint32(d)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gh = 16
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k0 + gh
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kZ + gh
	gi = 0
	k1 = Fn11843(m, l5, gi, 8567201, b+96)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	g = gi
	goto b
d:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if kg&64 != 0 {
		goto Y
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l)))
	fK = kh - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = fK
	if fK != 0 {
		goto Y
	}
	Fn9438(m, l)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
Y:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if kj&64 != 0 {
		goto Z
	}
	kk = *(*int32)(unsafe.Add(a, uint32(k)))
	fL = kk - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fL
	if fL != 0 {
		goto Z
	}
	Fn9438(m, k)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
Z:
	fM = *(*int32)(unsafe.Add(a, uint32(j)))
	if fM == 0 {
		g = n
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = km
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if fN == 0 {
		g = n
		goto b
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+4)))
	if kn&16 == 0 {
		g = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	g = n
	goto b
f:
	aC = 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if cG == 0 {
		k = u
		l = v
		n = aC
		goto d
	}
	if O != 0 {
		k = u
		l = v
		n = aC
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bj&64 != 0 {
		goto bf
	}
	if bj&16 != 0 {
		goto aa
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if j1 != 0 {
		goto aa
	}
	if l5 == 0 {
		goto bg
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fw = 16
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j3 + fw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j2 + fw
	fx = 0
	j4 = Fn11843(m, l5, fx, 8403056, b+160)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	k = u
	l = v
	n = fx
	goto d
ab:
	u = fs
	v = ft
	O = 0
	goto f
j:
	if l5 == 0 {
		goto bh
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if fo != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I + 16
	fr = 0
	jV = Fn11843(m, l5, fr, 8440465, b+128)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	k = I
	l = V
	n = fr
	goto d
k:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eD == 0 {
		goto bj
	}
	ch = eD
bk:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	jb = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ci+(jb|ch)<<2)))
	if eE == -1 {
		goto bl
	}
	cj = eE + ci
	eF = *(*int32)(unsafe.Add(a, uint32(cj)+20))
	if eF == e {
		cl = cj
		goto ac
	}
	a1 = cj
	a2 = eF
bm:
	jc = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if jc != ch {
		goto v
	}
	if a2 == 0 {
		goto v
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eG != jd {
		goto v
	}
	je = Fn27942(m, a2+16, e+16, eG)
	a = m.M
	if je == 0 {
		cl = a1
		goto ac
	}
v:
	eH = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if eH == -1 {
		goto bn
	}
	ck = eH + ci
	eI = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if eI != e {
		a1 = ck
		a2 = eI
		goto bm
	}
	cl = ck
ac:
	a3 = cl
ad:
	if a3 == 0 {
		goto ae
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	eJ = 0
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+4)))
	if base.B2i32(l2 == eJ)|base.B2i32(jf&8 == eJ)|af != 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if eK == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	if H != a4 {
		goto bo
	}
bp:
	eR = H + 44
	eS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eS == 0 {
		goto bq
	}
	cp = eS
br:
	cq = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	jk = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(cq+(jk|cp)<<2)))
	if eT == -1 {
		goto bs
	}
	cr = eT + cq
	eU = *(*int32)(unsafe.Add(a, uint32(cr)+20))
	if eU == e {
		ct = cr
		goto af
	}
	a7 = cr
	a8 = eU
bt:
	jl = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if jl != cp {
		goto w
	}
	if a8 == 0 {
		goto w
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eV != jm {
		goto w
	}
	jn = Fn27942(m, a8+16, e+16, eV)
	a = m.M
	if jn == 0 {
		ct = a7
		goto af
	}
w:
	eW = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if eW == -1 {
		goto bu
	}
	cs = eW + cq
	eX = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	if eX != e {
		a7 = cs
		a8 = eX
		goto bt
	}
	ct = cs
af:
	a9 = ct
ag:
	if a9 == 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+4)))
	if jo&4 == 0 {
		goto h
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if jp != H {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
h:
	ag = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	eY = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if eY&1 != 0 {
		u = h
		v = e
		O = ag
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if cv == 0 {
		u = h
		v = e
		O = ag
		goto f
	}
	jq = *(*int32)(unsafe.Add(a, uint32(j)))
	if jq != 0 {
		goto bv
	}
	js = *(*int32)(unsafe.Add(a, uint32(cv)+220))
	if js == 0 {
		u = h
		v = e
		O = ag
		goto f
	}
bw:
	eZ = 0
	if l2 == eZ {
		ah = eZ
		goto ah
	}
	e0 = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if e1 == e0 {
		ah = e0
		goto ah
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	ah = jt
ah:
	ju = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if ah == ju {
		u = h
		v = e
		O = ag
		goto f
	}
	if eY&4 != 0 {
		goto ae
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if e2 != 0 {
		goto bx
	}
	e3 = ba
by:
	cw = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	if cw != 0 {
		goto bz
	}
bA:
	if ah == 0 {
		goto bB
	}
	cy = ah
bC:
	e5 = base.B2i32(cw == cy)
	if e5 == 0 {
		goto bD
	}
bE:
	cz = e5
ai:
	if cz != 0 {
		u = h
		v = e
		O = ag
		goto f
	}
ae:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	e8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if e8 == e7 {
		goto aj
	}
	if az != s {
		goto aj
	}
	if af == 0 {
		goto ak
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(s)+216))
	if e9 == 0 {
		goto ak
	}
	jv = Fn11568(m, e9, h)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	k = h
	l = e
	n = 1
	goto d
al:
	cg = 1
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if eB == 0 {
		h = ad
		e = G
		ae = a0
		af = cg
		goto k
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if i8 != 11 {
		h = ad
		e = G
		ae = a0
		af = cg
		goto k
	}
	mA = *(*int64)(unsafe.Add(a, uint32(G)+16))
	mB = *(*int64)(unsafe.Add(a, uint32(G+19)))
	if mA^8247343735774601055|(mB^8386676065534439023) != 0 {
		h = ad
		e = G
		ae = a0
		af = cg
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+188))
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC == 0 {
		I = ad
		V = G
		goto j
	}
	fs = ad
	ft = G
	goto ab
am:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if iT&64 != 0 {
		goto an
	}
	iU = *(*int32)(unsafe.Add(a, uint32(B)))
	en = iU - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto an
	}
	Fn9438(m, B)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
an:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		goto x
	}
	if s == S {
		goto ao
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if iW&1 != 0 {
		goto bF
	}
	er = s
bG:
	aY = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = base.B2i32(aY == S)
	if aY == S {
		aZ = es
		goto y
	}
	if aY != 0 {
		er = aY
		goto bG
	}
	aZ = es
y:
	et = aZ
bH:
	if et != 0 {
		goto ao
	}
	if l5 == 0 {
		goto bI
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eu = 16
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = i0 + eu
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iZ + eu
	ev = 0
	i1 = Fn11843(m, l5, ev, 8567201, b+224)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	g = ev
	goto b
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bX
	r = dW
	goto c
bK:
	iR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = iS
	g = em
	goto b
bL:
	cd = 0
	if l5 == cd {
		r = cd
		goto c
	}
	iP = Fn9494(m, 8681508)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = iP
	r = cd
	goto c
aX:
	switch dx - 6 {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	default:
	}
	goto bL
bO:
	ek = *(*int32)(unsafe.Add(a, uint32(E)))
	iJ = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	el = *(*int32)(unsafe.Add(a, uint32(iJ)+84))
	if el != 0 {
		goto bP
	}
bQ:
	cc = 0
	if l5 == cc {
		r = cc
		goto c
	}
	iM = Fn9494(m, 8681508)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = iM
	r = cc
	goto c
bN:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	hH = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if hH != 2 {
		goto bR
	}
	A = 0
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if hK&4 != 0 {
		goto bS
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+(hO|A)<<2)))
	if dD == -1 {
		bQ = A
		goto z
	}
	dE = dD
bT:
	aN = dE + dC
	hP = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if hP != A {
		goto ap
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if hQ != 0 {
		goto ap
	}
	aa = aN
aq:
	bR = 0
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	bS = 1
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if hR&4 != 0 {
		goto bU
	}
	dH = *(*int32)(unsafe.Add(a, uint32(au)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(au)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+(hV|bS)<<2)))
	if dI == -1 {
		bT = bR
		goto A
	}
	dJ = dI
bV:
	aO = dJ + dH
	hW = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if hW != bS {
		goto ar
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if hX != 0 {
		goto ar
	}
	ab = aO
as:
	if ab != 0 {
		goto bW
	}
	dL = bR
bX:
	if dL == 0 {
		goto bY
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if dM == 10 {
		goto bZ
	}
	aP = aa
	bU = dM
b0:
	switch bU&255 - 6 {
	case 0, 2:
		goto b1
	default:
	}
	if l5 == 0 {
		r = A
		goto c
	}
	h1 = Fn9494(m, 8490287)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h1
	r = A
	goto c
bM:
	if l1 == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	dA = 1
	if l3&dA == 0 {
		t = dz
		goto S
	}
	hG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hG
	r = dA
	goto c
b2:
	bO = 1
	if l3&bO != 0 {
		r = bO
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(E)))
	dy = Fn10107(m, hD)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if dy == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	r = bO
	goto c
a:
	return 0
b3:
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	t = hF
	goto S
bR:
	bP = 0
	if l5 == bP {
		r = bP
		goto c
	}
	hI = Fn9494(m, 8521137)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hI
	r = bP
	goto c
z:
	aa = bQ
	goto aq
bS:
	hL = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if uint32(A) < uint32(hL) {
		goto b4
	}
b5:
	aa = 0
	goto aq
b4:
	hM = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dB = hM + 0
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+8)))
	if hN != 0 {
		bQ = dB
		goto z
	}
	goto b5
b6:
	bQ = A
	goto z
ap:
	dF = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if dF != -1 {
		dE = dF
		goto bT
	}
	goto b6
A:
	ab = bT
	goto as
bU:
	hS = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if uint32(bS) < uint32(hS) {
		goto b7
	}
b8:
	ab = 0
	goto as
b7:
	hT = *(*int32)(unsafe.Add(a, uint32(au)+16))
	dG = hT + 16
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+8)))
	if hU != 0 {
		bT = dG
		goto A
	}
	goto b8
b9:
	bT = bR
	goto A
ar:
	dK = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if dK != -1 {
		dJ = dK
		goto bV
	}
	goto b9
bW:
	dL = aa
	goto bX
bY:
	if l5 == 0 {
		r = A
		goto c
	}
	hY = Fn9494(m, 9205837)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hY
	r = A
	goto c
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+16)))
	aP = dN + 8
	bU = h0
	goto b0
b1:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if dO == 10 {
		goto ca
	}
	dQ = ab
	dR = dO
cb:
	if dR&255 != 6 {
		goto cc
	}
	if bU&255 == 6 {
		goto cd
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aP)))
	bX = *(*int32)(unsafe.Add(a, uint32(ic)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	id = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = id
	dW = 1
	if l3&dW != 0 {
		goto bJ
	}
	s = bX
	bY = l3 & 2
	bZ = 0
ce:
	F = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(bZ)
	N = F + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if b0 == aQ {
		aS = aQ
		goto at
	}
	aR = b0
cf:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(aR+(N-1)))))
	if 58 != ie {
		goto cg
	}
	aS = N + aR - 1
at:
	if uint32(aS) <= uint32(N) {
		goto au
	}
	b1 = aS - 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if ig != 58 {
		goto au
	}
	if b1 == N {
		goto ch
	}
	b3 = b1 - N
	if s != 0 {
		y = s
		goto B
	}
	b4 = 0
	if l2 == b4 {
		y = b4
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dY == 0 {
		y = b4
		goto B
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	y = ij
B:
	ik = *(*int32)(unsafe.Add(a, _consts[12]))
	B = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, N, b3, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if im&32 == 0 {
		goto C
	}
	in = *(*int32)(unsafe.Add(a, _consts[13]))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(in) <= uint32(int32(uint32(dZ-1)>>2)) {
		goto C
	}
	io = *(*int32)(unsafe.Add(a, _consts[14]))
	d0 = *(*int32)(unsafe.Add(a, uint32(io+dZ)))
	if d0 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if y == 0 {
		goto av
	}
	if b5 != 0 {
		goto av
	}
	if l2 == 0 {
		goto D
	}
	av = l2
ci:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(av)+24)))
	if ip == 8 {
		goto cj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if b6 != 0 {
		goto ck
	}
cl:
	d1 = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if d1 != 0 {
		av = d1
		goto ci
	}
D:
	aw = 0
cm:
	if aw == 0 {
		ax = d
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if y != aT {
		goto cn
	}
co:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac != y {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	ax = aw + 16
o:
	ix = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ix
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(iy)
	goto am
ca:
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+16)))
	dQ = dP + 8
	dR = h3
	goto cb
cc:
	if l5 == 0 {
		r = A
		goto c
	}
	h4 = Fn9494(m, 8879205)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h4
	r = A
	goto c
cd:
	dS = 1
	if l3&dS != 0 {
		r = dS
		goto c
	}
	bV = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if l2 == bV {
		bW = bV
		goto aw
	}
	dT = 0
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dU == dT {
		bW = dT
		goto aw
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bW = h7
aw:
	dV = l3 & 2
	h8 = Fn9625(m, h6, bW, l2, c, b+247, l5, int32(uint32(dV)>>1))
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if h8 == 0 {
		r = bV
		goto c
	}
	ia = *(*int32)(unsafe.Add(a, uint32(d)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+247)))
	s = ia
	bY = dV
	bZ = ib
	goto ce
au:
	if s != 0 {
		goto cr
	}
	if l5 == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = N
	ej = 0
	iH = Fn11843(m, l5, ej, 8825832, b+240)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	g = ej
	goto b
cg:
	dX = aR - 1
	if dX != 0 {
		aR = dX
		goto cf
	}
	aS = aQ
	goto at
ch:
	b2 = 0
	if l5 == b2 {
		g = b2
		goto b
	}
	ih = Fn9494(m, 8825859)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ih
	g = b2
	goto b
C:
	iz = Fn9625(m, B, y, l2, c, b+271, l5, base.B2i32(s|bY != 0))
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz != 0 {
		goto am
	}
	cb = 0
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if iB&64 != 0 {
		g = cb
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(B)))
	ef = iC - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = ef
	if ef != 0 {
		g = cb
		goto b
	}
	Fn9438(m, B)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	g = cb
	goto b
av:
	if b5 != 0 {
		goto ct
	}
	ee = d
cu:
	ax = ee
	goto o
cj:
	iq = *(*int32)(unsafe.Add(a, uint32(av)+16))
	aw = iq
	goto cm
ck:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if ir != 1 {
		goto D
	}
	is = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if is != 0 {
		goto D
	}
	goto cl
cn:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if it&1 != 0 {
		goto cv
	}
	d5 = aT
cw:
	aU = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	d6 = base.B2i32(aU == y)
	if aU == y {
		aV = d6
		goto E
	}
	if aU != 0 {
		d5 = aU
		goto cw
	}
	aV = d6
E:
	d7 = aV
cx:
	if d7 == 0 {
		ax = d
		goto o
	}
	goto co
cv:
	d2 = *(*int32)(unsafe.Add(a, uint32(aT)+272))
	if d2 == 0 {
		goto cy
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aT)+288))
	b7 = iu
	b8 = d2 - 1
cz:
	d3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	d4 = base.B2i32(d3 == y)
	if d3 == y {
		aV = d4
		goto E
	}
	if b8 != 0 {
		b7 = b7 + 4
		b8 = b8 - 1
		goto cz
	}
	aV = d4
	goto E
cy:
	d7 = 0
	goto cx
cp:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if iv&1 != 0 {
		goto cA
	}
	eb = y
cB:
	aW = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	ec = base.B2i32(aW == ac)
	if aW == ac {
		aX = ec
		goto F
	}
	if aW != 0 {
		eb = aW
		goto cB
	}
	aX = ec
F:
	ed = aX
cC:
	if ed == 0 {
		ax = d
		goto o
	}
	goto cq
cA:
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if d8 == 0 {
		goto cD
	}
	iw = *(*int32)(unsafe.Add(a, uint32(y)+288))
	b9 = iw
	ca = d8 - 1
cE:
	d9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	ea = base.B2i32(d9 == ac)
	if d9 == ac {
		aX = ea
		goto F
	}
	if ca != 0 {
		b9 = b9 + 4
		ca = ca - 1
		goto cE
	}
	aX = ea
	goto F
cD:
	ed = 0
	goto cC
ct:
	ee = b5 + 16
	goto cu
cr:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if iE&64 == 0 {
		goto cF
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	eg = s + 44
	eh = 0
	ei = Fn11703(m, F, eh)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if bZ&1 == 0 {
		h = F
		e = ei
		ae = eg
		af = eh
		goto k
	}
	ad = F
	G = ei
	a0 = eg
	goto al
cF:
	iF = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = iF + 1
	goto cG
cs:
	g = 0
	goto b
bP:
	em = 1
	iK = m.T0[el].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ek, d, c, j, em)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK != -1 {
		goto bK
	}
	goto bQ
x:
	ay = b0 - b3 - 2
	T = Fn9485(m, ay&-8+24)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(T))) = 94489280513
	ex = T + 16
	if ay != 0 {
		goto cH
	}
cI:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+ex))) = uint8(ey)
	ez = S + 44
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+271)))
	eA = Fn11703(m, T, ey)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i6 == 0 {
		h = T
		e = eA
		ae = ez
		af = ew
		goto k
	}
	ad = T
	G = eA
	a0 = ez
	goto al
ao:
	if bY != 0 {
		goto x
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i3
	Fn11863(m, 8192, 8912939, b+208)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto x
bF:
	eo = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if eo == 0 {
		goto cJ
	}
	iX = *(*int32)(unsafe.Add(a, uint32(s)+288))
	ce = iX
	cf = eo - 1
cK:
	ep = *(*int32)(unsafe.Add(a, uint32(ce)))
	eq = base.B2i32(ep == S)
	if ep == S {
		aZ = eq
		goto y
	}
	if cf != 0 {
		ce = ce + 4
		cf = cf - 1
		goto cK
	}
	aZ = eq
	goto y
cJ:
	et = 0
	goto bH
bI:
	g = 0
	goto b
cH:
	base.MemoryCopy(m, ex, b3+N+2, ay)
	goto cI
bj:
	i9 = Fn11765(m, e)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ch = ja
	goto bk
bl:
	a3 = 0
	goto ad
bn:
	a3 = 0
	goto ad
bo:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if jg&1 != 0 {
		goto cL
	}
	eO = a4
cM:
	a5 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	eP = base.B2i32(a5 == H)
	if a5 == H {
		a6 = eP
		goto G
	}
	if a5 != 0 {
		eO = a5
		goto cM
	}
	a6 = eP
G:
	eQ = a6
cN:
	if eQ == 0 {
		goto h
	}
	goto bp
cL:
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+272))
	if eL == 0 {
		goto cO
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a4)+288))
	cn = jh
	co = eL - 1
cP:
	eM = *(*int32)(unsafe.Add(a, uint32(cn)))
	eN = base.B2i32(eM == H)
	if eM == H {
		a6 = eN
		goto G
	}
	if co != 0 {
		cn = cn + 4
		co = co - 1
		goto cP
	}
	a6 = eN
	goto G
cO:
	eQ = 0
	goto cN
bq:
	ji = Fn11765(m, e)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cp = jj
	goto br
bs:
	a9 = 0
	goto ag
bu:
	a9 = 0
	goto ag
bv:
	jr = *(*int32)(unsafe.Add(a, uint32(cv)+216))
	if jr != 0 {
		goto bw
	}
	u = h
	v = e
	O = ag
	goto f
bx:
	e3 = e2
	goto by
bz:
	cx = cw
cQ:
	if ah == cx {
		goto cR
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if e4 != 0 {
		cx = e4
		goto cQ
	}
	goto bA
cR:
	cz = 1
	goto ai
bB:
	cz = 0
	goto ai
bD:
	e6 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if e6 != 0 {
		cy = e6
		goto bC
	}
	goto bE
ax:
	Fn9622(m, c)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	I = h
	V = e
	goto j
aj:
	if az == 0 {
		I = h
		V = e
		goto j
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)+260))
	if fg != 0 {
		goto cS
	}
	jH = Fn11576(m, az, h, 0)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	bd = jH
cT:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd == 0 {
		I = h
		V = e
		goto j
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+6)))
	if jJ&4 == 0 {
		fs = h
		ft = e
		goto ab
	}
	be = 1
	jK = *(*int32)(unsafe.Add(a, uint32(j)))
	if jK != 0 {
		k = h
		l = e
		n = be
		goto d
	}
	if l2 == 0 {
		goto H
	}
	aB = l2
cU:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+24)))
	if jL == 8 {
		goto cV
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if cD != 0 {
		goto cW
	}
cX:
	fh = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	if fh != 0 {
		aB = fh
		goto cU
	}
H:
	bf = 0
cY:
	if bf == 0 {
		k = h
		l = e
		n = be
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if bg != ai {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	k = h
	l = e
	n = be
	goto d
ak:
	jx = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+60))
	aA = m.T0[jy].(func(*base.Module, int32, int32, int32) int32)(m, j, h, 0)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA == 0 {
		I = h
		V = e
		goto j
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+271)))
	if jA != 1 {
		cC = aA
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if U == 0 {
		goto ax
	}
	if U == s {
		cC = aA
		goto ay
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if jB&1 != 0 {
		goto c1
	}
	fd = s
c2:
	bb = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	fe = base.B2i32(bb == U)
	if bb == U {
		bc = fe
		goto I
	}
	if bb != 0 {
		fd = bb
		goto c2
	}
	bc = fe
I:
	ff = bc
c3:
	if ff == 0 {
		goto ax
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	cC = jD
ay:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+6)))
	u = h
	v = e
	O = int32(uint32(jE&4) >> 2)
	goto f
c1:
	fa = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if fa == 0 {
		goto c4
	}
	jC = *(*int32)(unsafe.Add(a, uint32(s)+288))
	cA = jC
	cB = fa - 1
c5:
	fb = *(*int32)(unsafe.Add(a, uint32(cA)))
	fc = base.B2i32(fb == U)
	if fb == U {
		bc = fc
		goto I
	}
	if cB != 0 {
		cA = cA + 4
		cB = cB - 1
		goto c5
	}
	bc = fc
	goto I
c4:
	ff = 0
	goto c3
cS:
	jF = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, az, h)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	bd = jF
	goto cT
cV:
	jM = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bf = jM
	goto cY
cW:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if jN != 1 {
		goto H
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if jO != 0 {
		goto H
	}
	goto cX
cZ:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if jP&1 != 0 {
		goto c6
	}
	fl = bg
c7:
	bh = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	fm = base.B2i32(bh == ai)
	if bh == ai {
		bi = fm
		goto J
	}
	if bh != 0 {
		fl = bh
		goto c7
	}
	bi = fm
J:
	fn = bi
c8:
	if fn == 0 {
		k = h
		l = e
		n = be
		goto d
	}
	goto c0
c6:
	fi = *(*int32)(unsafe.Add(a, uint32(bg)+272))
	if fi == 0 {
		goto c9
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bg)+288))
	cE = jQ
	cF = fi - 1
da:
	fj = *(*int32)(unsafe.Add(a, uint32(cE)))
	fk = base.B2i32(fj == ai)
	if fj == ai {
		bi = fk
		goto J
	}
	if cF != 0 {
		cE = cE + 4
		cF = cF - 1
		goto da
	}
	bi = fk
	goto J
c9:
	fn = 0
	goto c8
bh:
	k = I
	l = V
	n = 0
	goto d
bi:
	jS = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fp = 16
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I + fp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jS + fp
	fq = 0
	jT = Fn11843(m, l5, fq, 9280988, b+144)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	k = I
	l = V
	n = fq
	goto d
bf:
	if l5 == 0 {
		goto db
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fu = 16
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jY + fu
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jX + fu
	fv = 0
	jZ = Fn11843(m, l5, fv, 9252187, b+192)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	k = u
	l = v
	n = fv
	goto d
db:
	k = u
	l = v
	n = 0
	goto d
aa:
	if bj&1 != 0 {
		k = u
		l = v
		n = aC
		goto d
	}
	cH = 0
	if l2 == cH {
		ak = cH
		goto az
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if fy == 0 {
		ak = cH
		goto az
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	ak = j6
az:
	j7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if j7 == ak {
		k = u
		l = v
		n = aC
		goto d
	}
	if bj&4 == 0 {
		goto dc
	}
dd:
	if l5 == 0 {
		goto de
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fE != 0 {
		goto df
	}
dg:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)))
	fF = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if fF&4 != 0 {
		goto dh
	}
	fG = 8905830
di:
	if fF&1 != 0 {
		goto dj
	}
	fH = fG
dk:
	ka = *(*int32)(unsafe.Add(a, uint32(d)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(c)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fH
	fI = 16
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kd + fI
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kb + fI
	fJ = 0
	ke = Fn11843(m, l5, fJ, 9252224, b+176)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	k = u
	l = v
	n = fJ
	goto d
bg:
	k = u
	l = v
	n = 0
	goto d
dc:
	fz = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fz != 0 {
		goto dl
	}
	fA = aj
dm:
	cI = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	if cI != 0 {
		goto dn
	}
do:
	if ak == 0 {
		goto dp
	}
	cK = ak
dq:
	fC = base.B2i32(cI == cK)
	if fC == 0 {
		goto dr
	}
ds:
	cL = fC
aA:
	if cL != 0 {
		k = u
		l = v
		n = aC
		goto d
	}
	goto dd
dl:
	fA = fz
	goto dm
dn:
	cJ = cI
dt:
	if ak == cJ {
		goto du
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if fB != 0 {
		cJ = fB
		goto dt
	}
	goto do
du:
	cL = 1
	goto aA
dp:
	cL = 0
	goto aA
dr:
	fD = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if fD != 0 {
		cK = fD
		goto dq
	}
	goto ds
de:
	k = u
	l = v
	n = 0
	goto d
df:
	Fn9438(m, fE)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto dg
dh:
	fG = 8788201
	goto di
dj:
	fH = 8968932
	goto dk
e:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if mm&64 != 0 {
		goto aB
	}
	mn = *(*int32)(unsafe.Add(a, uint32(p)))
	hv = mn - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = hv
	if hv != 0 {
		goto aB
	}
	Fn9438(m, p)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
aB:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if mp&64 != 0 {
		goto aC
	}
	mq = *(*int32)(unsafe.Add(a, uint32(o)))
	hw = mq - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = hw
	if hw != 0 {
		goto aC
	}
	Fn9438(m, o)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
aC:
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	if hx == 0 {
		g = q
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(hx)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ms
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	if hy == 0 {
		g = q
		goto b
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+4)))
	if mt&16 == 0 {
		g = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	g = q
	goto b
g:
	aL = 1
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if dr == 0 {
		o = w
		p = x
		q = aL
		goto e
	}
	if R != 0 {
		o = w
		p = x
		q = aL
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bM&64 != 0 {
		goto dv
	}
	if bM&16 != 0 {
		goto aD
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if l7 != 0 {
		goto aD
	}
	if l5 == 0 {
		goto dw
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	hh = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l9 + hh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l8 + hh
	hi = 0
	ma = Fn11843(m, l5, hi, 8403056, b+32)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	o = w
	p = x
	q = hi
	goto e
aE:
	w = hd
	x = he
	R = 0
	goto g
l:
	if l5 == 0 {
		goto dx
	}
	ha = *(*int32)(unsafe.Add(a, uint32(d)))
	if ha != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 16
	hc = 0
	lV = Fn11843(m, l5, hc, 8440465, b)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	o = L
	p = Y
	q = hc
	goto e
m:
	gp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gp == 0 {
		goto dz
	}
	c1 = gp
dA:
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(am)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(c2+(lb|c1)<<2)))
	if gq == -1 {
		goto dB
	}
	c3 = gq + c2
	gr = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if gr == f {
		c5 = c3
		goto aF
	}
	bu = c3
	bv = gr
dC:
	lc = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if lc != c1 {
		goto K
	}
	if bv == 0 {
		goto K
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gs != ld {
		goto K
	}
	le = Fn27942(m, bv+16, f+16, gs)
	a = m.M
	if le == 0 {
		c5 = bu
		goto aF
	}
K:
	gt = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if gt == -1 {
		goto dD
	}
	c4 = gt + c2
	gu = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if gu != f {
		bu = c4
		bv = gu
		goto dC
	}
	c5 = c4
aF:
	bw = c5
aG:
	if bw == 0 {
		goto aH
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	gv = 0
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+4)))
	if base.B2i32(l2 == gv)|base.B2i32(lf&8 == gv)|an != 0 {
		goto i
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if gw == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	if K == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if K != bx {
		goto dE
	}
dF:
	gD = K + 44
	gE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gE == 0 {
		goto dG
	}
	c9 = gE
dH:
	da = *(*int32)(unsafe.Add(a, uint32(gD)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(da+(lk|c9)<<2)))
	if gF == -1 {
		goto dI
	}
	db = gF + da
	gG = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if gG == f {
		dd = db
		goto aI
	}
	bA = db
	bB = gG
dJ:
	ll = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if ll != c9 {
		goto L
	}
	if bB == 0 {
		goto L
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gH != lm {
		goto L
	}
	ln = Fn27942(m, bB+16, f+16, gH)
	a = m.M
	if ln == 0 {
		dd = bA
		goto aI
	}
L:
	gI = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if gI == -1 {
		goto dK
	}
	dc = gI + da
	gJ = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	if gJ != f {
		bA = dc
		bB = gJ
		goto dJ
	}
	dd = dc
aI:
	bC = dd
aJ:
	if bC == 0 {
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(de)+4)))
	if lo&4 == 0 {
		goto i
	}
	lp = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if lp != K {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de
i:
	ao = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	gK = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if gK&1 != 0 {
		w = i
		x = f
		R = ao
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if df == 0 {
		w = i
		x = f
		R = ao
		goto g
	}
	lq = *(*int32)(unsafe.Add(a, uint32(j)))
	if lq != 0 {
		goto dL
	}
	ls = *(*int32)(unsafe.Add(a, uint32(df)+220))
	if ls == 0 {
		w = i
		x = f
		R = ao
		goto g
	}
dM:
	gL = 0
	if l2 == gL {
		ap = gL
		goto aK
	}
	gM = 0
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if gN == gM {
		ap = gM
		goto aK
	}
	lt = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	ap = lt
aK:
	lu = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if ap == lu {
		w = i
		x = f
		R = ao
		goto g
	}
	if gK&4 != 0 {
		goto aH
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if gO != 0 {
		goto dN
	}
	gP = bD
dO:
	dg = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	if dg != 0 {
		goto dP
	}
dQ:
	if ap == 0 {
		goto dR
	}
	di = ap
dS:
	gR = base.B2i32(dg == di)
	if gR == 0 {
		goto dT
	}
dU:
	dj = gR
aL:
	if dj != 0 {
		w = i
		x = f
		R = ao
		goto g
	}
aH:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	gU = *(*int32)(unsafe.Add(a, uint32(j)))
	if gU == gT {
		goto aM
	}
	if t != aI {
		goto aM
	}
	if an == 0 {
		goto aN
	}
	gV = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if gV == 0 {
		goto aN
	}
	lv = Fn11568(m, gV, i)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lv
	o = i
	p = f
	q = 1
	goto e
U:
	if t != 0 {
		goto dV
	}
	if l5 == 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	f9 = 0
	kR = Fn11843(m, l5, f9, 8825832, b+112)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	g = f9
	goto b
aZ:
	fO = bk - 1
	if fO != 0 {
		bk = fO
		goto aY
	}
	bl = aD
	goto T
a0:
	cO = 0
	if l5 == cO {
		g = cO
		goto b
	}
	kq = Fn9494(m, 8825859)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = kq
	g = cO
	goto b
r:
	kI = Fn9625(m, C, z, l2, c, b+271, l5, base.B2i32(t|fQ != 0))
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if kI != 0 {
		goto ba
	}
	cX = 0
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if kK&64 != 0 {
		g = cX
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(C)))
	f7 = kL - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		g = cX
		goto b
	}
	Fn9438(m, C)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	g = cX
	goto b
V:
	if cR != 0 {
		goto dX
	}
	f6 = d
dY:
	aG = f6
	goto n
a2:
	kz = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aF = kz
	goto a5
a3:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if kA != 1 {
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	if kB != 0 {
		goto s
	}
	goto a4
a6:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if kC&1 != 0 {
		goto dZ
	}
	fX = bm
d0:
	bn = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	fY = base.B2i32(bn == z)
	if bn == z {
		bo = fY
		goto M
	}
	if bn != 0 {
		fX = bn
		goto d0
	}
	bo = fY
M:
	fZ = bo
d1:
	if fZ == 0 {
		aG = d
		goto n
	}
	goto a7
dZ:
	fU = *(*int32)(unsafe.Add(a, uint32(bm)+272))
	if fU == 0 {
		goto d2
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bm)+288))
	cT = kD
	cU = fU - 1
d3:
	fV = *(*int32)(unsafe.Add(a, uint32(cT)))
	fW = base.B2i32(fV == z)
	if fV == z {
		bo = fW
		goto M
	}
	if cU != 0 {
		cT = cT + 4
		cU = cU - 1
		goto d3
	}
	bo = fW
	goto M
d2:
	fZ = 0
	goto d1
a8:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if kE&1 != 0 {
		goto d4
	}
	f3 = z
d5:
	bp = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	f4 = base.B2i32(bp == al)
	if bp == al {
		bq = f4
		goto N
	}
	if bp != 0 {
		f3 = bp
		goto d5
	}
	bq = f4
N:
	f5 = bq
d6:
	if f5 == 0 {
		aG = d
		goto n
	}
	goto a9
d4:
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+272))
	if f0 == 0 {
		goto d7
	}
	kF = *(*int32)(unsafe.Add(a, uint32(z)+288))
	cV = kF
	cW = f0 - 1
d8:
	f1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	f2 = base.B2i32(f1 == al)
	if f1 == al {
		bq = f2
		goto N
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW - 1
		goto d8
	}
	bq = f2
	goto N
d7:
	f5 = 0
	goto d6
dX:
	f6 = cR + 16
	goto dY
dV:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if kN&64 == 0 {
		goto d9
	}
ea:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	f8 = 0
	kP = Fn11703(m, P, f8)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	i = P
	f = kP
	am = t + 44
	an = f8
	goto m
d9:
	kO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = kO + 1
	goto ea
dW:
	g = 0
	goto b
t:
	aH = cM - cP - 2
	D = Fn9485(m, aH&-8+24)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aH
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	gk = D + 16
	if aH != 0 {
		goto eb
	}
ec:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+gk))) = uint8(gl)
	bt = W + 44
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+271)))
	J = Fn11703(m, D, gl)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 == 0 {
		i = D
		f = J
		am = bt
		an = gj
		goto m
	}
	c0 = 1
	gm = *(*int32)(unsafe.Add(a, uint32(d)))
	if gm == 0 {
		i = D
		f = J
		am = bt
		an = c0
		goto m
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if k8 != 11 {
		i = D
		f = J
		am = bt
		an = c0
		goto m
	}
	mC = *(*int64)(unsafe.Add(a, uint32(J)+16))
	mD = *(*int64)(unsafe.Add(a, uint32(J+19)))
	if mC^8247343735774601055|(mD^8386676065534439023) != 0 {
		i = D
		f = J
		am = bt
		an = c0
		goto m
	}
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+188))
	*(*int32)(unsafe.Add(a, uint32(c))) = gn
	if gn == 0 {
		L = D
		Y = J
		goto l
	}
	hd = D
	he = J
	goto aE
X:
	if fQ != 0 {
		goto t
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k3
	Fn11863(m, 8192, 8912939, b+80)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto t
bb:
	gb = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if gb == 0 {
		goto ed
	}
	kX = *(*int32)(unsafe.Add(a, uint32(t)+288))
	cY = kX
	cZ = gb - 1
ee:
	gc = *(*int32)(unsafe.Add(a, uint32(cY)))
	gd = base.B2i32(gc == W)
	if gc == W {
		bs = gd
		goto u
	}
	if cZ != 0 {
		cY = cY + 4
		cZ = cZ - 1
		goto ee
	}
	bs = gd
	goto u
ed:
	gg = 0
	goto bd
be:
	g = 0
	goto b
eb:
	base.MemoryCopy(m, gk, Q+cP+2, aH)
	goto ec
dz:
	k9 = Fn11765(m, f)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c1 = la
	goto dA
dB:
	bw = 0
	goto aG
dD:
	bw = 0
	goto aG
dE:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if lg&1 != 0 {
		goto ef
	}
	gA = bx
eg:
	by = *(*int32)(unsafe.Add(a, uint32(gA)+8))
	gB = base.B2i32(by == K)
	if by == K {
		bz = gB
		goto O
	}
	if by != 0 {
		gA = by
		goto eg
	}
	bz = gB
O:
	gC = bz
eh:
	if gC == 0 {
		goto i
	}
	goto dF
ef:
	gx = *(*int32)(unsafe.Add(a, uint32(bx)+272))
	if gx == 0 {
		goto ei
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bx)+288))
	c7 = lh
	c8 = gx - 1
ej:
	gy = *(*int32)(unsafe.Add(a, uint32(c7)))
	gz = base.B2i32(gy == K)
	if gy == K {
		bz = gz
		goto O
	}
	if c8 != 0 {
		c7 = c7 + 4
		c8 = c8 - 1
		goto ej
	}
	bz = gz
	goto O
ei:
	gC = 0
	goto eh
dG:
	li = Fn11765(m, f)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = lj
	goto dH
dI:
	bC = 0
	goto aJ
dK:
	bC = 0
	goto aJ
dL:
	lr = *(*int32)(unsafe.Add(a, uint32(df)+216))
	if lr != 0 {
		goto dM
	}
	w = i
	x = f
	R = ao
	goto g
dN:
	gP = gO
	goto dO
dP:
	dh = dg
ek:
	if ap == dh {
		goto el
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	if gQ != 0 {
		dh = gQ
		goto ek
	}
	goto dQ
el:
	dj = 1
	goto aL
dR:
	dj = 0
	goto aL
dT:
	gS = *(*int32)(unsafe.Add(a, uint32(di)+8))
	if gS != 0 {
		di = gS
		goto dS
	}
	goto dU
aO:
	Fn9622(m, c)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	L = i
	Y = f
	goto l
aM:
	if aI == 0 {
		L = i
		Y = f
		goto l
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)+260))
	if g2 != 0 {
		goto em
	}
	lH = Fn11576(m, aI, i, 0)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	bG = lH
en:
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG == 0 {
		L = i
		Y = f
		goto l
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+6)))
	if lJ&4 == 0 {
		hd = i
		he = f
		goto aE
	}
	bH = 1
	lK = *(*int32)(unsafe.Add(a, uint32(j)))
	if lK != 0 {
		o = i
		p = f
		q = bH
		goto e
	}
	if l2 == 0 {
		goto P
	}
	aK = l2
eo:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+24)))
	if lL == 8 {
		goto ep
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if dn != 0 {
		goto eq
	}
er:
	g3 = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	if g3 != 0 {
		aK = g3
		goto eo
	}
P:
	bI = 0
es:
	if bI == 0 {
		o = i
		p = f
		q = bH
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ != aq {
		goto et
	}
eu:
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	o = i
	p = f
	q = bH
	goto e
aN:
	lx = *(*int32)(unsafe.Add(a, uint32(gU)+20))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+60))
	aJ = m.T0[ly].(func(*base.Module, int32, int32, int32) int32)(m, j, i, 0)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ == 0 {
		L = i
		Y = f
		goto l
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+271)))
	if lA != 1 {
		dm = aJ
		goto aP
	}
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if X == 0 {
		goto aO
	}
	if t == X {
		dm = aJ
		goto aP
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if lB&1 != 0 {
		goto ev
	}
	gZ = t
ew:
	bE = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	g0 = base.B2i32(bE == X)
	if bE == X {
		bF = g0
		goto Q
	}
	if bE != 0 {
		gZ = bE
		goto ew
	}
	bF = g0
Q:
	g1 = bF
ex:
	if g1 == 0 {
		goto aO
	}
	lD = *(*int32)(unsafe.Add(a, uint32(c)))
	dm = lD
aP:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+6)))
	w = i
	x = f
	R = int32(uint32(lE&4) >> 2)
	goto g
ev:
	gW = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if gW == 0 {
		goto ey
	}
	lC = *(*int32)(unsafe.Add(a, uint32(t)+288))
	dk = lC
	dl = gW - 1
ez:
	gX = *(*int32)(unsafe.Add(a, uint32(dk)))
	gY = base.B2i32(gX == X)
	if gX == X {
		bF = gY
		goto Q
	}
	if dl != 0 {
		dk = dk + 4
		dl = dl - 1
		goto ez
	}
	bF = gY
	goto Q
ey:
	g1 = 0
	goto ex
em:
	lF = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, aI, i)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	bG = lF
	goto en
ep:
	lM = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	bI = lM
	goto es
eq:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if lN != 1 {
		goto P
	}
	lO = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if lO != 0 {
		goto P
	}
	goto er
et:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if lP&1 != 0 {
		goto eA
	}
	g7 = bJ
eB:
	bK = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	g8 = base.B2i32(bK == aq)
	if bK == aq {
		bL = g8
		goto R
	}
	if bK != 0 {
		g7 = bK
		goto eB
	}
	bL = g8
R:
	g9 = bL
eC:
	if g9 == 0 {
		o = i
		p = f
		q = bH
		goto e
	}
	goto eu
eA:
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)+272))
	if g4 == 0 {
		goto eD
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bJ)+288))
	do = lQ
	dp = g4 - 1
eE:
	g5 = *(*int32)(unsafe.Add(a, uint32(do)))
	g6 = base.B2i32(g5 == aq)
	if g5 == aq {
		bL = g6
		goto R
	}
	if dp != 0 {
		do = do + 4
		dp = dp - 1
		goto eE
	}
	bL = g6
	goto R
eD:
	g9 = 0
	goto eC
dx:
	o = L
	p = Y
	q = 0
	goto e
dy:
	lS = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + dq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lS + dq
	hb = 0
	lT = Fn11843(m, l5, hb, 9280988, b+dq)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	o = L
	p = Y
	q = hb
	goto e
dv:
	if l5 == 0 {
		goto eF
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	hf = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lY + hf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lX + hf
	hg = 0
	lZ = Fn11843(m, l5, hg, 9252187, b - -64)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	o = w
	p = x
	q = hg
	goto e
eF:
	o = w
	p = x
	q = 0
	goto e
aD:
	if bM&1 != 0 {
		o = w
		p = x
		q = aL
		goto e
	}
	ds = 0
	if l2 == ds {
		as = ds
		goto aQ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if hj == 0 {
		as = ds
		goto aQ
	}
	mc = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	as = mc
aQ:
	md = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if md == as {
		o = w
		p = x
		q = aL
		goto e
	}
	if bM&4 == 0 {
		goto eG
	}
eH:
	if l5 == 0 {
		goto eI
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l5)))
	if hp != 0 {
		goto eJ
	}
eK:
	mf = *(*int32)(unsafe.Add(a, uint32(c)))
	hq = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	if hq&4 != 0 {
		goto eL
	}
	hr = 8905830
eM:
	if hq&1 != 0 {
		goto eN
	}
	hs = hr
eO:
	mg = *(*int32)(unsafe.Add(a, uint32(d)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(c)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hs
	ht = 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj + ht
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mh + ht
	hu = 0
	mk = Fn11843(m, l5, hu, 9252224, b+48)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	o = w
	p = x
	q = hu
	goto e
dw:
	o = w
	p = x
	q = 0
	goto e
eG:
	hk = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if hk != 0 {
		goto eP
	}
	hl = ar
eQ:
	dt = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	if dt != 0 {
		goto eR
	}
eS:
	if as == 0 {
		goto eT
	}
	dv = as
eU:
	hn = base.B2i32(dt == dv)
	if hn == 0 {
		goto eV
	}
eW:
	dw = hn
aR:
	if dw != 0 {
		o = w
		p = x
		q = aL
		goto e
	}
	goto eH
eP:
	hl = hk
	goto eQ
eR:
	du = dt
eX:
	if as == du {
		goto eY
	}
	hm = *(*int32)(unsafe.Add(a, uint32(du)+8))
	if hm != 0 {
		du = hm
		goto eX
	}
	goto eS
eY:
	dw = 1
	goto aR
eT:
	dw = 0
	goto aR
eV:
	ho = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if ho != 0 {
		dv = ho
		goto eU
	}
	goto eW
eI:
	o = w
	p = x
	q = 0
	goto e
eJ:
	Fn9438(m, hp)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto eK
eL:
	hr = 8788201
	goto eM
eN:
	hs = 8968932
	goto eO
}
func Fn17720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cP, cQ, cR, cS, cT, cU, cV, cW, D, E, a2, a5, bn, bo, bH, bI int64
	var am, b, c, d, e, f, g, h, bJ, k, l, n, bK, o, p, q int64
	var H, an, ao, bL, bM, I, ap, aq, bN, bO, J, ar, as, bP, bQ, K int64
	var at, au, bR, bS, L, av, aw, bT, bU, N, ax, ay, bV, bW, O, az int64
	var aA, bX, bY, P, aB, aC, bZ, b0, Q, aD, aE, b1, b2, R, aF, aG int64
	var b3, b4, S, aH, aI, b5, b6, T, aJ, aK, b7, b8, U, aL, aM, b9 int64
	var ca, a3, a6, aN, cb, cc, bp, bq, aO, cd, ce, cf, F, bF, V, a7 int64
	var cg, bG, br, bs, a8, a9, ba, bb, bc, W, bt, bu, bv, X, bw, ch int64
	var bx, by, bz, cX, r, s, t, u, v, w, Y, x, y, z, ci, A int64
	var B, C, Z, cY, bd, aP, cj, aa, cZ, be, aQ, ck, ab, c0, bf, aR int64
	var cl, ac, c1, bg, aS, cm, ad, bh, c2, aT, cn, ae, bi, c3, aU, co int64
	var af, bj, c4, aV, cp, ag, bk, c5, aW, cq, ah, bA, c6, aX, cr, ai int64
	var bB, c7, aY, cs, aj, bC, c8, aZ, ct, ak, bD, c9, a0, cu, G, bE int64
	var da, al, cv, a1, cw, db, a4, cx, bl, cy, dc, bm, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, cI, cJ int64
	var i, cK, j, cL, cM, cN, cO int32
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	cR = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	cS = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	cU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = l1
	cK = l2
	D = cW
	E = cS
	a2 = cV
	a5 = cR
	bn = cQ
	bo = cU
	bH = cP
	bI = cT
	for {
		am = *(*int64)(unsafe.Add(a, uint32(i)))
		b = 56
		c = 65280
		d = 40
		e = 16711680
		f = 24
		g = 4278190080
		h = 8
		bJ = am<<(uint(b)%64) | am&c<<(uint(d)%64) | (am&e<<(uint(f)%64) | am&g<<(uint(h)%64)) | (int64(uint64(am)>>(uint(h)%64))&g | int64(uint64(am)>>(uint(f)%64))&e | (int64(uint64(am)>>(uint(d)%64))&c | int64(uint64(am)>>(uint(b)%64))))
		k = 50
		l = 46
		n = 23
		bK = bJ + (base.I64_rotl(E, k) ^ base.I64_rotl(E, l) ^ base.I64_rotl(E, n) + bH + ((a5^bn)&E ^ bn)) + 4794697086780616226
		o = 36
		p = 30
		q = 25
		H = bK + ((a2^bo)&D ^ a2&bo + (base.I64_rotl(D, o) ^ base.I64_rotl(D, p) ^ base.I64_rotl(D, q)))
		an = bK + bI
		ao = *(*int64)(unsafe.Add(a, uint32(i)+8))
		bL = ao<<(uint(b)%64) | ao&c<<(uint(d)%64) | (ao&e<<(uint(f)%64) | ao&g<<(uint(h)%64)) | (int64(uint64(ao)>>(uint(h)%64))&g | int64(uint64(ao)>>(uint(f)%64))&e | (int64(uint64(ao)>>(uint(d)%64))&c | int64(uint64(ao)>>(uint(b)%64))))
		bM = bn + (an&(E^a5) ^ a5) + (base.I64_rotl(an, k) ^ base.I64_rotl(an, l) ^ base.I64_rotl(an, n)) + bL + 8158064640168781261
		I = base.I64_rotl(H, o) ^ base.I64_rotl(H, p) ^ base.I64_rotl(H, q) + (H&(D^a2) ^ D&a2) + bM
		ap = bM + bo
		aq = *(*int64)(unsafe.Add(a, uint32(i)+16))
		bN = aq<<(uint(b)%64) | aq&c<<(uint(d)%64) | (aq&e<<(uint(f)%64) | aq&g<<(uint(h)%64)) | (int64(uint64(aq)>>(uint(h)%64))&g | int64(uint64(aq)>>(uint(f)%64))&e | (int64(uint64(aq)>>(uint(d)%64))&c | int64(uint64(aq)>>(uint(b)%64))))
		bO = a5 + (ap&(an^E) ^ E) + (base.I64_rotl(ap, k) ^ base.I64_rotl(ap, l) ^ base.I64_rotl(ap, n)) + bN - 5349999486874862801
		J = base.I64_rotl(I, o) ^ base.I64_rotl(I, p) ^ base.I64_rotl(I, q) + (I&(H^D) ^ H&D) + bO
		ar = bO + a2
		as = *(*int64)(unsafe.Add(a, uint32(i)+24))
		bP = as<<(uint(b)%64) | as&c<<(uint(d)%64) | (as&e<<(uint(f)%64) | as&g<<(uint(h)%64)) | (int64(uint64(as)>>(uint(h)%64))&g | int64(uint64(as)>>(uint(f)%64))&e | (int64(uint64(as)>>(uint(d)%64))&c | int64(uint64(as)>>(uint(b)%64))))
		bQ = E + (ar&(an^ap) ^ an) + (base.I64_rotl(ar, k) ^ base.I64_rotl(ar, l) ^ base.I64_rotl(ar, n)) + bP - 1606136188198331460
		K = base.I64_rotl(J, o) ^ base.I64_rotl(J, p) ^ base.I64_rotl(J, q) + (J&(I^H) ^ I&H) + bQ
		at = D + bQ
		au = *(*int64)(unsafe.Add(a, uint32(i)+32))
		bR = au<<(uint(b)%64) | au&c<<(uint(d)%64) | (au&e<<(uint(f)%64) | au&g<<(uint(h)%64)) | (int64(uint64(au)>>(uint(h)%64))&g | int64(uint64(au)>>(uint(f)%64))&e | (int64(uint64(au)>>(uint(d)%64))&c | int64(uint64(au)>>(uint(b)%64))))
		bS = an + (at&(ap^ar) ^ ap) + (base.I64_rotl(at, k) ^ base.I64_rotl(at, l) ^ base.I64_rotl(at, n)) + bR + 4131703408338449720
		L = base.I64_rotl(K, o) ^ base.I64_rotl(K, p) ^ base.I64_rotl(K, q) + (K&(I^J) ^ I&J) + bS
		av = H + bS
		aw = *(*int64)(unsafe.Add(a, uint32(i)+40))
		bT = aw<<(uint(b)%64) | aw&c<<(uint(d)%64) | (aw&e<<(uint(f)%64) | aw&g<<(uint(h)%64)) | (int64(uint64(aw)>>(uint(h)%64))&g | int64(uint64(aw)>>(uint(f)%64))&e | (int64(uint64(aw)>>(uint(d)%64))&c | int64(uint64(aw)>>(uint(b)%64))))
		bU = ap + (av&(ar^at) ^ ar) + (base.I64_rotl(av, k) ^ base.I64_rotl(av, l) ^ base.I64_rotl(av, n)) + bT + 6480981068601479193
		N = base.I64_rotl(L, o) ^ base.I64_rotl(L, p) ^ base.I64_rotl(L, q) + (L&(J^K) ^ J&K) + bU
		ax = I + bU
		ay = *(*int64)(unsafe.Add(a, uint32(i)+48))
		bV = ay<<(uint(b)%64) | ay&c<<(uint(d)%64) | (ay&e<<(uint(f)%64) | ay&g<<(uint(h)%64)) | (int64(uint64(ay)>>(uint(h)%64))&g | int64(uint64(ay)>>(uint(f)%64))&e | (int64(uint64(ay)>>(uint(d)%64))&c | int64(uint64(ay)>>(uint(b)%64))))
		bW = ar + (ax&(av^at) ^ at) + (base.I64_rotl(ax, k) ^ base.I64_rotl(ax, l) ^ base.I64_rotl(ax, n)) + bV - 7908458776815382629
		O = base.I64_rotl(N, o) ^ base.I64_rotl(N, p) ^ base.I64_rotl(N, q) + (N&(L^K) ^ L&K) + bW
		az = J + bW
		aA = *(*int64)(unsafe.Add(a, uint32(i)+56))
		bX = aA<<(uint(b)%64) | aA&c<<(uint(d)%64) | (aA&e<<(uint(f)%64) | aA&g<<(uint(h)%64)) | (int64(uint64(aA)>>(uint(h)%64))&g | int64(uint64(aA)>>(uint(f)%64))&e | (int64(uint64(aA)>>(uint(d)%64))&c | int64(uint64(aA)>>(uint(b)%64))))
		bY = at + (az&(av^ax) ^ av) + (base.I64_rotl(az, k) ^ base.I64_rotl(az, l) ^ base.I64_rotl(az, n)) + bX - 6116909921290321640
		P = base.I64_rotl(O, o) ^ base.I64_rotl(O, p) ^ base.I64_rotl(O, q) + (O&(N^L) ^ N&L) + bY
		aB = K + bY
		aC = *(*int64)(unsafe.Add(a, uint32(i)+64))
		bZ = aC<<(uint(b)%64) | aC&c<<(uint(d)%64) | (aC&e<<(uint(f)%64) | aC&g<<(uint(h)%64)) | (int64(uint64(aC)>>(uint(h)%64))&g | int64(uint64(aC)>>(uint(f)%64))&e | (int64(uint64(aC)>>(uint(d)%64))&c | int64(uint64(aC)>>(uint(b)%64))))
		b0 = av + (aB&(ax^az) ^ ax) + (base.I64_rotl(aB, k) ^ base.I64_rotl(aB, l) ^ base.I64_rotl(aB, n)) + bZ - 2880145864133508542
		Q = base.I64_rotl(P, o) ^ base.I64_rotl(P, p) ^ base.I64_rotl(P, q) + (P&(O^N) ^ O&N) + b0
		aD = L + b0
		aE = *(*int64)(unsafe.Add(a, uint32(i)+72))
		b1 = aE<<(uint(b)%64) | aE&c<<(uint(d)%64) | (aE&e<<(uint(f)%64) | aE&g<<(uint(h)%64)) | (int64(uint64(aE)>>(uint(h)%64))&g | int64(uint64(aE)>>(uint(f)%64))&e | (int64(uint64(aE)>>(uint(d)%64))&c | int64(uint64(aE)>>(uint(b)%64))))
		b2 = ax + (aD&(az^aB) ^ az) + (base.I64_rotl(aD, k) ^ base.I64_rotl(aD, l) ^ base.I64_rotl(aD, n)) + b1 + 1334009975649890238
		R = base.I64_rotl(Q, o) ^ base.I64_rotl(Q, p) ^ base.I64_rotl(Q, q) + (Q&(O^P) ^ O&P) + b2
		aF = N + b2
		aG = *(*int64)(unsafe.Add(a, uint32(i)+80))
		b3 = aG<<(uint(b)%64) | aG&c<<(uint(d)%64) | (aG&e<<(uint(f)%64) | aG&g<<(uint(h)%64)) | (int64(uint64(aG)>>(uint(h)%64))&g | int64(uint64(aG)>>(uint(f)%64))&e | (int64(uint64(aG)>>(uint(d)%64))&c | int64(uint64(aG)>>(uint(b)%64))))
		b4 = az + (aF&(aB^aD) ^ aB) + (base.I64_rotl(aF, k) ^ base.I64_rotl(aF, l) ^ base.I64_rotl(aF, n)) + b3 + 2608012711638119052
		S = base.I64_rotl(R, o) ^ base.I64_rotl(R, p) ^ base.I64_rotl(R, q) + (R&(P^Q) ^ P&Q) + b4
		aH = O + b4
		aI = *(*int64)(unsafe.Add(a, uint32(i)+88))
		b5 = aI<<(uint(b)%64) | aI&c<<(uint(d)%64) | (aI&e<<(uint(f)%64) | aI&g<<(uint(h)%64)) | (int64(uint64(aI)>>(uint(h)%64))&g | int64(uint64(aI)>>(uint(f)%64))&e | (int64(uint64(aI)>>(uint(d)%64))&c | int64(uint64(aI)>>(uint(b)%64))))
		b6 = aB + (aH&(aD^aF) ^ aD) + (base.I64_rotl(aH, k) ^ base.I64_rotl(aH, l) ^ base.I64_rotl(aH, n)) + b5 + 6128411473006802146
		T = base.I64_rotl(S, o) ^ base.I64_rotl(S, p) ^ base.I64_rotl(S, q) + (S&(R^Q) ^ R&Q) + b6
		aJ = b6 + P
		aK = *(*int64)(unsafe.Add(a, uint32(i)+96))
		b7 = aK<<(uint(b)%64) | aK&c<<(uint(d)%64) | (aK&e<<(uint(f)%64) | aK&g<<(uint(h)%64)) | (int64(uint64(aK)>>(uint(h)%64))&g | int64(uint64(aK)>>(uint(f)%64))&e | (int64(uint64(aK)>>(uint(d)%64))&c | int64(uint64(aK)>>(uint(b)%64))))
		b8 = aD + (aJ&(aF^aH) ^ aF) + (base.I64_rotl(aJ, k) ^ base.I64_rotl(aJ, l) ^ base.I64_rotl(aJ, n)) + b7 + 8268148722764581231
		U = base.I64_rotl(T, o) ^ base.I64_rotl(T, p) ^ base.I64_rotl(T, q) + (T&(S^R) ^ S&R) + b8
		aL = b8 + Q
		aM = *(*int64)(unsafe.Add(a, uint32(i)+104))
		b9 = aM<<(uint(b)%64) | aM&c<<(uint(d)%64) | (aM&e<<(uint(f)%64) | aM&g<<(uint(h)%64)) | (int64(uint64(aM)>>(uint(h)%64))&g | int64(uint64(aM)>>(uint(f)%64))&e | (int64(uint64(aM)>>(uint(d)%64))&c | int64(uint64(aM)>>(uint(b)%64))))
		ca = aF + (aL&(aH^aJ) ^ aH) + (base.I64_rotl(aL, k) ^ base.I64_rotl(aL, l) ^ base.I64_rotl(aL, n)) + b9 - 9160688886553864527
		a3 = base.I64_rotl(U, o) ^ base.I64_rotl(U, p) ^ base.I64_rotl(U, q) + (U&(S^T) ^ S&T) + ca
		a6 = R + ca
		aN = *(*int64)(unsafe.Add(a, uint32(i)+112))
		cb = aN<<(uint(b)%64) | aN&c<<(uint(d)%64) | (aN&e<<(uint(f)%64) | aN&g<<(uint(h)%64)) | (int64(uint64(aN)>>(uint(h)%64))&g | int64(uint64(aN)>>(uint(f)%64))&e | (int64(uint64(aN)>>(uint(d)%64))&c | int64(uint64(aN)>>(uint(b)%64))))
		cc = aH + (a6&(aL^aJ) ^ aJ) + (base.I64_rotl(a6, k) ^ base.I64_rotl(a6, l) ^ base.I64_rotl(a6, n)) + cb - 7215885187991268811
		bp = base.I64_rotl(a3, o) ^ base.I64_rotl(a3, p) ^ base.I64_rotl(a3, q) + (a3&(U^T) ^ U&T) + cc
		bq = S + cc
		aO = *(*int64)(unsafe.Add(a, uint32(i)+120))
		cd = aO<<(uint(b)%64) | aO&c<<(uint(d)%64) | (aO&e<<(uint(f)%64) | aO&g<<(uint(h)%64)) | (int64(uint64(aO)>>(uint(h)%64))&g | int64(uint64(aO)>>(uint(f)%64))&e | (int64(uint64(aO)>>(uint(d)%64))&c | int64(uint64(aO)>>(uint(b)%64))))
		ce = aJ + (bq&(aL^a6) ^ aL) + (base.I64_rotl(bq, k) ^ base.I64_rotl(bq, l) ^ base.I64_rotl(bq, n)) + cd - 4495734319001033068
		cf = U
		F = base.I64_rotl(bp, o) ^ base.I64_rotl(bp, p) ^ base.I64_rotl(bp, q) + (bp&(U^a3) ^ U&a3) + ce
		bF = a3
		V = ce + T
		a7 = bp
		cg = aL
		bG = a6
		br = bq
		bs = bZ
		a8 = b1
		a9 = b3
		ba = b5
		bb = b7
		bc = b9
		W = cb
		bt = bT
		bu = bV
		bv = bX
		X = cd
		j = 23643040
		bw = bR
		ch = bJ
		bx = bL
		by = bN
		bz = bP
		cL = 0
		for {
			cM = j + 128
			cX = *(*int64)(unsafe.Add(a, uint32(cM)))
			r = 45
			s = 3
			t = 6
			u = 63
			v = 56
			w = 7
			Y = a8 + (base.I64_rotl(W, r) ^ base.I64_rotl(W, s) ^ int64(uint64(W)>>(uint(t)%64))) + ch + (base.I64_rotl(bx, u) ^ base.I64_rotl(bx, v) ^ int64(uint64(bx)>>(uint(w)%64)))
			x = 50
			y = 46
			z = 23
			ci = cX + (Y + (cg + (base.I64_rotl(V, x) ^ base.I64_rotl(V, y) ^ base.I64_rotl(V, z)) + ((bG^br)&V ^ bG)))
			A = 36
			B = 30
			C = 25
			Z = ci + ((bF^a7)&F ^ bF&a7 + (base.I64_rotl(F, A) ^ base.I64_rotl(F, B) ^ base.I64_rotl(F, C)))
			cY = *(*int64)(unsafe.Add(a, uint32(j+136)))
			bd = a9 + (base.I64_rotl(X, r) ^ base.I64_rotl(X, s) ^ int64(uint64(X)>>(uint(t)%64))) + bx + (base.I64_rotl(by, u) ^ base.I64_rotl(by, v) ^ int64(uint64(by)>>(uint(w)%64)))
			aP = cf + ci
			cj = cY + (bd + bG) + (aP&(V^br) ^ br) + (base.I64_rotl(aP, x) ^ base.I64_rotl(aP, y) ^ base.I64_rotl(aP, z))
			aa = base.I64_rotl(Z, A) ^ base.I64_rotl(Z, B) ^ base.I64_rotl(Z, C) + (Z&(F^a7) ^ F&a7) + cj
			cZ = *(*int64)(unsafe.Add(a, uint32(j+144)))
			be = ba + by + (base.I64_rotl(bz, u) ^ base.I64_rotl(bz, v) ^ int64(uint64(bz)>>(uint(w)%64))) + (base.I64_rotl(Y, r) ^ base.I64_rotl(Y, s) ^ int64(uint64(Y)>>(uint(t)%64)))
			aQ = bF + cj
			ck = cZ + (be + br) + (aQ&(V^aP) ^ V) + (base.I64_rotl(aQ, x) ^ base.I64_rotl(aQ, y) ^ base.I64_rotl(aQ, z))
			ab = base.I64_rotl(aa, A) ^ base.I64_rotl(aa, B) ^ base.I64_rotl(aa, C) + (aa&(F^Z) ^ F&Z) + ck
			c0 = *(*int64)(unsafe.Add(a, uint32(j+152)))
			bf = bb + bz + (base.I64_rotl(bw, u) ^ base.I64_rotl(bw, v) ^ int64(uint64(bw)>>(uint(w)%64))) + (base.I64_rotl(bd, r) ^ base.I64_rotl(bd, s) ^ int64(uint64(bd)>>(uint(t)%64)))
			aR = a7 + ck
			cl = c0 + (bf + V) + (aR&(aP^aQ) ^ aP) + (base.I64_rotl(aR, x) ^ base.I64_rotl(aR, y) ^ base.I64_rotl(aR, z))
			ac = base.I64_rotl(ab, A) ^ base.I64_rotl(ab, B) ^ base.I64_rotl(ab, C) + (ab&(aa^Z) ^ aa&Z) + cl
			c1 = *(*int64)(unsafe.Add(a, uint32(j+160)))
			bg = bc + bw + (base.I64_rotl(bt, u) ^ base.I64_rotl(bt, v) ^ int64(uint64(bt)>>(uint(w)%64))) + (base.I64_rotl(be, r) ^ base.I64_rotl(be, s) ^ int64(uint64(be)>>(uint(t)%64)))
			aS = F + cl
			cm = c1 + (aP + bg) + (aS&(aQ^aR) ^ aQ) + (base.I64_rotl(aS, x) ^ base.I64_rotl(aS, y) ^ base.I64_rotl(aS, z))
			ad = base.I64_rotl(ac, A) ^ base.I64_rotl(ac, B) ^ base.I64_rotl(ac, C) + (ac&(aa^ab) ^ aa&ab) + cm
			bh = W + bt + (base.I64_rotl(bu, u) ^ base.I64_rotl(bu, v) ^ int64(uint64(bu)>>(uint(w)%64))) + (base.I64_rotl(bf, r) ^ base.I64_rotl(bf, s) ^ int64(uint64(bf)>>(uint(t)%64)))
			c2 = *(*int64)(unsafe.Add(a, uint32(j+168)))
			aT = cm + Z
			cn = bh + c2 + aQ + (aT&(aS^aR) ^ aR) + (base.I64_rotl(aT, x) ^ base.I64_rotl(aT, y) ^ base.I64_rotl(aT, z))
			ae = base.I64_rotl(ad, A) ^ base.I64_rotl(ad, B) ^ base.I64_rotl(ad, C) + (ad&(ab^ac) ^ ab&ac) + cn
			bi = bu + X + (base.I64_rotl(bv, u) ^ base.I64_rotl(bv, v) ^ int64(uint64(bv)>>(uint(w)%64))) + (base.I64_rotl(bg, r) ^ base.I64_rotl(bg, s) ^ int64(uint64(bg)>>(uint(t)%64)))
			c3 = *(*int64)(unsafe.Add(a, uint32(j+176)))
			aU = aa + cn
			co = bi + c3 + aR + (aU&(aS^aT) ^ aS) + (base.I64_rotl(aU, x) ^ base.I64_rotl(aU, y) ^ base.I64_rotl(aU, z))
			af = base.I64_rotl(ae, A) ^ base.I64_rotl(ae, B) ^ base.I64_rotl(ae, C) + (ae&(ad^ac) ^ ad&ac) + co
			bj = base.I64_rotl(bs, u) ^ base.I64_rotl(bs, v) ^ int64(uint64(bs)>>(uint(w)%64)) + bv + Y + (base.I64_rotl(bh, r) ^ base.I64_rotl(bh, s) ^ int64(uint64(bh)>>(uint(t)%64)))
			c4 = *(*int64)(unsafe.Add(a, uint32(j+184)))
			aV = ab + co
			cp = bj + c4 + aS + (aV&(aT^aU) ^ aT) + (base.I64_rotl(aV, x) ^ base.I64_rotl(aV, y) ^ base.I64_rotl(aV, z))
			ag = base.I64_rotl(af, A) ^ base.I64_rotl(af, B) ^ base.I64_rotl(af, C) + (af&(ad^ae) ^ ad&ae) + cp
			bk = base.I64_rotl(a8, u) ^ base.I64_rotl(a8, v) ^ int64(uint64(a8)>>(uint(w)%64)) + bs + bd + (base.I64_rotl(bi, r) ^ base.I64_rotl(bi, s) ^ int64(uint64(bi)>>(uint(t)%64)))
			c5 = *(*int64)(unsafe.Add(a, uint32(j+192)))
			aW = ac + cp
			cq = bk + c5 + aT + (aW&(aV^aU) ^ aU) + (base.I64_rotl(aW, x) ^ base.I64_rotl(aW, y) ^ base.I64_rotl(aW, z))
			ah = base.I64_rotl(ag, A) ^ base.I64_rotl(ag, B) ^ base.I64_rotl(ag, C) + (ag&(af^ae) ^ af&ae) + cq
			bA = base.I64_rotl(a9, u) ^ base.I64_rotl(a9, v) ^ int64(uint64(a9)>>(uint(w)%64)) + a8 + be + (base.I64_rotl(bj, r) ^ base.I64_rotl(bj, s) ^ int64(uint64(bj)>>(uint(t)%64)))
			c6 = *(*int64)(unsafe.Add(a, uint32(j+200)))
			aX = ad + cq
			cr = bA + c6 + aU + (aX&(aV^aW) ^ aV) + (base.I64_rotl(aX, x) ^ base.I64_rotl(aX, y) ^ base.I64_rotl(aX, z))
			ai = base.I64_rotl(ah, A) ^ base.I64_rotl(ah, B) ^ base.I64_rotl(ah, C) + (ah&(af^ag) ^ af&ag) + cr
			bB = base.I64_rotl(ba, u) ^ base.I64_rotl(ba, v) ^ int64(uint64(ba)>>(uint(w)%64)) + a9 + bf + (base.I64_rotl(bk, r) ^ base.I64_rotl(bk, s) ^ int64(uint64(bk)>>(uint(t)%64)))
			c7 = *(*int64)(unsafe.Add(a, uint32(j+208)))
			aY = ae + cr
			cs = bB + c7 + aV + (aY&(aW^aX) ^ aW) + (base.I64_rotl(aY, x) ^ base.I64_rotl(aY, y) ^ base.I64_rotl(aY, z))
			aj = base.I64_rotl(ai, A) ^ base.I64_rotl(ai, B) ^ base.I64_rotl(ai, C) + (ai&(ag^ah) ^ ag&ah) + cs
			bC = base.I64_rotl(bb, u) ^ base.I64_rotl(bb, v) ^ int64(uint64(bb)>>(uint(w)%64)) + ba + bg + (base.I64_rotl(bA, r) ^ base.I64_rotl(bA, s) ^ int64(uint64(bA)>>(uint(t)%64)))
			c8 = *(*int64)(unsafe.Add(a, uint32(j+216)))
			aZ = af + cs
			ct = bC + c8 + aW + (aZ&(aY^aX) ^ aX) + (base.I64_rotl(aZ, x) ^ base.I64_rotl(aZ, y) ^ base.I64_rotl(aZ, z))
			ak = base.I64_rotl(aj, A) ^ base.I64_rotl(aj, B) ^ base.I64_rotl(aj, C) + (aj&(ai^ah) ^ ai&ah) + ct
			bD = base.I64_rotl(bc, u) ^ base.I64_rotl(bc, v) ^ int64(uint64(bc)>>(uint(w)%64)) + bb + bh + (base.I64_rotl(bB, r) ^ base.I64_rotl(bB, s) ^ int64(uint64(bB)>>(uint(t)%64)))
			c9 = *(*int64)(unsafe.Add(a, uint32(j+224)))
			a0 = ct + ag
			cu = bD + c9 + aX + (a0&(aY^aZ) ^ aY) + (base.I64_rotl(a0, x) ^ base.I64_rotl(a0, y) ^ base.I64_rotl(a0, z))
			G = base.I64_rotl(ak, A) ^ base.I64_rotl(ak, B) ^ base.I64_rotl(ak, C) + (ak&(ai^aj) ^ ai&aj) + cu
			bE = base.I64_rotl(W, u) ^ base.I64_rotl(W, v) ^ int64(uint64(W)>>(uint(w)%64)) + bc + bi + (base.I64_rotl(bC, r) ^ base.I64_rotl(bC, s) ^ int64(uint64(bC)>>(uint(t)%64)))
			da = *(*int64)(unsafe.Add(a, uint32(j+232)))
			al = cu + ah
			cv = bE + da + aY + (al&(aZ^a0) ^ aZ) + (base.I64_rotl(al, x) ^ base.I64_rotl(al, y) ^ base.I64_rotl(al, z))
			a1 = base.I64_rotl(G, A) ^ base.I64_rotl(G, B) ^ base.I64_rotl(G, C) + (G&(aj^ak) ^ aj&ak) + cv
			cw = base.I64_rotl(X, u) ^ base.I64_rotl(X, v) ^ int64(uint64(X)>>(uint(w)%64)) + W + bj + (base.I64_rotl(bD, r) ^ base.I64_rotl(bD, s) ^ int64(uint64(bD)>>(uint(t)%64)))
			db = *(*int64)(unsafe.Add(a, uint32(j+240)))
			a4 = ai + cv
			cx = cw + db + aZ + (a4&(al^a0) ^ a0) + (base.I64_rotl(a4, x) ^ base.I64_rotl(a4, y) ^ base.I64_rotl(a4, z))
			bl = base.I64_rotl(a1, A) ^ base.I64_rotl(a1, B) ^ base.I64_rotl(a1, C) + (a1&(G^ak) ^ G&ak) + cx
			cy = base.I64_rotl(Y, u) ^ base.I64_rotl(Y, v) ^ int64(uint64(Y)>>(uint(w)%64)) + X + bk + (base.I64_rotl(bE, r) ^ base.I64_rotl(bE, s) ^ int64(uint64(bE)>>(uint(t)%64)))
			dc = *(*int64)(unsafe.Add(a, uint32(j+248)))
			bm = cx + aj
			cz = cy + dc + a0 + (bm&(al^a4) ^ al) + (base.I64_rotl(bm, x) ^ base.I64_rotl(bm, y) ^ base.I64_rotl(bm, z))
			cA = base.I64_rotl(bl, A) ^ base.I64_rotl(bl, B) ^ base.I64_rotl(bl, C) + (bl&(G^a1) ^ G&a1) + cz
			cB = cz + ak
			cN = cL + 16
			if uint32(cN) < 64 {
				cf = G
				F = cA
				bF = a1
				V = cB
				a7 = bl
				cg = al
				bG = a4
				br = bm
				bs = bk
				a8 = bA
				a9 = bB
				ba = bC
				bb = bD
				bc = bE
				W = cw
				bt = bh
				bu = bi
				bv = bj
				X = cy
				j = cM
				bw = bg
				ch = Y
				bx = bd
				by = be
				bz = bf
				cL = cN
				continue
			}
			break
			break
		}
		cC = al + bH
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cC
		cD = a4 + bn
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cD
		cE = bm + a5
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cE
		cF = cB + E
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cF
		cG = G + bI
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cG
		cH = a1 + bo
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cH
		cI = bl + a2
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
		cJ = cA + D
		*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
		cO = cK - 1
		if cO != 0 {
			i = i + 128
			cK = cO
			D = cJ
			E = cF
			a2 = cI
			a5 = cE
			bn = cD
			bo = cH
			bH = cC
			bI = cG
			continue
		}
		break
		break
	}
	return
}
func Fn20058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, dv, e, a6, dw, a7, ah, dx, a8, a9, N, ai, x, dy, dz, ba int32
	var dA, dB, dC, O, dD, dE, dF, dG, dH, aj, dI, dJ, dK, ak, dL, dM int32
	var bb, dN, c, bc, l, dO, dP, C, dQ, al, bd, g, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, be, d5, bf, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, bg, bh, n, bi, eq, er, es, am, et, an, bj, bk, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, bl, bm, eP, bn, D, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, bo, e2, e3, e4, P, e5, e6, e7, e8, e9, ao, fa, fb int32
	var fc, ap, fd, fe, bp, ff, fg, d, bq, br, aq, Q, bs, fh, fi, ar int32
	var R, fj, fk, bt, fl, fm, bu, s, fn, fo, fp, bv, fq, as, fr, fs int32
	var at, au, ft, av, fu, bw, bx, fv, by, bz, fw, bA, fx, bB, bC, fy int32
	var bD, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, bE, bF, aw, ax, ay int32
	var bG, bH, bI, bJ, bK, bL, h, i, bM, bN, az, bO, E, aA, fJ, bP int32
	var bQ, aB, b, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, bR, bS int32
	var fV, bT, bU, bV, aC, bW, aD, bX, bY, S, bZ, aE, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, b0, f6, f7, f8, f9, b1, ga, b2, aF, aG int32
	var b3, b4, gb, gc, gd, b5, ge, b6, gf, gg, gh, gi, b7, gj, b8, F int32
	var gk, b9, ca, aH, T, o, gl, gm, gn, gp, gq, cb, gr, U, gs, gt int32
	var aI, gu, cc, gv, y, cd, gw, G, gx, gy, gz, gA, aJ, t, gB, gC int32
	var V, aK, ce, cf, cg, gD, ch, W, ci, gE, gF, cj, ck, gG, cl, aL int32
	var cm, p, gH, gI, gJ, gK, gL, cn, gM, X, gN, gO, aM, gP, co, gQ int32
	var z, cp, gR, H, gS, gT, gU, gV, aN, u, gW, gX, Y, aO, cq, cr int32
	var cs, gY, ct, Z, cu, gZ, g0, cv, cw, g1, cx, aP, aQ, aR, cy, g2 int32
	var aS, cz, cA, aa, cB, g3, f, cC, g4, cD, cE, g5, aT, g6, aU, aV int32
	var cF, g7, g8, g9, q, ha, hb, hc, hd, he, hf, cG, hg, hh, cH, hi int32
	var hj, cI, aW, hk, hl, cJ, hm, cK, hn, ho, aX, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, aY, cL, cM, cN, cO, cP, hQ, hR, hS, cQ int32
	var cR, hT, hU, hV, hW, cS, hX, cT, aZ, hY, cU, cV, ab, cW, hZ, cX int32
	var cY, cZ, c0, h0, a0, h1, I, c1, c2, h2, h3, h4, h5, a1, h6, h7 int32
	var h8, h9, ia, ac, c3, c4, ad, ib, ic, id, ie, ig, ih, ii, ij, c5 int32
	var ik, il, im, in, ae, c6, io, ip, iq, ir, is, J, c7, it, a2, c8 int32
	var a3, iu, A, c9, da, iv, K, L, iw, db, dc, dd, de, df, v, a4 int32
	var ix, iy, iz, af, iA, iB, iC, iD, iE, iF, a5, iG, dg, dh, iH, iI int32
	var iJ, r, di, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, ag, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, k int32
	var dj, dk, dl, dm, B, dn, do, dp, dq, dr, w, ds, dt, du, i5 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dJ, dX, dZ, ea, ec, ek, em, ez, eB, eJ, eL, eU, eW, fb, fD, fF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fP, fR, f0, f2, gy, gT, g8, hc, he, hg, hu, hA, hC, hK, hM, h3
	_, _, _, _, _, _ = ir, iI, iP, iR, iZ, i1
	j = 0
	dv = m.G0
	e = dv - 128
	m.G0 = e
	if l1 != 0 {
		goto V
	}
W:
	a7 = 2
	ah = 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+86)))
	if dx == a7 {
		N = ah
		ai = a7
		x = ah
		goto x
	}
	a8 = ah
X:
	a9 = l5 & 128
	N = a8
	ai = int32(uint32(a9) >> 6)
	x = int32(uint32(a9) >> 7)
x:
	dy = *(*int32)(unsafe.Add(a, _consts[15]))
	if dy != 0 {
		goto Y
	}
	dM = *(*int32)(unsafe.Add(a, _consts[16]))
	bb = m.T0[dM].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if bb != 0 {
		c = bb
		goto h
	}
	k = 7
b:
	m.G0 = e + 128
	return k
V:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dw = Fn27948(m, l1, 9156715)
	a = m.M
	if dw == 0 {
		goto Z
	}
	if a6 != 0 {
		a8 = j
		goto X
	}
	goto W
Z:
	N = base.B2i32(a6 == 0)
	ai = 2
	x = 1
	goto x
h:
	if (N|x)&1 != 0 {
		goto aa
	}
	bc = l5
ab:
	if int32(uint32(l5&256)>>8) != 0 {
		goto ac
	}
	l = l5
ad:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(dO)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c
	if N != 0 {
		goto f
	}
	if x&base.B2i32(l&64 == 0) != 0 {
		goto f
	}
	if l&131072 == 0 {
		goto f
	}
	if l1 != 0 {
		goto ae
	}
	C = 1
af:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = dQ + 1
	if C < al {
		goto ag
	}
	bd = C
ah:
	g = Fn19863(m, base.I64_extend_i32_u(bd))
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(dS)
	if g == 0 {
		goto ai
	}
	if x != 0 {
		goto aj
	}
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	be = m.T0[d4].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, al, g)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bf = 512
	if be|bf == bf {
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d6 != 0 {
		goto ak
	}
al:
	ee = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[ee].(func(*base.Module, int32))(m, g)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[15]))
	if eg != 0 {
		goto am
	}
an:
	eo = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[eo].(func(*base.Module, int32))(m, c)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	k = be
	goto b
Y:
	dz = *(*int32)(unsafe.Add(a, _consts[18]))
	ba = m.T0[dz].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(dB) <= 47 {
		goto ao
	}
ap:
	dj = *(*int64)(unsafe.Add(a, _consts[20]))
	if dj <= 0 {
		goto j
	}
	dk = base.I64_extend_i32_s(ba)
	dl = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	if dj-dk <= dl {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
j:
	dC = *(*int32)(unsafe.Add(a, _consts[16]))
	O = m.T0[dC].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if O == 0 {
		goto ar
	}
	dE = *(*int32)(unsafe.Add(a, _consts[23]))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, _consts[21]))
	aj = dF + dH
	*(*int32)(unsafe.Add(a, _consts[21])) = aj
	dI = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(dI) < uint32(aj) {
		goto as
	}
at:
	dJ = 25702052
	dK = *(*int32)(unsafe.Add(a, _consts[25]))
	ak = dK + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = ak
	dL = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(ak) <= uint32(dL) {
		c = O
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = ak
	c = O
	goto h
a:
	return 0
ao:
	*(*int32)(unsafe.Add(a, _consts[19])) = 48
	goto ap
aq:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	dm = *(*int64)(unsafe.Add(a, _consts[27]))
	if dm == 0 {
		goto j
	}
	if dl < dm-dk {
		goto j
	}
	k = 7
	goto b
ar:
	k = 7
	goto b
as:
	*(*int32)(unsafe.Add(a, _consts[24])) = aj
	goto at
aa:
	bc = l5&-769 | 512
	goto ab
ac:
	l = bc
	goto ad
g:
	iV = *(*int32)(unsafe.Add(a, _consts[15]))
	if iV != 0 {
		goto au
	}
av:
	i3 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[i3].(func(*base.Module, int32))(m, c)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = ag
	goto b
c:
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if di != 0 {
		goto aw
	}
ax:
	iL = *(*int32)(unsafe.Add(a, _consts[15]))
	if iL != 0 {
		goto ay
	}
az:
	iT = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[iT].(func(*base.Module, int32))(m, d)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	ag = r
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(a4)+52))
	if iy == 0 {
		goto aA
	}
aB:
	a5 = 0
	iG = *(*int32)(unsafe.Add(a, uint32(v)))
	dg = *(*int32)(unsafe.Add(a, uint32(iG)+64))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == a5 {
		k = a5
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(dh)+40))
	iI = m.T0[iH].(func(*base.Module, int32, int32, int32) int32)(m, dg, 30, v+4)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	k = a5
	goto b
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if c7 <= 0 {
		v = J
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a2 = it + 4
	c8 = c7
aC:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto z
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+9)))
	if iu == 0 {
		goto z
	}
	A = a3
aD:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if c9 != 0 {
		A = c9
		goto aD
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(da) < uint32(iv) {
		goto aE
	}
	K = A
aF:
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L == 0 {
		goto aG
	}
	iw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(iw) < uint32(da) {
		K = L
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	db = L
	dc = c
	dd = K
	de = 28
aH:
	*(*int32)(unsafe.Add(a, uint32(de+c))) = dd
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(db)+28)) = dc
	v = J
	goto d
k:
	bq = 0
	base.MemoryFill(m, d, bq, int32(92))
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 4096
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = l4 | ai
	Q = aq & 2
	if Q != 0 {
		goto aI
	}
	if l1 == 0 {
		goto aJ
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fl == 0 {
		goto aK
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = fm + 1
	s = Fn19863(m, base.I64_extend_i32_s(bu)<<1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if s == 0 {
		goto aL
	}
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bv = m.T0[fp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, bu, s)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if bv == 512 {
		goto aM
	}
	as = bv
aN:
	fr = Fn27955(m, s)
	a = m.M
	fs = Fn27955(m, l1)
	a = m.M
	at = l1 + fs&1073741823
	au = at + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if ft != 0 {
		goto aO
	}
	bA = at
aP:
	if as == 0 {
		goto aQ
	}
	bD = as
aR:
	fz = *(*int32)(unsafe.Add(a, _consts[15]))
	if fz != 0 {
		goto aS
	}
aT:
	fH = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[fH].(func(*base.Module, int32))(m, s)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	r = bD
	goto c
aU:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if fg == 0 {
		v = D
		goto d
	}
	J = D
	goto y
f:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[15]))
	if e0 != 0 {
		goto aV
	}
	fe = *(*int32)(unsafe.Add(a, _consts[16]))
	bp = m.T0[fe].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if bp != 0 {
		d = bp
		goto k
	}
	ag = 7
	goto g
ae:
	dP = Fn27955(m, l1)
	a = m.M
	C = dP&1073741823 + 1
	goto af
ag:
	bd = al
	goto ah
ai:
	dT = *(*int32)(unsafe.Add(a, _consts[15]))
	if dT != 0 {
		goto aW
	}
aX:
	d1 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[d1].(func(*base.Module, int32))(m, c)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	k = 7
	goto b
aW:
	dU = *(*int32)(unsafe.Add(a, _consts[23]))
	dV = m.T0[dU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = 25702016
	dY = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = dY - dV
	dZ = 25702052
	d0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = d0 - 1
	goto aX
i:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[28]))
	if bh == bg {
		D = bg
		goto A
	}
	n = bh
aY:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	eq = *(*int32)(unsafe.Add(a, uint32(bi)+184))
	er = Fn27948(m, g, eq)
	a = m.M
	if er != 0 {
		goto B
	}
	es = *(*int32)(unsafe.Add(a, uint32(bi)))
	if es != l0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 < am {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	eP = *(*int32)(unsafe.Add(a, uint32(n)+68))
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = eP + 1
	D = n
A:
	eQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if eQ != 0 {
		goto a1
	}
a2:
	eY = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[eY].(func(*base.Module, int32))(m, g)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if D != 0 {
		goto aU
	}
	goto f
aj:
	if C == 0 {
		goto i
	}
	base.MemoryCopy(m, g, l1, C)
	goto i
ak:
	d7 = *(*int32)(unsafe.Add(a, _consts[23]))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = 25702016
	eb = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eb - d8
	ec = 25702052
	ed = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ed - 1
	goto al
am:
	eh = *(*int32)(unsafe.Add(a, _consts[23]))
	ei = m.T0[eh].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = 25702016
	el = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = el - ei
	em = 25702052
	en = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = en - 1
	goto an
a3:
	D = 0
	goto A
B:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if bn != 0 {
		n = bn
		goto aY
	}
	goto a3
aZ:
	et = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	an = et + am<<4 - 12
	bj = am + 1
a4:
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if bk == 0 {
		goto C
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if eu != n {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, _consts[15]))
	if ev != 0 {
		goto a5
	}
a6:
	eD = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[eD].(func(*base.Module, int32))(m, g)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, _consts[15]))
	if eF != 0 {
		goto a7
	}
a8:
	eN = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[eN].(func(*base.Module, int32))(m, c)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	k = 19
	goto b
C:
	bl = 1
	bm = bj - bl
	if uint32(bl) < uint32(bm) {
		an = an - 16
		bj = bm
		goto a4
	}
	goto a0
a5:
	ew = *(*int32)(unsafe.Add(a, _consts[23]))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = 25702016
	eA = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eA - ex
	eB = 25702052
	eC = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = eC - 1
	goto a6
a7:
	eG = *(*int32)(unsafe.Add(a, _consts[23]))
	eH = m.T0[eG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = 25702016
	eK = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eK - eH
	eL = 25702052
	eM = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = eM - 1
	goto a8
a1:
	eR = *(*int32)(unsafe.Add(a, _consts[23]))
	eS = m.T0[eR].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = 25702016
	eV = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eV - eS
	eW = 25702052
	eX = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = eX - 1
	goto a2
aV:
	e1 = *(*int32)(unsafe.Add(a, _consts[18]))
	bo = m.T0[e1].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(e3) <= 91 {
		goto a9
	}
ba:
	dn = *(*int64)(unsafe.Add(a, _consts[20]))
	if dn <= 0 {
		goto l
	}
	do = base.I64_extend_i32_s(bo)
	dp = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	if dn-do <= dp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
l:
	e4 = *(*int32)(unsafe.Add(a, _consts[16]))
	P = m.T0[e4].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if P == 0 {
		goto bc
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[23]))
	e7 = m.T0[e6].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[21]))
	ao = e7 + e9
	*(*int32)(unsafe.Add(a, _consts[21])) = ao
	fa = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(fa) < uint32(ao) {
		goto bd
	}
be:
	fb = 25702052
	fc = *(*int32)(unsafe.Add(a, _consts[25]))
	ap = fc + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = ap
	fd = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(ap) <= uint32(fd) {
		d = P
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = ap
	d = P
	goto k
a9:
	*(*int32)(unsafe.Add(a, _consts[19])) = 92
	goto ba
bb:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	dq = *(*int64)(unsafe.Add(a, _consts[27]))
	if dq == 0 {
		goto l
	}
	if dp < dq-do {
		goto l
	}
	ag = 7
	goto g
bc:
	ag = 7
	goto g
bd:
	*(*int32)(unsafe.Add(a, _consts[24])) = ao
	goto be
D:
	aA = 7
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = 64
	if br <= bP {
		goto bf
	}
	bQ = br
bg:
	aB = (bQ + 7) & 2147483640
	dr = base.I64_extend_i32_u((fJ+aA)&-8+296) + (base.I64_extend_i32_s(E) + (base.I64_extend_i32_u(aB<<1) + base.I64_extend_i32_u(i*3))) + 26
	b = Fn19863(m, dr)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if b == 0 {
		goto bh
	}
	bR = base.I32_wrap_i64(dr)
	if bR != 0 {
		goto bi
	}
bj:
	bS = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = bS + (fV+7)&-8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = bT + aB
	bV = bU + aB
	*(*int32)(unsafe.Add(a, uint32(bV))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	aC = bV + 8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	if i != 0 {
		goto bk
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b0
E:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	if bN != 0 {
		goto bl
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if f6 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b1 = m.T0[f9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f7, f8, l&17334143, e+120)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	b2 = 1
	aF = *(*int32)(unsafe.Add(a, uint32(e)+120))
	aG = int32(uint32(aF)>>7) & b2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aG)
	if b1 != 0 {
		aU = b1
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 != 0 {
		goto bn
	}
	b5 = b2
bo:
	if aF&1 != 0 {
		goto e
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ge != 0 {
		goto bp
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gf = *(*int32)(unsafe.Add(a, uint32(b6)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+48))
	gh = m.T0[gg].(func(*base.Module, int32) int32)(m, b6)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh&4096 != 0 {
		goto bq
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gj = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(gj)+44))
	if b8 != 0 {
		goto br
	}
	b9 = 4096
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T == 0 {
		goto n
	}
	o = T + 1
bt:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	if gl != 0 {
		goto o
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(o-3))))
	if gm != 0 {
		goto o
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(o-4))))
	if gn != 0 {
		goto o
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(o-5))))
	if gp == 0 {
		goto bu
	}
o:
	o = o - 1
	goto bt
F:
	h = bH
	i = bI
	bM = bJ
	bN = bK
	az = j
	bO = bL
	E = 1
	goto D
p:
	bG = 0
	bH = bG
	bI = bG
	bJ = aw
	bK = ax
	bL = ay
	goto F
aI:
	if l1 == 0 {
		goto bv
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if fh == 0 {
		goto bw
	}
	fi = Fn27955(m, l1)
	a = m.M
	ar = fi + 1
	R = Fn19863(m, base.I64_extend_i32_u(ar))
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if R == 0 {
		goto bx
	}
	if ar != 0 {
		goto by
	}
bz:
	fk = Fn27955(m, R)
	a = m.M
	bt = 1
	bH = R
	bI = fk & 1073741823
	bJ = j
	bK = bt
	bL = bt
	goto F
bv:
	bs = 1
	aw = j
	ax = bs
	ay = bs
	goto p
bw:
	aw = l1
	ax = j
	ay = 1
	goto p
bx:
	r = 7
	goto c
by:
	base.MemoryCopy(m, R, l1, ar)
	goto bz
G:
	aw = bE
	ax = bF
	ay = 0
	goto p
aJ:
	bE = j
	bF = 1
	goto G
aK:
	bE = l1
	bF = j
	goto G
aL:
	r = 7
	goto c
aM:
	as = l << 7 >> 31 & 1550
	goto aN
aO:
	av = au
bA:
	fu = Fn27955(m, av)
	a = m.M
	bw = 1
	bx = fu + av + bw
	fv = Fn27955(m, bx)
	a = m.M
	by = fv + bx
	bz = by + bw
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if fw != 0 {
		av = bz
		goto bA
	}
	bA = by
	goto aP
aQ:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bB = fr & 1073741823
	if bB+8 <= fx {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 64498
	*(*int32)(unsafe.Add(a, uint32(e))) = 8831612
	bC = 14
	Fn19851(m, bC, 9005116, e)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	bD = bC
	goto aR
bB:
	h = s
	i = bB
	bM = l1
	bN = j
	az = au
	bO = j
	E = bA - au + 2
	goto D
aS:
	fA = *(*int32)(unsafe.Add(a, _consts[23]))
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	fD = 25702016
	fE = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fE - fB
	fF = 25702052
	fG = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = fG - 1
	goto aT
bf:
	bQ = bP
	goto bg
bh:
	if h == 0 {
		r = aA
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[15]))
	if fL != 0 {
		goto bC
	}
bD:
	fT = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[fT].(func(*base.Module, int32))(m, h)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	r = aA
	goto c
bC:
	fM = *(*int32)(unsafe.Add(a, _consts[23]))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = 25702016
	fQ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fQ - fN
	fR = 25702052
	fS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = fS - 1
	goto bD
bi:
	base.MemoryFill(m, b, int32(0), bR)
	goto bj
bk:
	bW = 0
	aD = base.B2i32(i == bW)
	if aD == bW {
		goto bE
	}
bF:
	bX = aC + i
	if az != 0 {
		goto bG
	}
	S = bX + 2
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	if aD == 0 {
		goto bI
	}
bJ:
	bZ = S + i
	*(*int64)(unsafe.Add(a, uint32(bZ))) = 7809644666712713773
	aE = bZ + 9
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aE
	if aD == 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(aE+i))) = 1818326829
	if h == 0 {
		goto E
	}
	fW = *(*int32)(unsafe.Add(a, _consts[15]))
	if fW != 0 {
		goto bM
	}
bN:
	f4 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[f4].(func(*base.Module, int32))(m, h)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto E
bE:
	base.MemoryCopy(m, aC, h, i)
	goto bF
bG:
	bY = bX + 1
	if E != 0 {
		goto bO
	}
bP:
	S = bY + E
	goto bH
bO:
	base.MemoryCopy(m, bY, az, E)
	goto bP
bI:
	base.MemoryCopy(m, S, h, i)
	goto bJ
bK:
	base.MemoryCopy(m, aE, h, i)
	goto bL
bM:
	fX = *(*int32)(unsafe.Add(a, _consts[23]))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = 25702016
	f1 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = f1 - fY
	f2 = 25702052
	f3 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = f3 - 1
	goto bN
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(cM)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(cN)
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(cO)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = -1
	hQ = 88
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(hQ)
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	hS = hR & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(hS)
	cQ = 512
	if aS == cP {
		ab = cQ
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hT = *(*int32)(unsafe.Add(a, uint32(cR)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+48))
	hV = m.T0[hU].(func(*base.Module, int32) int32)(m, cR)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV&4096 != 0 {
		ab = cQ
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hX = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(hX)+44))
	if cT == 0 {
		ab = 4096
		goto q
	}
	aZ = m.T0[cT].(func(*base.Module, int32) int32)(m, cS)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if 65536 <= uint32(aZ) {
		goto bQ
	}
	cU = aZ
bR:
	if aZ < 32 {
		goto bS
	}
	cV = cU
bT:
	ab = cV
q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	if cI != 0 {
		goto bU
	}
	if cz|Q == 0 {
		goto bV
	}
	cW = 4
bW:
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(cW)
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 14040
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if hZ != 0 {
		goto bX
	}
	cX = 14038
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cX
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i5
	cY = 0
	base.MemoryFill(m, e+16, cY, int32(100))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if c0 == cY {
		goto I
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	a0 = m.T0[h0].(func(*base.Module, int32, int32, int32, int64) int32)(m, cZ, e+16, 100, 0)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if a0 == 522 {
		goto I
	}
	if a0 != 0 {
		r = a0
		goto c
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aq)
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(I)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+192)) = 14041
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+64))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if c2 != 0 {
		goto bZ
	}
	a1 = I
b0:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+14)))
	if h6 != 0 {
		goto b1
	}
b2:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	ac = h9<<16 | ia<<8
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ac
	c3 = d + 36
	c4 = 0
	if base.B2i32((ac+130816)&ac == c4)&base.B2i32(4294902271 <= uint32(ac-65537)) == c4 {
		goto b3
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	id = ic | 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(id)
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(base.B2i32(ig|(ih|(ii|ij)) != c5))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(e)+82)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(e)+81)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(base.B2i32(ik|(il|(im|in)) != c5))
	ae = ie
J:
	c6 = Fn20117(m, a1, c3, ae)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if c6 != 0 {
		r = c6
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	ip = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ip - ae
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if iq == 0 {
		v = d
		goto d
	}
	ir = 25702492
	is = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = is
	*(*int32)(unsafe.Add(a, _consts[28])) = d
	J = d
	goto y
b4:
	aY = 0
	cL = aY
	cM = aY
	cN = aY
	cO = 1
	goto H
r:
	hG = *(*int32)(unsafe.Add(a, _consts[15]))
	if hG != 0 {
		goto b5
	}
b6:
	hO = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[hO].(func(*base.Module, int32))(m, b)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	r = aU
	goto c
K:
	hr = *(*int32)(unsafe.Add(a, _consts[23]))
	hs = m.T0[hr].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	hu = 25702024
	hv = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = hv - hs
	hw = *(*int32)(unsafe.Add(a, _consts[15]))
	if hw != 0 {
		goto b7
	}
b8:
	hE = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[hE].(func(*base.Module, int32))(m, q)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto r
b9:
	hj = *(*int32)(unsafe.Add(a, _consts[30]))
	cI = aq & 1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aW < 0 {
		goto ca
	}
	cJ = aW
cb:
	m.T0[hj].(func(*base.Module, int32, int32))(m, aT, cJ)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if cK != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = cE
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bO)
	aX = 1
	hp = cI ^ aX
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(hp)
	hq = cA & aX
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(hq)
	if aS == 0 {
		goto b4
	}
	cL = aX
	cM = 10
	cN = 2
	cO = 0
	goto H
m:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cF != 0 {
		goto ce
	}
cf:
	q = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if q == 0 {
		goto r
	}
	ha = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(q) < uint32(ha) {
		goto K
	}
	hb = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(hb) <= uint32(q) {
		goto K
	}
	hc = 25702472
	hd = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(q))) = hd
	*(*int32)(unsafe.Add(a, _consts[33])) = q
	he = 25702020
	hf = *(*int32)(unsafe.Add(a, _consts[34]))
	cG = 1
	*(*int32)(unsafe.Add(a, _consts[34])) = hf - cG
	hg = 25702476
	hh = *(*int32)(unsafe.Add(a, _consts[35]))
	cH = hh + cG
	*(*int32)(unsafe.Add(a, _consts[35])) = cH
	hi = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[37])) = base.B2i32(cH < hi)
	goto r
L:
	cB = Fn20117(m, b, e+124, -1)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if cB != 0 {
		aU = cB
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+228))
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b
	if Q != 0 {
		goto cg
	}
	cC = 14039
ch:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cC
	g4 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(g4)
	cD = base.B2i32(int32(uint32(Q)>>1) == 0)
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 377957122049
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4294967396
	cE = *(*int32)(unsafe.Add(a, uint32(e)+124))
	g5 = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, cE, 136, cD)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if aT != 0 {
		goto b9
	}
	aU = 7
	goto m
M:
	aS = 1
	cz = aG
	cA = aF
	aa = 0
	goto L
s:
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(cy)
	g2 = 1025
	*(*uint16)(unsafe.Add(a, uint32(b)+17)) = uint16(g2)
	aS = 0
	cz = aQ
	cA = aR
	aa = cy
	goto L
bl:
	aQ = 0
	aR = l
	goto s
bm:
	aQ = 0
	aR = l
	goto s
bn:
	gb = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	gc = m.T0[gb].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	b5 = base.B2i32(gc&8192 == 0)
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 512
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 512
	goto e
ci:
	ca = 65536
	if uint32(ca) <= uint32(F) {
		goto cj
	}
	aH = F
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aH
	if uint32(F) < 4097 {
		goto e
	}
	if 8193 <= uint32(F) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = aH
	goto e
br:
	F = m.T0[b8].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if 31 < F {
		goto ci
	}
	b9 = 512
	goto bs
cj:
	aH = ca
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 8192
	goto e
N:
	if y != 0 {
		goto cm
	}
	cm = 0
cn:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(cm)
	if b5 != 0 {
		goto co
	}
cp:
	aQ = aG
	aR = 1
	goto s
n:
	y = 0
	goto N
bu:
	gq = Fn27955(m, o-1)
	a = m.M
	cb = o + gq&1073741823
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if gr == 0 {
		goto n
	}
	U = cb
cq:
	gs = Fn27948(m, U, 8722662)
	a = m.M
	gt = Fn27955(m, U)
	a = m.M
	aI = U + gt&1073741823 + 1
	if gs == 0 {
		goto cr
	}
	gu = Fn27955(m, aI)
	a = m.M
	cc = aI + gu&1073741823
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+1)))
	if gv != 0 {
		U = cc + 1
		goto cq
	}
	goto n
cr:
	y = aI
	goto N
cm:
	cd = 0
	gw = m.G0
	G = gw - 16
	m.G0 = G
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 246 <= uint32((gx-58)&255) {
		goto cs
	}
	gA = Fn27955(m, y)
	a = m.M
	aJ = gA & 1073741823
	t = cd
ct:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[39]))))
	if aJ != gB {
		goto t
	}
	if aJ != 0 {
		goto cu
	}
cv:
	if uint32(t) <= 5 {
		goto O
	}
t:
	cl = t + 1
	if cl != 8 {
		t = cl
		goto ct
	}
	aL = cd
P:
	m.G0 = G + 16
	cm = base.B2i32(aL&255 != 0)
	goto cn
cs:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	gy = Fn20039(m, y, G+12)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aL = gz
	goto P
O:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[40]))))
	aL = gG
	goto P
Q:
	if cj != ck {
		goto t
	}
	if 0|base.B2i32(uint32(t) < 6) == 0 {
		goto t
	}
	goto O
cw:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[41]))))
	cj = 0
	ck = gF
	goto Q
cu:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[42]))))
	V = y
	aK = gC + 23784816
	ce = aJ + 1
cx:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cf == 0 {
		goto cw
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[41]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[41]))))
	if cg != ch {
		cj = cg
		ck = ch
		goto Q
	}
	W = 1
	ci = ce - W
	if uint32(W) < uint32(ci) {
		V = V + W
		aK = aK + W
		ce = ci
		goto cx
	}
	goto cv
co:
	if T == 0 {
		goto u
	}
	p = T + 1
cy:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(p-2))))
	if gH != 0 {
		goto v
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(p-3))))
	if gI != 0 {
		goto v
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if gJ != 0 {
		goto v
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(p-5))))
	if gK == 0 {
		goto cz
	}
v:
	p = p - 1
	goto cy
R:
	if z == 0 {
		goto M
	}
	cp = 0
	gR = m.G0
	H = gR - 16
	m.G0 = H
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 246 <= uint32((gS-58)&255) {
		goto cA
	}
	gV = Fn27955(m, z)
	a = m.M
	aN = gV & 1073741823
	u = cp
cB:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[39]))))
	if aN != gW {
		goto w
	}
	if aN != 0 {
		goto cC
	}
cD:
	if uint32(u) <= 5 {
		goto S
	}
w:
	cx = u + 1
	if cx != 8 {
		u = cx
		goto cB
	}
	aP = cp
T:
	m.G0 = H + 16
	if aP&255 == 0 {
		goto M
	}
	goto cp
u:
	z = 0
	goto R
cz:
	gL = Fn27955(m, p-1)
	a = m.M
	cn = p + gL&1073741823
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if gM == 0 {
		goto u
	}
	X = cn
cE:
	gN = Fn27948(m, X, 8836078)
	a = m.M
	gO = Fn27955(m, X)
	a = m.M
	aM = X + gO&1073741823 + 1
	if gN == 0 {
		goto cF
	}
	gP = Fn27955(m, aM)
	a = m.M
	co = aM + gP&1073741823
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(co)+1)))
	if gQ != 0 {
		X = co + 1
		goto cE
	}
	goto u
cF:
	z = aM
	goto R
cA:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	gT = Fn20039(m, z, H+12)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aP = gU
	goto T
S:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[40]))))
	aP = g1
	goto T
U:
	if cv != cw {
		goto w
	}
	if 0|base.B2i32(uint32(u) < 6) == 0 {
		goto w
	}
	goto S
cG:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[41]))))
	cv = 0
	cw = g0
	goto U
cC:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[42]))))
	Y = z
	aO = gX + 23784816
	cq = aN + 1
cH:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cr == 0 {
		goto cG
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[41]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+uint32(_consts[41]))))
	if cs != ct {
		cv = cs
		cw = ct
		goto U
	}
	Z = 1
	cu = cq - Z
	if uint32(Z) < uint32(cu) {
		Y = Y + Z
		aO = aO + Z
		cq = cu
		goto cH
	}
	goto cD
cg:
	cC = 0
	goto ch
ce:
	g7 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	goto cf
ca:
	ds = 1000000000
	hk = *(*int32)(unsafe.Add(a, uint32(f)+36))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dt = base.I64_div_s(0-base.I64_extend_i32_s(aW)<<10, base.I64_extend_i32_s(hk+hl))
	if ds <= dt {
		goto cI
	}
	du = dt
cJ:
	cJ = base.I32_wrap_i64(du)
	goto cb
cI:
	du = ds
	goto cJ
cc:
	hn = *(*int32)(unsafe.Add(a, _consts[43]))
	m.T0[hn].(func(*base.Module, int32))(m, cK)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto cd
b7:
	hx = *(*int32)(unsafe.Add(a, _consts[23]))
	hy = m.T0[hx].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	hA = 25702016
	hB = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = hB - hy
	hC = 25702052
	hD = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hD - 1
	goto b8
b5:
	hH = *(*int32)(unsafe.Add(a, _consts[23]))
	hI = m.T0[hH].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = 25702016
	hL = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = hL - hI
	hM = 25702052
	hN = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hN - 1
	goto b6
bQ:
	cU = 65536
	goto bR
bS:
	cV = 512
	goto bT
bU:
	cW = 2
	goto bW
bX:
	cX = 14037
	goto bY
bZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	h3 = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, c1, 15, I+192)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = h5
	goto b0
b1:
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	h8 = h7 | 1
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(h8)
	goto b2
b3:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c3))) = ad
	if base.B2i32(l1 == ad)|x != 0 {
		ae = ad
		goto J
	}
	ib = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+17)) = uint16(ib)
	ae = ad
	goto J
cK:
	v = J
	goto d
z:
	df = c8 - 1
	if df != 0 {
		a2 = a2 + 16
		c8 = df
		goto aC
	}
	goto cK
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = c
	v = J
	goto d
aG:
	db = c
	dc = K
	dd = 0
	de = 24
	goto aH
aA:
	iz = *(*int32)(unsafe.Add(a, uint32(a4)))
	af = *(*int32)(unsafe.Add(a, uint32(iz)+228))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = -2000
	iA = *(*int32)(unsafe.Add(a, uint32(af)+52))
	iB = *(*int32)(unsafe.Add(a, uint32(af)+36))
	iC = *(*int32)(unsafe.Add(a, uint32(af)+32))
	iD = base.I32_div_s(int32(2048000), iB+iC)
	iE = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[iE].(func(*base.Module, int32, int32))(m, iA, iD)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto aB
aw:
	Fn20232(m, di, 0)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto ax
ay:
	iM = *(*int32)(unsafe.Add(a, _consts[23]))
	iN = m.T0[iM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = 25702016
	iQ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = iQ - iN
	iR = 25702052
	iS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = iS - 1
	goto az
au:
	iW = *(*int32)(unsafe.Add(a, _consts[23]))
	iX = m.T0[iW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = 25702016
	i0 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = i0 - iX
	i1 = 25702052
	i2 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = i2 - 1
	goto av
}
func Fn20104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, dV, d, a8, dW, a9, dX, dY, K, dZ, ba, L, bb, d0, d1, bc int32
	var d2, d3, d4, N, d5, d6, d7, d8, d9, ap, ea, eb, ec, aq, ed, ee int32
	var bd, ef, b, be, eg, eh, ei, bf, ej, bg, ar, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, bh, ev, bi, bj, ew, A, ex, ey, ez, eA int32
	var bk, eB, bl, eC, bm, bn, B, eD, bo, p, C, bp, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, as, eT, at, eU, eV int32
	var au, eW, eX, bq, eY, eZ, e0, br, bs, e1, e2, bt, bu, bv, bw, bx int32
	var by, bz, O, e3, e4, P, av, bA, e5, e6, bB, aw, bC, bD, bE, bF int32
	var Q, e7, e8, bG, e9, fa, fb, D, fc, fd, fe, ff, fg, fh, R, fi int32
	var fj, bH, fk, fl, fm, fn, fo, fp, fq, bI, fr, bJ, fs, bK, bL, E int32
	var ft, bM, bN, fu, r, S, g, T, fv, fw, fx, fy, bO, fz, fA, fB int32
	var U, fC, fD, fE, fF, fG, ax, fH, fI, fJ, ay, fK, fL, bP, fM, c int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, bQ, fV, fW, bR, fX, bS, fY, bT int32
	var fZ, bU, f0, bV, f1, bW, f2, bX, f3, bY, f4, V, W, az, f5, bZ int32
	var f6, f7, f8, b0, f9, ga, gb, b1, gc, aA, aB, gd, b2, ge, gf, gg int32
	var gh, b3, gi, b4, F, b5, gj, gk, b6, gl, s, b7, gm, gn, b8, gp int32
	var G, b9, gq, gr, ca, gs, t, cb, gt, gu, gv, gw, f, u, cc, gx int32
	var gy, cd, gz, ce, v, cf, gA, gB, cg, gC, w, ch, gD, gE, ci, gF int32
	var cj, gG, gH, gI, ck, gJ, gK, gL, cl, gM, gN, gO, q, cm, gP, gQ int32
	var gR, gS, gT, aC, cn, gU, gV, aD, X, Y, co, gW, j, gX, aE, cp int32
	var cq, gY, gZ, cr, cs, ct, g0, g1, g2, aF, aG, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, aH, hd, he, aI, hf, Z, aJ, cu, cv, cw, cx int32
	var cy, cz, aa, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, hg, hh, aK, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, cT, aL, cU, cV, ab, k, cW, cX, cY, hs, cZ, ht, aM int32
	var hu, c0, hv, hw, hx, hy, x, c1, e, l, n, c2, c3, ac, c4, c5 int32
	var aN, aO, aP, aQ, aR, aS, aT, ad, c6, c7, c8, c9, ae, aU, da, aV int32
	var db, aW, aX, dc, dd, de, H, df, h, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, af, dp, dq, dr, ds, ag, aY, dt, aZ, du, a0, a1, dv, dw int32
	var dx, a2, hz, I, dy, dz, dA, dB, hA, hB, hC, hD, hE, ah, dC, hF int32
	var dD, dE, dF, dG, ai, aj, ak, al, dH, hG, hH, a3, a4, am, J, dI int32
	var o, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, a5 int32
	var a6 int32
	var dJ, dK, dL, dM, hW, hX, hY, hZ, h0, h1, an, h2, h3, dN, dO, dP int64
	var dQ, y, h4, h5, h6, h7, h8, dR, h9, ia, ao, a7, z, dS, ib, dT int64
	var ic, id, dU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eb, ek, em, eo, eq, es, eJ, eL, fI, fS, gf, gG, gK, gP, g7, g9
	_, _, _, _, _ = hm, ho, hG, hQ, hS
	i = 0
	dV = m.G0
	d = dV - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = i
	a8 = Fn19861(m)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if a8 != 0 {
		a5 = a8
		a6 = d
		goto g
	}
	a9 = 1
	if l2&32768 != 0 {
		K = a9
		goto h
	}
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if dX == 0 {
		K = a9
		goto h
	}
	if l2&65536 != 0 {
		K = 0
		goto h
	}
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	K = base.B2i32(dY == 0)
h:
	if l2&262144 != 0 {
		goto F
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[46]))
	if dZ != 0 {
		goto G
	}
	ba = l2
H:
	L = ba
I:
	bb = L & -655129
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bb
	d0 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d0 != 0 {
		goto J
	}
	ee = *(*int32)(unsafe.Add(a, _consts[16]))
	bd = m.T0[ee].(func(*base.Module, int32) int32)(m, 544)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if bd != 0 {
		b = bd
		goto i
	}
	ai = l1
	aj = i
	ak = 7
	al = d
j:
	dH = 0
	hG = Fn20090(m, aj, dH)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	a3 = ai
	a4 = dH
	am = ak
	J = al
r:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	dI = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if dI == 0 {
		a5 = am
		a6 = J
		goto g
	}
	o = dI - 4
K:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	if hI != 0 {
		goto k
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if hJ != 0 {
		goto k
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if hK != 0 {
		goto k
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hL == 0 {
		goto L
	}
k:
	o = o - 1
	goto K
g:
	m.G0 = a6 + 80
	return a5
a:
	return 0
F:
	L = l2 & -131073
	goto I
G:
	ba = l2 | 131072
	goto H
i:
	be = 0
	base.MemoryFill(m, b, be, int32(544))
	if K == be {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	eg = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 1
	eh = 4461
	*(*uint16)(unsafe.Add(a, uint32(b)+97)) = uint16(eh)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 460
	hW = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hW
	hX = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hX
	hY = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hY
	hZ = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hZ
	h0 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h0
	h1 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h1
	ei = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ei
	if L&33554432 != 0 {
		goto O
	}
	bf = 255
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	ej = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(ej)
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+85)) = uint8(bg)
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 25510880
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = an
	h2 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h3 | 484794728672
	ek = Fn20106(m, b, 23765584, bg, ar, 14047)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn20106(m, b, 23765584, 3, 0, 14047)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn20106(m, b, 23765584, 2, 0, 14047)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = Fn20106(m, b, 9106266, 1, 0, 14048)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = Fn20106(m, b, 9076577, 1, 0, 14049)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if eu != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	if int32(1)<<(uint(L&7)%32)&70 == 0 {
		goto Q
	}
	if l0 != 0 {
		goto R
	}
	bi = 9156715
S:
	bj = Fn20109(m, 0, bi, d+76, b, d+72, d+68)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	switch bj {
	case 0:
		goto T
	default:
		p = bj
	case 7:
		goto U
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	if C != 0 {
		goto V
	}
	bp = 0
W:
	Fn19930(m, b, p, bp, d+32)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, _consts[15]))
	if eF != 0 {
		goto X
	}
Y:
	eN = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[eN].(func(*base.Module, int32))(m, C)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
e:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	switch dA - 109 {
	case 0, 9:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto Z
	default:
	}
	if dA == 186 {
		goto s
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8891348
	dB = 21
	Fn19851(m, dB, 8598610, d+16)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 190208
	*(*int32)(unsafe.Add(a, uint32(d))) = 8796037
	Fn19851(m, 21, 9005116, d)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dC = dB
aa:
	hF = 186
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(hF)
	a3 = l1
	a4 = b
	am = dC
	J = d
	goto r
J:
	d1 = *(*int32)(unsafe.Add(a, _consts[18]))
	bc = m.T0[d1].(func(*base.Module, int32) int32)(m, 544)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(d3) <= 543 {
		goto ab
	}
ac:
	dJ = *(*int64)(unsafe.Add(a, _consts[20]))
	if dJ <= 0 {
		goto l
	}
	dK = base.I64_extend_i32_s(bc)
	dL = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	if dJ-dK <= dL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
l:
	d4 = *(*int32)(unsafe.Add(a, _consts[16]))
	N = m.T0[d4].(func(*base.Module, int32) int32)(m, bc)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if N == 0 {
		goto ae
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[23]))
	d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[21]))
	ap = d7 + d9
	*(*int32)(unsafe.Add(a, _consts[21])) = ap
	ea = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(ea) < uint32(ap) {
		goto af
	}
ag:
	eb = 25702052
	ec = *(*int32)(unsafe.Add(a, _consts[25]))
	aq = ec + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = aq
	ed = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(aq) <= uint32(ed) {
		b = N
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aq
	b = N
	goto i
ab:
	*(*int32)(unsafe.Add(a, _consts[19])) = 544
	goto ac
ad:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	dM = *(*int64)(unsafe.Add(a, _consts[27]))
	if dM == 0 {
		goto l
	}
	if dL < dM-dK {
		goto l
	}
	ai = l1
	aj = i
	ak = 7
	al = d
	goto j
ae:
	ai = l1
	aj = i
	ak = 7
	al = d
	goto j
af:
	*(*int32)(unsafe.Add(a, _consts[24])) = ap
	goto ag
M:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	goto N
O:
	bf = -1
	goto P
t:
	ai = dD
	aj = dE
	ak = dF
	al = dG
	goto j
u:
	dD = l1
	dE = b
	dF = 7
	dG = d
	goto t
T:
	eP = *(*int32)(unsafe.Add(a, uint32(b)))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+72))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(d)+76))
	as = Fn20058(m, eP, eQ, b, eR+4, 0, eS|256)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if as != 0 {
		goto ah
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = eX
	bq = Fn20110(m, b, au)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = bq
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if e0 == 0 {
		goto ai
	}
aj:
	e9 = Fn20110(m, b, 0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = 118
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(fb)
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = e9
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+24)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 8626918
	fd = 3
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(D))) = 8675452
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if fe != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ff != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
al:
	fh = m.G0
	R = fh - 16
	m.G0 = R
	fi = Fn20098(m, b, 9092845, 2, 1, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 9092845
	bH = Fn19881(m, 8580213, R)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if bH != 0 {
		goto am
	}
an:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if fn != 0 {
		goto d
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if fo != 0 {
		goto d
	}
	fp = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < fq {
		goto ao
	}
ap:
	bI = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(bI)
	fr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fr + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bJ == bI {
		goto d
	}
	Fn19917(m, bJ, 8397341, 0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = 7
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+168))
	if bL == 0 {
		goto d
	}
	E = bL
aq:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 7
	ft = *(*int32)(unsafe.Add(a, uint32(E)+40))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = ft + 1
	bM = *(*int32)(unsafe.Add(a, uint32(E)+168))
	if bM != 0 {
		E = bM
		goto aq
	}
d:
	m.G0 = R + 16
	bN = Fn20103(m, b)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if bN != 0 {
		aI = bN
		goto v
	}
	r = 0
	S = m.G0
	g = S + -64
	m.G0 = g
	T = 7
	fv = Fn19861(m)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		f = T
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, _consts[15]))
	if fx != 0 {
		goto ar
	}
	fL = *(*int32)(unsafe.Add(a, _consts[16]))
	bP = m.T0[fL].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if bP == 0 {
		f = T
		goto b
	}
	c = bP
w:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14053
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 14054
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 14055
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14056
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 14057
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	Fn19883(m, 16, c+56)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fO ^ -115042451
	fP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fP ^ 374959635
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fQ ^ 2088812202
	fR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fR ^ -1694259585
	fS = Fn20079(m, b, 9174621, 23786476, c, 14058)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if fU == 0 {
		goto x
	}
	bQ = Fn19916(m, b, 0)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if bQ == 0 {
		goto x
	}
	Fn20963(m, c)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	f = bQ
b:
	m.G0 = g - -64
	if f != 0 {
		X = r
		Y = f
		goto m
	}
	u = 0
	cc = Fn20096(m, b, 8850794, 2, 1, u, 14067, u, u, u, u, u)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if cc == 0 {
		goto as
	}
at:
	cd = Fn19916(m, b, cc)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if cd != 0 {
		q = cd
		goto f
	}
au:
	ce = 1
	v = 0
	cf = Fn20096(m, b, 8733897, ce, ce, v, 14068, v, v, v, v, v)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if cf == 0 {
		goto av
	}
aw:
	cg = Fn19916(m, b, cf)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if cg != 0 {
		q = cg
		goto f
	}
ax:
	w = 0
	ch = Fn20096(m, b, 8723187, -1, 1, w, 14069, w, w, w, w, w)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if ch == 0 {
		goto ay
	}
az:
	ci = Fn19916(m, b, ch)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if ci != 0 {
		q = ci
		goto f
	}
aA:
	cj = 0
	gG = Fn20079(m, b, 8849963, 25518000, cj, cj)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gI != 0 {
		goto aB
	}
aC:
	gK = Fn20079(m, b, 9191612, 25518000, 1, 0)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cl = 0
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gM == cl {
		q = cl
		goto f
	}
	gN = Fn19916(m, b, 0)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	q = gN
f:
	if q != 0 {
		X = r
		Y = q
		goto m
	}
	cm = 0
	gP = Fn20079(m, b, 8493652, 25518100, cm, cm)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gR != 0 {
		goto aD
	}
	aC = 0
aE:
	if aC != 0 {
		X = r
		Y = aC
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, _consts[55]))
	if cn != 0 {
		goto aF
	}
	aD = 0
aG:
	X = base.B2i32(aD == 0)
	Y = aD
m:
	if X == 0 {
		aI = Y
		goto v
	}
	co = 0
	gW = m.G0
	j = gW - 16
	m.G0 = j
	gX = *(*int32)(unsafe.Add(a, _consts[56]))
	if gX == co {
		goto y
	}
	aE = co
	cp = -1
aH:
	cq = cp + 1
	gY = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(gY) <= uint32(cq) {
		goto y
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[57]))
	cr = *(*int32)(unsafe.Add(a, uint32(gZ+aE)))
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cs
	if cr == cs {
		goto aI
	}
	ct = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, b, j+12, 0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if ct != 0 {
		goto aJ
	}
	aF = 1
aK:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aG == 0 {
		aH = aF
		goto z
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if g3 != 0 {
		goto aL
	}
aM:
	hb = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[hb].(func(*base.Module, int32))(m, aG)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	aH = aF
z:
	if aH != 0 {
		aE = aE + 4
		cp = cq
		goto aH
	}
y:
	m.G0 = j + 16
	hd = Fn20103(m, b)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if hd == 0 {
		goto A
	}
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 190964
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8796037
	bh = 21
	Fn19851(m, bh, 9005116, d+48)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	p = bh
	goto c
U:
	A = 7
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ex != 0 {
		p = A
		goto c
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if ey != 0 {
		p = A
		goto c
	}
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < eA {
		goto aN
	}
aO:
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(bk)
	eB = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eB + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bl == bk {
		p = A
		goto c
	}
	Fn19917(m, bl, 8397341, 0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = 7
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+168))
	if bn == 0 {
		p = A
		goto c
	}
	B = bn
aP:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 7
	eD = *(*int32)(unsafe.Add(a, uint32(B)+40))
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = eD + 1
	bo = *(*int32)(unsafe.Add(a, uint32(B)+168))
	if bo != 0 {
		B = bo
		goto aP
	}
	p = A
	goto c
R:
	bi = l0
	goto S
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto aO
V:
	bp = 8580213
	goto W
X:
	eG = *(*int32)(unsafe.Add(a, _consts[23]))
	eH = m.T0[eG].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = 25702016
	eK = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = eK - eH
	eL = 25702052
	eM = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = eM - 1
	goto Y
ah:
	if as == 3082 {
		goto aQ
	}
	at = as
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	Fn19925(m, b, at)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto e
aQ:
	at = 7
	goto aR
ai:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if bs != 0 {
		goto aS
	}
	bu = b + 436
	bv = b + 440
aT:
	bw = 25702500
	bx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bx == 0 {
		aw = bw
		goto n
	}
	by = bv
	bz = bx
aU:
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	e3 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if e3 != -1458796171 {
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = 0
aV:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P+e4))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[58]))))
	if av == bA {
		goto aW
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[41]))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[41]))))
	if e5 != e6 {
		goto B
	}
aX:
	P = P + 1
	goto aV
aS:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	e2 = base.I32_rem_u_s(int32(-1458796171), e1)
	bt = bs + e2<<3
	bu = bt
	bv = bt + 4
	goto aT
n:
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bD = 20
	if bC != 0 {
		goto aY
	}
	bE = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bF != 0 {
		goto a0
	}
a1:
	goto aj
a2:
	aw = bw
	goto n
B:
	bB = bz - 1
	if bB != 0 {
		by = O
		bz = bB
		goto aU
	}
	goto a2
aW:
	if av != 0 {
		goto aX
	}
	aw = O
	goto n
aY:
	bE = bC + br*bD - bD
	goto aZ
a0:
	Q = bF
a3:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+152)))
	e8 = e7&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+152)) = uint16(e8)
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if bG != 0 {
		Q = bG
		goto a3
	}
	goto a1
ak:
	Fn19925(m, b, 0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto al
am:
	fl = Fn20097(m, b, 9092845, 2, bH)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != 7 {
		goto d
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto ap
A:
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	aJ = *(*int32)(unsafe.Add(a, _consts[60]))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cu == 0 {
		goto a4
	}
	cv = cu
	cw = 2
a5:
	cx = cw + 1
	cy = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cy != 0 {
		cv = cy
		cw = cx
		goto a5
	}
	cz = cx
a6:
	aa = -1
	cA = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if cA != 0 {
		goto a7
	}
	cF = aa
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if cG != 0 {
		goto a9
	}
	cL = aa
ba:
	cM = -1
	cN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cN != 0 {
		goto bb
	}
	cS = cM
bc:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if -1 <= cL+cz+(cS+cF)-hg {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 1000
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 14050
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn19925(m, b, aI)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto A
ar:
	fy = *(*int32)(unsafe.Add(a, _consts[18]))
	bO = m.T0[fy].(func(*base.Module, int32) int32)(m, 72)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(fA) <= 71 {
		goto bf
	}
bg:
	dN = *(*int64)(unsafe.Add(a, _consts[20]))
	if dN <= 0 {
		goto o
	}
	dO = base.I64_extend_i32_s(bO)
	dP = int64(*(*uint32)(unsafe.Add(a, _consts[21])))
	if dN-dO <= dP {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
o:
	fB = *(*int32)(unsafe.Add(a, _consts[16]))
	U = m.T0[fB].(func(*base.Module, int32) int32)(m, bO)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if U == 0 {
		f = T
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, _consts[23]))
	fE = m.T0[fD].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, _consts[21]))
	ax = fE + fG
	*(*int32)(unsafe.Add(a, _consts[21])) = ax
	fH = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(fH) < uint32(ax) {
		goto bi
	}
bj:
	fI = 25702052
	fJ = *(*int32)(unsafe.Add(a, _consts[25]))
	ay = fJ + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = ay
	fK = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(ay) <= uint32(fK) {
		c = U
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = ay
	c = U
	goto w
bf:
	*(*int32)(unsafe.Add(a, _consts[19])) = 72
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[22])) = 1
	dQ = *(*int64)(unsafe.Add(a, _consts[27]))
	if dQ == 0 {
		goto o
	}
	if dP < dQ-dO {
		goto o
	}
	f = T
	goto b
bi:
	*(*int32)(unsafe.Add(a, _consts[24])) = ax
	goto bj
x:
	bR = 0
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = m.T0[fX].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, 8483573, bR, 14059, bR)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if bS != 0 {
		V = bS
		W = r
		goto p
	}
	bT = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = m.T0[fZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, 8478533, bT, 14060, bT)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if bU != 0 {
		V = bU
		W = r
		goto p
	}
	bV = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = m.T0[f1].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, 9175746, bV, 14061, bV)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if bW != 0 {
		V = bW
		W = r
		goto p
	}
	bX = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bY = m.T0[f3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, 8841006, bX, 14062, bX)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	V = bY
	W = base.B2i32(bY == 0)
p:
	if W == 0 {
		f = V
		goto b
	}
	az = 0
	h4 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = h4
	h5 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = h5
	h6 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = h6
	h7 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = h7
	h8 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = h8
	dR = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dR
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.T0[f5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, base.I32_wrap_i64(dR), c, S+-48|4, az)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if bZ != 0 {
		aA = bZ
		aB = az
		goto C
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.T0[f8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, f7, c, S+-28, 0)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if b0 != 0 {
		aA = b0
		aB = az
		goto C
	}
	ga = *(*int32)(unsafe.Add(a, uint32(g)+48))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.T0[gb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, ga, c, S+-12, 0)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	aA = b1
	aB = base.B2i32(b1 == 0)
C:
	if aB == 0 {
		f = aA
		goto b
	}
	h9 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(g))) = ia
	gd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b2 = m.T0[gd].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, 8598364, c, g, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if b2 != 0 {
		f = b2
		goto b
	}
	gf = Fn20079(m, b, 8993231, 23795840, c, 0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gh != 0 {
		goto bk
	}
bl:
	b4 = 1
	F = 0
	b5 = Fn20096(m, b, 9174621, b4, b4, c, 14063, F, F, F, F, F)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if b5 == 0 {
		goto bm
	}
bn:
	b6 = Fn19916(m, b, b5)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if b6 != 0 {
		f = b6
		goto b
	}
bo:
	s = 0
	b7 = Fn20096(m, b, 8892777, s, 2099201, c, 14064, s, s, s, s, s)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if b7 == 0 {
		goto bp
	}
bq:
	b8 = Fn19916(m, b, b7)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if b8 != 0 {
		f = b8
		goto b
	}
br:
	G = 0
	b9 = Fn20096(m, b, 8841060, 2, 19922945, c, 14065, G, G, G, G, G)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if b9 == 0 {
		goto bs
	}
bt:
	ca = Fn19916(m, b, b9)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if ca != 0 {
		f = ca
		goto b
	}
bu:
	t = 0
	cb = Fn20096(m, b, 8686234, 1, 18874369, c, 14066, t, t, t, t, t)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if cb == 0 {
		goto bv
	}
bw:
	gv = Fn19916(m, b, cb)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	f = gv
	goto b
bk:
	b3 = Fn19916(m, b, 0)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if b3 != 0 {
		f = b3
		goto b
	}
	goto bl
bm:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gk == 0 {
		goto bo
	}
	goto bn
bp:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gn == 0 {
		goto br
	}
	goto bq
bs:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gr == 0 {
		goto bu
	}
	goto bt
bv:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gu == 0 {
		f = t
		goto b
	}
	goto bw
as:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gy == 0 {
		goto au
	}
	goto at
av:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gB == 0 {
		goto ax
	}
	goto aw
ay:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if gE == 0 {
		goto aA
	}
	goto az
aB:
	ck = Fn19916(m, b, 0)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if ck != 0 {
		q = ck
		goto f
	}
	goto aC
aD:
	gS = Fn19916(m, b, 0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	aC = gS
	goto aE
aF:
	gU = m.T0[cn].(func(*base.Module, int32) int32)(m, 500)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	aD = gU
	goto aG
aI:
	aH = 1
	goto z
aJ:
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = g1
	Fn19930(m, b, ct, 8575857, j)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	aF = 0
	goto aK
aL:
	g4 = *(*int32)(unsafe.Add(a, _consts[23]))
	g5 = m.T0[g4].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = 25702016
	g8 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = g8 - g5
	g9 = 25702052
	ha = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ha - 1
	goto aM
a4:
	cz = 2
	goto a6
a7:
	cB = cA
	cC = aa
bx:
	cD = cC + 1
	cE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if cE != 0 {
		cB = cE
		cC = cD
		goto bx
	}
	cF = cD
	goto a8
a9:
	cH = aa
	cI = cG
by:
	cJ = cH + 1
	cK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if cK != 0 {
		cH = cJ
		cI = cK
		goto by
	}
	cL = cJ
	goto ba
bb:
	cO = cM
	cP = cN
bz:
	cQ = cO + 1
	cR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cR != 0 {
		cO = cQ
		cP = cR
		goto bz
	}
	cS = cQ
	goto bc
bd:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if hh == 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if aK == 0 {
		goto D
	}
	hi = *(*int32)(unsafe.Add(a, _consts[15]))
	if hi != 0 {
		goto bA
	}
bB:
	hq = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[hq].(func(*base.Module, int32))(m, aK)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
D:
	cT = 0
	if cT < aJ {
		goto bC
	}
	aL = cT
bD:
	cU = 7
	if Z <= cU {
		goto bE
	}
	cV = Z
bF:
	ab = cV & 2147483640
	if 65528 <= uint32(ab) {
		goto bG
	}
	k = ab
bH:
	ao = base.I64_extend_i32_u(k)
	if ab != 0 {
		goto bI
	}
	cY = aL
bJ:
	a7 = ao * base.I64_extend_i32_u(cY)
	if a7 == 0 {
		goto bK
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[69]))
	if cZ != 0 {
		goto bL
	}
bM:
	aM = Fn19863(m, a7)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[70]))
	if c0 != 0 {
		goto bN
	}
bO:
	if aM == 0 {
		goto bP
	}
	hw = *(*int32)(unsafe.Add(a, _consts[23]))
	hx = m.T0[hw].(func(*base.Module, int32) int32)(m, aM)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	x = aM
	z = base.I64_extend_i32_s(hx)
bQ:
	if 384 <= Z {
		goto bR
	}
	if 256 <= Z {
		goto bS
	}
	if ab == 0 {
		goto bT
	}
	id = base.I64_div_s(z, ao)
	e = k
	l = base.I32_wrap_i64(id)
	n = i
q:
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = x
	*(*uint16)(unsafe.Add(a, uint32(b)+310)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(e)
	if x == 0 {
		goto E
	}
	if 0 < l {
		goto bU
	}
	H = x
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = 0
	if 0 < n {
		goto bW
	}
	a2 = H
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a2
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(hz)
	dy = a2
	dz = l + n
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dz
	goto be
bA:
	hj = *(*int32)(unsafe.Add(a, _consts[23]))
	hk = m.T0[hj].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = 25702016
	hn = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = hn - hk
	ho = 25702052
	hp = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hp - 1
	goto bB
bC:
	aL = aJ
	goto bD
E:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = I
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = dU
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(I)
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 1
	dy = I
	dz = I
	goto bY
bE:
	cV = cU
	goto bF
bG:
	k = 65528
	goto bH
bI:
	cW = base.I32_div_u_s(int32(2147418112), k)
	if cW < aJ {
		goto bZ
	}
	cX = aL
b0:
	cY = cX
	goto bJ
bZ:
	cX = cW
	goto b0
bK:
	hs = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+310)) = uint16(hs)
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = 0
	goto E
bL:
	m.T0[cZ].(func(*base.Module))(m)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto bM
bN:
	m.T0[c0].(func(*base.Module))(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto bO
bP:
	x = 0
	z = a7
	goto bQ
bR:
	dS = base.I64_div_s(z, base.I64_extend_i32_u(k+384))
	ib = base.I64_div_s(z-base.I64_extend32_s(dS)*ao, int64(128))
	e = k
	l = base.I32_wrap_i64(dS)
	n = base.I32_wrap_i64(ib)
	goto q
bS:
	dT = base.I64_div_s(z, base.I64_extend_i32_u(k+128))
	ic = base.I64_div_s(z-base.I64_extend32_s(dT)*ao, int64(128))
	e = k
	l = base.I32_wrap_i64(dT)
	n = base.I32_wrap_i64(ic)
	goto q
bT:
	c1 = 0
	e = c1
	l = c1
	n = i
	goto q
bU:
	c2 = l & 7
	c3 = 0
	if 8 <= uint32(l) {
		goto b1
	}
	c8 = x
	c9 = c3
b2:
	aU = c8
	aV = c9
	aW = c2
	ae = aU
	da = aV
	db = aW
b3:
	*(*int32)(unsafe.Add(a, uint32(ae))) = da
	aX = e + ae
	dc = db - 1
	if dc != 0 {
		aU = aX
		aV = ae
		aW = dc
		ae = aU
		da = aV
		db = aW
		goto b3
	}
	dd = aX
	de = aX - e
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = de
	H = dd
	goto bV
b1:
	ac = x
	c4 = c3
	c5 = l & 2147483640
b5:
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	aN = ac + e
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	aO = aN + e
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	aP = aO + e
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	aQ = aP + e
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	aR = aQ + e
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	aS = aR + e
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	aT = aS + e
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	ad = aT + e
	c6 = c5 - 8
	if c6 != 0 {
		ac = ad
		c4 = aT
		c5 = c6
		goto b5
	}
	c7 = ad - e
	if c2 == 0 {
		dd = ad
		de = c7
		goto b4
	}
	c8 = ad
	c9 = c7
	goto b2
bW:
	df = n & 7
	if 8 <= uint32(n) {
		goto b6
	}
	dr = H
	ds = 0
b7:
	aY = dr
	aZ = df
	a0 = ds
	ag = aY
	dt = aZ
	du = a0
b8:
	*(*int32)(unsafe.Add(a, uint32(ag))) = du
	a1 = ag + 128
	dv = dt - 1
	if dv != 0 {
		aY = a1
		aZ = dv
		a0 = ag
		ag = aY
		dt = aZ
		du = a0
		goto b8
	}
	dw = a1
	dx = a1 - 128
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dx
	a2 = dw
	goto bX
b6:
	h = H
	dg = n & 2147483640
	dh = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	di = h + 896
	dj = h + 768
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	dk = h + 640
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	dl = h + 512
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	dm = h + 384
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = h + 256
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = h + 128
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	*(*int32)(unsafe.Add(a, uint32(do))) = h
	af = h + 1024
	dp = dg - 8
	if dp != 0 {
		h = af
		dg = dp
		dh = di
		goto ca
	}
	dq = af - 128
	if df == 0 {
		dw = af
		dx = dq
		goto b9
	}
	dr = af
	ds = dq
	goto b7
s:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if hC != 0 {
		goto u
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = hD & hE
	if ah&255 == 7 {
		dD = l1
		dE = b
		dF = ah
		dG = d
		goto t
	}
	if ah != 0 {
		dC = ah
		goto aa
	}
	a3 = l1
	a4 = b
	am = 0
	J = d
	goto r
L:
	hM = *(*int32)(unsafe.Add(a, _consts[15]))
	if hM != 0 {
		goto cb
	}
cc:
	hU = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[hU].(func(*base.Module, int32))(m, o)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	a5 = am
	a6 = J
	goto g
cb:
	hN = *(*int32)(unsafe.Add(a, _consts[23]))
	hO = m.T0[hN].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = 25702016
	hR = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = hR - hO
	hS = 25702052
	hT = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hT - 1
	goto cc
}
func Fn21026(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var gB, c, k, dn, gC, gD, do, gE, e, gF, dp, dq, gG, g, gH, gI int32
	var az, gJ, gK, gL, gM, gN, gO, bf, gP, dr, gQ, bg, gR, gS, gT, gU int32
	var gV, ao, aA, ap, gW, ds, bh, bi, bj, bk, bl, bm, bn, aB, aC, bo int32
	var dt, du, G, H, aD, d, I, J, K, L, C, N, O, D, gX, P int32
	var n, gY, aE, gZ, g0, r, g1, g2, aF, bp, dv, bq, g3, dw, W, g4 int32
	var dx, dy, dz, dA, br, bs, g5, dB, bt, dC, dD, dE, g6, dF, bu, dG int32
	var dH, g7, dI, g8, dJ, bv, dK, bw, g9, ha, hb, hc, hd, dL, he, hf int32
	var dM, hg, bx, dN, aq, hh, hi, dO, ae, dP, aG, hj, by, dQ, dR, hk int32
	var hl, hm, aH, hn, dS, aI, bz, dT, bA, ho, hp, hq, af, hr, f, o int32
	var hs, dU, dV, ar, dW, ht, hu, hv, hw, dX, dY, hx, hy, hz, hA, bB int32
	var dZ, d0, hB, hC, hD, hE, d1, hF, d2, hG, ag, aJ, hH, d3, d4, hI int32
	var d5, d6, d7, d8, bC, bD, d9, ea, aK, eb, ec, bE, aL, bF, ed, bG int32
	var hJ, ee, X, hK, ef, eg, eh, ei, bH, bI, hL, ej, bJ, ek, el, em int32
	var hM, en, bK, eo, ep, hN, eq, hO, er, bL, es, aM, et, bM, hP, hQ int32
	var hR, hS, bN, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, bO, eu, bP int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, ev, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ew, bQ, ex, bR, ip, iq, ir, is, it, iu int32
	var iv, iw, ix, iy, ey, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, ez int32
	var bS, aN, bT, eA, bU, iJ, eB, ah, iK, eC, eD, bV, bW, iL, eE, bX int32
	var eF, eG, eH, iM, eI, bY, eJ, eK, iN, eL, iO, eM, bZ, eN, b0, iP int32
	var eO, iQ, iR, iS, iT, iU, Y, as, iV, iW, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, b1, eP, b2, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, eQ int32
	var jf, b3, jg, jh, ji, jj, jk, jl, jm, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, jn, jo, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, aO, aP, aQ, aR, aS, aT, aU, aV, ct, aW, aX, cu int32
	var cv, cw, cx, eR, cy, cz, cA, cB, eS, eT, eU, cC, cD, cE, cF, Q int32
	var cG, eV, eW, eX, cH, eY, eZ, cI, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, cJ, e0, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, cK int32
	var cL, aY, cM, cN, jK, R, cO, at, ai, aj, jL, jM, jN, jO, e1, e2 int32
	var jP, j, jQ, jR, aZ, jS, jT, jU, jV, jW, cP, jX, e3, jY, cQ, jZ int32
	var j0, j1, j2, j3, S, j4, e4, cR, j5, j6, Z, e5, j7, e6, e7, j8 int32
	var a0, e8, j9, e9, fa, fb, ka, kb, kc, fc, kd, p, ke, kf, kg, a1 int32
	var kh, a2, ki, kj, fd, kk, kl, km, aa, kn, fe, ff, a3, ko, fg, a4 int32
	var fh, fi, fj, fk, a5, kp, kq, s, au, cS, fl, kr, ks, kt, ku, kv int32
	var av, a6, kw, kx, fm, fn, ky, kz, kA, aw, fo, kB, fp, cT, T, fq int32
	var kC, fr, kD, fs, ft, kE, ax, fu, fv, kF, kG, kH, kI, cU, fw, fx int32
	var fy, kJ, kK, kL, fz, kM, kN, kO, cV, cW, fA, cX, cY, a7, kP, fB int32
	var kQ, fC, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, ay, a8, k2 int32
	var fD, fE, a9, ba, k3, cZ, c0, c1, q, c2, k4, fF, k5, c3, k6, k7 int32
	var k8, k9, la, c4, fG, lb, t, u, v, w, ak, ab, al, lc, fH, ld int32
	var h, le, lf, bb, lg, lh, li, lj, lk, ll, lm, c5, ln, fI, lo, c6 int32
	var lp, lq, lr, ls, lt, U, x, y, V, lu, fJ, lv, i, lw, lx, bc int32
	var ly, lz, lA, lB, lC, lD, lE, c7, lF, fK, lG, c8, lH, lI, lJ, lK int32
	var lL, am int32
	var lM, c9, lN, fL, da, db, b, z, lO, lP, lQ, dc, lR, lS, lT, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, dd, de, fZ, A int64
	var f0, f1, f2, f3, f4, f5, an, lU, E, f6, f7, f8, f9, ga, gb, gc int64
	var l, lV, lW, lX, lY, gd, ge, gf, gg, gh, gi, gj, gk, lZ, l4, l5 int64
	var l6, gl, gm, gn, gp, gq, gr, gs, df, gt, dg, dh, di, dj, bd, be int64
	var dk, gu, dl, dm, ac, l7, gv, l8, l9, gw, ma, gx, mb, gy, B, ad int64
	var mc, gz, F, md, gA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hX, hZ, h7, h9, ii, ik, it, iv, iD, iF, iZ, i1, i9, jb, jj, jl
	_, _, _, _, _, _, _, _ = jt, jv, jE, jG, lj, ll, lB, lD
	gB = m.G0
	c = gB - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	dn = Fn21020(m, l0, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if dn != 0 {
		U = l0
		F = l1
		x = dn
		y = c
		V = k
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	do = Fn21021(m, gD, 1, l1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if do != 0 {
		U = l0
		F = l1
		x = do
		y = c
		V = k
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if gF != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		goto q
	}
	if l3 == 0 {
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e1 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	S = 1
Y:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if j4 < S {
		goto Z
	}
	e4 = 0
	cR = S - 1
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(cR+j5))))
	if j6 == e4 {
		goto aa
	}
	cZ = e4
ab:
	if cZ == 0 {
		S = S + 1
		goto Y
	}
	ma = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ma - 1
	c0 = cZ
	c1 = 0
s:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if q == 0 {
		goto ac
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	mb = *(*int64)(unsafe.Add(a, uint32(q)+136))
	if 0 < mb {
		goto ad
	}
ae:
	fF = Fn19915(m, q)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = c3
	k6 = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+151)) = uint8(k6)
	gy = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = gy
	k7 = 65282
	*(*uint16)(unsafe.Add(a, uint32(q)+148)) = uint16(k7)
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(q)+64)) = gy
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = c3
	if fF == c3 {
		goto af
	}
ag:
	k9 = Fn19916(m, c2, fF)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	c4 = k9
t:
	if c1 != 0 {
		goto ah
	}
	fG = c0
ai:
	t = l0
	B = l1
	u = fG
	v = c
	w = k
b:
	if u != 0 {
		U = t
		F = B
		x = u
		y = v
		V = w
		goto c
	}
	ak = t
	ad = B
	ab = v
	al = w
aj:
	lc = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if lc != 0 {
		goto ak
	}
al:
	U = ak
	F = ad
	x = 0
	y = ab
	V = al
c:
	lu = *(*int32)(unsafe.Add(a, uint32(V)+36))
	switch lu {
	case 0, 3:
		goto am
	default:
		am = x
	}
d:
	m.G0 = y + 32
	return am
a:
	return 0
X:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dp
	dq = Fn20998(m, l0, 9, c+16, dp)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if dq != 0 {
		U = l0
		F = l1
		x = dq
		y = c
		V = k
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gH = Fn20025(m, g, 0)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+100))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	if gJ&144 != 0 {
		goto an
	}
	gL = 4
	*(*uint16)(unsafe.Add(a, uint32(az)+16)) = uint16(gL)
	*(*int64)(unsafe.Add(a, uint32(az))) = l1
u:
	gM = Fn19905(m, g)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM == 100 {
		goto ao
	}
	c9 = 0
ap:
	if g == 0 {
		goto aq
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	lN = *(*int64)(unsafe.Add(a, uint32(g)+136))
	if 0 < lN {
		goto ar
	}
as:
	dr = Fn19915(m, g)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bg
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+151)) = uint8(gR)
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fL
	gS = 65282
	*(*uint16)(unsafe.Add(a, uint32(g)+148)) = uint16(gS)
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = fL
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bg
	if dr == bg {
		goto at
	}
au:
	gU = Fn19916(m, bf, dr)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	ao = gU
v:
	if ao != 0 {
		R = l0
		ac = l1
		cO = l3
		at = ao
		ai = c
		aj = k
		goto w
	}
	if c9 == 0 {
		R = l0
		ac = l1
		cO = l3
		at = ao
		ai = c
		aj = k
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = Fn21014(m, aA)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if ap == 0 {
		cK = l0
		dm = l1
		cL = l3
		aY = aA
		cM = c
		cN = k
		goto x
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	if 0 < ds {
		goto av
	}
	cC = l0
	dl = l1
	cD = l3
	cE = aA
	cF = c
	Q = ap
	cG = k
aw:
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV - eW
	if eW < eV {
		cK = cC
		dm = dl
		cL = cD
		aY = cE
		cM = cF
		cN = cG
		goto x
	}
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if 0 < eX {
		goto ax
	}
ay:
	jA = *(*int32)(unsafe.Add(a, _consts[15]))
	if jA != 0 {
		goto az
	}
aA:
	jI = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[jI].(func(*base.Module, int32))(m, Q)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	cK = cC
	dm = dl
	cL = cD
	aY = cE
	cM = cF
	cN = cG
x:
	jK = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	*(*int32)(unsafe.Add(a, uint32(aY)+44)) = 0
	R = cK
	ac = dm
	cO = cL
	at = jK
	ai = cM
	aj = cN
w:
	if cO == 0 {
		t = R
		B = ac
		u = at
		v = ai
		w = aj
		goto b
	}
	if at != 0 {
		t = R
		B = ac
		u = at
		v = ai
		w = aj
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(R)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+36))
	if jM != 3 {
		ak = R
		ad = ac
		ab = ai
		al = aj
		goto aj
	}
	jN = Fn21030(m, R, ac)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	t = R
	B = ac
	u = jN
	v = ai
	w = aj
	goto b
an:
	Fn19920(m, az, l1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto u
ao:
	lM = Fn19906(m, g, 1)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	c9 = lM
	goto ap
aq:
	ao = 0
	goto v
ar:
	Fn19914(m, bf, g)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto as
at:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if gT == 0 {
		ao = 0
		goto v
	}
	goto au
av:
	bh = l0
	da = l1
	bi = l3
	bj = 0
	bk = aA
	bl = c
	bm = ap
	db = c9
	bn = k
	aB = ds
	aC = ap + 32
aB:
	bo = aB - 1
	dt = aC + bo*12
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if 0 < du {
		goto aC
	}
	cw = bh
	dk = da
	cx = bi
	eR = bj
	cy = bk
	cz = bl
	cA = bm
	gu = db
	cB = bn
	eS = bo
	eT = aC
	eU = aB
aD:
	if 2 <= eU {
		bh = cw
		da = dk
		bi = cx
		bj = eR
		bk = cy
		bl = cz
		bm = cA
		db = gu
		bn = cB
		aB = eS
		aC = eT
		goto aB
	}
	cC = cw
	dl = dk
	cD = cx
	cE = cy
	cF = cz
	Q = cA
	cG = cB
	goto aw
aC:
	G = bh
	b = da
	H = bi
	aD = bj
	d = bk
	I = bl
	J = bm
	z = db
	K = bn
	L = bo
	C = du
	N = aC
	O = aB
	D = dt
aE:
	gX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	P = C - 1
	n = gX + P*56
	lO = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if uint64(z) < uint64(lO) {
		aO = G
		bd = b
		aP = H
		aQ = aD
		aR = d
		aS = I
		aT = J
		be = z
		aU = K
		aV = L
		ct = P
		aW = N
		aX = O
		cu = D
		cv = C
		goto l
	}
	lP = *(*int64)(unsafe.Add(a, uint32(n)+24))
	if uint64(lP) < uint64(z) {
		aO = G
		bd = b
		aP = H
		aQ = aD
		aR = d
		aS = I
		aT = J
		be = z
		aU = K
		aV = L
		ct = P
		aW = N
		aX = O
		cu = D
		cv = C
		goto l
	}
	if aD == 0 {
		goto aF
	}
aG:
	gY = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = gY + 1
	aE = *(*int32)(unsafe.Add(a, uint32(n)+32))
	gZ = base.B2i32(aE <= 0)
	if aE <= 0 {
		goto aH
	}
	dc = base.I64_rem_u_s(b, base.I64_extend_i32_u(aE))
	g0 = *(*int32)(unsafe.Add(a, uint32(n)))
	r = Fn21093(m, d, dc|base.I64_extend_i32_u(g0+65536)<<37)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if r == 0 {
		ch = G
		di = b
		ci = H
		cj = d
		ck = I
		cl = J
		dj = z
		cm = K
		cn = L
		co = P
		cp = N
		cq = O
		cr = D
		cs = C
		goto m
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	lR = base.I64_div_u_s(b, base.I64_extend_i32_s(g2))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	g3 = base.B2i32(bq == 4)
	if bq == 4 {
		goto aI
	}
	dw = 3
aJ:
	if dv <= 16 {
		goto aK
	}
	W = int32(uint32(dv-8) >> (uint(dw) % 32))
aL:
	lS = base.I64_rem_u_s(lR, base.I64_extend_i32_u(W))
	if g3&base.B2i32(4294967296 <= uint64(b)) != 0 {
		bw = 2
		goto y
	}
	if b == 0 {
		goto aM
	}
	dx = 8
	dy = int32(uint32((bp^base.I32_rotr(bp, int32(16)))&-16711936)>>(uint(dx)%32)) ^ base.I32_rotr(bp, dx)
	dz = 1
	if int32(uint32(W)>>(uint(dz)%32)) <= dy {
		bw = dz
		goto y
	}
	dA = base.I32_wrap_i64(lS)
	br = dy + 1
	bs = 8
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = int32(uint32((br^base.I32_rotr(br, int32(16)))&-16711936)>>(uint(bs)%32)) ^ base.I32_rotr(br, bs)
	g5 = *(*int32)(unsafe.Add(a, uint32(r)))
	dB = g5 + bs
	if bq != 4 {
		goto aN
	}
	bu = dA
	dG = W + 1
aO:
	dH = dB + bu<<2
	g7 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if g7 != 0 {
		goto aP
	}
	bv = base.I32_wrap_i64(b)
	dK = 8
	*(*int32)(unsafe.Add(a, uint32(dH))) = int32(uint32((bv^base.I32_rotr(bv, int32(16)))&-16711936)>>(uint(dK)%32)) ^ base.I32_rotr(bv, dK)
f:
	bw = 0
y:
	if bw == 0 {
		goto aQ
	}
	dL = 4
	he = *(*int32)(unsafe.Add(a, uint32(r)))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if hf == dL {
		goto aR
	}
	dM = 8
aS:
	hg = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bx = hg
	dN = dM
	fT = dc
	aq = r
aT:
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+120))
	dO = 8
	if 4294967295 < uint64(b) {
		goto aU
	}
	ae = dN
aV:
	dP = base.I32_div_s(hi-dO, ae)
	if dP <= 32 {
		goto aW
	}
	aG = dP
aX:
	fU = 1
	switch bx {
	case 0:
		dd = 32
		de = fU
		goto z
	case 1:
		goto aY
	default:
	}
aZ:
	fY = 1
	dd = base.I64_extend_i32_u(aG)
	de = base.I64_extend_i32_s(bx)<<(uint(fY)%64) | fY
z:
	fZ = dd
	A = de
a0:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hk != 0 {
		aI = 0
		goto n
	}
	hl = Fn19861(m)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if hl == 0 {
		goto a1
	}
a2:
	if A <= 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	bz = 0
a4:
	f1 = fZ * base.I64_extend_i32_u(ae)
	f2 = f1 + 20
	dT = base.I32_wrap_i64(f2)
	bA = bz
	f3 = A
a5:
	ho = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ho != 0 {
		goto A
	}
	hp = Fn19861(m)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if hp == 0 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
A:
	f4 = f3 - 1
	if f4 != 0 {
		bA = bA + 4
		f3 = f4
		goto a5
	}
	f = bz
B:
	o = base.I32_wrap_i64(A)
	hs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hs != 0 {
		goto C
	}
	dU = base.B2i32(o <= 0)
	if o <= 0 {
		goto D
	}
	dV = 0
	if o != 1 {
		goto a8
	}
	dZ = dV
a9:
	d0 = f + dZ<<2
	hB = *(*int32)(unsafe.Add(a, uint32(d0)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(ae)
	hD = *(*int32)(unsafe.Add(a, uint32(d0)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = 0
D:
	f5 = base.I64_extend32_s(A)
	an = 0
ba:
	lU = int64(*(*int32)(unsafe.Add(a, uint32(n)+32)))
	if lU <= an {
		goto bb
	}
	d1 = 0
	if an != fT {
		goto bc
	}
	ag = aq
	aJ = d1
bd:
	if ag == 0 {
		bN = d1
		goto E
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d3 = 8
	d4 = 4
	hI = *(*int32)(unsafe.Add(a, uint32(ag)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if d5 == d4 {
		goto be
	}
	d6 = d3
bf:
	d7 = base.I32_div_s(hH-d3, d6)
	if 0 < d7 {
		goto bg
	}
bh:
	bM = 0
bi:
	if an != 0 {
		bN = bM
		goto E
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(ag)))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+1)))
	*(*uint8)(unsafe.Add(a, uint32(hQ)+1)) = uint8(hS)
	bN = bM
E:
	if aJ != 0 {
		goto bj
	}
bk:
	if bN == 0 {
		an = an + 1
		goto ba
	}
	if f != 0 {
		goto bl
	}
bm:
	gk = 1
	fZ = base.I64_extend_i32_u(aG)
	A = A<<(uint(gk)%64) | gk
	goto a0
bn:
	cw = aO
	dk = bd
	cx = aP
	eR = aQ
	cy = aR
	cz = aS
	cA = aT
	gu = be
	cB = aU
	eS = aV
	eT = aW
	eU = aX
	goto aD
l:
	if 1 < cv {
		G = aO
		b = bd
		H = aP
		aD = aQ
		d = aR
		I = aS
		J = aT
		z = be
		K = aU
		L = aV
		C = ct
		N = aW
		O = aX
		D = cu
		goto aE
	}
	goto bn
aF:
	lQ = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = lQ + 1
	goto aG
m:
	aO = ch
	bd = di
	aP = ci
	aQ = 1
	aR = cj
	aS = ck
	aT = cl
	be = dj
	aU = cm
	aV = cn
	ct = co
	aW = cp
	aX = cq
	cu = cr
	cv = cs
	goto l
o:
	jn = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[jn].(func(*base.Module, int32))(m, b6)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ch = b4
	di = dg
	ci = b5
	cj = b7
	ck = b8
	cl = b9
	dj = dh
	cm = ca
	cn = cb
	co = cc
	cp = cd
	cq = ce
	cr = cf
	cs = cg
	goto m
F:
	jg = *(*int32)(unsafe.Add(a, _consts[23]))
	jh = m.T0[jg].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = 25702016
	jk = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = jk - jh
	jl = 25702052
	jm = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = jm - 1
	b4 = G
	dg = b
	b5 = H
	b6 = b3
	b7 = d
	b8 = I
	b9 = J
	dh = z
	ca = K
	cb = L
	cc = P
	cd = N
	ce = O
	cf = D
	cg = C
	goto o
aH:
	bx = aE
	dN = 4
	fT = 4294967295
	aq = 0
	goto aT
aI:
	dw = 2
	goto aJ
aK:
	W = 1
	goto aL
aM:
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(aF)+1)) = uint8(g4)
	goto f
bo:
	fM = 56
	fN = 65280
	fO = 40
	fP = 16711680
	fQ = 24
	fR = 4278190080
	fS = 8
	*(*int64)(unsafe.Add(a, uint32(dD))) = b<<(uint(fM)%64) | b&fN<<(uint(fO)%64) | (b&fP<<(uint(fQ)%64) | b&fR<<(uint(fS)%64)) | (int64(uint64(b)>>(uint(fS)%64))&fR | int64(uint64(b)>>(uint(fQ)%64))&fP | (int64(uint64(b)>>(uint(fO)%64))&fN | int64(uint64(b)>>(uint(fM)%64))))
	goto f
aN:
	bt = dA
	dC = W + 1
bp:
	dD = dB + bt<<3
	lT = *(*int64)(unsafe.Add(a, uint32(dD)))
	if lT == 0 {
		goto bo
	}
	dE = 1
	g6 = base.I32_rem_u_s(bt+dE, W)
	dF = dC - dE
	if dF != 0 {
		bt = g6
		dC = dF
		goto bp
	}
	goto f
aP:
	dI = 1
	g8 = base.I32_rem_u_s(bu+dI, W)
	dJ = dG - dI
	if dJ != 0 {
		bu = g8
		dG = dJ
		goto aO
	}
	goto f
aQ:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ha = *(*int32)(unsafe.Add(a, uint32(r)))
	hb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn21055(m, d, base.I64_extend_i32_u(g9+65536)<<37|dc, ha, hb)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, _consts[15]))
	if hd != 0 {
		b3 = r
		goto F
	}
	b4 = G
	dg = b
	b5 = H
	b6 = r
	b7 = d
	b8 = I
	b9 = J
	dh = z
	ca = K
	cb = L
	cc = P
	cd = N
	ce = O
	cf = D
	cg = C
	goto o
aR:
	dM = dL
	goto aS
aU:
	ae = dO
	goto aV
aW:
	aG = 32
	goto aX
aY:
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	by = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	dQ = 8
	dR = int32(uint32((by^base.I32_rotr(by, int32(16)))&-16711936)>>(uint(dQ)%32)) ^ base.I32_rotr(by, dQ)
	if uint32(int32(uint32(aG)>>2)) < uint32(dR) {
		goto aZ
	}
	fV = 32
	fW = base.I64_extend_i32_u(dR) << 2
	if uint64(fW) <= uint64(fV) {
		goto bq
	}
	fX = fW
br:
	dd = fX
	de = fU
	goto z
bq:
	fX = fV
	goto br
g:
	if gZ == 0 {
		goto bs
	}
bt:
	if Y == 0 {
		ch = G
		di = b
		ci = H
		cj = d
		ck = I
		cl = J
		dj = z
		cm = K
		cn = L
		co = P
		cp = N
		cq = O
		cr = D
		cs = C
		goto m
	}
	if 0 < as {
		goto bu
	}
bv:
	jf = *(*int32)(unsafe.Add(a, _consts[15]))
	if jf == 0 {
		b4 = G
		dg = b
		b5 = H
		b6 = Y
		b7 = d
		b8 = I
		b9 = J
		dh = z
		ca = K
		cb = L
		cc = P
		cd = N
		ce = O
		cf = D
		cg = C
		goto o
	}
	b3 = Y
	goto F
bw:
	if o == 0 {
		goto bx
	}
	lZ = base.I64_rem_u_s(b, f5)
	ez = 2
	bS = *(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(lZ)<<(uint(ez)%32))))
	aN = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	l4 = base.I64_div_u_s(b, base.I64_extend_i32_s(o))
	eA = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	iJ = base.B2i32(bU == 4)
	if bU == 4 {
		goto by
	}
	eB = 3
bz:
	if eA <= 16 {
		goto bA
	}
	ah = int32(uint32(eA-8) >> (uint(eB) % 32))
bB:
	l5 = base.I64_rem_u_s(l4, base.I64_extend_i32_u(ah))
	if iJ&base.B2i32(4294967296 <= uint64(b)) != 0 {
		goto e
	}
	if b == 0 {
		goto bC
	}
	eC = 8
	eD = base.I32_wrap_i64(l5)
	bV = int32(uint32((bT^base.I32_rotr(bT, int32(16)))&-16711936)>>(uint(eC)%32)) ^ base.I32_rotr(bT, eC) + 1
	bW = 8
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = int32(uint32((bV^base.I32_rotr(bV, int32(16)))&-16711936)>>(uint(bW)%32)) ^ base.I32_rotr(bV, bW)
	iL = *(*int32)(unsafe.Add(a, uint32(bS)))
	eE = iL + bW
	if bU != 4 {
		goto bD
	}
	bY = eD
	eJ = ah + 1
bE:
	eK = eE + bY<<2
	iN = *(*int32)(unsafe.Add(a, uint32(eK)))
	if iN != 0 {
		goto bF
	}
	bZ = base.I32_wrap_i64(b)
	eN = 8
	*(*int32)(unsafe.Add(a, uint32(eK))) = int32(uint32((bZ^base.I32_rotr(bZ, int32(16)))&-16711936)>>(uint(eN)%32)) ^ base.I32_rotr(bZ, eN)
e:
	if dU == 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = o
	iT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	Fn21017(m, d, iT)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	Y = f
	as = o
	goto g
C:
	if f == 0 {
		goto bI
	}
	if 0 < o {
		goto bJ
	}
bK:
	iz = *(*int32)(unsafe.Add(a, _consts[15]))
	if iz != 0 {
		goto bL
	}
bM:
	iH = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[iH].(func(*base.Module, int32))(m, f)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	Y = 0
	as = 0
	goto g
bb:
	io = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if io == 0 {
		goto bw
	}
	goto C
n:
	if A <= 0 {
		f = aI
		goto B
	}
	bz = aI
	goto a4
bN:
	dS = base.I32_wrap_i64(f0)
	if dS == 0 {
		aI = aH
		goto n
	}
	base.MemoryFill(m, aH, int32(0), dS)
	aI = aH
	goto n
a1:
	f0 = A << 2
	aH = Fn19863(m, f0)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if aH != 0 {
		goto bN
	}
	goto a2
a3:
	f = 0
	goto B
bO:
	if dT != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(af))) = af + 12
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = base.I32_wrap_i64(f1) + 8
	*(*int32)(unsafe.Add(a, uint32(bA))) = af
	goto A
a6:
	af = Fn19863(m, f2)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if af != 0 {
		goto bO
	}
	goto a7
bP:
	base.MemoryFill(m, af, int32(0), dT)
	goto bQ
a8:
	ar = f
	dW = dV
bR:
	ht = *(*int32)(unsafe.Add(a, uint32(ar)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(ae)
	hv = *(*int32)(unsafe.Add(a, uint32(ar)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(hw)+4)) = dX
	dY = ar + 4
	hx = *(*int32)(unsafe.Add(a, uint32(dY)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(ae)
	hz = *(*int32)(unsafe.Add(a, uint32(dY)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA)+4)) = dX
	bB = dW + 2
	if o&2147483646 != bB {
		ar = ar + 8
		dW = bB
		goto bR
	}
	if o&1 == 0 {
		goto D
	}
	dZ = bB
	goto a9
bc:
	hF = *(*int32)(unsafe.Add(a, uint32(n)))
	d2 = Fn21093(m, d, base.I64_extend_i32_u(hF+65536)<<37+an)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	ag = d2
	aJ = d2
	goto bd
be:
	d6 = d4
	goto bf
bg:
	d8 = 8
	bC = d8
	bD = d8
	d9 = d7
bS:
	ea = *(*int32)(unsafe.Add(a, uint32(ag)))
	if d5 == 4 {
		goto bT
	}
	E = *(*int64)(unsafe.Add(a, uint32(bC+ea)))
	if E == 0 {
		goto G
	}
	f6 = 56
	f7 = 65280
	f8 = 40
	f9 = 16711680
	ga = 24
	gb = 4278190080
	gc = 8
	l = E<<(uint(f6)%64) | E&f7<<(uint(f8)%64) | (E&f9<<(uint(ga)%64) | E&gb<<(uint(gc)%64)) | (int64(uint64(E)>>(uint(gc)%64))&gb | int64(uint64(E)>>(uint(ga)%64))&f9 | (int64(uint64(E)>>(uint(f8)%64))&f7 | int64(uint64(E)>>(uint(f6)%64))))
bU:
	lV = base.I64_rem_u_s(l, f5)
	ec = 2
	bE = *(*int32)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(lV)<<(uint(ec)%32))))
	aL = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	lW = base.I64_div_u_s(l, base.I64_extend_i32_s(o))
	ed = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	hJ = base.B2i32(bG == 4)
	if bG == 4 {
		goto bV
	}
	ee = 3
bW:
	if ed <= 16 {
		goto bX
	}
	X = int32(uint32(ed-8) >> (uint(ee) % 32))
bY:
	lX = base.I64_rem_u_s(lW, base.I64_extend_i32_u(X))
	if hJ&base.B2i32(4294967296 <= uint64(l)) != 0 {
		aM = 2
		goto H
	}
	if l == 0 {
		goto bZ
	}
	ef = 8
	eg = int32(uint32((bF^base.I32_rotr(bF, int32(16)))&-16711936)>>(uint(ef)%32)) ^ base.I32_rotr(bF, ef)
	eh = 1
	if int32(uint32(X)>>(uint(eh)%32)) <= eg {
		aM = eh
		goto H
	}
	ei = base.I32_wrap_i64(lX)
	bH = eg + 1
	bI = 8
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = int32(uint32((bH^base.I32_rotr(bH, int32(16)))&-16711936)>>(uint(bI)%32)) ^ base.I32_rotr(bH, bI)
	hL = *(*int32)(unsafe.Add(a, uint32(bE)))
	ej = hL + bI
	if bG != 4 {
		goto b0
	}
	bK = ei
	eo = X + 1
b1:
	ep = ej + bK<<2
	hN = *(*int32)(unsafe.Add(a, uint32(ep)))
	if hN != 0 {
		goto b2
	}
	bL = base.I32_wrap_i64(l)
	es = 8
	*(*int32)(unsafe.Add(a, uint32(ep))) = int32(uint32((bL^base.I32_rotr(bL, int32(16)))&-16711936)>>(uint(es)%32)) ^ base.I32_rotr(bL, es)
h:
	aM = 0
H:
	if aM != 0 {
		bM = aM
		goto bi
	}
G:
	et = d9 - 1
	if et != 0 {
		bC = bC + 8
		bD = bD + 4
		d9 = et
		goto bS
	}
	goto bh
bT:
	aK = *(*int32)(unsafe.Add(a, uint32(bD+ea)))
	if aK == 0 {
		goto G
	}
	eb = 8
	l = base.I64_extend_i32_u(int32(uint32((aK^base.I32_rotr(aK, int32(16)))&-16711936)>>(uint(eb)%32)) ^ base.I32_rotr(aK, eb))
	goto bU
bV:
	ee = ec
	goto bW
bX:
	X = 1
	goto bY
bZ:
	hK = 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+1)) = uint8(hK)
	goto h
b3:
	gd = 56
	ge = 65280
	gf = 40
	gg = 16711680
	gh = 24
	gi = 4278190080
	gj = 8
	*(*int64)(unsafe.Add(a, uint32(el))) = l<<(uint(gd)%64) | l&ge<<(uint(gf)%64) | (l&gg<<(uint(gh)%64) | l&gi<<(uint(gj)%64)) | (int64(uint64(l)>>(uint(gj)%64))&gi | int64(uint64(l)>>(uint(gh)%64))&gg | (int64(uint64(l)>>(uint(gf)%64))&ge | int64(uint64(l)>>(uint(gd)%64))))
	goto h
b0:
	bJ = ei
	ek = X + 1
b4:
	el = ej + bJ<<3
	lY = *(*int64)(unsafe.Add(a, uint32(el)))
	if lY == 0 {
		goto b3
	}
	em = 1
	hM = base.I32_rem_u_s(bJ+em, X)
	en = ek - em
	if en != 0 {
		bJ = hM
		ek = en
		goto b4
	}
	goto h
b2:
	eq = 1
	hO = base.I32_rem_u_s(bK+eq, X)
	er = eo - eq
	if er != 0 {
		bK = hO
		eo = er
		goto b1
	}
	goto h
bj:
	hT = *(*int32)(unsafe.Add(a, _consts[15]))
	if hT != 0 {
		goto b5
	}
b6:
	h1 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[h1].(func(*base.Module, int32))(m, aJ)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto bk
b5:
	hU = *(*int32)(unsafe.Add(a, _consts[23]))
	hV = m.T0[hU].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = 25702016
	hY = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = hY - hV
	hZ = 25702052
	h0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = h0 - 1
	goto b6
bl:
	if dU == 0 {
		goto b7
	}
b8:
	id = *(*int32)(unsafe.Add(a, _consts[15]))
	if id != 0 {
		goto b9
	}
ca:
	im = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[im].(func(*base.Module, int32))(m, f)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto bm
b7:
	bO = f
	eu = o
cb:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP != 0 {
		goto cc
	}
cd:
	ev = eu - 1
	if ev != 0 {
		bO = bO + 4
		eu = ev
		goto cb
	}
	goto b8
cc:
	h3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if h3 != 0 {
		goto ce
	}
cf:
	ib = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[ib].(func(*base.Module, int32))(m, bP)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto cd
ce:
	h4 = *(*int32)(unsafe.Add(a, _consts[23]))
	h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, bP)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = 25702016
	h8 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = h8 - h5
	h9 = 25702052
	ia = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ia - 1
	goto cf
b9:
	ie = *(*int32)(unsafe.Add(a, _consts[23]))
	ig = m.T0[ie].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = 25702016
	ij = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ij - ig
	ik = 25702052
	il = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = il - 1
	goto ca
bI:
	ew = 0
	Y = ew
	as = ew
	goto g
bJ:
	bQ = f
	ex = base.I32_wrap_i64(A)
cg:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		goto ch
	}
ci:
	ey = ex - 1
	if ey != 0 {
		bQ = bQ + 4
		ex = ey
		goto cg
	}
	goto bK
ch:
	ip = *(*int32)(unsafe.Add(a, _consts[15]))
	if ip != 0 {
		goto cj
	}
ck:
	ix = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[ix].(func(*base.Module, int32))(m, bR)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto ci
cj:
	iq = *(*int32)(unsafe.Add(a, _consts[23]))
	ir = m.T0[iq].(func(*base.Module, int32) int32)(m, bR)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = 25702016
	iu = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = iu - ir
	iv = 25702052
	iw = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = iw - 1
	goto ck
bL:
	iA = *(*int32)(unsafe.Add(a, _consts[23]))
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = 25702016
	iE = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = iE - iB
	iF = 25702052
	iG = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = iG - 1
	goto bM
bx:
	Y = f
	as = 0
	goto g
by:
	eB = ez
	goto bz
bA:
	ah = 1
	goto bB
bC:
	iK = 1
	*(*uint8)(unsafe.Add(a, uint32(aN)+1)) = uint8(iK)
	goto e
cl:
	gl = 56
	gm = 65280
	gn = 40
	gp = 16711680
	gq = 24
	gr = 4278190080
	gs = 8
	*(*int64)(unsafe.Add(a, uint32(eG))) = b<<(uint(gl)%64) | b&gm<<(uint(gn)%64) | (b&gp<<(uint(gq)%64) | b&gr<<(uint(gs)%64)) | (int64(uint64(b)>>(uint(gs)%64))&gr | int64(uint64(b)>>(uint(gq)%64))&gp | (int64(uint64(b)>>(uint(gn)%64))&gm | int64(uint64(b)>>(uint(gl)%64))))
	goto e
bD:
	bX = eD
	eF = ah + 1
cm:
	eG = eE + bX<<3
	l6 = *(*int64)(unsafe.Add(a, uint32(eG)))
	if l6 == 0 {
		goto cl
	}
	eH = 1
	iM = base.I32_rem_u_s(bX+eH, ah)
	eI = eF - eH
	if eI != 0 {
		bX = iM
		eF = eI
		goto cm
	}
	goto e
bF:
	eL = 1
	iO = base.I32_rem_u_s(bY+eL, ah)
	eM = eJ - eL
	if eM != 0 {
		bY = iO
		eJ = eM
		goto bE
	}
	goto e
bG:
	b0 = f
	df = 0
cn:
	iP = *(*int32)(unsafe.Add(a, uint32(n)))
	eO = *(*int32)(unsafe.Add(a, uint32(b0)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eO)))
	iR = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	Fn21055(m, d, df+base.I64_extend_i32_u(iP+65536)<<37, iQ, iR)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	gt = df + 1
	if A&2147483647 != gt {
		b0 = b0 + 4
		df = gt
		goto cn
	}
	goto bH
bs:
	iV = *(*int32)(unsafe.Add(a, _consts[15]))
	if iV != 0 {
		goto co
	}
cp:
	i3 = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[i3].(func(*base.Module, int32))(m, aq)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto bt
co:
	iW = *(*int32)(unsafe.Add(a, _consts[23]))
	iX = m.T0[iW].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = 25702016
	i0 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = i0 - iX
	i1 = 25702052
	i2 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = i2 - 1
	goto cp
bu:
	b1 = Y
	eP = as
cq:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 != 0 {
		goto cr
	}
cs:
	eQ = eP - 1
	if eQ != 0 {
		b1 = b1 + 4
		eP = eQ
		goto cq
	}
	goto bv
cr:
	i5 = *(*int32)(unsafe.Add(a, _consts[15]))
	if i5 != 0 {
		goto ct
	}
cu:
	jd = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[jd].(func(*base.Module, int32))(m, b2)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto cs
ct:
	i6 = *(*int32)(unsafe.Add(a, _consts[23]))
	i7 = m.T0[i6].(func(*base.Module, int32) int32)(m, b2)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = 25702016
	ja = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ja - i7
	jb = 25702052
	jc = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = jc - 1
	goto cu
ax:
	cH = Q + 40
	eY = 0
	eZ = eX
cv:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if cI != 0 {
		goto cw
	}
	cJ = eZ
cx:
	e0 = eY + 1
	if e0 < cJ {
		cH = cH + 12
		eY = e0
		eZ = cJ
		goto cv
	}
	goto ay
cw:
	jp = *(*int32)(unsafe.Add(a, _consts[15]))
	if jp != 0 {
		goto cy
	}
cz:
	jx = *(*int32)(unsafe.Add(a, _consts[17]))
	m.T0[jx].(func(*base.Module, int32))(m, cI)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	cJ = jz
	goto cx
cy:
	jq = *(*int32)(unsafe.Add(a, _consts[23]))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, cI)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = 25702016
	ju = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = ju - jr
	jv = 25702052
	jw = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = jw - 1
	goto cz
az:
	jB = *(*int32)(unsafe.Add(a, _consts[23]))
	jC = m.T0[jB].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = 25702016
	jF = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = jF - jC
	jG = 25702052
	jH = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = jH - 1
	goto aA
r:
	e2 = Fn20998(m, l0, l3|2, c+28, 0)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if e2 != 0 {
		t = l0
		B = l1
		u = e2
		v = c
		w = k
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jQ = Fn20025(m, j, 0)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ != 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+100))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+17)))
	if jS&144 != 0 {
		goto cA
	}
	jU = 4
	*(*uint16)(unsafe.Add(a, uint32(aZ)+16)) = uint16(jU)
	*(*int64)(unsafe.Add(a, uint32(aZ))) = l1
I:
	jV = Fn19905(m, j)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV == 100 {
		goto q
	}
	if j == 0 {
		goto cB
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	l7 = *(*int64)(unsafe.Add(a, uint32(j)+136))
	if 0 < l7 {
		goto cC
	}
cD:
	e3 = Fn19915(m, j)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = cQ
	jZ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+151)) = uint8(jZ)
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = gv
	j0 = 65282
	*(*uint16)(unsafe.Add(a, uint32(j)+148)) = uint16(j0)
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = gv
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = cQ
	if e3 == cQ {
		goto cE
	}
cF:
	j2 = Fn19916(m, cP, e3)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	t = l0
	B = l1
	u = j2
	v = c
	w = k
	goto b
cA:
	Fn19920(m, aZ, l1)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto I
cB:
	t = l0
	B = l1
	u = 0
	v = c
	w = k
	goto b
cC:
	Fn19914(m, cP, j)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto cD
cE:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+87)))
	if j1 == 0 {
		t = l0
		B = l1
		u = 0
		v = c
		w = k
		goto b
	}
	goto cF
cG:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = lb
	t = l0
	B = l1
	u = 0
	v = c
	w = k
	goto b
Z:
	gx = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if gx <= 0 {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gx - 1
	if l3 != 0 {
		goto cG
	}
	c0 = 0
	c1 = 1
	goto s
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if Z != 0 {
		goto cI
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l2+cR<<2)))
	p = kd
cJ:
	ke = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if ke == 0 {
		goto J
	}
	kf = Fn20990(m, e, p)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if kf == 0 {
		goto J
	}
	a1 = Fn19983(m, p)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if a2&2 == 0 {
		goto K
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	if ki != 1 {
		goto K
	}
	kj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aa = kj
i:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	if kn == 0 {
		a4 = 16
		goto L
	}
	fe = 20
	ff = 0
	if aa == 17 {
		a9 = fe
		ba = ff
		goto p
	}
	a3 = 17
cK:
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a1))))
	if ko == 0 {
		a4 = a3
		goto L
	}
	fg = a3 + 1
	if fg != aa {
		a3 = fg
		goto cK
	}
	a9 = fe
	ba = ff
p:
	Fn19980(m, ba)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	cZ = a9
	goto ab
cI:
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+120))
	if e5 == 0 {
		goto M
	}
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+144)))
	if uint32(j7) <= uint32(S) {
		goto M
	}
	a0 = e5 + S*40
cL:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+16)))
	if e8&8192 != 0 {
		goto cM
	}
cN:
	e9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	fa = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	if fa == 0 {
		goto cO
	}
cP:
	kb = Fn19916(m, e9, fa)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	fc = kb
cQ:
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = fc
	p = a0
	goto cJ
M:
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	e7 = 25
	*(*int32)(unsafe.Add(a, uint32(e6)+64)) = e7
	Fn19925(m, e6, e7)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	a0 = 23766712
	goto cL
cM:
	j9 = e8&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(a0)+16)) = uint16(j9)
	goto cN
cO:
	fb = 0
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+87)))
	if ka == fb {
		fc = fb
		goto cQ
	}
	goto cP
j:
	*(*int64)(unsafe.Add(a, uint32(e)+100)) = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fD = k2 + cR<<3
	l8 = *(*int64)(unsafe.Add(a, uint32(fD)))
	l9 = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	gw = l8 - l9
	*(*int64)(unsafe.Add(a, uint32(fD))) = gw
	if ay != 0 {
		goto cR
	}
	fE = base.I32_wrap_i64(gw>>63) & 267
cS:
	a9 = fE
	ba = a8
	goto p
N:
	kP = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if kP == 0 {
		goto cT
	}
cU:
	fC = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if fC != 0 {
		goto cV
	}
	kV = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kW = *(*int32)(unsafe.Add(a, uint32(e)+100))
	kX = *(*int32)(unsafe.Add(a, uint32(e)+104))
	kY = *(*int32)(unsafe.Add(a, uint32(e)+80))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+12))
	k0 = m.T0[kZ].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, kV, c+16, 4, cY, cX, kW, kX, 14157)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	ay = k0
	a8 = a7
	goto j
J:
	fj = 0
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(fk))%64)&1125899907104772 == 0 {
		goto cW
	}
	s = p
	au = fk
	cS = fj
cX:
	fl = 514
	if au&fl != fl {
		goto O
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if kr != 1 {
		goto O
	}
	ks = *(*int32)(unsafe.Add(a, uint32(s)+8))
	av = au
	a6 = ks
P:
	if av&2 == 0 {
		goto Q
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	if kw != 1 {
		goto Q
	}
	kx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aw = kx
k:
	fo = 0
	kB = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if kB == fo {
		goto cY
	}
	cT = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if T == cT {
		cV = cT
		cW = cT
		goto R
	}
	fq = *(*int32)(unsafe.Add(a, uint32(T)+120))
	if fq == 0 {
		goto S
	}
	kC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fr = kC + S
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(T)+144)))
	if uint32(kD) <= uint32(fr) {
		goto S
	}
	ax = fq + fr*40
cZ:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+16)))
	fv = 514
	if fu&fv != fv {
		goto T
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+18)))
	if kF != 1 {
		goto T
	}
	kG = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cU = kG
U:
	fw = *(*int32)(unsafe.Add(a, uint32(T)))
	fx = *(*int32)(unsafe.Add(a, uint32(T)+36))
	if fx == 0 {
		goto c0
	}
c1:
	kK = Fn19916(m, fw, fx)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	fz = kK
c2:
	*(*int32)(unsafe.Add(a, uint32(T)+36)) = fz
	kM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kN = Fn20021(m, T, kM+S)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	cV = cU
	cW = kN
R:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = cW
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = cV
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fA
	if a6 == fA {
		ay = fo
		a8 = cS
		goto j
	}
	cX = aw
	cY = a6
	a7 = cS
	goto N
K:
	if a2&16 != 0 {
		goto c3
	}
	if a2&1 != 0 {
		aa = 0
		goto i
	}
	kl = Fn19987(m, p, 1)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	aa = kl
	goto i
c3:
	fd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if a2&1024 == 0 {
		aa = fd
		goto i
	}
	kk = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = kk + fd
	goto i
L:
	fh = 16
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = a1 + fh
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = a4 - fh
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fi
	cX = aa + (a4 ^ -1)
	cY = a4 + a1 + 1
	a7 = fi
	goto N
cW:
	a5 = Fn19992(m, p)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if a5 != 0 {
		kq = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+16)))
		s = a5
		au = kq
		cS = a5
		goto cX
	}
	a9 = 7
	ba = fj
	goto p
O:
	if au&1 != 0 {
		av = au
		a6 = 0
		goto P
	}
	kt = Fn19870(m, s, 1)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	av = kv
	a6 = kt
	goto P
Q:
	fm = av & 65535
	if av&16 != 0 {
		goto c4
	}
	if fm&1 != 0 {
		aw = 0
		goto k
	}
	kz = Fn19987(m, s, 1)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	aw = kz
	goto k
c4:
	fn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if fm&1024 == 0 {
		aw = fn
		goto k
	}
	ky = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = ky + fn
	goto k
cY:
	fp = 0
	cV = fp
	cW = fp
	goto R
T:
	if fu&1 != 0 {
		cU = 0
		goto U
	}
	kH = Fn19870(m, ax, 1)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	cU = kH
	goto U
S:
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	ft = 25
	*(*int32)(unsafe.Add(a, uint32(fs)+64)) = ft
	Fn19925(m, fs, ft)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	ax = 23766712
	goto cZ
c0:
	fy = 0
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+87)))
	if kJ == fy {
		fz = fy
		goto c2
	}
	goto c1
cT:
	fB = Fn21022(m, e)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if fB != 0 {
		ay = fB
		a8 = a7
		goto j
	}
	goto cU
cV:
	kR = *(*int32)(unsafe.Add(a, uint32(e)+76))
	kS = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	kT = m.T0[kS].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, kR, c+16, 4, cY, cX, 14157)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	ay = kT
	a8 = a7
	goto j
cR:
	fE = ay
	goto cS
cH:
	c0 = 267
	c1 = 0
	goto s
ac:
	c4 = 0
	goto t
ad:
	Fn19914(m, c2, q)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto ae
af:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+87)))
	if k8 == 0 {
		c4 = 0
		goto t
	}
	goto ag
ah:
	fG = c4
	goto ai
V:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	mc = *(*int64)(unsafe.Add(a, uint32(h)+136))
	if 0 < mc {
		goto c5
	}
c6:
	fI = Fn19915(m, h)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = c6
	lp = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+151)) = uint8(lp)
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = gz
	lq = 65282
	*(*uint16)(unsafe.Add(a, uint32(h)+148)) = uint16(lq)
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = gz
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c6
	if fI == c6 {
		goto c7
	}
c8:
	ls = Fn19916(m, c5, fI)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	U = ak
	F = ad
	x = ls
	y = ab
	V = al
	goto c
ak:
	fH = Fn20998(m, ak, 8, ab+12, 0)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if fH != 0 {
		U = ak
		F = ad
		x = fH
		y = ab
		V = al
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	le = Fn20025(m, h, 0)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	if le == 0 {
		goto c9
	}
	ll = Fn19905(m, h)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if h != 0 {
		goto V
	}
	goto al
c9:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+100))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+17)))
	if lg&144 != 0 {
		goto da
	}
	li = 4
	*(*uint16)(unsafe.Add(a, uint32(bb)+16)) = uint16(li)
	*(*int64)(unsafe.Add(a, uint32(bb))) = ad
db:
	lj = Fn19905(m, h)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto V
da:
	Fn19920(m, bb, ad)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto db
c5:
	Fn19914(m, c5, h)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	goto c6
c7:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+87)))
	if lr == 0 {
		U = ak
		F = ad
		x = 0
		y = ab
		V = al
		goto c
	}
	goto c8
am:
	if x != 0 {
		am = x
		goto d
	}
	fJ = Fn20998(m, U, 6, y+12, 0)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if fJ != 0 {
		am = fJ
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lw = Fn20025(m, i, 0)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if lw == 0 {
		goto dc
	}
	lD = Fn19905(m, i)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if i == 0 {
		am = 0
		goto d
	}
dd:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	md = *(*int64)(unsafe.Add(a, uint32(i)+136))
	if 0 < md {
		goto de
	}
df:
	fK = Fn19915(m, i)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = c8
	lH = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+151)) = uint8(lH)
	gA = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = gA
	lI = 65282
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(lI)
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = gA
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = c8
	if fK == c8 {
		goto dg
	}
W:
	lK = Fn19916(m, c7, fK)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	am = lK
	goto d
dc:
	bc = *(*int32)(unsafe.Add(a, uint32(i)+100))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+17)))
	if ly&144 != 0 {
		goto dh
	}
	lA = 4
	*(*uint16)(unsafe.Add(a, uint32(bc)+16)) = uint16(lA)
	*(*int64)(unsafe.Add(a, uint32(bc))) = F
di:
	lB = Fn19905(m, i)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto dd
dh:
	Fn19920(m, bc, F)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto di
de:
	Fn19914(m, c7, i)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto df
dg:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+87)))
	if lJ == 0 {
		am = 0
		goto d
	}
	goto W
	goto W
}
func Fn21440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eL, C, eM, eN, aP, bt, eO, b7, eP, eQ, eR, eS, b8, eT, eU, b9 int32
	var eV, eW, ca, eX, cb, eY, eZ, e0, e1, r, e2, e3, cc, e4, e5, ar int32
	var as, aQ, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, az, fi int32
	var e, b, n, c, f, g, i, w, x, G, H, fj, fk, fl, fm, cd int32
	var fn, fo, fp, fq, fr, fs, ft, ce, ag, fu, fv, fw, d, fx, cf, bu int32
	var fy, fz, cg, fA, bv, fB, fC, ch, ci, cj, bw, aA, fD, ck, bx, fE int32
	var fF, fG, aR, fH, aB, ah, by, cl, fI, fJ, fK, fL, fM, fN, fO, cm int32
	var cn, co, aC, fP, aS, fQ, cp, fR, fS, cq, cr, fT, cs, fU, fV, ct int32
	var fW, fX, cu, cv, aT, fY, fZ, cw, f0, cx, cy, f1, cz, f2, cA, f3 int32
	var cB, f4, aU, cC, cD, cE, f5, cF, cG, cH, f6, f7, bz, cI, cJ, f8 int32
	var bA, bB, cK, f9, cL, bC, aV, ga, cM, gb, gc, cN, cO, aW, gd, ge int32
	var cP, gf, cQ, cR, gg, gh, cS, gi, gj, cT, gk, gl, cU, cV, aX, gm int32
	var gn, cW, gp, cX, cY, gq, cZ, gr, gs, gt, gu, I, c0, gv, gw, gx int32
	var c1, gy, c2, gz, gA, gB, c3, y, gC, s, gD, gE, gF, gG, c4, gH int32
	var gI, c5, c6, gJ, c7, gK, gL, c8, gM, gN, c9, da, aY, gO, gP, db int32
	var gQ, dc, dd, gR, de, gS, df, gT, dg, gU, aZ, dh, di, dj, gV, dk int32
	var dl, dm, gW, gX, bD, dn, do, gY, bE, bF, dp, gZ, dq, bG, a0, g0 int32
	var dr, g1, g2, ds, dt, a1, g3, g4, du, g5, dv, dw, g6, g7, dx, g8 int32
	var g9, dy, ha, hb, dz, dA, a2, hc, hd, dB, he, dC, dD, hf, dE, hg int32
	var hh, dF, hi, hj, dG, hk, hl, dH, hm, hn, ho, hp, t, l, u, dI int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, dJ, hz, hA, hB, a3, hC, hD int32
	var hE, am, hF, hG, hH, S, bH, dK, dL, dM, dN, dO, dP, dQ, hI, a4 int32
	var hJ, an, hK, dR, bI, hL, a5, hM, hN, hO, hP, dS, hQ, dT, hR, a6 int32
	var hS, hT, a7, dU, hU, bJ, hV, bK, dV, hW, hX, hY, dW, hZ, h0, h1 int32
	var h2, dX, h3, h4, h5, aD, h6, dY, h7, h8, h9, ia, aE, ib, bL, bM int32
	var dZ, d0, ic, id, bN, ie, d1, ig, ih, ii, ij, ik, d2, il, im, in int32
	var io, ip, d3, iq, ir, is, it, iu, iv, bO, iw, d4, ix, d5, iy, d6 int32
	var d7, iz, iA, d8, d9, iB, iC, iD, iE, iF, ea, iG, iH, bP, iI, eb int32
	var ec, iJ, iK, iL, ed, iM, iN, ee, bQ, a8, ef, bR, iO, eg, eh, ei int32
	var a9, ej, ek, ba, iP, iQ, iR, iS, el, iT, iU, em, en, eo, ep, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, eq, i7, i8, bS, er int32
	var i9, ja, jb, jc, jd, je, jf, aF, z, o, J, A, K, aG, B, L int32
	var N, aH, aI, aJ, aK, jg, es, jh, ji, jj, jk, ai, D, at, aj, bT int32
	var au, av, aw, ax, bb, bc, bd, bU, jl, jm, jn, et, jo, jp, jq, jr int32
	var E, k, T, v, U, ao, ap, aL, be, aM, aN, js, eu, jt, ju, jv int32
	var jw, jx, jy, jz, jA, jB, bf, jC, bg, jD, jE, jF, jG, jH, jI, bV int32
	var ev, jJ, jK, jL, jM, ew, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, bh, aO, bi, bj, bk, bW, bX, bl, bY, bZ, b0, jZ, F, j int32
	var ak, bm, p, ay, ex, ey, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, kd, ez, ke, kf, eA, eB, kg, eC, eD, kh, bn, ki, kj int32
	var bo, bp, bq, br, b1, bs, b2, b3, b4, V, q, W, X, Y, Z, O int32
	var P, kk, kl, eE, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, Q, h, aa, R, al, b5, kz, kA, kB, eF, eG, kC, eH, eI, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, ab, ac, ad, kL, ae, af int32
	var eJ, kM, b6, eK, aq int64
	_, _ = jy, kF
	eL = m.G0
	C = eL - 80
	m.G0 = C
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if eM&1 != 0 {
		goto Y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if l1 == 0 {
		goto m
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if eO&8 == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if b7 != 0 {
		goto Z
	}
aa:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if eR <= 0 {
		goto m
	}
	Fn21452(m, l1, l0, 8489451, 0)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(b8)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+16))
	b9 = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, b8, l1, l2)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if b9 != 0 {
		ae = b9
		af = C
		goto d
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eW != 1 {
		goto ab
	}
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ca)
	if bt == ca {
		goto ac
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bt)+120))
	switch fh - 4 {
	case 0:
		Q = l0
		h = l1
		aa = l2
		R = C
		al = aP
		goto e
	case 1:
		ab = l2
		ac = 56
		ad = C
		goto f
	default:
		az = bt
	}
ad:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = l0
	b = l1
	n = l2
	c = az
	f = C
	g = az + 4
	i = az + 20
	w = aP
	x = az + 48
	G = l1 + 120
	H = fi
ae:
	fj = Fn21693(m, b)
	a = m.M
	kM = Fn21381(m, b, fj)
	a = m.M
	if kM < 0 {
		goto af
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+120))
	switch fl {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto u
	case 3:
		E = e
		k = b
		T = n
		v = c
		U = f
		ao = g
		ap = i
		aL = w
		be = x
		aM = G
		aN = H
		goto v
	default:
		bh = e
		aO = b
		bi = n
		bj = c
		bk = f
		bW = g
		bX = i
		bl = w
		bY = x
		bZ = G
		b0 = H
	}
K:
	jZ = *(*int32)(unsafe.Add(a, uint32(aO)+260))
	if jZ != 0 {
		e = bh
		b = aO
		n = bi
		c = bj
		f = bk
		g = bW
		i = bX
		w = bl
		x = bY
		G = bZ
		H = b0
		goto ae
	}
	F = bh
	j = aO
	ak = bi
	bm = bj
	p = bk
	ay = bl
ai:
	ex = *(*int32)(unsafe.Add(a, uint32(j)+2248))
	ey = ex - 200
	j0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+4)))
	if j1&1 != 0 {
		goto aj
	}
	if uint32(ey) < 100 {
		goto w
	}
	j7 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[j7].(func(*base.Module, int32))(m, 0)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+260)) = 0
	Fn21442(m, F, bm, 5, j)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(j)+192))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = ka
	Fn21447(m, j, 8956873, p+32)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	ab = ak
	ac = 7
	ad = p
f:
	kL = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(kL)
	ae = ac
	af = ad
d:
	m.G0 = af + 80
	return ae
Y:
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(eN)
	ae = 0
	af = C
	goto d
Z:
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if eP <= 0 {
		goto m
	}
	goto aa
a:
	return 0
ab:
	ae = 0
	af = C
	goto d
e:
	b5 = 0
	kz = *(*int32)(unsafe.Add(a, uint32(h)+268))
	kA = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[kA].(func(*base.Module, int32))(m, kz)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(al)))
	if eG == eF {
		goto ak
	}
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+120))
	eI = 4
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(base.B2i32(eH == eI))
	if eH != eI {
		ae = b5
		af = R
		goto d
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+17)))
	kE = kD | 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+17)) = uint8(kE)
	kF = Fn21778(m, h+120, h)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	Fn21814(m, h)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(h)+1088)) = aq
	*(*int64)(unsafe.Add(a, uint32(h)+1200)) = aq
	*(*int64)(unsafe.Add(a, uint32(h)+1096)) = aq
	*(*int64)(unsafe.Add(a, uint32(h)+1192)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+1520)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+1544)) = aq
	*(*int64)(unsafe.Add(a, uint32(h)+1296)) = aq
	*(*int64)(unsafe.Add(a, uint32(h)+1552)) = aq
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1524)))
	kJ = kI & 249
	*(*uint8)(unsafe.Add(a, uint32(h)+1524)) = uint8(kJ)
	Fn21439(m, Q, h)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	ae = b5
	af = R
	goto d
ac:
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(eX)+36))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+25)))
	if eY&64 != 0 {
		goto al
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[72]))
	r = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, 1, 128)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if r == 0 {
		goto am
	}
	if l1 == 0 {
		goto x
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if e3&8 == 0 {
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cc != 0 {
		goto an
	}
ao:
	Fn21450(m, l1, 8609448, 0)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
x:
	ar = r + 4
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 16384
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	as = r + 20
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	aQ = r + 48
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 0
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+32)) = uint8(e6)
	Fn22099(m, r+64, 4096)
	a = m.M
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+50)))
	e8 = e7&252 | 3
	*(*uint8)(unsafe.Add(a, uint32(aQ)+50)) = uint8(e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if e9 != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if fc != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(r)+124)))
	fg = ff & 241
	*(*uint8)(unsafe.Add(a, uint32(r)+124)) = uint8(fg)
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(r)+112)) = eJ
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = eJ
	*(*int32)(unsafe.Add(a, uint32(aP))) = r
	az = r
	goto ad
al:
	eZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = eZ
	Fn21447(m, l1, 9028924, C - -64)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ae = 1
	af = C
	goto d
am:
	ae = 27
	af = C
	goto d
an:
	e4 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if e4 <= 0 {
		goto x
	}
	goto ao
ap:
	fa = *(*int32)(unsafe.Add(a, uint32(ar)))
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(fa))) = uint8(fb)
	goto aq
ar:
	fd = *(*int32)(unsafe.Add(a, uint32(as)))
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(fe)
	goto as
g:
	kk = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	if kk == 5 {
		ab = W
		ac = X
		ad = Z
		goto f
	}
	if q == 0 {
		goto n
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1032)))
	if kl&8 == 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)+2024))
	if eE != 0 {
		goto at
	}
au:
	kn = *(*int32)(unsafe.Add(a, uint32(V)))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	if ko <= 0 {
		goto n
	}
	Fn21452(m, q, V, 9267100, 0)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(Y)+120)) = 5
	kq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kq != 0 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if kt != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+2244)) = 0
	kw = *(*int32)(unsafe.Add(a, uint32(q)+268))
	kx = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[kx].(func(*base.Module, int32))(m, kw)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+268)) = 0
	ab = W
	ac = X
	ad = Z
	goto f
y:
	if br == 0 {
		Q = bo
		h = bp
		aa = bq
		R = bs
		al = b4
		goto e
	}
	V = bo
	q = bp
	W = bq
	X = br
	Y = b1
	Z = bs
	O = b2
	P = b3
	goto g
af:
	Fn21447(m, b, 8437455, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	V = e
	q = b
	W = n
	X = 28
	Y = c
	Z = f
	O = g
	P = i
	goto g
v:
	if k == 0 {
		goto o
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1032)))
	if js&8 == 0 {
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)+2024))
	if eu != 0 {
		goto az
	}
aA:
	ju = *(*int32)(unsafe.Add(a, uint32(E)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+8))
	if jv <= 0 {
		goto o
	}
	Fn21452(m, k, E, 8799024, 0)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
o:
	jx = *(*int32)(unsafe.Add(a, uint32(k)+260))
	if jx == 0 {
		F = E
		j = k
		ak = T
		bm = v
		p = U
		ay = aL
		goto ai
	}
	jy = Fn21778(m, aM, k)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+124)))
	if jA&2 == 0 {
		goto aB
	}
aC:
	bf = 81
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1032)))
	if jC&8 == 0 {
		ab = T
		ac = bf
		ad = U
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+2024))
	if bg != 0 {
		goto aD
	}
aE:
	jE = *(*int32)(unsafe.Add(a, uint32(E)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+8))
	if 0 < jF {
		goto aF
	}
	bV = bg
aG:
	if bV == 0 {
		goto aH
	}
	ev = bV
aI:
	jJ = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if jJ <= 0 {
		ab = T
		ac = bf
		ad = U
		goto f
	}
aH:
	Fn21450(m, k, 8800267, 0)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	ab = T
	ac = bf
	ad = U
	goto f
z:
	bU = Fn21695(m, D)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if bT == 0 {
		bo = ai
		bp = D
		bq = at
		br = bU
		b1 = aj
		bs = au
		b2 = av
		b3 = aw
		b4 = ax
		goto y
	}
	if bU != 0 {
		bo = ai
		bp = D
		bq = at
		br = bU
		b1 = aj
		bs = au
		b2 = av
		b3 = aw
		b4 = ax
		goto y
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aj)+120))
	if jm == 3 {
		E = ai
		k = D
		T = at
		v = aj
		U = au
		ao = av
		ap = aw
		aL = ax
		be = bb
		aM = bc
		aN = bd
		goto v
	}
	if D == 0 {
		goto p
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1032)))
	if jn&8 == 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)+2024))
	if et != 0 {
		goto aJ
	}
aK:
	jp = *(*int32)(unsafe.Add(a, uint32(ai)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+8))
	if jq <= 0 {
		goto p
	}
	Fn21452(m, D, ai, 9266195, 0)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(aj)+120)) = 3
	E = ai
	k = D
	T = at
	v = aj
	U = au
	ao = av
	ap = aw
	aL = ax
	be = bb
	aM = bc
	aN = bd
	goto v
j:
	if o == 0 {
		goto L
	}
	if A == 0 {
		goto L
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1032)))
	if jg&8 == 0 {
		V = z
		q = o
		W = J
		X = A
		Y = K
		Z = B
		O = L
		P = N
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(o)+2024))
	if es != 0 {
		goto aL
	}
aM:
	ji = *(*int32)(unsafe.Add(a, uint32(z)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	if jj <= 0 {
		V = z
		q = o
		W = J
		X = A
		Y = K
		Z = B
		O = L
		P = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = A
	Fn21452(m, o, z, 8960843, B+48)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	V = z
	q = o
	W = J
	X = A
	Y = K
	Z = B
	O = L
	P = N
	goto g
k:
	z = e
	o = b
	J = n
	A = aF
	K = c
	aG = 0
	B = f
	L = g
	N = i
	aH = w
	aI = x
	aJ = G
	aK = H
	goto j
M:
	Fn21447(m, b, 8843769, 0)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	z = e
	o = b
	J = n
	A = 56
	K = c
	aG = 0
	B = f
	L = g
	N = i
	aH = w
	aI = x
	aJ = G
	aK = H
	goto j
aN:
	Fn21447(m, b, 8390070, 0)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	bo = e
	bp = b
	bq = n
	br = bN
	b1 = c
	bs = f
	b2 = g
	b3 = i
	b4 = w
	goto y
u:
	if b == 0 {
		goto q
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if ip&8 == 0 {
		goto q
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if d3 != 0 {
		goto aO
	}
aP:
	ir = *(*int32)(unsafe.Add(a, uint32(e)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	if is <= 0 {
		goto q
	}
	Fn21452(m, b, e, 8779437, 0)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
q:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if iu == 0 {
		goto r
	}
aQ:
	iv = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	bO = Fn21329(m, b, iv, f+75, 1, f+76)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if bO != 0 {
		goto aR
	}
	d4 = Fn21695(m, b)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if d4 == 0 {
		goto aS
	}
	d5 = d4
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	z = e
	o = b
	J = n
	A = d5
	K = c
	aG = 1
	B = f
	L = g
	N = i
	aH = w
	aI = x
	aJ = G
	aK = H
	goto j
l:
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(bL) <= uint32(bM) {
		goto N
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = bM + ib
	ic = *(*int32)(unsafe.Add(a, uint32(dZ)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+32))
	bN = m.T0[id].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, dZ, b, d0, bL-bM, 0, f+76)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if bN == 81 {
		goto N
	}
	if bN != 0 {
		goto aN
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d1 + ig
	Fn21446(m, b, 2, d0, d1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
N:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(ii) < uint32(bL) {
		Q = e
		h = b
		aa = n
		R = f
		al = w
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ij == 2 {
		goto u
	}
	if aE != 0 {
		goto s
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if ik&8 == 0 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if d2 != 0 {
		goto aU
	}
aV:
	im = *(*int32)(unsafe.Add(a, uint32(e)))
	in = *(*int32)(unsafe.Add(a, uint32(im)+8))
	if in <= 0 {
		goto s
	}
	Fn21452(m, b, e, 9266168, 0)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 2
	goto u
A:
	aD = 0
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if h6&8 == aD {
		aE = aD
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if dY != 0 {
		goto aW
	}
aX:
	h8 = *(*int32)(unsafe.Add(a, uint32(e)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+8))
	if h9 <= 0 {
		aE = aD
		goto l
	}
	Fn21452(m, b, e, 8883328, 0)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	aE = aD
	goto l
ah:
	if b != 0 {
		goto A
	}
	aE = 1
	goto l
ag:
	if b == 0 {
		goto t
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if fm&8 == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if cd != 0 {
		goto aY
	}
aZ:
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+8))
	if fp <= 0 {
		goto t
	}
	Fn21452(m, b, e, 8450314, 0)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(b)+260))
	fs = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[fs].(func(*base.Module, int32))(m, fr)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	ce = f + 76
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	fu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+4)))
	fw = m.G0
	d = fw - 96
	m.G0 = d
	if fv&1 != 0 {
		goto a0
	}
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+22)))
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+20)))
	fO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fO
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fN
	cm = fM & 4
	if cm != 0 {
		goto a1
	}
	cn = 9355702
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cn
	if cm != 0 {
		goto a3
	}
	co = 9355702
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = co
	aC = Fn21620(m, 8430571, d - -64)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if aC == 0 {
		goto a5
	}
	aS = 0
	fQ = Fn27955(m, aC)
	a = m.M
	cp = Fn21539(m, d+92, 9028947, 7, aS, aS, aC, fQ, aS, aS)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if cp != 0 {
		I = cp
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cr = 0
	fT = *(*int32)(unsafe.Add(a, uint32(cq)+60))
	cs = Fn21522(m, b, fS, cq+68, cr, fT, cr, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if cs != 0 {
		I = cs
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = 4
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+180))
	if fW != 0 {
		goto a6
	}
a7:
	cu = 488
a8:
	cv = *(*int32)(unsafe.Add(a, uint32(cu+b)))
	if cv != 0 {
		goto a9
	}
ba:
	cy = 0
bb:
	if cy == 0 {
		goto bc
	}
bd:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cA != 0 {
		goto be
	}
bf:
	aU = b + 780
	cC = 43
	cD = 0
	cE = *(*int32)(unsafe.Add(a, uint32(aU)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+62)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[74]))))
	cG = cF & cC
	cH = *(*int32)(unsafe.Add(a, uint32(cE+cG<<2)))
	if cH == cD {
		goto bg
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	bz = cG
	cI = cH
	cJ = cD
bh:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+f6))))
	if f8 == cC {
		bC = cI
		goto O
	}
	bA = 0
	bB = (bz + 1) & cF
	cK = *(*int32)(unsafe.Add(a, uint32(cE+bB<<2)))
	if cK == bA {
		bC = bA
		goto O
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(bB+f7))))
	cL = cJ + 1
	if uint32(cL&255) <= uint32(f9) {
		bz = bB
		cI = cK
		cJ = cL
		goto bh
	}
	bC = bA
O:
	aV = bC
bi:
	ga = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cM = 10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+180))
	if gb != 0 {
		goto bj
	}
bk:
	cN = 488
bl:
	cO = *(*int32)(unsafe.Add(a, uint32(cN+b)))
	if cO != 0 {
		goto bm
	}
bn:
	cR = 0
bo:
	if cR != 0 {
		goto B
	}
	if aV == 0 {
		goto B
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if gg == 0 {
		goto B
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cS = Fn21514(m, gh, 8469652, aV)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if cS != 0 {
		I = cS
		goto h
	}
B:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cT = 16
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+180))
	if gk != 0 {
		goto bp
	}
bq:
	cU = 488
br:
	cV = *(*int32)(unsafe.Add(a, uint32(cU+b)))
	if cV != 0 {
		goto bs
	}
bt:
	cY = 0
bu:
	if cY == 0 {
		goto bv
	}
bw:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+92))
	gt = Fn21563(m, b, fL, gs)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	I = gt
h:
	if I == 0 {
		goto P
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if c0 == 0 {
		goto P
	}
	Fn21540(m, c0)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
P:
	gw = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[gw].(func(*base.Module, int32))(m, aC)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(ce))) = c1
	if I != 0 {
		a3 = I
		goto Q
	}
	if b == 0 {
		goto i
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if gy&8 == 0 {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if c2 != 0 {
		goto bx
	}
by:
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gA
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 9063477
	Fn21450(m, b, 8565547, d+48)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
i:
	a3 = 0
Q:
	m.G0 = d + 96
	if a3 != 0 {
		bJ = a3
		goto C
	}
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if hC != 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(f)+76))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hG = base.I32_rem_s(hF, int32(10))
	hH = m.G0
	S = hH - 32
	m.G0 = S
	bH = *(*int32)(unsafe.Add(a, uint32(am)+56))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+60))
	dL = *(*int32)(unsafe.Add(a, uint32(am)+64))
	*(*int32)(unsafe.Add(a, uint32(S+20))) = hG
	if dL != 0 {
		goto bB
	}
	dM = 9355702
bC:
	*(*int32)(unsafe.Add(a, uint32(S+16))) = dM
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 68
	if dK != 0 {
		goto bD
	}
	dN = 9355702
bE:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dN
	if bH != 0 {
		goto bF
	}
	dO = 9355702
bG:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dO
	if bH != 0 {
		goto bH
	}
	dP = 9355702
bI:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dP
	dQ = Fn22104(m, i, 9350110, S)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if dQ != 0 {
		a7 = dQ
		goto R
	}
	a4 = 0
	hJ = m.G0
	an = hJ - 16
	m.G0 = an
	hK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if hK == a4 {
		a6 = a4
		goto S
	}
	dR = a4
	bI = a4
bJ:
	hL = *(*int32)(unsafe.Add(a, uint32(am)))
	a5 = *(*int32)(unsafe.Add(a, uint32(hL+bI)))
	hM = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(a5)))
	hO = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = hO
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = hN
	*(*int32)(unsafe.Add(a, uint32(an))) = hM
	dS = Fn22104(m, i, 9349578, an)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if dS != 0 {
		a6 = dS
		goto S
	}
	dT = dR + 1
	hR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if uint32(dT) < uint32(hR) {
		dR = dT
		bI = bI + 4
		goto bJ
	}
	a6 = 0
S:
	m.G0 = an + 16
	if a6 != 0 {
		a7 = a6
		goto R
	}
	hS = Fn22102(m, i, 9350794, 2)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	a7 = hS
R:
	m.G0 = S + 32
	if a7 != 0 {
		bJ = a7
		goto C
	}
	dU = Fn21836(m, b)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if dU != 0 {
		bJ = dU
		goto C
	}
	bK = 0
bK:
	dV = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if dV != 0 {
		goto bL
	}
bM:
	if bK != 0 {
		V = e
		q = b
		W = n
		X = bK
		Y = c
		Z = f
		O = g
		P = i
		goto g
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if hX == 1 {
		goto A
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if hY&8 == 0 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if dW != 0 {
		goto bN
	}
bO:
	h0 = *(*int32)(unsafe.Add(a, uint32(e)))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+8))
	if h1 <= 0 {
		goto D
	}
	Fn21452(m, b, e, 9259297, 0)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
D:
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dX
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h3 != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto A
aY:
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if fn <= 0 {
		goto t
	}
	goto aZ
b:
	if l == 0 {
		goto T
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if dI == 0 {
		goto T
	}
	Fn21540(m, dI)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
T:
	hr = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[hr].(func(*base.Module, int32))(m, aA)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[ht].(func(*base.Module, int32))(m, t)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[hv].(func(*base.Module, int32))(m, u)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(ce))) = hx
	if l != 0 {
		a3 = l
		goto Q
	}
	if b == 0 {
		goto i
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if hy&8 == 0 {
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if dJ != 0 {
		goto bR
	}
bS:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag + 23
	*(*int32)(unsafe.Add(a, uint32(d))) = 9063477
	Fn21450(m, b, 8430892, d)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto i
U:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gC
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c3
	s = Fn21620(m, 9212228, d+16)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if s == 0 {
		goto bT
	}
	gE = Fn27955(m, bv)
	a = m.M
	gF = Fn27955(m, aA)
	a = m.M
	gG = Fn27955(m, s)
	a = m.M
	c4 = Fn21539(m, d+92, 9028331, 3, bv, gE, aA, gF, s, gG)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if c4 != 0 {
		t = s
		l = c4
		u = y
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	c6 = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(c5)+60))
	c7 = Fn21522(m, b, gI, c5+68, c6, gJ, c6, 1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if c7 != 0 {
		t = s
		l = c7
		u = y
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c8 = 4
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+180))
	if gM != 0 {
		goto bU
	}
bV:
	c9 = 488
bW:
	da = *(*int32)(unsafe.Add(a, uint32(c9+b)))
	if da != 0 {
		goto bX
	}
bY:
	dd = 0
bZ:
	if dd == 0 {
		goto b0
	}
b1:
	df = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if df != 0 {
		goto b2
	}
b3:
	aZ = b + 780
	dh = 43
	di = 0
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+62)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[74]))))
	dl = dk & dh
	dm = *(*int32)(unsafe.Add(a, uint32(dj+dl<<2)))
	if dm == di {
		goto b4
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	bD = dl
	dn = dm
	do = di
b5:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(bD+gW))))
	if gY == dh {
		bG = dn
		goto V
	}
	bE = 0
	bF = (bD + 1) & dk
	dp = *(*int32)(unsafe.Add(a, uint32(dj+bF<<2)))
	if dp == bE {
		bG = bE
		goto V
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bF+gX))))
	dq = do + 1
	if uint32(dq&255) <= uint32(gZ) {
		bD = bF
		dn = dp
		do = dq
		goto b5
	}
	bG = bE
V:
	a0 = bG
b6:
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = 10
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+180))
	if g1 != 0 {
		goto b7
	}
b8:
	ds = 488
b9:
	dt = *(*int32)(unsafe.Add(a, uint32(ds+b)))
	if dt != 0 {
		goto ca
	}
cb:
	dw = 0
cc:
	if dw != 0 {
		goto E
	}
	if a0 == 0 {
		goto E
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if g6 == 0 {
		goto E
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dx = Fn21514(m, g7, 8469652, a0)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if dx != 0 {
		t = s
		l = dx
		u = y
		goto b
	}
E:
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = 16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+180))
	if ha != 0 {
		goto cd
	}
ce:
	dz = 488
cf:
	dA = *(*int32)(unsafe.Add(a, uint32(dz+b)))
	if dA != 0 {
		goto cg
	}
ch:
	dD = 0
ci:
	if dD == 0 {
		goto cj
	}
ck:
	hh = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dF = Fn21514(m, hh, 8654465, 8867725)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if dF != 0 {
		t = s
		l = dF
		u = y
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dG = Fn21514(m, hj, 8867725, 8629834)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if dG != 0 {
		t = s
		l = dG
		u = y
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dH = Fn21514(m, hl, 8704653, 9202332)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	if dH != 0 {
		t = s
		l = dH
		u = y
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d)+92))
	ho = Fn21563(m, b, fx, hn)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	t = s
	l = ho
	u = y
	goto b
a0:
	fx = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(cf)+180))
	fy = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+188)))
	cg = (fz - 2) & 255
	if uint32(cg) <= 6 {
		goto cl
	}
	bv = 8625147
cm:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+22)))
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fC
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fy
	ch = fB & 4
	if ch != 0 {
		goto cn
	}
	ci = 9355702
co:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ci
	if ch != 0 {
		goto cp
	}
	cj = 9355702
cq:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cj
	bw = 27
	aA = Fn21620(m, 8951938, d+32)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if aA == 0 {
		goto cr
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+22)))
	if fE&4 == 0 {
		goto cs
	}
	fF = Fn27955(m, bx)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, _consts[75]))
	aR = m.T0[fG].(func(*base.Module, int32) int32)(m, fF*3+1)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if aR == 0 {
		goto ct
	}
	aB = bx
	ah = aR
W:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if by != 58 {
		goto cu
	}
	fJ = 65
	*(*uint8)(unsafe.Add(a, uint32(ah)+2)) = uint8(fJ)
	fK = 13093
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(fK)
	aB = aB + 1
	ah = ah + 3
	goto W
cl:
	fA = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[76])))
	bv = fA
	goto cm
cn:
	ci = 9006167
	goto co
cp:
	cj = 9006304
	goto cq
cr:
	ck = 0
	t = ck
	l = bw
	u = ck
	goto b
cs:
	c3 = bx
	y = 0
	goto U
ct:
	t = 0
	l = bw
	u = 0
	goto b
cu:
	if by == 0 {
		fI = 0
		*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(fI)
		c3 = aR
		y = aR
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(by)
	cl = 1
	aB = aB + cl
	ah = ah + cl
	goto W
a1:
	cn = 9006304
	goto a2
a3:
	co = 9006167
	goto a4
a5:
	I = 27
	goto h
a6:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1029)))
	if fX&16 != 0 {
		cu = 712
		goto a8
	}
	goto a7
a9:
	aT = cv
cv:
	fY = *(*int32)(unsafe.Add(a, uint32(aT)))
	fZ = Fn21887(m, fY, 8439367, ct)
	a = m.M
	if fZ != 0 {
		goto cw
	}
cx:
	cx = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if cx != 0 {
		aT = cx
		goto cv
	}
	goto ba
cw:
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw+ct))))
	if f0&254 == 58 {
		cy = cw
		goto bb
	}
	goto cx
bc:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cz = Fn21514(m, f1, 8439367, aC)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if cz != 0 {
		I = cz
		goto h
	}
	goto bd
be:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cB = Fn21516(m, f3, cA)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if cB != 0 {
		I = cB
		goto h
	}
	goto bf
bg:
	aV = 0
	goto bi
bj:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1029)))
	if gc&16 != 0 {
		cN = 712
		goto bl
	}
	goto bk
bm:
	aW = cO
cy:
	gd = *(*int32)(unsafe.Add(a, uint32(aW)))
	ge = Fn21887(m, gd, 8469652, cM)
	a = m.M
	if ge != 0 {
		goto cz
	}
cA:
	cQ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cQ != 0 {
		aW = cQ
		goto cy
	}
	goto bn
cz:
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(cP+cM))))
	if gf&254 == 58 {
		cR = cP
		goto bo
	}
	goto cA
bp:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1029)))
	if gl&16 != 0 {
		cU = 712
		goto br
	}
	goto bq
bs:
	aX = cV
cB:
	gm = *(*int32)(unsafe.Add(a, uint32(aX)))
	gn = Fn21887(m, gm, 8654459, cT)
	a = m.M
	if gn != 0 {
		goto cC
	}
cD:
	cX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if cX != 0 {
		aX = cX
		goto cB
	}
	goto bt
cC:
	cW = *(*int32)(unsafe.Add(a, uint32(aX)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cW+cT))))
	if gp&254 == 58 {
		cY = cW
		goto bu
	}
	goto cD
bv:
	gq = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cZ = Fn21514(m, gq, 8654459, 8778348)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if cZ != 0 {
		I = cZ
		goto h
	}
	goto bw
bx:
	gz = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if gz <= 0 {
		goto i
	}
	goto by
bT:
	t = 0
	l = bw
	u = y
	goto b
bU:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1029)))
	if gN&16 != 0 {
		c9 = 712
		goto bW
	}
	goto bV
bX:
	aY = da
cE:
	gO = *(*int32)(unsafe.Add(a, uint32(aY)))
	gP = Fn21887(m, gO, 8439367, c8)
	a = m.M
	if gP != 0 {
		goto cF
	}
cG:
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if dc != 0 {
		aY = dc
		goto cE
	}
	goto bY
cF:
	db = *(*int32)(unsafe.Add(a, uint32(aY)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(db+c8))))
	if gQ&254 == 58 {
		dd = db
		goto bZ
	}
	goto cG
b0:
	gR = *(*int32)(unsafe.Add(a, uint32(d)+92))
	de = Fn21514(m, gR, 8439367, aA)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if de != 0 {
		t = s
		l = de
		u = y
		goto b
	}
	goto b1
b2:
	gT = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dg = Fn21516(m, gT, df)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if dg != 0 {
		t = s
		l = dg
		u = y
		goto b
	}
	goto b3
b4:
	a0 = 0
	goto b6
b7:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1029)))
	if g2&16 != 0 {
		ds = 712
		goto b9
	}
	goto b8
ca:
	a1 = dt
cH:
	g3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	g4 = Fn21887(m, g3, 8469652, dr)
	a = m.M
	if g4 != 0 {
		goto cI
	}
cJ:
	dv = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if dv != 0 {
		a1 = dv
		goto cH
	}
	goto cb
cI:
	du = *(*int32)(unsafe.Add(a, uint32(a1)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(du+dr))))
	if g5&254 == 58 {
		dw = du
		goto cc
	}
	goto cJ
cd:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1029)))
	if hb&16 != 0 {
		dz = 712
		goto cf
	}
	goto ce
cg:
	a2 = dA
cK:
	hc = *(*int32)(unsafe.Add(a, uint32(a2)))
	hd = Fn21887(m, hc, 8654459, dy)
	a = m.M
	if hd != 0 {
		goto cL
	}
cM:
	dC = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if dC != 0 {
		a2 = dC
		goto cK
	}
	goto ch
cL:
	dB = *(*int32)(unsafe.Add(a, uint32(a2)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dB+dy))))
	if he&254 == 58 {
		dD = dB
		goto ci
	}
	goto cM
cj:
	hf = *(*int32)(unsafe.Add(a, uint32(d)+92))
	dE = Fn21514(m, hf, 8654459, 8778348)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if dE != 0 {
		t = s
		l = dE
		u = y
		goto b
	}
	goto ck
bR:
	hz = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if hz <= 0 {
		goto i
	}
	goto bS
C:
	Fn21447(m, b, 8390070, 0)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	bK = bJ
	goto bK
bz:
	hD = *(*int32)(unsafe.Add(a, uint32(i)))
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(hE)
	goto bA
bB:
	dM = dL
	goto bC
bD:
	dN = dK
	goto bE
bF:
	dO = 9214126
	goto bG
bH:
	dP = bH
	goto bI
bL:
	Fn21540(m, dV)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto bM
bN:
	hZ = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if hZ <= 0 {
		goto D
	}
	goto bO
bP:
	h4 = *(*int32)(unsafe.Add(a, uint32(g)))
	h5 = 0
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(h5)
	goto bQ
aW:
	h7 = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if h7 <= 0 {
		aE = aD
		goto l
	}
	goto aX
aU:
	il = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if il <= 0 {
		goto s
	}
	goto aV
aO:
	iq = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if iq <= 0 {
		goto q
	}
	goto aP
F:
	Fn21447(m, b, 8902726, 0)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	z = e
	o = b
	J = n
	A = 56
	K = c
	aG = 1
	B = f
	L = g
	N = i
	aH = w
	aI = x
	aJ = G
	aK = H
	goto j
r:
	bS = 1
	er = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if uint32(er-200) < 100 {
		ai = e
		D = b
		at = n
		aj = c
		bT = bS
		au = f
		av = g
		aw = i
		ax = w
		bb = x
		bc = G
		bd = H
		goto z
	}
	if er == 101 {
		goto cN
	}
cO:
	jb = Fn21520(m, b)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	z = e
	o = b
	J = n
	A = jb
	K = c
	aG = bS
	B = f
	L = g
	N = i
	aH = w
	aI = x
	aJ = G
	aK = H
	goto j
aS:
	iy = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if iy == 0 {
		goto cP
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if iI != 2 {
		goto cQ
	}
	if bP&1 != 0 {
		goto cR
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	if b6 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = b6 - 1
	if 2 <= b6 {
		goto c
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	goto r
aR:
	if bO != 81 {
		d5 = bO
		goto aT
	}
	aF = 0
	goto k
c:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if i8 != 0 {
		goto aQ
	}
	goto r
cQ:
	if bP&4 != 0 {
		goto cS
	}
	eo = bP
cT:
	if eo&8 != 0 {
		goto cU
	}
cV:
	iZ = Fn22102(m, g, f+75, 1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if iZ != 0 {
		goto M
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+75)))
	if i1 != 10 {
		goto c
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(g)))
	i3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i3 == 0 {
		goto cW
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	switch i4 - 10 {
	case 0, 3:
		goto cX
	default:
	}
cW:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	i6 = i5 | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(i6)
	goto c
cP:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if d6&4 != 0 {
		goto cY
	}
	d9 = d6
cZ:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if iB == 0 {
		goto F
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+1696))
	if iC == 0 {
		goto F
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if iD == 0 {
		goto F
	}
	iE = d9 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(iE)
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if iF&8 == 0 {
		goto X
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if ea != 0 {
		goto c0
	}
c1:
	Fn21450(m, b, 8915361, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	goto r
cY:
	d7 = Fn21441(m, e, b, c)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if d7 != 0 {
		aF = d7
		goto k
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	d8 = iA & -5
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(d8)
	d9 = d8
	goto cZ
c0:
	iG = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if iG <= 0 {
		goto X
	}
	goto c1
cR:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = eb
	ec = Fn21549(m, b, x, eb, f+75, 1, f+68)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if ec != 0 {
		aF = ec
		goto k
	}
	iK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iK != 8 {
		goto c
	}
	if b == 0 {
		goto G
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1032)))
	if iL&8 == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if ed != 0 {
		goto c2
	}
c3:
	Fn21450(m, b, 9108801, 0)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	goto c
c2:
	iM = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if iM <= 0 {
		goto G
	}
	goto c3
cS:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+75)))
	if base.B2i32(ee != 32)&base.B2i32(ee != 9) == 0 {
		goto c4
	}
	el = Fn21441(m, e, b, c)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if el != 0 {
		aF = el
		goto k
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	em = iU
c5:
	en = em & 251
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(en)
	eo = en
	goto cT
c4:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a8 == 0 {
		goto H
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(a8+bQ-1))))
	if ef == 10 {
		goto c6
	}
	eg = a8
	eh = ef
c7:
	ei = eg - base.B2i32(eh&255 == 13)
	if ei == 0 {
		goto H
	}
	a9 = ei
c8:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(a9+(bQ-1)))))
	if base.B2i32(ej != 32)&base.B2i32(ej != 9) != 0 {
		ba = a9
		goto c9
	}
	ek = a9 - 1
	if ek != 0 {
		a9 = ek
		goto c8
	}
H:
	ba = 0
c9:
	iP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(ba) <= uint32(iP) {
		goto da
	}
db:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	em = iS | 8
	goto c5
c6:
	bR = a8 - 1
	if bR == 0 {
		goto H
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bR+bQ-1))))
	eg = bR
	eh = iO
	goto c7
da:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ba
	iQ = *(*int32)(unsafe.Add(a, uint32(g)))
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(iQ+ba))) = uint8(iR)
	goto db
cU:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f)+75)))
	if ep == 9 {
		goto c
	}
	if ep == 32 {
		goto c
	}
	iV = Fn22102(m, g, 9298503, 1)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if iV != 0 {
		goto M
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	iY = iX & 247
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(iY)
	goto cV
cX:
	eq = Fn21441(m, e, b, c)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if eq != 0 {
		aF = eq
		goto k
	}
	goto c
cN:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9)+4)))
	if ja&1 != 0 {
		ai = e
		D = b
		at = n
		aj = c
		bT = bS
		au = f
		av = g
		aw = i
		ax = w
		bb = x
		bc = G
		bd = H
		goto z
	}
	goto cO
L:
	if A != 0 {
		V = z
		q = o
		W = J
		X = A
		Y = K
		Z = B
		O = L
		P = N
		goto g
	}
	ai = z
	D = o
	at = J
	aj = K
	bT = aG
	au = B
	av = L
	aw = N
	ax = aH
	bb = aI
	bc = aJ
	bd = aK
	goto z
aL:
	jh = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if jh <= 0 {
		V = z
		q = o
		W = J
		X = A
		Y = K
		Z = B
		O = L
		P = N
		goto g
	}
	goto aM
aJ:
	jo = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if jo <= 0 {
		goto p
	}
	goto aK
az:
	jt = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if jt <= 0 {
		goto o
	}
	goto aA
dc:
	jL = *(*int32)(unsafe.Add(a, uint32(v)+120))
	if jL == 0 {
		bh = E
		aO = k
		bi = T
		bj = v
		bk = U
		bW = ao
		bX = ap
		bl = aL
		bY = be
		bZ = aM
		b0 = aN
		goto K
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1032)))
	if jM&8 == 0 {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(k)+2024))
	if ew != 0 {
		goto dd
	}
de:
	jO = *(*int32)(unsafe.Add(a, uint32(E)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+8))
	if jP <= 0 {
		goto I
	}
	Fn21452(m, k, E, 9259273, 0)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
I:
	jR = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if jR != 0 {
		goto df
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if jU != 0 {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 0
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(v)+112)) = eK
	*(*int32)(unsafe.Add(a, uint32(v)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = eK
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+124)))
	jY = jX & 241
	*(*uint8)(unsafe.Add(a, uint32(v)+124)) = uint8(jY)
	bh = E
	aO = k
	bi = T
	bj = v
	bk = U
	bW = ao
	bX = ap
	bl = aL
	bY = be
	bZ = aM
	b0 = aN
	goto K
aB:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+440)))
	if jB&4 == 0 {
		goto dc
	}
	goto aC
aD:
	jD = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if jD <= 0 {
		ev = bg
		goto aI
	}
	goto aE
aF:
	Fn21452(m, k, E, 8684930, 0)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1032)))
	if jH&8 == 0 {
		ab = T
		ac = bf
		ad = U
		goto f
	}
	jI = *(*int32)(unsafe.Add(a, uint32(k)+2024))
	bV = jI
	goto aG
dd:
	jN = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if jN <= 0 {
		goto I
	}
	goto de
df:
	jS = *(*int32)(unsafe.Add(a, uint32(ao)))
	jT = 0
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(jT)
	goto dg
dh:
	jV = *(*int32)(unsafe.Add(a, uint32(ap)))
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(jV))) = uint8(jW)
	goto di
w:
	Fn21442(m, F, bm, 4, j)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	kd = *(*int32)(unsafe.Add(a, uint32(j)+1029))
	ez = kd & 134217728
	ke = *(*int32)(unsafe.Add(a, uint32(F)+8))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+4)))
	if kf&1 != 0 {
		goto dj
	}
	if ez == 0 {
		Q = F
		h = j
		aa = ak
		R = p
		al = ay
		goto e
	}
	eC = 8956947
	eD = *(*int32)(unsafe.Add(a, uint32(j)+2024))
	if eD == 0 {
		bn = eC
		goto J
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if kh <= 0 {
		Q = F
		h = j
		aa = ak
		R = p
		al = ay
		goto e
	}
	bn = eC
J:
	ki = *(*int32)(unsafe.Add(a, uint32(j)+2248))
	*(*int32)(unsafe.Add(a, uint32(p))) = ki
	Fn21450(m, j, bn, p)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	Q = F
	h = j
	aa = ak
	R = p
	al = ay
	goto e
aj:
	if ex == 101 {
		goto w
	}
	if uint32(ey) < 100 {
		goto w
	}
	j2 = *(*int32)(unsafe.Add(a, _consts[71]))
	m.T0[j2].(func(*base.Module, int32))(m, 0)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+260)) = 0
	Fn21442(m, F, bm, 5, j)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j)+192))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j5
	Fn21447(m, j, 8956908, p+16)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	ab = ak
	ac = 7
	ad = p
	goto f
dj:
	if ez == 0 {
		Q = F
		h = j
		aa = ak
		R = p
		al = ay
		goto e
	}
	eA = 8956987
	eB = *(*int32)(unsafe.Add(a, uint32(j)+2024))
	if eB == 0 {
		bn = eA
		goto J
	}
	kg = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if 0 < kg {
		bn = eA
		goto J
	}
	Q = F
	h = j
	aa = ak
	R = p
	al = ay
	goto e
at:
	km = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if km <= 0 {
		goto n
	}
	goto au
av:
	kr = *(*int32)(unsafe.Add(a, uint32(O)))
	ks = 0
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(ks)
	goto aw
ax:
	ku = *(*int32)(unsafe.Add(a, uint32(P)))
	kv = 0
	*(*uint8)(unsafe.Add(a, uint32(ku))) = uint8(kv)
	goto ay
ak:
	kC = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(kC)
	ae = b5
	af = R
	goto d
}
func Fn22994(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = Fn22995(m, l0, -1, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn22995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, dK, k, ae, bs, dL, h, f, dM, bt, bu, bv, dN, dO, dP, bw int32
	var dQ, af, dR, dS, dT, dU, dV, bx, dW, Q, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, by, d8, d9, ea, j, bz, eb, bA, bB, bC, bD int32
	var aF, ec, bE, aG, bF, aH, ed, R, ee, ef, eg, aI, bG, bH, bI, bJ int32
	var bK, bL, aJ, eh, ei, ej, bM, ek, aK, aL, aM, bN, bO, el, aN, bP int32
	var bQ, ag, bR, em, S, en, l, bS, C, ah, eo, ep, eq, er, es, H int32
	var ai, bT, aO, et, eu, ev, ew, aj, ex, T, bU, t, bV, ak, aP, bW int32
	var bX, al, bY, ey, ez, eA, eB, eC, eD, eE, eF, bZ, eG, c, eH, D int32
	var d, eI, aQ, aR, i, eJ, aS, eK, eL, eM, eN, b0, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, b1, e0, b, e1, e2, e3, am, e4 int32
	var e5, e6, e7, e8, e9, A, fa, b2, b3, b4, b5, aT, fb, b6, aU, b7 int32
	var B, fc, fd, fe, aV, b8, ff, b9, fg, fh, U, fi, fj, fk, fl, fm int32
	var an, ca, fn, fo, fp, fq, fr, fs, aW, ft, fu, fv, fw, aX, cb, cc int32
	var cd, fx, fy, ce, fz, fA, aY, aZ, fB, cf, cg, g, fC, ch, fD, fE int32
	var fF, fG, fH, V, ci, fI, fJ, fK, fL, fM, W, fN, cj, fO, fP, ao int32
	var fQ, ck, fR, fS, ap, fT, fU, a0, fV, fW, a1, fX, cl, cm, cn, co int32
	var a2, fY, cp, a3, aq, fZ, ar, u, f0, f1, f2, f3, f4, f5, cq, cr int32
	var f6, f7, cs, ct, a4, f8, f9, cu, cv, a5, ga, gb, cw, X, gc, gd int32
	var cx, a6, cy, a7, I, a8, Y, cz, a9, cA, cB, as, at, cC, cD, ge int32
	var gf, cE, ba, gg, cF, bb, cG, bc, J, bd, Z, cH, be, cI, cJ, au int32
	var av, cK, cL, gh, aa, gi, ab, gj, gk, gl, gm, gn, gp, gq, K, gr int32
	var gs, v, gt, bf, gu, aw, cM, cN, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, L, gL, gM, cO, cP, gN, gO, q int32
	var gP, gQ, gR, gS, cQ, gT, gU, gV, cR, cS, bg, gW, gX, gY, gZ, g0 int32
	var g1, g2, cT, g3, g4, g5, g6, g7, g8, r, g9, ha, hb, cU, hc, hd int32
	var he, cV, cW, bh, hf, hg, hh, hi, hj, hk, hl, cX, n, E, hm, ax int32
	var hn, ho, hp, hq, hr, N, ay, cY, hs, cZ, ht, hu, bi, c0, hv, c1 int32
	var hw, hx, ac, hy, hz, hA, hB, hC, az, c2, hD, hE, hF, hG, hH, hI int32
	var bj, hJ, hK, hL, hM, c3, c4, c5, hN, hO, bk, hP, O, c6, hQ, c7 int32
	var hR, hS, c8, hT, c9, da, hU, hV, db, o, F, hW, aA, hX, hY, hZ int32
	var h0, h1, P, aB, dc, bl, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, dd, de, ig, ih, ii, df, dg, w, ij, ik, il, im, dh int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, di, dj, bm, dk, ix, iy int32
	var iz, iA, x, iB, iC, iD, iE, dl, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, dm, dn, bn, do, iP, iQ, iR, iS, dp, iT, aC, iU, iV, y int32
	var iW, iX, iY, iZ, i0, i1, bo, i2, i3, dq, i4, dr, i5, i6, i7, ds int32
	var i8, i9, ja, jb, dt, jc, jd, je, jf, du, jg, bp, dv, jh, z, ji int32
	var p, e, jj, jk, jl, dw, dx, aD, jm, dy, jn, dz, jo, jp, jq, jr int32
	var dA, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, bq, jJ, jK, jL, jM, jN, s, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, br, j4, j5, dB, j6, dC, j7 int32
	var j8, j9, dD, ka, kb, kc, kd, dE, ke, kf, kg, kh, G int32
	var dF, aE, dG, dH, dI, ki, dJ int64
	var kj, kk float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dN, dU, d0, eu, eM, eQ, eU, eY, fg, fq, f3, gx, gz, gB, gG, gI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hw, hG, h4, h6, ia, ic, ig, iU, iW, jq, ju, jy, jC, jQ, jT, jV
	ad = 0
	dK = m.G0
	k = dK - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	if l1 == -1 {
		goto D
	}
	ae = l1 - 4
	if ae&128 == 0 {
		goto D
	}
	bs = Fn25405(m, 284)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if bs == 0 {
		goto ao
	}
	h = k + 12
	f = Fn22984(m, bs)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+228)) = ae
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = bt
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+164)) = uint16(bu)
	bv = 24307284
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = bv
	*(*uint16)(unsafe.Add(a, uint32(f)+100)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = bt
	*(*int32)(unsafe.Add(a, uint32(f))) = 23933744
	dN = Fn25528(m, f+232, l2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(f)+276)) = dF
	*(*int64)(unsafe.Add(a, uint32(f)+268)) = dF
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if dP <= 0 {
		goto ap
	}
f:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eC <= 0 {
		G = f
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	m.T0[eE].(func(*base.Module, int32))(m, f)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
D:
	bZ = Fn25405(m, 360)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if bZ != 0 {
		goto aq
	}
	du = 0
	jg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jg <= du {
		G = du
		goto c
	}
ar:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bp
	dv = Fn25405(m, 360)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if dv == 0 {
		G = bp
		goto c
	}
	z = k + 12
	ji = m.G0
	p = ji - 16
	m.G0 = p
	e = Fn22984(m, dv)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 23937040
	jk = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+96)) = uint16(jk)
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 23937200
	ki = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = ki
	Fn26687(m, e+92, p)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	dw = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+224)) = uint16(dw)
	dx = 24307284
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = dx
	*(*uint16)(unsafe.Add(a, uint32(e)+160)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = dx
	aD = Fn25528(m, e+284, l2)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(e)+356)) = dy
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+344)) = dJ
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = dJ
	jn = *(*int32)(unsafe.Add(a, uint32(z)))
	if dy < jn {
		goto g
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dz
	jo = *(*int32)(unsafe.Add(a, uint32(e)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+108))
	jq = m.T0[jp].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, dz, 1, p+8)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	dA = 1
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+108))
	ju = m.T0[jt].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, dA, dA, p+8)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+108))
	jy = m.T0[jx].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 2, 1, p+8)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(e)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+108))
	jC = m.T0[jB].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 3, 1, p+8)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(z)))
	if jE <= 0 {
		goto as
	}
at:
	bq = Fn24581(m, aD, z)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = bq
	jK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < jK {
		goto au
	}
av:
	Fn26629(m, e+156)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	Fn26629(m, e+220)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	Fn24619(m, e, aD, z)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 0 < j3 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if br == 0 {
		goto g
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(br)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+208))
	dB = m.T0[j5].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+352)) = uint8(dB)
	if dB != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(e)+328)) = 4503599627370496
	dE = -1
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+340)) = dE
g:
	m.G0 = p + 16
	ke = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ke <= 0 {
		goto ay
	}
	kf = *(*int32)(unsafe.Add(a, uint32(e)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	m.T0[kg].(func(*base.Module, int32))(m, e)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	G = bp
c:
	m.G0 = k + 16
	return G
a:
	return 0
ao:
	G = 0
	goto c
ap:
	if uint32(ae-132) <= 4294967291 {
		goto az
	}
	if uint32(l0-4) <= 4294967290 {
		goto aA
	}
	bw = Fn22997(m, ae&3, l2)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bw == 0 {
		goto aB
	}
	af = Fn12103(m, bw, 23891244, 23937848, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = af
	if af != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(h))) = 16
	goto f
az:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto f
aC:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+120))
	dU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, af, f+96)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if l0 == -1 {
		goto m
	}
	bx = Fn22994(m, l0, l2)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bx == 0 {
		goto m
	}
	Q = Fn12103(m, bx, 23891244, 23937848, 0)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if Q == 0 {
		goto m
	}
	dY = *(*int32)(unsafe.Add(a, uint32(Q)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+120))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, Q, f+160)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	m.T0[d3].(func(*base.Module, int32))(m, Q)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < d5 {
		goto n
	}
	d6 = Fn24702(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	by = Fn22807(m, d6, l2, h)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = by
	if by != 0 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < d9 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
n:
	ea = m.G0
	j = ea - 80
	m.G0 = j
	bz = f + 232
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	switch eb {
	case 0:
		aG = 9355702
		goto o
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 0
	goto aD
E:
	aH = Fn26784(m, 0, bF, h)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	R = Fn26786(m, aH, 8523588, 0, h)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ef {
		goto p
	}
	if R == 0 {
		goto aG
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)+108))
	aI = eg
aH:
	if aI < 9 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 0
	if 13 <= uint32(aI) {
		goto aI
	}
	bL = 8
aJ:
	aJ = Fn26782(m, R, bL, j+76, h)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < ei {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if ej < 3 {
		goto q
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	ek = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	aK = bM - ek
	if bM == 0 {
		ag = aK
		goto h
	}
	if aK != 0 {
		ag = aK
		goto h
	}
	aL = aJ + 2
	aM = 23933892
	bN = 2
aK:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	aN = bO - el
	if bO == 0 {
		ag = aN
		goto h
	}
	if aN != 0 {
		ag = aN
		goto h
	}
	bP = 2
	bQ = bN - 1
	if bQ != 0 {
		aL = aL + bP
		aM = aM + bP
		bN = bQ
		goto aK
	}
	bR = 0
aL:
	if bR != 0 {
		goto q
	}
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+276)) = uint8(em)
q:
	S = Fn25405(m, 68)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if S == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aJ
	l = j + 12
	bS = 8
	C = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(l))) = 24307284
	ah = *(*int32)(unsafe.Add(a, uint32(j+bS)))
	if ah == 0 {
		goto aN
	}
	if C < -1 {
		goto r
	}
	if 0&base.B2i32(C == -1) != 0 {
		goto r
	}
	if C == -1 {
		goto aO
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(ah+C<<1))))
	if ep != 0 {
		goto r
	}
	H = C
	ai = 8
F:
	if H <= 1023 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	bT = ai | -32
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ah
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = H + 1
G:
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+8)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 24307284
	Fn25954(m, S, l, aO, aO, h)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = S
	eu = Fn26647(m, l)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ew
p:
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = 6
	aj = Fn25405(m, 72)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23933948
	T = *(*int32)(unsafe.Add(a, uint32(f)+268))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	if T <= 0 {
		goto H
	}
	bU = T & 3
	if 4 <= uint32(T) {
		goto aR
	}
	bW = ad
aS:
	bX = bU
	al = aj + bW*12
aT:
	*(*int64)(unsafe.Add(a, uint32(al))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(al+8))) = 0
	bY = bX - 1
	if bY != 0 {
		bX = bY
		al = al + 12
		goto aT
	}
H:
	Fn26790(m, aH, 8776947, j+12, h)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn26767(m, aH)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < eA {
		goto aU
	}
aV:
	if R != 0 {
		goto aW
	}
aX:
	m.G0 = j + 80
	goto f
o:
	bF = aG
	goto E
aE:
	aG = f + 251
	goto o
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if bB != 0 {
		aG = bB
		goto o
	}
	bC = 9355702
	bD = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bD != 0 {
		goto aY
	}
	aF = bC
aZ:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if ec == 64 {
		goto a0
	}
	bE = aF
a1:
	bF = bE
	goto E
aY:
	aF = bD
	goto aZ
a0:
	bE = bC
	goto a1
aG:
	aI = 0
	goto aH
aI:
	bG = 8
	bH = *(*int32)(unsafe.Add(a, uint32(f)+228))
	bI = bH & -129
	if 132 <= bI {
		goto a2
	}
	bJ = bI + 9
a3:
	if bH < 0 {
		goto a4
	}
	bK = bJ
a5:
	bL = bK
	goto aJ
a2:
	bJ = bG
	goto a3
a4:
	bK = bG
	goto a5
h:
	bR = ag
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = 0
	goto p
aN:
	eo = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eo)
	goto G
aO:
	if C != -1 {
		H = C
		ai = 8
		goto F
	}
	er = Fn26892(m, ah)
	a = m.M
	es = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	H = er
	ai = es
	goto F
r:
	eq = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eq)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto G
aP:
	bT = ai&31 | H<<5
	goto aQ
aR:
	t = aj
	bV = ad
a6:
	aE = -4294967296
	*(*int64)(unsafe.Add(a, uint32(t))) = aE
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(t+8))) = ak
	*(*int32)(unsafe.Add(a, uint32(t+20))) = ak
	*(*int32)(unsafe.Add(a, uint32(t+32))) = ak
	*(*int64)(unsafe.Add(a, uint32(t+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(t+44))) = ak
	*(*int64)(unsafe.Add(a, uint32(t+24))) = aE
	*(*int64)(unsafe.Add(a, uint32(t+36))) = aE
	aP = bV + 4
	if T&2147483644 != aP {
		t = t + 48
		bV = aP
		goto a6
	}
	if bU == 0 {
		goto H
	}
	bW = aP
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+268)) = 0
	goto aV
aW:
	Fn26767(m, R)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aX
aq:
	c = k + 12
	eH = m.G0
	D = eH - 16
	m.G0 = D
	d = Fn22984(m, bZ)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+224)) = uint16(aQ)
	aR = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aR
	*(*uint16)(unsafe.Add(a, uint32(d)+160)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aR
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(d))) = 23937040
	i = Fn25528(m, d+284, l2)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = aS
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+344)) = dG
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = dG
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aS
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+108))
	eM = m.T0[eL].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, aS, 1, D+12)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	b0 = 1
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+108))
	eQ = m.T0[eP].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b0, b0, D+12)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+108))
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 2, 1, D+12)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+108))
	eY = m.T0[eX].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 3, 1, D+12)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	b1 = 0
	e0 = m.G0
	b = e0 - 480
	m.G0 = b
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 < e1 {
		goto i
	}
	e2 = Fn24703(m, i)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	am = Fn22807(m, e2, i, c)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = am
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < e5 {
		goto i
	}
	if am != 0 {
		goto a7
	}
	A = ad
a8:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch fa {
	case 0:
		aU = 9355702
		goto s
	case 1:
		goto a9
	case 2:
		goto ba
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 480
	i1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < i1 {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bo == 0 {
		goto I
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+208))
	dq = m.T0[i3].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(dq)
	if dq != 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = 4503599627370496
	dt = -1
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = dt
I:
	m.G0 = D + 16
	jc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jc <= 0 {
		G = d
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(d)))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	m.T0[je].(func(*base.Module, int32))(m, d)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	goto ar
a7:
	e6 = *(*int32)(unsafe.Add(a, uint32(am)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+92))
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	A = e8
	goto a8
J:
	B = Fn26784(m, 0, b7, c)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < fd {
		goto t
	}
	if A == 0 {
		goto K
	}
	fe = Fn27948(m, A, 8688208)
	a = m.M
	if fe == 0 {
		goto K
	}
	aV = b + 472
	b8 = 9212468
	*(*int32)(unsafe.Add(a, uint32(aV))) = b8
	ff = Fn27955(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ff
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 141
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(b9)
	dH = *(*int64)(unsafe.Add(a, uint32(aV)))
	fg = Fn25397(m, b+132, base.I32_wrap_i64(dH), base.I32_wrap_i64(int64(uint64(dH)>>32)), c)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	U = b + 464
	*(*int32)(unsafe.Add(a, uint32(U))) = A
	if A == 0 {
		goto bd
	}
	fi = Fn27955(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = fi
be:
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fl = Fn25397(m, b+132, fj, fk, c)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	an = b + 456
	ca = 8523606
	*(*int32)(unsafe.Add(a, uint32(an))) = ca
	fn = Fn27955(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(an)))
	fp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fq = Fn25397(m, fl, fo, fp, c)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aW = Fn26786(m, B, fs, 0, c)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if fu != 0 {
		goto bf
	}
bg:
	aX = 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb != 2 {
		goto bh
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	cd = Fn26786(m, B, 8523588, cc, c)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if aW == 0 {
		aY = aX
		aZ = cd
		goto L
	}
	Fn26767(m, aW)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	aY = aX
	aZ = cd
L:
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = aY
	cg = fB
	g = aZ
bi:
	if 0 < cg {
		goto d
	}
	if g == 0 {
		goto bj
	}
	fC = *(*int32)(unsafe.Add(a, uint32(g)+108))
	ch = fC
bk:
	if ch <= 8 {
		goto bl
	}
	if c == 0 {
		goto bm
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD <= 0 {
		goto bn
	}
bo:
	V = 0
j:
	ci = 0
	if c == ci {
		goto bp
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if fI <= 0 {
		goto bq
	}
br:
	W = 0
k:
	Fn23204(m, d, V, W)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cj = Fn24581(m, i, c)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = cj
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < fP {
		goto d
	}
	if cj == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 0
	ao = d + 156
	Fn26629(m, ao)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	ck = d + 220
	Fn26629(m, ck)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(fS)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24307284
	if 3 < uint32(l0) {
		goto l
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ap
	fT = Fn25546(m, i, 8745445, ap, ap, b+452)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if fT <= 0 {
		goto bt
	}
bu:
	a1 = 1
bv:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch fX {
	case 0:
		a3 = 9355702
		goto u
	case 1:
		goto bw
	case 2:
		goto bx
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b7 = aU
	goto J
a9:
	aU = i + 19
	goto s
ba:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b3 != 0 {
		aU = b3
		goto s
	}
	b4 = 9355702
	b5 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b5 != 0 {
		goto by
	}
	aT = b4
bz:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if fb == 64 {
		goto bA
	}
	b6 = aT
bB:
	b7 = b6
	goto J
by:
	aT = b5
	goto bz
bA:
	b6 = b4
	goto bB
t:
	if B == 0 {
		goto i
	}
	Fn26767(m, B)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto i
K:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	fz = Fn26786(m, B, 8523588, ce, c)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aY = b1
	aZ = fz
	goto L
bd:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	goto be
bf:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn25407(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto bg
bh:
	cf = aX
	cg = cb
	g = aW
	goto bi
d:
	if g == 0 {
		goto t
	}
	Fn26767(m, g)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto t
bj:
	ch = 0
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto d
bm:
	V = 0
	goto j
bn:
	if g == 0 {
		goto bC
	}
	switch int32(1) {
	case 0:
		goto bD
	case 1:
		goto bE
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto bo
bC:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	V = 0
	goto j
bE:
	fG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	V = fH
	goto j
bD:
	fE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	V = fF
	goto j
bp:
	W = 0
	goto k
bq:
	if g == 0 {
		goto bF
	}
	switch ci {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto br
bF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	W = 0
	goto k
bH:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	W = fM
	goto k
bG:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	W = fK
	goto k
bs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	goto d
l:
	gK = base.B2i32(l0 == -1)
	if l0 == -1 {
		goto M
	}
	if l1 == -1 {
		goto M
	}
	L = Fn26640(m, b+308, b+384)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(L)+4)))
	if cO < 0 {
		goto bI
	}
	cP = cO >> 5
bJ:
	if cP != 0 {
		goto bK
	}
	q = Fn26779(m, g, l0, 0, c)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < gQ {
		aC = q
		goto v
	}
	if q == 0 {
		goto bL
	}
	gR = *(*int32)(unsafe.Add(a, uint32(q)+88))
	gS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(gR)>>28))+uint32(_consts[78]))))
	cQ = gS
bM:
	switch cQ {
	case 0:
		goto bN
	default:
		aC = q
	case 8:
		goto bO
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	iU = Fn26647(m, L)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	y = aC
b:
	iW = Fn26647(m, b+384)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	Fn26767(m, y)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto d
bt:
	a0 = 0
	fV = Fn25546(m, i, 8514399, a0, a0, b+380)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV <= 0 {
		a1 = a0
		goto bv
	}
	goto bu
N:
	if aq == 0 {
		goto l
	}
	fZ = Fn27948(m, aq, 8882867)
	a = m.M
	if fZ == 0 {
		goto l
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ar
	u = Fn25527(m, b+232, aq, ar, ar, ar)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = Fn25485(m, d+40, d+4, 1, b+376)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = Fn25528(m, b+68, f1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if a1 == 0 {
		goto bP
	}
bQ:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch gb {
	case 0:
		cw = 9355702
		goto O
	case 1:
		goto bR
	case 2:
		goto bS
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aq = a3
	goto N
bw:
	a3 = i + 19
	goto u
bx:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if cm != 0 {
		a3 = cm
		goto u
	}
	cn = 9355702
	co = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if co != 0 {
		goto bT
	}
	a2 = cn
bU:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if fY == 64 {
		goto bV
	}
	cp = a2
bW:
	aq = cp
	goto N
bT:
	a2 = co
	goto bU
bV:
	cp = cn
	goto bW
e:
	gG = Fn25523(m, b+68)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = Fn25523(m, u)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto l
bP:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if 0 < f5 {
		goto e
	}
	cq = b + 68
	cr = 9355702
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch f6 {
	case 0:
		a4 = cr
		goto w
	case 1:
		goto bX
	case 2:
		goto bY
	default:
	}
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	if ga == 0 {
		goto e
	}
	goto bQ
x:
	ga = Fn27948(m, a4, a5)
	a = m.M
	goto b0
b1:
	a5 = b + 87
	goto x
w:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+4)))
	switch f8 {
	case 0:
		a5 = cr
		goto x
	case 1:
		goto b1
	case 2:
		goto b2
	default:
		goto bZ
	}
bX:
	a4 = u + 19
	goto w
bY:
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	if cs != 0 {
		goto b3
	}
	ct = 9355702
b4:
	a4 = ct
	goto w
b3:
	ct = cs
	goto b4
b2:
	f9 = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if cu != 0 {
		goto b5
	}
	cv = 9355702
b6:
	a5 = cv
	goto x
b5:
	cv = cu
	goto b6
P:
	aa = b + 376
	gi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < gi {
		goto Q
	}
	ab = Fn25405(m, 4580)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if ab == 0 {
		goto b7
	}
	Fn23124(m, ab, i, aa, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gm <= 0 {
		K = ab
		goto R
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ab)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	m.T0[gp].(func(*base.Module, int32))(m, ab)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
Q:
	K = 0
R:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gr <= 0 {
		goto b8
	}
	if K == 0 {
		goto e
	}
b9:
	gD = *(*int32)(unsafe.Add(a, uint32(K)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	m.T0[gE].(func(*base.Module, int32))(m, K)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto e
y:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch gf {
	case 0:
		cE = 9355702
		goto S
	case 1:
		goto ca
	case 2:
		goto cb
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if X == 0 {
		goto y
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if gc == 0 {
		goto y
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(b+68)+4)))
	switch gd {
	case 0:
		cx = 9355702
		goto U
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	X = cw
	goto T
bR:
	cw = u + 14
	goto O
bS:
	X = u + 23
	goto T
V:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cy == 0 {
		goto ce
	}
	a7 = X + 1
	I = a6
	a8 = 3
	Y = cy
cf:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if Y != cz {
		as = I
		at = Y
		goto z
	}
	if cz == 0 {
		as = I
		at = Y
		goto z
	}
	if a8 == 0 {
		as = I
		at = Y
		goto z
	}
	a9 = 1
	cA = I + a9
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cB != 0 {
		a7 = a7 + a9
		I = cA
		a8 = a8 - a9
		Y = cB
		goto cf
	}
	as = cA
	at = 0
z:
	cC = as
	cD = at
cg:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if cD-ge != 0 {
		goto P
	}
	goto y
U:
	a6 = cx
	goto V
cc:
	cx = b + 82
	goto U
cd:
	a6 = b + 91
	goto V
ce:
	cC = a6
	cD = 0
	goto cg
W:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b+68)+4)))
	switch gg {
	case 0:
		cF = 9355702
		goto X
	case 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ba = cE
	goto W
ca:
	cE = u + 5
	goto S
cb:
	ba = u + 5
	goto W
Y:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cG == 0 {
		goto cj
	}
	bc = ba + 1
	J = bb
	bd = 11
	Z = cG
ck:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if Z != cH {
		au = J
		av = Z
		goto A
	}
	if cH == 0 {
		au = J
		av = Z
		goto A
	}
	if bd == 0 {
		au = J
		av = Z
		goto A
	}
	be = 1
	cI = J + be
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cJ != 0 {
		bc = bc + be
		J = cI
		bd = bd - be
		Z = cJ
		goto ck
	}
	au = cI
	av = 0
A:
	cK = au
	cL = av
cl:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if base.B2i32(cL-gh == 0)&(a1^-1) != 0 {
		goto e
	}
	goto P
X:
	bb = cF
	goto Y
ch:
	cF = b + 73
	goto X
ci:
	bb = b + 73
	goto Y
cj:
	cK = bb
	cL = 0
	goto cl
b7:
	gk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 0 < gk {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 7
	K = 0
	goto R
b8:
	gs = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gs
	v = b + 132
	gt = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(gt)
	*(*int32)(unsafe.Add(a, uint32(v))) = 24307284
	bf = *(*int32)(unsafe.Add(a, uint32(b+372)))
	if bf == 0 {
		goto cm
	}
	aw = Fn26892(m, bf)
	a = m.M
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if aw <= 1023 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	cN = cM | -32
co:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bf
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aw + 1
cp:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	Fn23140(m, b+308, K, v, b+376)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = Fn26655(m, b+384, b+308)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = Fn26647(m, b+308)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = Fn26647(m, v)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto b9
cm:
	gu = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(gu)
	goto cp
cn:
	cN = cM&31 | aw<<5
	goto co
M:
	if gK == 0 {
		goto cq
	}
	if l1 != -1 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	dp = 0
cs:
	Fn24619(m, d, i, c)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	y = dp
	goto b
Z:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < g9 {
		aC = r
		goto v
	}
	if r == 0 {
		goto ct
	}
	ha = *(*int32)(unsafe.Add(a, uint32(r)+88))
	hb = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ha)>>28))+uint32(_consts[78]))))
	cU = hb
cu:
	switch cU {
	case 0:
		goto cv
	default:
		aC = r
		goto v
	case 8:
		goto cw
	}
bI:
	cP = gM
	goto bJ
bK:
	gN = Fn26779(m, g, l1, 0, c)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	r = gN
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn26639(m, L, 1, b+300, g3)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	g6 = Fn26779(m, g, l1, 0, c)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if q != 0 {
		goto cx
	}
cy:
	r = g6
	goto Z
bO:
	gW = Fn26782(m, q, 0, b+452, c)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = Fn26782(m, q, 1, b+448, c)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gY
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26639(m, ck, 1, b+304, g0)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g2
	cT = gW
	goto aa
bN:
	if c != 0 {
		goto cz
	}
cA:
	bg = 0
ab:
	cT = bg
	goto aa
bL:
	cQ = -1
	goto bM
cz:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < gT {
		bg = 0
		goto ab
	}
	if q != 0 {
		goto cB
	}
	cS = 1
cC:
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	goto cA
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cR = Fn26820(m, gU+20, gV, b+452)
	a = m.M
	if cR != 0 {
		bg = cR
		goto ab
	}
	cS = 17
	goto cC
cx:
	Fn26767(m, q)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto cy
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cX
	n = b + 232
	E = *(*int32)(unsafe.Add(a, uint32(b)+452))
	hm = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hm)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24307284
	ax = *(*int32)(unsafe.Add(a, uint32(b+228)))
	if ax == 0 {
		goto cD
	}
	if E < -1 {
		goto B
	}
	if 0&base.B2i32(E == -1) != 0 {
		goto B
	}
	if E == -1 {
		goto cE
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(ax+E<<1))))
	if ho != 0 {
		goto B
	}
	N = E
	ay = 8
ad:
	if N <= 1023 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	cY = ay | -32
cG:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ax
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N + 1
ae:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hs
	if cf == 0 {
		goto cH
	}
	bi = b + 216
	c0 = 9212468
	*(*int32)(unsafe.Add(a, uint32(bi))) = c0
	hv = Fn27955(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = hv
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 141
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(c1)
	dI = *(*int64)(unsafe.Add(a, uint32(bi)))
	hw = Fn25397(m, b+132, base.I32_wrap_i64(dI), base.I32_wrap_i64(int64(uint64(dI)>>32)), c)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	ac = b + 208
	*(*int32)(unsafe.Add(a, uint32(ac))) = A
	if A == 0 {
		goto cI
	}
	hy = Fn27955(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = hy
cJ:
	hz = *(*int32)(unsafe.Add(a, uint32(ac)))
	hA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hB = Fn25397(m, b+132, hz, hA, c)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	az = b + 200
	c2 = 8820996
	*(*int32)(unsafe.Add(a, uint32(az))) = c2
	hD = Fn27955(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(az)))
	hF = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hG = Fn25397(m, hB, hE, hF, c)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bj = Fn26786(m, B, hI, 0, c)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if hK != 0 {
		goto cK
	}
cL:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c3 != 2 {
		goto cM
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	c5 = Fn26786(m, B, 8820978, c4, c)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if bj == 0 {
		bk = c5
		goto af
	}
	Fn26767(m, bj)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	bk = c5
af:
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	O = bk
	c6 = hP
cN:
	if 0 < c6 {
		goto ag
	}
	if O == 0 {
		goto cO
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(O)+108))
	c7 = hQ
cP:
	if c7 < 4 {
		goto ag
	}
	hR = Fn26782(m, O, l1-4, b+452, c)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	db = hR
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = db
	o = b + 68
	F = *(*int32)(unsafe.Add(a, uint32(b)+452))
	hW = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hW)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24307284
	aA = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	if aA == 0 {
		goto cR
	}
	if F < -1 {
		goto C
	}
	if 0&base.B2i32(F == -1) != 0 {
		goto C
	}
	if F == -1 {
		goto cS
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(aA+F<<1))))
	if hY != 0 {
		goto C
	}
	P = F
	aB = 8
ah:
	if P <= 1023 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	dc = aB | -32
cU:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aA
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(dc)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P + 1
ai:
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 24307284
	Fn25954(m, b+132, o, bl, bl, c)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	Fn25957(m, b+132, L, n, d+92, c)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = Fn25953(m, b+132)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = Fn26647(m, o)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h8
	if O != 0 {
		goto cV
	}
cW:
	ia = Fn26647(m, n)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = Fn26647(m, L)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	Fn24619(m, d, i, c)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	y = r
	goto b
cw:
	hf = Fn26782(m, r, 0, b+452, c)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = Fn26782(m, r, 1, b+448, c)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hh
	hj = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26639(m, ao, 1, b+296, hj)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hl
	cX = hf
	goto ac
cv:
	if c != 0 {
		goto cX
	}
cY:
	bh = 0
aj:
	cX = bh
	goto ac
ct:
	cU = -1
	goto cu
cX:
	hc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < hc {
		bh = 0
		goto aj
	}
	if r != 0 {
		goto cZ
	}
	cW = 1
c0:
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	goto cY
cZ:
	hd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	he = *(*int32)(unsafe.Add(a, uint32(r)+88))
	cV = Fn26820(m, hd+20, he, b+452)
	a = m.M
	if cV != 0 {
		bh = cV
		goto aj
	}
	cW = 17
	goto c0
cD:
	hn = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hn)
	goto ae
cE:
	if E != -1 {
		N = E
		ay = 8
		goto ad
	}
	hq = Fn26892(m, ax)
	a = m.M
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	N = hq
	ay = hr
	goto ad
B:
	hp = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hp)
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	goto ae
cF:
	cY = ay&31 | N<<5
	goto cG
cH:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	ht = Fn26786(m, B, 8820978, cZ, c)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	bk = ht
	goto af
cI:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	goto cJ
cK:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn25407(m, hL)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto cL
cM:
	O = bj
	c6 = c3
	goto cN
ag:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if g == c8 {
		goto c1
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g)+108))
	c9 = hT
c2:
	if c9 <= 12 {
		goto c3
	}
	da = l1 + 5
c4:
	hU = Fn26782(m, g, da, b+452, c)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	db = hU
	goto cQ
cO:
	c7 = 0
	goto cP
c1:
	c9 = 0
	goto c2
c3:
	da = 8
	goto c4
cR:
	hX = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hX)
	goto ai
cS:
	if F != -1 {
		P = F
		aB = 8
		goto ah
	}
	h0 = Fn26892(m, aA)
	a = m.M
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	P = h0
	aB = h1
	goto ah
C:
	hZ = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hZ)
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	goto ai
cT:
	dc = aB&31 | P<<5
	goto cU
cV:
	Fn26767(m, O)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto cW
cq:
	dd = 0
	de = d + 92
	ig = Fn26641(m, de, b+384, dd)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(d)+100))
	df = int32(*(*int16)(unsafe.Add(a, uint32(d)+96)))
	if df < 0 {
		goto c5
	}
	dg = df >> 5
c6:
	if dg != 0 {
		dp = dd
		goto cs
	}
	w = Fn26779(m, g, l0, 0, c)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ik {
		goto c7
	}
	if w == 0 {
		goto c8
	}
	il = *(*int32)(unsafe.Add(a, uint32(w)+88))
	im = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(il)>>28))+uint32(_consts[78]))))
	dh = im
c9:
	switch dh {
	case 0:
		goto da
	default:
	case 8:
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = w
	goto b
c5:
	dg = ii
	goto c6
c7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = w
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
	ix = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn26639(m, de, 1, b+56, ix)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iz
	Fn24619(m, d, i, c)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	y = w
	goto b
da:
	if c != 0 {
		goto dc
	}
dd:
	bm = 0
al:
	dk = bm
	goto ak
db:
	in = Fn26782(m, w, 0, b+452, c)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = Fn26782(m, w, 1, b+448, c)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ip
	ir = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26639(m, ao, 1, b+60, ir)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = it
	dk = in
	goto ak
c8:
	dh = -1
	goto c9
dc:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < iu {
		bm = 0
		goto al
	}
	if w != 0 {
		goto de
	}
	dj = 1
df:
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	goto dd
de:
	iv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(w)+88))
	di = Fn26820(m, iv+20, iw, b+452)
	a = m.M
	if di != 0 {
		bm = di
		goto al
	}
	dj = 17
	goto df
cr:
	x = Fn26779(m, g, l1, 0, c)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < iC {
		goto dg
	}
	if x == 0 {
		goto dh
	}
	iD = *(*int32)(unsafe.Add(a, uint32(x)+88))
	iE = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(iD)>>28))+uint32(_consts[78]))))
	dl = iE
di:
	switch dl {
	case 0:
		goto dj
	default:
	case 8:
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = x
	goto b
dg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	y = x
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do
	iP = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn26639(m, d+92, 1, b+48, iP)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR
	Fn24619(m, d, i, c)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	y = x
	goto b
dj:
	if c != 0 {
		goto dl
	}
dm:
	bn = 0
an:
	do = bn
	goto am
dk:
	iF = Fn26782(m, x, 0, b+452, c)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = Fn26782(m, x, 1, b+448, c)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iH
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	Fn26639(m, ao, 1, b+52, iJ)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iL
	do = iF
	goto am
dh:
	dl = -1
	goto di
dl:
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < iM {
		bn = 0
		goto an
	}
	if x != 0 {
		goto dn
	}
	dn = 1
do:
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	goto dm
dn:
	iN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(x)+88))
	dm = Fn26820(m, iN+20, iO, b+452)
	a = m.M
	if dm != 0 {
		bn = dm
		goto an
	}
	dn = 17
	goto do
bb:
	dr = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+212))
	kj = m.T0[i6].(func(*base.Module, int32) float64)(m, dr)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+328)) = kj
	ds = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i8 = *(*int32)(unsafe.Add(a, uint32(ds)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+216))
	ja = m.T0[i9].(func(*base.Module, int32) int32)(m, ds)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	dt = ja
	goto bc
as:
	jF = Fn24703(m, aD)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = Fn22807(m, jF, aD, z)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = jH
	goto at
dp:
	*(*int32)(unsafe.Add(a, uint32(z))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 0
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	if bq != 0 {
		goto dq
	}
dr:
	s = Fn25405(m, 564)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if s == 0 {
		goto dp
	}
	jP = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+168)) = uint16(jP)
	*(*int32)(unsafe.Add(a, uint32(s)+164)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(s))) = 23935476
	jQ = Fn25525(m, s+316)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+356)) = uint16(jS)
	*(*int32)(unsafe.Add(a, uint32(s)+352)) = 24307284
	jT = Fn25525(m, s+492)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = Fn25525(m, s+528)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = Fn25519(m)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	Fn24582(m, s, jX, 0, z, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = s
	goto av
dq:
	jL = Fn24590(m, bq)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	Fn24872(m, jL)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto dr
aw:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+76))
	j7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+212))
	kk = m.T0[j8].(func(*base.Module, int32) float64)(m, dC)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+328)) = kk
	dD = *(*int32)(unsafe.Add(a, uint32(e)+76))
	ka = *(*int32)(unsafe.Add(a, uint32(dD)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+216))
	kc = m.T0[kb].(func(*base.Module, int32) int32)(m, dD)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	dE = kc
	goto ax
ay:
	G = e
	goto c
}
func Fn22997(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d int32
	a = -1
	if l0 == a {
		b = a
	} else {
		b = l0 + 4
	}
	c = Fn22995(m, a, b, l1)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn23046(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var br, de, e, df, dg, dh, di, aL, dj, bs, dk, p, d, aM, w, dl int32
	var c, dm, dn, b, f, ad, do, bt, al, dp, bu, K, dq, dr, ds, dt int32
	var bv, du, am, dv, aN, dw, dx, dy, aO, dz, dA, dB, bw, dC, bx, by int32
	var aP, dD, dE, dF, dG, dH, bz, bA, bB, aQ, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, bC, an, ao int32
	var d1, d2, L, x, y, C, aR, D, bD, N, d3, d4, bE, bF, q, z int32
	var bG, bH, ap, bI, bJ, bK, bL, O, bM, aq, P, bN, h, u, r, l int32
	var aS, d5, ar, E, d6, g, A, d7, bO, d8, d9, ea, ae, eb, ec, ed int32
	var bP, bQ, ee, bR, ef, aT, bS, aU, bT, as, Q, eg, eh, n, s, ei int32
	var ej, ek, el, R, bU, aV, af, aW, bV, bW, aX, em, S, en, bX, bY int32
	var at, eo, aY, F, G, T, bZ, i, au, aZ, ep, U, eq, er, es, et int32
	var eu, av, ev, b0, a0, b1, a1, b2, ew, b3, b4, b5, b6, ex, ey, a2 int32
	var ez, b7, b8, a3, b9, eA, a4, a5, eB, a6, H, ca, ag, cb, cc, eC int32
	var eD, eE, cd, ce, eF, V, eG, eH, eI, a7, eJ, eK, W, aw, eL, eM int32
	var a8, eN, eO, eP, eQ, cf, eR, X, ax, eS, eT, a9, eU, eV, eW, eX int32
	var I, Y, eY, eZ, ay, cg, e0, e1, J, ba, az, e2, ch, Z, ci, e3 int32
	var e4, aa, cj, e5, ck, e6, e7, e8, aA, bb, e9, fa, cl, fb, cm, fc int32
	var aB, fd, fe, aC, ff, fg, fh, fi, fj, fk, fl, cn, co, cp, t, B int32
	var fm, cq, fn, fo, fp, ah, fq, fr, fs, cr, cs, ft, fu, fv, fw, fx int32
	var fy, ct, aD, cu, cv, j, bc, fz, cw, fA, bd, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, cx, aE, aF, aG, aH, fM, fN, fO, fP, ab int32
	var ac, fQ, cy, be, cz, cA, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, cB, bf, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var v, gM, gN, gO, cC, gP, bg, cD, gQ, cE, gR, cF, gS, gT, gU, gV int32
	var o, gW, k, bh, cG, cH, gX, cI, cJ, gY, bi, gZ, g0, g1, cK, g2 int32
	var cL, cM, g3, cN, g4, cO, g5, bj, cP, g6, cQ, g7, aI, g8, bk, cR int32
	var g9, cS, ha, cT, cU, cV, cW, cX, cY, bl, hb, hc, hd, cZ, bm, he int32
	var hf, hg, c0, hh, c1, hi, c2, hj, c3, hk, hl, hm, hn, ho, hp, hq int32
	var bn, hr, hs, ht, hu, bo, hv, hw, hx, hy, bp, hz, hA, hB, hC, bq int32
	var hD, hE, hF, hG, hH int32
	var ai, c4, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var c5, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, c6, iq int64
	var c7, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, aj, ak, iI, iJ, iK, iL, iM, iN, iO, iP int64
	var aJ, c8, c9, da, db, dc, iQ, dd, aK float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dA, dL, dR, dV, dZ, ed, eJ, eN, eO, eR, eU, eV, fs, fI, fK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = fM, fO, f1, f3, f9, gb, gd, gj, gl, gs, gy, gA, hm, hG
	br = 0
	de = m.G0
	e = de - 512
	m.G0 = e
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	if br < df {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if dg == 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+156))
	aL = m.T0[di].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bs = Fn25528(m, e+476, aL+1928)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = p + 8
	aM = p + 1000
	w = p + 3392
	dl = m.G0
	c = dl - 464
	m.G0 = c
	Fn23579(m, c+232)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = m.G0
	b = dn - 192
	m.G0 = b
	f = c + 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	ad = c + 24
	do = 17
	*(*uint8)(unsafe.Add(a, uint32(ad)+10)) = uint8(do)
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(ad)+8)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ad))) = 23903124
	al = c + 36
	dp = 17
	*(*uint8)(unsafe.Add(a, uint32(al)+10)) = uint8(dp)
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(al)+8)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(al))) = 23903124
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+108)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = -2
	dq = 65533
	*(*uint16)(unsafe.Add(a, uint32(f)+76)) = uint16(dq)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = K
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(f)+168)) = ai
	*(*uint16)(unsafe.Add(a, uint32(f)+164)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+128)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = ai
	dr = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+100)) = uint16(dr)
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = ai
	*(*int64)(unsafe.Add(a, uint32(f)+144)) = ai
	*(*uint16)(unsafe.Add(a, uint32(f)+152)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(f)+176)) = 12884901888
	ds = Fn25525(m, c+192)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bv = Fn25528(m, b+156, aL+1928)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	am = c + 120
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	switch dv - 1 {
	case 0, 1:
		goto I
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	aO = Fn25405(m, 2436)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if aO != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aO
	bw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bw == 0 {
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = dC
	bx = p + 1004
	by = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if by != 0 {
		goto M
	}
	aP = bx
N:
	Fn23684(m, aP, d, l1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+2384)) = uint8(dE)
	bA = aP
	bB = 0
O:
	aQ = bA + bB
	*(*int32)(unsafe.Add(a, uint32(f)+172)) = aQ
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dI != 1 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dJ != 0 {
		goto p
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if dK != 0 {
		goto P
	}
p:
	dL = Fn22968(m, b+136)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
Q:
	Fn23683(m, b+8, d, bv, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn22969(m, b+136, b+8)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = Fn23435(m, b+8)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	dZ = Fn23427(m, ad, b+136)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dY != 0 {
		goto R
	}
	bC = dX
S:
	an = bC
	ao = 1
T:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+720)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+724))
	L = *(*int32)(unsafe.Add(a, uint32(d)+96))
	x = *(*int32)(unsafe.Add(a, uint32(d)+76))
	y = *(*int32)(unsafe.Add(a, uint32(d)+84))
	C = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aJ = *(*float64)(unsafe.Add(a, uint32(d)+712))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+92))
	D = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ao == 0 {
		goto q
	}
	bD = -1
	if base.B2i32(y != bD)&base.B2i32(C != bD) != 0 {
		goto q
	}
	N = Fn26334(m, b+148, an, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = base.B2i32(y != -1)
	if y != -1 {
		goto r
	}
	if C != -1 {
		goto r
	}
	q = N
	z = N
e:
	if aR != 0 {
		goto s
	}
	if q == 0 {
		goto s
	}
	bG = 1
	if z|D != 0 {
		goto U
	}
	bH = bG
V:
	if z < 0 {
		goto W
	}
	ap = bH
X:
	if ap < q {
		goto Y
	}
	bI = ap
Z:
	if q < 0 {
		goto aa
	}
	bJ = bI
ab:
	if 1000 <= uint32(D) {
		goto ac
	}
	bK = D
ad:
	h = 0
	u = ap
	r = bJ
	l = bK
f:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if d5 == aS {
		goto ae
	}
	if base.F64_ne(aJ, float64(0)) != 0 {
		goto af
	}
	if x&L != -1 {
		goto ag
	}
	if y&C != -1 {
		goto ah
	}
	bX = -1
	if ao == 0 {
		aY = bX
		goto t
	}
	bY = 8
	at = b + bY
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(at)+12)) = c5
	*(*int64)(unsafe.Add(a, uint32(at)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(at))) = bY
	eo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eo
	ic = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ie
	aY = bX
t:
	F = aY
	G = -1
c:
	T = c + 108
	bZ = c + 84
	i = c + 48
	if d1 != 0 {
		goto ai
	}
	au = d2
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ != 0 {
		goto ak
	}
al:
	U = b + 8
	eq = base.I32_extend16_s(h)
	er = base.I32_extend16_s(l)
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*uint8)(unsafe.Add(a, uint32(U)+4)) = uint8(es)
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(er)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(eq)
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(et)
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(eu)
	ij = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ij
	av = b + 8
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if ev != 1 {
		goto am
	}
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(d)+56)))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+728)))
	if base.I32_extend16_s(b1) <= 0 {
		goto an
	}
	a1 = b1
ao:
	if 0 < a0 {
		goto ap
	}
	b2 = a1
aq:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+88))
	b3 = ew
	b4 = b2
	b5 = a1
	b6 = 5
ar:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = b6
	*(*uint16)(unsafe.Add(a, uint32(av)+4)) = uint16(b3)
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(b5)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(b4)
	ex = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = ex
	ik = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = ik
	ey = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if 0 < ey {
		goto as
	}
at:
	V = c + 12
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = eG
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+732)))
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if eI == -1 {
		aA = l
		bb = h
		goto u
	}
	if 9 <= l {
		goto au
	}
	if h < 2 {
		I = l
		Y = h
		goto g
	}
	if l <= h {
		I = l
		Y = h
		goto g
	}
	cf = 1
	eR = Fn23639(m, b+72, cf, -1, 0)
	a = m.M
	X = b + 8
	ax = b + 72
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if eS == 1 {
		goto av
	}
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(ax))))
	if 999 < uint32(l) {
		goto v
	}
	if l < a9 {
		goto v
	}
	eU = Fn23639(m, X, a9, l, 0)
	a = m.M
h:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(eX)
	ip = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = ip
	I = l
	Y = cf
g:
	eY = int32(*(*int16)(unsafe.Add(a, uint32(d)+80)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+46)))
	ay = b + 8
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	cg = I | I>>31
	if cg == Y {
		goto aw
	}
	c6 = 0
ax:
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = base.I64_extend_i32_u(base.I32_extend8_s(cg))&255 | (base.I64_extend_i32_u(eZ)<<32 | base.I64_extend_i32_u(eY)&65535<<16 | c6)
	e0 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = e0
	iq = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(V))) = iq
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if e1 != 2 {
		aA = I
		bb = Y
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if J|ba == 0 {
		goto ay
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if J|ch == 0 {
		goto az
	}
	aa = b + 8
	if 0 < J {
		goto aA
	}
	cj = J
aB:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if J < e5 {
		goto aC
	}
	ck = J
aD:
	e6 = ck + ch
	e7 = J + ba
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(aa)+14)) = uint16(e7)
	*(*uint16)(unsafe.Add(a, uint32(aa)+12)) = uint16(e6)
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = 3
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e8
	ix = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = iz
w:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = au
	aA = I
	bb = Y
u:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e9 != 0 {
		goto x
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fa == 1 {
		goto aE
	}
	cm = b + 8
	*(*int64)(unsafe.Add(a, uint32(cm)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(cm))) = 1
	fc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = fc
	iB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = iB
x:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+100))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+104))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aC = fd + fe
	if aC == 0 {
		goto y
	}
	if aB == 1 {
		goto y
	}
	Fn23748(m, b+8, base.F64_convert_i32_s(aB), aC)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
i:
	Fn23743(m, c+144, b+8)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn23744(m, b+8)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if w != 0 {
		goto aF
	}
aG:
	fM = Fn23435(m, b+136)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = Fn25523(m, bv)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.G0 = b + 192
	ab = c + 8
	ac = c + 232
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fQ
	iI = *(*int64)(unsafe.Add(a, uint32(ac)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = iI
	Fn23430(m, e+16, c+248)
	a = m.M
	Fn23430(m, e+28, c+260)
	a = m.M
	base.MemoryCopy(m, e+40, c+272, int32(69))
	cy = e + 112
	be = c + 344
	cz = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = 1
	if uint32(cz-cA) <= uint32(cA) {
		goto aH
	}
aI:
	iJ = *(*int64)(unsafe.Add(a, uint32(ac)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(ac)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = iK
	Fn23742(m, e+136, c+368)
	a = m.M
	Fn23859(m, e+148, c+380)
	a = m.M
	Fn23859(m, e+160, c+392)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(ac)+180))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = fS
	iL = *(*int64)(unsafe.Add(a, uint32(ac)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = iL
	Fn25529(m, e+184, c+416)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fT
	iM = *(*int64)(unsafe.Add(a, uint32(ab)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = iM
	Fn23429(m, e+16, c+24)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	Fn23429(m, e+28, c+36)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.MemoryCopy(m, e+40, c+48, int32(69))
	Fn23853(m, e+112, c+120)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(ab)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+128)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(ab)+120))
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = iO
	Fn23743(m, e+136, c+144)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	Fn23860(m, e+148, c+156)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	Fn23860(m, e+160, c+168)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+180))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = f0
	iP = *(*int64)(unsafe.Add(a, uint32(ab)+172))
	*(*int64)(unsafe.Add(a, uint32(e)+172)) = iP
	f1 = Fn25531(m, e+184, c+192)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = Fn25523(m, c+192)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn23861(m, c+168)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn23861(m, c+156)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	Fn23744(m, c+144)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	Fn23854(m, c+120)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = Fn23435(m, c+36)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = Fn23435(m, c+24)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = Fn25523(m, c+416)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	Fn23861(m, c+392)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	Fn23861(m, c+380)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	Fn23744(m, c+368)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	Fn23854(m, c+344)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = Fn23435(m, c+260)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = Fn23435(m, c+248)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	m.G0 = c + 464
	Fn23586(m, e+232, e, bs)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23584(m, gp+752, e+232)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	Fn23585(m, e+232)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = Fn25523(m, e+184)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	Fn23861(m, e+160)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	Fn23861(m, e+148)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	Fn23744(m, e+136)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn23854(m, e+112)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = Fn23435(m, e+28)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = Fn23435(m, e+16)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(cB)+744))
	if bf != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(cB)+744)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gG = *(*int32)(unsafe.Add(a, _consts[80]))
	if gG == 2 {
		goto z
	}
	gH = Fn26496(m, 25704008)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == 0 {
		goto z
	}
	Fn23575(m, 25703272)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	Fn26497(m, 25704008)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
z:
	gL = Fn23577(m, gF+8, 25703272, 1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if gL == 0 {
		goto aL
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(v)+660)))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+532)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(v)+184)))
	if cC&1 != 0 {
		goto aM
	}
	gP = *(*int32)(unsafe.Add(a, uint32(v)+188))
	bg = base.I32_extend16_s(cC)
	if bg < 0 {
		goto aN
	}
	cD = bg >> 5
aO:
	if cD != 1 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+196))
	if bg&2 != 0 {
		goto aP
	}
	cE = gQ
aQ:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	cF = base.B2i32(gR == 45)
aR:
	if cF == 0 {
		goto A
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+312)))
	if uint32((gS|(gN|gO))&65535) < 32 {
		goto aS
	}
A:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[82]))) = uint8(gT)
b:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(cY)+992))
	*(*int32)(unsafe.Add(a, uint32(cY)+992)) = 0
	if bl != 0 {
		goto aT
	}
aU:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bm = *(*int32)(unsafe.Add(a, uint32(cZ)+996))
	*(*int32)(unsafe.Add(a, uint32(cZ)+996)) = 0
	if bm != 0 {
		goto aV
	}
aW:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+3400)))
	if hh == 1 {
		goto aX
	}
aY:
	c1 = Fn22966(m, e+232, c0+3404)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	c2 = c1 + 12
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hj <= 0 {
		goto aZ
	}
B:
	hm = Fn23435(m, c1)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+3464))
	hq = Fn26477(m, hp, 2000000000)
	a = m.M
	bn = Fn26476(m, 0, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bn
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bn < hr {
		goto a0
	}
a1:
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+3484))
	hu = Fn26477(m, ht, 127)
	a = m.M
	bo = Fn26476(m, 0, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bo
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hv < bo {
		goto a2
	}
a3:
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+3460))
	hy = Fn26477(m, hx, 2000000000)
	a = m.M
	bp = Fn26476(m, 0, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bp
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bp < hz {
		goto a4
	}
a5:
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+3476))
	hC = Fn26477(m, hB, 127)
	a = m.M
	bq = Fn26476(m, 0, hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bq
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if hD < bq {
		goto a6
	}
a7:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hF = int32(*(*int8)(unsafe.Add(a, uint32(hE)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(hF)
	hG = Fn25523(m, bs)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
n:
	m.G0 = e + 512
	return
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto n
a:
	return
I:
	aN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aN == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	m.T0[dx].(func(*base.Module, int32))(m, aN)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto o
J:
	dA = Fn23030(m, aO, aL)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto K
M:
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+266)) = uint8(dF)
	Fn23685(m, p+1268, by, d, l1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2384)))
	if dH != 0 {
		goto a8
	}
	bz = 264
a9:
	bA = bx
	bB = bz
	goto O
L:
	aP = p + 1004
	goto N
a8:
	bz = 0
	goto a9
P:
	dN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	dP = m.T0[dO].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = Fn22968(m, b+136)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dP != 0 {
		goto Q
	}
	an = br
	ao = 0
	goto T
R:
	bC = 0
	goto S
q:
	q = C
	z = y
	goto e
r:
	if d4 == 0 {
		goto ba
	}
	if N < y {
		goto bb
	}
	bF = N
bc:
	q = bF
	z = y
	goto e
ba:
	if N < C {
		goto bd
	}
	bE = C
be:
	q = C
	z = bE
	goto e
bd:
	bE = N
	goto be
bb:
	bF = y
	goto bc
s:
	bL = 0
	if bL < z {
		goto bf
	}
	O = bL
bg:
	if O < q {
		goto bh
	}
	bM = O
bi:
	if q < 0 {
		goto bj
	}
	aq = bM
bk:
	if uint32(aR-1000) < 4294966297 {
		goto bl
	}
	P = aR
bm:
	if D < 0 {
		h = P
		u = O
		r = aq
		l = -1
		goto f
	}
	if D < P {
		h = P
		u = O
		r = aq
		l = P
		goto f
	}
	if 999 < uint32(D) {
		goto bn
	}
	bN = D
bo:
	h = P
	u = O
	r = aq
	l = bN
	goto f
U:
	bH = z
	goto V
W:
	ap = bG
	goto X
Y:
	bI = q
	goto Z
aa:
	bJ = -1
	goto ab
ac:
	bK = -1
	goto ad
bf:
	O = z
	goto bg
bh:
	bM = q
	goto bi
bj:
	aq = -1
	goto bk
bl:
	P = 1
	goto bm
bn:
	bN = -1
	goto bo
ae:
	ar = b + 72
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+12)) = c4
	*(*int64)(unsafe.Add(a, uint32(ar)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ar))) = 8
	E = b + 8
	d6 = m.G0
	g = d6 - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	A = b + 72
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if d7 == 9 {
		goto bp
	}
	bO = b + 148
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c8 = Fn26335(m, bO, d8, g+44)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ae = Fn26334(m, bO, ea, g+44)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if base.F64_ne(c8, float64(0)) != 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = -1
	ed = base.B2i32(uint32(ae) < 1000)
	if uint32(ae) < 1000 {
		goto br
	}
	bP = 9
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bP
	if uint32(ae) < 1000 {
		goto bt
	}
	bQ = 65810
bu:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bQ
bv:
	ee = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ee
	bR = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if bR <= 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 9
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bR
bw:
	m.G0 = g + 48
	ef = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ef
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hS
	F = x
	G = L
	goto c
C:
	hM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = hP
	goto bw
bp:
	hI = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hL
	goto C
bq:
	Fn23828(m, g+8, c8)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto bv
br:
	bP = 2
	goto bs
bt:
	bQ = ae<<16 | ae
	goto bu
af:
	aT = 0
	if r < aT {
		as = aT
		goto j
	}
	c9 = base.F64_add(aJ, aJ)
	if base.F64_le(c9, float64(1)) == 0 {
		as = aT
		goto j
	}
	bS = -1
	da = c9
bx:
	aU = bS + 1
	bT = base.B2i32(r <= aU)
	if r <= aU {
		as = bT
		goto j
	}
	db = base.F64_mul(da, float64(10))
	if base.F64_le(db, float64(1)) != 0 {
		bS = aU
		da = db
		goto bx
	}
	as = bT
j:
	if as != 0 {
		goto by
	}
	Fn23828(m, b+72, aJ)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	n = b + 8
	s = b + 72
	ei = *(*int32)(unsafe.Add(a, uint32(s)))
	if ei == 9 {
		goto bz
	}
	if uint32(u) <= 999 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 9
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 65810
D:
	el = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = el
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h5
	F = x
	G = L
	goto c
by:
	Q = b + 8
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(Q)+10)) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	eg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg
	hT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hV
	F = x
	G = L
	goto c
bz:
	hW = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(n))) = hZ
	goto D
bA:
	*(*uint16)(unsafe.Add(a, uint32(n)+18)) = uint16(u)
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(ej)
	h0 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(n))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(s)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = h2
	ek = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ek
	goto D
ag:
	R = b + 8
	bU = 1
	if L <= bU {
		goto bB
	}
	aV = L
bC:
	if 999 <= aV {
		goto bD
	}
	af = aV
bE:
	aW = 999
	if aW <= x {
		goto bF
	}
	bV = x
bG:
	if x < af {
		goto bH
	}
	bW = bV
bI:
	if x < 0 {
		goto bJ
	}
	aX = bW
bK:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(R)+14)) = uint16(aX)
	*(*uint16)(unsafe.Add(a, uint32(R)+12)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(R))) = 3
	em = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = em
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h8
	F = aX
	G = af
	goto c
bB:
	aV = bU
	goto bC
bD:
	af = 999
	goto bE
bF:
	bV = aW
	goto bG
bH:
	bW = af
	goto bI
bJ:
	aX = aW
	goto bK
ah:
	S = b + 8
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(S)+10)) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(S)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(S))) = 2
	en = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = en
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ib
	aY = -1
	goto t
ai:
	au = 4
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = au
	ig = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(i))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ii
	ep = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ep
	goto al
am:
	b0 = 65535
	b3 = 65534
	b4 = b0
	b5 = b0
	b6 = 0
	goto ar
an:
	a1 = a0
	goto ao
ap:
	b2 = a0
	goto aq
as:
	a2 = b + 8
	ez = *(*int32)(unsafe.Add(a, uint32(d)+380))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(d)+376)))
	if b7 < 0 {
		goto bL
	}
	b8 = b7 >> 5
bM:
	if b8 <= 0 {
		goto bN
	}
	a3 = p + 380
	b9 = 0
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(a3)+4)))
	if a4 < b9 {
		goto bO
	}
	a5 = a4 >> 5
bP:
	if uint32(a5) <= uint32(b9) {
		ag = 65535
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if a4&2 != 0 {
		goto bQ
	}
	a6 = eB
bR:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(a6+0))))
	if H&63488 != 55296 {
		ag = H
		goto d
	}
	if H&1024 == 0 {
		goto bS
	}
	ag = H
d:
	cb = ag
bT:
	cc = cb
bU:
	eC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eD = *(*int32)(unsafe.Add(a, uint32(d)+368))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+364)))
	if eE != 0 {
		goto bV
	}
	cd = eD
bW:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(a2))) = eC
	ce = c + 96
	eF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = eF
	il = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(ce))) = il
	goto at
bL:
	b8 = ez
	goto bM
bN:
	cc = 32
	goto bU
bO:
	a5 = eA
	goto bP
bQ:
	a6 = p + 386
	goto bR
bS:
	if 1 == a5 {
		ag = H
		goto d
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(a6+2))))
	if ca&64512 != 56320 {
		ag = H
		goto d
	}
	cb = H<<10 + ca - 56613888
	goto bT
bV:
	cd = 0
	goto bW
au:
	a7 = b + 72
	if uint32(h) <= 999 {
		goto bX
	}
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+8)) = uint8(eK)
	*(*int32)(unsafe.Add(a, uint32(a7))) = 65810
bY:
	W = b + 8
	aw = b + 72
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if eL == 1 {
		goto bZ
	}
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(aw))))
	if 999 < uint32(h) {
		goto E
	}
	if h < a8 {
		goto E
	}
	eN = Fn23639(m, W, a8, h, 0)
	a = m.M
k:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(eQ)
	in = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = in
	I = h
	Y = h
	goto g
bX:
	eJ = Fn23639(m, a7, h, -1, 0)
	a = m.M
	goto bY
bZ:
	eM = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = eM
	im = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(W))) = im
	goto k
E:
	if h != -1 {
		eP = 1
		*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(eP)
		*(*int32)(unsafe.Add(a, uint32(W))) = 65810
		goto k
	}
	eO = Fn23639(m, W, a8, -1, 0)
	a = m.M
	goto k
av:
	eT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = eT
	io = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(X))) = io
	goto h
v:
	if l != -1 {
		eW = 1
		*(*uint8)(unsafe.Add(a, uint32(X)+8)) = uint8(eW)
		*(*int32)(unsafe.Add(a, uint32(X))) = 65810
		goto h
	}
	eV = Fn23639(m, X, a9, -1, 0)
	a = m.M
	goto h
aw:
	c6 = 256
	goto ax
ay:
	az = b + 8
	*(*int32)(unsafe.Add(a, uint32(az)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = c7
	*(*int64)(unsafe.Add(a, uint32(az)+13)) = c7
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e2
	ir = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = it
	goto w
az:
	Z = b + 8
	ci = 1
	e3 = ba + ci
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(Z)+14)) = uint16(e3)
	*(*uint16)(unsafe.Add(a, uint32(Z)+12)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = 3
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e4
	iu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = iw
	goto w
aA:
	cj = 1
	goto aB
aC:
	ck = cj
	goto aD
aE:
	cl = b + 8
	*(*int64)(unsafe.Add(a, uint32(cl)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = 1
	fb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = fb
	iA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(V))) = iA
	goto x
y:
	if aC != 0 {
		goto b0
	}
	if aB != 1 {
		goto b1
	}
	Fn23745(m, b+8)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto i
b0:
	Fn23746(m, b+8, aC)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto i
b1:
	Fn23747(m, b+8, base.F64_convert_i32_s(aB))
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto i
aF:
	Fn22969(m, p+3404, b+136)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83]))) = au
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[84]))) = uint8(cn)
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = bb
	if aA == -1 {
		goto b2
	}
	co = aA
b3:
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = co
	cp = 0
	if base.B2i32(ao == cp)|base.B2i32(aZ != 8) == cp {
		goto b4
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	iH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	ct = fx
	aD = aZ
	aj = iH
	cu = fy
b5:
	if aD == 2 {
		goto b6
	}
	if uint32(aD-5) <= 2 {
		goto b7
	}
	dd = float64(0)
	if aD != 3 {
		aK = dd
		aE = F
		aF = u
		aG = G
		aH = r
		goto l
	}
	aK = dd
	aE = base.I32_wrap_i64(aj >> 48)
	aF = u
	aG = base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(aj) >> 32)))
	aH = r
l:
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = aF
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))) = aK
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = aE
	goto aG
b2:
	co = 2147483647
	goto b3
b4:
	t = b + 8
	B = b + 104
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if fm == 9 {
		goto b8
	}
	cq = b + 148
	fn = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dc = Fn26335(m, cq, fn, l1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ah = Fn26334(m, cq, fp, l1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if base.F64_ne(dc, float64(0)) != 0 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = -1
	fs = base.B2i32(uint32(ah) < 1000)
	if uint32(ah) < 1000 {
		goto ca
	}
	cr = 9
cb:
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if uint32(ah) < 1000 {
		goto cc
	}
	cs = 65810
cd:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cs
ce:
	ft = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ft
cf:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	iG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	ct = fu
	aD = fv
	aj = iG
	cu = fw
	goto b5
b8:
	iC = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(t))) = iF
	goto cf
b9:
	Fn23828(m, t, dc)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto ce
ca:
	cr = 2
	goto cb
cc:
	cs = ah<<16 | ah
	goto cd
b6:
	cv = base.I32_wrap_i64(aj)
	aK = float64(0)
	aE = F
	aF = base.I32_extend16_s(cv)
	aG = G
	aH = cv >> 16
	goto l
b7:
	j = b + 8
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ak
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(bc)
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = ak
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ak
	*(*uint16)(unsafe.Add(a, uint32(j)+56)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(j))) = 23908372
	Fn23546(m, j, aj)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cw = base.I32_extend16_s(ct)
	fA = m.G0
	bd = fA - 16
	m.G0 = bd
	fB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fB == 0 {
		goto F
	}
	fC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fD = Fn25721(m, fC, cw, b+16)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fF = Fn25721(m, fE, cw, b+40)
	a = m.M
	if (fD|fF)&255 != 0 {
		goto F
	}
	fG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fI = Fn25721(m, fG, fH, bd+12)
	a = m.M
F:
	m.G0 = bd + 16
	iQ = Fn23553(m, j)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = Fn23530(m, j)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cx = base.I32_extend16_s(cu)
	aK = iQ
	aE = F
	aF = cx
	aG = G
	aH = cx
	goto l
aH:
	fR = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = fR
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 0
	goto aI
aJ:
	gC = *(*int32)(unsafe.Add(a, uint32(bf)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	m.T0[gD].(func(*base.Module, int32))(m, bf)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto aK
aL:
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[82]))) = uint8(gM)
	goto b
aS:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+156))
	o = m.T0[gV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+64))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+68)))
	if cG != 1 {
		goto G
	}
	cH = 0
	if base.B2i32(bh != 3)&base.B2i32(cH < bh) == cH {
		goto cg
	}
ch:
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))) = uint8(gY)
	goto b
aM:
	cF = 1
	goto aR
aN:
	cD = gP
	goto aO
aP:
	cE = v + 186
	goto aQ
G:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+3484))
	if 11 <= bi {
		goto ci
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+3476))
	if 0 < g0 {
		goto cj
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)+1924))
	if uint32(cK) <= 65535 {
		goto ck
	}
cl:
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))) = uint8(g3)
	goto b
cg:
	gX = *(*int32)(unsafe.Add(a, uint32(o)+76))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(o)+72)))
	if cI < 0 {
		goto cm
	}
	cJ = cI >> 5
cn:
	if cJ == 1 {
		goto G
	}
	goto ch
cm:
	cJ = gX
	goto cn
ci:
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))) = uint8(gZ)
	goto b
cj:
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))) = uint8(g1)
	goto b
co:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+3464))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))) = uint16(cK)
	g4 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))) = uint8(g4)
	cO = 0
	if cG == cO {
		aI = cO
		goto m
	}
	if bh != 3 {
		aI = 0
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(o)+76))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(o)+72)))
	if bj < 0 {
		goto cp
	}
	cP = bj >> 5
cq:
	if cP == 0 {
		aI = 65535
		goto m
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if bj&2 != 0 {
		goto cr
	}
	cQ = g6
cs:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	aI = g7
m:
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = uint16(aI)
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+396))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(o)+392)))
	if bk < 0 {
		goto ct
	}
	cR = bk >> 5
cu:
	if cR != 0 {
		goto cv
	}
	cT = 65535
cw:
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))) = uint16(cT)
	cU = 127
	if uint32(cU) <= uint32(cN) {
		goto cx
	}
	cV = cN
cy:
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[89]))) = uint8(cV)
	cW = 0
	if cW < bi {
		goto cz
	}
	cX = cW
cA:
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[90]))) = uint8(cX)
	goto b
ck:
	g2 = *(*int32)(unsafe.Add(a, uint32(o)+396))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(o)+392)))
	if cL < 0 {
		goto cB
	}
	cM = cL >> 5
cC:
	if cM == 1 {
		goto co
	}
	goto cl
cB:
	cM = g2
	goto cC
cp:
	cP = g5
	goto cq
cr:
	cQ = o + 74
	goto cs
ct:
	cR = g8
	goto cu
cv:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+404))
	if bk&2 != 0 {
		goto cD
	}
	cS = g9
cE:
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	cT = ha
	goto cw
cD:
	cS = o + 394
	goto cE
cx:
	cV = cU
	goto cy
cz:
	cX = bi
	goto cA
aT:
	hb = *(*int32)(unsafe.Add(a, uint32(bl)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	m.T0[hc].(func(*base.Module, int32))(m, bl)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto aU
aV:
	he = *(*int32)(unsafe.Add(a, uint32(bm)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+4))
	m.T0[hf].(func(*base.Module, int32))(m, bm)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65554
	goto aY
aZ:
	c3 = l0 + 98
	if c2 == 0 {
		hl = 0
		*(*uint16)(unsafe.Add(a, uint32(c3))) = uint16(hl)
		goto B
	}
	Fn26900(m, c3, c2, 3)
	a = m.M
	hk = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(hk)
	goto B
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bn
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bo
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bp
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bq
	goto a7
}
func Fn27167(m *base.Module, l0 int32) {
	a := m.M
	var gh, aO, aP, gi, gj, gk, ct, b, d, bq, cu, gl, gm, gn, gp, A int32
	var gq, gr, gs, gt, aj, br, gu, I, gv, ak, cv, cw, bs, al, am, cx int32
	var cy, cz, gw, cA, gx, cB, J, gy, cC, gz, cD, K, gA, cE, bt, bu int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cF, cG int32
	var aQ, cH, an, gP, cI, gQ, bv, cJ, gR, bw, gS, gT, gU, cK, L, ao int32
	var u, bx, cL, by, cM, aR, cN, bz, cO, aS, cP, cQ, bA, cR, aT, cS int32
	var B, v, C, ap, gV, aU, aV, bB, bC, cT, bD, cU, cV, bE, aq, ar int32
	var as, U, V, W, aW, aX, cW, cX, bF, cY, cZ, c0, aY, aZ, gW, gX int32
	var gY, gZ, bG, g0, g1, g2, c1, g3, c2, g4, c3, g5, c4, g6, g7, g8 int32
	var D, g9, c5, c6, ha, hb, hc, c7, hd, he, hf, c8, hg, hh, hi, c9 int32
	var hj, hk, hl, da, hm, hn, ho, db, hp, hq, hr, hs, ht, dc, hu, hv int32
	var hw, hx, o, hy, hz, hA, hB, bH, hC, hD, hE, hF, dd, hG, hH, de int32
	var hI, hJ, df, hK, dg, hL, dh, hM, h, di, hN, dj, dk, dl, hO, f int32
	var dm, hP, hQ, bI, k, at, dn, do, dp, hR, dq, dr, hS, ds, X, hT int32
	var dt, bJ, hU, du, a0, hV, hW, dv, au, p, dw, dx, dy, dz, bK, w int32
	var dA, dB, dC, a1, dD, av, hX, dE, hY, bL, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, dF, ie, bM, ig, ih, ii, dG int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, dH, dI, dJ int32
	var dK, iw, r, ix, iy, a2, iz, dL, iA, iB, iC, bN, bO, dM, iD, iE int32
	var iF, dN, iG, iH, iI, g, iJ, dO, iK, iL, bP, l, aw, dP, dQ, dR int32
	var iM, dS, dT, iN, dU, Y, iO, dV, bQ, iP, dW, a3, iQ, iR, dX, ax int32
	var s, dY, dZ, d0, a4, bR, d1, iS, iT, iU, iV, d2, a5, iW, iX, bS int32
	var iY, iZ, i0, i1, bT, d3, Z, i2, i3, i4, d4, i5, bU, d5, a6, d6 int32
	var i6, i7, a7, i8, i9, ja, d7, d8, d9, x, ea, jb, j, bV, jc, jd int32
	var je, ay, c, eb, jf, ec, a8, aa, jg, ed, ee, bW, ef, eg, bX, eh int32
	var ei, bY, ej, N, ab, a9, ek, el, em, bZ, en, eo, b0, ba, ep, b1 int32
	var bb, bc, b2, eq, er, es, et, b3, eu, jh, ev, t, az, ew, ex, ey int32
	var ji, ez, eA, jj, eB, ac, jk, eC, b4, jl, eD, bd, jm, jn, eE, aA int32
	var O, eF, eG, jo, jp, eH, eI, eJ, aB, eK, q, b5, P, aC, eL, eM int32
	var jq, eN, ad, jr, eO, b6, js, eP, be, jt, ju, aD, n, jv, eQ, eR int32
	var eS, b7, eT, eU, eV, b8, eW, b9, eX, ca, eY, eZ, Q, ae, bf, e0 int32
	var e1, e2, cb, e3, e4, cc, bg, e5, cd, bh, bi, ce, e6, e7, e8, e9 int32
	var jw, fa, fb, fc, jx, jy, fd, fe, jz, E, ff, fg, cf, fh, fi, aE int32
	var fj, bj, aF, fk, cg, af, ch, jA, ci, fl, jB, fm, fn, jC, fo, cj int32
	var fp, jD, fq, fr, jE, jF, fs, ft, fu, jG, ck, cl, fv, jH, cm, aG int32
	var fw, fx, jI, jJ, fy, jK, fz, jL, jM, jN, jO, jP, jQ, jR, cn, fA int32
	var jS, R, fB, jT, fC, jU, e, y, aH, fD, fE, fF, jV, fG, fH, jW int32
	var fI, ag, jX, fJ, co, jY, fK, bk, jZ, j0, fL, aI, S, bl, cp, bm int32
	var fM, T, F, j1, cq, G, j2, fN, fO, fP, j3, fQ, fR, j4, fS, ah int32
	var j5, fT, cr, j6, fU, bn, j7, j8, fV, cs, aJ, H, j9, ka, fW, fX int32
	var fY, fZ, f0, ai, kb, bo, f1, f2, f3, kc, kd, bp, ke, kf, kg, f4 int32
	var f5, aK, kh, f6, ki, kj, aL, aM, kk, f7, f8, f9, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, ga int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, gb, aN, kP, kQ, kR int32
	var gc, i, gd, ge, gf, gg int32
	var z, kS, kT int64
	_, _ = gX, ig
	gh = m.G0
	aO = gh - 160
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aP
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if aP < gi {
		goto aq
	}
	ct = -1
ar:
	if ct != 0 {
		i = aO
		goto c
	}
	b = l0
	d = aO
	bq = l0 + 740
	cu = l0 + 724
	gl = l0 + 568
	gm = l0 + 228
as:
	gn = Fn27152(m, d+140, 4, b)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn != 0 {
		i = d
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if A <= 3 {
		goto at
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+147)))
	br = base.I32_extend8_s(aj)
	if uint32(A) < 30001 {
		goto P
	}
	switch aj - 65 {
	case 0, 3, 4, 13, 19, 21, 35, 51:
		goto P
	default:
	}
	Fn27168(m, b, br, A)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	i = d
c:
	m.G0 = i + 160
	return
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = aP + 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj+aP))))
	*(*uint8)(unsafe.Add(a, uint32(aO+147))) = uint8(gk)
	ct = 0
	goto ar
au:
	i = d
	goto c
a:
	return
at:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(d)+147)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gq
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	Fn27161(m, b, 8956628, d)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	Fn27042(m, b, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	i = d
	goto c
P:
	I = A - 4
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = I
	gv = *(*int32)(unsafe.Add(a, uint32(b)+648))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if gv-ak < I {
		goto av
	}
	switch aj - 65 {
	case 0:
		goto aw
	default:
	case 13:
		goto ax
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	switch gH {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		i = d
		goto c
	}
av:
	cv = ak + I
	cw = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if uint32(cv) <= uint32(bs) {
		bt = cw
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+640))
	am = cv - al
	cx = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if al < cx {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+644)) = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = 0
aC:
	if uint32(am) <= uint32(bs) {
		bt = cw
		goto B
	}
	cB = bs
aD:
	J = cB << 1
	if 0 < J {
		goto aE
	}
aF:
	if uint32(J) < uint32(am) {
		goto C
	}
	if J <= 0 {
		goto C
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+632))
	cC = Fn27980(m, gy, J)
	a = m.M
	if cC == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cC
	bu = 0
Q:
	if bu == 0 {
		i = d
		goto c
	}
	Fn27081(m, b)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	Fn27042(m, b, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	i = d
	goto c
B:
	bu = bt
	goto Q
aA:
	if al <= 0 {
		goto aC
	}
	cy = cx - al
	if cy != 0 {
		goto aG
	}
aH:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+648))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gw - cA
	gx = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gx - cA
	goto aB
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+632))
	base.MemoryCopy(m, cz, al+cz, cy)
	goto aH
aE:
	if uint32(J) < uint32(am) {
		cB = J
		goto aD
	}
	goto aF
C:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+636))
	cD = gz
aI:
	K = cD - -8192
	if 0 < K {
		goto aJ
	}
aK:
	if uint32(K) < uint32(am) {
		goto D
	}
	if K <= 0 {
		goto D
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+632))
	cE = Fn27980(m, gA, K)
	a = m.M
	if cE == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cE
	bu = 0
	goto Q
aJ:
	if uint32(K) < uint32(am) {
		cD = K
		goto aI
	}
	goto aK
D:
	Fn27193(m, b+724, 9314277)
	a = m.M
	bt = -1
	goto B
b:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+644))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+640))
	kF = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if ga == kE+kF+5 {
		goto aL
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if kI == 1 {
		goto aM
	}
aN:
	kK = int32(*(*int8)(unsafe.Add(a, uint32(d)+147)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kK
	Fn27161(m, b, 9282714, d+16)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	kN = *(*int32)(unsafe.Add(a, uint32(d)+140))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+640))
	gb = kN + kO + 5
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gb
	aN = gb
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = aN
	kP = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if aN < kP {
		goto aP
	}
	gc = -1
aQ:
	if gc == 0 {
		goto as
	}
	goto au
ax:
	gF = Fn27170(m, b, 0)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF == 0 {
		goto b
	}
	i = d
	goto c
aw:
	gD = Fn27169(m, b)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD == 0 {
		goto b
	}
	i = d
	goto c
az:
	switch aj - 49 {
	case 0:
		goto aR
	case 1, 50:
		goto b
	case 2:
		goto aS
	default:
	case 18:
		goto aT
	case 19:
		goto aU
	case 20:
		goto aV
	case 22:
		goto aW
	case 23:
		goto aX
	case 24:
		goto aY
	case 26:
		goto aZ
	case 34:
		goto a0
	case 35:
		goto a1
	case 38:
		goto a2
	case 41:
		goto a3
	case 51:
		goto a4
	case 61:
		goto a5
	case 67:
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = br
	Fn27161(m, b, 9282582, d+32)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	kC = *(*int32)(unsafe.Add(a, uint32(b)+644))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = kC + kD
	goto b
ay:
	switch aj - 69 {
	case 0:
		goto a7
	default:
	case 14:
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = br
	Fn27078(m, gm, 8834861, d+128)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+644))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gN + gO
	goto b
a8:
	gK = Fn27171(m, b)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		goto b
	}
	i = d
	goto c
a7:
	gI = Fn27170(m, b, 0)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI == 0 {
		goto b
	}
	i = d
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ak + I
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ak + I
	goto b
a2:
	ky = Fn27172(m, b, 8)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 6
	goto b
aX:
	kw = Fn27172(m, b, 3)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if kw != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 5
	goto b
aW:
	ku = Fn27172(m, b, 4)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 4
	goto b
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if bT != 0 {
		goto a9
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if kp != 0 {
		goto E
	}
ba:
	Fn27161(m, b, 9237852, 0)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b)+644))
	kt = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ks + kt
	goto b
a6:
	g = Fn27073(m, b, 1)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if g == 0 {
		goto bb
	}
	dO = g + 20
	iK = Fn27152(m, dO, 2, b)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK != 0 {
		a5 = 8848295
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 0 < bP {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g
	goto b
a5:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dM == 0 {
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dM)))
	if iD != 3 {
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if iE != 0 {
		goto G
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if iF != 0 {
		goto G
	}
	dN = Fn27073(m, b, 1)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dN
	if dN != 0 {
		goto G
	}
	Fn27161(m, b, 8397341, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
a1:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if hJ == 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ak + I
	goto b
aZ:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if dc != 0 {
		goto bg
	}
bh:
	hu = Fn27152(m, gl, 4, b)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu != 0 {
		i = d
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+640))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+644))
	o = A + (hw - hx) + 1
	if o == 4 {
		goto R
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if hy == 196608 {
		goto bi
	}
	if o <= 3 {
		goto bj
	}
	if uint32(o) < 257 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = o
	Fn27161(m, b, 9231209, d+80)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
H:
	Fn27081(m, b)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	Fn27042(m, b, 1)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	goto b
a0:
	hs = Fn27171(m, b)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		goto b
	}
	i = d
	goto c
aS:
	da = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if da == 0 {
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(da)))
	if hm != 5 {
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if hn != 0 {
		goto I
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if ho != 0 {
		goto I
	}
	db = Fn27073(m, b, 1)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = db
	if db != 0 {
		goto I
	}
	Fn27161(m, b, 8397341, 0)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
aR:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c8 == 0 {
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if hg != 2 {
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if hh != 0 {
		goto J
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if hi != 0 {
		goto J
	}
	c9 = Fn27073(m, b, 1)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = c9
	if c9 != 0 {
		goto J
	}
	Fn27161(m, b, 8397341, 0)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
aY:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if hb != 0 {
		goto K
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if hc != 0 {
		goto K
	}
	c7 = Fn27073(m, b, 0)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = c7
	if c7 != 0 {
		goto K
	}
	Fn27161(m, b, 8397341, 0)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
a3:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+644))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+648))
	if bG < g0 {
		goto bk
	}
	c1 = -1
bl:
	if c1 != 0 {
		i = d
		goto c
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+156)))
	c2 = (g3 - 69) & 255
	if uint32(c2) < 16 {
		goto bm
	}
	c3 = 4
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c3
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if g5 != 0 {
		goto bo
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if D == 0 {
		goto S
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if g9 == 4 {
		goto S
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c5
	if c5 == 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if c6 != 0 {
		goto br
	}
bs:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = D
S:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	goto b
aV:
	gY = Fn27170(m, b, 1)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY != 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
aT:
	cF = -1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+648))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if cG <= aQ {
		bv = cF
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+632))
	an = 0
bt:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(an+(cH+aQ)))))
	if gP != 0 {
		goto bu
	}
	Fn27189(m, bq)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+644))
	Fn27194(m, bq, cH+gQ, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = an + aQ + 1
	bv = 0
T:
	if bv != 0 {
		i = d
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if cJ != 0 {
		L = cJ
		goto U
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if gR != 0 {
		goto V
	}
	bw = Fn27073(m, b, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bw
	if bw != 0 {
		L = bw
		goto U
	}
	Fn27161(m, b, 8397341, 0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if cK == 0 {
		goto V
	}
	L = cK
U:
	ao = L + 32
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	bx = 63
	if (ao^u)&3 != 0 {
		goto bv
	}
	if u&3 == 0 {
		goto bw
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cL)
	if cL == 0 {
		goto bx
	}
	by = L + 33
	cM = 62
	aR = u + 1
	if aR&3 == 0 {
		B = by
		v = aR
		C = cM
		ap = 1
		goto k
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cN)
	if cN == 0 {
		U = by
		V = aR
		W = cM
		goto f
	}
	bz = L + 34
	cO = 61
	aS = u + 2
	if aS&3 == 0 {
		B = bz
		v = aS
		C = cO
		ap = 1
		goto k
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(cP)
	if cP == 0 {
		U = bz
		V = aS
		W = cO
		goto f
	}
	cQ = 3
	bA = L + 35
	cR = 60
	aT = u + cQ
	if aT&cQ == 0 {
		B = bA
		v = aT
		C = cR
		ap = 1
		goto k
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(cS)
	if cS == 0 {
		U = bA
		V = aT
		W = cR
		goto f
	}
	B = L + 36
	v = u + 4
	C = 59
	ap = 1
k:
	if ap == 0 {
		aY = B
		aZ = v
		goto L
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gV == 0 {
		aq = B
		ar = v
		as = C
		goto M
	}
	if uint32(C) < 4 {
		aq = B
		ar = v
		as = C
		goto M
	}
	aU = B
	aV = v
	bB = C
by:
	bC = *(*int32)(unsafe.Add(a, uint32(aV)))
	cT = -2139062144
	if (16843008-bC|bC)&cT != cT {
		U = aU
		V = aV
		W = bB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC
	bD = 4
	cU = aU + bD
	cV = aV + bD
	bE = bB - bD
	if 3 < uint32(bE) {
		aU = cU
		aV = cV
		bB = bE
		goto by
	}
	aq = cU
	ar = cV
	as = bE
M:
	if as == 0 {
		aY = aq
		aZ = ar
		goto L
	}
	U = aq
	V = ar
	W = as
f:
	aW = U
	aX = V
	cW = W
bz:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cX)
	if cX == 0 {
		aY = aW
		aZ = aX
		goto L
	}
	bF = 1
	cY = aW + bF
	cZ = aX + bF
	c0 = cW - bF
	if c0 != 0 {
		aW = cY
		aX = cZ
		cW = c0
		goto bz
	}
	aY = cY
	aZ = cZ
L:
	gW = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(gW)
	gX = Fn27955(m, aZ)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	goto b
bu:
	cI = an + 1
	if cG-aQ != cI {
		an = cI
		goto bt
	}
	bv = cF
	goto T
bv:
	aq = ao
	ar = u
	as = bx
	goto M
bw:
	B = ao
	v = u
	C = bx
	ap = 1
	goto k
bx:
	U = ao
	V = u
	W = bx
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = bG + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+bG))))
	*(*uint8)(unsafe.Add(a, uint32(d+156))) = uint8(g2)
	c1 = 0
	goto bl
bm:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[91]))))
	c3 = g4
	goto bn
bo:
	c4 = Fn27073(m, b, 10)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = c4
	if c4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = 1
		goto b
	}
	Fn27161(m, b, 8397341, 0)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto b
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	goto bq
br:
	Fn27978(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	goto bs
bg:
	Fn27978(m, dc)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = 0
	goto bh
bA:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+648))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if uint32(o) <= uint32(hF-dd) {
		goto bB
	}
	de = -1
bC:
	if de != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = o
	goto b
R:
	bH = Fn27977(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = bH
	if bH != 0 {
		goto bA
	}
	Fn27161(m, b, 8397341, 0)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto H
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o
	Fn27161(m, b, 9231406, d+48)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	goto H
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = o
	Fn27161(m, b, 9231308, d - -64)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto H
bB:
	if o != 0 {
		goto bE
	}
bF:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hH + o
	de = 0
	goto bC
bE:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+632))
	base.MemoryCopy(m, bH, hG+dd, o)
	goto bF
bD:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+576))
	Fn27978(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	i = d
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 2
	i = d
	goto c
X:
	dh = 0
	hM = m.G0
	h = hM - 32
	m.G0 = h
	di = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if di == dh {
		goto Y
	}
	hN = *(*int32)(unsafe.Add(a, uint32(di)))
	if hN == 3 {
		goto Y
	}
	dk = 2
bG:
	dl = Fn27073(m, b, dk)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if dl != 0 {
		f = dl
		goto Z
	}
	a2 = dh
aa:
	Fn27080(m, b)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if a2 != 0 {
		goto bH
	}
	dL = 8471716
bI:
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	Fn27192(m, b+724, 9313814, h)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+640))
	bN = I + iC + 5
	bO = 644
ab:
	*(*int32)(unsafe.Add(a, uint32(b+bO))) = bN
bJ:
	m.G0 = h + 32
	goto b
bK:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dg == 0 {
		goto W
	}
	hL = *(*int32)(unsafe.Add(a, uint32(dg)))
	if hL != 3 {
		goto W
	}
	goto X
be:
	df = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if df == 0 {
		goto X
	}
	hK = *(*int32)(unsafe.Add(a, uint32(df)+28))
	if hK != 7 {
		goto bK
	}
	goto bf
Z:
	dm = f + 4
	hP = Fn27152(m, dm, 2, b)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if hP != 0 {
		goto bL
	}
	bI = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 0 < bI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f
	dI = 2
	dJ = 260
	dK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dK == 0 {
		bN = dI
		bO = dJ
		goto ab
	}
	iw = *(*int32)(unsafe.Add(a, uint32(dK)))
	if iw != 3 {
		goto bJ
	}
	bN = dI
	bO = dJ
	goto ab
Y:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dj != 0 {
		f = dj
		goto Z
	}
	dk = 1
	goto bG
d:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if f == ix {
		a2 = r
		goto aa
	}
	Fn27076(m, f)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	a2 = r
	goto aa
bL:
	r = 8848328
	goto d
bM:
	k = bI * 28
	at = 0
	if f == at {
		au = at
		goto l
	}
	if k == 0 {
		goto bO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+148))
	do = base.I32_rem_s(dn, int32(8))
	if do == 0 {
		goto bP
	}
	dp = 8 - do
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = dp + dn
	hR = *(*int32)(unsafe.Add(a, uint32(f)+152))
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = hR - dp
bP:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if uint32(k) <= uint32(dq) {
		goto bQ
	}
	if 1024 <= uint32(k) {
		goto bR
	}
	a0 = Fn27977(m, 2048)
	a = m.M
	if a0 == 0 {
		au = at
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = hW + 2048
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = 2040 - k
	dv = 8
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = dv + k
	au = dv + a0
l:
	p = au
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	if p == 0 {
		goto bS
	}
	if 1024 < uint32(k) {
		goto ac
	}
	if p&3 != 0 {
		goto ac
	}
	if k == 0 {
		goto n
	}
	dw = p + k
	dx = p + 4
	if uint32(dx) < uint32(dw) {
		goto bT
	}
	dy = dx
bU:
	dz = (p^-1+dy)&-4 + 4
	if dz == 0 {
		goto n
	}
	base.MemoryFill(m, p, int32(0), dz)
n:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 1
	bK = b + 740
	w = 0
	dA = bI
bV:
	dB = -1
	dC = *(*int32)(unsafe.Add(a, uint32(b)+648))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if dC <= a1 {
		bL = dB
		goto ad
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+632))
	av = 0
bW:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(av+(dD+a1)))))
	if hX != 0 {
		goto bX
	}
	Fn27189(m, bK)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+644))
	Fn27194(m, bK, dD+hY, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = av + a1 + 1
	bL = 0
ad:
	if bL != 0 {
		goto bY
	}
	hZ = Fn27152(m, h+28, 4, b)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ != 0 {
		goto bZ
	}
	h1 = Fn27152(m, h+24, 2, b)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 != 0 {
		goto b0
	}
	h3 = Fn27152(m, h+20, 4, b)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 != 0 {
		goto b1
	}
	h5 = Fn27152(m, h+16, 2, b)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if h5 != 0 {
		goto b2
	}
	h7 = Fn27152(m, h+12, 4, b)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if h7 != 0 {
		goto b3
	}
	h9 = Fn27152(m, h+8, 2, b)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 != 0 {
		goto b4
	}
	ib = int32(*(*int16)(unsafe.Add(a, uint32(h)+24)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ib
	ic = int32(*(*int16)(unsafe.Add(a, uint32(h)+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ic
	id = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = id
	dF = *(*int32)(unsafe.Add(a, uint32(bK)))
	ie = Fn27955(m, dF)
	a = m.M
	bM = Fn27074(m, f, ie+1, 0)
	a = m.M
	if bM != 0 {
		goto b5
	}
b6:
	ih = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ih+w))) = bM
	ii = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dG = ii + w
	ij = *(*int32)(unsafe.Add(a, uint32(dG)))
	if ij == 0 {
		goto b7
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(dG+4))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(f)+8))
	im = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(il+w+8))) = im
	in = *(*int32)(unsafe.Add(a, uint32(f)+8))
	io = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(in+w+12))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(ip+w+16))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(f)+8))
	is = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(ir+w+20))) = is
	it = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(it+w+24))) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iv != 1 {
		goto b8
	}
b9:
	dH = dA - 1
	if dH != 0 {
		w = w + 28
		dA = dH
		goto bV
	}
	goto bN
bO:
	p = f + 140
	goto m
bQ:
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = dq - k
	dr = *(*int32)(unsafe.Add(a, uint32(f)+148))
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = dr + k
	hS = *(*int32)(unsafe.Add(a, uint32(f)+144))
	p = dr + hS
	goto m
bR:
	if 4294967287 < uint32(k) {
		au = at
		goto l
	}
	ds = k + 8
	X = Fn27977(m, ds)
	a = m.M
	if X == 0 {
		au = at
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = hT + ds
	dt = X + 8
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if bJ == 0 {
		du = 0
		*(*int32)(unsafe.Add(a, uint32(f)+152)) = du
		*(*int32)(unsafe.Add(a, uint32(f)+144)) = X
		*(*int32)(unsafe.Add(a, uint32(X))) = du
		p = dt
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	*(*int32)(unsafe.Add(a, uint32(bJ))) = X
	p = dt
	goto m
bS:
	r = 0
	goto d
ac:
	if k == 0 {
		goto n
	}
	base.MemoryFill(m, p, int32(0), k)
	goto n
bT:
	dy = dw
	goto bU
bX:
	dE = av + 1
	if dC-a1 != dE {
		av = dE
		goto bW
	}
	bL = dB
	goto ad
bY:
	r = 8848328
	goto d
bZ:
	r = 8848328
	goto d
b0:
	r = 8848328
	goto d
b1:
	r = 8848328
	goto d
b2:
	r = 8848328
	goto d
b3:
	r = 8848328
	goto d
b4:
	r = 8848328
	goto d
b5:
	ig = Fn27949(m, bM, dF)
	a = m.M
	goto b6
b7:
	r = 0
	goto d
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 0
	goto b9
bH:
	dL = a2
	goto bI
N:
	Fn27080(m, b)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bS
	Fn27192(m, cu, 9313814, d+96)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = A + i1 + 1
	goto b
bb:
	bS = 8397341
	goto N
F:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if g == iW {
		bS = a5
		goto N
	}
	Fn27076(m, g)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	bS = a5
	goto N
ca:
	a5 = 8848295
	goto F
bc:
	l = bP << 2
	aw = 0
	if g == aw {
		ax = aw
		goto o
	}
	if l == 0 {
		goto cb
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+148))
	dQ = base.I32_rem_s(dP, int32(8))
	if dQ == 0 {
		goto cc
	}
	dR = 8 - dQ
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = dR + dP
	iM = *(*int32)(unsafe.Add(a, uint32(g)+152))
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = iM - dR
cc:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+152))
	if uint32(l) <= uint32(dS) {
		goto cd
	}
	if 1024 <= uint32(l) {
		goto ce
	}
	a3 = Fn27977(m, 2048)
	a = m.M
	if a3 == 0 {
		ax = aw
		goto o
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = iR + 2048
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = 2040 - l
	dX = 8
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = dX + l
	ax = dX + a3
o:
	s = ax
p:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	if s == 0 {
		a5 = 8397341
		goto F
	}
	if 1024 < uint32(l) {
		a4 = l
		goto ae
	}
	if s&3 != 0 {
		a4 = l
		goto ae
	}
	if l == 0 {
		goto af
	}
	dY = s + l
	dZ = s + 4
	if uint32(dZ) < uint32(dY) {
		goto cf
	}
	d0 = dZ
cg:
	a4 = (s^-1+d0)&-4 + 4
ae:
	if a4 == 0 {
		goto af
	}
	base.MemoryFill(m, s, int32(0), a4)
af:
	bR = 0
	d1 = bP
ch:
	iS = Fn27152(m, d+156, 4, b)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if iS != 0 {
		goto ca
	}
	iU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	iV = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(iU+bR))) = iV
	d2 = d1 - 1
	if d2 != 0 {
		bR = bR + 4
		d1 = d2
		goto ch
	}
	goto bd
cb:
	s = g + 140
	goto p
cd:
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = dS - l
	dT = *(*int32)(unsafe.Add(a, uint32(g)+148))
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = dT + l
	iN = *(*int32)(unsafe.Add(a, uint32(g)+144))
	s = dT + iN
	goto p
ce:
	if 4294967287 < uint32(l) {
		ax = aw
		goto o
	}
	dU = l + 8
	Y = Fn27977(m, dU)
	a = m.M
	if Y == 0 {
		ax = aw
		goto o
	}
	iO = *(*int32)(unsafe.Add(a, uint32(g)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = iO + dU
	dV = Y + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if bQ == 0 {
		dW = 0
		*(*int32)(unsafe.Add(a, uint32(g)+152)) = dW
		*(*int32)(unsafe.Add(a, uint32(g)+144)) = Y
		*(*int32)(unsafe.Add(a, uint32(Y))) = dW
		s = dV
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = iP
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Y
	s = dV
	goto p
cf:
	d0 = dY
	goto cg
a9:
	d3 = *(*int32)(unsafe.Add(a, uint32(bT)+28))
	switch d3 - 2 {
	case 0, 10:
		goto ci
	default:
	}
	if d3 == 7 {
		goto E
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(b)+684)))
	if ko&1 == 0 {
		goto ba
	}
	goto E
ci:
	Z = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	i2 = Fn27152(m, d+152, 2, b)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 != 0 {
		goto cj
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if Z != i4 {
		goto ck
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	if i5 < Z {
		goto cl
	}
	d5 = d4
cm:
	if 0 < Z {
		goto cn
	}
co:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = x
	ea = d + 156
	jb = *(*int32)(unsafe.Add(a, uint32(b)+672))
	j = *(*int32)(unsafe.Add(a, uint32(b)+680))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if jc != 1 {
		e = j
		goto ag
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if jd != 0 {
		e = j
		goto ag
	}
	je = m.G0
	ay = je - 16
	m.G0 = ay
	if j == 0 {
		R = x
		goto O
	}
	c = Fn27977(m, 160)
	a = m.M
	if c == 0 {
		R = x
		goto O
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = z
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eb
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+133)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 687194767360
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = z
	jf = *(*int32)(unsafe.Add(a, uint32(j)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jf
	ec = 32
	a8 = c + ec
	aa = j + ec
	if (aa^a8)&3 != 0 {
		goto cp
	}
	if aa&3 == 0 {
		N = aa
		ab = a8
		goto q
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(ed)
	if ed == 0 {
		goto g
	}
	gd = 33
	ee = c + gd
	bW = j + gd
	if bW&3 == 0 {
		goto cq
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	*(*uint8)(unsafe.Add(a, uint32(ee))) = uint8(ef)
	if ef == 0 {
		goto g
	}
	ge = 34
	eg = c + ge
	bX = j + ge
	if bX&3 == 0 {
		goto cr
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(eh)
	if eh == 0 {
		goto g
	}
	gf = 35
	ei = c + gf
	bY = j + gf
	if bY&3 == 0 {
		goto cs
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	*(*uint8)(unsafe.Add(a, uint32(ei))) = uint8(ej)
	if ej == 0 {
		goto g
	}
	gg = 36
	N = j + gg
	ab = c + gg
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ek = -2139062144
	if (16843008-a9|a9)&ek != ek {
		b1 = N
		bb = a9
		bc = ab
		goto ah
	}
	el = N
	em = a9
	bZ = ab
ct:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em
	en = 4
	eo = bZ + en
	b0 = el + en
	ba = *(*int32)(unsafe.Add(a, uint32(b0)))
	ep = -2139062144
	if (16843008-ba|ba)&ep == ep {
		el = b0
		em = ba
		bZ = eo
		goto ct
	}
	b1 = b0
	bb = ba
	bc = eo
ah:
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bb)
	if bb&255 == 0 {
		goto g
	}
	b2 = b1 + 1
	eq = bc
cu:
	er = 1
	es = eq + er
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(et)
	if et != 0 {
		b2 = b2 + er
		eq = es
		goto cu
	}
g:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c == 0 {
		E = x
		goto e
	}
	if c == 25521520 {
		E = x
		goto e
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < jh {
		E = x
		goto e
	}
	ev = 1
	if b3 <= 0 {
		E = ev
		goto e
	}
	if eu == 0 {
		E = ev
		goto e
	}
	t = b3 * 28
	az = 0
	if c == az {
		aA = az
		goto r
	}
	if t == 0 {
		goto cv
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ex = base.I32_rem_s(ew, int32(8))
	if ex == 0 {
		goto cw
	}
	ey = 8 - ex
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ey + ew
	ji = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ji - ey
cw:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(t) <= uint32(ez) {
		goto cx
	}
	if 1024 <= uint32(t) {
		goto cy
	}
	bd = Fn27977(m, 2048)
	a = m.M
	if bd == 0 {
		aA = az
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jn + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 2040 - t
	eE = 8
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eE + t
	aA = eE + bd
r:
	O = aA
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	eF = 0
	if O == eF {
		E = eF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	if t != 0 {
		goto cz
	}
cA:
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eG
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jo <= 0 {
		E = eG
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eH = 0
	eI = jp
	eJ = eH
	aB = eH
cB:
	eK = eI + aB
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	if q != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = c + 140
cD:
	fa = 0
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fc = fb + aB
	jx = *(*int32)(unsafe.Add(a, uint32(fc)))
	if jx == fa {
		ff = fa
		goto cE
	}
	jy = *(*int32)(unsafe.Add(a, uint32(fc+12)))
	if jy == 0 {
		goto cF
	}
cG:
	fd = 1
	fe = eJ + fd
	jz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fe < jz {
		eI = fb
		eJ = fe
		aB = aB + 28
		goto cB
	}
	E = fd
e:
	ff = E
cE:
	if ff == 0 {
		goto ai
	}
	fg = c + 100
	kS = *(*int64)(unsafe.Add(a, uint32(j)+108))
	*(*int64)(unsafe.Add(a, uint32(fg)+8)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(j)+100))
	*(*int64)(unsafe.Add(a, uint32(fg))) = kT
	cf = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if 0 < cf {
		goto cH
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cm = jH
cI:
	if 0 < cm {
		goto cJ
	}
cK:
	R = c
O:
	m.G0 = ay + 16
	fB = 0
	if R == fB {
		aM = fB
		goto t
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	if jT != 0 {
		goto cL
	}
	fC = 12
cM:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = fC
	jU = *(*int32)(unsafe.Add(a, uint32(b)+680))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = R
	e = R
ag:
	y = bV << 3
	aH = 0
	if e == aH {
		aI = aH
		goto u
	}
	if y == 0 {
		goto cN
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+148))
	fE = base.I32_rem_s(fD, int32(8))
	if fE == 0 {
		goto cO
	}
	fF = 8 - fE
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fF + fD
	jV = *(*int32)(unsafe.Add(a, uint32(e)+152))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = jV - fF
cO:
	fG = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if uint32(y) <= uint32(fG) {
		goto cP
	}
	if 1024 <= uint32(y) {
		goto cQ
	}
	bk = Fn27977(m, 2048)
	a = m.M
	if bk == 0 {
		aI = aH
		goto u
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bk
	*(*int32)(unsafe.Add(a, uint32(bk))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = j0 + 2048
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = 2040 - y
	fL = 8
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fL + y
	aI = fL + bk
u:
	S = aI
v:
	if S == 0 {
		aL = x
		goto h
	}
	if 0 < bV {
		goto cR
	}
cS:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f0 < ai {
		goto cT
	}
	if ai <= 1073741823 {
		goto cU
	}
	if ai != 2147483647 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = 8547405
	aM = 0
t:
	if aM != 0 {
		goto b
	}
i:
	Fn27080(m, b)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if f7 == 0 {
		goto cV
	}
	f9 = f7
cW:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = f9
	Fn27192(m, cu, 9313814, d+112)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	Fn27081(m, b)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+640))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = A + kn + 1
	goto b
cj:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8848399
	goto i
ck:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8848361
	goto i
cl:
	bU = Fn27980(m, d4, Z<<3)
	a = m.M
	if bU != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+676)) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = bU
		d5 = bU
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 0
	goto i
cn:
	a6 = d5
	d6 = Z
cX:
	i6 = Fn27152(m, d+148, 4, b)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	if i6 != 0 {
		goto cY
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+644))
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = i8 + i9
	if a7 <= 0 {
		goto ak
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+648))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if uint32(a7) <= uint32(ja-d7) {
		goto cZ
	}
	d8 = -1
c0:
	if d8 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8848399
	goto i
cY:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = 8848399
	goto i
ak:
	d9 = d6 - 1
	if d9 != 0 {
		a6 = a6 + 8
		d6 = d9
		goto cX
	}
	goto co
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = a7 + d7
	d8 = 0
	goto c0
cp:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b1 = aa
	bb = jg
	bc = a8
	goto ah
cq:
	N = bW
	ab = ee
	goto q
cr:
	N = bX
	ab = eg
	goto q
cs:
	N = bY
	ab = ei
	goto q
ai:
	Fn27076(m, c)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	R = 0
	goto O
cv:
	O = c + 140
	goto s
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ez - t
	eA = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eA + t
	jj = *(*int32)(unsafe.Add(a, uint32(c)+144))
	O = eA + jj
	goto s
cy:
	if 4294967287 < uint32(t) {
		aA = az
		goto r
	}
	eB = t + 8
	ac = Fn27977(m, eB)
	a = m.M
	if ac == 0 {
		aA = az
		goto r
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jk + eB
	eC = ac + 8
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if b4 == 0 {
		eD = 0
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = eD
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = ac
		*(*int32)(unsafe.Add(a, uint32(ac))) = eD
		O = eC
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = jl
	*(*int32)(unsafe.Add(a, uint32(b4))) = ac
	O = eC
	goto s
cz:
	base.MemoryCopy(m, O, eu, t)
	goto cA
cC:
	b5 = Fn27955(m, q)
	a = m.M
	P = b5 + 1
	aC = 0
	if c == aC {
		aD = aC
		goto w
	}
	if P == 0 {
		goto c1
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(P) <= uint32(eL) {
		goto c2
	}
	if 1024 <= uint32(P) {
		goto c3
	}
	be = Fn27977(m, 2048)
	a = m.M
	if be == 0 {
		aD = aC
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = be
	*(*int32)(unsafe.Add(a, uint32(be))) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ju + 2048
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 2044 - P
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = b5 + 5
	aD = 4 + be
w:
	n = aD
x:
	if n != 0 {
		goto c4
	}
c5:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(jw+aB))) = n
	goto cD
c1:
	n = c + 140
	goto x
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eL - P
	eM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = eM + P
	jq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	n = eM + jq
	goto x
c3:
	if 4294967287 < uint32(P) {
		aD = aC
		goto w
	}
	eN = b5 + 9
	ad = Fn27977(m, eN)
	a = m.M
	if ad == 0 {
		aD = aC
		goto w
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = jr + eN
	eO = ad + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if b6 == 0 {
		eP = 0
		*(*int32)(unsafe.Add(a, uint32(c)+152)) = eP
		*(*int32)(unsafe.Add(a, uint32(c)+144)) = ad
		*(*int32)(unsafe.Add(a, uint32(ad))) = eP
		n = eO
		goto x
	}
	js = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = js
	*(*int32)(unsafe.Add(a, uint32(b6))) = ad
	n = eO
	goto x
c4:
	if (q^n)&3 != 0 {
		goto c6
	}
	if q&3 == 0 {
		Q = q
		ae = n
		goto y
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eQ)
	if eQ == 0 {
		goto j
	}
	eR = 1
	eS = n + eR
	b7 = q + eR
	if b7&3 == 0 {
		goto c7
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(eS))) = uint8(eT)
	if eT == 0 {
		goto j
	}
	eU = 2
	eV = n + eU
	b8 = q + eU
	if b8&3 == 0 {
		goto c8
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(eW)
	if eW == 0 {
		goto j
	}
	b9 = 3
	eX = n + b9
	ca = q + b9
	if ca&b9 == 0 {
		goto c9
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(eY)
	if eY == 0 {
		goto j
	}
	eZ = 4
	Q = q + eZ
	ae = n + eZ
y:
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	e0 = -2139062144
	if (16843008-bf|bf)&e0 != e0 {
		cd = Q
		bh = bf
		bi = ae
		goto al
	}
	e1 = Q
	e2 = bf
	cb = ae
da:
	*(*int32)(unsafe.Add(a, uint32(cb))) = e2
	e3 = 4
	e4 = cb + e3
	cc = e1 + e3
	bg = *(*int32)(unsafe.Add(a, uint32(cc)))
	e5 = -2139062144
	if (16843008-bg|bg)&e5 == e5 {
		e1 = cc
		e2 = bg
		cb = e4
		goto da
	}
	cd = cc
	bh = bg
	bi = e4
al:
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bh)
	if bh&255 == 0 {
		goto j
	}
	ce = cd + 1
	e6 = bi
db:
	e7 = 1
	e8 = e6 + e7
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(e9)
	if e9 != 0 {
		ce = ce + e7
		e6 = e8
		goto db
	}
j:
	goto c5
c6:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cd = q
	bh = jv
	bi = n
	goto al
c7:
	Q = b7
	ae = eS
	goto y
c8:
	Q = b8
	ae = eV
	goto y
c9:
	Q = ca
	ae = eX
	goto y
cF:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	goto cG
cH:
	fh = *(*int32)(unsafe.Add(a, uint32(j)+116))
	fi = c + 156
	aE = 0
	if fh == aE {
		ck = aE
		goto am
	}
	fj = cf * 20
	bj = Fn27977(m, fj)
	a = m.M
	if bj == 0 {
		ck = aE
		goto am
	}
	aF = aE
	fk = fj
	cg = aE
dc:
	af = aF + bj
	ch = fh + aF
	jA = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(af))) = jA
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(af+16))) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(af+12))) = ci
	fl = 8
	jB = *(*int32)(unsafe.Add(a, uint32(ch+fl)))
	*(*int32)(unsafe.Add(a, uint32(af+fl))) = jB
	fm = 4
	fn = ch + fm
	jC = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = Fn27951(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af+fm))) = fo
	if fo == ci {
		goto dd
	}
	jE = *(*int32)(unsafe.Add(a, uint32(fn)))
	jF = Fn27955(m, jE)
	a = m.M
	fs = 1
	ft = jF + fk + fs
	fu = cg + fs
	if cf != fu {
		aF = aF + 20
		fk = ft
		cg = fu
		goto dc
	}
	jG = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = jG + ft
	ck = bj
am:
	cl = ck
de:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = cl
	if cl == 0 {
		goto ai
	}
	fv = *(*int32)(unsafe.Add(a, uint32(j)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = fv
	cm = fv
	goto cI
dd:
	if aF != 0 {
		goto df
	}
dg:
	Fn27978(m, bj)
	a = m.M
	cl = 0
	goto de
df:
	cj = af - 16
	fp = cg + 1
dh:
	jD = *(*int32)(unsafe.Add(a, uint32(cj)))
	Fn27978(m, jD)
	a = m.M
	fq = 1
	fr = fp - fq
	if fq < fr {
		cj = cj - 20
		fp = fr
		goto dh
	}
	goto dg
cJ:
	aG = 16
	fw = cm
	fx = x
di:
	jI = *(*int32)(unsafe.Add(a, uint32(j)+116))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI+aG))))
	if jJ == 1 {
		goto dj
	}
	cn = fw
dk:
	fA = fx + 1
	if fA < cn {
		aG = aG + 20
		fw = cn
		fx = fA
		goto di
	}
	goto cK
dj:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = c
	fy = 8
	jK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	fz = jK + aG
	jL = *(*int32)(unsafe.Add(a, uint32(fz-fy)))
	jM = *(*int32)(unsafe.Add(a, uint32(fz-16)))
	jN = m.T0[jM].(func(*base.Module, int32, int32, int32) int32)(m, 4, ay+fy, jL)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if jN != 0 {
		goto dl
	}
dm:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cn = jR
	goto dk
dl:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(jP+aG))) = uint8(jQ)
	goto dm
cL:
	fC = 9
	goto cM
aj:
	*(*int32)(unsafe.Add(a, uint32(ea))) = 8424047
	aM = 0
	goto t
h:
	aM = aL
	goto t
cN:
	S = e + 140
	goto v
cP:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = fG - y
	fH = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fH + y
	jW = *(*int32)(unsafe.Add(a, uint32(e)+144))
	S = fH + jW
	goto v
cQ:
	if 4294967287 < uint32(y) {
		aI = aH
		goto u
	}
	fI = y + 8
	ag = Fn27977(m, fI)
	a = m.M
	if ag == 0 {
		aI = aH
		goto u
	}
	jX = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = jX + fI
	fJ = ag + 8
	co = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if co == 0 {
		fK = 0
		*(*int32)(unsafe.Add(a, uint32(e)+152)) = fK
		*(*int32)(unsafe.Add(a, uint32(e)+144)) = ag
		*(*int32)(unsafe.Add(a, uint32(ag))) = fK
		S = fJ
		goto v
	}
	jY = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	*(*int32)(unsafe.Add(a, uint32(co))) = ag
	S = fJ
	goto v
cR:
	bl = S
	cp = 12
	bm = jb
	fM = bV
dn:
	T = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 0 <= T {
		goto do
	}
	fW = e + 140
	fX = -1
dp:
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX
	*(*int32)(unsafe.Add(a, uint32(bl+4))) = fW
	fY = 8
	fZ = fM - 1
	if fZ != 0 {
		bl = bl + fY
		cp = cp + 28
		bm = bm + fY
		fM = fZ
		goto dn
	}
	goto cS
do:
	F = T + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(j1+cp)))
	G = 0
	j2 = base.B2i32(cq != G)
	if e == G {
		aJ = G
		goto z
	}
	if F == 0 {
		goto dq
	}
	if j2 == 0 {
		goto an
	}
	fN = *(*int32)(unsafe.Add(a, uint32(e)+148))
	fO = base.I32_rem_s(fN, int32(8))
	if fO == 0 {
		goto an
	}
	fP = 8 - fO
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fP + fN
	j3 = *(*int32)(unsafe.Add(a, uint32(e)+152))
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = j3 - fP
an:
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if uint32(F) <= uint32(fQ) {
		goto dr
	}
	if 1024 <= uint32(F) {
		goto ds
	}
	bn = Fn27977(m, 2048)
	a = m.M
	if bn == 0 {
		aJ = G
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = bn
	*(*int32)(unsafe.Add(a, uint32(bn))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = j8 + 2048
	if cq != G {
		goto dt
	}
	fV = 2044
du:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = fV - F
	if cq != G {
		goto dv
	}
	cs = 4
dw:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = cs + F
	aJ = cs + bn
z:
	H = aJ
A:
	if H == 0 {
		aL = x
		goto h
	}
	if T != 0 {
		goto dx
	}
dy:
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(H+T))) = uint8(ka)
	fW = H
	fX = T
	goto dp
dq:
	H = e + 140
	goto A
dr:
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = fQ - F
	fR = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fR + F
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+144))
	H = fR + j4
	goto A
ds:
	if 4294967287 < uint32(F) {
		aJ = G
		goto z
	}
	fS = T + 9
	ah = Fn27977(m, fS)
	a = m.M
	if ah == 0 {
		aJ = G
		goto z
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = j5 + fS
	fT = ah + 8
	cr = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if cr == 0 {
		fU = 0
		*(*int32)(unsafe.Add(a, uint32(e)+152)) = fU
		*(*int32)(unsafe.Add(a, uint32(e)+144)) = ah
		*(*int32)(unsafe.Add(a, uint32(ah))) = fU
		H = fT
		goto A
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = j6
	*(*int32)(unsafe.Add(a, uint32(cr))) = ah
	H = fT
	goto A
dt:
	fV = 2040
	goto du
dv:
	cs = 8
	goto dw
dx:
	j9 = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	base.MemoryCopy(m, H, j9, T)
	goto dy
ao:
	*(*int32)(unsafe.Add(a, uint32(f4+f5<<2))) = S
	aK = 1
	kh = *(*int32)(unsafe.Add(a, uint32(e)))
	f6 = kh + aK
	*(*int32)(unsafe.Add(a, uint32(e))) = f6
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if ki != aK {
		aL = aK
		goto h
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if f6 < kj {
		aL = aK
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 3
	aL = aK
	goto h
cT:
	kb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f4 = kb
	f5 = f0
	goto ao
ap:
	f1 = bo << 2
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f3 == f2 {
		goto dz
	}
	kd = Fn27980(m, f3, f1)
	a = m.M
	bp = kd
dA:
	if bp == 0 {
		aM = f2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bp
	ke = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bo
	kf = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = kf + (bo-ke)<<2
	kg = *(*int32)(unsafe.Add(a, uint32(e)))
	f4 = bp
	f5 = kg
	goto ao
dB:
	if 536870912 <= uint32(ai) {
		goto aj
	}
	bo = ai << 1
	goto ap
cU:
	if 0 < ai {
		goto dB
	}
	bo = 128
	goto ap
dz:
	kc = Fn27977(m, f1)
	a = m.M
	bp = kc
	goto dA
cV:
	f8 = 8471716
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = f8
	f9 = f8
	goto cW
aL:
	Fn27155(m, b, ga)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b)+640))
	aN = kH
	goto aO
aM:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if kJ == 1 {
		i = d
		goto c
	}
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = aN + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+632))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ+aN))))
	*(*uint8)(unsafe.Add(a, uint32(d+147))) = uint8(kR)
	gc = 0
	goto aQ
}
func Fn27946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, C, d, q, e, r, s, f, t, c, i, u, j, v, w int32
	var x, k, l, y, n, z, h, A, b, g, D, B int32
	o = l1 & 255
	if o != 0 {
		goto e
	}
	C = Fn27955(m, l0)
	a = m.M
	g = C + l0
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D == l1&255 {
		goto f
	}
	B = 0
g:
	return B
a:
	g = b
	goto c
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = -2139062144
	if (16843008-i|i)&u != u {
		n = c
		goto d
	}
	j = c
	v = i
h:
	w = v ^ o*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		n = j
		goto d
	}
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	y = -2139062144
	if (16843008-l|l)&y == y {
		j = k
		v = l
		goto h
	}
	n = k
d:
	z = n - 1
i:
	h = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if A == 0 {
		b = h
		goto a
	}
	if A != l1&255 {
		z = h
		goto i
	}
	b = h
	goto a
j:
	d = l0 + 1
	if d&3 == 0 {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 0 {
		b = d
		goto a
	}
	if q == l1&255 {
		b = d
		goto a
	}
	e = l0 + 2
	if e&3 == 0 {
		goto l
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 0 {
		b = e
		goto a
	}
	if r == l1&255 {
		b = e
		goto a
	}
	s = 3
	f = l0 + s
	if f&s == 0 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		b = f
		goto a
	}
	if t == l1&255 {
		b = f
		goto a
	}
	c = l0 + 4
	goto b
e:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		goto n
	}
	if p != l1&255 {
		goto j
	}
	g = l0
	goto c
n:
	g = l0
	goto c
k:
	c = d
	goto b
l:
	c = e
	goto b
m:
	c = f
	goto b
f:
	B = g
	goto g
}
