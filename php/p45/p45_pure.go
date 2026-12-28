//go:build !arm64 && !amd64

package p45

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p44"
	"unsafe"
)

func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, c5, b, c6, c7, c8, c9, da, db, dc, dd, a5, a6, de, df, dg int32
	var L, dh, a7, di, dj, dk, N, dl, dm, dn, do, O, dp, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, a8, a9, dK, dL, dM, dN, dO, dP, dQ, dR, ak, ba, dS, bb, dT int32
	var dU, dV, al, am, an, bc, bd, dW, dX, dY, be, dZ, ao, bf, bg, bh int32
	var bi, d0, ap, bj, d1, d2, d3, bk, d4, e, z, bl, d5, A, k, bm int32
	var bn, bo, bp, bq, B, d6, n, br, bs, P, Q, d7, d8, d9, ea, i int32
	var R, S, bt, eb, ec, ed, ee, ef, o, eg, p, bu, bv, T, bw, bx int32
	var by, bz, C, eh, q, bA, bB, U, V, bC, ei, l, W, X, bD, ej int32
	var ek, el, r, em, s, bE, bF, Y, en, Z, eo, ep, eq, bG, er, es int32
	var et, bH, eu, bI, ev, ew, ex, ey, ez, bJ, eA, eB, eC, t, eD, eE int32
	var aq, eF, eG, eH, bK, eI, eJ, ar, eK, bL, as, eL, eM, eN, eO, eP int32
	var u, eQ, aa, eR, eS, eT, bM, eU, bN, eV, eW, eX, at, eY, eZ, e0 int32
	var e1, f, au, e2, e3, e4, e5, av, aw, e6, e7, e8, e9, D, fa, bO int32
	var fb, ax, ay, fc, az, fd, fe, ff, fg, aA, bP, fh, fi, fj, fk, E int32
	var fl, bQ, fm, aB, aC, fn, ab, fo, fp, fq, fr, bR, fs, F, ft, ac int32
	var bS, fu, aD, fv, fw, fx, fy, fz, fA, aE, fB, bT, fC, fD, fE, fF int32
	var fG, fH, aF, aG, aH, bU, bV, fI, fJ, fK, bW, fL, aI, bX, bY, bZ int32
	var b0, fM, aJ, b1, b2, fN, b3, aK, b4, fO, fP, b5, b6, v, fQ, G int32
	var b7, fR, b8, fS, fT, fU, b9, aL, ca, fV, aM, cb, fW, fX, H, cc int32
	var cd, ad, ce, cf, fY, aN, cg, fZ, ch, f0, aO, g, f1, ci, f2, f3 int32
	var f4, f5, cj, f6, aP, aQ, aR, ck, cl, f7, f8, f9, cm, ga, aS, cn int32
	var co, cp, cq, gb, aT, cr, cs, gc, ct, aU, cu, gd, ge, cv, cw, w int32
	var gf, I, cx, gg, cy, gh, gi, gj, cz, aV, cA, gk, cB, gl, gm, gn int32
	var cC, gp, gq, cD, gr, j, cE, gs, cF, gt, gu, gv, gw, gx, gy, ae int32
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, cG int32
	var gO, x, aW, gP, gQ, gR, gS, af, gT, gU, gV, cH, gW, gX, gY, cI int32
	var gZ, g0, g1, g2, cJ, g3, g4, g5, g6, g7, cK, g8, h, J, g9, ha int32
	var hb, hc, cL, ag, hd, he, hf, cM, hg, ah, hh, hi, cN, hj, hk, hl int32
	var hm, hn, cO, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int32
	var hB, hC, hD, hE, ai, cP, hF, hG, hH, cQ, hI, hJ, hK, K, hL, cR int32
	var cS, hM, hN, hO, hP, hQ, hR, cT, hS, y, aX, hT, hU, aj, hV, hW int32
	var hX, cU, hY, hZ, h0, h1, aY, aZ, a0, a1, cV, cW, h2, h3, h4, cX int32
	var h5, a2, cY, cZ, c0, c1, h6, a3, c2, h7, h8, h9, ia, ib, c3, ic int32
	var id, ie, d, c4, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int32
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, c int32
	var iN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c9, dc, dt, dw, dB, dE, gv, gx, gG, gQ, ho, hr, hu, hw, hz, hC
	_, _, _, _, _, _, _, _, _ = hJ, ik, in, is, iv, iA, iD, iI, iL
	a4 = 0
	c5 = m.G0
	b = c5 - 608
	m.G0 = b
	if l1 <= 10000 {
		goto N
	}
	if l1 <= 20055 {
		goto O
	}
	if l1 <= 30269 {
		goto P
	}
	a6 = l1 - 40291
	if uint32(a6) <= 19 {
		goto Q
	}
R:
	if l1 != 30270 {
		goto f
	}
S:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h8 == 4 {
		goto T
	}
	ia = Fn11633(m, l2, 0)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	c3 = ia
U:
	ic = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = base.I64_extend_i32_s(c3)
	id = Fn21860(m, ic, l1, b+432)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	d = id
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = d
	if d == 0 {
		goto r
	}
d:
	c = -1
b:
	m.G0 = b + 608
	return c
r:
	c = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 0
	goto r
V:
	iF = Fn1010(m, l0+160, l2, l3, 9069699)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if iF == 0 {
		goto d
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 648
	iI = Fn21860(m, iH, 20316, b+208)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0
	iL = Fn21860(m, iK, 10317, b+192)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto e
W:
	ix = Fn1010(m, l0+140, l2, l3, 9069846)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		goto d
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 647
	iA = Fn21860(m, iz, 20312, b+176)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l0
	iD = Fn21860(m, iC, 10313, b+160)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto e
X:
	ip = Fn1010(m, l0+100, l2, l3, 9069518)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == 0 {
		goto d
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 646
	is = Fn21860(m, ir, 20200, b+112)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	iv = Fn21860(m, iu, 10202, b+96)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto e
Y:
	ih = Fn1010(m, l0+80, l2, l3, 9069869)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == 0 {
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 645
	ik = Fn21860(m, ij, 20219, b+80)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	in = Fn21860(m, im, 10057, b - -64)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto e
f:
	if l3 != 0 {
		goto Z
	}
	c4 = 8646143
aa:
	Fn9533(m, 2, c4, 0)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 48
	goto d
s:
	switch l1 - 20200 {
	case 0:
		goto X
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto f
	case 19:
		goto Y
	default:
	}
	switch l1 - 20312 {
	case 0:
		goto W
	default:
		goto f
	case 4:
		goto V
	}
m:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a0 == aZ {
		a3 = aZ
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cV == 1 {
		c1 = a1
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a0)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+24)))
	if h2&252 == 204 {
		goto ab
	}
	a2 = a1
	cY = cV
ac:
	switch cY - 1 {
	case 0:
		c1 = a2
		goto u
	case 1:
		goto ad
	default:
		a3 = aZ
	}
t:
	c2 = a3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	Fn11873(m, aY, b+304)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto d
h:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ak
	h0 = Fn21860(m, hZ, l1, b+240)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	d = h0
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = 2
	goto e
Q:
	if int32(1)<<(uint(a6)%32)&786527 == 0 {
		goto R
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if hQ == 6 {
		goto ag
	}
	cT = Fn11646(m, l2)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	y = cT
	aX = cT
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = aX + 16
	hT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b + 592
	aj = Fn21860(m, hU, l1, b+576)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if y == 0 {
		d = aj
		goto c
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if hW&64 != 0 {
		d = aj
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(y)))
	cU = hX - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		d = aj
		goto c
	}
	Fn9438(m, y)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	d = aj
	goto c
ai:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if hE != 8 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	cP = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	hF = *(*int32)(unsafe.Add(a, _consts[1]))
	if cP != hF {
		goto aj
	}
ak:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = ai - 8
	hI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hI
	hJ = Fn21860(m, hH, 10100, b+560)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if K == 0 {
		goto n
	}
	hL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cR = hL - 1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cR
	cS = K + 8
	if cR == 0 {
		goto al
	}
	hN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if hN&-1008 != 0 {
		goto n
	}
	Fn11207(m, cS)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = cQ
	hP = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = hP + 1
	goto e
am:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if hk != 0 {
		goto an
	}
	hm = Fn11659(m, l2)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hm != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 0
	hw = Fn21860(m, cO, 20094, b+544)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 0
	hz = Fn21860(m, hy, 10095, b+528)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	hC = Fn21860(m, hB, 41, b+512)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto e
ap:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g6 == 6 {
		goto aq
	}
	cK = Fn11646(m, l2)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	h = cK
	J = cK
ar:
	g9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if g9 != 0 {
		goto as
	}
	cL = 0
at:
	ag = Fn1002(m, l0, l1, J+16, cL)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if h == 0 {
		c = ag
		goto b
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if he&64 != 0 {
		c = ag
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(h)))
	cM = hf - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		c = ag
		goto b
	}
	Fn9438(m, h)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	c = ag
	goto b
au:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if gZ == 4 {
		goto av
	}
	g1 = Fn11633(m, l2, 0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	cJ = g1
aw:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cJ & 7
	g4 = Fn21860(m, g3, 161, b+448)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	d = g4
	goto c
ax:
	if int32(1)<<(uint(a5)%32)&-1073741819 == 0 {
		goto s
	}
	goto S
ay:
	gX = Fn11659(m, l2)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gX != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cI)+32)) = 0
	goto e
aA:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch gC - 6 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	cG = Fn11646(m, l2)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	x = cG
	aW = cG
aD:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(aW)+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iN
	gQ = Fn21860(m, gP, 30120, b+384)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aW + 16
	af = Fn21860(m, gS, 10165, b+368)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if x == 0 {
		d = af
		goto c
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if gU&64 != 0 {
		d = af
		goto c
	}
	gV = *(*int32)(unsafe.Add(a, uint32(x)))
	cH = gV - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		d = af
		goto c
	}
	Fn9438(m, x)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	d = af
	goto c
aE:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if fH != 7 {
		goto aF
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if cb == 0 {
		goto aG
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	H = fX
	cc = 0
	cd = cb
	ad = a4
aH:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(H+8))))
	switch ce {
	case 0:
		j = cc
		goto v
	default:
		aN = H
		cg = ce
	case 10:
		goto aI
	}
aJ:
	if cg&255 == 6 {
		goto aK
	}
	ch = Fn11646(m, aN)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	aO = ch
	g = ch
aL:
	f1 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ci = aO + 16
	f2 = Fn27955(m, ci)
	a = m.M
	if f1 != f2 {
		goto aM
	}
	cB = Fn21867(m, ad, ci)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if gm&64 != 0 {
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = gn - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto o
	}
	Fn9438(m, g)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
o:
	if cB != 0 {
		j = cB
		goto v
	}
	Fn21869(m, ad)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cD = 0
	Fn8924(m, cD, 2, 8441234, cD)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto d
aN:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = bN
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if eV != 1 {
		goto aO
	}
	f = bN
aP:
	switch l1 - 10001 {
	case 0:
		goto aQ
	default:
	case 8:
		goto aR
	case 28:
		goto aS
	case 36:
		goto aT
	}
i:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = Fn21860(m, fD, l1, b+288)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	d = fF
	goto c
aU:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if eM == 6 {
		goto aV
	}
	u = Fn11646(m, l2)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aa = Fn1006(m, l0, u)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if u == 0 {
		c = aa
		goto b
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if eS&64 != 0 {
		c = aa
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(u)))
	bM = eT - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		c = aa
		goto b
	}
	Fn9438(m, u)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	c = aa
	goto b
aW:
	Fn11796(m, l0+480)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = bL
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = ar
	as = 0
	if bL&65280 == as {
		c = as
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = eL + 1
	c = as
	goto b
aX:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch ew - 1 {
	case 0:
		goto aY
	default:
	case 5:
		goto aZ
	}
	t = Fn11646(m, l2)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aq = Fn1002(m, l0, l1, t+16, eE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if eG&64 != 0 {
		c = aq
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = eH - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		c = aq
		goto b
	}
	Fn9438(m, t)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	c = aq
	goto b
w:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if d2 == 6 {
		goto a0
	}
	bk = Fn11646(m, l2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	e = bk
	z = bk
a1:
	if l1&-2 != 10318 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	if bl == 0 {
		goto g
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if d5 == 0 {
		goto g
	}
	A = z + 16
	k = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bm = A + k
	if uint32(k) < 4 {
		goto x
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	bo = base.I32_extend8_s(bn)
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	bq = base.I32_extend8_s(bp)
	B = Fn27941(m, A, bq, k)
	a = m.M
	if bn != bp {
		goto a2
	}
	n = 0
a3:
	if uint32(B) < uint32(n) {
		goto a4
	}
	br = n
a5:
	if B != 0 {
		goto a6
	}
	bs = n
a7:
	if n != 0 {
		goto a8
	}
	P = B
a9:
	if P == 0 {
		goto y
	}
	Q = bm - 4
	if uint32(Q) < uint32(P) {
		goto y
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	i = P
	R = n
	S = B
ba:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if base.B2i32(bt != d7)&base.B2i32(bt != ea) != 0 {
		goto z
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[9]))))
	if d8 != ec {
		goto z
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[9]))))
	if d9 == ee {
		goto A
	}
z:
	if i == S {
		goto bb
	}
	o = S
bc:
	if i == R {
		goto bd
	}
	p = R
be:
	if uint32(o) < uint32(p) {
		goto bf
	}
	bu = p
bg:
	if o != 0 {
		goto bh
	}
	bv = p
bi:
	if p != 0 {
		goto bj
	}
	T = o
bk:
	if T == 0 {
		goto x
	}
	if uint32(T) <= uint32(Q) {
		i = T
		R = p
		S = o
		goto ba
	}
x:
	if uint32(k) < 3 {
		goto g
	}
y:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	bx = base.I32_extend8_s(bw)
	by = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bz = base.I32_extend8_s(by)
	C = Fn27941(m, A, bz, k)
	a = m.M
	if bw != by {
		goto bl
	}
	q = 0
bm:
	if uint32(C) < uint32(q) {
		goto bn
	}
	bA = q
bo:
	if C != 0 {
		goto bp
	}
	bB = q
bq:
	if q != 0 {
		goto br
	}
	U = C
bs:
	if U == 0 {
		goto g
	}
	V = bm - 3
	if uint32(V) < uint32(U) {
		goto g
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	l = U
	W = q
	X = C
bt:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if base.B2i32(bD != bC)&base.B2i32(bD != ei) == 0 {
		goto bu
	}
bv:
	if l == X {
		goto bw
	}
	r = X
bx:
	if l == W {
		goto by
	}
	s = W
bz:
	if uint32(r) < uint32(s) {
		goto bA
	}
	bE = s
bB:
	if r != 0 {
		goto bC
	}
	bF = s
bD:
	if s != 0 {
		goto bE
	}
	Y = r
bF:
	if Y == 0 {
		goto g
	}
	if uint32(Y) <= uint32(V) {
		l = Y
		W = s
		X = r
		goto bt
	}
g:
	en = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Z = Fn1002(m, l0, l1, z+16, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if e == 0 {
		c = Z
		goto b
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ep&64 != 0 {
		c = Z
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = eq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		c = Z
		goto b
	}
	Fn9438(m, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	c = Z
	goto b
bG:
	dU = Fn11659(m, l2)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != 0 {
		goto e
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if am == al {
		ap = al
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bc == 1 {
		bi = an
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+24)))
	if dW&252 == 204 {
		goto bH
	}
	ao = an
	bf = bc
bI:
	switch bf - 1 {
	case 0:
		bi = ao
		goto C
	case 1:
		goto bJ
	default:
		ap = al
	}
B:
	bj = ap
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bj
	Fn11873(m, 8902147, b+256)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto d
D:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dO == 4 {
		goto bL
	}
	dQ = Fn11633(m, l2, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ak = dQ
bM:
	if 1 < uint32(l1-181) {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	if ba == 0 {
		goto h
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if dS == 0 {
		goto h
	}
	if ak&1024 == 0 {
		goto h
	}
	bb = 0
	Fn8924(m, bb, 2, 8482352, bb)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto d
bN:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if dG == 4 {
		goto bO
	}
	dI = Fn11633(m, l2, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	a8 = dI
bP:
	if a8 != 1 {
		goto D
	}
	a9 = 0
	Fn8924(m, a9, 8, 8941380, a9)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 2
	dM = Fn21860(m, dL, 81, b+224)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	d = dM
	goto c
N:
	switch l1 + 1 {
	case 0:
		goto bG
	default:
		goto f
	case 3:
		goto am
	case 4, 14, 15, 20, 21, 22, 28, 33, 34, 35, 42, 43, 44, 45, 46, 47, 48, 49, 51, 52, 53, 54, 55, 59, 60, 62, 65, 69, 70, 72, 75, 76, 79, 81, 85, 86, 93, 97, 99, 100, 102, 106, 107, 108, 111, 112, 113, 114, 115, 120, 122, 130, 137, 138, 139, 140, 141, 142, 151, 152, 155, 156, 157, 158, 159, 160, 161, 167, 172, 173, 179, 181, 182, 183, 189, 190, 194, 195, 198, 211, 213, 214, 215, 216, 217, 219, 226, 227, 228, 230, 233, 234, 235, 238, 240, 243, 245, 246, 249, 250, 251, 262, 266, 268, 269, 272, 275, 276, 279, 281, 282, 286, 287, 289, 291, 300, 307, 308, 309, 315, 316, 321, 322, 323, 327:
		goto D
	case 82:
		goto bN
	case 91, 208:
		goto w
	case 92:
		goto e
	case 162:
		goto au
	}
bQ:
	dy = Fn1010(m, l0+120, l2, l3, 9069951)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 644
	dB = Fn21860(m, dA, 20094, b+144)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	dE = Fn21860(m, dD, 10095, b+128)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto e
bR:
	dq = Fn1010(m, l0+60, l2, l3, 9069782)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 643
	dt = Fn21860(m, ds, 20056, b+48)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	dw = Fn21860(m, dv, 10057, b+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto e
bS:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dn = Fn1010(m, dm, l2, l3, 9070032)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dn == 0 {
		goto bT
	}
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	if dp == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = 2
	goto e
bV:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dj = Fn1010(m, di, l2, l3, 9069823)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dj == 0 {
		goto bW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if dl == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = 2
	goto e
bY:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	df = Fn1010(m, de, l2, l3, 9069992)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if df == 0 {
		goto bZ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if dh != 0 {
		goto af
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = a7
	c = a7
	goto b
O:
	switch l1 - 10001 {
	case 0, 8, 28, 36:
		goto aN
	case 1:
		goto aU
	case 2, 7, 9, 10, 11, 12, 13, 18, 19, 20, 23, 26, 29, 31, 32, 33, 34, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 63, 65, 66, 67, 68, 70, 71, 72, 73, 74, 77, 78, 79, 80, 83, 84, 89, 90, 91, 93, 94, 95, 97, 98, 100, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 147, 148, 149, 150, 153, 154, 155, 156, 157, 158, 159, 160, 162, 163, 164, 165, 166, 167, 170, 171, 177, 179, 180, 181, 183, 184, 187, 188, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 206, 207, 208, 209, 211, 212, 213, 214, 215, 217, 218, 224, 225, 226, 228, 231, 232, 233, 236, 238, 239, 240, 241, 243, 244, 247, 248, 249, 260, 264, 266, 267, 268, 269, 270, 271, 272, 273, 274, 277, 279, 280, 281, 282, 283, 284, 285, 287, 289, 290, 291, 292, 293, 294, 296, 298, 300, 301, 302, 303, 305, 306, 307, 308, 309, 311, 312, 313, 314, 315, 316, 319, 320, 321, 322, 323, 324, 325, 326:
		goto f
	case 3, 5, 15, 17, 21, 25, 61, 64, 76, 82, 85, 86, 87, 88, 96, 134, 146, 161, 174, 175, 176, 178, 185, 190, 191, 203, 204, 205, 210, 216, 223, 229, 234, 235, 237, 245, 246, 250, 251, 252, 253, 254, 255, 256, 257, 258, 259, 261, 262, 263, 265, 275, 276, 286, 288, 295, 297, 304, 310, 317, 318:
		goto w
	case 4, 6, 16, 35, 62, 101, 133, 172, 173, 189, 219, 220, 221, 222, 230, 278, 299, 327:
		goto aX
	case 14:
		goto aA
	case 22, 27, 38, 69, 92, 103, 186, 202, 227, 242:
		goto aE
	case 24, 30, 75, 81, 117, 151, 152, 168, 169, 182:
		goto ap
	case 99:
		goto ai
	case 102:
		goto aW
	default:
	}
	switch l1 - 19913 {
	case 0:
		goto ay
	case 1:
		goto e
	default:
	}
	switch l1 - 20011 {
	case 0:
		goto bY
	case 1:
		goto bS
	default:
		goto f
	}
P:
	if l1 <= 20199 {
		goto b0
	}
	a5 = l1 - 30115
	if uint32(a5) <= 31 {
		goto ax
	}
	goto s
b0:
	switch l1 - 20079 {
	case 0:
		goto bV
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto bQ
	default:
	}
	if l1 == 20056 {
		goto bR
	}
	if l1 != 20167 {
		goto f
	}
	c6 = Fn1010(m, l0+40, l2, l3, 9069908)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 642
	c9 = Fn21860(m, c8, 20167, b+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	dc = Fn21860(m, db, 10168, b)
	a = m.M
	dd = m.ExcPending
	if dd == 0 {
		goto e
	}
a:
	return 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = 0
	goto d
bW:
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = 7
	goto d
bX:
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = 7
	c = 0
	goto b
bT:
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = 3
	goto d
bU:
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = 3
	c = 0
	goto b
bO:
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = dH
	goto bP
bL:
	dP = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = dP
	goto bM
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ap = d0 + 16
	goto B
bJ:
	bg = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if bg != 0 {
		goto b1
	}
	bh = 8675452
b2:
	bj = bh
	goto bK
bH:
	dX = *(*int32)(unsafe.Add(a, _consts[13]))
	dY = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	be = *(*int32)(unsafe.Add(a, uint32(dX+dY<<2)))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ao = be
	bf = dZ
	goto bI
b1:
	bh = bg + 16
	goto b2
a0:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = a4
	z = d3
	goto a1
A:
	if e == 0 {
		goto p
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if es&64 != 0 {
		goto p
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = et - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto p
	}
	Fn9438(m, e)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
p:
	bI = 0
	Fn8924(m, bI, 2, 8482286, bI)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto d
a2:
	d6 = Fn27941(m, A, bo, k)
	a = m.M
	n = d6
	goto a3
a4:
	br = B
	goto a5
a6:
	bs = br
	goto a7
a8:
	P = bs
	goto a9
bb:
	ef = Fn27941(m, S+1, bq, Q-i)
	a = m.M
	o = ef
	goto bc
bd:
	eg = Fn27941(m, R+1, bo, Q-i)
	a = m.M
	p = eg
	goto be
bf:
	bu = o
	goto bg
bh:
	bv = bu
	goto bi
bj:
	T = bv
	goto bk
bl:
	eh = Fn27941(m, A, bx, k)
	a = m.M
	q = eh
	goto bm
bn:
	bA = C
	goto bo
bp:
	bB = bA
	goto bq
br:
	U = bB
	goto bs
bu:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[9]))))
	if bC == ek {
		goto A
	}
	goto bv
bw:
	el = Fn27941(m, X+1, bz, V-l)
	a = m.M
	r = el
	goto bx
by:
	em = Fn27941(m, W+1, bx, V-l)
	a = m.M
	s = em
	goto bz
bA:
	bE = r
	goto bB
bC:
	bF = bE
	goto bD
bE:
	Y = bF
	goto bF
aZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	eA = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	eB = Fn1002(m, l0, l1, bJ+16, eA)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	c = eB
	goto b
aY:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	ey = Fn21860(m, ex, l1, b+272)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	d = ey
	goto c
aV:
	eN = *(*int32)(unsafe.Add(a, uint32(l2)))
	eO = Fn1006(m, l0, eN)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	c = eO
	goto b
aO:
	eW = *(*int32)(unsafe.Add(a, _consts[14]))
	eX = *(*int32)(unsafe.Add(a, _consts[15]))
	at = Fn11504(m, l2, 8834811, eW, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if at == 0 {
		goto d
	}
	eZ = Fn9138(m, at, 0, b+592, 8)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == -1 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if e1 == 0 {
		goto d
	}
	f = at
	goto aP
aT:
	if f == 0 {
		goto b3
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+66)))
	if fy != 114 {
		goto E
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+67)))
	if fz == 43 {
		goto E
	}
	aY = 8836407
	goto m
aR:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto b4
	}
	Fn11796(m, ab+32)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ft
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = ac
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = fu
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = bS
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = ac
	aD = 0
	if bS&65280 == aD {
		d = aD
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = fv + 1
	d = aD
	goto c
aS:
	if f == 0 {
		goto b5
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+66)))
	if fh != 114 {
		goto F
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+67)))
	if fi == 43 {
		goto F
	}
	aY = 8836474
	goto m
aQ:
	if f == 0 {
		goto b6
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+66)))
	if e6 != 114 {
		goto G
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+67)))
	if e7 == 43 {
		goto G
	}
	aY = 8836546
	goto m
b6:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+48)))
	if e2 != 0 {
		goto b7
	}
	av = au
b8:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(av)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = aw
	d = aw
	goto c
b7:
	Fn11796(m, au+40)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e4)+48)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	av = e5
	goto b8
G:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11796(m, e8+40)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = fa
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = fb
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = bO
	ay = 0
	if bO&65280 == ay {
		d = ay
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fc + 1
	d = ay
	goto c
b5:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(az)+48)))
	if fd != 0 {
		goto b9
	}
	aA = az
ca:
	*(*int32)(unsafe.Add(a, uint32(aA)+32)) = 7
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = bP
	d = bP
	goto c
b9:
	Fn11796(m, az+40)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ff)+48)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = fg
	goto ca
F:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11796(m, fj+40)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = 1
	fl = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = fl
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = fm
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = bQ
	aC = 0
	if bQ&65280 == aC {
		d = aC
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fn + 1
	d = aC
	goto c
b4:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+40)))
	if fo != 0 {
		goto cb
	}
	bR = ab
cc:
	*(*int64)(unsafe.Add(a, uint32(bR)+20)) = 0
	d = 0
	goto c
cb:
	Fn11796(m, ab+32)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(fq)+40)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = fr
	goto cc
b3:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if fw == 0 {
		goto i
	}
	Fn11796(m, l0+24)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto i
E:
	Fn11796(m, l0+24)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fB
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aE
	if bT&65280 == 0 {
		goto i
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = fC + 1
	goto i
aF:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if aG == aF {
		aJ = aF
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bU == 1 {
		b0 = aH
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+24)))
	if fI&252 == 204 {
		goto cd
	}
	aI = aH
	bX = bU
ce:
	switch bX - 1 {
	case 0:
		b0 = aI
		goto I
	case 1:
		goto cf
	default:
		aJ = aF
	}
H:
	b1 = aJ
cg:
	b2 = Fn21474(m, l1)
	a = m.M
	if b2 != 0 {
		goto ch
	}
	b3 = 9068934
	aK = *(*int32)(unsafe.Add(a, _consts[16]))
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if b4 == 0 {
		aL = b3
		goto J
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	b5 = 0
	b6 = b4
	v = fP
ci:
	if fO&4 != 0 {
		goto cj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	G = fQ
	b7 = v + 24
ck:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if fR == 0 {
		goto j
	}
	if G == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+8)))
	if fS != 4 {
		goto j
	}
	fT = Fn27958(m, G+16, 9004983, 8)
	a = m.M
	if fT != 0 {
		goto j
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b8)))
	if fU == l1 {
		goto cl
	}
j:
	b9 = b6 - 1
	if b9 != 0 {
		b5 = G
		b6 = b9
		v = b7
		goto ci
	}
	aL = b3
J:
	ca = aL
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b1
	Fn11871(m, 8780607, b+352)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto d
I:
	fM = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	aJ = fM + 16
	goto H
cf:
	bY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bY != 0 {
		goto cn
	}
	bZ = 8675452
co:
	b1 = bZ
	goto cg
cd:
	fJ = *(*int32)(unsafe.Add(a, _consts[13]))
	fK = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(fJ+fK<<2)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	aI = bW
	bX = fL
	goto ce
cn:
	bZ = bY + 16
	goto co
ch:
	fN = *(*int32)(unsafe.Add(a, uint32(b2)))
	ca = fN
	goto cm
cl:
	aL = G + 24
	goto J
cj:
	G = b5
	b7 = v + 16
	goto ck
k:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ae
	gA = Fn21860(m, gz, l1, b+320)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	d = gA
	goto c
aG:
	ae = 0
	goto k
cp:
	if j == 0 {
		goto cq
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cF = gs + 56
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu == 1 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j
	gx = Fn11300(m, cF, b+592)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	ae = j
	goto k
v:
	cE = cd - 1
	if cE != 0 {
		H = H + (fW<<1&8 ^ 24)
		cc = j
		cd = cE
		ad = j
		goto aH
	}
	goto cp
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+16)))
	aN = cf + 8
	cg = fY
	goto aJ
aK:
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = fZ
	g = 0
	goto aL
aM:
	Fn21869(m, ad)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if g == 0 {
		goto q
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if f4&64 != 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	cj = f5 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto q
	}
	Fn9438(m, g)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
q:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if aQ == aP {
		aT = aP
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if ck == 1 {
		cq = aR
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+24)))
	if f7&252 == 204 {
		goto cs
	}
	aS = aR
	cn = ck
ct:
	switch cn - 1 {
	case 0:
		cq = aS
		goto L
	case 1:
		goto cu
	default:
		aT = aP
	}
K:
	cr = aT
cv:
	cs = Fn21474(m, l1)
	a = m.M
	if cs != 0 {
		goto cw
	}
	ct = 9068934
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if cu == 0 {
		aV = ct
		goto M
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	cv = 0
	cw = cu
	w = ge
cx:
	if gd&4 != 0 {
		goto cy
	}
	gf = *(*int32)(unsafe.Add(a, uint32(w)+20))
	I = gf
	cx = w + 24
cz:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if gg == 0 {
		goto l
	}
	if I == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	if gh != 4 {
		goto l
	}
	gi = Fn27958(m, I+16, 9004983, 8)
	a = m.M
	if gi != 0 {
		goto l
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if gj == l1 {
		goto cA
	}
l:
	cz = cw - 1
	if cz != 0 {
		cv = I
		cw = cz
		w = cx
		goto cx
	}
	aV = ct
M:
	cA = aV
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cr
	Fn11873(m, 8540347, b+336)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto d
L:
	gb = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	aT = gb + 16
	goto K
cu:
	co = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if co != 0 {
		goto cC
	}
	cp = 8675452
cD:
	cr = cp
	goto cv
cs:
	f8 = *(*int32)(unsafe.Add(a, _consts[13]))
	f9 = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(f8+f9<<2)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	aS = cm
	cn = ga
	goto ct
cC:
	cp = co + 16
	goto cD
cw:
	gc = *(*int32)(unsafe.Add(a, uint32(cs)))
	cA = gc
	goto cB
cA:
	aV = I + 24
	goto M
cy:
	I = cv
	cx = w + 16
	goto cz
cq:
	ae = 0
	goto k
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j
	gv = Fn11302(m, cF, l1, b+592)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	ae = j
	goto k
aB:
	gN = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = 0
	aW = gN
	goto aD
aC:
	gD = *(*int32)(unsafe.Add(a, uint32(l2)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+24))
	if gE == 0 {
		goto cE
	}
	gL = Fn995(m, l0, l2)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	c = gL
	goto b
cE:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 9355702
	gG = Fn21860(m, gF, 10015, b+416)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 0
	gJ = Fn21860(m, gI, 30120, b+400)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	d = gJ
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(cI)+32)) = 4
	goto e
av:
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	cJ = g0
	goto aw
cF:
	ah = -1
	if h == 0 {
		c = ah
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if hh&64 != 0 {
		c = ah
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(h)))
	cN = hi - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		c = ah
		goto b
	}
	Fn9438(m, h)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	c = ah
	goto b
aq:
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = 0
	J = g7
	goto ar
as:
	ha = Fn8907(m, J+16)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if ha != 0 {
		goto cF
	}
	hc = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cL = hc
	goto at
an:
	Fn11873(m, 8482415, 0)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto d
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 644
	ho = Fn21860(m, cO, 20094, b+496)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = l0
	hr = Fn21860(m, hq, 10095, b+480)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 1
	hu = Fn21860(m, ht, 41, b+464)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto e
aj:
	hG = *(*int32)(unsafe.Add(a, _consts[17]))
	if cP != hG {
		goto e
	}
	goto ak
al:
	Fn11591(m, cS)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto n
ag:
	hR = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = 0
	aX = hR
	goto ah
u:
	h6 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	a3 = h6 + 16
	goto t
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cZ != 0 {
		goto cG
	}
	c0 = 8675452
cH:
	c2 = c0
	goto ae
ab:
	h3 = *(*int32)(unsafe.Add(a, _consts[13]))
	h4 = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(h3+h4<<2)))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	a2 = cX
	cY = h5
	goto ac
cG:
	c0 = cZ + 16
	goto cH
T:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c3 = h9
	goto U
Z:
	c4 = 8524216
	goto aa
}
func Fn2295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var lN, b, cx, c, E, bN, cy, cz, bO, bP, cA, lO, q, cB, bQ, cC int32
	var af, i, k, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, bR, cO int32
	var cP, bS, l, j, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, bT, n int32
	var lP, h, c0, c1, c2, c3, c4, c5, c6, f, g, c7, c8, c9, bU, da int32
	var db, lQ, lR, lS, dc, bV, ak, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, lT, lU, lV, dt, bW, al, lW, lX, lY int32
	var lZ, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var d, bX, bY, bZ, b0, b1, b2, b3, b4, l2, l3, l4, l5, l6, l7, l8 int64
	var l9, b5, b6, b7, b8, b9, ca, cb, cc, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, ma, dQ, r, s, dR, mb, dS, dT, dU, dV, mc, dW, dX int64
	var md, dY, dZ, d0, d1, me, d2, d3, mf, d4, d5, d6, d7, mg, d8, d9 int64
	var mh, ea, eb, cd, ce, cf, cg, ch, ci, cj, ck, t, u, ec, ed, ee int64
	var ef, eg, eh, ei, ej, cl, cm, cn, co, cp, cq, cr, cs, ek, el, em int64
	var en, eo, ep, eq, er, es, et, mi, eu, v, w, ev, mj, ew, ex, ey int64
	var ez, mk, eA, eB, ml, eC, eD, eE, eF, mm, eG, eH, mn, eI, eJ, eK int64
	var eL, mo, eM, eN, mp, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, mq, mr, ms, mt, mu, mv, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, mw, fe, H, x, ff, mx, am, fg, my, fh, fi int64
	var mz, an, fj, fk, fl, fm, fn, fo, fp, fq, I, y, fr, mA, ao, fs int64
	var ft, fu, mB, ap, fv, fw, fx, fy, fz, fA, fB, fC, J, z, fD, mC int64
	var aq, fE, fF, fG, mD, ar, fH, fI, fJ, fK, fL, fM, fN, fO, K, A int64
	var fP, mE, as, fQ, fR, fS, mF, at, fT, fU, fV, fW, fX, fY, fZ, mG int64
	var mH, mI, mJ, f0, f1, F, mK, au, f2, mL, av, f3, f4, aw, f5, f6 int64
	var f7, f8, f9, mM, ax, ga, mN, ay, L, gb, gc, az, gd, ge, gf, gg int64
	var gh, mO, aA, gi, mP, aB, N, gj, gk, aC, gl, gm, gn, gp, gq, mQ int64
	var aD, gr, mR, aE, O, gs, gt, aF, gu, gv, gw, gx, gy, mS, mT, mU int64
	var mV, gz, gA, e, gB, mW, aG, gC, ag, gD, gE, ct, gF, gG, gH, gI int64
	var gJ, mX, gK, aH, o, gL, gM, gN, gO, gP, gQ, gR, aI, gS, ah, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, mY, g6, g7, mZ int64
	var m0, B, aJ, g8, aK, g9, ha, aL, hb, hc, hd, he, hf, m1, hg, cu int64
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int64
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, aM, hG, aN, hH, hI, aO, P int64
	var hJ, hK, aP, hL, hM, hN, hO, hP, hQ, aQ, hR, hS, aR, Q, hT, hU int64
	var aS, hV, hW, hX, hY, hZ, m2, m3, h0, h1, h2, aT, h3, h4, aU, R int64
	var h5, h6, aV, h7, h8, h9, ia, ib, ic, aW, id, ie, aX, S, ig, ih int64
	var aY, ii, ij, ik, il, im, m4, m5, in, io, ip, aZ, iq, ir, a0, T int64
	var is, it, a1, iu, iv, iw, ix, iy, iz, a2, iA, iB, a3, U, iC, iD int64
	var a4, iE, iF, iG, iH, iI, m6, m7, iJ, iK, iL, a5, iM, iN, a6, V int64
	var iO, iP, a7, iQ, iR, iS, iT, iU, iV, a8, iW, iX, a9, W, iY, iZ int64
	var ba, i0, i1, i2, i3, i4, m8, i5, m9, i6, i7, i8, i9, ja, jb, jc int64
	var jd, je, na, nb, nc, bb, jf, ai, jg, jh, cv, ji, jj, jk, jl, jm int64
	var nd, ne, nf, jn, bc, p, jo, jp, jq, jr, js, jt, ju, bd, jv, aj int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, ng, jJ, jK int64
	var nh, ni, G, nj, nk, be, jL, bf, jM, jN, bg, jO, jP, jQ, jR, jS int64
	var nl, jT, cw, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, nm, nn int64
	var j5, j6, j7, j8, j9, ka, kb, kc, no, np, kd, ke, kf, bh, kg, nq int64
	var bi, kh, ki, nr, bj, X, kj, kk, bk, kl, km, kn, ko, kp, kq, ns int64
	var bl, kr, ks, nt, bm, Y, kt, ku, bn, kv, kw, kx, ky, kz, nu, nv int64
	var kA, kB, kC, nw, bo, kD, kE, nx, bp, Z, kF, kG, bq, kH, kI, kJ int64
	var kK, kL, kM, ny, br, kN, kO, nz, bs, aa, kP, kQ, bt, kR, kS, kT int64
	var kU, kV, nA, nB, kW, kX, kY, nC, bu, kZ, k0, nD, bv, ab, k1, k2 int64
	var bw, k3, k4, k5, k6, k7, k8, nE, bx, k9, la, nF, by, ac, lb, lc int64
	var bz, ld, le, lf, lg, lh, nG, nH, li, lj, lk, nI, bA, ll, lm, nJ int64
	var bB, ad, ln, lo, bC, lp, lq, lr, ls, lt, lu, nK, bD, lv, lw, nL int64
	var bE, ae, lx, ly, bF, lz, lA, lB, lC, lD, nM, lE, nN, lF, lG, lH int64
	var lI, lJ, lK, lL, lM, C, bG, bH, bI, bJ, bK, bL, bM, D int64
	lN = m.G0
	b = lN - 560
	m.G0 = b
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if cx != 0 {
		c = cx
	} else {
		c = l1 - -64
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(d) {
		bX = *(*int64)(unsafe.Add(a, uint32(l1)+56))
		bY = *(*int64)(unsafe.Add(a, uint32(l1)+48))
		bZ = *(*int64)(unsafe.Add(a, uint32(l1)+40))
		b0 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		b1 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		b2 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
		E = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if 64 <= uint32(E) {
			bN = l1 + 256
			cy = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			cz = c + cy<<3
			bO = int32(uint32(E-1) >> 6)
			bP = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			cA = bP - cy
			if uint32(bO) < uint32(cA) {
				cl = bX
				cm = bY
				cO = cz
				cn = bZ
				co = b0
				cp = b3
				cq = b4
				cr = b1
				cs = b2
				cP = bN
				bS = bO
			} else {
				lO = *(*int32)(unsafe.Add(a, uint32(l1)+540))
				q = c + lO
				l2 = *(*int64)(unsafe.Add(a, uint32(q)+56))
				l3 = *(*int64)(unsafe.Add(a, uint32(q)+48))
				l4 = *(*int64)(unsafe.Add(a, uint32(q)+40))
				l5 = *(*int64)(unsafe.Add(a, uint32(q)+32))
				l6 = *(*int64)(unsafe.Add(a, uint32(q)+24))
				l7 = *(*int64)(unsafe.Add(a, uint32(q)+16))
				l8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
				l9 = *(*int64)(unsafe.Add(a, uint32(q)))
				b5 = bX
				b6 = bY
				cB = cz
				b7 = bZ
				b8 = b0
				b9 = b3
				ca = b4
				cb = b1
				cc = b2
				bQ = bN
				cC = bO
				af = cA
				for {
					if af != 0 {
						dG = b5
						i = bQ
						dH = b6
						k = cB
						dI = b7
						dJ = b8
						dK = b9
						dL = ca
						dM = cb
						dN = cc
						cD = af
						for {
							cE = 48
							dO = *(*int64)(unsafe.Add(a, uint32(i+cE)))
							cF = 56
							dP = *(*int64)(unsafe.Add(a, uint32(i+cF)))
							ma = *(*int64)(unsafe.Add(a, uint32(k+cF)))
							dQ = dP ^ ma
							r = 4294967295
							s = 32
							dR = dO + dG + dQ&r*int64(uint64(dQ)>>(uint(s)%64))
							mb = *(*int64)(unsafe.Add(a, uint32(k+cE)))
							dS = mb ^ dO
							dT = dH + dP + dS&r*int64(uint64(dS)>>(uint(s)%64))
							cG = 32
							dU = *(*int64)(unsafe.Add(a, uint32(i+cG)))
							cH = 40
							dV = *(*int64)(unsafe.Add(a, uint32(i+cH)))
							mc = *(*int64)(unsafe.Add(a, uint32(k+cH)))
							dW = dV ^ mc
							dX = dU + dI + dW&r*int64(uint64(dW)>>(uint(s)%64))
							md = *(*int64)(unsafe.Add(a, uint32(k+cG)))
							dY = md ^ dU
							dZ = dJ + dV + dY&r*int64(uint64(dY)>>(uint(s)%64))
							cI = 16
							d0 = *(*int64)(unsafe.Add(a, uint32(i+cI)))
							cJ = 24
							d1 = *(*int64)(unsafe.Add(a, uint32(i+cJ)))
							me = *(*int64)(unsafe.Add(a, uint32(k+cJ)))
							d2 = d1 ^ me
							d3 = d0 + dM + d2&r*int64(uint64(d2)>>(uint(s)%64))
							mf = *(*int64)(unsafe.Add(a, uint32(k+cI)))
							d4 = mf ^ d0
							d5 = dN + d1 + d4&r*int64(uint64(d4)>>(uint(s)%64))
							d6 = *(*int64)(unsafe.Add(a, uint32(i)))
							cK = 8
							d7 = *(*int64)(unsafe.Add(a, uint32(i+cK)))
							cL = k + cK
							mg = *(*int64)(unsafe.Add(a, uint32(cL)))
							d8 = d7 ^ mg
							d9 = d6 + dK + d8&r*int64(uint64(d8)>>(uint(s)%64))
							mh = *(*int64)(unsafe.Add(a, uint32(k)))
							ea = mh ^ d6
							eb = dL + d7 + ea&r*int64(uint64(ea)>>(uint(s)%64))
							cM = cD - 1
							if cM != 0 {
								dG = dR
								i = i - -64
								dH = dT
								k = cL
								dI = dX
								dJ = dZ
								dK = d9
								dL = eb
								dM = d3
								dN = d5
								cD = cM
								continue
							}
							break
							break
						}
						cd = dR
						ce = dT
						cf = dX
						cg = dZ
						ch = d9
						ci = eb
						cj = d3
						ck = d5
					} else {
						cd = b5
						ce = b6
						cf = b7
						cg = b8
						ch = b9
						ci = ca
						cj = cb
						ck = cc
					}
					cN = bQ + af<<6
					t = 47
					u = 2654435761
					ec = (l2 ^ int64(uint64(cd)>>(uint(t)%64)) ^ cd) * u
					ed = (l3 ^ int64(uint64(ce)>>(uint(t)%64)) ^ ce) * u
					ee = (l4 ^ int64(uint64(cf)>>(uint(t)%64)) ^ cf) * u
					ef = (l5 ^ int64(uint64(cg)>>(uint(t)%64)) ^ cg) * u
					eg = (l6 ^ int64(uint64(cj)>>(uint(t)%64)) ^ cj) * u
					eh = (l7 ^ int64(uint64(ck)>>(uint(t)%64)) ^ ck) * u
					ei = (l8 ^ int64(uint64(ch)>>(uint(t)%64)) ^ ch) * u
					ej = (l9 ^ int64(uint64(ci)>>(uint(t)%64)) ^ ci) * u
					bR = cC - af
					if uint32(bP) <= uint32(bR) {
						b5 = ec
						b6 = ed
						cB = c
						b7 = ee
						b8 = ef
						b9 = ei
						ca = ej
						cb = eg
						cc = eh
						bQ = cN
						cC = bR
						af = bP
						continue
					}
					break
					break
				}
				cl = ec
				cm = ed
				cO = c
				cn = ee
				co = ef
				cp = ei
				cq = ej
				cr = eg
				cs = eh
				cP = cN
				bS = bR
			}
			if bS != 0 {
				ek = cl
				el = cm
				l = cO
				em = cn
				en = co
				eo = cp
				ep = cq
				eq = cr
				er = cs
				j = cP
				cQ = bS
				for {
					cR = 48
					es = *(*int64)(unsafe.Add(a, uint32(j+cR)))
					cS = 56
					et = *(*int64)(unsafe.Add(a, uint32(j+cS)))
					mi = *(*int64)(unsafe.Add(a, uint32(l+cS)))
					eu = et ^ mi
					v = 4294967295
					w = 32
					ev = es + ek + eu&v*int64(uint64(eu)>>(uint(w)%64))
					mj = *(*int64)(unsafe.Add(a, uint32(l+cR)))
					ew = mj ^ es
					ex = el + et + ew&v*int64(uint64(ew)>>(uint(w)%64))
					cT = 32
					ey = *(*int64)(unsafe.Add(a, uint32(j+cT)))
					cU = 40
					ez = *(*int64)(unsafe.Add(a, uint32(j+cU)))
					mk = *(*int64)(unsafe.Add(a, uint32(l+cU)))
					eA = ez ^ mk
					eB = ey + em + eA&v*int64(uint64(eA)>>(uint(w)%64))
					ml = *(*int64)(unsafe.Add(a, uint32(l+cT)))
					eC = ml ^ ey
					eD = en + ez + eC&v*int64(uint64(eC)>>(uint(w)%64))
					cV = 16
					eE = *(*int64)(unsafe.Add(a, uint32(j+cV)))
					cW = 24
					eF = *(*int64)(unsafe.Add(a, uint32(j+cW)))
					mm = *(*int64)(unsafe.Add(a, uint32(l+cW)))
					eG = eF ^ mm
					eH = eE + eq + eG&v*int64(uint64(eG)>>(uint(w)%64))
					mn = *(*int64)(unsafe.Add(a, uint32(l+cV)))
					eI = mn ^ eE
					eJ = er + eF + eI&v*int64(uint64(eI)>>(uint(w)%64))
					eK = *(*int64)(unsafe.Add(a, uint32(j)))
					cX = 8
					eL = *(*int64)(unsafe.Add(a, uint32(j+cX)))
					cY = l + cX
					mo = *(*int64)(unsafe.Add(a, uint32(cY)))
					eM = eL ^ mo
					eN = eK + eo + eM&v*int64(uint64(eM)>>(uint(w)%64))
					mp = *(*int64)(unsafe.Add(a, uint32(l)))
					eO = mp ^ eK
					eP = ep + eL + eO&v*int64(uint64(eO)>>(uint(w)%64))
					cZ = cQ - 1
					if cZ != 0 {
						ek = ev
						el = ex
						l = cY
						em = eB
						en = eD
						eo = eN
						ep = eP
						eq = eH
						er = eJ
						j = j - -64
						cQ = cZ
						continue
					}
					break
					break
				}
				eQ = ev
				eR = ex
				eS = eB
				eT = eD
				eU = eN
				eV = eP
				eW = eH
				eX = eJ
			} else {
				eQ = cl
				eR = cm
				eS = cn
				eT = co
				eU = cp
				eV = cq
				eW = cr
				eX = cs
			}
			eY = eQ
			eZ = eR
			e0 = eS
			e1 = eT
			e2 = eU
			e3 = eV
			e4 = eW
			e5 = eX
			n = E + bN + -64
		} else {
			bT = 64 - E
			if bT != 0 {
				base.MemoryCopy(m, b+496, l1+E+448, bT)
			} else {
			}
			if E != 0 {
				base.MemoryCopy(m, b+496+bT, l1+256, E)
			} else {
			}
			eY = bX
			eZ = bY
			e0 = bZ
			e1 = b0
			e2 = b3
			e3 = b4
			e4 = b1
			e5 = b2
			n = b + 496
		}
		lP = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		h = c + lP
		mq = *(*int64)(unsafe.Add(a, uint32(h)+49))
		mr = *(*int64)(unsafe.Add(a, uint32(h)+41))
		ms = *(*int64)(unsafe.Add(a, uint32(h)+33))
		mt = *(*int64)(unsafe.Add(a, uint32(h)+25))
		mu = *(*int64)(unsafe.Add(a, uint32(h)+17))
		mv = *(*int64)(unsafe.Add(a, uint32(h)+9))
		e6 = *(*int64)(unsafe.Add(a, uint32(n)+56))
		e7 = *(*int64)(unsafe.Add(a, uint32(n)+48))
		e8 = *(*int64)(unsafe.Add(a, uint32(n)+40))
		e9 = *(*int64)(unsafe.Add(a, uint32(n)+32))
		fa = *(*int64)(unsafe.Add(a, uint32(n)+24))
		fb = *(*int64)(unsafe.Add(a, uint32(n)+16))
		c0 = b + 112
		fc = *(*int64)(unsafe.Add(a, uint32(n)))
		fd = *(*int64)(unsafe.Add(a, uint32(n)+8))
		mw = *(*int64)(unsafe.Add(a, uint32(h)+1))
		fe = fd ^ mw
		H = 4294967295
		x = 32
		ff = fc + e2 + fe&H*int64(uint64(fe)>>(uint(x)%64))
		mx = *(*int64)(unsafe.Add(a, uint32(c)+19))
		am = ff ^ mx
		fg = 0
		my = *(*int64)(unsafe.Add(a, uint32(h-7)))
		fh = my ^ fc
		fi = fd + e3 + fh&H*int64(uint64(fh)>>(uint(x)%64))
		mz = *(*int64)(unsafe.Add(a, uint32(c)+11))
		an = fi ^ mz
		fj = int64(uint64(an) >> (uint(x) % 64))
		fk = int64(uint64(am) >> (uint(x) % 64))
		fl = an & H
		fm = am & H
		fn = fl * fm
		fo = int64(uint64(fn)>>(uint(x)%64)) + fl*fk
		fp = fm*fj + fo&H
		*(*int64)(unsafe.Add(a, uint32(c0)+8)) = am*fg + fg*an + fj*fk + int64(uint64(fo)>>(uint(x)%64)) + int64(uint64(fp)>>(uint(x)%64))
		*(*int64)(unsafe.Add(a, uint32(c0))) = fn&H | fp<<(uint(x)%64)
		c1 = b + 80
		fq = fa ^ mu
		I = 4294967295
		y = 32
		fr = e4 + fb + fq&I*int64(uint64(fq)>>(uint(y)%64))
		mA = *(*int64)(unsafe.Add(a, uint32(c)+35))
		ao = fr ^ mA
		fs = 0
		ft = fb ^ mv
		fu = e5 + fa + ft&I*int64(uint64(ft)>>(uint(y)%64))
		mB = *(*int64)(unsafe.Add(a, uint32(c)+27))
		ap = fu ^ mB
		fv = int64(uint64(ap) >> (uint(y) % 64))
		fw = int64(uint64(ao) >> (uint(y) % 64))
		fx = ap & I
		fy = ao & I
		fz = fx * fy
		fA = int64(uint64(fz)>>(uint(y)%64)) + fx*fw
		fB = fy*fv + fA&I
		*(*int64)(unsafe.Add(a, uint32(c1)+8)) = ao*fs + fs*ap + fv*fw + int64(uint64(fA)>>(uint(y)%64)) + int64(uint64(fB)>>(uint(y)%64))
		*(*int64)(unsafe.Add(a, uint32(c1))) = fz&I | fB<<(uint(y)%64)
		c2 = b + 48
		fC = e8 ^ ms
		J = 4294967295
		z = 32
		fD = e0 + e9 + fC&J*int64(uint64(fC)>>(uint(z)%64))
		mC = *(*int64)(unsafe.Add(a, uint32(c)+51))
		aq = fD ^ mC
		fE = 0
		fF = e9 ^ mt
		fG = e1 + e8 + fF&J*int64(uint64(fF)>>(uint(z)%64))
		mD = *(*int64)(unsafe.Add(a, uint32(c)+43))
		ar = fG ^ mD
		fH = int64(uint64(ar) >> (uint(z) % 64))
		fI = int64(uint64(aq) >> (uint(z) % 64))
		fJ = ar & J
		fK = aq & J
		fL = fJ * fK
		fM = int64(uint64(fL)>>(uint(z)%64)) + fJ*fI
		fN = fK*fH + fM&J
		*(*int64)(unsafe.Add(a, uint32(c2)+8)) = aq*fE + fE*ar + fH*fI + int64(uint64(fM)>>(uint(z)%64)) + int64(uint64(fN)>>(uint(z)%64))
		*(*int64)(unsafe.Add(a, uint32(c2))) = fL&J | fN<<(uint(z)%64)
		c3 = b + 16
		fO = e6 ^ mq
		K = 4294967295
		A = 32
		fP = eY + e7 + fO&K*int64(uint64(fO)>>(uint(A)%64))
		mE = *(*int64)(unsafe.Add(a, uint32(c)+67))
		as = fP ^ mE
		fQ = 0
		fR = e7 ^ mr
		fS = eZ + e6 + fR&K*int64(uint64(fR)>>(uint(A)%64))
		mF = *(*int64)(unsafe.Add(a, uint32(c)+59))
		at = fS ^ mF
		fT = int64(uint64(at) >> (uint(A) % 64))
		fU = int64(uint64(as) >> (uint(A) % 64))
		fV = at & K
		fW = as & K
		fX = fV * fW
		fY = int64(uint64(fX)>>(uint(A)%64)) + fV*fU
		fZ = fW*fT + fY&K
		*(*int64)(unsafe.Add(a, uint32(c3)+8)) = as*fQ + fQ*at + fT*fU + int64(uint64(fY)>>(uint(A)%64)) + int64(uint64(fZ)>>(uint(A)%64))
		*(*int64)(unsafe.Add(a, uint32(c3))) = fX&K | fZ<<(uint(A)%64)
		mG = *(*int64)(unsafe.Add(a, uint32(b)+120))
		mH = *(*int64)(unsafe.Add(a, uint32(b)+88))
		mI = *(*int64)(unsafe.Add(a, uint32(b)+56))
		mJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
		f0 = d*-7046029288634856825 + (mG ^ an*am) + (mH ^ ap*ao) + (mI ^ ar*aq) + (mJ ^ at*as)
		f1 = (int64(uint64(f0)>>37) ^ f0) * 1609587791953885689
		F = 32
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(f1)>>(uint(F)%64)) ^ f1
		c4 = b + 96
		mK = *(*int64)(unsafe.Add(a, uint32(h-3)))
		au = mK ^ ff
		f2 = 0
		mL = *(*int64)(unsafe.Add(a, uint32(h-11)))
		av = mL ^ fi
		f3 = int64(uint64(av) >> (uint(F) % 64))
		f4 = int64(uint64(au) >> (uint(F) % 64))
		aw = 4294967295
		f5 = av & aw
		f6 = au & aw
		f7 = f5 * f6
		f8 = int64(uint64(f7)>>(uint(F)%64)) + f5*f4
		f9 = f6*f3 + f8&aw
		*(*int64)(unsafe.Add(a, uint32(c4)+8)) = au*f2 + f2*av + f3*f4 + int64(uint64(f8)>>(uint(F)%64)) + int64(uint64(f9)>>(uint(F)%64))
		*(*int64)(unsafe.Add(a, uint32(c4))) = f7&aw | f9<<(uint(F)%64)
		c5 = b - -64
		mM = *(*int64)(unsafe.Add(a, uint32(h)+13))
		ax = mM ^ fr
		ga = 0
		mN = *(*int64)(unsafe.Add(a, uint32(h)+5))
		ay = mN ^ fu
		L = 32
		gb = int64(uint64(ay) >> (uint(L) % 64))
		gc = int64(uint64(ax) >> (uint(L) % 64))
		az = 4294967295
		gd = ay & az
		ge = ax & az
		gf = gd * ge
		gg = int64(uint64(gf)>>(uint(L)%64)) + gd*gc
		gh = ge*gb + gg&az
		*(*int64)(unsafe.Add(a, uint32(c5)+8)) = ax*ga + ga*ay + gb*gc + int64(uint64(gg)>>(uint(L)%64)) + int64(uint64(gh)>>(uint(L)%64))
		*(*int64)(unsafe.Add(a, uint32(c5))) = gf&az | gh<<(uint(L)%64)
		c6 = b + 32
		mO = *(*int64)(unsafe.Add(a, uint32(h)+29))
		aA = mO ^ fD
		gi = 0
		mP = *(*int64)(unsafe.Add(a, uint32(h)+21))
		aB = mP ^ fG
		N = 32
		gj = int64(uint64(aB) >> (uint(N) % 64))
		gk = int64(uint64(aA) >> (uint(N) % 64))
		aC = 4294967295
		gl = aB & aC
		gm = aA & aC
		gn = gl * gm
		gp = int64(uint64(gn)>>(uint(N)%64)) + gl*gk
		gq = gm*gj + gp&aC
		*(*int64)(unsafe.Add(a, uint32(c6)+8)) = aA*gi + gi*aB + gj*gk + int64(uint64(gp)>>(uint(N)%64)) + int64(uint64(gq)>>(uint(N)%64))
		*(*int64)(unsafe.Add(a, uint32(c6))) = gn&aC | gq<<(uint(N)%64)
		mQ = *(*int64)(unsafe.Add(a, uint32(h)+45))
		aD = mQ ^ fP
		gr = 0
		mR = *(*int64)(unsafe.Add(a, uint32(h)+37))
		aE = mR ^ fS
		O = 32
		gs = int64(uint64(aE) >> (uint(O) % 64))
		gt = int64(uint64(aD) >> (uint(O) % 64))
		aF = 4294967295
		gu = aE & aF
		gv = aD & aF
		gw = gu * gv
		gx = int64(uint64(gw)>>(uint(O)%64)) + gu*gt
		gy = gv*gs + gx&aF
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD*gr + gr*aE + gs*gt + int64(uint64(gx)>>(uint(O)%64)) + int64(uint64(gy)>>(uint(O)%64))
		*(*int64)(unsafe.Add(a, uint32(b))) = gw&aF | gy<<(uint(O)%64)
		mS = *(*int64)(unsafe.Add(a, uint32(b)+104))
		mT = *(*int64)(unsafe.Add(a, uint32(b)+72))
		mU = *(*int64)(unsafe.Add(a, uint32(b)+40))
		mV = *(*int64)(unsafe.Add(a, uint32(b)+8))
		gz = mS ^ av*au + (d*-4417276706812531889 ^ -1) + (mT ^ ax*ay) + (mU ^ aA*aB) + (mV ^ aD*aE)
		gA = (int64(uint64(gz)>>37) ^ gz) * 1609587791953885689
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(gA)>>32) ^ gA
	} else {
		f = l1 + 256
		g = base.I32_wrap_i64(d)
		e = *(*int64)(unsafe.Add(a, uint32(l1)+544))
		if e != 0 {
			if uint64(d) <= 16 {
				if 9 <= uint64(d) {
					c7 = b + 320
					gB = *(*int64)(unsafe.Add(a, uint32(f+g-8)))
					mW = *(*int64)(unsafe.Add(a, uint32(f)))
					aG = gB ^ (mW ^ (6455697860950631241 - e))
					gC = 0
					ag = 32
					gD = 2654435761
					gE = int64(uint64(aG) >> (uint(ag) % 64))
					ct = 4294967295
					gF = 2246822535
					gG = aG & ct
					gH = gF * gG
					gI = int64(uint64(gH)>>(uint(ag)%64)) + gF*gE
					gJ = gG*gD + gI&ct
					*(*int64)(unsafe.Add(a, uint32(c7)+8)) = aG*gC + gC + gD*gE + int64(uint64(gI)>>(uint(ag)%64)) + int64(uint64(gJ)>>(uint(ag)%64))
					*(*int64)(unsafe.Add(a, uint32(c7))) = gH&ct | gJ<<(uint(ag)%64)
					c8 = b + 304
					mX = *(*int64)(unsafe.Add(a, uint32(b)+328))
					gK = gB ^ (e - 4466874330221494952)
					aH = 4294967295
					o = mX + (gK&aH*2246822519 + gK&-4294967296)
					gL = 56
					gM = 65280
					gN = 40
					gO = 16711680
					gP = 24
					gQ = 4278190080
					gR = 8
					aI = aG*-7046029288634856825 + d<<54 - 18014398509481984 ^ (o<<(uint(gL)%64) | o&gM<<(uint(gN)%64) | (o&gO<<(uint(gP)%64) | o&gQ<<(uint(gR)%64)) | (int64(uint64(o)>>(uint(gR)%64))&gQ | int64(uint64(o)>>(uint(gP)%64))&gO | (int64(uint64(o)>>(uint(gN)%64))&gM | int64(uint64(o)>>(uint(gL)%64)))))
					gS = 0
					ah = 32
					gT = 3266489917
					gU = int64(uint64(aI) >> (uint(ah) % 64))
					gV = 668265295
					gW = aI & aH
					gX = gV * gW
					gY = int64(uint64(gX)>>(uint(ah)%64)) + gV*gU
					gZ = gW*gT + gY&aH
					*(*int64)(unsafe.Add(a, uint32(c8)+8)) = aI*gS + gS + gT*gU + int64(uint64(gY)>>(uint(ah)%64)) + int64(uint64(gZ)>>(uint(ah)%64))
					*(*int64)(unsafe.Add(a, uint32(c8))) = gX&aH | gZ<<(uint(ah)%64)
					g0 = -4417276706812531889
					g1 = aI * g0
					g2 = 37
					g3 = 1609587791953885689
					g4 = (int64(uint64(g1)>>(uint(g2)%64)) ^ g1) * g3
					g5 = 32
					*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(g4)>>(uint(g5)%64)) ^ g4
					mY = *(*int64)(unsafe.Add(a, uint32(b)+312))
					g6 = mY + o*g0
					g7 = (int64(uint64(g6)>>(uint(g2)%64)) ^ g6) * g3
					*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(g7)>>(uint(g5)%64)) ^ g7
				} else {
					if 4 <= uint64(d) {
						c9 = b + 336
						mZ = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
						m0 = int64(*(*uint32)(unsafe.Add(a, uint32(f+g-4))))
						B = 32
						bU = base.I32_wrap_i64(e)
						da = 8
						aJ = mZ | m0<<(uint(B)%64) ^ (base.I64_extend_i32_u(int32(uint32((bU^base.I32_rotr(bU, int32(16)))&-16711936)>>(uint(da)%32))^base.I32_rotr(bU, da))<<(uint(B)%64) ^ e - 4255862940314790740)
						g8 = 0
						aK = d<<2 - 7046029288634856825
						g9 = int64(uint64(aK) >> (uint(B) % 64))
						ha = int64(uint64(aJ) >> (uint(B) % 64))
						aL = 4294967295
						hb = aK & aL
						hc = aJ & aL
						hd = hb * hc
						he = int64(uint64(hd)>>(uint(B)%64)) + hb*ha
						hf = hc*g9 + he&aL
						*(*int64)(unsafe.Add(a, uint32(c9)+8)) = aJ*g8 + g8*aK + g9*ha + int64(uint64(he)>>(uint(B)%64)) + int64(uint64(hf)>>(uint(B)%64))
						*(*int64)(unsafe.Add(a, uint32(c9))) = hd&aL | hf<<(uint(B)%64)
						m1 = *(*int64)(unsafe.Add(a, uint32(b)+344))
						hg = aJ * aK
						cu = m1 + hg<<1
						hh = (int64(uint64(cu)>>37) ^ cu) * 1609587791953885689
						*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(hh)>>32) ^ hh
						hi = int64(uint64(cu)>>3) ^ hg
						hj = (int64(uint64(hi)>>35) ^ hi) * -6939452855193903323
						*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(hj)>>28) ^ hj
					} else {
						if d != 0 {
							db = 1
							lQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+g-db))))
							lR = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(g)>>(uint(db)%32))))))
							lS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
							dc = 16
							bV = 8
							ak = lQ | (lR<<24 | lS<<(uint(dc)%32)) | g<<(uint(bV)%32)
							hk = e + 2267503259
							hl = 33
							hm = -4417276706812531889
							hn = (base.I64_extend_i32_u(ak) ^ int64(uint64(hk)>>(uint(hl)%64)) ^ hk) * hm
							ho = 29
							hp = 1609587929392839161
							hq = (int64(uint64(hn)>>(uint(ho)%64)) ^ hn) * hp
							hr = 32
							*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(hq)>>(uint(hr)%64)) ^ hq
							hs = 808198283 - e
							ht = (base.I64_extend_i32_u(base.I32_rotl(int32(uint32((ak^base.I32_rotr(ak, dc))&-16711936)>>(uint(bV)%32))^base.I32_rotr(ak, bV), int32(13))) ^ int64(uint64(hs)>>(uint(hl)%64)) ^ hs) * hm
							hu = (int64(uint64(ht)>>(uint(ho)%64)) ^ ht) * hp
							*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(hu)>>(uint(hr)%64)) ^ hu
						} else {
							hv = e ^ -7613947547284439735
							hw = 33
							hx = -4417276706812531889
							hy = (int64(uint64(hv)>>(uint(hw)%64)) ^ hv) * hx
							hz = 29
							hA = 1609587929392839161
							hB = (int64(uint64(hy)>>(uint(hz)%64)) ^ hy) * hA
							hC = 32
							*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(hB)>>(uint(hC)%64)) ^ hB
							hD = e ^ 7507096552062056628
							hE = (int64(uint64(hD)>>(uint(hw)%64)) ^ hD) * hx
							hF = (int64(uint64(hE)>>(uint(hz)%64)) ^ hE) * hA
							*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(hF)>>(uint(hC)%64)) ^ hF
						}
					}
				}
			} else {
				if uint64(d) <= 128 {
					aM = d * -7046029288634856825
					if uint64(d) < 33 {
						iJ = aM
						iK = 0
					} else {
						if uint64(d) < 65 {
							in = aM
							io = 0
						} else {
							if uint64(d) < 97 {
								h0 = aM
								h1 = 0
							} else {
								dd = b + 464
								hG = *(*int64)(unsafe.Add(a, uint32(l1)+312))
								aN = hG ^ (2111919702937427193 - e)
								hH = 0
								hI = *(*int64)(unsafe.Add(a, uint32(l1)+304))
								aO = hI ^ (e + 4554437623014685352)
								P = 32
								hJ = int64(uint64(aO) >> (uint(P) % 64))
								hK = int64(uint64(aN) >> (uint(P) % 64))
								aP = 4294967295
								hL = aO & aP
								hM = aN & aP
								hN = hL * hM
								hO = int64(uint64(hN)>>(uint(P)%64)) + hL*hK
								hP = hM*hJ + hO&aP
								*(*int64)(unsafe.Add(a, uint32(dd)+8)) = aN*hH + hH*aO + hJ*hK + int64(uint64(hO)>>(uint(P)%64)) + int64(uint64(hP)>>(uint(P)%64))
								*(*int64)(unsafe.Add(a, uint32(dd))) = hN&aP | hP<<(uint(P)%64)
								de = b + 448
								df = f + g
								hQ = *(*int64)(unsafe.Add(a, uint32(df-56)))
								aQ = hQ ^ (7238261902898274248 - e)
								hR = 0
								hS = *(*int64)(unsafe.Add(a, uint32(df+-64)))
								aR = hS ^ (e + 3556072174620004746)
								Q = 32
								hT = int64(uint64(aR) >> (uint(Q) % 64))
								hU = int64(uint64(aQ) >> (uint(Q) % 64))
								aS = 4294967295
								hV = aR & aS
								hW = aQ & aS
								hX = hV * hW
								hY = int64(uint64(hX)>>(uint(Q)%64)) + hV*hU
								hZ = hW*hT + hY&aS
								*(*int64)(unsafe.Add(a, uint32(de)+8)) = aQ*hR + hR*aR + hT*hU + int64(uint64(hY)>>(uint(Q)%64)) + int64(uint64(hZ)>>(uint(Q)%64))
								*(*int64)(unsafe.Add(a, uint32(de))) = hX&aS | hZ<<(uint(Q)%64)
								m2 = *(*int64)(unsafe.Add(a, uint32(b)+472))
								m3 = *(*int64)(unsafe.Add(a, uint32(b)+456))
								h0 = m2 ^ aN*aO + aM ^ (hQ + hS)
								h1 = m3 ^ (hG + hI ^ aQ*aR)
							}
							dg = b + 432
							h2 = *(*int64)(unsafe.Add(a, uint32(l1)+296))
							aT = h2 ^ (-6688317018830679928 - e)
							h3 = 0
							h4 = *(*int64)(unsafe.Add(a, uint32(l1)+288))
							aU = h4 ^ (e - 3818837453329782724)
							R = 32
							h5 = int64(uint64(aU) >> (uint(R) % 64))
							h6 = int64(uint64(aT) >> (uint(R) % 64))
							aV = 4294967295
							h7 = aU & aV
							h8 = aT & aV
							h9 = h7 * h8
							ia = int64(uint64(h9)>>(uint(R)%64)) + h7*h6
							ib = h8*h5 + ia&aV
							*(*int64)(unsafe.Add(a, uint32(dg)+8)) = aT*h3 + h3*aU + h5*h6 + int64(uint64(ia)>>(uint(R)%64)) + int64(uint64(ib)>>(uint(R)%64))
							*(*int64)(unsafe.Add(a, uint32(dg))) = h9&aV | ib<<(uint(R)%64)
							dh = b + 416
							di = f + g
							ic = *(*int64)(unsafe.Add(a, uint32(di-40)))
							aW = ic ^ (-2833645246901970632 - e)
							id = 0
							ie = *(*int64)(unsafe.Add(a, uint32(di-48)))
							aX = ie ^ (e + 5690594596133299313)
							S = 32
							ig = int64(uint64(aX) >> (uint(S) % 64))
							ih = int64(uint64(aW) >> (uint(S) % 64))
							aY = 4294967295
							ii = aX & aY
							ij = aW & aY
							ik = ii * ij
							il = int64(uint64(ik)>>(uint(S)%64)) + ii*ih
							im = ij*ig + il&aY
							*(*int64)(unsafe.Add(a, uint32(dh)+8)) = aW*id + id*aX + ig*ih + int64(uint64(il)>>(uint(S)%64)) + int64(uint64(im)>>(uint(S)%64))
							*(*int64)(unsafe.Add(a, uint32(dh))) = ik&aY | im<<(uint(S)%64)
							m4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
							m5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
							in = m4 ^ aU*aT + h0 ^ (ic + ie)
							io = m5 ^ aW*aX + h1 ^ (h2 + h4)
						}
						dj = b + 400
						ip = *(*int64)(unsafe.Add(a, uint32(l1)+280))
						aZ = ip ^ (2410270004345854594 - e)
						iq = 0
						ir = *(*int64)(unsafe.Add(a, uint32(l1)+272))
						a0 = ir ^ (e + 8711581037947681227)
						T = 32
						is = int64(uint64(a0) >> (uint(T) % 64))
						it = int64(uint64(aZ) >> (uint(T) % 64))
						a1 = 4294967295
						iu = a0 & a1
						iv = aZ & a1
						iw = iu * iv
						ix = int64(uint64(iw)>>(uint(T)%64)) + iu*it
						iy = iv*is + ix&a1
						*(*int64)(unsafe.Add(a, uint32(dj)+8)) = aZ*iq + iq*a0 + is*it + int64(uint64(ix)>>(uint(T)%64)) + int64(uint64(iy)>>(uint(T)%64))
						*(*int64)(unsafe.Add(a, uint32(dj))) = iw&a1 | iy<<(uint(T)%64)
						dk = b + 384
						dl = f + g
						iz = *(*int64)(unsafe.Add(a, uint32(dl-24)))
						a2 = iz ^ (5487137525590930912 - e)
						iA = 0
						iB = *(*int64)(unsafe.Add(a, uint32(dl-32)))
						a3 = iB ^ (e - 8204357891075471176)
						U = 32
						iC = int64(uint64(a3) >> (uint(U) % 64))
						iD = int64(uint64(a2) >> (uint(U) % 64))
						a4 = 4294967295
						iE = a3 & a4
						iF = a2 & a4
						iG = iE * iF
						iH = int64(uint64(iG)>>(uint(U)%64)) + iE*iD
						iI = iF*iC + iH&a4
						*(*int64)(unsafe.Add(a, uint32(dk)+8)) = a2*iA + iA*a3 + iC*iD + int64(uint64(iH)>>(uint(U)%64)) + int64(uint64(iI)>>(uint(U)%64))
						*(*int64)(unsafe.Add(a, uint32(dk))) = iG&a4 | iI<<(uint(U)%64)
						m6 = *(*int64)(unsafe.Add(a, uint32(b)+408))
						m7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
						iJ = m6 ^ a0*aZ + in ^ (iz + iB)
						iK = m7 ^ a2*a3 + io ^ (ip + ir)
					}
					dm = b + 368
					iL = *(*int64)(unsafe.Add(a, uint32(l1)+264))
					a5 = iL ^ (2066345149520216444 - e)
					iM = 0
					iN = *(*int64)(unsafe.Add(a, uint32(l1)+256))
					a6 = iN ^ (e - 4734510112055689544)
					V = 32
					iO = int64(uint64(a6) >> (uint(V) % 64))
					iP = int64(uint64(a5) >> (uint(V) % 64))
					a7 = 4294967295
					iQ = a6 & a7
					iR = a5 & a7
					iS = iQ * iR
					iT = int64(uint64(iS)>>(uint(V)%64)) + iQ*iP
					iU = iR*iO + iT&a7
					*(*int64)(unsafe.Add(a, uint32(dm)+8)) = a5*iM + iM*a6 + iO*iP + int64(uint64(iT)>>(uint(V)%64)) + int64(uint64(iU)>>(uint(V)%64))
					*(*int64)(unsafe.Add(a, uint32(dm))) = iS&a7 | iU<<(uint(V)%64)
					dn = b + 352
					do = f + g
					iV = *(*int64)(unsafe.Add(a, uint32(do-8)))
					a8 = iV ^ (2262974939099578482 - e)
					iW = 0
					iX = *(*int64)(unsafe.Add(a, uint32(do-16)))
					a9 = iX ^ (e - 2623469361688619810)
					W = 32
					iY = int64(uint64(a9) >> (uint(W) % 64))
					iZ = int64(uint64(a8) >> (uint(W) % 64))
					ba = 4294967295
					i0 = a9 & ba
					i1 = a8 & ba
					i2 = i0 * i1
					i3 = int64(uint64(i2)>>(uint(W)%64)) + i0*iZ
					i4 = i1*iY + i3&ba
					*(*int64)(unsafe.Add(a, uint32(dn)+8)) = a8*iW + iW*a9 + iY*iZ + int64(uint64(i3)>>(uint(W)%64)) + int64(uint64(i4)>>(uint(W)%64))
					*(*int64)(unsafe.Add(a, uint32(dn))) = i2&ba | i4<<(uint(W)%64)
					m8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
					i5 = m8 ^ a8*a9 + iK ^ (iL + iN)
					m9 = *(*int64)(unsafe.Add(a, uint32(b)+376))
					i6 = m9 ^ a6*a5 + iJ ^ (iV + iX)
					i7 = i5 + i6
					i8 = 37
					i9 = 1609587791953885689
					ja = (int64(uint64(i7)>>(uint(i8)%64)) ^ i7) * i9
					jb = 32
					*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(ja)>>(uint(jb)%64)) ^ ja
					jc = i6*-7046029288634856825 + (d-e)*-4417276706812531889 + i5*-8796714831421723037
					jd = (int64(uint64(jc)>>(uint(i8)%64)) ^ jc) * i9
					*(*int64)(unsafe.Add(a, uint32(b)+488)) = 0 - (int64(uint64(jd)>>(uint(jb)%64)) ^ jd)
				} else {
					Fn2296(m, b+480, f, g, 20809728, e)
					a = m.M
				}
			}
		} else {
			if uint64(d) <= 16 {
				if 9 <= uint64(d) {
					dp = b + 144
					je = *(*int64)(unsafe.Add(a, uint32(f+g-8)))
					na = *(*int64)(unsafe.Add(a, uint32(f)))
					nb = *(*int64)(unsafe.Add(a, uint32(c)+40))
					nc = *(*int64)(unsafe.Add(a, uint32(c)+32))
					bb = je ^ (na ^ (nb ^ nc))
					jf = 0
					ai = 32
					jg = 2654435761
					jh = int64(uint64(bb) >> (uint(ai) % 64))
					cv = 4294967295
					ji = 2246822535
					jj = bb & cv
					jk = ji * jj
					jl = int64(uint64(jk)>>(uint(ai)%64)) + ji*jh
					jm = jj*jg + jl&cv
					*(*int64)(unsafe.Add(a, uint32(dp)+8)) = bb*jf + jf + jg*jh + int64(uint64(jl)>>(uint(ai)%64)) + int64(uint64(jm)>>(uint(ai)%64))
					*(*int64)(unsafe.Add(a, uint32(dp))) = jk&cv | jm<<(uint(ai)%64)
					dq = b + 128
					nd = *(*int64)(unsafe.Add(a, uint32(b)+152))
					ne = *(*int64)(unsafe.Add(a, uint32(c)+56))
					nf = *(*int64)(unsafe.Add(a, uint32(c)+48))
					jn = je ^ (ne ^ nf)
					bc = 4294967295
					p = nd + (jn&bc*2246822519 + jn&-4294967296)
					jo = 56
					jp = 65280
					jq = 40
					jr = 16711680
					js = 24
					jt = 4278190080
					ju = 8
					bd = bb*-7046029288634856825 + d<<54 - 18014398509481984 ^ (p<<(uint(jo)%64) | p&jp<<(uint(jq)%64) | (p&jr<<(uint(js)%64) | p&jt<<(uint(ju)%64)) | (int64(uint64(p)>>(uint(ju)%64))&jt | int64(uint64(p)>>(uint(js)%64))&jr | (int64(uint64(p)>>(uint(jq)%64))&jp | int64(uint64(p)>>(uint(jo)%64)))))
					jv = 0
					aj = 32
					jw = 3266489917
					jx = int64(uint64(bd) >> (uint(aj) % 64))
					jy = 668265295
					jz = bd & bc
					jA = jy * jz
					jB = int64(uint64(jA)>>(uint(aj)%64)) + jy*jx
					jC = jz*jw + jB&bc
					*(*int64)(unsafe.Add(a, uint32(dq)+8)) = bd*jv + jv + jw*jx + int64(uint64(jB)>>(uint(aj)%64)) + int64(uint64(jC)>>(uint(aj)%64))
					*(*int64)(unsafe.Add(a, uint32(dq))) = jA&bc | jC<<(uint(aj)%64)
					jD = -4417276706812531889
					jE = bd * jD
					jF = 37
					jG = 1609587791953885689
					jH = (int64(uint64(jE)>>(uint(jF)%64)) ^ jE) * jG
					jI = 32
					*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(jH)>>(uint(jI)%64)) ^ jH
					ng = *(*int64)(unsafe.Add(a, uint32(b)+136))
					jJ = ng + p*jD
					jK = (int64(uint64(jJ)>>(uint(jF)%64)) ^ jJ) * jG
					*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(jK)>>(uint(jI)%64)) ^ jK
				} else {
					if 4 <= uint64(d) {
						dr = b + 160
						nh = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
						ni = int64(*(*uint32)(unsafe.Add(a, uint32(f+g-4))))
						G = 32
						nj = *(*int64)(unsafe.Add(a, uint32(c)+24))
						nk = *(*int64)(unsafe.Add(a, uint32(c)+16))
						be = nh | ni<<(uint(G)%64) ^ (nj ^ nk)
						jL = 0
						bf = d<<2 - 7046029288634856825
						jM = int64(uint64(bf) >> (uint(G) % 64))
						jN = int64(uint64(be) >> (uint(G) % 64))
						bg = 4294967295
						jO = bf & bg
						jP = be & bg
						jQ = jO * jP
						jR = int64(uint64(jQ)>>(uint(G)%64)) + jO*jN
						jS = jP*jM + jR&bg
						*(*int64)(unsafe.Add(a, uint32(dr)+8)) = be*jL + jL*bf + jM*jN + int64(uint64(jR)>>(uint(G)%64)) + int64(uint64(jS)>>(uint(G)%64))
						*(*int64)(unsafe.Add(a, uint32(dr))) = jQ&bg | jS<<(uint(G)%64)
						nl = *(*int64)(unsafe.Add(a, uint32(b)+168))
						jT = be * bf
						cw = nl + jT<<1
						jU = (int64(uint64(cw)>>37) ^ cw) * 1609587791953885689
						*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(jU)>>32) ^ jU
						jV = int64(uint64(cw)>>3) ^ jT
						jW = (int64(uint64(jV)>>35) ^ jV) * -6939452855193903323
						*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(jW)>>28) ^ jW
					} else {
						if d != 0 {
							ds = 1
							lT = int32(*(*uint8)(unsafe.Add(a, uint32(f+g-ds))))
							lU = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(g)>>(uint(ds)%32))))))
							lV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
							dt = 16
							bW = 8
							al = lT | (lU<<24 | lV<<(uint(dt)%32)) | g<<(uint(bW)%32)
							lW = *(*int32)(unsafe.Add(a, uint32(c)+4))
							lX = *(*int32)(unsafe.Add(a, uint32(c)))
							jX = -4417276706812531889
							jY = base.I64_extend_i32_u(al^(lW^lX)) * jX
							jZ = 29
							j0 = 1609587929392839161
							j1 = (int64(uint64(jY)>>(uint(jZ)%64)) ^ jY) * j0
							j2 = 32
							*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(j1)>>(uint(j2)%64)) ^ j1
							lY = *(*int32)(unsafe.Add(a, uint32(c)+12))
							lZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
							j3 = base.I64_extend_i32_u(lY^lZ^base.I32_rotl(int32(uint32((al^base.I32_rotr(al, dt))&-16711936)>>(uint(bW)%32))^base.I32_rotr(al, bW), int32(13))) * jX
							j4 = (int64(uint64(j3)>>(uint(jZ)%64)) ^ j3) * j0
							*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(j4)>>(uint(j2)%64)) ^ j4
						} else {
							nm = *(*int64)(unsafe.Add(a, uint32(c)+88))
							nn = *(*int64)(unsafe.Add(a, uint32(c)+80))
							j5 = nm ^ nn
							j6 = 33
							j7 = -4417276706812531889
							j8 = (int64(uint64(j5)>>(uint(j6)%64)) ^ j5) * j7
							j9 = 29
							ka = 1609587929392839161
							kb = (int64(uint64(j8)>>(uint(j9)%64)) ^ j8) * ka
							kc = 32
							*(*int64)(unsafe.Add(a, uint32(b)+488)) = int64(uint64(kb)>>(uint(kc)%64)) ^ kb
							no = *(*int64)(unsafe.Add(a, uint32(c)+72))
							np = *(*int64)(unsafe.Add(a, uint32(c)+64))
							kd = no ^ np
							ke = (int64(uint64(kd)>>(uint(j6)%64)) ^ kd) * j7
							kf = (int64(uint64(ke)>>(uint(j9)%64)) ^ ke) * ka
							*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(kf)>>(uint(kc)%64)) ^ kf
						}
					}
				}
			} else {
				if uint64(d) <= 128 {
					bh = d * -7046029288634856825
					if uint64(d) < 33 {
						li = bh
						lj = 0
					} else {
						if uint64(d) < 65 {
							kW = bh
							kX = 0
						} else {
							if uint64(d) < 97 {
								kA = bh
								kB = 0
							} else {
								du = b + 288
								kg = *(*int64)(unsafe.Add(a, uint32(l1)+312))
								nq = *(*int64)(unsafe.Add(a, uint32(c)+104))
								bi = kg ^ nq
								kh = 0
								ki = *(*int64)(unsafe.Add(a, uint32(l1)+304))
								nr = *(*int64)(unsafe.Add(a, uint32(c)+96))
								bj = ki ^ nr
								X = 32
								kj = int64(uint64(bj) >> (uint(X) % 64))
								kk = int64(uint64(bi) >> (uint(X) % 64))
								bk = 4294967295
								kl = bj & bk
								km = bi & bk
								kn = kl * km
								ko = int64(uint64(kn)>>(uint(X)%64)) + kl*kk
								kp = km*kj + ko&bk
								*(*int64)(unsafe.Add(a, uint32(du)+8)) = bi*kh + kh*bj + kj*kk + int64(uint64(ko)>>(uint(X)%64)) + int64(uint64(kp)>>(uint(X)%64))
								*(*int64)(unsafe.Add(a, uint32(du))) = kn&bk | kp<<(uint(X)%64)
								dv = b + 272
								dw = f + g
								kq = *(*int64)(unsafe.Add(a, uint32(dw-56)))
								ns = *(*int64)(unsafe.Add(a, uint32(c)+120))
								bl = kq ^ ns
								kr = 0
								ks = *(*int64)(unsafe.Add(a, uint32(dw+-64)))
								nt = *(*int64)(unsafe.Add(a, uint32(c)+112))
								bm = ks ^ nt
								Y = 32
								kt = int64(uint64(bm) >> (uint(Y) % 64))
								ku = int64(uint64(bl) >> (uint(Y) % 64))
								bn = 4294967295
								kv = bm & bn
								kw = bl & bn
								kx = kv * kw
								ky = int64(uint64(kx)>>(uint(Y)%64)) + kv*ku
								kz = kw*kt + ky&bn
								*(*int64)(unsafe.Add(a, uint32(dv)+8)) = bl*kr + kr*bm + kt*ku + int64(uint64(ky)>>(uint(Y)%64)) + int64(uint64(kz)>>(uint(Y)%64))
								*(*int64)(unsafe.Add(a, uint32(dv))) = kx&bn | kz<<(uint(Y)%64)
								nu = *(*int64)(unsafe.Add(a, uint32(b)+296))
								nv = *(*int64)(unsafe.Add(a, uint32(b)+280))
								kA = nu ^ bi*bj + bh ^ (ks + kq)
								kB = nv ^ (kg + ki ^ bl*bm)
							}
							dx = b + 256
							kC = *(*int64)(unsafe.Add(a, uint32(l1)+296))
							nw = *(*int64)(unsafe.Add(a, uint32(c)+72))
							bo = kC ^ nw
							kD = 0
							kE = *(*int64)(unsafe.Add(a, uint32(l1)+288))
							nx = *(*int64)(unsafe.Add(a, uint32(c)+64))
							bp = kE ^ nx
							Z = 32
							kF = int64(uint64(bp) >> (uint(Z) % 64))
							kG = int64(uint64(bo) >> (uint(Z) % 64))
							bq = 4294967295
							kH = bp & bq
							kI = bo & bq
							kJ = kH * kI
							kK = int64(uint64(kJ)>>(uint(Z)%64)) + kH*kG
							kL = kI*kF + kK&bq
							*(*int64)(unsafe.Add(a, uint32(dx)+8)) = bo*kD + kD*bp + kF*kG + int64(uint64(kK)>>(uint(Z)%64)) + int64(uint64(kL)>>(uint(Z)%64))
							*(*int64)(unsafe.Add(a, uint32(dx))) = kJ&bq | kL<<(uint(Z)%64)
							dy = b + 240
							dz = f + g
							kM = *(*int64)(unsafe.Add(a, uint32(dz-40)))
							ny = *(*int64)(unsafe.Add(a, uint32(c)+88))
							br = kM ^ ny
							kN = 0
							kO = *(*int64)(unsafe.Add(a, uint32(dz-48)))
							nz = *(*int64)(unsafe.Add(a, uint32(c)+80))
							bs = kO ^ nz
							aa = 32
							kP = int64(uint64(bs) >> (uint(aa) % 64))
							kQ = int64(uint64(br) >> (uint(aa) % 64))
							bt = 4294967295
							kR = bs & bt
							kS = br & bt
							kT = kR * kS
							kU = int64(uint64(kT)>>(uint(aa)%64)) + kR*kQ
							kV = kS*kP + kU&bt
							*(*int64)(unsafe.Add(a, uint32(dy)+8)) = br*kN + kN*bs + kP*kQ + int64(uint64(kU)>>(uint(aa)%64)) + int64(uint64(kV)>>(uint(aa)%64))
							*(*int64)(unsafe.Add(a, uint32(dy))) = kT&bt | kV<<(uint(aa)%64)
							nA = *(*int64)(unsafe.Add(a, uint32(b)+264))
							nB = *(*int64)(unsafe.Add(a, uint32(b)+248))
							kW = nA ^ bo*bp + kA ^ (kM + kO)
							kX = nB ^ br*bs + kB ^ (kC + kE)
						}
						dA = b + 224
						kY = *(*int64)(unsafe.Add(a, uint32(l1)+280))
						nC = *(*int64)(unsafe.Add(a, uint32(c)+40))
						bu = kY ^ nC
						kZ = 0
						k0 = *(*int64)(unsafe.Add(a, uint32(l1)+272))
						nD = *(*int64)(unsafe.Add(a, uint32(c)+32))
						bv = k0 ^ nD
						ab = 32
						k1 = int64(uint64(bv) >> (uint(ab) % 64))
						k2 = int64(uint64(bu) >> (uint(ab) % 64))
						bw = 4294967295
						k3 = bv & bw
						k4 = bu & bw
						k5 = k3 * k4
						k6 = int64(uint64(k5)>>(uint(ab)%64)) + k3*k2
						k7 = k4*k1 + k6&bw
						*(*int64)(unsafe.Add(a, uint32(dA)+8)) = bu*kZ + kZ*bv + k1*k2 + int64(uint64(k6)>>(uint(ab)%64)) + int64(uint64(k7)>>(uint(ab)%64))
						*(*int64)(unsafe.Add(a, uint32(dA))) = k5&bw | k7<<(uint(ab)%64)
						dB = b + 208
						dC = f + g
						k8 = *(*int64)(unsafe.Add(a, uint32(dC-24)))
						nE = *(*int64)(unsafe.Add(a, uint32(c)+56))
						bx = k8 ^ nE
						k9 = 0
						la = *(*int64)(unsafe.Add(a, uint32(dC-32)))
						nF = *(*int64)(unsafe.Add(a, uint32(c)+48))
						by = la ^ nF
						ac = 32
						lb = int64(uint64(by) >> (uint(ac) % 64))
						lc = int64(uint64(bx) >> (uint(ac) % 64))
						bz = 4294967295
						ld = by & bz
						le = bx & bz
						lf = ld * le
						lg = int64(uint64(lf)>>(uint(ac)%64)) + ld*lc
						lh = le*lb + lg&bz
						*(*int64)(unsafe.Add(a, uint32(dB)+8)) = bx*k9 + k9*by + lb*lc + int64(uint64(lg)>>(uint(ac)%64)) + int64(uint64(lh)>>(uint(ac)%64))
						*(*int64)(unsafe.Add(a, uint32(dB))) = lf&bz | lh<<(uint(ac)%64)
						nG = *(*int64)(unsafe.Add(a, uint32(b)+232))
						nH = *(*int64)(unsafe.Add(a, uint32(b)+216))
						li = nG ^ bu*bv + kW ^ (k8 + la)
						lj = nH ^ bx*by + kX ^ (kY + k0)
					}
					dD = b + 192
					lk = *(*int64)(unsafe.Add(a, uint32(l1)+264))
					nI = *(*int64)(unsafe.Add(a, uint32(c)+8))
					bA = lk ^ nI
					ll = 0
					lm = *(*int64)(unsafe.Add(a, uint32(l1)+256))
					nJ = *(*int64)(unsafe.Add(a, uint32(c)))
					bB = lm ^ nJ
					ad = 32
					ln = int64(uint64(bB) >> (uint(ad) % 64))
					lo = int64(uint64(bA) >> (uint(ad) % 64))
					bC = 4294967295
					lp = bB & bC
					lq = bA & bC
					lr = lp * lq
					ls = int64(uint64(lr)>>(uint(ad)%64)) + lp*lo
					lt = lq*ln + ls&bC
					*(*int64)(unsafe.Add(a, uint32(dD)+8)) = bA*ll + ll*bB + ln*lo + int64(uint64(ls)>>(uint(ad)%64)) + int64(uint64(lt)>>(uint(ad)%64))
					*(*int64)(unsafe.Add(a, uint32(dD))) = lr&bC | lt<<(uint(ad)%64)
					dE = b + 176
					dF = f + g
					lu = *(*int64)(unsafe.Add(a, uint32(dF-8)))
					nK = *(*int64)(unsafe.Add(a, uint32(c)+24))
					bD = lu ^ nK
					lv = 0
					lw = *(*int64)(unsafe.Add(a, uint32(dF-16)))
					nL = *(*int64)(unsafe.Add(a, uint32(c)+16))
					bE = lw ^ nL
					ae = 32
					lx = int64(uint64(bE) >> (uint(ae) % 64))
					ly = int64(uint64(bD) >> (uint(ae) % 64))
					bF = 4294967295
					lz = bE & bF
					lA = bD & bF
					lB = lz * lA
					lC = int64(uint64(lB)>>(uint(ae)%64)) + lz*ly
					lD = lA*lx + lC&bF
					*(*int64)(unsafe.Add(a, uint32(dE)+8)) = bD*lv + lv*bE + lx*ly + int64(uint64(lC)>>(uint(ae)%64)) + int64(uint64(lD)>>(uint(ae)%64))
					*(*int64)(unsafe.Add(a, uint32(dE))) = lB&bF | lD<<(uint(ae)%64)
					nM = *(*int64)(unsafe.Add(a, uint32(b)+184))
					lE = nM ^ bD*bE + lj ^ (lk + lm)
					nN = *(*int64)(unsafe.Add(a, uint32(b)+200))
					lF = nN ^ bA*bB + li ^ (lu + lw)
					lG = lE + lF
					lH = 37
					lI = 1609587791953885689
					lJ = (int64(uint64(lG)>>(uint(lH)%64)) ^ lG) * lI
					lK = 32
					*(*int64)(unsafe.Add(a, uint32(b)+480)) = int64(uint64(lJ)>>(uint(lK)%64)) ^ lJ
					lL = lF*-7046029288634856825 + d*-4417276706812531889 + lE*-8796714831421723037
					lM = (int64(uint64(lL)>>(uint(lH)%64)) ^ lL) * lI
					*(*int64)(unsafe.Add(a, uint32(b)+488)) = 0 - (int64(uint64(lM)>>(uint(lK)%64)) ^ lM)
				} else {
					Fn2296(m, b+480, f, g, c, 0)
					a = m.M
				}
			}
		}
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+480))
	bG = 56
	bH = 65280
	bI = 40
	bJ = 16711680
	bK = 24
	bL = 4278190080
	bM = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C<<(uint(bG)%64) | C&bH<<(uint(bI)%64) | (C&bJ<<(uint(bK)%64) | C&bL<<(uint(bM)%64)) | (int64(uint64(C)>>(uint(bM)%64))&bL | int64(uint64(C)>>(uint(bK)%64))&bJ | (int64(uint64(C)>>(uint(bI)%64))&bH | int64(uint64(C)>>(uint(bG)%64))))
	D = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D<<(uint(bG)%64) | D&bH<<(uint(bI)%64) | (D&bJ<<(uint(bK)%64) | D&bL<<(uint(bM)%64)) | (int64(uint64(D)>>(uint(bM)%64))&bL | int64(uint64(D)>>(uint(bK)%64))&bJ | (int64(uint64(D)>>(uint(bI)%64))&bH | int64(uint64(D)>>(uint(bG)%64))))
	m.G0 = b + 560
	return
}
func Fn4186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ch, ci, cj, ck, cl, cm, am, cn, co, cp, an, cq, ao, ap, h, aq int32
	var cr, ar, cs, ct, cu, as, at, au, av, x, cv, n, cw, aw, cx, cy int32
	var X, y, cz, ax, z, ay, cA, az, cB, aA, cC, A, cD, o, cE, aB int32
	var cF, cG, Y, B, cH, aC, C, aD, cI, aE, cJ, aF, cK, aG, aH, D int32
	var cL, p, cM, aI, cN, cO, Z, E, cP, aJ, F, aK, cQ, aL, cR, aM int32
	var cS, i, aN, cT, aO, cU, cV, aP, cW, aQ, aR, aS, aT, aU, cX, aV int32
	var aa, aW, ab, cY, aX, aY, aZ, ac, a0, b, cZ, a1, a2, c0, a3, a4 int32
	var a5, g, a6, a7, a8, a9, ba, c1, bb, bc, c2, bd, j, be, c3, bf int32
	var c4, c5, bg, c6, c7, q, c8, bh, c9, da, db, dc, bi, bj, bk, ad int32
	var bl, bm, bn, dd, bo, bp, c, d, bq, de, br, df, dg, dh, r, di int32
	var bs, dj, dk, ae, G, dl, bt, H, bu, dm, bv, dn, bw, do, dp, k int32
	var I, dq, s, dr, bx, ds, dt, af, J, du, by, K, bz, dv, bA, dw int32
	var bB, dx, bC, bD, ag, bE, f, e, bF, dy, bG, dz, dA, dB, t, dC int32
	var bH, dD, dE, ah, L, dF, bI, N, bJ, dG, bK, dH, bL, dI, bM, dJ int32
	var bN, bO, ai, bP, dK, bQ, bR, bS, bT, dL, bU, dM, O, dN, u, dO int32
	var bV, dP, dQ, aj, P, dR, bW, Q, bX, dS, bY, dT, bZ, dU, R, dV int32
	var v, dW, b0, dX, dY, ak, S, dZ, b1, T, b2, d0, b3, d1, b4, d2 int32
	var b5, U, d3, w, d4, b6, d5, d6, al, V, d7, b7, W, b8, d8, b9 int32
	var d9, ca, ea, l, cb, eb, cc, ec, ed, cd, ee, ce, cf, cg, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	ch = m.G0
	m.G0 = ch - 32
	ci = m.G0
	if ci < 0 {
		goto v
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if cj == 0 {
		goto w
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = an
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq & -129
	ao = 36
	ap = an
x:
	*(*int32)(unsafe.Add(a, uint32(l0+ao))) = ap
y:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(aq) <= uint32(h) {
		goto z
	}
A:
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	cs = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	if uint32(cs) <= uint32(h) {
		goto B
	}
C:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if cu != 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aT != 0 {
		goto E
	}
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aV == 0 {
		goto q
	}
	aa = l2 + aV
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aa
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aW == 0 {
		goto q
	}
	ab = aa
G:
	Fn4193(m, ab, l1, l2)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aX = ab + 16
	if uint32(aX) < uint32(aa+aW<<4) {
		ab = aX
		goto G
	}
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aY == 0 {
		goto H
	}
	aZ = l2 + aY
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aZ
	ac = aZ
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if a0 != 0 {
		goto J
	}
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bj != 0 {
		goto L
	}
M:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bk == 0 {
		goto r
	}
	ad = l2 + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ad
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = 31
	bn = bl << 18 >> (uint(bm) % 32) & -20
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bo = 20
	bp = dd*bo + bl<<17>>(uint(bm)%32)&bo
	if bp <= bn {
		goto r
	}
	c = ad + bn
N:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(bq) <= uint32(d) {
		goto O
	}
P:
	br = *(*int32)(unsafe.Add(a, _consts[18]))
	df = *(*int32)(unsafe.Add(a, uint32(br)+128))
	if uint32(df) <= uint32(d) {
		goto Q
	}
	if d == 0 {
		goto c
	}
R:
	if d&1 != 0 {
		goto S
	}
	H = l2 + d
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	bu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dm == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bu | 64
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	dn = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dn & -257
U:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	do = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = do & -33
c:
	Fn4197(m, c+4, l1, l2)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	k = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if I == 0 {
		goto g
	}
	if I&1 != 0 {
		goto V
	}
	K = l2 + I
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dv == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bz | 64
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	dw = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dw & -257
X:
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	dx = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = dx & -33
g:
	bC = c + 20
	if uint32(bC) < uint32(ad+bp) {
		c = bC
		goto N
	}
r:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bD == 0 {
		goto s
	}
	ag = l2 + bD
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ag
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bE <= 0 {
		goto s
	}
	f = ag
Y:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(bF) <= uint32(e) {
		goto Z
	}
aa:
	bG = *(*int32)(unsafe.Add(a, _consts[18]))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if uint32(dz) <= uint32(e) {
		goto ab
	}
	if e == 0 {
		goto d
	}
ac:
	if e&1 != 0 {
		goto ad
	}
	N = l2 + e
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dG == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bJ | 64
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	dH = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dH & -257
af:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	dI = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = dI & -33
d:
	bM = f + 4
	if uint32(bM) < uint32(ag+bE<<2) {
		f = bM
		goto Y
	}
s:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if dJ != 0 {
		goto ag
	}
ah:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		goto h
	}
	if O&1 != 0 {
		goto ai
	}
	Q = l2 + O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dS == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bX | 64
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = dT & -257
ak:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = dU & -33
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if R == 0 {
		goto i
	}
	if R&1 != 0 {
		goto al
	}
	T = l2 + R
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = T
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if d0 == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b2 | 64
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d1 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = d1 & -257
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = d2 & -33
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b5 != 0 {
		goto ao
	}
ap:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if U == 0 {
		goto j
	}
	if U&1 != 0 {
		goto aq
	}
	W = l2 + U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if d8 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b8 | 64
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = d9 & -257
as:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ea & -33
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(cb) <= uint32(l) {
		goto at
	}
au:
	cc = *(*int32)(unsafe.Add(a, _consts[18]))
	ec = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if uint32(ec) <= uint32(l) {
		goto av
	}
aw:
	cd = l2 + l
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cd
	Fn4184(m, cd, l1, l2, 3177, 0)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
k:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ce != 0 {
		goto ax
	}
ay:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cf != 0 {
		goto az
	}
aA:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cg == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + cg
e:
	eG = m.G0
	m.G0 = eG + 32
	return
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if l1+4 == l0 {
		goto aB
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck | 128
	cl = Fn11877(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	am = cl
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = am
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cn == 0 {
		goto y
	}
	co = Fn11877(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ao = 72
	ap = co
	goto x
aB:
	am = 0
	goto aC
a:
	return
aD:
	Fn4236(m, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, eE, -1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn4236(m, 0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, eB, -1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn4236(m, 0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, ey, -1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn4236(m, 0)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, ev, -1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn4236(m, 0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, es, -1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn4236(m, 0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, ep, -1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn4236(m, 0)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, em, -1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn4236(m, 0)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, ej, -1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn4236(m, 0)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, eg, -1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(h) <= uint32(aq+cr) {
		goto e
	}
	goto A
B:
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	if uint32(h) < uint32(ct) {
		goto e
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if as != 0 {
		goto aM
	}
aN:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if at != 0 {
		goto aO
	}
aP:
	if h != 0 {
		goto aQ
	}
aR:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != 0 {
		goto aS
	}
aT:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if av != 0 {
		goto aU
	}
aV:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto l
	}
	if x&1 != 0 {
		goto aW
	}
	z = l2 + x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if cA == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ay | 64
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cB & -257
aY:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cC & -33
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto m
	}
	if A&1 != 0 {
		goto aZ
	}
	C = l2 + A
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = C
	aD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if cI == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aD | 64
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cJ & -257
a1:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = cK & -33
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aG != 0 {
		goto a2
	}
a3:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aH != 0 {
		goto a4
	}
a5:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if D == 0 {
		goto n
	}
	if D&1 != 0 {
		goto a6
	}
	F = l2 + D
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	aK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if cQ == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aK | 64
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cR & -257
a8:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = cS & -33
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(aN) <= uint32(i) {
		goto a9
	}
ba:
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	cU = *(*int32)(unsafe.Add(a, uint32(aO)+128))
	if uint32(cU) <= uint32(i) {
		goto bb
	}
bc:
	aP = l2 + i
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aP
	Fn4184(m, aP, l1, l2, 3177, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aQ != 0 {
		goto bd
	}
be:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aR != 0 {
		goto bf
	}
bg:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aS == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2 + aS
	goto e
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l2 + as
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l2 + at
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2 + h
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l2 + au
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l2 + av
	goto aV
aW:
	cv = *(*int32)(unsafe.Add(a, _consts[20]))
	n = cv + x&-2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if cw != 0 {
		goto bh
	}
	aw = Fn4238(m, n)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if n == aw {
		goto bi
	}
	ax = aw
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	goto l
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto l
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = cy + 17
	y = Fn4222(m, X)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if y == 0 {
		goto aD
	}
	if X != 0 {
		goto bk
	}
bl:
	*(*int64)(unsafe.Add(a, uint32(y))) = 2018634629121
	ax = y
	goto bj
bk:
	base.MemoryCopy(m, y, n, X)
	goto bl
aX:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ay | 320
	goto aY
aZ:
	cD = *(*int32)(unsafe.Add(a, _consts[20]))
	o = cD + A&-2
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if cE != 0 {
		goto bm
	}
	aB = Fn4238(m, o)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if o == aB {
		goto bn
	}
	aC = aB
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aC
	goto m
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = o
	goto m
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = cG + 17
	B = Fn4222(m, Y)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if B == 0 {
		goto aE
	}
	if Y != 0 {
		goto bp
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(B))) = 2018634629121
	aC = B
	goto bo
bp:
	base.MemoryCopy(m, B, o, Y)
	goto bq
a0:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aD | 320
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2 + aG
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2 + aH
	goto a5
a6:
	cL = *(*int32)(unsafe.Add(a, _consts[20]))
	p = cL + D&-2
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if cM != 0 {
		goto br
	}
	aI = Fn4238(m, p)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if p == aI {
		goto bs
	}
	aJ = aI
bt:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aJ
	goto n
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	goto n
bs:
	cO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Z = cO + 17
	E = Fn4222(m, Z)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if E == 0 {
		goto aF
	}
	if Z != 0 {
		goto bu
	}
bv:
	*(*int64)(unsafe.Add(a, uint32(E))) = 2018634629121
	aJ = E
	goto bt
bu:
	base.MemoryCopy(m, E, p, Z)
	goto bv
a7:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aK | 320
	goto a8
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(i) <= uint32(aN+cT) {
		goto o
	}
	goto ba
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(aO)+132))
	if uint32(i) < uint32(cV) {
		goto o
	}
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l2 + aQ
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 + aR
	goto bg
E:
	aU = l2 + aT
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aU
	Fn4184(m, aU, l1, l2, 3180, 1104)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto F
H:
	ac = 0
	goto I
J:
	b = ac
bw:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+25))))
	if cZ != 1 {
		goto t
	}
	a1 = b + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = l2 + a2
t:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+26))))
	if c0 != 1 {
		goto u
	}
	a3 = b + 8
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = l2 + a4
u:
	a5 = b + 24
	g = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	switch g - 42 {
	case 0, 120:
		goto bx
	case 1, 2, 4, 5, 35, 83, 109, 110, 127:
		goto by
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 111, 112, 113, 114, 115, 116, 117, 118, 119, 121, 122, 123, 124, 125, 126:
		q = g
		goto f
	case 65:
		goto bz
	case 95:
		goto bA
	default:
	}
	a6 = g - 198
	if 10 < uint32(a6) {
		q = g
		goto f
	}
	if int32(1)<<(uint(a6)%32)&1057 == 0 {
		q = g
		goto f
	}
by:
	a7 = b + 8
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = l2 + a8
p:
	if g != 137 {
		q = g
		goto f
	}
bA:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if c2 != 210 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	if j == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(be) <= uint32(j) {
		goto bB
	}
bC:
	bf = *(*int32)(unsafe.Add(a, _consts[18]))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if uint32(c4) <= uint32(j) {
		goto bD
	}
bE:
	bg = l2 + j
	*(*int32)(unsafe.Add(a, uint32(bd))) = bg
	Fn4184(m, bg, l1, l2, 3177, 0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	q = c7
f:
	if q&255 != 212 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if c8 != 1 {
		goto b
	}
	bh = b + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = c9 & -3
b:
	da = *(*int32)(unsafe.Add(a, _consts[21]))
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	dc = *(*int32)(unsafe.Add(a, uint32(da+db<<2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	bi = b + 28
	if uint32(bi) < uint32(ac+a0*28) {
		b = bi
		goto bw
	}
	goto K
bz:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if c1&1 != 0 {
		goto b
	}
	bb = b + 8
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = l2 + bc
	goto b
bx:
	a9 = b + 4
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = l2 + ba
	goto p
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(j) <= uint32(be+c3) {
		goto b
	}
	goto bC
bD:
	c5 = *(*int32)(unsafe.Add(a, uint32(bf)+132))
	if uint32(j) < uint32(c5) {
		goto b
	}
	goto bE
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2 + bj
	goto M
O:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(bq+de) {
		goto c
	}
	goto P
Q:
	if d == 0 {
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(br)+132))
	if uint32(dg) <= uint32(d) {
		goto R
	}
	goto c
S:
	dh = *(*int32)(unsafe.Add(a, _consts[20]))
	r = dh + d&-2
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if di != 0 {
		goto bF
	}
	bs = Fn4238(m, r)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if r == bs {
		goto bG
	}
	bt = bs
bH:
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	goto c
bF:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto c
bG:
	dk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = dk + 17
	G = Fn4222(m, ae)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if G == 0 {
		goto aL
	}
	if ae != 0 {
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(G))) = 2018634629121
	bt = G
	goto bH
bI:
	base.MemoryCopy(m, G, r, ae)
	goto bJ
T:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bu | 320
	goto U
V:
	dq = *(*int32)(unsafe.Add(a, _consts[20]))
	s = dq + I&-2
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dr != 0 {
		goto bK
	}
	bx = Fn4238(m, s)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if s == bx {
		goto bL
	}
	by = bx
bM:
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	goto g
bK:
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	goto g
bL:
	dt = *(*int32)(unsafe.Add(a, uint32(s)+12))
	af = dt + 17
	J = Fn4222(m, af)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if J == 0 {
		goto aK
	}
	if af != 0 {
		goto bN
	}
bO:
	*(*int64)(unsafe.Add(a, uint32(J))) = 2018634629121
	by = J
	goto bM
bN:
	base.MemoryCopy(m, J, s, af)
	goto bO
W:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bz | 320
	goto X
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(bF+dy) {
		goto d
	}
	goto aa
ab:
	if e == 0 {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+132))
	if uint32(dA) <= uint32(e) {
		goto ac
	}
	goto d
ad:
	dB = *(*int32)(unsafe.Add(a, _consts[20]))
	t = dB + e&-2
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dC != 0 {
		goto bP
	}
	bH = Fn4238(m, t)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if t == bH {
		goto bQ
	}
	bI = bH
bR:
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	goto d
bP:
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	goto d
bQ:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = dE + 17
	L = Fn4222(m, ah)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if L == 0 {
		goto aJ
	}
	if ah != 0 {
		goto bS
	}
bT:
	*(*int64)(unsafe.Add(a, uint32(L))) = 2018634629121
	bI = L
	goto bR
bS:
	base.MemoryCopy(m, L, t, ah)
	goto bT
ae:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bJ | 320
	goto af
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if bN != 0 {
		goto bU
	}
bV:
	bO = 0
	ai = bO
	bP = bO
bW:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bQ = dK + ai
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != 0 {
		goto bX
	}
	bT = 0
bY:
	Fn4186(m, bT, l1, l2)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bU = bP + 1
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(bU) < uint32(dM) {
		ai = ai + 4
		bP = bU
		goto bW
	}
	goto ah
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l2 + bN
	goto bV
bX:
	bS = l2 + bR
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS
	bT = bS
	goto bY
ai:
	dN = *(*int32)(unsafe.Add(a, _consts[20]))
	u = dN + O&-2
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dO != 0 {
		goto bZ
	}
	bV = Fn4238(m, u)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if u == bV {
		goto b0
	}
	bW = bV
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bW
	goto h
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	goto h
b0:
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aj = dQ + 17
	P = Fn4222(m, aj)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if P == 0 {
		goto aI
	}
	if aj != 0 {
		goto b2
	}
b3:
	*(*int64)(unsafe.Add(a, uint32(P))) = 2018634629121
	bW = P
	goto b1
b2:
	base.MemoryCopy(m, P, u, aj)
	goto b3
aj:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bX | 320
	goto ak
al:
	dV = *(*int32)(unsafe.Add(a, _consts[20]))
	v = dV + R&-2
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if dW != 0 {
		goto b4
	}
	b0 = Fn4238(m, v)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if v == b0 {
		goto b5
	}
	b1 = b0
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b1
	goto i
b4:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = v
	goto i
b5:
	dY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ak = dY + 17
	S = Fn4222(m, ak)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if S == 0 {
		goto aH
	}
	if ak != 0 {
		goto b7
	}
b8:
	*(*int64)(unsafe.Add(a, uint32(S))) = 2018634629121
	b1 = S
	goto b6
b7:
	base.MemoryCopy(m, S, v, ak)
	goto b8
am:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b2 | 320
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2 + b5
	goto ap
aq:
	d3 = *(*int32)(unsafe.Add(a, _consts[20]))
	w = d3 + U&-2
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if d4 != 0 {
		goto b9
	}
	b6 = Fn4238(m, w)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if w == b6 {
		goto ca
	}
	b7 = b6
cb:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b7
	goto j
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	goto j
ca:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	al = d6 + 17
	V = Fn4222(m, al)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if V == 0 {
		goto aG
	}
	if al != 0 {
		goto cc
	}
cd:
	*(*int64)(unsafe.Add(a, uint32(V))) = 2018634629121
	b7 = V
	goto cb
cc:
	base.MemoryCopy(m, V, w, al)
	goto cd
ar:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b8 | 320
	goto as
at:
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(l) <= uint32(cb+eb) {
		goto k
	}
	goto au
av:
	ed = *(*int32)(unsafe.Add(a, uint32(cc)+132))
	if uint32(l) < uint32(ed) {
		goto k
	}
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l2 + ce
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2 + cf
	goto aA
}
func Fn4193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, c, i, y, z, d, A, j, B, C, h, f, D, k, g, l int32
	var E, n, F, o, G, b, p, H, q, I, J, r, s, K, e, t int32
	var L, u, N, O, v, P, w, Q, R, S int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x - 6 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 5:
		goto f
	case 6:
		goto g
	}
a:
	return
h:
	Fn4236(m, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, R, -1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + l2
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(t) <= uint32(e) {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if uint32(N) <= uint32(e) {
		goto k
	}
c:
	v = l2 + e
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	Fn4198(m, v+8, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(p) <= uint32(b) {
		goto l
	}
m:
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	I = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if uint32(I) <= uint32(b) {
		goto n
	}
o:
	if b != 0 {
		goto p
	}
	s = 0
q:
	Fn4184(m, s, l1, l2, 3180, 1104)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	i = c & 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if base.B2i32(i == 0)&base.B2i32(uint32(y) < uint32(c)) != 0 {
		goto a
	}
	if i != 0 {
		goto r
	}
	g = l2 + c
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if E == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l | 64
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F & -257
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G & -33
	return
r:
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	d = z + c&-2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if A != 0 {
		goto u
	}
	j = Fn4238(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if d == j {
		goto v
	}
	k = j
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
b:
	return
v:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = C + 17
	f = Fn4222(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if f == 0 {
		goto h
	}
	if h != 0 {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2018634629121
	k = f
	goto w
x:
	base.MemoryCopy(m, f, d, h)
	goto y
s:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l | 320
	goto t
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(b) <= uint32(p+H) {
		goto a
	}
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if uint32(b) < uint32(J) {
		goto a
	}
	goto o
p:
	r = l2 + b
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	s = r
	goto q
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(t+L) {
		goto a
	}
	goto j
k:
	O = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if uint32(e) < uint32(O) {
		goto a
	}
	goto c
	goto c
}
func Fn4198(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, ac, x, b, i, y, j, z, k, c, A, ad, B, ae, af, C int32
	var ag, ah, e, D, E, F, u, ai, aj, ak, al, am, an, l, ao, f int32
	var ap, G, aq, ar, v, n, as, H, o, I, at, J, au, K, av, p int32
	var aw, g, ax, L, ay, az, w, q, aA, N, r, O, aB, P, aC, Q int32
	var aD, h, R, aE, S, aF, aG, s, T, U, t, V, d, W, aH, X int32
	var aI, aJ, Y, aK, Z, aL, aM, aN, aO, aP, aQ, aa, aR, aS int32
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < 0 {
		goto j
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if x&65534 == 64 {
		goto k
	}
	b = l0
	i = x
l:
	if i&128 != 0 {
		goto m
	}
	E = i & 65535
	if E != 3 {
		goto n
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if aj == 1 {
		goto o
	}
	am = Fn11877(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		goto c
	}
	if l&1 != 0 {
		goto q
	}
	o = l2 + l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if at == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I | 64
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = au & -257
s:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = av & -33
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto d
	}
	if p&1 != 0 {
		goto t
	}
	r = l2 + p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if aB == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O | 64
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aC & -257
v:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aD & -33
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(R) <= uint32(h) {
		goto w
	}
x:
	S = *(*int32)(unsafe.Add(a, _consts[18]))
	aF = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if uint32(aF) <= uint32(h) {
		goto y
	}
z:
	s = l2 + h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	T = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if T&65534 == 64 {
		aa = s
		goto h
	}
	b = s
	i = T
	goto l
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = m.G0
	m.G0 = aS + 32
	return
h:
	Fn4193(m, aa+8, l1, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
k:
	aa = l0
	goto h
A:
	Fn4236(m, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, aP, -1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn4236(m, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn12098(m, aM, -1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto e
C:
	U = int32(uint32(i)>>8) & 255
	if U == 0 {
		goto b
	}
	t = b + 8
	V = U
D:
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(W) <= uint32(d) {
		goto E
	}
F:
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	aI = *(*int32)(unsafe.Add(a, uint32(X)+128))
	if uint32(aI) <= uint32(d) {
		goto G
	}
i:
	Y = l2 + d
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	Fn4198(m, Y, l1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	Z = V - 1
	if Z != 0 {
		t = t + 4
		V = Z
		goto D
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto b
	}
	j = b + 12
	z = 0
	k = y
H:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		e = k
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if uint32(A) <= uint32(c) {
		goto I
	}
J:
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if uint32(ae) <= uint32(c) {
		goto K
	}
L:
	C = l2 + c
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	Fn4198(m, C, l1, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = ah
g:
	D = z + 1
	if uint32(D) < uint32(e) {
		j = j + 4
		z = D
		k = e
		goto H
	}
	goto b
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(c) <= uint32(A+ad) {
		e = k
		goto g
	}
	goto J
K:
	af = *(*int32)(unsafe.Add(a, uint32(B)+132))
	if uint32(c) < uint32(af) {
		e = k
		goto g
	}
	goto L
a:
	return
n:
	if E != 66 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto M
	}
	u = 0
N:
	Fn4186(m, u, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	goto e
M:
	u = l2 + F
	goto N
o:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	al = ak & 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(al)
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	f = ao + l&-2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ap != 0 {
		goto O
	}
	G = Fn4238(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f == G {
		goto P
	}
	H = G
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	goto c
P:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = ar + 17
	n = Fn4222(m, v)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if n == 0 {
		goto B
	}
	if v != 0 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(n))) = 2018634629121
	H = n
	goto Q
R:
	base.MemoryCopy(m, n, f, v)
	goto S
r:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I | 320
	goto s
t:
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	g = aw + p&-2
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if ax != 0 {
		goto T
	}
	L = Fn4238(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if g == L {
		goto U
	}
	N = L
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto d
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	goto d
U:
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = az + 17
	q = Fn4222(m, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if q == 0 {
		goto A
	}
	if w != 0 {
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(q))) = 2018634629121
	N = q
	goto V
W:
	base.MemoryCopy(m, q, g, w)
	goto X
u:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O | 320
	goto v
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(h) <= uint32(R+aE) {
		goto b
	}
	goto x
y:
	aG = *(*int32)(unsafe.Add(a, uint32(S)+132))
	if uint32(h) < uint32(aG) {
		goto b
	}
	goto z
E:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(W+aH) {
		goto f
	}
	goto F
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+132))
	if uint32(d) < uint32(aJ) {
		goto f
	}
	goto i
	goto i
}
func Fn5257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, m5, I, m6, m7, f, m8, m9, na, nb, nc, nd, y, ne, b, gL int32
	var cB, gM, nf, bt, ng, nh, gN, gO, ni, e, n, nj, gP, cC, cD, cE int32
	var cF, nk, G, gQ, bu, gR, cG, cH, gS, nl, gT, nm, gU, cI, gV, cJ int32
	var nn, no, gW, gX, cK, cL, gY, np, gZ, nq, g0, cM, g1, cN, nr, cO int32
	var g2, ns, g3, g4, Y, Z, T, nt, nu, aa, g5, g6, nv, J, g7, g8 int32
	var g9, cP, cQ, ha, nw, hb, nx, hc, cR, hd, cS, bv, ny, ab, nz, cT int32
	var he, hf, cU, ah, cV, ai, cW, nA, nB, cX, hg, hh, hi, bw, bx, nC int32
	var nD, nE, hj, hk, cY, aj, cZ, ak, c0, nF, nG, c1, hl, hm, hn, by int32
	var bz, nH, nI, nJ, ho, hp, c2, al, c3, am, c4, nK, nL, c5, hq, hr int32
	var hs, bA, bB, nM, nN, nO, ht, hu, c6, an, c7, ao, c8, nP, nQ, c9 int32
	var hv, hw, hx, bC, bD, nR, nS, nT, nU, hy, hz, hA, da, db, hB, nV int32
	var hC, nW, hD, dc, hE, dd, hF, nX, nY, nZ, o, p, hG, hH, de, bE int32
	var hI, n0, n1, n2, n3, bF, bG, hJ, df, dg, hK, n4, hL, n5, hM, dh int32
	var hN, di, n6, n7, n8, ap, hO, hP, hQ, dj, aq, dk, ar, dl, n9, oa int32
	var dm, hR, hS, hT, bH, bI, ob, oc, od, hU, hV, dn, as, do, at, dp int32
	var oe, of, dq, hW, hX, hY, bJ, bK, og, oh, oi, oj, ok, ol, om, hZ int32
	var h0, dr, ds, h1, on, h2, oo, h3, dt, h4, du, op, bL, h5, h6, dv int32
	var dw, h7, oq, h8, or, h9, dx, ia, dy, os, dz, ib, ic, dA, dB, id int32
	var ot, ie, ou, ig, dC, ih, dD, ov, dE, H, ii, ij, dF, dG, ik, ow int32
	var il, ox, im, dH, in, dI, S, io, dJ, oy, ip, iq, dK, U, dL, ir int32
	var oz, q, r, is, ac, K, v, s, it, t, oA, oB, z, iu, dM, iv int32
	var oC, w, iw, ix, iy, iz, dN, dO, iA, oD, iB, oE, iC, dP, iD, dQ int32
	var oF, dR, au, iE, dS, dT, iF, oG, iG, oH, iH, dU, iI, dV, V, oI int32
	var dW, iJ, iK, dX, av, dY, aw, dZ, oJ, oK, d0, iL, iM, iN, bM, bN int32
	var oL, oM, oN, iO, iP, d1, ax, d2, ay, d3, oO, oP, d4, iQ, iR, iS int32
	var bO, bP, oQ, oR, oS, iT, iU, d5, az, d6, aA, d7, oT, oU, d8, iV int32
	var iW, iX, bQ, bR, oV, oW, oX, iY, iZ, d9, aB, ea, aC, eb, oY, oZ int32
	var ec, i0, i1, i2, bS, bT, o0, o1, o2, i3, i4, ed, aD, ee, aE, ef int32
	var o3, o4, eg, i5, i6, i7, bU, bV, o5, o6, o7, i8, i9, eh, ei, ja int32
	var o8, jb, o9, jc, ej, jd, ek, je, jf, el, em, jg, pa, jh, pb, ji int32
	var en, jj, eo, pc, bi, jk, jl, ep, eq, jm, pd, jn, pe, jo, er, jp int32
	var es, pf, jq, jr, js, et, eu, jt, pg, ju, ph, jv, ev, jw, ew, bj int32
	var pi, jx, jy, ex, aF, ey, aG, ez, pj, pk, eA, jz, jA, jB, bW, bX int32
	var pl, pm, pn, jC, jD, eB, aH, eC, aI, eD, po, pp, eE, jE, jF, jG int32
	var bY, bZ, pq, pr, ps, g, h, i, j, k, l, jH, aJ, aK, aL, aM int32
	var aN, aO, aP, jI, jJ, jK, jL, jM, jN, jO, pt, pu, jP, pv, pw, px int32
	var jQ, py, pz, pA, jR, pB, pC, pD, jS, pE, pF, pG, jT, pH, pI, pJ int32
	var jU, pK, pL, eF, pM, jV, pN, pO, A, pP, eG, jW, jX, eH, eI, jY int32
	var pQ, jZ, pR, j0, eJ, j1, eK, pS, eL, b0, j2, eM, eN, j3, pT, j4 int32
	var pU, j5, eO, j6, eP, aQ, pV, pW, bk, pX, pY, pZ, p0, aR, j7, j8 int32
	var j9, eQ, aS, eR, aT, eS, p1, p2, eT, ka, kb, kc, b1, b2, p3, p4 int32
	var p5, kd, ke, eU, aU, eV, aV, eW, p6, p7, eX, kf, kg, kh, b3, b4 int32
	var p8, p9, qa, qb, qc, qd, qe, ki, kj, eY, aW, eZ, aX, e0, qf, qg int32
	var e1, kk, kl, km, b5, b6, qh, qi, qj, kn, ko, e2, aY, e3, aZ, e4 int32
	var qk, ql, e5, kp, kq, kr, b7, b8, qm, qn, qo, qp, qq, qr, qs, ks int32
	var qt, qu, qv, qw, qx, qy, kt, ku, e6, e7, kv, qz, kw, qA, kx, e8 int32
	var ky, e9, bl, qB, ad, qC, kz, kA, fa, a0, fb, a1, fc, qD, qE, fd int32
	var kB, kC, kD, b9, ca, qF, qG, qH, kE, kF, fe, a2, ff, a3, fg, qI int32
	var qJ, fh, kG, kH, kI, cb, cc, qK, qL, qM, kJ, kK, fi, a4, fj, a5 int32
	var fk, qN, qO, fl, kL, kM, kN, cd, ce, qP, qQ, qR, qS, qT, kO, qU int32
	var qV, qW, qX, qY, cf, kP, kQ, fm, fn, kR, qZ, kS, q0, kT, fo, kU int32
	var fp, kV, q1, q2, q3, kW, q4, q5, q6, fq, kX, kY, fr, fs, kZ, q7 int32
	var k0, q8, k1, ft, k2, fu, q9, fv, k3, k4, fw, fx, k5, ra, k6, rb int32
	var k7, fy, k8, fz, rc, rd, bm, k9, la, re, fA, lb, rf, lc, ld, L int32
	var ae, N, O, P, Q, R, rg, rh, B, le, lf, ri, W, lg, lh, li int32
	var fB, fC, lj, rj, lk, rk, ll, fD, lm, fE, rl, rm, fF, ln, lo, fG int32
	var fH, lp, rn, lq, ro, lr, fI, ls, fJ, rp, fK, cg, lt, fL, fM, lu int32
	var rq, lv, rr, lw, fN, lx, fO, rs, rt, ru, ly, lz, fP, fQ, lA, rv int32
	var lB, rw, lC, fR, lD, fS, rx, ry, rz, fT, ch, lE, fU, fV, lF, rA int32
	var lG, rB, lH, fW, lI, fX, rC, rD, rE, lJ, fY, fZ, lK, rF, lL, rG int32
	var lM, f0, lN, f1, rH, rI, x, C, u, D, E, F, lO, f2, lP, lQ int32
	var lR, rJ, rK, f3, bn, f4, ci, f5, cj, ck, cl, f6, f7, cm, rL, rM int32
	var rN, a6, lS, lT, lU, f8, a7, f9, a8, ga, rO, rP, gb, lV, lW, lX int32
	var cn, co, rQ, rR, rS, lY, lZ, gc, a9, gd, ba, ge, rT, rU, gf, l2 int32
	var l3, l4, cp, cq, rV, rW, rX, rY, rZ, r0, r1, r2, r3, l5, r4, r5 int32
	var r6, gg, l6, r7, r8, bo, l7, l8, r9, sa, sb, l9, sc, sd, af, se int32
	var sf, sg, ma, sh, mb, si, mc, sj, md, sk, sl, sm, sn, so, gh, sp int32
	var cr, gi, sq, me, X, mf, mg, gj, gk, mh, sr, mi, ss, mj, gl, mk int32
	var gm, st, su, ml, bp, sv, mm, mn, gn, bb, gp, bc, gq, sw, sx, gr int32
	var mo, mp, mq, cs, ct, sy, sz, sA, mr, ms, gs, bd, gt, be, gu, sB int32
	var sC, gv, mt, mu, mv, cu, cv, sD, sE, sF, sG, sH, mw, sI, sJ, sK int32
	var sL, mx, my, sM, sN, sO, mz, mA, gw, gx, mB, sP, mC, sQ, mD, gy int32
	var mE, gz, sR, sS, sT, sU, sV, sW, sX, sY, sZ, mF, mG, mH, mI, mJ int32
	var mK, gA, gB, gC, gD, cw, gE, s0, s1, s2, mL, s3, s4, s5, bq, s6 int32
	var mM, s7, s8, br, mN, s9, mO, ta, tb, ag, tc, td, te, mP, tf, mQ int32
	var tg, mR, th, ti, tj, tk, c, bf, cx, tl, mS, tm, mT, tn, to, tp int32
	var gF, mU, tq, tr, ts, tt, mV, tu, tv, tw, cy, tx, mW, mX, gG, bg int32
	var gH, bs, mY, gI, mZ, m0, cz, cA, m1, m2, ty, tz, tA, gJ, tB, tC int32
	var bh, tD, tE, m3, tF, gK, tG, m4, tH int32
	_, _ = m9, tv
	d = 0
	m5 = m.G0
	I = m5 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = d
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if m6 == 8 {
		goto aV
	}
aW:
	m8 = *(*int32)(unsafe.Add(a, _consts[22]))
	m9 = Fn9980(m, m8, 8413189, 0)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
h:
	m.G0 = I + 16
	return
aY:
	y = I + 8
	ne = m.G0
	b = ne - 16
	m.G0 = b
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gL
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cB == gL {
		goto aZ
	}
	bt = l0 + 48
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ng == 6 {
		goto a0
	}
	gN = 1
	gO = Fn9542(m, bt, gN)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if gO != 0 {
		e = gO
		goto X
	}
	cC = 9
	cD = bt
	cE = gN
	cF = 4
Y:
	Fn9525(m, cC, cE, 0, cF, cD)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	if c == -1 {
		goto a1
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	if tl&2 != 0 {
		goto a2
	}
	tq = Fn5446(m, f, cx, bf)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	if 0 <= tq {
		goto Z
	}
	Fn9438(m, cx)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
a3:
	nb = Fn5545(m, f)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if 0 <= nb {
		goto aY
	}
	Fn5012(m, f)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto aX
aV:
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(m7-8)))
	if f != 0 {
		goto a3
	}
	goto aW
a:
	return
a4:
	G = l0 - -64
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gQ != 4 {
		bF = gQ
		goto aa
	}
	bu = e + 16
	gR = 9067433
	if bu == gR {
		goto a5
	}
	cG = bu
	cH = gR
	gS = 4
a6:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(nl)+uint32(_consts[9]))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(nm)+uint32(_consts[9]))))
	if gT == gU {
		goto a7
	}
	cJ = gT - gU
ab:
	if cJ == 0 {
		goto a8
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if gW != 4 {
		bF = gW
		goto aa
	}
	gX = 9019544
	if bu == gX {
		goto a9
	}
	cK = bu
	cL = gX
	gY = 4
ba:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(np)+uint32(_consts[9]))))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+uint32(_consts[9]))))
	if gZ == g0 {
		goto bb
	}
	cN = gZ - g0
ac:
	if cN == 0 {
		goto bc
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = n3
aa:
	if bF != 7 {
		bL = bF
		goto ad
	}
	bG = e + 16
	hJ = 9096883
	if bG == hJ {
		goto bd
	}
	df = bG
	dg = hJ
	hK = 7
be:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(n4)+uint32(_consts[9]))))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(n5)+uint32(_consts[9]))))
	if hL == hM {
		goto bf
	}
	di = hL - hM
ae:
	if di == 0 {
		goto bg
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hZ != 7 {
		bL = hZ
		goto ad
	}
	h0 = 9111085
	if bG == h0 {
		goto bh
	}
	dr = bG
	ds = h0
	h1 = 7
bi:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(on)+uint32(_consts[9]))))
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(oo)+uint32(_consts[9]))))
	if h2 == h3 {
		goto bj
	}
	du = h2 - h3
af:
	if du == 0 {
		goto bk
	}
	op = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bL = op
ad:
	if bL == 8 {
		goto bl
	}
	dz = bL
bm:
	if dz == 2 {
		goto bn
	}
	dE = dz
bo:
	if n != 0 {
		goto bp
	}
	H = 0
bq:
	if dE == 4 {
		goto br
	}
	eG = dE
bs:
	if eG == 8 {
		goto bt
	}
	eL = eG
bu:
	if eL != 5 {
		cf = eL
		goto l
	}
	b0 = e + 16
	j2 = 9105513
	if b0 == j2 {
		goto bv
	}
	eM = b0
	eN = j2
	j3 = 5
bw:
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(pT)+uint32(_consts[9]))))
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(pU)+uint32(_consts[9]))))
	if j4 == j5 {
		goto bx
	}
	eP = j4 - j5
ag:
	if eP != 0 {
		goto by
	}
	aQ = -1
	if n <= 0 {
		c = aQ
		goto b
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if pV != 4 {
		c = aQ
		goto b
	}
	if n == 1 {
		goto bz
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pW != 6 {
		c = aQ
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	pX = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	switch pX - 3 {
	case 0:
		goto bA
	default:
		c = aQ
		goto b
	case 2:
		goto bB
	}
aZ:
	gM = 1
	Fn9524(m, gM, -1)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	cC = gM
	cD = d
	cE = d
	cF = d
	goto Y
X:
	n = cB - 1
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if nj&8 == 0 {
		goto a4
	}
	if n != 0 {
		goto bC
	}
	gP = 1
bD:
	cC = 10
	cD = bt
	cE = gP
	cF = d
	goto Y
a0:
	nh = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = nh
	goto X
bC:
	gP = cB
	goto bD
d:
	tj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(I))) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(I+4))) = tk
	c = 0
	goto b
m:
	Fn5440(m, b, gE+gB, 9024425, 6)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	Fn5441(m, b, 9019544, 4)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	if gC == 0 {
		goto bE
	}
bF:
	if gA != 0 {
		goto n
	}
	Fn5441(m, b, 9121310, 2)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cw)))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+8)))
	if s6 == 7 {
		goto bG
	}
	th = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Fn5441(m, b, bq+16, th)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038242
	goto d
ah:
	mK = 0
	gA = mG
	gB = mJ
	gC = mH
	gD = mI
	cw = mK
	gE = mK
	goto m
ai:
	mF = 1
	mG = 1
	mH = mF
	mI = d
	mJ = mF
	goto ah
a5:
	cJ = 0
	goto ab
bH:
	cJ = 0
	goto ab
a7:
	cI = 1
	gV = gS - cI
	if gV != 0 {
		cG = cG + cI
		cH = cH + cI
		gS = gV
		goto a6
	}
	goto bH
a8:
	Fn5440(m, b, 1, 9024425, 6)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	Fn5441(m, b, 9067433, 4)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	goto d
a9:
	cN = 0
	goto ac
bI:
	cN = 0
	goto ac
bb:
	cM = 1
	g1 = gY - cM
	if g1 != 0 {
		cK = cK + cM
		cL = cL + cM
		gY = g1
		goto ba
	}
	goto bI
bc:
	if n <= 0 {
		goto ai
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if nr != 7 {
		goto bJ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	if g2 == 0 {
		goto ai
	}
	ns = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	g3 = 0
	g4 = g2
	Y = ns
	Z = d
	T = d
bK:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+8)))
	if nt&4 != 0 {
		goto bL
	}
	nu = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = nu
	g5 = Y + 24
bM:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if g6 == 0 {
		o = Z
		p = T
		goto f
	}
	if aa == 0 {
		o = Z
		p = T
		goto f
	}
	if g6 == 10 {
		goto bN
	}
	J = Y
bO:
	g7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if g7 == 4 {
		goto bP
	}
	hy = g7
bQ:
	if hy != 2 {
		o = Z
		p = T
		goto f
	}
	hz = aa + 16
	hA = 8893217
	if hz == hA {
		goto bR
	}
	da = hz
	db = hA
	hB = 2
bS:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(nV)+uint32(_consts[9]))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(nW)+uint32(_consts[9]))))
	if hC == hD {
		goto bT
	}
	dd = hC - hD
aj:
	if dd != 0 {
		o = Z
		p = T
		goto f
	}
	hF = -1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	switch nX - 6 {
	case 0:
		o = Z
		p = J
		goto f
	case 1:
		goto bU
	default:
		c = hF
		goto b
	}
bJ:
	c = -1
	goto b
bV:
	hH = 1
	de = base.B2i32(o == 0)
	if o != 0 {
		goto bW
	}
	bE = hH
bX:
	if p == 0 {
		mG = hH
		mH = de
		mI = o
		mJ = bE
		goto ah
	}
	hI = 0
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if n0 != 7 {
		gA = hI
		gB = bE
		gC = de
		gD = o
		cw = p
		gE = 2
		goto m
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(p)))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+24))
	gA = hI
	gB = bE
	gC = de
	gD = o
	cw = p
	gE = n2 + 1
	goto m
bL:
	aa = g3
	g5 = Y + 16
	goto bM
f:
	hG = g4 - 1
	if hG != 0 {
		g3 = aa
		g4 = hG
		Y = g5
		Z = o
		T = p
		goto bK
	}
	goto bV
bN:
	nv = *(*int32)(unsafe.Add(a, uint32(Y)))
	J = nv + 8
	goto bO
bP:
	g8 = aa + 16
	g9 = 8814154
	if g8 == g9 {
		goto bY
	}
	cP = g8
	cQ = g9
	ha = 4
bZ:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(nw)+uint32(_consts[9]))))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(nx)+uint32(_consts[9]))))
	if hb == hc {
		goto b0
	}
	cS = hb - hc
ak:
	if cS == 0 {
		goto b1
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	hy = nU
	goto bQ
bY:
	cS = 0
	goto ak
b2:
	cS = 0
	goto ak
b0:
	cR = 1
	hd = ha - cR
	if hd != 0 {
		cP = cP + cR
		cQ = cQ + cR
		ha = hd
		goto bZ
	}
	goto b2
b1:
	bv = -1
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ny != 6 {
		c = bv
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	nz = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	switch nz - 6 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
		c = bv
		goto b
	}
b5:
	ht = 8989724
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if hu != 0 {
		goto b6
	}
	hx = ht
b7:
	bC = hx
	bD = 0
o:
	nR = Fn27806(m, bD)
	a = m.M
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	nT = Fn27806(m, nS)
	a = m.M
	if nR-nT == 0 {
		o = J
		p = T
		goto f
	}
	c = bv
	goto b
b4:
	ho = 9004038
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if hp != 0 {
		goto b8
	}
	hs = ho
b9:
	bA = hs
	bB = 0
p:
	nM = Fn27806(m, bB)
	a = m.M
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	nO = Fn27806(m, nN)
	a = m.M
	if nM-nO == 0 {
		o = J
		p = T
		goto f
	}
	c = bv
	goto b
b3:
	cT = ab + 16
	he = 8717969
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if hf != 0 {
		goto ca
	}
	hi = he
cb:
	bw = hi
	bx = 0
q:
	nC = Fn27806(m, bx)
	a = m.M
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	nE = Fn27806(m, nD)
	a = m.M
	if nC-nE == 0 {
		goto cc
	}
	hj = 8598333
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if hk != 0 {
		goto cd
	}
	hn = hj
ce:
	by = hn
	bz = 0
r:
	nH = Fn27806(m, bz)
	a = m.M
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	nJ = Fn27806(m, nI)
	a = m.M
	if nH-nJ != 0 {
		goto b5
	}
	o = J
	p = T
	goto f
ca:
	cU = ab + 17
	ah = he
	cV = 5
	ai = hf
cf:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cW == 0 {
		bw = ah
		bx = ai
		goto q
	}
	if cV == 0 {
		bw = ah
		bx = ai
		goto q
	}
	if ai != cW {
		goto cg
	}
ch:
	cX = 1
	hg = ah + cX
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if hh != 0 {
		cU = cU + cX
		ah = hg
		cV = cV - cX
		ai = hh
		goto cf
	}
	hi = hg
	goto cb
cg:
	nA = Fn27806(m, ai)
	a = m.M
	nB = Fn27806(m, cW)
	a = m.M
	if nA != nB {
		bw = ah
		bx = ai
		goto q
	}
	goto ch
cc:
	o = J
	p = T
	goto f
cd:
	cY = ab + 17
	aj = hj
	cZ = 5
	ak = hk
ci:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c0 == 0 {
		by = aj
		bz = ak
		goto r
	}
	if cZ == 0 {
		by = aj
		bz = ak
		goto r
	}
	if ak != c0 {
		goto cj
	}
ck:
	c1 = 1
	hl = aj + c1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if hm != 0 {
		cY = cY + c1
		aj = hl
		cZ = cZ - c1
		ak = hm
		goto ci
	}
	hn = hl
	goto ce
cj:
	nF = Fn27806(m, ak)
	a = m.M
	nG = Fn27806(m, c0)
	a = m.M
	if nF != nG {
		by = aj
		bz = ak
		goto r
	}
	goto ck
b8:
	c2 = ab + 17
	al = ho
	c3 = 6
	am = hp
cl:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if c4 == 0 {
		bA = al
		bB = am
		goto p
	}
	if c3 == 0 {
		bA = al
		bB = am
		goto p
	}
	if am != c4 {
		goto cm
	}
cn:
	c5 = 1
	hq = al + c5
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if hr != 0 {
		c2 = c2 + c5
		al = hq
		c3 = c3 - c5
		am = hr
		goto cl
	}
	hs = hq
	goto b9
cm:
	nK = Fn27806(m, am)
	a = m.M
	nL = Fn27806(m, c4)
	a = m.M
	if nK != nL {
		bA = al
		bB = am
		goto p
	}
	goto cn
b6:
	c6 = ab + 17
	an = ht
	c7 = 5
	ao = hu
co:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if c8 == 0 {
		bC = an
		bD = ao
		goto o
	}
	if c7 == 0 {
		bC = an
		bD = ao
		goto o
	}
	if ao != c8 {
		goto cp
	}
cq:
	c9 = 1
	hv = an + c9
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if hw != 0 {
		c6 = c6 + c9
		an = hv
		c7 = c7 - c9
		ao = hw
		goto co
	}
	hx = hv
	goto b7
cp:
	nP = Fn27806(m, ao)
	a = m.M
	nQ = Fn27806(m, c8)
	a = m.M
	if nP != nQ {
		bC = an
		bD = ao
		goto o
	}
	goto cq
bR:
	dd = 0
	goto aj
cr:
	dd = 0
	goto aj
bT:
	dc = 1
	hE = hB - dc
	if hE != 0 {
		da = da + dc
		db = db + dc
		hB = hE
		goto bS
	}
	goto cr
bU:
	nY = *(*int32)(unsafe.Add(a, uint32(J)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+24))
	if nZ == 0 {
		c = hF
		goto b
	}
	o = Z
	p = J
	goto f
bW:
	bE = 3
	goto bX
s:
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
al:
	Fn5441(m, b, ap+16, hO)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
am:
	Fn5441(m, b, aR+16, j7)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	goto t
an:
	Fn5440(m, b, 1, 9024425, 6)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	sW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn5441(m, b, e+16, sW)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038240
	goto d
bk:
	Fn5440(m, b, 1, 9024425, 6)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	Fn5441(m, b, 9111085, 7)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038239
	goto d
bd:
	di = 0
	goto ae
cs:
	di = 0
	goto ae
bf:
	dh = 1
	hN = hK - dh
	if hN != 0 {
		df = df + dh
		dg = dg + dh
		hK = hN
		goto be
	}
	goto cs
bg:
	if n <= 0 {
		goto ct
	}
	Fn5440(m, b, 2, 9024425, 6)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	Fn5441(m, b, 9096883, 7)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if n8 != 6 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	hO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	switch hO - 2 {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	}
u:
	oj = Fn11659(m, G)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	if oj != 0 {
		goto cw
	}
	Fn5441(m, b, 9066464, 2)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto s
ct:
	c = -1
	goto b
cv:
	hU = 8537793
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if hV != 0 {
		goto cx
	}
	hY = hU
cy:
	bJ = hY
	bK = 0
v:
	og = Fn27806(m, bK)
	a = m.M
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	oi = Fn27806(m, oh)
	a = m.M
	if og-oi == 0 {
		goto al
	}
	goto u
cu:
	hP = 8633733
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if hQ != 0 {
		goto cz
	}
	hT = hP
cA:
	bH = hT
	bI = 0
w:
	ob = Fn27806(m, bI)
	a = m.M
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	od = Fn27806(m, oc)
	a = m.M
	if ob-od != 0 {
		goto u
	}
	goto al
cz:
	dj = ap + 17
	aq = hP
	dk = 1
	ar = hQ
cB:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dl == 0 {
		bH = aq
		bI = ar
		goto w
	}
	if dk == 0 {
		bH = aq
		bI = ar
		goto w
	}
	if ar != dl {
		goto cC
	}
cD:
	dm = 1
	hR = aq + dm
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if hS != 0 {
		dj = dj + dm
		aq = hR
		dk = dk - dm
		ar = hS
		goto cB
	}
	hT = hR
	goto cA
cC:
	n9 = Fn27806(m, ar)
	a = m.M
	oa = Fn27806(m, dl)
	a = m.M
	if n9 != oa {
		bH = aq
		bI = ar
		goto w
	}
	goto cD
cx:
	dn = ap + 17
	as = hU
	do = 2
	at = hV
cE:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dp == 0 {
		bJ = as
		bK = at
		goto v
	}
	if do == 0 {
		bJ = as
		bK = at
		goto v
	}
	if at != dp {
		goto cF
	}
cG:
	dq = 1
	hW = as + dq
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if hX != 0 {
		dn = dn + dq
		as = hW
		do = do - dq
		at = hX
		goto cE
	}
	hY = hW
	goto cy
cF:
	oe = Fn27806(m, at)
	a = m.M
	of = Fn27806(m, dp)
	a = m.M
	if oe != of {
		bJ = as
		bK = at
		goto v
	}
	goto cG
cw:
	Fn5441(m, b, 9045347, 3)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto s
bh:
	du = 0
	goto af
cH:
	du = 0
	goto af
bj:
	dt = 1
	h4 = h1 - dt
	if h4 != 0 {
		dr = dr + dt
		ds = ds + dt
		h1 = h4
		goto bi
	}
	goto cH
bl:
	h5 = e + 16
	h6 = 9057396
	if h5 == h6 {
		goto cI
	}
	dv = h5
	dw = h6
	h7 = 8
cJ:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(oq)+uint32(_consts[9]))))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(or)+uint32(_consts[9]))))
	if h8 == h9 {
		goto cK
	}
	dy = h8 - h9
ao:
	if dy == 0 {
		goto an
	}
	os = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dz = os
	goto bm
cI:
	dy = 0
	goto ao
cL:
	dy = 0
	goto ao
cK:
	dx = 1
	ia = h7 - dx
	if ia != 0 {
		dv = dv + dx
		dw = dw + dx
		h7 = ia
		goto cJ
	}
	goto cL
bn:
	ib = e + 16
	ic = 9121310
	if ib == ic {
		goto cM
	}
	dA = ib
	dB = ic
	id = 2
cN:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ot)+uint32(_consts[9]))))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+uint32(_consts[9]))))
	if ie == ig {
		goto cO
	}
	dD = ie - ig
ap:
	if dD == 0 {
		goto an
	}
	ov = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dE = ov
	goto bo
cM:
	dD = 0
	goto ap
cP:
	dD = 0
	goto ap
cO:
	dC = 1
	ih = id - dC
	if ih != 0 {
		dA = dA + dC
		dB = dB + dC
		id = ih
		goto cN
	}
	goto cP
bp:
	H = G
	goto bq
br:
	ii = e + 16
	ij = 9081245
	if ii == ij {
		goto cQ
	}
	dF = ii
	dG = ij
	ik = 4
cR:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[9]))))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ox)+uint32(_consts[9]))))
	if il == im {
		goto cS
	}
	dI = il - im
aq:
	if dI == 0 {
		goto cT
	}
	pP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eG = pP
	goto bs
cQ:
	dI = 0
	goto aq
cU:
	dI = 0
	goto aq
cS:
	dH = 1
	in = ik - dH
	if in != 0 {
		dF = dF + dH
		dG = dG + dH
		ik = in
		goto cR
	}
	goto cU
cT:
	S = 0
	if n <= S {
		aJ = S
		aK = S
		aL = S
		aM = d
		aN = d
		aO = d
		aP = d
		goto k
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if n != 1 {
		goto cV
	}
	ip = -1
	switch io - 6 {
	case 0:
		aJ = H
		aK = S
		aL = S
		aM = d
		aN = d
		aO = d
		aP = d
		goto k
	case 1:
		iq = H
		dK = S
		U = ip
		goto ar
	default:
		A = ip
	}
e:
	if A != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
k:
	if aL != 0 {
		goto cX
	}
	jI = 0
cY:
	if aJ != 0 {
		goto cZ
	}
	jJ = 1
c0:
	if aK != 0 {
		goto c1
	}
	jK = 0
c2:
	if aO != 0 {
		goto c3
	}
	jL = 0
c4:
	if aN != 0 {
		goto c5
	}
	jM = 0
c6:
	if aM != 0 {
		goto c7
	}
	jN = 0
c8:
	if aP != 0 {
		goto c9
	}
	jO = 0
da:
	Fn5440(m, b, jI+jJ+jK+jL+jM+jN+jO, 9024425, 6)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	Fn5441(m, b, 9081245, 4)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	if aJ != 0 {
		goto db
	}
dc:
	if aP != 0 {
		goto dd
	}
de:
	if aM != 0 {
		goto df
	}
dg:
	if aL != 0 {
		goto dh
	}
di:
	if aK != 0 {
		goto dj
	}
dk:
	if aO != 0 {
		goto dl
	}
dm:
	eF = 0
	if aN == eF {
		A = eF
		goto e
	}
	Fn5441(m, b, 9109116, 6)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aN)))
	pN = *(*int32)(unsafe.Add(a, uint32(jV)+12))
	Fn5441(m, b, jV+16, pN)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	A = eF
	goto e
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if ir == 0 {
		goto dn
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	q = S
	r = S
	is = 0
	ac = oz
	K = d
	v = d
	s = d
	it = ir
	t = d
do:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+8)))
	if oA&4 != 0 {
		goto dp
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	z = oB
	iu = ac + 24
dq:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if dM == 0 {
		g = q
		h = r
		i = K
		j = v
		k = s
		l = t
		goto c
	}
	if z == 0 {
		g = q
		h = r
		i = K
		j = v
		k = s
		l = t
		goto c
	}
	if dM == 10 {
		goto dr
	}
	w = ac
	iw = dM
ds:
	if iw&255 != 6 {
		A = U
		goto e
	}
	ix = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ix == 2 {
		goto dt
	}
	dR = ix
du:
	if dR != 4 {
		bi = dR
		goto x
	}
	au = z + 16
	iE = 8814154
	if au == iE {
		goto dv
	}
	dS = au
	dT = iE
	iF = 4
dw:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(oG)+uint32(_consts[9]))))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+uint32(_consts[9]))))
	if iG == iH {
		goto dx
	}
	dV = iG - iH
as:
	if dV == 0 {
		goto dy
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if i8 != 4 {
		bi = i8
		goto x
	}
	i9 = 8602183
	if au == i9 {
		goto dz
	}
	eh = au
	ei = i9
	ja = 4
dA:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(o8)+uint32(_consts[9]))))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(o9)+uint32(_consts[9]))))
	if jb == jc {
		goto dB
	}
	ek = jb - jc
at:
	if ek == 0 {
		goto dC
	}
	je = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if je != 4 {
		bi = je
		goto x
	}
	jf = 8619185
	if au == jf {
		goto dD
	}
	el = au
	em = jf
	jg = 4
dE:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(pa)+uint32(_consts[9]))))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+uint32(_consts[9]))))
	if jh == ji {
		goto dF
	}
	eo = jh - ji
au:
	if eo == 0 {
		goto dG
	}
	pc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bi = pc
x:
	if bi == 5 {
		goto dH
	}
	jq = bi
dI:
	if jq != 6 {
		g = q
		h = r
		i = K
		j = v
		k = s
		l = t
		goto c
	}
	jr = z + 16
	js = 8819116
	if jr == js {
		goto dJ
	}
	et = jr
	eu = js
	jt = 6
dK:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(pg)+uint32(_consts[9]))))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ph)+uint32(_consts[9]))))
	if ju == jv {
		goto dL
	}
	ew = ju - jv
av:
	if ew != 0 {
		g = q
		h = r
		i = K
		j = v
		k = s
		l = t
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)))
	pi = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	switch pi - 2 {
	case 0:
		goto dM
	case 1:
		goto dN
	default:
		A = U
		goto e
	}
cV:
	dJ = -1
	if io != 6 {
		A = dJ
		goto e
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if oy != 7 {
		A = dJ
		goto e
	}
	iq = H + 16
	dK = H
	U = dJ
	goto ar
dn:
	aJ = dK
	aK = S
	aL = 0
	aM = d
	aN = d
	aO = d
	aP = d
	goto k
dO:
	aJ = dK
	aK = h
	aL = g
	aM = i
	aN = j
	aO = k
	aP = l
	goto k
dp:
	z = is
	iu = ac + 16
	goto dq
c:
	jH = it - 1
	if jH != 0 {
		q = g
		r = h
		is = z
		ac = iu
		K = i
		v = j
		s = k
		it = jH
		t = l
		goto do
	}
	goto dO
dr:
	iv = *(*int32)(unsafe.Add(a, uint32(ac)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(iv)+16)))
	w = iv + 8
	iw = oC
	goto ds
dt:
	iy = z + 16
	iz = 8893217
	if iy == iz {
		goto dP
	}
	dN = iy
	dO = iz
	iA = 2
dQ:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(oD)+uint32(_consts[9]))))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(oE)+uint32(_consts[9]))))
	if iB == iC {
		goto dR
	}
	dQ = iB - iC
aw:
	if dQ == 0 {
		goto dS
	}
	oF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dR = oF
	goto du
dP:
	dQ = 0
	goto aw
dT:
	dQ = 0
	goto aw
dR:
	dP = 1
	iD = iA - dP
	if iD != 0 {
		dN = dN + dP
		dO = dO + dP
		iA = iD
		goto dQ
	}
	goto dT
dS:
	g = q
	h = r
	i = K
	j = v
	k = s
	l = w
	goto c
dv:
	dV = 0
	goto as
dU:
	dV = 0
	goto as
dx:
	dU = 1
	iI = iF - dU
	if iI != 0 {
		dS = dS + dU
		dT = dT + dU
		iF = iI
		goto dw
	}
	goto dU
dy:
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	oI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	switch oI - 5 {
	case 0:
		goto dV
	case 1:
		goto dW
	case 2:
		goto dX
	default:
		A = U
		goto e
	}
dY:
	i3 = 8989724
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if i4 != 0 {
		goto dZ
	}
	i7 = i3
d0:
	bU = i7
	bV = 0
y:
	o5 = Fn27806(m, bV)
	a = m.M
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	o7 = Fn27806(m, o6)
	a = m.M
	if o5-o7 == 0 {
		g = q
		h = r
		i = w
		j = v
		k = s
		l = t
		goto c
	}
	A = U
	goto e
dX:
	iY = 9004038
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if iZ != 0 {
		goto d1
	}
	i2 = iY
d2:
	bS = i2
	bT = 0
z:
	o0 = Fn27806(m, bT)
	a = m.M
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	o2 = Fn27806(m, o1)
	a = m.M
	if o0-o2 == 0 {
		g = q
		h = r
		i = w
		j = v
		k = s
		l = t
		goto c
	}
	A = U
	goto e
dV:
	iT = 8779650
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(V+16))))
	if iU != 0 {
		goto d3
	}
	iX = iT
d4:
	bQ = iX
	bR = 0
A:
	oV = Fn27806(m, bR)
	a = m.M
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	oX = Fn27806(m, oW)
	a = m.M
	if oV-oX == 0 {
		g = q
		h = r
		i = w
		j = v
		k = s
		l = t
		goto c
	}
	A = U
	goto e
dW:
	dW = V + 16
	iJ = 8717969
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if iK != 0 {
		goto d5
	}
	iN = iJ
d6:
	bM = iN
	bN = 0
B:
	oL = Fn27806(m, bN)
	a = m.M
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	oN = Fn27806(m, oM)
	a = m.M
	if oL-oN == 0 {
		goto d7
	}
	iO = 8598333
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if iP != 0 {
		goto d8
	}
	iS = iO
d9:
	bO = iS
	bP = 0
C:
	oQ = Fn27806(m, bP)
	a = m.M
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	oS = Fn27806(m, oR)
	a = m.M
	if oQ-oS != 0 {
		goto dY
	}
	g = q
	h = r
	i = w
	j = v
	k = s
	l = t
	goto c
d5:
	dX = V + 17
	av = iJ
	dY = 5
	aw = iK
ea:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dZ == 0 {
		bM = av
		bN = aw
		goto B
	}
	if dY == 0 {
		bM = av
		bN = aw
		goto B
	}
	if aw != dZ {
		goto eb
	}
ec:
	d0 = 1
	iL = av + d0
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if iM != 0 {
		dX = dX + d0
		av = iL
		dY = dY - d0
		aw = iM
		goto ea
	}
	iN = iL
	goto d6
eb:
	oJ = Fn27806(m, aw)
	a = m.M
	oK = Fn27806(m, dZ)
	a = m.M
	if oJ != oK {
		bM = av
		bN = aw
		goto B
	}
	goto ec
d7:
	g = q
	h = r
	i = w
	j = v
	k = s
	l = t
	goto c
d8:
	d1 = V + 17
	ax = iO
	d2 = 5
	ay = iP
ed:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if d3 == 0 {
		bO = ax
		bP = ay
		goto C
	}
	if d2 == 0 {
		bO = ax
		bP = ay
		goto C
	}
	if ay != d3 {
		goto ee
	}
ef:
	d4 = 1
	iQ = ax + d4
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if iR != 0 {
		d1 = d1 + d4
		ax = iQ
		d2 = d2 - d4
		ay = iR
		goto ed
	}
	iS = iQ
	goto d9
ee:
	oO = Fn27806(m, ay)
	a = m.M
	oP = Fn27806(m, d3)
	a = m.M
	if oO != oP {
		bO = ax
		bP = ay
		goto C
	}
	goto ef
d3:
	d5 = V + 17
	az = iT
	d6 = 4
	aA = iU
eg:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if d7 == 0 {
		bQ = az
		bR = aA
		goto A
	}
	if d6 == 0 {
		bQ = az
		bR = aA
		goto A
	}
	if aA != d7 {
		goto eh
	}
ei:
	d8 = 1
	iV = az + d8
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if iW != 0 {
		d5 = d5 + d8
		az = iV
		d6 = d6 - d8
		aA = iW
		goto eg
	}
	iX = iV
	goto d4
eh:
	oT = Fn27806(m, aA)
	a = m.M
	oU = Fn27806(m, d7)
	a = m.M
	if oT != oU {
		bQ = az
		bR = aA
		goto A
	}
	goto ei
d1:
	d9 = V + 17
	aB = iY
	ea = 6
	aC = iZ
ej:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if eb == 0 {
		bS = aB
		bT = aC
		goto z
	}
	if ea == 0 {
		bS = aB
		bT = aC
		goto z
	}
	if aC != eb {
		goto ek
	}
el:
	ec = 1
	i0 = aB + ec
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if i1 != 0 {
		d9 = d9 + ec
		aB = i0
		ea = ea - ec
		aC = i1
		goto ej
	}
	i2 = i0
	goto d2
ek:
	oY = Fn27806(m, aC)
	a = m.M
	oZ = Fn27806(m, eb)
	a = m.M
	if oY != oZ {
		bS = aB
		bT = aC
		goto z
	}
	goto el
dZ:
	ed = V + 17
	aD = i3
	ee = 5
	aE = i4
em:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if ef == 0 {
		bU = aD
		bV = aE
		goto y
	}
	if ee == 0 {
		bU = aD
		bV = aE
		goto y
	}
	if aE != ef {
		goto en
	}
eo:
	eg = 1
	i5 = aD + eg
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if i6 != 0 {
		ed = ed + eg
		aD = i5
		ee = ee - eg
		aE = i6
		goto em
	}
	i7 = i5
	goto d0
en:
	o3 = Fn27806(m, aE)
	a = m.M
	o4 = Fn27806(m, ef)
	a = m.M
	if o3 != o4 {
		bU = aD
		bV = aE
		goto y
	}
	goto eo
dz:
	ek = 0
	goto at
ep:
	ek = 0
	goto at
dB:
	ej = 1
	jd = ja - ej
	if jd != 0 {
		eh = eh + ej
		ei = ei + ej
		ja = jd
		goto dA
	}
	goto ep
dC:
	g = w
	h = r
	i = K
	j = v
	k = s
	l = t
	goto c
dD:
	eo = 0
	goto au
eq:
	eo = 0
	goto au
dF:
	en = 1
	jj = jg - en
	if jj != 0 {
		el = el + en
		em = em + en
		jg = jj
		goto dE
	}
	goto eq
dG:
	g = q
	h = w
	i = K
	j = v
	k = s
	l = t
	goto c
dH:
	jk = z + 16
	jl = 8619151
	if jk == jl {
		goto er
	}
	ep = jk
	eq = jl
	jm = 5
es:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(pd)+uint32(_consts[9]))))
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(pe)+uint32(_consts[9]))))
	if jn == jo {
		goto et
	}
	es = jn - jo
ax:
	if es == 0 {
		goto eu
	}
	pf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	jq = pf
	goto dI
er:
	es = 0
	goto ax
ev:
	es = 0
	goto ax
et:
	er = 1
	jp = jm - er
	if jp != 0 {
		ep = ep + er
		eq = eq + er
		jm = jp
		goto es
	}
	goto ev
eu:
	g = q
	h = r
	i = K
	j = v
	k = w
	l = t
	goto c
dJ:
	ew = 0
	goto av
ew:
	ew = 0
	goto av
dL:
	ev = 1
	jw = jt - ev
	if jw != 0 {
		et = et + ev
		eu = eu + ev
		jt = jw
		goto dK
	}
	goto ew
dM:
	jC = 8633733
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(bj+16))))
	if jD != 0 {
		goto ex
	}
	jG = jC
ey:
	bY = jG
	bZ = 0
D:
	pq = Fn27806(m, bZ)
	a = m.M
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	ps = Fn27806(m, pr)
	a = m.M
	if pq-ps != 0 {
		A = U
		goto e
	}
	g = q
	h = r
	i = K
	j = w
	k = s
	l = t
	goto c
dN:
	jx = 8537793
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bj+16))))
	if jy != 0 {
		goto ez
	}
	jB = jx
eA:
	bW = jB
	bX = 0
E:
	pl = Fn27806(m, bX)
	a = m.M
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	pn = Fn27806(m, pm)
	a = m.M
	if pl-pn == 0 {
		g = q
		h = r
		i = K
		j = w
		k = s
		l = t
		goto c
	}
	A = U
	goto e
ez:
	ex = bj + 17
	aF = jx
	ey = 2
	aG = jy
eB:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if ez == 0 {
		bW = aF
		bX = aG
		goto E
	}
	if ey == 0 {
		bW = aF
		bX = aG
		goto E
	}
	if aG != ez {
		goto eC
	}
eD:
	eA = 1
	jz = aF + eA
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	if jA != 0 {
		ex = ex + eA
		aF = jz
		ey = ey - eA
		aG = jA
		goto eB
	}
	jB = jz
	goto eA
eC:
	pj = Fn27806(m, aG)
	a = m.M
	pk = Fn27806(m, ez)
	a = m.M
	if pj != pk {
		bW = aF
		bX = aG
		goto E
	}
	goto eD
ex:
	eB = bj + 17
	aH = jC
	eC = 1
	aI = jD
eE:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eD == 0 {
		bY = aH
		bZ = aI
		goto D
	}
	if eC == 0 {
		bY = aH
		bZ = aI
		goto D
	}
	if aI != eD {
		goto eF
	}
eG:
	eE = 1
	jE = aH + eE
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	if jF != 0 {
		eB = eB + eE
		aH = jE
		eC = eC - eE
		aI = jF
		goto eE
	}
	jG = jE
	goto ey
eF:
	po = Fn27806(m, aI)
	a = m.M
	pp = Fn27806(m, eD)
	a = m.M
	if po != pp {
		bY = aH
		bZ = aI
		goto D
	}
	goto eG
cX:
	jI = 2
	goto cY
cZ:
	jJ = 2
	goto c0
c1:
	jK = 2
	goto c2
c3:
	jL = 2
	goto c4
c5:
	jM = 2
	goto c6
c7:
	jN = 2
	goto c8
c9:
	jO = 2
	goto da
db:
	jP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	pv = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	Fn5441(m, b, jP+16, pv)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	goto dc
dd:
	Fn5441(m, b, 9121310, 2)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	py = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	Fn5441(m, b, jQ+16, py)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto de
df:
	Fn5441(m, b, 9107955, 4)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aM)))
	pB = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	Fn5441(m, b, jR+16, pB)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto dg
dh:
	Fn5441(m, b, 9058995, 4)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aL)))
	pE = *(*int32)(unsafe.Add(a, uint32(jS)+12))
	Fn5441(m, b, jS+16, pE)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto di
dj:
	Fn5441(m, b, 9061759, 4)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aK)))
	pH = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	Fn5441(m, b, jT+16, pH)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto dk
dl:
	Fn5441(m, b, 9061758, 5)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aO)))
	pK = *(*int32)(unsafe.Add(a, uint32(jU)+12))
	Fn5441(m, b, jU+16, pK)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	goto dm
cW:
	c = -1
	goto b
l:
	if cf == 7 {
		goto eH
	}
	fq = cf
eI:
	if fq == 8 {
		goto eJ
	}
	fv = fq
eK:
	if fv != 12 {
		me = fv
		goto ay
	}
	k3 = e + 16
	k4 = 9067278
	if k3 == k4 {
		goto eL
	}
	fw = k3
	fx = k4
	k5 = 12
eM:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(ra)+uint32(_consts[9]))))
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(rb)+uint32(_consts[9]))))
	if k6 == k7 {
		goto eN
	}
	fz = k6 - k7
az:
	if fz != 0 {
		goto eO
	}
	Fn5440(m, b, 1, 9024425, 6)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	Fn5441(m, b, 9067278, 12)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038238
	goto d
by:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if kt != 5 {
		cf = kt
		goto l
	}
	ku = 9008720
	if b0 == ku {
		goto eP
	}
	e6 = b0
	e7 = ku
	kv = 5
eQ:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(qz)+uint32(_consts[9]))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(qA)+uint32(_consts[9]))))
	if kw == kx {
		goto eR
	}
	e9 = kw - kx
aA:
	if e9 == 0 {
		goto eS
	}
	qY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cf = qY
	goto l
aB:
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
bz:
	Fn5440(m, b, 2, 9024425, 6)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	Fn5441(m, b, 9105513, 5)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	qx = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn5476(m, b, qx)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	goto aB
aC:
	Fn5440(m, b, 3, 9024425, 6)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	Fn5441(m, b, 9105513, 5)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn5476(m, b, qr)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	qt = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	Fn5441(m, b, ks+16, qt)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	goto aB
bA:
	kn = 8712293
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(bk+16))))
	if ko != 0 {
		goto eT
	}
	kr = kn
eU:
	b7 = kr
	b8 = 0
F:
	qm = Fn27806(m, b8)
	a = m.M
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	qo = Fn27806(m, qn)
	a = m.M
	if qm-qo != 0 {
		c = aQ
		goto b
	}
	goto aC
bB:
	ki = 8787125
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bk+16))))
	if kj != 0 {
		goto eV
	}
	km = ki
eW:
	b5 = km
	b6 = 0
G:
	qh = Fn27806(m, b6)
	a = m.M
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	qj = Fn27806(m, qi)
	a = m.M
	if qh-qj == 0 {
		goto aC
	}
	c = aQ
	goto b
eX:
	if n <= 0 {
		goto eY
	}
	Fn5440(m, b, 2, 9024425, 6)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	Fn5441(m, b, 9028436, 8)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p0 != 6 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	j7 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	switch j7 - 2 {
	case 0:
		goto eZ
	case 1:
		goto e0
	default:
	}
H:
	qb = Fn11659(m, G)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	if qb != 0 {
		goto e1
	}
	Fn5441(m, b, 9099543, 3)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto t
bt:
	jW = e + 16
	jX = 9028436
	if jW == jX {
		goto e2
	}
	eH = jW
	eI = jX
	jY = 8
e3:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(pQ)+uint32(_consts[9]))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(pR)+uint32(_consts[9]))))
	if jZ == j0 {
		goto e4
	}
	eK = jZ - j0
aD:
	if eK == 0 {
		goto eX
	}
	pS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eL = pS
	goto bu
e2:
	eK = 0
	goto aD
e5:
	eK = 0
	goto aD
e4:
	eJ = 1
	j1 = jY - eJ
	if j1 != 0 {
		eH = eH + eJ
		eI = eI + eJ
		jY = j1
		goto e3
	}
	goto e5
bv:
	eP = 0
	goto ag
e6:
	eP = 0
	goto ag
bx:
	eO = 1
	j6 = j3 - eO
	if j6 != 0 {
		eM = eM + eO
		eN = eN + eO
		j3 = j6
		goto bw
	}
	goto e6
eY:
	c = -1
	goto b
eZ:
	kd = 8673057
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if ke != 0 {
		goto e7
	}
	kh = kd
e8:
	b3 = kh
	b4 = 0
I:
	p8 = Fn27806(m, b4)
	a = m.M
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	qa = Fn27806(m, p9)
	a = m.M
	if p8-qa == 0 {
		goto am
	}
	goto H
e0:
	j8 = 8770542
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if j9 != 0 {
		goto e9
	}
	kc = j8
fa:
	b1 = kc
	b2 = 0
J:
	p3 = Fn27806(m, b2)
	a = m.M
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	p5 = Fn27806(m, p4)
	a = m.M
	if p3-p5 != 0 {
		goto H
	}
	goto am
e9:
	eQ = aR + 17
	aS = j8
	eR = 2
	aT = j9
fb:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if eS == 0 {
		b1 = aS
		b2 = aT
		goto J
	}
	if eR == 0 {
		b1 = aS
		b2 = aT
		goto J
	}
	if aT != eS {
		goto fc
	}
fd:
	eT = 1
	ka = aS + eT
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if kb != 0 {
		eQ = eQ + eT
		aS = ka
		eR = eR - eT
		aT = kb
		goto fb
	}
	kc = ka
	goto fa
fc:
	p1 = Fn27806(m, aT)
	a = m.M
	p2 = Fn27806(m, eS)
	a = m.M
	if p1 != p2 {
		b1 = aS
		b2 = aT
		goto J
	}
	goto fd
e7:
	eU = aR + 17
	aU = kd
	eV = 1
	aV = ke
fe:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if eW == 0 {
		b3 = aU
		b4 = aV
		goto I
	}
	if eV == 0 {
		b3 = aU
		b4 = aV
		goto I
	}
	if aV != eW {
		goto ff
	}
fg:
	eX = 1
	kf = aU + eX
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if kg != 0 {
		eU = eU + eX
		aU = kf
		eV = eV - eX
		aV = kg
		goto fe
	}
	kh = kf
	goto e8
ff:
	p6 = Fn27806(m, aV)
	a = m.M
	p7 = Fn27806(m, eW)
	a = m.M
	if p6 != p7 {
		b3 = aU
		b4 = aV
		goto I
	}
	goto fg
e1:
	Fn5441(m, b, 9072494, 2)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto t
eV:
	eY = bk + 17
	aW = ki
	eZ = 4
	aX = kj
fh:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if e0 == 0 {
		b5 = aW
		b6 = aX
		goto G
	}
	if eZ == 0 {
		b5 = aW
		b6 = aX
		goto G
	}
	if aX != e0 {
		goto fi
	}
fj:
	e1 = 1
	kk = aW + e1
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if kl != 0 {
		eY = eY + e1
		aW = kk
		eZ = eZ - e1
		aX = kl
		goto fh
	}
	km = kk
	goto eW
fi:
	qf = Fn27806(m, aX)
	a = m.M
	qg = Fn27806(m, e0)
	a = m.M
	if qf != qg {
		b5 = aW
		b6 = aX
		goto G
	}
	goto fj
eT:
	e2 = bk + 17
	aY = kn
	e3 = 2
	aZ = ko
fk:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if e4 == 0 {
		b7 = aY
		b8 = aZ
		goto F
	}
	if e3 == 0 {
		b7 = aY
		b8 = aZ
		goto F
	}
	if aZ != e4 {
		goto fl
	}
fm:
	e5 = 1
	kp = aY + e5
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if kq != 0 {
		e2 = e2 + e5
		aY = kp
		e3 = e3 - e5
		aZ = kq
		goto fk
	}
	kr = kp
	goto eU
fl:
	qk = Fn27806(m, aZ)
	a = m.M
	ql = Fn27806(m, e4)
	a = m.M
	if qk != ql {
		b7 = aY
		b8 = aZ
		goto F
	}
	goto fm
eP:
	e9 = 0
	goto aA
fn:
	e9 = 0
	goto aA
eR:
	e8 = 1
	ky = kv - e8
	if ky != 0 {
		e6 = e6 + e8
		e7 = e7 + e8
		kv = ky
		goto eQ
	}
	goto fn
eS:
	if 0 < n {
		goto fo
	}
	Fn5440(m, b, 1, 9024425, 6)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	Fn5441(m, b, 9008720, 5)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
fo:
	bl = -1
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if qB != 6 {
		c = bl
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	qC = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	switch qC - 2 {
	case 0:
		goto fq
	case 1:
		goto fr
	case 2:
		goto fs
	default:
		c = bl
		goto b
	}
K:
	Fn5440(m, b, 2, 9024425, 6)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	Fn5441(m, b, 9008720, 5)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(G)))
	qU = *(*int32)(unsafe.Add(a, uint32(kO)+12))
	Fn5441(m, b, kO+16, qU)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	goto fp
fs:
	kJ = 8629116
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if kK != 0 {
		goto ft
	}
	kN = kJ
fu:
	cd = kN
	ce = 0
L:
	qP = Fn27806(m, ce)
	a = m.M
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	qR = Fn27806(m, qQ)
	a = m.M
	if qP-qR != 0 {
		c = bl
		goto b
	}
	goto K
fr:
	kE = 8770542
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if kF != 0 {
		goto fv
	}
	kI = kE
fw:
	cb = kI
	cc = 0
M:
	qK = Fn27806(m, cc)
	a = m.M
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	qM = Fn27806(m, qL)
	a = m.M
	if qK-qM == 0 {
		goto K
	}
	c = bl
	goto b
fq:
	kz = 8673057
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if kA != 0 {
		goto fx
	}
	kD = kz
fy:
	b9 = kD
	ca = 0
N:
	qF = Fn27806(m, ca)
	a = m.M
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	qH = Fn27806(m, qG)
	a = m.M
	if qF-qH == 0 {
		goto K
	}
	c = bl
	goto b
fx:
	fa = ad + 17
	a0 = kz
	fb = 1
	a1 = kA
fz:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if fc == 0 {
		b9 = a0
		ca = a1
		goto N
	}
	if fb == 0 {
		b9 = a0
		ca = a1
		goto N
	}
	if a1 != fc {
		goto fA
	}
fB:
	fd = 1
	kB = a0 + fd
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if kC != 0 {
		fa = fa + fd
		a0 = kB
		fb = fb - fd
		a1 = kC
		goto fz
	}
	kD = kB
	goto fy
fA:
	qD = Fn27806(m, a1)
	a = m.M
	qE = Fn27806(m, fc)
	a = m.M
	if qD != qE {
		b9 = a0
		ca = a1
		goto N
	}
	goto fB
fv:
	fe = ad + 17
	a2 = kE
	ff = 2
	a3 = kF
fC:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if fg == 0 {
		cb = a2
		cc = a3
		goto M
	}
	if ff == 0 {
		cb = a2
		cc = a3
		goto M
	}
	if a3 != fg {
		goto fD
	}
fE:
	fh = 1
	kG = a2 + fh
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if kH != 0 {
		fe = fe + fh
		a2 = kG
		ff = ff - fh
		a3 = kH
		goto fC
	}
	kI = kG
	goto fw
fD:
	qI = Fn27806(m, a3)
	a = m.M
	qJ = Fn27806(m, fg)
	a = m.M
	if qI != qJ {
		cb = a2
		cc = a3
		goto M
	}
	goto fE
ft:
	fi = ad + 17
	a4 = kJ
	fj = 3
	a5 = kK
fF:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if fk == 0 {
		cd = a4
		ce = a5
		goto L
	}
	if fj == 0 {
		cd = a4
		ce = a5
		goto L
	}
	if a5 != fk {
		goto fG
	}
fH:
	fl = 1
	kL = a4 + fl
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	if kM != 0 {
		fi = fi + fl
		a4 = kL
		fj = fj - fl
		a5 = kM
		goto fF
	}
	kN = kL
	goto fu
fG:
	qN = Fn27806(m, a5)
	a = m.M
	qO = Fn27806(m, fk)
	a = m.M
	if qN != qO {
		cd = a4
		ce = a5
		goto L
	}
	goto fH
eH:
	kP = e + 16
	kQ = 9111077
	if kP == kQ {
		goto fI
	}
	fm = kP
	fn = kQ
	kR = 7
fJ:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(qZ)+uint32(_consts[9]))))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(q0)+uint32(_consts[9]))))
	if kS == kT {
		goto fK
	}
	fp = kS - kT
aE:
	if fp == 0 {
		goto fL
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fq = q6
	goto eI
fI:
	fp = 0
	goto aE
fM:
	fp = 0
	goto aE
fK:
	fo = 1
	kU = kR - fo
	if kU != 0 {
		fm = fm + fo
		fn = fn + fo
		kR = kU
		goto fJ
	}
	goto fM
fL:
	kV = -1
	if n <= 0 {
		c = kV
		goto b
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q1 != 6 {
		c = kV
		goto b
	}
	Fn5440(m, b, 2, 9024425, 6)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	Fn5441(m, b, 9111077, 7)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(G)))
	q4 = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	Fn5441(m, b, kW+16, q4)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
ay:
	X = -1
	if me != 7 {
		c = X
		goto b
	}
	mf = e + 16
	mg = 9086249
	if mf == mg {
		goto fN
	}
	gj = mf
	gk = mg
	mh = 7
fO:
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(sr)+uint32(_consts[9]))))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(ss)+uint32(_consts[9]))))
	if mi == mj {
		goto fP
	}
	gm = mi - mj
aF:
	if gm == 0 {
		goto fQ
	}
	sO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if sO != 7 {
		c = X
		goto b
	}
	mz = e + 16
	mA = 9105511
	if mz == mA {
		goto fR
	}
	gw = mz
	gx = mA
	mB = 7
fS:
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(sP)+uint32(_consts[9]))))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(sQ)+uint32(_consts[9]))))
	if mC == mD {
		goto fT
	}
	gz = mC - mD
aG:
	if gz != 0 {
		c = X
		goto b
	}
	Fn5440(m, b, 2, 9024425, 6)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	Fn5441(m, b, 9105511, 7)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
eO:
	sq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	me = sq
	goto ay
fU:
	bm = 0
	k9 = 1
	la = -1
	if n <= bm {
		cr = la
		goto O
	}
	if n == 1 {
		goto aH
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if re != 7 {
		cr = la
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(H)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	if lb == 0 {
		goto aH
	}
	rf = *(*int32)(unsafe.Add(a, uint32(fA)+16))
	lc = 0
	ld = lb
	L = bm
	ae = rf
	N = d
	O = bm
	P = d
	Q = d
	R = d
fV:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+8)))
	if rg&4 != 0 {
		goto fW
	}
	rh = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	B = rh
	le = ae + 24
fX:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if lf == 0 {
		x = L
		C = N
		u = O
		D = P
		E = Q
		F = R
		goto g
	}
	if B == 0 {
		x = L
		C = N
		u = O
		D = P
		E = Q
		F = R
		goto g
	}
	if lf == 10 {
		goto fY
	}
	W = ae
fZ:
	lg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if lg == 8 {
		goto f0
	}
	fF = lg
f1:
	if fF == 6 {
		goto f2
	}
	fK = fF
f3:
	if fK != 5 {
		fT = fK
		goto P
	}
	cg = B + 16
	lt = 8446188
	if cg == lt {
		goto f4
	}
	fL = cg
	fM = lt
	lu = 5
f5:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[9]))))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(rr)+uint32(_consts[9]))))
	if lv == lw {
		goto f6
	}
	fO = lv - lw
aI:
	if fO != 0 {
		goto f7
	}
	rs = Fn11659(m, W)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	x = L
	C = N
	u = O
	D = P
	E = rs
	F = R
g:
	lO = ld - 1
	if lO != 0 {
		lc = B
		ld = lO
		L = x
		ae = le
		N = C
		O = u
		P = D
		Q = E
		R = F
		goto fV
	}
	if u != 0 {
		goto f8
	}
	f2 = 2
f9:
	lP = 0
	lQ = base.B2i32(u == lP)
	if x == lP {
		goto ga
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(x)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+24))
	f3 = lQ
	bn = x
	f4 = f2
	ci = C
	f5 = u
	cj = D
	ck = E
	cl = F
	f6 = 0
	f7 = rK << 1
aJ:
	cm = 1
	Fn5440(m, b, f7+(cl&cm+(f4|ck&cm)+cj&cm)+ci&cm, 9024425, 6)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	Fn5441(m, b, 9096839, 8)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if rN != 6 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	lS = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	switch lS - 2 {
	case 0:
		goto gb
	case 1:
		goto gc
	default:
	}
Q:
	rY = Fn11659(m, H)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	if rY != 0 {
		goto gd
	}
	Fn5441(m, b, 9099543, 3)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
aK:
	if f3 == 0 {
		goto ge
	}
gf:
	if f6 != 0 {
		goto R
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if r6 == 7 {
		goto gg
	}
	Fn5441(m, b, 9013126, 6)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(bn)))
	sk = *(*int32)(unsafe.Add(a, uint32(md)+12))
	Fn5441(m, b, md+16, sk)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
R:
	if ck&1 != 0 {
		goto gh
	}
gi:
	if ci&1 != 0 {
		goto gj
	}
gk:
	if cj&1 != 0 {
		goto gl
	}
gm:
	gh = 0
	if cl&1 == gh {
		cr = gh
		goto O
	}
	Fn5441(m, b, 9064101, 6)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	cr = gh
O:
	gi = cr
aL:
	if gi != 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038241
	goto d
eJ:
	kX = e + 16
	kY = 9096839
	if kX == kY {
		goto gp
	}
	fr = kX
	fs = kY
	kZ = 8
gq:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(q7)+uint32(_consts[9]))))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(q8)+uint32(_consts[9]))))
	if k0 == k1 {
		goto gr
	}
	fu = k0 - k1
aM:
	if fu == 0 {
		goto fU
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fv = q9
	goto eK
gp:
	fu = 0
	goto aM
gs:
	fu = 0
	goto aM
gr:
	ft = 1
	k2 = kZ - ft
	if k2 != 0 {
		fr = fr + ft
		fs = fs + ft
		kZ = k2
		goto gq
	}
	goto gs
eL:
	fz = 0
	goto az
gt:
	fz = 0
	goto az
eN:
	fy = 1
	k8 = k5 - fy
	if k8 != 0 {
		fw = fw + fy
		fx = fx + fy
		k5 = k8
		goto eM
	}
	goto gt
aH:
	f3 = 1
	bn = bm
	f4 = 2
	ci = d
	f5 = bm
	cj = d
	ck = d
	cl = d
	f6 = k9
	f7 = 0
	goto aJ
fW:
	B = lc
	le = ae + 16
	goto fX
fY:
	ri = *(*int32)(unsafe.Add(a, uint32(ae)))
	W = ri + 8
	goto fZ
f0:
	lh = B + 16
	li = 8488702
	if lh == li {
		goto gu
	}
	fB = lh
	fC = li
	lj = 8
gv:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(rj)+uint32(_consts[9]))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(rk)+uint32(_consts[9]))))
	if lk == ll {
		goto gw
	}
	fE = lk - ll
aN:
	if fE == 0 {
		goto gx
	}
	rm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fF = rm
	goto f1
gu:
	fE = 0
	goto aN
gy:
	fE = 0
	goto aN
gw:
	fD = 1
	lm = lj - fD
	if lm != 0 {
		fB = fB + fD
		fC = fC + fD
		lj = lm
		goto gv
	}
	goto gy
gx:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if rl == 6 {
		x = L
		C = N
		u = W
		D = P
		E = Q
		F = R
		goto g
	}
	gi = -1
	goto aL
P:
	if fT != 6 {
		x = L
		C = N
		u = O
		D = P
		E = Q
		F = R
		goto g
	}
	ch = B + 16
	lE = 8436977
	if ch == lE {
		goto gz
	}
	fU = ch
	fV = lE
	lF = 6
gA:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(rA)+uint32(_consts[9]))))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(rB)+uint32(_consts[9]))))
	if lG == lH {
		goto gB
	}
	fX = lG - lH
aO:
	if fX == 0 {
		goto gC
	}
	rE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if rE != 6 {
		x = L
		C = N
		u = O
		D = P
		E = Q
		F = R
		goto g
	}
	lJ = 8626260
	if ch == lJ {
		goto gD
	}
	fY = ch
	fZ = lJ
	lK = 6
gE:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(rF)+uint32(_consts[9]))))
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(rG)+uint32(_consts[9]))))
	if lL == lM {
		goto gF
	}
	f1 = lL - lM
aP:
	if f1 != 0 {
		x = L
		C = N
		u = O
		D = P
		E = Q
		F = R
		goto g
	}
	rH = Fn11659(m, W)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	x = L
	C = N
	u = O
	D = P
	E = Q
	F = rH
	goto g
f7:
	ly = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ly != 5 {
		fT = ly
		goto P
	}
	lz = 8673671
	if cg == lz {
		goto gG
	}
	fP = cg
	fQ = lz
	lA = 5
gH:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(rv)+uint32(_consts[9]))))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(rw)+uint32(_consts[9]))))
	if lB == lC {
		goto gI
	}
	fS = lB - lC
aQ:
	if fS == 0 {
		goto gJ
	}
	rz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fT = rz
	goto P
gK:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if ru&254 == 6 {
		x = W
		C = N
		u = O
		D = P
		E = Q
		F = R
		goto g
	}
	gi = -1
	goto aL
f2:
	ln = B + 16
	lo = 8417330
	if ln == lo {
		goto gL
	}
	fG = ln
	fH = lo
	lp = 6
gM:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(rn)+uint32(_consts[9]))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(ro)+uint32(_consts[9]))))
	if lq == lr {
		goto gN
	}
	fJ = lq - lr
aR:
	if fJ == 0 {
		goto gK
	}
	rp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fK = rp
	goto f3
gL:
	fJ = 0
	goto aR
gO:
	fJ = 0
	goto aR
gN:
	fI = 1
	ls = lp - fI
	if ls != 0 {
		fG = fG + fI
		fH = fH + fI
		lp = ls
		goto gM
	}
	goto gO
f4:
	fO = 0
	goto aI
gP:
	fO = 0
	goto aI
f6:
	fN = 1
	lx = lu - fN
	if lx != 0 {
		fL = fL + fN
		fM = fM + fN
		lu = lx
		goto f5
	}
	goto gP
gG:
	fS = 0
	goto aQ
gQ:
	fS = 0
	goto aQ
gI:
	fR = 1
	lD = lA - fR
	if lD != 0 {
		fP = fP + fR
		fQ = fQ + fR
		lA = lD
		goto gH
	}
	goto gQ
gJ:
	rx = Fn11659(m, W)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	x = L
	C = rx
	u = O
	D = P
	E = Q
	F = R
	goto g
gz:
	fX = 0
	goto aO
gR:
	fX = 0
	goto aO
gB:
	fW = 1
	lI = lF - fW
	if lI != 0 {
		fU = fU + fW
		fV = fV + fW
		lF = lI
		goto gA
	}
	goto gR
gC:
	rC = Fn11659(m, W)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	x = L
	C = N
	u = O
	D = rC
	E = Q
	F = R
	goto g
gD:
	f1 = 0
	goto aP
gS:
	f1 = 0
	goto aP
gF:
	f0 = 1
	lN = lK - f0
	if lN != 0 {
		fY = fY + f0
		fZ = fZ + f0
		lK = lN
		goto gE
	}
	goto gS
f8:
	f2 = 4
	goto f9
ga:
	lR = 0
	f3 = lQ
	bn = lR
	f4 = f2
	ci = C
	f5 = u
	cj = D
	ck = E
	cl = F
	f6 = k9
	f7 = lR
	goto aJ
aS:
	Fn5441(m, b, a6+16, lS)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto aK
gb:
	lY = 8673057
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+16))))
	if lZ != 0 {
		goto gT
	}
	l4 = lY
gU:
	cp = l4
	cq = 0
S:
	rV = Fn27806(m, cq)
	a = m.M
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	rX = Fn27806(m, rW)
	a = m.M
	if rV-rX == 0 {
		goto aS
	}
	goto Q
gc:
	lT = 8770542
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+16))))
	if lU != 0 {
		goto gV
	}
	lX = lT
gW:
	cn = lX
	co = 0
T:
	rQ = Fn27806(m, co)
	a = m.M
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	rS = Fn27806(m, rR)
	a = m.M
	if rQ-rS != 0 {
		goto Q
	}
	goto aS
gV:
	f8 = a6 + 17
	a7 = lT
	f9 = 2
	a8 = lU
gX:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if ga == 0 {
		cn = a7
		co = a8
		goto T
	}
	if f9 == 0 {
		cn = a7
		co = a8
		goto T
	}
	if a8 != ga {
		goto gY
	}
gZ:
	gb = 1
	lV = a7 + gb
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	if lW != 0 {
		f8 = f8 + gb
		a7 = lV
		f9 = f9 - gb
		a8 = lW
		goto gX
	}
	lX = lV
	goto gW
gY:
	rO = Fn27806(m, a8)
	a = m.M
	rP = Fn27806(m, ga)
	a = m.M
	if rO != rP {
		cn = a7
		co = a8
		goto T
	}
	goto gZ
gT:
	gc = a6 + 17
	a9 = lY
	gd = 1
	ba = lZ
g0:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ge == 0 {
		cp = a9
		cq = ba
		goto S
	}
	if gd == 0 {
		cp = a9
		cq = ba
		goto S
	}
	if ba != ge {
		goto g1
	}
g2:
	gf = 1
	l2 = a9 + gf
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	if l3 != 0 {
		gc = gc + gf
		a9 = l2
		gd = gd - gf
		ba = l3
		goto g0
	}
	l4 = l2
	goto gU
g1:
	rT = Fn27806(m, ba)
	a = m.M
	rU = Fn27806(m, ge)
	a = m.M
	if rT != rU {
		cp = a9
		cq = ba
		goto S
	}
	goto g2
gd:
	Fn5441(m, b, 9072494, 2)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto aK
ge:
	Fn5441(m, b, 9028632, 8)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(f5)))
	r4 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	Fn5441(m, b, l5+16, r4)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	goto gf
gg:
	gg = *(*int32)(unsafe.Add(a, uint32(bn)))
	l6 = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	if l6 == 0 {
		goto R
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	r8 = *(*int32)(unsafe.Add(a, uint32(gg)+16))
	bo = r8
	l7 = l6
g3:
	l8 = bo + 8
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	if r9 == 0 {
		goto i
	}
	Fn5441(m, b, 9013126, 6)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	if sb == 6 {
		goto g4
	}
	af = Fn11646(m, bo)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	sf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn5441(m, b, af+16, sf)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	ma = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ma&64 != 0 {
		goto i
	}
	sh = *(*int32)(unsafe.Add(a, uint32(af)))
	mb = sh - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = mb
	if mb != 0 {
		goto i
	}
	if ma&128 != 0 {
		goto g5
	}
	Fn9438(m, af)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
i:
	mc = l7 - 1
	if mc != 0 {
		bo = bo + (r7<<1&8 ^ 24)
		l7 = mc
		goto g3
	}
	goto R
g4:
	l9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	sc = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	Fn5441(m, b, l9+16, sc)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	goto i
g5:
	Fn27978(m, af)
	a = m.M
	goto i
gh:
	Fn5441(m, b, 9020164, 5)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	goto gi
gj:
	Fn5441(m, b, 9072873, 5)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	goto gk
gl:
	Fn5441(m, b, 9018328, 6)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto gm
gn:
	c = -1
	goto b
fN:
	gm = 0
	goto aF
g6:
	gm = 0
	goto aF
fP:
	gl = 1
	mk = mh - gl
	if mk != 0 {
		gj = gj + gl
		gk = gk + gl
		mh = mk
		goto fO
	}
	goto g6
fQ:
	if n <= 0 {
		c = X
		goto b
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if st != 6 {
		c = X
		goto b
	}
	if n != 1 {
		goto g7
	}
	Fn5440(m, b, 2, 9024425, 6)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	Fn5441(m, b, 9086249, 7)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	mx = G
g8:
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	sM = *(*int32)(unsafe.Add(a, uint32(my)+12))
	Fn5441(m, b, my+16, sM)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = -559038240
	goto d
g7:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if su != 6 {
		c = X
		goto b
	}
	ml = l0 + 80
	bp = *(*int32)(unsafe.Add(a, uint32(ml)))
	sv = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	switch sv - 5 {
	case 0:
		goto g9
	default:
		c = X
		goto b
	case 2:
		goto ha
	}
aT:
	Fn5440(m, b, 3, 9024425, 6)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	Fn5441(m, b, 9086249, 7)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(G)))
	sI = *(*int32)(unsafe.Add(a, uint32(mw)+12))
	Fn5441(m, b, mw+16, sI)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	mx = ml
	goto g8
g9:
	mr = 8592375
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(bp+16))))
	if ms != 0 {
		goto hb
	}
	mv = mr
hc:
	cu = mv
	cv = 0
U:
	sD = Fn27806(m, cv)
	a = m.M
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	sF = Fn27806(m, sE)
	a = m.M
	if sD-sF != 0 {
		c = X
		goto b
	}
	goto aT
ha:
	mm = 8437660
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(bp+16))))
	if mn != 0 {
		goto hd
	}
	mq = mm
he:
	cs = mq
	ct = 0
V:
	sy = Fn27806(m, ct)
	a = m.M
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	sA = Fn27806(m, sz)
	a = m.M
	if sy-sA == 0 {
		goto aT
	}
	c = X
	goto b
hd:
	gn = bp + 17
	bb = mm
	gp = 6
	bc = mn
hf:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if gq == 0 {
		cs = bb
		ct = bc
		goto V
	}
	if gp == 0 {
		cs = bb
		ct = bc
		goto V
	}
	if bc != gq {
		goto hg
	}
hh:
	gr = 1
	mo = bb + gr
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	if mp != 0 {
		gn = gn + gr
		bb = mo
		gp = gp - gr
		bc = mp
		goto hf
	}
	mq = mo
	goto he
hg:
	sw = Fn27806(m, bc)
	a = m.M
	sx = Fn27806(m, gq)
	a = m.M
	if sw != sx {
		cs = bb
		ct = bc
		goto V
	}
	goto hh
hb:
	gs = bp + 17
	bd = mr
	gt = 4
	be = ms
hi:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if gu == 0 {
		cu = bd
		cv = be
		goto U
	}
	if gt == 0 {
		cu = bd
		cv = be
		goto U
	}
	if be != gu {
		goto hj
	}
hk:
	gv = 1
	mt = bd + gv
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(gs))))
	if mu != 0 {
		gs = gs + gv
		bd = mt
		gt = gt - gv
		be = mu
		goto hi
	}
	mv = mt
	goto hc
hj:
	sB = Fn27806(m, be)
	a = m.M
	sC = Fn27806(m, gu)
	a = m.M
	if sB != sC {
		cu = bd
		cv = be
		goto U
	}
	goto hk
fR:
	gz = 0
	goto aG
hl:
	gz = 0
	goto aG
fT:
	gy = 1
	mE = mB - gy
	if mE != 0 {
		gw = gw + gy
		gx = gx + gy
		mB = mE
		goto fS
	}
	goto hl
bE:
	Fn5441(m, b, 9107955, 4)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(gD)))
	s3 = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	Fn5441(m, b, mL+16, s3)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	goto bF
bG:
	mM = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if mM == 0 {
		goto n
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	s8 = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	br = s8
	mN = mM
hm:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(br+8))))
	switch s9 {
	case 0:
		goto j
	default:
	case 6:
		goto hn
	}
	ag = Fn11646(m, br)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	td = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn5441(m, b, ag+16, td)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if mP&64 != 0 {
		goto j
	}
	tf = *(*int32)(unsafe.Add(a, uint32(ag)))
	mQ = tf - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mQ
	if mQ != 0 {
		goto j
	}
	if mP&128 != 0 {
		goto ho
	}
	Fn9438(m, ag)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
j:
	mR = mN - 1
	if mR != 0 {
		br = br + (s7<<1&8 ^ 24)
		mN = mR
		goto hm
	}
	goto n
hn:
	mO = *(*int32)(unsafe.Add(a, uint32(br)))
	ta = *(*int32)(unsafe.Add(a, uint32(mO)+12))
	Fn5441(m, b, mO+16, ta)
	a = m.M
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	goto j
ho:
	Fn27978(m, ag)
	a = m.M
	goto j
a1:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
Z:
	Fn9438(m, cx)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+120)))
	if mV == 0 {
		goto hp
	}
	if mV&2 != 0 {
		goto aU
	}
	cy = Fn5458(m, f, I+12)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if cy != 0 {
		goto hq
	}
hr:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
a2:
	mS = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if mS != 0 {
		goto hs
	}
ht:
	Fn11741(m, f+136, bf)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	to = *(*int32)(unsafe.Add(a, uint32(f)+136))
	tp = *(*int32)(unsafe.Add(a, uint32(f)+140))
	gF = tp
	mU = to
hu:
	if bf != 0 {
		goto hv
	}
hw:
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = bf + gF
	goto Z
hs:
	tm = *(*int32)(unsafe.Add(a, uint32(f)+144))
	mT = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if uint32(bf) < uint32(tm-mT) {
		gF = mT
		mU = mS
		goto hu
	}
	goto ht
hv:
	base.MemoryCopy(m, gF+mU, cx, bf)
	goto hw
hp:
	tu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	tv = Fn5513(m, l0, l1, f, 0, tu)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto h
aU:
	tA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gJ = Fn5549(m, f)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = tA
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 3861
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+172)))
	*(*uint8)(unsafe.Add(a, uint32(gJ)+4)) = uint8(tC)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if tD != 10 {
		goto hx
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	tG = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = m4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tG
	*(*int32)(unsafe.Add(a, uint32(l1))) = gK
	if m4&65280 == 0 {
		goto h
	}
	tH = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = tH + 1
	goto h
hq:
	mW = 9121617
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if mX == 0 {
		goto hy
	}
	gG = cy + 1
	bg = mW
	gH = 6
	bs = mX
hz:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if bs != mY {
		cz = bg
		cA = bs
		goto W
	}
	if mY == 0 {
		cz = bg
		cA = bs
		goto W
	}
	if gH == 0 {
		cz = bg
		cA = bs
		goto W
	}
	gI = 1
	mZ = bg + gI
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(gG))))
	if m0 != 0 {
		gG = gG + gI
		bg = mZ
		gH = gH - gI
		bs = m0
		goto hz
	}
	cz = mZ
	cA = 0
W:
	m1 = cz
	m2 = cA
hA:
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	Fn9438(m, cy)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	if m2-ty == 0 {
		goto aU
	}
	goto hr
hy:
	m1 = mW
	m2 = 0
	goto hA
hx:
	tE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = m3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tE
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	if m3&65280 == 0 {
		goto h
	}
	tF = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = tF + 1
	goto h
}
func Fn6314(m *base.Module) int32 {
	a := m.M
	var d, b, bc, dc, hh, dd, hi, hj, hk, hl, hm, hn, de, ho, hp, D int32
	var hq, hr, hs, av, ht, df, hu, hv, dg, dh, aw, bd, hw, hx, di, hy int32
	var dj, dk, dl, dm, E, hz, hA, hB, hC, dn, hD, do, be, bf, hE, hF int32
	var hG, dp, hH, dq, dr, ds, hI, hJ, hK, dt, hL, hM, bg, hN, S, hO int32
	var hP, F, hQ, bh, du, bi, dv, bj, hR, hS, dw, hT, hU, ax, dx, ay int32
	var dy, dz, hV, bk, T, hW, hX, dA, hY, dB, dC, dD, bl, hZ, h0, dE int32
	var h1, bm, h2, az, bn, bo, h3, bp, h4, h5, dF, h6, dG, dH, U, dI int32
	var h7, dJ, bq, dK, br, aA, dL, dM, h8, bs, h9, ia, dN, aB, bt, dO int32
	var dP, ib, bu, bv, dQ, bw, ic, id, ie, dR, ig, dS, dT, ih, aC, ii int32
	var ij, dU, bx, ik, by, il, im, dV, in, aD, dW, dX, dY, io, ip, dZ int32
	var d0, bz, bA, iq, ir, is, d1, it, d2, d3, d4, d5, V, iu, iv, d6 int32
	var bB, d7, bC, iw, ix, d8, iy, iz, aE, d9, aF, ea, eb, iA, ec, bD int32
	var bE, iB, iC, ed, iD, ee, ef, eg, eh, W, iE, ei, bF, iF, bG, iG int32
	var iH, ej, iI, ek, el, em, en, X, iJ, eo, bH, iK, bI, iL, iM, ep int32
	var iN, eq, er, aG, es, Y, iO, et, bJ, iP, bK, iQ, iR, eu, iS, ev int32
	var ew, aH, ex, iT, u, iU, iV, ey, bL, ez, bM, iW, iX, eA, iY, iZ int32
	var eB, aI, aJ, eC, eD, i0, eE, bN, aK, i1, i2, eF, i3, eG, eH, eI int32
	var eJ, i4, eK, eL, i5, i6, i7, i8, i9, ja, jb, jc, jd, eM, je, jf int32
	var jg, jh, ji, eN, jj, jk, Z, jl, jm, eO, jn, eP, jo, l, jp, jq int32
	var eQ, aa, jr, js, eR, jt, eS, eT, G, ju, jv, jw, jx, eU, jy, eV int32
	var eW, bO, aL, jz, jA, jB, eX, jC, eY, eZ, e0, e1, jD, jE, bP, jF int32
	var e2, h, n, jG, jH, jI, ab, jJ, jK, H, jL, e3, e4, e5, e6, jM int32
	var jN, bQ, e7, jO, aM, jP, e8, e9, jQ, aN, jR, ac, jS, jT, fa, jU int32
	var jV, jW, jX, jY, v, i, jZ, aO, j0, j1, j2, I, j3, bR, fb, j4 int32
	var fc, j5, j6, fd, j7, aP, j8, j9, ka, aQ, fe, ff, kb, fg, fh, fi int32
	var w, fj, kc, kd, bS, bT, ke, fk, bU, fl, aR, aS, kf, fm, kg, kh int32
	var fn, bV, fo, bW, bX, bY, ki, c, fp, kj, fq, kk, ad, kl, aT, km int32
	var kn, fr, ko, fs, kp, ft, kq, kr, fu, ks, ae, kt, aU, bZ, fv, b0 int32
	var ku, b1, kv, kw, fw, kx, fx, fy, fz, fA, ky, fB, kz, b2, kA, kB int32
	var b3, kC, kD, b4, af, b5, fC, b6, kE, b7, kF, kG, fD, kH, b8, fE int32
	var fF, fG, fH, b9, kI, fI, fJ, ca, kJ, cb, kK, kL, kM, aV, fK, kN int32
	var fL, fM, cc, fN, cd, kO, ce, kP, kQ, fO, kR, J, fP, K, aW, kS int32
	var cf, aX, aY, kT, kU, kV, fQ, kW, fR, fS, fT, fU, cg, aZ, a0, kX int32
	var kY, kZ, fV, k0, ch, fW, ci, fX, fY, k1, k2, a1, x, y, a2, ag int32
	var e, k3, k4, cj, fZ, f0, f1, k5, f2, k6, ck, ah, k7, cl, cm, cn int32
	var f3, f4, f5, co, f6, cp, f7, cq, k8, j, f8, o, cr, p, f9, ga int32
	var gb, L, cs, a3, k9, N, gc, la, lb, gd, lc, ge, ct, cu, cv, cw int32
	var gf, ld, cx, gg, cy, z, ai, le, lf, gh, gi, lg, lh, gj, O, cz int32
	var gk, li, lj, lk, g, a4, cA, aj, cB, q, gl, cC, ak, cD, cE, cF int32
	var gm, gn, gp, cG, gq, cH, gr, gs, a5, gt, gu, cI, cJ, cK, gv, gw int32
	var gx, cL, gy, cM, gz, a6, al, gA, cN, ll, gB, lm, a7, gC, A, B int32
	var a8, am, f, ln, lo, cO, gD, gE, gF, lp, gG, lq, cP, an, lr, cQ int32
	var cR, cS, gH, gI, gJ, cT, gK, cU, gL, cV, ls, k, gM, r, cW, s int32
	var gN, gO, gP, P, cX, a9, lt, Q, gQ, lu, lv, gR, lw, gS, cY, cZ int32
	var c0, c1, gT, lx, c2, gU, c3, C, ao, ly, lz, gV, gW, lA, lB, gX int32
	var R, c4, gY, lC, lD, lE, c5, c6, c7, ap, c8, c9, da, ba, lF, aq int32
	var gZ, db, lG, g0, lH, g1, g2, g3, g4, ar, lI, lJ, g5, lK, as, lL int32
	var lM, g6, lN, at, lO, lP, g7, lQ, g8, au, lR, lS, g9, lT, ha, hb int32
	var lU, hc, lV, lW, t int32
	var lX, hd, he, hf, lY, lZ, hg, l0, l1, l2, l3, l4, l5, l6, l7, l8 int64
	var l9, ma, bb, mb, mc, md, me int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hr, hw, hA, hF, hO, hR, hW, h4, id, il, ir, iw, iB, iG, iL, iQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = iW, i1, ja, jr, jv, jA, kc, km, kv, kF, kK, kP, kU, kY
	d = m.G0
	b = d + -64
	m.G0 = b
	bc = *(*int32)(unsafe.Add(a, _consts[23]))
	if bc == 0 {
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, _consts[24]))
	hi = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if hi != 1 {
		goto i
	}
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if hj&1 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	hk = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if hk == 1 {
		goto M
	}
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if hm != 1 {
		goto n
	}
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if hn&1 != 0 {
		goto n
	}
	de = 0
	Fn8924(m, de, 2, 8805155, de)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	t = -1
c:
	m.G0 = b - -64
	return t
L:
	dc = 0
	Fn8924(m, dc, 2, 8894270, dc)
	a = m.M
	hh = m.ExcPending
	if hh == 0 {
		t = -1
		goto c
	}
a:
	return 0
i:
	l = Fn9954(m, 9120462, 3)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if jq == 1 {
		goto N
	}
	if l != 0 {
		goto O
	}
	jX = Fn9951(m, 9355702, 0, dd)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	v = jX
d:
	if v == 0 {
		goto o
	}
	i = Fn9463(m)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+52)) = uint8(aO)
	l7 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = l7
	l8 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = l8
	l9 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = l9
	ma = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ma
	j0 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = j0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 154618822656
	j1 = *(*int32)(unsafe.Add(a, _consts[36]))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+336))
	I = Fn9722(m, v+24, j2, 2, aO, aO, aO)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[36]))
	fb = *(*int32)(unsafe.Add(a, uint32(bR)+372))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = fb
	j4 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	if j4&64 != 0 {
		goto P
	}
	fc = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = fc
	j5 = *(*int32)(unsafe.Add(a, uint32(bR)+340))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = j5
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = i
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j6&64 != 0 {
		goto R
	}
	fd = 262
S:
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = fd
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+112))
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = j7
o:
	aP = 0
	j8 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if j8 != 1 {
		t = aP
		goto c
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if j9&1 != 0 {
		t = aP
		goto c
	}
	ka = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ka != 1 {
		goto j
	}
	aQ = Fn11250(m, 25636192, 9113515, 7)
	a = m.M
	if aQ == 0 {
		goto j
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if fe == 10 {
		goto T
	}
	fg = aQ
	fh = fe
U:
	if fh&255 != 7 {
		goto j
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fg)))
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if fj == 0 {
		goto V
	}
	bS = fj
W:
	bT = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bT+(ke|bS)<<2)))
	if fk == -1 {
		goto X
	}
	bU = fk + bT
	fl = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	if fl == w {
		bW = bU
		goto p
	}
	aR = bU
	aS = fl
Y:
	kf = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if kf != bS {
		goto k
	}
	if aS == 0 {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if fm != kg {
		goto k
	}
	kh = Fn27942(m, aS+16, w+16, fm)
	a = m.M
	if kh == 0 {
		bW = aR
		goto p
	}
k:
	fn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if fn == -1 {
		goto Z
	}
	bV = fn + bT
	fo = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if fo != w {
		aR = bV
		aS = fo
		goto Y
	}
	bW = bV
p:
	bX = bW
q:
	if bX != 0 {
		t = aP
		goto c
	}
j:
	bY = *(*int32)(unsafe.Add(a, _consts[39]))
	ki = m.G0
	c = ki - 32
	m.G0 = c
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	fp = *(*int32)(unsafe.Add(a, _consts[40]))
	if fp == 0 {
		goto e
	}
	kj = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	if kj == 0 {
		goto e
	}
	fq = bY + 16
	kk = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	ad = Fn7988(m, fq, kk)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	km = Fn11736(m, c+24, aT, 0)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if aT != 0 {
		goto aa
	}
ab:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(kp)+12)) = aT
	ft = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ft&64 != 0 {
		goto r
	}
	if ft&128 != 0 {
		goto ac
	}
	Fn9438(m, ad)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
r:
	kr = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	fu = 0
	ks = *(*int32)(unsafe.Add(a, _consts[41]))
	ae = Fn7548(m, fq, kr, fu, 11, ks, fu, 1)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bZ != 0 {
		goto ad
	}
	b1 = aU
ae:
	kv = Fn11736(m, c+16, b1, 0)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = b1
	fy = fw
	fz = kx
af:
	if aU != 0 {
		goto ag
	}
ah:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ky)+12)) = fx
	fB = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if fB&64 != 0 {
		goto s
	}
	if fB&128 != 0 {
		goto ai
	}
	Fn9438(m, ae)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b2 != 0 {
		goto aj
	}
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b3 != 0 {
		goto al
	}
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b4 == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if af == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 0 {
		goto an
	}
	b7 = af
ao:
	kF = Fn11736(m, c+8, b7, 0)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	b8 = b7
	fE = fD
	fF = kH
ap:
	if af != 0 {
		goto aq
	}
ar:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = b8
	fI = b8
	fJ = fH
as:
	ca = fI + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ca) < uint32(kJ) {
		aV = ca
		fK = fJ
		goto at
	}
	cb = ca
au:
	kK = Fn11736(m, c+8, cb, 0)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = cb
	fK = kM
at:
	kN = 61
	*(*uint8)(unsafe.Add(a, uint32(aV+fK+15))) = uint8(kN)
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(fL+aV)+16)) = uint8(fM)
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = aV
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc == fM {
		goto av
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = fN + 27
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cd) < uint32(kO) {
		J = cc
		fP = fN
		K = cd
		goto aw
	}
	ce = cd
ax:
	kP = Fn11736(m, c, ce, 0)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	kR = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	J = fO
	fP = kR
	K = ce
aw:
	aW = J + fP
	mb = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = mb
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	kS = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(aW)+39)) = kS
	mc = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = mc
	md = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = md
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cf == 0 {
		goto ay
	}
	aX = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if aX == 0 {
		goto az
	}
	aY = K + aX
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(kT) <= uint32(aY) {
		goto aA
	}
	fR = J
	fS = K
aB:
	if aX != 0 {
		goto aC
	}
aD:
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = aY
	cg = fU
	aZ = aY
u:
	a0 = aZ + 9
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(kX) <= uint32(a0) {
		goto aE
	}
	ch = cg
	fW = aZ
aF:
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = a0
	ci = 16
	fX = ch + ci
	fY = fX + fW
	k1 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	*(*uint8)(unsafe.Add(a, uint32(fY)+8)) = uint8(k1)
	me = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(fY))) = me
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(fX+a0))) = uint8(k2)
	a1 = *(*int32)(unsafe.Add(a, _consts[40]))
	x = a1 + ci
	y = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = a2 + ci
	e = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	switch e {
	case 0:
		g = x
		a4 = e
		cA = a1
		aj = y
		goto v
	case 1:
		goto aG
	default:
	}
	if uint32(y) < uint32(e) {
		goto b
	}
	cj = x + y
	if base.B2i32(1023 < uint32(y))&base.B2i32(9 <= uint32(e)) == 0 {
		goto aH
	}
	cq = 0
	k8 = m.G0
	j = k8 - 1024
	m.G0 = j
	f8 = e - 1
	if uint32(cj-x) <= uint32(f8) {
		goto aI
	}
	o = e + 1
	cr = -1024
aJ:
	p = j + cr
	*(*int32)(unsafe.Add(a, uint32(p+1052))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1048))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1044))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1040))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1036))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1032))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1028))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1024))) = o
	f9 = cr + 32
	if f9 != 0 {
		cr = f9
		goto aJ
	}
	ga = 3
	gb = e & ga
	if uint32(ga) <= uint32(f8) {
		goto aK
	}
	cu = cq
aL:
	cv = e - cu
	cw = ag + cu
	gf = gb
aM:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	*(*int32)(unsafe.Add(a, uint32(j+ld<<2))) = cv
	cx = 1
	gg = gf - cx
	if gg != 0 {
		cv = cv - cx
		cw = cw + cx
		gf = gg
		goto aM
	}
aN:
	cy = cj - e
	if uint32(cy) < uint32(x) {
		goto aO
	}
	z = x
aP:
	ai = 0
aQ:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ag+ai))))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(z+ai))))
	if le != lf {
		goto aR
	}
	gh = ai + 1
	if e != gh {
		ai = gh
		goto aQ
	}
	O = z
f:
	m.G0 = j + 1024
	cz = O
aS:
	if cz == 0 {
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, _consts[40]))
	li = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	g = cz
	a4 = lk
	cA = gk
	aj = li
v:
	cB = *(*int32)(unsafe.Add(a, _consts[48]))
	q = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	gl = g + a4
	cC = cA + 16 + aj
	if uint32(gl) < uint32(cC) {
		goto aT
	}
	a5 = gl
aU:
	if aj != a5-g {
		goto aV
	}
aW:
	g3 = *(*int32)(unsafe.Add(a, _consts[49]))
	if g3 != 0 {
		goto aX
	}
aY:
	g4 = *(*int32)(unsafe.Add(a, _consts[40]))
	if g4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+12)) = 0
b:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if at != 0 {
		goto a3
	}
a4:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g8
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au == g8 {
		goto e
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if lR&64 != 0 {
		goto e
	}
	lS = *(*int32)(unsafe.Add(a, uint32(au)))
	g9 = lS - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = g9
	if g9 != 0 {
		goto e
	}
	Fn9438(m, au)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	ha = *(*int32)(unsafe.Add(a, _consts[39]))
	hb = 16
	lU = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	hc = *(*int32)(unsafe.Add(a, _consts[23]))
	lV = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	Fn7967(m, ha+hb, lU, hc+hb, lV, 1)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	t = aP
	goto c
M:
	Fn6315(m, 8461732)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	t = -1
	goto c
n:
	hp = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	D = Fn7984(m, bc+16, hp)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = Fn11736(m, d+-40, 12, 0)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(av)+12))
	df = av + ht
	hu = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(df)+24)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lX = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(df)+16)) = lX
	dg = 12
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dg
	dh = *(*int32)(unsafe.Add(a, _consts[39]))
	aw = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bd = aw + dg
	if uint32(hv) <= uint32(bd) {
		goto a5
	}
	dj = av
	dk = 12
a6:
	if aw != 0 {
		goto a7
	}
a8:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = bd
	E = aw + 13
	hz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(hz) <= uint32(E) {
		goto a9
	}
	dn = dm
ba:
	hD = 61
	*(*uint8)(unsafe.Add(a, uint32(E+dn+15))) = uint8(hD)
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = E
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bf = be + E
	hE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(hE) <= uint32(bf) {
		goto bb
	}
	dq = E
	dr = do
bc:
	if be != 0 {
		goto bd
	}
be:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(hI)+12)) = bf
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hJ&64 != 0 {
		goto w
	}
	hK = *(*int32)(unsafe.Add(a, uint32(D)))
	dt = hK - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto w
	}
	Fn9438(m, D)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
w:
	hM = *(*int32)(unsafe.Add(a, _consts[52]))
	if hM <= 0 {
		goto x
	}
	bg = d + -56
	hN = m.G0
	S = hN - 16
	m.G0 = S
	if bg != 0 {
		goto bf
	}
bg:
	m.G0 = S + 16
	lY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lZ = int64(*(*int32)(unsafe.Add(a, _consts[52])))
	hg = lY + lZ
	if hg <= 0 {
		goto x
	}
	F = Fn121(m, 9017835, 21, hg, 0)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bh == 0 {
		goto bh
	}
	du = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = du + 10
	dv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bi) < uint32(dv) {
		ax = bh
		dx = du
		ay = bi
		dy = dv
		goto bi
	}
	bj = bi
bj:
	hR = Fn11736(m, d+-40, bj, 0)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hT = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = dw
	dx = hT
	ay = bj
	dy = hU
bi:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	dz = ax + dx
	hV = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(dz)+24)) = uint16(hV)
	l0 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(dz)+16)) = l0
	bk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	T = bk + ay
	if uint32(dy) <= uint32(T) {
		goto bk
	}
	dB = ax
	dC = ay
bl:
	if bk != 0 {
		goto bm
	}
bn:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = T
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if hZ&64 != 0 {
		az = T
		bn = bl
		goto y
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(F)))
	dE = h0 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		az = T
		bn = bl
		goto y
	}
	Fn9438(m, F)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bm == 0 {
		goto bo
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	az = h2
	bn = bm
y:
	bo = az + 10
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bo) < uint32(h3) {
		dG = az
		dH = bo
		U = bn
		goto bp
	}
	bp = bo
bq:
	h4 = Fn11736(m, d+-40, bp, 0)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h6 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = h6
	dH = bp
	U = dF
bp:
	dI = dG + U
	h7 = int32(*(*uint16)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, uint32(dI)+24)) = uint16(h7)
	l1 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(dI)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dH
	dJ = d + -1
	bq = *(*int32)(unsafe.Add(a, _consts[52]))
	if bq < 0 {
		goto br
	}
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ia)
	dN = dJ
	aB = bq
bs:
	bt = dN - 1
	dO = 10
	dP = base.I32_div_u_s(aB, dO)
	ib = aB - dP*dO | 48
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(ib)
	if 9 < uint32(aB) {
		dN = bt
		aB = dP
		goto bs
	}
	bu = bt
bt:
	bv = dJ - bu
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bw = bv + dQ
	ic = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ic) <= uint32(bw) {
		goto bu
	}
	dS = dQ
	dT = U
bv:
	if bv != 0 {
		goto bw
	}
bx:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = bw
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ii = *(*int32)(unsafe.Add(a, _consts[57]))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	if ij != 0 {
		goto by
	}
	V = aC
bz:
	iu = *(*int32)(unsafe.Add(a, _consts[58]))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	if iv != 0 {
		goto bA
	}
	W = V
bB:
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if iE == 1 {
		goto bC
	}
	X = W
bD:
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if iJ == 1 {
		goto bE
	}
	Y = X
bF:
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if iO == 1 {
		goto bG
	}
	u = Y
bH:
	iU = *(*int32)(unsafe.Add(a, _consts[60]))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	if iV != 0 {
		goto bI
	}
	if u == 0 {
		goto bJ
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = i4
	eL = u
bK:
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(eK+eL)+16)) = uint8(i5)
bJ:
	i6 = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b))) = i6 + 16
	i7 = Fn11843(m, d+-56, 0, 9154992, b)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i7
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i9
	ja = Fn9096(m, 3, d+-32)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, jc)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	je = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	jf = Fn9495(m, eM+16, je)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	eN = 0
	jj = Fn9095(m, jf, ji, eN, eN)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == 0 {
		goto l
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if jl&64 != 0 {
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(Z)))
	eO = jm - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto l
	}
	Fn9438(m, Z)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
l:
	eP = -1
	if jj == eP {
		t = eP
		goto c
	}
	jo = 0
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(jo)
	goto i
a5:
	hw = Fn11736(m, d+-40, bd, 0)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = di
	dk = hy
	goto a6
a7:
	dl = 16
	base.MemoryCopy(m, dj+dk+dl, dh+dl, aw)
	goto a8
a9:
	hA = Fn11736(m, d+-40, E, 0)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dn = hC
	goto ba
bb:
	hF = Fn11736(m, d+-40, bf, 0)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hH = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = hH
	dr = dp
	goto bc
bd:
	ds = 16
	base.MemoryCopy(m, dq+dr+ds, D+ds, be)
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	hO = Fn27713(m, 0, 1000, S+8)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(S)+8))
	he = 1000000000
	hf = base.I64_div_u_s(hd, he)
	*(*int64)(unsafe.Add(a, uint32(bg))) = hf
	hP = base.I32_div_u_s(base.I32_wrap_i64(hd-hf*he), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = base.I64_extend_i32_u(hP)
	goto bg
bh:
	bj = 10
	goto bj
bk:
	hW = Fn11736(m, d+-40, T, 0)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hY = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	dB = dA
	dC = hY
	goto bl
bm:
	dD = 16
	base.MemoryCopy(m, dB+dC+dD, F+dD, bk)
	goto bn
bo:
	bp = 10
	goto bq
br:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(dK)
	br = d + -2
	aA = dK - bq
bL:
	dL = 10
	dM = base.I32_div_u_s(aA, dL)
	h8 = aA - dM*dL | 48
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(h8)
	bs = br - 1
	if 9 < uint32(aA) {
		br = bs
		aA = dM
		goto bL
	}
	h9 = 45
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(h9)
	bu = bs
	goto bt
bu:
	id = Fn11736(m, d+-40, bw, 0)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = ig
	dT = dR
	goto bv
bw:
	base.MemoryCopy(m, dS+dT+16, bu, bv)
	goto bx
by:
	if aC == 0 {
		goto bM
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bx = dU + 7
	ik = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bx) < uint32(ik) {
		aD = bx
		dW = dU
		dX = aC
		goto bN
	}
	by = bx
bO:
	il = Fn11736(m, d+-40, by, 0)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	in = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	aD = by
	dW = in
	dX = dV
bN:
	dY = dW + dX
	io = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(dY)+19)) = io
	ip = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(dY)+16)) = ip
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = aD
	d0 = *(*int32)(unsafe.Add(a, _consts[57]))
	bz = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bA = bz + aD
	iq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(iq) <= uint32(bA) {
		goto bP
	}
	d2 = aD
	d3 = dZ
bQ:
	if bz != 0 {
		goto bR
	}
bS:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = bA
	V = d5
	goto bz
bM:
	by = 7
	goto bO
bP:
	ir = Fn11736(m, d+-40, bA, 0)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	it = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = it
	d3 = d1
	goto bQ
bR:
	d4 = 16
	base.MemoryCopy(m, d2+d3+d4, d0+d4, bz)
	goto bS
bA:
	if V == 0 {
		goto bT
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bB = d6 + 9
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bB) < uint32(d7) {
		aE = bB
		d9 = d6
		aF = V
		ea = d7
		goto bU
	}
	bC = bB
bV:
	iw = Fn11736(m, d+-40, bC, 0)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iy = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = bC
	d9 = iy
	aF = d8
	ea = iz
bU:
	eb = d9 + aF
	iA = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(eb)+24)) = uint8(iA)
	l2 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(eb)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aE
	ec = *(*int32)(unsafe.Add(a, _consts[58]))
	bD = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bE = bD + aE
	if uint32(ea) <= uint32(bE) {
		goto bW
	}
	ee = aE
	ef = aF
bX:
	if bD != 0 {
		goto bY
	}
bZ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = bE
	W = eh
	goto bB
bT:
	bC = 9
	goto bV
bW:
	iB = Fn11736(m, d+-40, bE, 0)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iD = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ee = iD
	ef = ed
	goto bX
bY:
	eg = 16
	base.MemoryCopy(m, ee+ef+eg, ec+eg, bD)
	goto bZ
bC:
	if W == 0 {
		goto b0
	}
	ei = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bF = ei + 8
	iF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bF) < uint32(iF) {
		ek = bF
		el = ei
		em = W
		goto b1
	}
	bG = bF
b2:
	iG = Fn11736(m, d+-40, bG, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iI = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = bG
	el = iI
	em = ej
b1:
	*(*int64)(unsafe.Add(a, uint32(el+em)+16)) = 7310034214939992123
	en = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = ek
	X = en
	goto bD
b0:
	bG = 8
	goto b2
bE:
	if X == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bH = eo + 13
	iK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bH) < uint32(iK) {
		eq = bH
		er = eo
		aG = X
		goto b4
	}
	bI = bH
b5:
	iL = Fn11736(m, d+-40, bI, 0)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = bI
	er = iN
	aG = ep
b4:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eq
	es = er + aG
	l3 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(es)+21)) = l3
	l4 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(es)+16)) = l4
	Y = aG
	goto bF
b3:
	bI = 13
	goto b5
bG:
	if Y == 0 {
		goto b6
	}
	et = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bJ = et + 10
	iP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bJ) < uint32(iP) {
		ev = bJ
		ew = et
		aH = Y
		goto b7
	}
	bK = bJ
b8:
	iQ = Fn11736(m, d+-40, bK, 0)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iS = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	ev = bK
	ew = iS
	aH = eu
b7:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ev
	ex = ew + aH
	iT = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(ex)+24)) = uint16(iT)
	l5 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(ex)+16)) = l5
	u = aH
	goto bH
b6:
	bK = 10
	goto b8
bI:
	if u == 0 {
		goto b9
	}
	ey = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bL = ey + 11
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bL) < uint32(ez) {
		eB = ey
		aI = bL
		aJ = u
		eC = ez
		goto ca
	}
	bM = bL
cb:
	iW = Fn11736(m, d+-40, bM, 0)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iY = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eB = iY
	aI = bM
	aJ = eA
	eC = iZ
ca:
	eD = eB + aJ
	i0 = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(eD)+23)) = i0
	l6 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(eD)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aI
	eE = *(*int32)(unsafe.Add(a, _consts[60]))
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	aK = bN + aI
	if uint32(eC) <= uint32(aK) {
		goto cc
	}
	eG = aI
	eH = aJ
cd:
	if bN != 0 {
		goto ce
	}
cf:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = aK
	eK = aK
	eL = eJ
	goto bK
b9:
	bM = 11
	goto cb
cc:
	i1 = Fn11736(m, d+-40, aK, 0)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i3 = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eG = i3
	eH = eF
	goto cd
ce:
	eI = 16
	base.MemoryCopy(m, eG+eH+eI, eE+eI, bN)
	goto cf
N:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[39]))
	aa = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	jr = Fn11736(m, d+-32, aa, 0)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if aa != 0 {
		goto cg
	}
ch:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = aa
	G = aa + 1
	ju = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ju) <= uint32(G) {
		goto ci
	}
	eU = eT
cj:
	jy = 61
	*(*uint8)(unsafe.Add(a, uint32(G+eU+15))) = uint8(jy)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = G
	eW = *(*int32)(unsafe.Add(a, _consts[23]))
	bO = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	aL = bO + G
	jz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(jz) <= uint32(aL) {
		goto ck
	}
	eY = G
	eZ = eV
cl:
	if bO != 0 {
		goto cm
	}
cn:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = aL
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(e1+aL)+16)) = uint8(jD)
	if l != 0 {
		goto co
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	aN = Fn9951(m, e9+16, jQ, dd)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ac == 0 {
		v = aN
		goto d
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if jS&64 != 0 {
		v = aN
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ac)))
	fa = jT - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fa
	if fa != 0 {
		v = aN
		goto d
	}
	Fn9438(m, ac)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	v = aN
	goto d
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jt = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eS = 16
	base.MemoryCopy(m, eR+jt+eS, eQ+eS, aa)
	goto ch
ci:
	jv = Fn11736(m, d+-32, G, 0)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eU = jx
	goto cj
ck:
	jA = Fn11736(m, d+-32, aL, 0)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jC = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eY = jC
	eZ = eX
	goto cl
cm:
	e0 = 16
	base.MemoryCopy(m, eY+eZ+e0, eW+e0, bO)
	goto cn
co:
	Fn11796(m, l)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bP != 0 {
		goto cp
	}
	jO = *(*int32)(unsafe.Add(a, _consts[71]))
	aM = jO
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	jP = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if jP&64 != 0 {
		goto cq
	}
	e8 = 262
cr:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e8
	v = 0
	goto d
cp:
	jF = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bP+jF)+16)) = uint8(e2)
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h != 0 {
		goto cs
	}
	e7 = e2
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aM = e7
	goto z
cs:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(jG) <= uint32(n) {
		goto cu
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if jH&64 != 0 {
		goto A
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)))
	if jI != 1 {
		goto A
	}
	ab = Fn9490(m, h, 1, n, 24)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = n
	jK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = jK & -513
	bQ = ab
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	e7 = bQ
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aM = h
	goto z
A:
	H = Fn9485(m, n&-8+24)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(n) < uint32(e3) {
		goto cv
	}
	e4 = e3
cw:
	e5 = e4 + 1
	if e5 != 0 {
		goto cx
	}
cy:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if jM&64 != 0 {
		bQ = H
		goto B
	}
	jN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = jN - 1
	bQ = H
	goto B
cv:
	e4 = n
	goto cw
cx:
	e6 = 16
	base.MemoryCopy(m, H+e6, h+e6, e5)
	goto cy
cq:
	e8 = 6
	goto cr
O:
	Fn11796(m, l)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 6
	jW = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l))) = jW
	goto o
P:
	fc = 6
	goto Q
R:
	fd = 6
	goto S
T:
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+16)))
	fg = ff + 8
	fh = kb
	goto U
V:
	kc = Fn11765(m, w)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bS = kd
	goto W
X:
	bX = 0
	goto q
Z:
	bX = 0
	goto q
aa:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ko = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = 16
	base.MemoryCopy(m, fr+ko+fs, ad+fs, aT)
	goto ab
ac:
	Fn27978(m, ad)
	a = m.M
	goto r
ad:
	fv = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = fv + aU
	ku = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b0) < uint32(ku) {
		fx = b0
		fy = bZ
		fz = fv
		goto af
	}
	b1 = b0
	goto ae
ag:
	fA = 16
	base.MemoryCopy(m, fy+fz+fA, ae+fA, aU)
	goto ah
ai:
	Fn27978(m, ae)
	a = m.M
	goto s
aj:
	kA = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	kB = 0
	*(*uint8)(unsafe.Add(a, uint32(b2+kA)+16)) = uint8(kB)
	goto ak
al:
	kC = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	kD = 0
	*(*uint8)(unsafe.Add(a, uint32(b3+kC)+16)) = uint8(kD)
	goto am
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 == 0 {
		goto cz
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	fI = kI
	fJ = b9
	goto as
an:
	fC = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = fC + af
	kE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b6) < uint32(kE) {
		b8 = b6
		fE = b5
		fF = fC
		goto ap
	}
	b7 = b6
	goto ao
aq:
	fG = 16
	base.MemoryCopy(m, fE+fF+fG, b4+fG, af)
	goto ar
cz:
	cb = 1
	goto au
av:
	ce = 27
	goto ax
ay:
	cg = J
	aZ = K
	goto u
az:
	cg = J
	aZ = K
	goto u
aA:
	kU = Fn11736(m, c, aY, 0)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	kW = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fR = fQ
	fS = kW
	goto aB
aC:
	fT = 16
	base.MemoryCopy(m, fR+fS+fT, cf+fT, aX)
	goto aD
aE:
	kY = Fn11736(m, c, a0, 0)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	k0 = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	ch = fV
	fW = k0
	goto aF
aG:
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	k4 = Fn27941(m, x, k3, y)
	a = m.M
	cz = k4
	goto aS
aH:
	if y-e < 0 {
		goto b
	}
	fZ = e - 2
	f0 = cj - e
	f1 = 1
	k5 = int32(*(*int8)(unsafe.Add(a, uint32(a2)+16)))
	f2 = e - f1
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+f2))))
	ck = x
cA:
	ah = Fn27941(m, ck, k5, f0+f1-ck)
	a = m.M
	if ah == 0 {
		goto b
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+f2))))
	if k7 == k6 {
		goto cB
	}
cC:
	f7 = ah + 1
	if uint32(f7) <= uint32(f0) {
		ck = f7
		goto cA
	}
	goto b
cB:
	cl = 0
	if fZ == cl {
		cp = cl
		goto C
	}
	cm = a2 + 17
	cn = ah + 1
	f3 = fZ
cD:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if f4 == f5 {
		goto cE
	}
	cp = f4 - f5
C:
	if cp == 0 {
		g = ah
		a4 = e
		cA = a1
		aj = y
		goto v
	}
	goto cC
cE:
	co = 1
	f6 = f3 - co
	if f6 != 0 {
		cm = cm + co
		cn = cn + co
		f3 = f6
		goto cD
	}
	cp = cl
	goto C
aI:
	O = cq
	goto f
aK:
	L = e
	cs = cq
cF:
	a3 = ag + cs
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	N = 2
	*(*int32)(unsafe.Add(a, uint32(j+k9<<(uint(N)%32)))) = L
	gc = 1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(a3+gc))))
	*(*int32)(unsafe.Add(a, uint32(j+la<<(uint(N)%32)))) = L - gc
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(a3+N))))
	*(*int32)(unsafe.Add(a, uint32(j+lb<<(uint(N)%32)))) = L - N
	gd = 3
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(a3+gd))))
	*(*int32)(unsafe.Add(a, uint32(j+lc<<(uint(N)%32)))) = L - gd
	ge = 4
	ct = cs + ge
	if e&-4 != ct {
		L = L - ge
		cs = ct
		goto cF
	}
	if gb == 0 {
		goto aN
	}
	cu = ct
	goto aL
aO:
	O = 0
	goto f
cG:
	O = gi
	goto f
aR:
	if e == ai {
		goto cH
	}
	gi = 0
	if z == cy {
		O = gi
		goto f
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(z+e))))
	lh = *(*int32)(unsafe.Add(a, uint32(j+lg<<2)))
	gj = z + lh
	if uint32(gj) <= uint32(cy) {
		z = gj
		goto aP
	}
	goto cG
cH:
	O = z
	goto f
m:
	gA = cC - al
	if gA != 0 {
		goto cI
	}
cJ:
	cN = *(*int32)(unsafe.Add(a, _consts[40]))
	ll = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	gB = ll + (a6 - al)
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(cN+gB)+16)) = uint8(lm)
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = gB
	a7 = *(*int32)(unsafe.Add(a, _consts[49]))
	gC = 16
	A = a7 + gC
	B = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	am = a8 + gC
	f = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	switch f {
	case 0:
		c5 = B
		c6 = f
		c7 = a7
		ap = A
		goto D
	case 1:
		goto cK
	default:
	}
	if uint32(B) < uint32(f) {
		goto g
	}
	cO = B + A
	if base.B2i32(1023 < uint32(B))&base.B2i32(9 <= uint32(f)) == 0 {
		goto cL
	}
	cV = 0
	ls = m.G0
	k = ls - 1024
	m.G0 = k
	gM = f - 1
	if uint32(cO-A) <= uint32(gM) {
		goto cM
	}
	r = f + 1
	cW = -1024
cN:
	s = k + cW
	*(*int32)(unsafe.Add(a, uint32(s+1052))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1048))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1044))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1040))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1036))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1032))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1028))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1024))) = r
	gN = cW + 32
	if gN != 0 {
		cW = gN
		goto cN
	}
	gO = 3
	gP = f & gO
	if uint32(gO) <= uint32(gM) {
		goto cO
	}
	cZ = cV
cP:
	c0 = f - cZ
	c1 = am + cZ
	gT = gP
cQ:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*int32)(unsafe.Add(a, uint32(k+lx<<2))) = c0
	c2 = 1
	gU = gT - c2
	if gU != 0 {
		c0 = c0 - c2
		c1 = c1 + c2
		gT = gU
		goto cQ
	}
cR:
	c3 = cO - f
	if uint32(c3) < uint32(A) {
		goto cS
	}
	C = A
cT:
	ao = 0
cU:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(am+ao))))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(C+ao))))
	if ly != lz {
		goto cV
	}
	gV = ao + 1
	if f != gV {
		ao = gV
		goto cU
	}
	R = C
h:
	m.G0 = k + 1024
	c4 = R
cW:
	if c4 == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, _consts[49]))
	lC = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(c)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+12))
	c5 = lC
	c6 = lE
	c7 = gY
	ap = c4
D:
	c8 = c6 + ap
	c9 = c7 + 16 + c5
	if uint32(c9) <= uint32(c8) {
		goto cX
	}
	da = c8
cY:
	ba = da + 1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if lF == 62 {
		aq = ba
		goto E
	}
	if uint32(ba) < uint32(c9) {
		da = ba
		goto cY
	}
	aq = ba
E:
	gZ = c9 - aq
	if gZ != 0 {
		goto cZ
	}
c0:
	db = *(*int32)(unsafe.Add(a, _consts[49]))
	lG = *(*int32)(unsafe.Add(a, uint32(db)+12))
	g0 = lG + (ap - aq)
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = g0
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(g0+db)+16)) = uint8(lH)
	goto b
aV:
	gt = cB + 16
	if uint32(g-gt) < uint32(q) {
		a6 = g
		al = a5
		goto m
	}
	gu = g - q
	cI = 0
	if q == cI {
		cM = cI
		goto F
	}
	cJ = gu
	cK = gt
	gv = q
c1:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if gw == gx {
		goto c2
	}
	cM = gw - gx
F:
	if cM != 0 {
		goto c3
	}
	gz = gu
c4:
	a6 = gz
	al = a5
	goto m
c5:
	if aj-q == ak {
		goto aW
	}
	a6 = g
	al = g + q + ak
	goto m
aT:
	ak = a4
c6:
	cD = 0
	if q == cD {
		cH = cD
		goto G
	}
	cE = g + ak
	cF = cB + 16
	gm = q
c7:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if gn == gp {
		goto c8
	}
	cH = gn - gp
G:
	if cH == 0 {
		goto c5
	}
	gr = ak + 1
	gs = g + gr
	if uint32(gs) < uint32(cC) {
		ak = gr
		goto c6
	}
	a5 = gs
	goto aU
c8:
	cG = 1
	gq = gm - cG
	if gq != 0 {
		cE = cE + cG
		cF = cF + cG
		gm = gq
		goto c7
	}
	cH = cD
	goto G
c2:
	cL = 1
	gy = gv - cL
	if gy != 0 {
		cJ = cJ + cL
		cK = cK + cL
		gv = gy
		goto c1
	}
	cM = cI
	goto F
c3:
	gz = g
	goto c4
cI:
	base.MemoryCopy(m, a6, al, gA)
	goto cJ
g:
	g1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if g1 != 0 {
		goto c9
	}
da:
	g2 = *(*int32)(unsafe.Add(a, _consts[40]))
	if g2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g2)+12)) = 0
	goto b
cK:
	ln = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	lo = Fn27941(m, A, ln, B)
	a = m.M
	c4 = lo
	goto cW
cL:
	if B-f < 0 {
		goto g
	}
	gD = f - 2
	gE = cO - f
	gF = 1
	lp = int32(*(*int8)(unsafe.Add(a, uint32(a8)+16)))
	gG = f - gF
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(am+gG))))
	cP = A
db:
	an = Fn27941(m, cP, lp, gE+gF-cP)
	a = m.M
	if an == 0 {
		goto g
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(an+gG))))
	if lr == lq {
		goto dc
	}
dd:
	gL = an + 1
	if uint32(gL) <= uint32(gE) {
		cP = gL
		goto db
	}
	goto g
dc:
	cQ = 0
	if gD == cQ {
		cU = cQ
		goto H
	}
	cR = a8 + 17
	cS = an + 1
	gH = gD
de:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if gI == gJ {
		goto df
	}
	cU = gI - gJ
H:
	if cU == 0 {
		c5 = B
		c6 = f
		c7 = a7
		ap = an
		goto D
	}
	goto dd
df:
	cT = 1
	gK = gH - cT
	if gK != 0 {
		cR = cR + cT
		cS = cS + cT
		gH = gK
		goto de
	}
	cU = cQ
	goto H
cM:
	R = cV
	goto h
cO:
	P = f
	cX = cV
dg:
	a9 = am + cX
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	Q = 2
	*(*int32)(unsafe.Add(a, uint32(k+lt<<(uint(Q)%32)))) = P
	gQ = 1
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(a9+gQ))))
	*(*int32)(unsafe.Add(a, uint32(k+lu<<(uint(Q)%32)))) = P - gQ
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(a9+Q))))
	*(*int32)(unsafe.Add(a, uint32(k+lv<<(uint(Q)%32)))) = P - Q
	gR = 3
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(a9+gR))))
	*(*int32)(unsafe.Add(a, uint32(k+lw<<(uint(Q)%32)))) = P - gR
	gS = 4
	cY = cX + gS
	if f&-4 != cY {
		P = P - gS
		cX = cY
		goto dg
	}
	if gP == 0 {
		goto cR
	}
	cZ = cY
	goto cP
cS:
	R = 0
	goto h
dh:
	R = gW
	goto h
cV:
	if f == ao {
		goto di
	}
	gW = 0
	if C == c3 {
		R = gW
		goto h
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(C+f))))
	lB = *(*int32)(unsafe.Add(a, uint32(k+lA<<2)))
	gX = C + lB
	if uint32(gX) <= uint32(c3) {
		C = gX
		goto cT
	}
	goto dh
di:
	R = C
	goto h
cX:
	aq = c8
	goto E
cZ:
	base.MemoryCopy(m, ap, aq, gZ)
	goto c0
c9:
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = 0
	goto da
aX:
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = 0
	goto aY
aZ:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if lI&64 != 0 {
		goto I
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	g5 = lJ - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g5
	if g5 != 0 {
		goto I
	}
	Fn9438(m, ar)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a0
a1:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if lL&64 != 0 {
		goto J
	}
	lM = *(*int32)(unsafe.Add(a, uint32(as)))
	g6 = lM - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = g6
	if g6 != 0 {
		goto J
	}
	Fn9438(m, as)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a2
a3:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if lO&64 != 0 {
		goto K
	}
	lP = *(*int32)(unsafe.Add(a, uint32(at)))
	g7 = lP - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = g7
	if g7 != 0 {
		goto K
	}
	Fn9438(m, at)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto a4
}
func Fn7545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, v, f, w, g, x, h, y, c, b, d, z, o, i, j, p int32
	var A, q, B, r, k, s, l, t, u, C, D, e int32
	n = 0
	v = m.G0
	f = v - 16
	m.G0 = f
	if l0 != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, _consts[72]))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	if h == 0 {
		e = n
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y == 0 {
		e = n
		goto a
	}
	c = h
b:
	b = Fn27955(m, c)
	a = m.M
	d = -396
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	if z == b {
		goto j
	}
k:
	t = d + 12
	if t != 0 {
		d = t
		goto i
	}
	u = 0
	if l1 != 0 {
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	Fn8924(m, 0, 2, 9164211, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto l
	}
	e = u
a:
	m.G0 = f + 16
	return e
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w != 0 {
		c = l0
		goto b
	}
	goto f
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x != 0 {
		c = g
		goto b
	}
	goto h
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	e = D
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	if c == o {
		goto n
	}
	if b == 0 {
		goto c
	}
	i = c
	j = o
	p = b
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))))
	if q == r {
		goto p
	}
	l = q - r
d:
	if l == 0 {
		goto m
	}
	goto k
n:
	l = 0
	goto d
c:
	l = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto d
p:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto o
	}
	goto c
l:
	return 0
}
func Fn7548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var H, d9, k, O, D, ea, bP, eb, bQ, a1, ec, a2, ay, a3, a4, U int32
	var ed, a5, az, V, ee, ef, a6, bR, bS, r, bT, w, bU, a7, bV, a8 int32
	var n, P, s, a9, e, h, c, o, z, W, aA, ah, bW, ba, bX, aB int32
	var bY, bZ, b0, b1, bb, bc, b2, ai, b3, b4, b5, eg, aj, b6, b7, b8 int32
	var bd, b9, ca, be, bf, cb, cc, ak, al, cd, ce, aC, cf, cg, ch, X int32
	var ci, cj, aD, bg, ck, Q, am, aE, cl, cm, cn, aF, co, cp, cq, cr int32
	var aG, cs, eh, bh, ct, cu, ei, Y, Z, bi, b, ej, ek, aa, el, cv int32
	var em, ab, en, aH, cw, cx, cy, cz, eo, ep, cA, eq, cB, u, l, er int32
	var aI, cC, cD, es, cE, R, et, eu, an, ev, ew, ex, f, i, d, p int32
	var A, ac, aJ, ao, cF, bj, cG, aK, cH, cI, cJ, cK, bk, bl, cL, ap int32
	var cM, cN, cO, ey, aq, cP, cQ, cR, bm, cS, cT, bn, bo, cU, cV, ar int32
	var as, cW, cX, aL, cY, cZ, c0, ad, c1, c2, aM, bp, c3, S, at, aN int32
	var c4, c5, c6, aO, c7, c8, c9, da, aP, db, ez, bq, dc, dd, eA, ae int32
	var af, br, g, eB, bs, eC, aQ, bt, eD, eE, eF, de, eG, eH, v, au int32
	var df, dg, bu, aR, aS, bv, bw, dh, di, x, eI, dj, eJ, dk, dl, bx int32
	var aT, by, bz, dm, I, dn, C, do, dp, dq, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, J, dr, ds, dt, bA, E, F, du, eS, bB, dv, eT, bC, dw int32
	var eU, bD, dx, eV, bE, dy, eW, bF, dz, eX, dA, dB, eY, dC, eZ, e0 int32
	var e1, dD, dE, ag, dF, e2, e3, e4, e5, dG, dH, e6, e7, e8, K, aU int32
	var e9, fa, av, fb, dI, fc, aw, fd, aV, dJ, dK, dL, dM, fe, ff, bG int32
	var aW, bH, fg, dN, fh, dO, fi, fj, dP, dQ, fk, fl, dR, fm, fn, dS int32
	var fo, fp, aX, ax, aY, bI, fq, dT, bJ, dU, fr, j, bK, dV, dW, dX int32
	var fs, ft, q, bL, dY, dZ, d0, G, d1, d2, d3, d4, B, aZ, d5, d6 int32
	var t, y, fu, L, T, N, d7, bM, a0, d8, fv, bN, bO, fw int32
	H = 0
	d9 = m.G0
	k = d9 - 32
	m.G0 = k
	O = l3 & 48
	D = Fn7545(m, l4, l6)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto g
	}
	if l2 == 0 {
		goto p
	}
	if l6 != 0 {
		goto z
	}
	if uint32(D) < 9 {
		goto z
	}
	bP = 0
	Fn8924(m, bP, 8, 8521395, bP)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto g
	}
p:
	if O != 0 {
		goto aB
	}
	bQ = 23074672
aC:
	a2 = base.B2i32(uint32(D) < 2)
	ay = 1
	a3 = bQ
	a4 = H
	U = 0
A:
	if l5 == 0 {
		goto aD
	}
	a5 = H
aE:
	if 64 <= uint32(l1) {
		goto aF
	}
	az = 128
aG:
	V = Fn9497(m, az&-8+24)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto g
	}
	if V == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = az
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(V))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a6
	if l1 == a6 {
		goto aI
	}
	if D != 0 {
		goto aJ
	}
	bR = 3
aK:
	bS = l3 & 136
	if bS != 0 {
		goto aL
	}
	r = 0
aM:
	if D != 0 {
		goto aN
	}
	bT = 8388673
aO:
	if bS != 0 {
		goto aP
	}
	w = 0
aQ:
	bU = 4
	a7 = int32(uint32(O) >> (uint(bU) % 32))
	bV = l3 & 128
	a8 = 0
	n = a8
	P = az
	s = V
	a9 = H
aR:
	e = k + 24
	h = k + 20
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == l1 {
		goto aS
	}
	o = l1 - c
	switch D {
	case 0:
		goto aT
	default:
	case 9:
		goto aU
	case 10:
		goto aV
	case 11:
		goto aW
	case 12:
		goto aX
	case 13:
		goto aY
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	Y = ei
	Z = c + 1
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	b = Y
a:
	if uint32(n) <= uint32(P-40) {
		u = P
		l = s
		goto B
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ej&64 != 0 {
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if ek != 1 {
		goto C
	}
	aa = Fn9502(m, s, P, 1, 152)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto g
	}
	if aa == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	cv = P + 128
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cv
	em = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = em & -513
	u = cv
	l = aa
B:
	er = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if er == -1 {
		goto aZ
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if b != 38 {
		goto a0
	}
	if l5 != 0 {
		goto d
	}
	v = l0 + aI
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if au == 35 {
		goto a1
	}
	if 10 <= uint32((au-48)&255) {
		goto a2
	}
a3:
	bx = v
E:
	aT = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32((by-48)&255) < 10 {
		bx = aT
		goto E
	}
	if uint32((by&-33-65)&255) < 26 {
		bx = aT
		goto E
	}
	bz = aT
	dm = by
a4:
	if dm&255 != 59 {
		goto d
	}
	if bz == v {
		goto d
	}
	I = bz - v
	dn = 5381
	if 8 <= uint32(I) {
		goto a5
	}
	E = v
	F = dn
	du = I
a6:
	switch du - 1 {
	case 0:
		dA = E
		dB = F
		goto F
	case 1:
		bF = E
		dz = F
		goto G
	case 2:
		bE = E
		dy = F
		goto H
	case 3:
		bD = E
		dx = F
		goto I
	case 4:
		bC = E
		dw = F
		goto J
	case 5:
		bB = E
		dv = F
		goto K
	case 6:
		goto a7
	default:
		dC = F
	}
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	e1 = base.I32_rem_u_s(dC|-2147483648, e0)
	dD = *(*int32)(unsafe.Add(a, uint32(eZ+e1<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dE != 0 {
		goto a9
	}
ba:
	dH = -1
bb:
	if dH != -1 {
		K = I
		goto L
	}
	if au != 97 {
		goto d
	}
	if O != 32 {
		goto d
	}
	if I != 4 {
		goto d
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if e6 != 112 {
		goto d
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if e7 != 111 {
		goto d
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if e8 != 115 {
		goto d
	}
	K = I
L:
	if uint32(K+2) <= uint32(u-n) {
		bG = u
		aW = l
		goto M
	}
	aU = K + 128
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if e9&64 != 0 {
		goto N
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if fa != 1 {
		goto N
	}
	av = Fn9490(m, l, u, 1, aU&-8+24)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 0
	dI = u + aU
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dI
	fc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fc & -513
	bG = dI
	aW = av
M:
	bH = aW + 16
	fg = 38
	*(*uint8)(unsafe.Add(a, uint32(bH+n))) = uint8(fg)
	dN = n + 1
	if K != 0 {
		goto bc
	}
bd:
	dO = K + dN
	fi = 59
	*(*uint8)(unsafe.Add(a, uint32(bH+dO))) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = K + fj + dP
	L = dO + dP
	T = bG
	N = aW
i:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(d7) < uint32(l1) {
		n = L
		P = T
		s = N
		a9 = d7
		goto aR
	}
	bM = L
	a0 = N
	d8 = k
be:
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bM
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(bM+a0)+16)) = uint8(fv)
	bN = a0
	bO = d8
O:
	m.G0 = bO + 32
	return bN
g:
	return 0
bf:
	if O == 48 {
		goto bg
	}
	a1 = 23013360
bh:
	if uint32(D) < 2 {
		goto bi
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[76])))
	a2 = H
	ay = H
	a3 = H
	a4 = a1
	U = ec
	goto A
z:
	if O == 16 {
		goto p
	}
	if uint32(D) < 9 {
		goto bf
	}
	goto p
aB:
	bQ = 23010192
	goto aC
bg:
	a1 = 23013232
	goto bh
bi:
	a2 = 1
	ay = H
	a3 = H
	a4 = a1
	U = 0
	goto A
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>2))+uint32(_consts[77])))
	a5 = ed
	goto aE
bj:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(k))) = 8549548
	Fn11865(m, 1, 9228153, k)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if l1 < 0 {
		goto bj
	}
	az = l1 << 1
	goto aG
aH:
	ef = *(*int32)(unsafe.Add(a, _consts[71]))
	bN = ef
	bO = k
	goto O
aI:
	bM = 0
	a0 = V
	d8 = k
	goto be
aJ:
	bR = 8
	goto aK
aL:
	r = bR
	goto aM
aN:
	bT = 9155556
	goto aO
aP:
	w = bT
	goto aQ
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l1 + 1
	b = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	b = 0
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	b = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	b = 0
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	b = 0
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = 0
	goto a
T:
	if aC == 255 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bi = cg
	goto r
V:
	if al != 255 {
		Y = al
		Z = cg
		goto j
	}
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	b = 0
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = am
	goto a
aY:
	Q = l0 + c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32((am+95)&255) <= 93 {
		goto bk
	}
	switch am - 142 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto X
	case 18:
		goto bn
	default:
	}
	if am != 255 {
		goto X
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
aX:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if 31 <= uint32((X+127)&255) {
		goto bo
	}
bp:
	ci = 1
	cj = c + ci
	if uint32(o) <= uint32(ci) {
		goto bq
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cj))))
	if aD == 127 {
		goto Y
	}
	if 188 < uint32((aD+-64)&255) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = X<<8 | aD
	goto a
aV:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((al+95)&255) <= 93 {
		goto br
	}
	cg = c + 1
	ch = al - 142
	if 18 < uint32(ch) {
		goto V
	}
	if int32(1)<<(uint(ch)%32)&262147 == 0 {
		goto V
	}
	goto U
aW:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((bf+127)&255) <= 125 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = bf
	goto a
aU:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((bd+127)&255) <= 125 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = bd
	goto a
aT:
	z = l0 + c
	W = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aA = W & 255
	if 0 <= W {
		goto bu
	}
	if uint32(W) <= 4294967233 {
		goto bv
	}
	if uint32(W) <= 4294967263 {
		goto bw
	}
	if uint32(W) <= 4294967279 {
		goto bx
	}
	if uint32(W) <= 4294967284 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = aA
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
bw:
	if uint32(o) <= 1 {
		goto bz
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if -64 <= ah {
		goto bA
	}
	bX = aA << 6 & 1984
	if uint32(bX) <= 127 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = bX | ah&63
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
bA:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	if 0 <= ah {
		ba = 1
		goto Z
	}
	if uint32(ah) < 4294967234 {
		ba = 2
		goto Z
	}
	if uint32(ah) < 4294967285 {
		goto bC
	}
	bW = 2
bD:
	ba = bW
Z:
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + c
	b = 0
	goto a
bC:
	bW = 1
	goto bD
bB:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = 0
	goto a
bx:
	if 3 <= uint32(o) {
		goto bE
	}
	if o != 2 {
		goto l
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if 0 <= b0 {
		goto l
	}
	if 50 < uint32((b0+62)&255) {
		goto q
	}
l:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
bF:
	b1 = aA << 12 & 61440
	bb = b1 | aB&63<<6
	if uint32(bb) <= 2047 {
		goto bG
	}
	bc = c + 3
	b2 = bb | bY&63
	if uint32(bb) < 55296 {
		Y = b2
		Z = bc
		goto j
	}
	if 57343 < uint32(b1) {
		Y = b2
		Z = bc
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bi = bc
	goto r
bH:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 3
	b = 0
	goto a
bE:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if aB <= -65 {
		goto bI
	}
bJ:
	if 0 <= aB {
		goto l
	}
	if uint32((aB+62)&255) < 51 {
		goto l
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if 0 <= bZ {
		goto q
	}
	if 50 < uint32((bZ+62)&255) {
		goto bH
	}
	goto q
bI:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if bY < -64 {
		goto bF
	}
	goto bJ
bG:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 3
	b = 0
	goto a
by:
	if 4 <= uint32(o) {
		goto bK
	}
	if uint32(o) < 2 {
		goto aa
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	aj = eg
s:
	if 0 <= base.I32_extend8_s(aj) {
		goto aa
	}
	if 50 < uint32((aj+62)&255) {
		goto bL
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
bM:
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 4
	b8 = 63
	b = b4&b8 | b3&b8<<6 | b5
	goto a
bL:
	if o == 2 {
		goto ab
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if 0 <= b6 {
		goto ab
	}
	if 50 < uint32((b6+62)&255) {
		goto bN
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = 0
	goto a
bK:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(z+1))))
	if -65 < ai {
		aj = ai
		goto s
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if -65 < b3 {
		aj = ai
		goto s
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	if -64 <= b4 {
		aj = ai
		goto s
	}
	b5 = aA<<18&1835008 | ai&63<<12
	if 4293918719 < uint32(b5-1114112) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 4
	b = 0
	goto a
bN:
	if uint32(o) < 4 {
		goto ac
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	if 0 <= b7 {
		goto ac
	}
	if 50 < uint32((b7+62)&255) {
		goto bO
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 3
	b = 0
	goto a
bO:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 4
	b = 0
	goto a
bt:
	b9 = 1
	ca = c + b9
	if uint32(o) <= uint32(b9) {
		goto bP
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ca))))
	if 63 <= uint32((be+-64)&255) {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = bd<<8 | be
	goto a
bP:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto P
bS:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto P
bQ:
	if 93 < uint32((be+95)&255) {
		goto bS
	}
	goto bR
bs:
	cb = 1
	cc = c + cb
	if uint32(o) <= uint32(cb) {
		goto bT
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cc))))
	if 63 <= uint32((ak+-64)&255) {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = bf<<8 | ak
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto Q
bW:
	if ak == 128 {
		goto ad
	}
	if ak == 255 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto Q
bU:
	if 93 < uint32((ak+95)&255) {
		goto bW
	}
	goto bV
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = 0
	goto a
br:
	cd = 1
	ce = c + cd
	if uint32(o) <= uint32(cd) {
		goto bX
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ce))))
	if uint32((aC+95)&255) <= 93 {
		goto bY
	}
	cf = aC - 142
	if 18 < uint32(cf) {
		goto T
	}
	if int32(1)<<(uint(cf)%32)&262147 == 0 {
		goto T
	}
	goto S
bX:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto R
bY:
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = al<<8 | aC
	goto a
bZ:
	bg = c + 1
	ck = base.I32_extend8_s(X)
	if 0 <= ck {
		Y = X
		Z = bg
		goto j
	}
	if uint32((ck+95)&255) < 63 {
		Y = X
		Z = bg
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	bi = bg
	goto r
bo:
	if 28 < uint32((X+32)&255) {
		goto bZ
	}
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto W
Y:
	if !(uint32(aD) <= 252) {
		*(*int32)(unsafe.Add(a, uint32(h))) = -1
		*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	goto W
bk:
	if uint32(o) <= 1 {
		goto b0
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if 94 <= uint32((aE+95)&255) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = am<<8 | aE
	goto a
b0:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
b1:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	cl = 2
	if aE != 255 {
		goto b2
	}
	cm = cl
b3:
	if aE == 160 {
		goto b4
	}
	cn = cm
b5:
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + c
	b = 0
	goto a
b2:
	cm = 1
	goto b3
b4:
	cn = cl
	goto b5
bm:
	if 3 <= uint32(o) {
		goto b6
	}
	if o != 2 {
		goto b7
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	bh = eh
ae:
	ct = bh & 255
	if ct == 160 {
		goto af
	}
	if ct == 255 {
		goto af
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
bl:
	if uint32(o) <= 1 {
		goto b8
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if 63 <= uint32((aF+95)&255) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = aF | 36352
	goto a
b8:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
	b = 0
	goto a
b9:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	co = 2
	if aF != 255 {
		goto ca
	}
	cp = co
cb:
	if aF == 160 {
		goto cc
	}
	cq = cp
cd:
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + c
	b = 0
	goto a
ca:
	cp = 1
	goto cb
cc:
	cq = co
	goto cd
af:
	if 3 <= uint32(o) {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 2
	b = 0
	goto a
b6:
	cr = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cr))))
	if uint32((aG+cr)&255) < 162 {
		bh = aG
		goto ae
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if uint32((cs+1)&255) < 162 {
		bh = aG
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 3
	b = aG<<8 | cs | 9371648
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 3
	b = 0
	goto a
ce:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if cu == 160 {
		goto ag
	}
	if cu == 255 {
		goto ag
	}
	goto cf
e:
	if 2 <= uint32(t) {
		goto cg
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(n+l)+16)) = uint8(fu)
	L = n + 1
	T = u
	N = l
	goto i
c:
	t = cC
	y = cD
	goto e
t:
	if bV == 0 {
		goto c
	}
	if a2 != 0 {
		goto ch
	}
	if U != 0 {
		goto ci
	}
	if 125 < uint32(j) {
		goto c
	}
	G = 1
	switch base.I32_rotl(O, int32(28)) {
	case 0:
		goto cj
	case 1, 2:
		goto ck
	case 3:
		goto cl
	default:
		B = G
	}
f:
	aZ = B
ah:
	if aZ != 0 {
		goto cm
	}
	d5 = r
cn:
	if aZ != 0 {
		goto co
	}
	d6 = w
cp:
	t = d5
	y = d6
	goto e
m:
	if ax == 0 {
		j = aX
		goto t
	}
	bI = l + 16
	fq = 38
	*(*uint8)(unsafe.Add(a, uint32(bI+n))) = uint8(fq)
	dT = n + 1
	bJ = aY & 65535
	if bJ != 0 {
		goto cq
	}
cr:
	dU = dT + bJ
	fr = 59
	*(*uint8)(unsafe.Add(a, uint32(bI+dU))) = uint8(fr)
	L = dU + 1
	T = u
	N = l
	goto i
d:
	dS = n + l
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(dS)+20)) = uint8(fo)
	fp = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(dS)+16)) = fp
	L = n + 5
	T = u
	N = l
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aI
	dR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(dR)))
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+8)))
	aX = R
	ax = fm
	aY = fn
	goto m
n:
	fl = *(*int32)(unsafe.Add(a, _consts[71]))
	bN = fl
	bO = k
	goto O
ai:
	Fn9438(m, dQ)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto g
	}
	goto n
D:
	cA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cA&64 != 0 {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	cB = eq - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto n
	}
	if cA&128 == 0 {
		dQ = s
		goto ai
	}
	Fn27978(m, s)
	a = m.M
	goto n
C:
	ab = Fn9499(m, P, 1, 152)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto g
	}
	if ab == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = 94489280513
	aH = P + 128
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(aH) < uint32(cw) {
		goto cs
	}
	cx = cw
ct:
	cy = cx + 1
	if cy != 0 {
		goto cu
	}
cv:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if eo&64 == 0 {
		goto cw
	}
cx:
	u = aH
	l = ab
	goto B
cs:
	cx = aH
	goto ct
cu:
	cz = 16
	base.MemoryCopy(m, ab+cz, s+cz, cy)
	goto cv
cw:
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ep - 1
	goto cx
aZ:
	if l3&bU != 0 {
		L = n
		T = u
		N = l
		goto i
	}
	if l3&8 == 0 {
		dQ = l
		goto ai
	}
	if r != 0 {
		goto cy
	}
cz:
	L = n + r
	T = u
	N = l
	goto i
cy:
	base.MemoryCopy(m, n+l+16, w, r)
	goto cz
a0:
	cC = aI - a9
	cD = l0 + a9
	if base.B2i32(l3&1 == a8)&base.B2i32(b == 39) != 0 {
		goto c
	}
	if base.B2i32(l3&2 == a8)&base.B2i32(b == 34) != 0 {
		goto c
	}
	if ay == 0 {
		goto cA
	}
	if 63 < uint32(b) {
		j = b
		goto t
	}
	de = a3 + b*12
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(de)+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(de)+4))
	aX = b
	ax = eH
	aY = eG
	goto m
cA:
	if U != 0 {
		goto cB
	}
	if 122879 < uint32(b) {
		j = b
		goto t
	}
	R = b
cC:
	et = *(*int32)(unsafe.Add(a, uint32(a4+int32(uint32(R)>>10)&16380)))
	eu = *(*int32)(unsafe.Add(a, uint32(et+int32(uint32(R)>>4)&252)))
	an = eu + R&63*12
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ev == 0 {
		goto cD
	}
	if uint32(l1) <= uint32(aI) {
		goto u
	}
	f = k + 24
	i = k + 28
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == l1 {
		goto cE
	}
	p = l1 - d
	switch D {
	case 0:
		goto cF
	default:
	case 9:
		goto cG
	case 10:
		goto cH
	case 11:
		goto cI
	case 12:
		goto cJ
	case 13:
		goto cK
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	ae = eA
	af = d + 1
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	g = ae
b:
	eB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if eB == -1 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aQ = bs
cL:
	bt = aQ + 12
	if uint32(bs+eC*12) < uint32(bt) {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	if eD != g {
		aQ = bt
		goto cL
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+20))))
	eF = *(*int32)(unsafe.Add(a, uint32(bt)))
	aX = R
	ax = eF
	aY = eE
	goto m
cB:
	es = *(*int32)(unsafe.Add(a, uint32(U+int32(uint32(b)>>4)&12)))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(es+b&63<<1))))
	if cE != 65535 {
		R = cE
		goto cC
	}
	goto c
cD:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(an)+8)))
	ex = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aX = R
	ax = ex
	aY = ew
	goto m
cE:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = l1 + 1
	g = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	g = 0
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	g = 0
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	g = 0
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	g = 0
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = 0
	goto b
an:
	if aL == 255 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto al
ao:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	br = cZ
	goto w
ap:
	if as != 255 {
		ae = as
		af = cZ
		goto k
	}
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	g = 0
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = at
	goto b
cK:
	S = l0 + d
	at = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32((at+95)&255) <= 93 {
		goto cM
	}
	switch at - 142 {
	case 0:
		goto cN
	case 1:
		goto cO
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto ar
	case 18:
		goto cP
	default:
	}
	if at != 255 {
		goto ar
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
cJ:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if 31 <= uint32((ad+127)&255) {
		goto cQ
	}
cR:
	c1 = 1
	c2 = d + c1
	if uint32(p) <= uint32(c1) {
		goto cS
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c2))))
	if aM == 127 {
		goto as
	}
	if 188 < uint32((aM+-64)&255) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = ad<<8 | aM
	goto b
cH:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((as+95)&255) <= 93 {
		goto cT
	}
	cZ = d + 1
	c0 = as - 142
	if 18 < uint32(c0) {
		goto ap
	}
	if int32(1)<<(uint(c0)%32)&262147 == 0 {
		goto ap
	}
	goto ao
cI:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bo+127)&255) <= 125 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = bo
	goto b
cG:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((bm+127)&255) <= 125 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = bm
	goto b
cF:
	A = l0 + d
	ac = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	aJ = ac & 255
	if 0 <= ac {
		goto cW
	}
	if uint32(ac) <= 4294967233 {
		goto cX
	}
	if uint32(ac) <= 4294967263 {
		goto cY
	}
	if uint32(ac) <= 4294967279 {
		goto cZ
	}
	if uint32(ac) <= 4294967284 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
cW:
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = aJ
	goto b
cX:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
cY:
	if uint32(p) <= 1 {
		goto c1
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	if -64 <= ao {
		goto c2
	}
	cG = aJ << 6 & 1984
	if uint32(cG) <= 127 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = cG | ao&63
	goto b
c1:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
c2:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	if 0 <= ao {
		bj = 1
		goto at
	}
	if uint32(ao) < 4294967234 {
		bj = 2
		goto at
	}
	if uint32(ao) < 4294967285 {
		goto c4
	}
	cF = 2
c5:
	bj = cF
at:
	*(*int32)(unsafe.Add(a, uint32(f))) = bj + d
	g = 0
	goto b
c4:
	cF = 1
	goto c5
c3:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = 0
	goto b
cZ:
	if 3 <= uint32(p) {
		goto c6
	}
	if p != 2 {
		goto o
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	if 0 <= cJ {
		goto o
	}
	if 50 < uint32((cJ+62)&255) {
		goto v
	}
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
c7:
	cK = aJ << 12 & 61440
	bk = cK | aK&63<<6
	if uint32(bk) <= 2047 {
		goto c8
	}
	bl = d + 3
	cL = bk | cH&63
	if uint32(bk) < 55296 {
		ae = cL
		af = bl
		goto k
	}
	if 57343 < uint32(cK) {
		ae = cL
		af = bl
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	br = bl
	goto w
c9:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 3
	g = 0
	goto b
c6:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	if aK <= -65 {
		goto da
	}
db:
	if 0 <= aK {
		goto o
	}
	if uint32((aK+62)&255) < 51 {
		goto o
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(A+2))))
	if 0 <= cI {
		goto v
	}
	if 50 < uint32((cI+62)&255) {
		goto c9
	}
	goto v
da:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(A+2))))
	if cH < -64 {
		goto c7
	}
	goto db
c8:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 3
	g = 0
	goto b
c0:
	if 4 <= uint32(p) {
		goto dc
	}
	if uint32(p) < 2 {
		goto au
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	aq = ey
x:
	if 0 <= base.I32_extend8_s(aq) {
		goto au
	}
	if 50 < uint32((aq+62)&255) {
		goto dd
	}
au:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
de:
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 4
	cR = 63
	g = cN&cR | cM&cR<<6 | cO
	goto b
dd:
	if p == 2 {
		goto av
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(A+2))))
	if 0 <= cP {
		goto av
	}
	if 50 < uint32((cP+62)&255) {
		goto df
	}
av:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = 0
	goto b
dc:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(A+1))))
	if -65 < ap {
		aq = ap
		goto x
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(A+2))))
	if -65 < cM {
		aq = ap
		goto x
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(A+3))))
	if -64 <= cN {
		aq = ap
		goto x
	}
	cO = aJ<<18&1835008 | ap&63<<12
	if 4293918719 < uint32(cO-1114112) {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 4
	g = 0
	goto b
df:
	if uint32(p) < 4 {
		goto aw
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(A+3))))
	if 0 <= cQ {
		goto aw
	}
	if 50 < uint32((cQ+62)&255) {
		goto dg
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 3
	g = 0
	goto b
dg:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 4
	g = 0
	goto b
cV:
	cS = 1
	cT = d + cS
	if uint32(p) <= uint32(cS) {
		goto dh
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cT))))
	if 63 <= uint32((bn+-64)&255) {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = bm<<8 | bn
	goto b
dh:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto aj
dk:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto aj
di:
	if 93 < uint32((bn+95)&255) {
		goto dk
	}
	goto dj
cU:
	cU = 1
	cV = d + cU
	if uint32(p) <= uint32(cU) {
		goto dl
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cV))))
	if 63 <= uint32((ar+-64)&255) {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = bo<<8 | ar
	goto b
dl:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto ak
do:
	if ar == 128 {
		goto ax
	}
	if ar == 255 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto ak
dm:
	if 93 < uint32((ar+95)&255) {
		goto do
	}
	goto dn
ax:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = 0
	goto b
cT:
	cW = 1
	cX = d + cW
	if uint32(p) <= uint32(cW) {
		goto dp
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cX))))
	if uint32((aL+95)&255) <= 93 {
		goto dq
	}
	cY = aL - 142
	if 18 < uint32(cY) {
		goto an
	}
	if int32(1)<<(uint(cY)%32)&262147 == 0 {
		goto an
	}
	goto am
dp:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto al
dq:
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = as<<8 | aL
	goto b
dr:
	bp = d + 1
	c3 = base.I32_extend8_s(ad)
	if 0 <= c3 {
		ae = ad
		af = bp
		goto k
	}
	if uint32((c3+95)&255) < 63 {
		ae = ad
		af = bp
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	br = bp
	goto w
cQ:
	if 28 < uint32((ad+32)&255) {
		goto dr
	}
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto aq
as:
	if !(uint32(aM) <= 252) {
		*(*int32)(unsafe.Add(a, uint32(i))) = -1
		*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	goto aq
cM:
	if uint32(p) <= 1 {
		goto ds
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if 94 <= uint32((aN+95)&255) {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = at<<8 | aN
	goto b
ds:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
dt:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	c4 = 2
	if aN != 255 {
		goto du
	}
	c5 = c4
dv:
	if aN == 160 {
		goto dw
	}
	c6 = c5
dx:
	*(*int32)(unsafe.Add(a, uint32(f))) = c6 + d
	g = 0
	goto b
du:
	c5 = 1
	goto dv
dw:
	c6 = c4
	goto dx
cO:
	if 3 <= uint32(p) {
		goto dy
	}
	if p != 2 {
		goto dz
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	bq = ez
ay:
	dc = bq & 255
	if dc == 160 {
		goto az
	}
	if dc == 255 {
		goto az
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
cN:
	if uint32(p) <= 1 {
		goto dA
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	if 63 <= uint32((aO+95)&255) {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = aO | 36352
	goto b
dA:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 1
	g = 0
	goto b
dB:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	c7 = 2
	if aO != 255 {
		goto dC
	}
	c8 = c7
dD:
	if aO == 160 {
		goto dE
	}
	c9 = c8
dF:
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 + d
	g = 0
	goto b
dC:
	c8 = 1
	goto dD
dE:
	c9 = c7
	goto dF
az:
	if 3 <= uint32(p) {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 2
	g = 0
	goto b
dy:
	da = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(S+da))))
	if uint32((aP+da)&255) < 162 {
		bq = aP
		goto ay
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if uint32((db+1)&255) < 162 {
		bq = aP
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 3
	g = aP<<8 | db | 9371648
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d + 3
	g = 0
	goto b
dG:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(S+2))))
	if dd == 160 {
		goto aA
	}
	if dd == 255 {
		goto aA
	}
	goto dH
a1:
	df = v + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	bu = base.B2i32(dg|32 == 120)
	if bu == 0 {
		bv = dg
		bw = df
		goto y
	}
	aR = v + 2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bu == 0 {
		bv = aS
		bw = aR
		goto y
	}
	if base.B2i32(uint32(aS-48) < 10)|base.B2i32(uint32(aS|32-97) < 6) == 0 {
		goto d
	}
	if bu == 0 {
		bv = aS
		bw = aR
		goto y
	}
	dh = aR
	di = 16
dI:
	x = Fn27940(m, dh, k+28, di)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if eJ != 59 {
		goto d
	}
	if 1114112 <= x {
		goto d
	}
	if bV == 0 {
		goto h
	}
	switch a7 - 1 {
	case 0, 1:
		goto dJ
	case 2:
		goto dK
	default:
	}
	if 1114111 < uint32(x) {
		goto d
	}
h:
	K = dj - v
	goto L
y:
	if 9 < uint32((bv-48)&255) {
		goto d
	}
	dh = bw
	di = 10
	goto dI
dJ:
	if uint32(x-32) < 55264 {
		goto h
	}
	if int32(1)<<(uint(x)%32)&9728 != 0 {
		goto dL
	}
	dl = 0
dM:
	if dl != 0 {
		goto h
	}
	if 4294967293 < uint32(x-65536) {
		goto d
	}
	if x <= 57343 {
		goto d
	}
	goto h
dK:
	if uint32(x-32) < 95 {
		goto h
	}
	if base.B2i32(x != 11)&base.B2i32(uint32(x-9) < 4) != 0 {
		goto h
	}
	if x < 160 {
		goto d
	}
	dk = 65534
	if x&dk == dk {
		goto d
	}
	if 4294967264 <= uint32(x-65008) {
		goto d
	}
	goto h
dL:
	dl = base.B2i32(uint32(x) <= 13)
	goto dM
a2:
	if 25 < uint32((au&223-65)&255) {
		bz = v
		dm = au
		goto a4
	}
	goto a3
a5:
	C = v
	do = dn
	dp = I
dN:
	dq = 7
	eK = int32(*(*int8)(unsafe.Add(a, uint32(C+dq))))
	eL = int32(*(*int8)(unsafe.Add(a, uint32(C+6))))
	eM = int32(*(*int8)(unsafe.Add(a, uint32(C+5))))
	eN = int32(*(*int8)(unsafe.Add(a, uint32(C+4))))
	eO = int32(*(*int8)(unsafe.Add(a, uint32(C+3))))
	eP = int32(*(*int8)(unsafe.Add(a, uint32(C+2))))
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(C+1))))
	eR = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	J = 33
	dr = eK + (eL+(eM+(eN+(eO+(eP+(eQ+(eR+do*J)*J)*J)*J)*J)*J)*J)*J
	ds = 8
	dt = C + ds
	bA = dp - ds
	if uint32(dq) < uint32(bA) {
		C = dt
		do = dr
		dp = bA
		goto dN
	}
	E = dt
	F = dr
	du = bA
	goto a6
F:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	dC = eY + dB*33
	goto a8
G:
	eX = int32(*(*int8)(unsafe.Add(a, uint32(bF))))
	dA = bF + 1
	dB = eX + dz*33
	goto F
H:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	bF = bE + 1
	dz = eW + dy*33
	goto G
I:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	bE = bD + 1
	dy = eV + dx*33
	goto H
J:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	bD = bC + 1
	dx = eU + dw*33
	goto I
K:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	bC = bB + 1
	dw = eT + dv*33
	goto J
a7:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	bB = E + 1
	dv = eS + F*33
	goto K
a9:
	ag = dD + 16
	dF = dE
dO:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(ag-12))))
	if I != e2 {
		goto dP
	}
	e3 = Fn27942(m, v, dF, I)
	a = m.M
	if e3 == 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(ag-8)))
		*(*int32)(unsafe.Add(a, uint32(k+28))) = e4
		e5 = *(*int32)(unsafe.Add(a, uint32(ag-4)))
		*(*int32)(unsafe.Add(a, uint32(k+16))) = e5
		dH = 0
		goto bb
	}
dP:
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dG != 0 {
		ag = ag + 16
		dF = dG
		goto dO
	}
	goto ba
N:
	aw = Fn9488(m, u, 1, aU&-8+24)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto g
	}
	aV = u + aU
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = aV
	*(*int64)(unsafe.Add(a, uint32(aw))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(aV) < uint32(dJ) {
		goto dQ
	}
	dK = dJ
dR:
	dL = dK + 1
	if dL != 0 {
		goto dS
	}
dT:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if fe&64 == 0 {
		goto dU
	}
dV:
	bG = aV
	aW = aw
	goto M
dQ:
	dK = aV
	goto dR
dS:
	dM = 16
	base.MemoryCopy(m, aw+dM, l+dM, dL)
	goto dT
dU:
	ff = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ff - 1
	goto dV
bc:
	fh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	base.MemoryCopy(m, dN+bH, l0+fh, K)
	goto bd
cq:
	base.MemoryCopy(m, bI+dT, ax, bJ)
	goto cr
ch:
	bK = j - 32
	switch a7 - 1 {
	case 0, 1:
		goto dW
	case 2:
		goto dX
	default:
	}
	if uint32(bK) < 95 {
		goto c
	}
	if int32(1)<<(uint(j)%32)&9728 != 0 {
		goto dY
	}
	dV = 0
dZ:
	if dV != 0 {
		goto c
	}
	if uint32(j-160) < 55136 {
		goto c
	}
	if uint32(j-57344) < 1056768 {
		goto c
	}
	t = r
	y = w
	goto e
dW:
	if uint32(bK) < 55264 {
		goto c
	}
	if int32(1)<<(uint(j)%32)&9728 != 0 {
		goto d0
	}
	dX = 0
d1:
	if dX != 0 {
		goto c
	}
	if base.B2i32(uint32(j-65536) < 4294967294)&base.B2i32(uint32(j-57344) < 1056768) != 0 {
		goto c
	}
	t = r
	y = w
	goto e
dX:
	if uint32(bK) < 95 {
		goto c
	}
	if uint32(j-160) < 55136 {
		goto c
	}
	if base.B2i32(j != 11)&base.B2i32(uint32(j-9) < 5) != 0 {
		goto c
	}
	if 1056767 < uint32(j-57344) {
		t = r
		y = w
		goto e
	}
	dW = 65534
	if j&dW == dW {
		t = r
		y = w
		goto e
	}
	if uint32(j-65008) < 4294967264 {
		goto c
	}
	t = r
	y = w
	goto e
dY:
	dV = base.B2i32(uint32(j) <= 13)
	goto dZ
d0:
	dX = base.B2i32(uint32(j) <= 13)
	goto d1
ci:
	if ay != 0 {
		goto d2
	}
	q = j
d3:
	bL = q - 32
	switch a7 - 1 {
	case 0, 1:
		goto d4
	case 2:
		goto d5
	default:
	}
	if uint32(bL) < 95 {
		goto c
	}
	if int32(1)<<(uint(q)%32)&9728 != 0 {
		goto d6
	}
	dY = 0
d7:
	if dY != 0 {
		goto c
	}
	if uint32(q-160) < 55136 {
		goto c
	}
	if uint32(q-57344) < 1056768 {
		goto c
	}
	t = r
	y = w
	goto e
d2:
	fs = *(*int32)(unsafe.Add(a, uint32(U+int32(uint32(j)>>4)&12)))
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(fs+j&63<<1))))
	q = ft
	goto d3
d4:
	if uint32(bL) < 55264 {
		goto c
	}
	if int32(1)<<(uint(q)%32)&9728 != 0 {
		goto d8
	}
	d0 = 0
d9:
	if d0 != 0 {
		goto c
	}
	if base.B2i32(uint32(q-65536) < 4294967294)&base.B2i32(uint32(q-57344) < 1056768) == 0 {
		t = r
		y = w
		goto e
	}
	goto c
d5:
	if uint32(bL) < 95 {
		goto c
	}
	if uint32(q-160) < 55136 {
		goto c
	}
	if base.B2i32(q != 11)&base.B2i32(uint32(q-9) < 5) != 0 {
		goto c
	}
	if 1056767 < uint32(q-57344) {
		t = r
		y = w
		goto e
	}
	dZ = 65534
	if q&dZ == dZ {
		t = r
		y = w
		goto e
	}
	if uint32(q-65008) < 4294967264 {
		goto c
	}
	t = r
	y = w
	goto e
d6:
	dY = base.B2i32(uint32(q) <= 13)
	goto d7
d8:
	d0 = base.B2i32(uint32(q) <= 13)
	goto d9
ck:
	if uint32(j-32) < 55264 {
		B = G
		goto f
	}
	if int32(1)<<(uint(j)%32)&9728 != 0 {
		goto ea
	}
	d4 = 0
eb:
	if d4 != 0 {
		B = G
		goto f
	}
	B = base.B2i32(uint32(j-65536) < 4294967294) & base.B2i32(uint32(j-57344) < 1056768)
	goto f
cl:
	if uint32(j-32) < 95 {
		B = G
		goto f
	}
	if uint32(j-160) < 55136 {
		B = G
		goto f
	}
	if base.B2i32(j != 11)&base.B2i32(uint32(j-9) < 5) != 0 {
		B = G
		goto f
	}
	d2 = 0
	if uint32(j-1114112) < 4293910528 {
		B = d2
		goto f
	}
	d3 = 65534
	if j&d3 == d3 {
		B = d2
		goto f
	}
	aZ = base.B2i32(uint32(j-65008) < 4294967264)
	goto ah
cj:
	if uint32(j-32) < 95 {
		B = G
		goto f
	}
	if int32(1)<<(uint(j)%32)&9728 != 0 {
		goto ec
	}
	d1 = 0
ed:
	if d1 != 0 {
		B = G
		goto f
	}
	if uint32(j-160) < 55136 {
		B = G
		goto f
	}
	aZ = base.B2i32(uint32(j-57344) < 1056768)
	goto ah
ec:
	d1 = base.B2i32(uint32(j) <= 13)
	goto ed
ea:
	d4 = base.B2i32(uint32(j) <= 13)
	goto eb
cm:
	d5 = cC
	goto cn
co:
	d6 = cD
	goto cp
cg:
	if t != 0 {
		goto ee
	}
ef:
	L = n + t
	T = u
	N = l
	goto i
ee:
	base.MemoryCopy(m, n+l+16, y, t)
	goto ef
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var dq, c, dr, ds, dt, du, dv, b, dw, dx, a2, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var a3, dT, dU, dV, dW, dX, J, K, dY, a4, a5, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, X, as, Y, s, Z, a6, a7, at int32
	var aa, j, ab, ec, ed, e, ee, ef, eg, eh, ei, ej, ek, el, a8, a9 int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, ba, eH, eI, eJ, eK, eL, eM, eN, eO, eP, au int32
	var eQ, eR, eS, eT, eU, av, bb, L, bc, bd, be, bf, N, bg, bh, bi int32
	var bj, t, bk, bl, ac, bm, k, aw, bn, ax, eV, ay, eW, eX, bo, eY int32
	var bp, bq, br, bs, eZ, e0, e1, bt, az, e2, aA, e3, e4, bu, e5, bv int32
	var bw, bx, by, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, aB, ft, aC, fu, fv, fw int32
	var bz, aD, fx, bA, bB, fy, fz, bC, fA, aE, fB, aF, fC, aG, fD, fE int32
	var fF, ad, bD, fG, bE, aH, fH, bF, bG, bH, h, q, fI, fJ, fK, O int32
	var fL, fM, u, fN, bI, bJ, bK, bL, fO, fP, aI, bM, fQ, l, fR, fS int32
	var fT, fU, fV, fW, aJ, fX, fY, v, bN, fZ, ae, f0, f1, bO, f2, f3 int32
	var f4, f5, f6, bP, f7, bQ, f8, bR, f9, ga, gb, gc, gd, bS, bT, ge int32
	var bU, bV, gf, gg, bW, w, bX, af, gh, gi, bY, gj, gk, gl, gm, gn int32
	var gp, gq, bZ, b0, gr, b1, b2, gs, gt, aK, x, b3, ag, gu, gv, b4 int32
	var gw, gx, gy, gz, gA, b5, gB, gC, P, gD, gE, gF, ah, gG, d, gH int32
	var gI, gJ, gK, gL, b6, b7, b8, aL, Q, R, b9, ca, aM, cb, gM, cc int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, f, gV, gW, cd, ce, cf, cg, ch int32
	var gX, ci, gY, gZ, y, cj, ai, g0, g1, ck, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, cl, cm, cn, co, cp, ha, cq, hb, hc, z, cr, aj, hd, he int32
	var cs, hf, hg, hh, hi, hj, hk, hl, hm, ct, hn, ho, hp, hq, hr, hs int32
	var aN, ht, cu, cv, cw, cx, cy, cz, hu, cA, hv, hw, A, cB, ak, hx int32
	var hy, cC, hz, hA, hB, hC, hD, hE, cD, cE, cF, cG, cH, hF, cI, hG int32
	var hH, B, cJ, al, hI, hJ, cK, hK, hL, hM, hN, hO, hP, hQ, C, cL int32
	var am, hR, hS, cM, hT, hU, hV, hW, hX, cN, D, g, aO, S, cO, aP int32
	var T, hY, hZ, aQ, cP, h0, cQ, h1, h2, cR, h3, U, h4, h5, h6, cS int32
	var aR, h7, h8, h9, ia, cT, aS, ib, aT, cU, ic, id, ie, aU, V, aV int32
	var cV, aW, aX, aY, i, r, ig, ih, ii, W, ij, ik, E, il, cW, cX int32
	var cY, cZ, im, in, aZ, n, io, ip, c0, iq, ir, F, c1, an, is, it int32
	var c2, iu, iv, iw, ix, iy, c3, iz, c4, iA, iB, a0, iC, iD, c5, c6 int32
	var c7, iE, iF, iG, o, a1, G, c8, ao, iH, iI, c9, iJ, iK, iL, iM int32
	var iN, iO, da, db, dc, dd, de, iP, df, iQ, iR, H, dg, ap, iS, iT int32
	var dh, iU, iV, iW, iX, iY, iZ, di, dj, dk, dl, dm, i0, dn, i1, i2 int32
	var I, do, aq, i3, i4, dp, i5, i6, i7, i8, i9, ja, jb, p, jc, jd int32
	var je, ar int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dA, dQ, eg, ei, eo, eE, eW, e3, fa, fq, fu, fD, f4, gl, gy, gJ
	_, _, _, _, _, _, _, _, _, _, _, _ = g4, hh, hB, hM, hV, h1, ic, iw, iD, iL, iW, i7
	dq = m.G0
	c = dq - 32
	m.G0 = c
	Fn3554(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ds != 6 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if du != 0 {
		goto i
	}
	dv = m.G0
	b = dv - 96
	m.G0 = b
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if dw == 6 {
		goto aa
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if d2 != 6 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if d4 == 0 {
		goto D
	}
	Fn8191(m, 8822767)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
j:
	ah = 0
k:
	m.G0 = b + 96
	ar = ah
l:
	m.G0 = c + 32
	return ar
a:
	return 0
i:
	gG = *(*int32)(unsafe.Add(a, _consts[80]))
	d = Fn2982(m, gG, 88)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if d == 0 {
		goto ab
	}
	gL = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = gL
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if b7 == 0 {
		goto c
	}
	b8 = b6 + 16
	aL = b8
	Q = 0
ac:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if int32(1)<<(uint(R)%32)&9728 != 0 {
		goto ad
	}
	b9 = 0
ae:
	if b9 == 0 {
		goto af
	}
	aM = Q
ag:
	cb = aL + 1
	if uint32(cb) < uint32(b8+b7) {
		aL = cb
		Q = aM
		goto ac
	}
	switch aM - 2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
d:
	f = Fn11253(m)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if gW != 6 {
		goto al
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	if ce != 0 {
		goto am
	}
	cf = 9355702
an:
	cg = ce
	ch = cf
ao:
	Fn3554(m)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ci = Fn3573(m, d, ch, cg)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if ci != 0 {
		goto ap
	}
aq:
	y = *(*int32)(unsafe.Add(a, _consts[81]))
	if y == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cj == 0 {
		goto m
	}
	ai = 0
ar:
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ck = g0 + g1*ai
	g2 = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	g4 = Fn8188(m, f, g2, g3, c+16)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[82]))
	if g6 != 0 {
		goto as
	}
	if ai != cj-1 {
		ai = ai + 1
		goto ar
	}
as:
	if y != 0 {
		goto at
	}
m:
	if ci != 0 {
		p = f
		goto b
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if g7 == 6 {
		goto E
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(g8 != 1) == 0 {
		goto au
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if g9 == 6 {
		goto E
	}
	co = 0
	cp = 9355702
av:
	Fn3554(m)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	cq = Fn3576(m, d, cp, co)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if cq != 0 {
		goto aw
	}
ax:
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	if z == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cr == 0 {
		goto n
	}
	aj = 0
ay:
	hd = *(*int32)(unsafe.Add(a, uint32(z)))
	he = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cs = hd + he*aj
	hf = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(cs)))
	hh = Fn8188(m, f, hf, hg, c+16)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, _consts[82]))
	if hj != 0 {
		goto az
	}
	if aj != cr-1 {
		aj = aj + 1
		goto ay
	}
az:
	if z != 0 {
		goto aA
	}
n:
	if cq != 0 {
		p = f
		goto b
	}
au:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch hk {
	case 0, 5:
		goto F
	default:
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hl == 7 {
		goto F
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	cu = hm
aB:
	if cu&255 != 6 {
		goto aC
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if cw != 0 {
		goto aD
	}
	cx = 9355702
aE:
	cy = cw
	cz = cx
aF:
	Fn3554(m)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	cA = Fn3574(m, d, cz, cy)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if cA != 0 {
		goto aG
	}
aH:
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	if A == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cB == 0 {
		goto o
	}
	ak = 0
aI:
	hx = *(*int32)(unsafe.Add(a, uint32(A)))
	hy = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cC = hx + hy*ak
	hz = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(cC)))
	hB = Fn8188(m, f, hz, hA, c+16)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, _consts[82]))
	if hD != 0 {
		goto aJ
	}
	if ak != cB-1 {
		ak = ak + 1
		goto aI
	}
aJ:
	if A != 0 {
		goto aK
	}
o:
	if cA != 0 {
		p = f
		goto b
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if hE != 6 {
		goto aL
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l3)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	if cE != 0 {
		goto aM
	}
	cF = 9355702
aN:
	cG = cE
	cH = cF
aO:
	Fn3554(m)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	cI = Fn3575(m, d, cH, cG)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if cI != 0 {
		goto aP
	}
aQ:
	B = *(*int32)(unsafe.Add(a, _consts[81]))
	if B == 0 {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cJ == 0 {
		goto p
	}
	al = 0
aR:
	hI = *(*int32)(unsafe.Add(a, uint32(B)))
	hJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cK = hI + hJ*al
	hK = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(cK)))
	hM = Fn8188(m, f, hK, hL, c+16)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, _consts[82]))
	if hO != 0 {
		goto aS
	}
	if al != cJ-1 {
		al = al + 1
		goto aR
	}
aS:
	if B != 0 {
		goto aT
	}
p:
	if cI != 0 {
		p = f
		goto b
	}
	hP = Fn8195(m, d, l5, 0)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[81]))
	if C == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if cL == 0 {
		goto q
	}
	am = 0
aU:
	hR = *(*int32)(unsafe.Add(a, uint32(C)))
	hS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cM = hR + hS*am
	hT = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(cM)))
	hV = Fn8188(m, f, hT, hU, c+16)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, _consts[82]))
	if hX != 0 {
		goto aV
	}
	if am != cL-1 {
		am = am + 1
		goto aU
	}
aV:
	if C != 0 {
		goto aW
	}
q:
	if hP == -1 {
		p = f
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l6)))
	D = cN + 16
	g = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aO = D + g
	if g == 0 {
		T = D
		goto r
	}
	S = D
aX:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if 13 < uint32(cO) {
		T = S
		goto r
	}
	if int32(1)<<(uint(cO)%32)&9728 == 0 {
		T = S
		goto r
	}
	aP = S + 1
	if uint32(aP) < uint32(aO) {
		S = aP
		goto aX
	}
	T = aP
r:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hY != 0 {
		goto G
	}
	if T != aO {
		goto aY
	}
aZ:
	if g != 0 {
		goto a0
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	h1 = Fn11736(m, c+16, g, 0)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if g != 0 {
		goto a2
	}
a3:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = g
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if h4 != 6 {
		goto H
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if h6 == 0 {
		goto H
	}
	cS = 63
	aR = g + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(h7) <= uint32(aR) {
		aT = aR
		cU = cS
		goto I
	}
	aU = U
	V = aR
	aV = cS
J:
	*(*uint8)(unsafe.Add(a, uint32(aU+V+15))) = uint8(aV)
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = V
	aW = cV
	aX = V
K:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+aX)+16)) = uint8(aY)
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == aY {
		n = aY
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ig) <= uint32(r) {
		goto a4
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ih&64 != 0 {
		goto M
	}
	ii = *(*int32)(unsafe.Add(a, uint32(i)))
	if ii != 1 {
		goto M
	}
	W = Fn9490(m, i, 1, r, 24)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = r
	ik = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ik & -513
	aZ = W
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	n = aZ
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn3554(m)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c0 = Fn3559(m, d, 0, n+16, ip, 19)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if c0 != 0 {
		goto a5
	}
a6:
	F = *(*int32)(unsafe.Add(a, _consts[81]))
	if F == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if c1 == 0 {
		goto s
	}
	an = 0
a7:
	is = *(*int32)(unsafe.Add(a, uint32(F)))
	it = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c2 = is + it*an
	iu = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(c2)))
	iw = Fn8188(m, f, iu, iv, c+28)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, _consts[82]))
	if iy != 0 {
		goto a8
	}
	if an != c1-1 {
		an = an + 1
		goto a7
	}
a8:
	if F != 0 {
		goto a9
	}
s:
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c3&64 != 0 {
		goto t
	}
	iz = *(*int32)(unsafe.Add(a, uint32(n)))
	c4 = iz - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = c4
	if c4 != 0 {
		goto t
	}
	if c3&128 != 0 {
		goto ba
	}
	Fn9438(m, n)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
t:
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	o = iB
	a1 = base.B2i32(c0 != 0)
O:
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	if G == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if c8 == 0 {
		goto u
	}
	ao = 0
bb:
	iH = *(*int32)(unsafe.Add(a, uint32(G)))
	iI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c9 = iH + iI*ao
	iJ = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(c9)))
	iL = Fn8188(m, o, iJ, iK, c+16)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, _consts[82]))
	if iN != 0 {
		goto bc
	}
	if ao != c8-1 {
		ao = ao + 1
		goto bb
	}
bc:
	if G != 0 {
		goto bd
	}
u:
	if a1 != 0 {
		p = o
		goto b
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if iO != 6 {
		goto be
	}
	da = *(*int32)(unsafe.Add(a, uint32(l7)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if db != 0 {
		goto bf
	}
	dc = 9355702
bg:
	dd = db
	de = dc
bh:
	Fn3554(m)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	df = Fn3578(m, d, de, dd)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if df != 0 {
		goto bi
	}
bj:
	H = *(*int32)(unsafe.Add(a, _consts[81]))
	if H == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dg == 0 {
		goto v
	}
	ap = 0
bk:
	iS = *(*int32)(unsafe.Add(a, uint32(H)))
	iT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dh = iS + iT*ap
	iU = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(dh)))
	iW = Fn8188(m, o, iU, iV, c+16)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, _consts[82]))
	if iY != 0 {
		goto bl
	}
	if ap != dg-1 {
		ap = ap + 1
		goto bk
	}
bl:
	if H != 0 {
		goto bm
	}
v:
	if df != 0 {
		p = o
		goto b
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if iZ != 6 {
		goto bn
	}
	di = *(*int32)(unsafe.Add(a, uint32(l8)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if dj != 0 {
		goto bo
	}
	dk = 9355702
bp:
	dl = dj
	dm = dk
bq:
	Fn3554(m)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	dn = Fn3579(m, d, dm, dl)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if dn != 0 {
		goto br
	}
bs:
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	if I == 0 {
		goto w
	}
	do = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if do == 0 {
		goto w
	}
	aq = 0
bt:
	i3 = *(*int32)(unsafe.Add(a, uint32(I)))
	i4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dp = i3 + i4*aq
	i5 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	i7 = Fn8188(m, o, i5, i6, c+16)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[82]))
	if i9 != 0 {
		goto bu
	}
	if aq != do-1 {
		aq = aq + 1
		goto bt
	}
bu:
	if I != 0 {
		goto bv
	}
w:
	if dn != 0 {
		p = o
		goto b
	}
	ja = Fn8159(m, l9, o)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja == -1 {
		goto P
	}
	ar = d
	goto l
aa:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if dx == 1 {
		goto bw
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = Fn9485(m, J&-8+24)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	a4 = K + 16
	if J != 0 {
		goto bx
	}
by:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+J))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	dZ = Fn8190(m, a5, b+80, l2, l3, l4, l5, l6, l7, l8, l9)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ah = dZ
	goto k
bw:
	a2 = Fn11253(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	dz = *(*int32)(unsafe.Add(a, _consts[83]))
	dA = Fn9569(m, b+80, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[83]))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9651(m, dC, dD, 8435126, 7, 9355702)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, _consts[84]))
	dG = Fn9970(m, dF, 8703197)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dG
	dI = *(*int32)(unsafe.Add(a, _consts[83]))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dK = *(*int32)(unsafe.Add(a, _consts[36]))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	Fn9644(m, dI, dJ, dL, b - -64)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, _consts[83]))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9648(m, dN, dO, 8805118, 7, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = Fn11300(m, a2, b+80)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8439047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8703197
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9258561
	dS = *(*int32)(unsafe.Add(a, _consts[85]))
	a3 = Fn10001(m, dS, 0, 8558530, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	Fn9645(m, dU, a3, 8515591, 6, b+48)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ah = 0
	goto k
bx:
	base.MemoryCopy(m, a4, dX, J)
	goto by
D:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if d6 != 6 {
		goto Q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	if d8 == 0 {
		goto Q
	}
	Fn8191(m, 8877017)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto j
Q:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if ea == 4 {
		goto bz
	}
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	as = X + 16
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = as + Y
	if Y == 0 {
		goto bA
	}
	Z = as
bB:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if 13 < uint32(a6) {
		goto R
	}
	if int32(1)<<(uint(a6)%32)&9728 == 0 {
		goto R
	}
	a7 = 1
	at = Z + a7
	if uint32(at) < uint32(s) {
		Z = at
		goto bB
	}
	aa = a7
	j = at
S:
	ab = Fn11253(m)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ed = *(*int32)(unsafe.Add(a, _consts[80]))
	e = Fn3584(m, ed, l0)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if e == 0 {
		goto bC
	}
	ei = base.B2i32(s != j)
	if s != j {
		goto x
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if ej&1 == 0 {
		goto x
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if ek == 6 {
		goto bD
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if el != 1 {
		goto x
	}
	a8 = 8738387
bE:
	a9 = Fn11253(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	en = *(*int32)(unsafe.Add(a, _consts[83]))
	eo = Fn9569(m, b+80, en)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, _consts[83]))
	er = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9651(m, eq, er, 8435126, 7, 9355702)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, _consts[84]))
	eu = Fn9970(m, et, 8703197)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eu
	ew = *(*int32)(unsafe.Add(a, _consts[83]))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ey = *(*int32)(unsafe.Add(a, _consts[36]))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	Fn9644(m, ew, ex, ez, b - -64)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, _consts[83]))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9648(m, eB, eC, 8805118, 7, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = Fn11300(m, a9, b+80)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8703197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9258561
	eG = *(*int32)(unsafe.Add(a, _consts[85]))
	ba = Fn10001(m, eG, 0, 8558530, b+16)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	Fn9645(m, eI, ba, 8515591, 6, b+48)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	P = ab
f:
	Fn8193(m, P)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
bF:
	Fn3569(m, e)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto j
bz:
	Fn8191(m, 8448015)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto j
bA:
	aa = 1
	j = as
	goto S
bG:
	aa = 0
	j = Z
	goto S
R:
	goto bG
bC:
	ef = *(*int32)(unsafe.Add(a, _consts[86]))
	eg = Fn9980(m, ef, 8589958, 0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	P = ab
	goto f
x:
	eL = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if eL != 0 {
		goto bH
	}
bI:
	eO = *(*int32)(unsafe.Add(a, uint32(l6)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	if eP == 0 {
		goto y
	}
	au = 3
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if (aa|eQ)&1 != 0 {
		t = au
		goto e
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eR != 47 {
		goto bJ
	}
bK:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eU != 7 {
		goto bL
	}
	av = j + 1
	if uint32(s) <= uint32(av) {
		N = av
		goto z
	}
	bb = X + Y
	L = av
	bc = bb - j + 15
bM:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if 13 < uint32(bd) {
		N = L
		goto z
	}
	if int32(1)<<(uint(bd)%32)&9728 == 0 {
		N = L
		goto z
	}
	be = 1
	bf = bc - be
	if bf != 0 {
		L = L + be
		bc = bf
		goto bM
	}
	N = bb + 16
z:
	if N == s {
		goto bN
	}
	bg = 17
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bh == 92 {
		goto bO
	}
	bi = 14
bP:
	if bh == 47 {
		goto bQ
	}
	bj = bi
bR:
	t = bj
e:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l6)))
	bl = bk + 16
	if uint32(bl) < uint32(s) {
		goto bS
	}
bT:
	if s != j {
		goto g
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if fy&1 == 0 {
		goto g
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if fz != 1 {
		goto g
	}
	bC = 1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if fA == bC {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aE != 0 {
		goto bU
	}
	aG = bC
bV:
	fD = Fn11736(m, b+48, aG, 0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ad = aG
	bD = fF
bW:
	fG = 35
	*(*uint8)(unsafe.Add(a, uint32(ad+bD+15))) = uint8(fG)
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = ad
	bF = ad
	bG = bE
bX:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(bF+bG)+16)) = uint8(bH)
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h != 0 {
		goto bY
	}
	bM = bH
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l = bM
T:
	fR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if fR != 0 {
		goto b0
	}
b1:
	Fn3554(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = Fn3559(m, e, l0, l+16, fW, t)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if aJ != 0 {
		goto b2
	}
	v = *(*int32)(unsafe.Add(a, _consts[81]))
	if v == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bN == 0 {
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = 0
b3:
	f0 = *(*int32)(unsafe.Add(a, uint32(v)))
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bO = f0 + f1*ae
	f2 = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	f4 = Fn8188(m, fZ, f2, f3, b+80)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, _consts[82]))
	if f6 != 0 {
		goto b4
	}
	if bN-1 != ae {
		ae = ae + 1
		goto b3
	}
b4:
	if v != 0 {
		goto b5
	}
h:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bP&64 != 0 {
		goto A
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = f7 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ != 0 {
		goto A
	}
	if bP&128 != 0 {
		goto b6
	}
	Fn9438(m, l)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
A:
	bR = 0
	if aa|base.B2i32(aJ != bR) == bR {
		goto b7
	}
	if aJ == 0 {
		goto y
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = gc
	goto f
bD:
	a8 = 8399427
	goto bE
bH:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+84))
	Fn2992(m, e+76, eM)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto bI
y:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if gd == 6 {
		goto b8
	}
b9:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if gp != 6 {
		goto ca
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	Fn3554(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if b0 != 0 {
		goto cb
	}
	b1 = 9355702
cc:
	b2 = Fn3579(m, e, b1, b0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if b2 != 0 {
		goto cd
	}
ce:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, _consts[81]))
	if x == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if b3 == 0 {
		goto B
	}
	ag = 0
cf:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	gv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b4 = gu + gv*ag
	gw = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(b4)))
	gy = Fn8188(m, aK, gw, gx, b+80)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, _consts[82]))
	if gA != 0 {
		goto cg
	}
	if ag != b3-1 {
		ag = ag + 1
		goto cf
	}
cg:
	if x != 0 {
		goto ch
	}
B:
	if b2 != 0 {
		P = aK
		goto f
	}
	b5 = aK
ci:
	gB = Fn8159(m, l9, b5)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if gB != -1 {
		ah = e
		goto k
	}
	goto bF
bJ:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(eS != 1) == 0 {
		t = au
		goto e
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eT != 92 {
		t = au
		goto e
	}
	goto bK
bL:
	t = 17
	goto e
bN:
	t = 14
	goto e
bO:
	bi = bg
	goto bP
bQ:
	bj = bg
	goto bR
bS:
	ac = bl
	bm = X + Y - bk
cj:
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aw != 35 {
		goto ck
	}
	if k == 0 {
		goto cl
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	az = bt + 3
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(az) < uint32(e2) {
		bv = k
		bw = az
		bx = bt
		goto cm
	}
	aA = az
cn:
	e3 = Fn11736(m, b+48, aA, 0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = bu
	bw = aA
	bx = e5
cm:
	by = bv + bx
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(by)+18)) = uint8(e6)
	e7 = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
	*(*uint16)(unsafe.Add(a, uint32(by)+16)) = uint16(e7)
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(e8)+12)) = bw
	e9 = *(*int32)(unsafe.Add(a, _consts[83]))
	fa = Fn9569(m, b+80, e9)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, _consts[83]))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9651(m, fc, fd, 8435126, 7, ac)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, _consts[84]))
	fg = Fn9970(m, ff, 8475106)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fg
	fi = *(*int32)(unsafe.Add(a, _consts[83]))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fk = *(*int32)(unsafe.Add(a, _consts[36]))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+20))
	Fn9644(m, fi, fj, fl, b - -64)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, _consts[83]))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9648(m, fn, fo, 8805118, 7, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = Fn11300(m, ab, b+80)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
U:
	bA = 1
	bB = bm - bA
	if bB != 0 {
		ac = ac + bA
		bm = bB
		goto cj
	}
	goto bT
co:
	if k == 0 {
		goto cp
	}
	fs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aB = fs + 1
	ft = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aB) < uint32(ft) {
		bz = k
		aD = aB
		goto cq
	}
	aC = aB
cr:
	fu = Fn11736(m, b+48, aC, 0)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bz = fw
	aD = aC
cq:
	*(*uint8)(unsafe.Add(a, uint32(bz+aD+15))) = uint8(aw)
	fx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = aD
	goto U
ck:
	if aw != 63 {
		goto co
	}
	if k == 0 {
		goto cs
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ax = bn + 3
	eV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(ax) < uint32(eV) {
		bp = k
		bq = ax
		br = bn
		goto ct
	}
	ay = ax
cu:
	eW = Fn11736(m, b+48, ay, 0)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eY = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = bo
	bq = ay
	br = eY
ct:
	bs = bp + br
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+18)) = uint8(eZ)
	e0 = int32(*(*uint16)(unsafe.Add(a, _consts[90])))
	*(*uint16)(unsafe.Add(a, uint32(bs)+16)) = uint16(e0)
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = bq
	goto U
cs:
	ay = 3
	goto cu
cl:
	aA = 3
	goto cn
cp:
	aC = 1
	goto cr
cv:
	fQ = *(*int32)(unsafe.Add(a, _consts[71]))
	l = fQ
	goto T
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aH == 0 {
		goto cv
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	bF = fH
	bG = aH
	goto bX
bU:
	fB = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = fB + 1
	fC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aF) < uint32(fC) {
		ad = aF
		bD = aE
		goto bW
	}
	aG = aF
	goto bV
bY:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(fI) <= uint32(q) {
		goto cw
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if fJ&64 != 0 {
		goto V
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if fK != 1 {
		goto V
	}
	O = Fn9490(m, h, 1, q, 24)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = q
	fM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = fM & -513
	aI = O
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	bM = aI
	goto bZ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	l = h
	goto T
V:
	u = Fn9485(m, q&-8+24)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) < uint32(bI) {
		goto cx
	}
	bJ = bI
cy:
	bK = bJ + 1
	if bK != 0 {
		goto cz
	}
cA:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if fO&64 != 0 {
		aI = u
		goto W
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = fP - 1
	aI = u
	goto W
cx:
	bJ = q
	goto cy
cz:
	bL = 16
	base.MemoryCopy(m, u+bL, h+bL, bK)
	goto cA
b0:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+84))
	Fn2992(m, e+52, fS)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(fU)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 0
	goto b1
b2:
	Fn8192(m, 0, 8738387)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto h
b5:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	goto h
b6:
	Fn27978(m, l)
	a = m.M
	goto A
b7:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if f9 != 0 {
		goto cB
	}
cC:
	goto y
cB:
	ga = *(*int32)(unsafe.Add(a, uint32(e)+84))
	Fn2992(m, e+68, ga)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto cC
b8:
	bS = *(*int32)(unsafe.Add(a, uint32(l7)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	Fn3554(m)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if bT != 0 {
		goto cD
	}
	bU = 9355702
cE:
	bV = Fn3578(m, e, bU, bT)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if bV != 0 {
		goto cF
	}
cG:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	if w == 0 {
		goto C
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bX == 0 {
		goto C
	}
	af = 0
cH:
	gh = *(*int32)(unsafe.Add(a, uint32(w)))
	gi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bY = gh + gi*af
	gj = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(bY)))
	gl = Fn8188(m, bW, gj, gk, b+80)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, _consts[82]))
	if gn != 0 {
		goto cI
	}
	if af != bX-1 {
		af = af + 1
		goto cH
	}
cI:
	if w != 0 {
		goto cJ
	}
C:
	if bV != 0 {
		P = bW
		goto f
	}
	goto b9
cD:
	bU = bS + 16
	goto cE
cF:
	Fn8192(m, 0, 8755138)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto cG
cJ:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	goto C
ca:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b5 = gq
	goto ci
cb:
	b1 = bZ + 16
	goto cc
cd:
	Fn8192(m, 0, 8466476)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto ce
ch:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	goto B
ab:
	gI = *(*int32)(unsafe.Add(a, _consts[86]))
	gJ = Fn9980(m, gI, 8589958, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	ar = 0
	goto l
ad:
	b9 = base.B2i32(uint32(R) <= 13)
	goto ae
af:
	if Q == 5 {
		goto c
	}
	if uint32((R-65)&255) < 26 {
		goto cK
	}
	ca = R
cL:
	*(*uint8)(unsafe.Add(a, uint32(Q+c))) = uint8(ca)
	aM = Q + 1
	goto ag
cK:
	ca = R + 32
	goto cL
ah:
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if gU == 29559 {
		goto d
	}
	goto c
ak:
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if gS^1886680168|(gT^115) != 0 {
		goto c
	}
	goto d
aj:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gQ == 1886680168 {
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if gR != 1701603686 {
		goto c
	}
	goto d
ai:
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	cc = c + 2
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if gM^29798|(gN^112) == 0 {
		goto d
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if gO^29559|(gP^115) != 0 {
		goto c
	}
	goto d
al:
	cg = 0
	ch = 9355702
	goto ao
am:
	cf = cd + 16
	goto an
ap:
	Fn8192(m, 0, 8821979)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto aq
at:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	goto m
P:
	Fn3569(m, d)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	ar = 0
	goto l
b:
	Fn8193(m, p)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	Fn11796(m, c)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto P
E:
	cl = *(*int32)(unsafe.Add(a, uint32(l4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	if cm != 0 {
		goto cM
	}
	cn = 9355702
cN:
	co = cm
	cp = cn
	goto av
cM:
	cn = cl + 16
	goto cN
aw:
	Fn8192(m, 0, 8439047)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto ax
aA:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	goto n
F:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ct != 6 {
		goto X
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l2)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	if ho == 0 {
		goto X
	}
	aN = 8822767
Y:
	Fn8191(m, aN)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	p = f
	goto b
X:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if hp != 6 {
		goto cO
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l3)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	if hr != 0 {
		aN = 8877017
		goto Y
	}
cO:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if hs == 1 {
		cu = ct
		goto aB
	}
	aN = 8448015
	goto Y
aC:
	cy = 0
	cz = 9355702
	goto aF
aD:
	cx = cv + 16
	goto aE
aG:
	Fn8192(m, 0, 8822797)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	goto aH
aK:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	goto o
aL:
	cG = 0
	cH = 9355702
	goto aO
aM:
	cF = cD + 16
	goto aN
aP:
	Fn8192(m, 0, 8877130)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto aQ
aT:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	goto p
aW:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	goto q
Z:
	o = f
	a1 = 1
	goto O
G:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	Fn3554(m)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = base.B2i32(a0 == 6)
	if a0 == 6 {
		goto cP
	}
	c5 = 9355702
cQ:
	if g != 0 {
		goto cR
	}
	c6 = 9355702
cS:
	if a0 == 6 {
		goto cT
	}
	c7 = 0
cU:
	iE = Fn3577(m, d, c6, c7)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if iE == 0 {
		o = f
		a1 = 0
		goto O
	}
	Fn8192(m, 0, 8738387)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto Z
aY:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if hZ == 47 {
		goto G
	}
	goto aZ
a0:
	aQ = D
cV:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if base.B2i32(cP != 63)&base.B2i32(cP != 35) == 0 {
		goto cW
	}
	cQ = aQ + 1
	if uint32(cQ) < uint32(aO) {
		aQ = cQ
		goto cV
	}
	goto a1
cW:
	Fn8192(m, 0, 8738387)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto Z
a2:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	base.MemoryCopy(m, cR+h3+16, D, g)
	goto a3
I:
	ic = Fn11736(m, c+16, aT, 0)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aU = ie
	V = aT
	aV = cU
	goto J
H:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l8)+8)))
	if h8 != 6 {
		aW = U
		aX = g
		goto K
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if ia == 0 {
		aW = U
		aX = g
		goto K
	}
	cT = 35
	aS = g + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aS) < uint32(ib) {
		aU = U
		V = aS
		aV = cT
		goto J
	}
	aT = aS
	cU = cT
	goto I
a4:
	n = i
	goto L
M:
	E = Fn9485(m, r&-8+24)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(r) < uint32(cW) {
		goto cX
	}
	cX = cW
cY:
	cY = cX + 1
	if cY != 0 {
		goto cZ
	}
c0:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if im&64 != 0 {
		aZ = E
		goto N
	}
	in = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = in - 1
	aZ = E
	goto N
cX:
	cX = r
	goto cY
cZ:
	cZ = 16
	base.MemoryCopy(m, E+cZ, i+cZ, cY)
	goto c0
a5:
	Fn8192(m, 0, 8738387)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto a6
a9:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	goto s
ba:
	Fn27978(m, n)
	a = m.M
	goto t
cP:
	c5 = D
	goto cQ
cR:
	c6 = c5
	goto cS
cT:
	c7 = g
	goto cU
bd:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	goto u
be:
	dd = 0
	de = 9355702
	goto bh
bf:
	dc = da + 16
	goto bg
bi:
	Fn8192(m, 0, 8755138)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	goto v
bn:
	dl = 0
	dm = 9355702
	goto bq
bo:
	dk = di + 16
	goto bp
br:
	Fn8192(m, 0, 8466476)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto bs
bv:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	goto w
}
func Fn8321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c2, c, c3, c4, c5, c6, c7, d, c8, b, p, aB, q, aC, W, J int32
	var aD, c9, e, da, db, dc, aE, dd, de, df, dg, aF, K, dh, aG, di int32
	var dj, dk, aH, aI, dl, aJ, dm, aK, dn, do, aL, dp, aM, dq, aN, dr int32
	var ds, dt, aO, du, aP, X, dv, Y, dw, r, aQ, Z, A, dx, aR, dy int32
	var f, dz, dA, dB, aS, dC, dD, dE, dF, aT, L, dG, aU, dH, dI, dJ int32
	var aV, aW, dK, aX, dL, aY, dM, dN, aZ, dO, a0, dP, a1, dQ, dR, dS int32
	var a2, dT, a3, aa, dU, ab, dV, s, a4, ac, B, dW, a5, dX, g, dY int32
	var dZ, d0, a6, d1, d2, d3, d4, a7, N, d5, a8, d6, d7, d8, a9, ba int32
	var d9, bb, ea, bc, eb, ec, bd, ed, be, ee, bf, ef, eg, eh, bg, ei int32
	var bh, ad, ej, ae, ek, t, bi, af, C, el, bj, em, h, en, eo, ep int32
	var bk, eq, er, es, et, bl, O, eu, bm, ev, ew, ex, bn, bo, ey, bp int32
	var ez, bq, eA, eB, br, eC, bs, eD, bt, eE, eF, eG, bu, eH, bv, ag int32
	var eI, ah, eJ, u, bw, ai, D, eK, bx, eL, i, eM, eN, eO, by, eP int32
	var eQ, eR, eS, bz, P, eT, bA, eU, eV, eW, bB, bC, eX, bD, eY, bE int32
	var eZ, e0, bF, e1, bG, e2, bH, e3, e4, e5, bI, e6, bJ, aj, e7, ak int32
	var e8, v, bK, al, E, e9, bL, fa, j, fb, fc, fd, bM, fe, ff, fg int32
	var fh, bN, Q, fi, bO, fj, fk, fl, bP, bQ, fm, bR, fn, bS, fo, fp int32
	var bT, fq, bU, fr, bV, fs, ft, fu, bW, fv, bX, am, fw, an, fx, w int32
	var bY, ao, F, fy, bZ, fz, k, fA, fB, fC, b0, fD, fE, fF, fG, b1 int32
	var R, fH, b2, fI, fJ, fK, b3, b4, fL, b5, fM, b6, fN, fO, b7, fP int32
	var b8, fQ, b9, fR, fS, fT, ca, fU, cb, ap, fV, aq, fW, x, cc, ar int32
	var G, fX, cd, fY, l, fZ, f0, f1, ce, f2, f3, f4, f5, cf, S, f6 int32
	var cg, f7, f8, f9, ch, ci, ga, cj, gb, ck, gc, gd, cl, ge, cm, gf int32
	var cn, gg, gh, gi, co, gj, cp, as, gk, at, gl, y, cq, au, H, gm int32
	var cr, gn, n, gp, gq, gr, cs, gs, gt, gu, gv, ct, T, gw, cu, gx int32
	var gy, gz, cv, cw, gA, cx, gB, cy, gC, gD, av, gE, cz, gF, cA, gG int32
	var gH, gI, cB, gJ, cC, aw, gK, ax, gL, z, cD, ay, I, gM, cE, gN int32
	var o, gO, gP, gQ, cF, gR, gS, gT, gU, cG, U, gV, cH, gW, gX, gY int32
	var cI, cJ, gZ, cK, g0, cL, g1, g2, cM, g3, cN, g4, cO, g5, g6, g7 int32
	var cP, g8, cQ, az, g9, aA, ha, V, hb, cR, hc, hd, he, hf int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	c2 = m.G0
	c = c2 - 192
	m.G0 = c
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c4 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 188
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c + 184
	c5 = Fn9560(m, c3, 8640174, c+160)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == -1 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	d = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	b = *(*int32)(unsafe.Add(a, uint32(c8)))
	p = b - 272
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if aB == 0 {
		goto c
	}
	q = b - 268
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if aC == 0 {
		goto d
	}
	W = b - 256
	J = *(*int32)(unsafe.Add(a, uint32(W)))
	if J != aB {
		goto d
	}
	aD = b - 264
	c9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c9 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if da&64 == 0 {
		goto R
	}
S:
	dc = *(*int32)(unsafe.Add(a, uint32(J)))
	aE = dc - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aE
	if aE == 0 {
		goto T
	}
	de = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if de&-1008 != 0 {
		goto Q
	}
	Fn11207(m, J)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
Q:
	Fn9622(m, q)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aF = b - 252
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if K == 0 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	aG = dh - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aG
	if aG == 0 {
		goto U
	}
	dj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if dj&-1008 != 0 {
		goto x
	}
	Fn11207(m, K)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(q))) = cS
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = Fn11251(m, aH+44, e)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if aI != 0 {
		goto V
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = e + aL
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = do + aL
	Fn9533(m, 2, 9252604, c+144)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM&64 != 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = dq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto b
	}
	if aM&128 != 0 {
		goto W
	}
	Fn9438(m, e)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = hf + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	r = b - 248
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if aQ == 0 {
		goto e
	}
	Z = b - 236
	A = *(*int32)(unsafe.Add(a, uint32(Z)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if A != dx {
		goto e
	}
	aR = b - 244
	dy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dy != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dz&64 == 0 {
		goto X
	}
Y:
	if A == 0 {
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	aS = dB - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS == 0 {
		goto Z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dD&-1008 != 0 {
		goto y
	}
	Fn11207(m, A)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
y:
	Fn9622(m, r)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aT = b - 232
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	if L == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	aU = dG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aU
	if aU == 0 {
		goto aa
	}
	dI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if dI&-1008 != 0 {
		goto z
	}
	Fn11207(m, L)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(r))) = cT
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = Fn11251(m, aV+44, f)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if aW != 0 {
		goto ab
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f + aZ
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dN + aZ
	Fn9533(m, 2, 9252604, c+128)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0&64 != 0 {
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = dP - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto b
	}
	if a0&128 != 0 {
		goto ac
	}
	Fn9438(m, f)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
R:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = db + 1
	goto S
T:
	Fn11591(m, J)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto Q
U:
	Fn11591(m, K)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto x
n:
	dt = *(*int32)(unsafe.Add(a, uint32(q)))
	if dt == 25637016 {
		goto ad
	}
ae:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		goto af
	}
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(aF)))
	if Y == 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dw + 1
	goto d
ah:
	Fn9438(m, e)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(b-260))) = aH
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aJ&64 != 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = dm - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto n
	}
	if aJ&128 == 0 {
		goto ah
	}
	Fn27978(m, e)
	a = m.M
	goto n
W:
	Fn27978(m, e)
	a = m.M
	goto b
ad:
	aO = Fn9469(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	base.MemoryCopy(m, aO, aP, int32(156))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	goto ae
af:
	dv = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = dv + 1
	goto ag
e:
	s = b - 228
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a4 == 0 {
		goto f
	}
	ac = b - 216
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if B != dW {
		goto f
	}
	a5 = b - 224
	dX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if dX != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if dY&64 == 0 {
		goto ai
	}
aj:
	if B == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(B)))
	a6 = d0 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 == 0 {
		goto ak
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if d2&-1008 != 0 {
		goto A
	}
	Fn11207(m, B)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
A:
	Fn9622(m, s)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	a7 = b - 212
	N = *(*int32)(unsafe.Add(a, uint32(a7)))
	if N == 0 {
		goto B
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	a8 = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 == 0 {
		goto al
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if d7&-1008 != 0 {
		goto B
	}
	Fn11207(m, N)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(s))) = cU
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ba = Fn11251(m, a9+44, g)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if ba != 0 {
		goto am
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	bd = 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = g + bd
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ec + bd
	Fn9533(m, 2, 9253602, c+112)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if be&64 != 0 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = ee - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto b
	}
	if be&128 != 0 {
		goto an
	}
	Fn9438(m, g)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto b
X:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
	goto Y
Z:
	Fn11591(m, A)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto y
aa:
	Fn11591(m, L)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto z
o:
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	if dS == 25637016 {
		goto ao
	}
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto aq
	}
ar:
	ab = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ab == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = dV + 1
	goto e
as:
	Fn9438(m, f)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = d
	*(*int32)(unsafe.Add(a, uint32(b-240))) = aV
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX&64 != 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = dL - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto o
	}
	if aX&128 == 0 {
		goto as
	}
	Fn27978(m, f)
	a = m.M
	goto o
ac:
	Fn27978(m, f)
	a = m.M
	goto b
ao:
	a2 = Fn9469(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, a2, a3, int32(156))
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	goto ap
aq:
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = dU + 1
	goto ar
f:
	t = b - 208
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if bi == 0 {
		goto g
	}
	af = b - 196
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	el = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != el {
		goto g
	}
	bj = b - 204
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if em != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if en&64 == 0 {
		goto at
	}
au:
	if C == 0 {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	bk = ep - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk == 0 {
		goto av
	}
	er = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if er&-1008 != 0 {
		goto C
	}
	Fn11207(m, C)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
C:
	Fn9622(m, t)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bl = b - 192
	O = *(*int32)(unsafe.Add(a, uint32(bl)))
	if O == 0 {
		goto D
	}
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	bm = eu - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	if bm == 0 {
		goto aw
	}
	ew = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ew&-1008 != 0 {
		goto D
	}
	Fn11207(m, O)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(t))) = cV
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = Fn11251(m, bn+44, h)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if bo != 0 {
		goto ax
	}
	eA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	br = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = h + br
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eB + br
	Fn9533(m, 2, 9252836, c+96)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bs&64 != 0 {
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	bt = eD - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto b
	}
	if bs&128 != 0 {
		goto ay
	}
	Fn9438(m, h)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto b
ai:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ + 1
	goto aj
ak:
	Fn11591(m, B)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto A
al:
	Fn11591(m, N)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto B
p:
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if eh == 25637016 {
		goto az
	}
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 0 {
		goto aB
	}
aC:
	ae = *(*int32)(unsafe.Add(a, uint32(a7)))
	if ae == 0 {
		goto f
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ek + 1
	goto f
aD:
	Fn9438(m, g)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto p
am:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	*(*int32)(unsafe.Add(a, uint32(b-220))) = a9
	bb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bb&64 != 0 {
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = ea - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto p
	}
	if bb&128 == 0 {
		goto aD
	}
	Fn27978(m, g)
	a = m.M
	goto p
an:
	Fn27978(m, g)
	a = m.M
	goto b
az:
	bg = Fn9469(m)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, bg, bh, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	goto aA
aB:
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ej + 1
	goto aC
g:
	u = b - 188
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if bw == 0 {
		goto h
	}
	ai = b - 176
	D = *(*int32)(unsafe.Add(a, uint32(ai)))
	eK = *(*int32)(unsafe.Add(a, uint32(p)))
	if D != eK {
		goto h
	}
	bx = b - 184
	eL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eL != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if eM&64 == 0 {
		goto aE
	}
aF:
	if D == 0 {
		goto E
	}
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	by = eO - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by == 0 {
		goto aG
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eQ&-1008 != 0 {
		goto E
	}
	Fn11207(m, D)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
E:
	Fn9622(m, u)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bz = b - 172
	P = *(*int32)(unsafe.Add(a, uint32(bz)))
	if P == 0 {
		goto F
	}
	eT = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = eT - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA == 0 {
		goto aH
	}
	eV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if eV&-1008 != 0 {
		goto F
	}
	Fn11207(m, P)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cW
	*(*int64)(unsafe.Add(a, uint32(u))) = cW
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = Fn11251(m, bB+44, i)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if bC != 0 {
		goto aI
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	bF = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = i + bF
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e0 + bF
	Fn9533(m, 2, 9252720, c+80)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bG&64 != 0 {
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto b
	}
	if bG&128 != 0 {
		goto aJ
	}
	Fn9438(m, i)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto b
at:
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = eo + 1
	goto au
av:
	Fn11591(m, C)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto C
aw:
	Fn11591(m, O)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto D
q:
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if eG == 25637016 {
		goto aK
	}
aL:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 0 {
		goto aM
	}
aN:
	ah = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ah == 0 {
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = eJ + 1
	goto g
aO:
	Fn9438(m, h)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto q
ax:
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	*(*int32)(unsafe.Add(a, uint32(af))) = d
	*(*int32)(unsafe.Add(a, uint32(b-200))) = bn
	bp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bp&64 != 0 {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = ez - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto q
	}
	if bp&128 == 0 {
		goto aO
	}
	Fn27978(m, h)
	a = m.M
	goto q
ay:
	Fn27978(m, h)
	a = m.M
	goto b
aK:
	bu = Fn9469(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, bu, bv, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	goto aL
aM:
	eI = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eI + 1
	goto aN
h:
	v = b - 168
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if bK == 0 {
		goto i
	}
	al = b - 156
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	e9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if E != e9 {
		goto i
	}
	bL = b - 164
	fa = *(*int32)(unsafe.Add(a, uint32(bL)))
	if fa != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if fb&64 == 0 {
		goto aP
	}
aQ:
	if E == 0 {
		goto G
	}
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	bM = fd - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM == 0 {
		goto aR
	}
	ff = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ff&-1008 != 0 {
		goto G
	}
	Fn11207(m, E)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
G:
	Fn9622(m, v)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bN = b - 152
	Q = *(*int32)(unsafe.Add(a, uint32(bN)))
	if Q == 0 {
		goto H
	}
	fi = *(*int32)(unsafe.Add(a, uint32(Q)))
	bO = fi - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO == 0 {
		goto aS
	}
	fk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if fk&-1008 != 0 {
		goto H
	}
	Fn11207(m, Q)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cX
	*(*int64)(unsafe.Add(a, uint32(v))) = cX
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bQ = Fn11251(m, bP+44, j)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if bQ != 0 {
		goto aT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j + bT
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fp + bT
	Fn9533(m, 2, 9252967, c - -64)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bU&64 != 0 {
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(j)))
	bV = fr - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto b
	}
	if bU&128 != 0 {
		goto aU
	}
	Fn9438(m, j)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto b
aE:
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
	goto aF
aG:
	Fn11591(m, D)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto E
aH:
	Fn11591(m, P)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto F
r:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if e5 == 25637016 {
		goto aV
	}
aW:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		goto aX
	}
aY:
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ak == 0 {
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8 + 1
	goto h
aZ:
	Fn9438(m, i)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto r
aI:
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	*(*int32)(unsafe.Add(a, uint32(ai))) = d
	*(*int32)(unsafe.Add(a, uint32(b-180))) = bB
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bD&64 != 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = eY - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto r
	}
	if bD&128 == 0 {
		goto aZ
	}
	Fn27978(m, i)
	a = m.M
	goto r
aJ:
	Fn27978(m, i)
	a = m.M
	goto b
aV:
	bI = Fn9469(m)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, bI, bJ, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	goto aW
aX:
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7 + 1
	goto aY
i:
	w = b - 148
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if bY == 0 {
		goto j
	}
	ao = b - 136
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if F != fy {
		goto j
	}
	bZ = b - 144
	fz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if fz != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if fA&64 == 0 {
		goto a0
	}
a1:
	if F == 0 {
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	b0 = fC - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 == 0 {
		goto a2
	}
	fE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if fE&-1008 != 0 {
		goto I
	}
	Fn11207(m, F)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
I:
	Fn9622(m, w)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	b1 = b - 132
	R = *(*int32)(unsafe.Add(a, uint32(b1)))
	if R == 0 {
		goto J
	}
	fH = *(*int32)(unsafe.Add(a, uint32(R)))
	b2 = fH - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 == 0 {
		goto a3
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fJ&-1008 != 0 {
		goto J
	}
	Fn11207(m, R)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(w))) = cY
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b4 = Fn11251(m, b3+44, k)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if b4 != 0 {
		goto a4
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	b7 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k + b7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fO + b7
	Fn9533(m, 2, 9253096, c+48)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b8&64 != 0 {
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(k)))
	b9 = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto b
	}
	if b8&128 != 0 {
		goto a5
	}
	Fn9438(m, k)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto b
aP:
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = fc + 1
	goto aQ
aR:
	Fn11591(m, E)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto G
aS:
	Fn11591(m, Q)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto H
s:
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if fu == 25637016 {
		goto a6
	}
a7:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 0 {
		goto a8
	}
a9:
	an = *(*int32)(unsafe.Add(a, uint32(bN)))
	if an == 0 {
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = fx + 1
	goto i
ba:
	Fn9438(m, j)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto s
aT:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	*(*int32)(unsafe.Add(a, uint32(b-160))) = bP
	bR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bR&64 != 0 {
		goto s
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	bS = fn - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto s
	}
	if bR&128 == 0 {
		goto ba
	}
	Fn27978(m, j)
	a = m.M
	goto s
aU:
	Fn27978(m, j)
	a = m.M
	goto b
a6:
	bW = Fn9469(m)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, bW, bX, int32(156))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	goto a7
a8:
	fw = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = fw + 1
	goto a9
j:
	x = b - 128
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if cc == 0 {
		goto k
	}
	ar = b - 116
	G = *(*int32)(unsafe.Add(a, uint32(ar)))
	fX = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != fX {
		goto k
	}
	cd = b - 124
	fY = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fY != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if fZ&64 == 0 {
		goto bb
	}
bc:
	if G == 0 {
		goto K
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = f1 - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce == 0 {
		goto bd
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if f3&-1008 != 0 {
		goto K
	}
	Fn11207(m, G)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
K:
	Fn9622(m, x)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cf = b - 112
	S = *(*int32)(unsafe.Add(a, uint32(cf)))
	if S == 0 {
		goto L
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	cg = f6 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg == 0 {
		goto be
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if f8&-1008 != 0 {
		goto L
	}
	Fn11207(m, S)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
L:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(x))) = cZ
	ch = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = Fn11251(m, ch+44, l)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if ci != 0 {
		goto bf
	}
	gc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l + cl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gd + cl
	Fn9533(m, 2, 9253474, c+32)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cm&64 != 0 {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l)))
	cn = gf - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto b
	}
	if cm&128 != 0 {
		goto bg
	}
	Fn9438(m, l)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto b
a0:
	fB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fB + 1
	goto a1
a2:
	Fn11591(m, F)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto I
a3:
	Fn11591(m, R)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto J
t:
	fT = *(*int32)(unsafe.Add(a, uint32(w)))
	if fT == 25637016 {
		goto bh
	}
bi:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != 0 {
		goto bj
	}
bk:
	aq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if aq == 0 {
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW + 1
	goto j
bl:
	Fn9438(m, k)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto t
a4:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	*(*int32)(unsafe.Add(a, uint32(ao))) = d
	*(*int32)(unsafe.Add(a, uint32(b-140))) = b3
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b5&64 != 0 {
		goto t
	}
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = fM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto t
	}
	if b5&128 == 0 {
		goto bl
	}
	Fn27978(m, k)
	a = m.M
	goto t
a5:
	Fn27978(m, k)
	a = m.M
	goto b
bh:
	ca = Fn9469(m)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	base.MemoryCopy(m, ca, cb, int32(156))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	goto bi
bj:
	fV = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = fV + 1
	goto bk
k:
	y = b - 108
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if cq == 0 {
		goto l
	}
	au = b - 96
	H = *(*int32)(unsafe.Add(a, uint32(au)))
	gm = *(*int32)(unsafe.Add(a, uint32(p)))
	if H != gm {
		goto l
	}
	cr = b - 104
	gn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if gn != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if gp&64 == 0 {
		goto bm
	}
bn:
	if H == 0 {
		goto M
	}
	gr = *(*int32)(unsafe.Add(a, uint32(H)))
	cs = gr - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = cs
	if cs == 0 {
		goto bo
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if gt&-1008 != 0 {
		goto M
	}
	Fn11207(m, H)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
M:
	Fn9622(m, y)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	ct = b - 92
	T = *(*int32)(unsafe.Add(a, uint32(ct)))
	if T == 0 {
		goto N
	}
	gw = *(*int32)(unsafe.Add(a, uint32(T)))
	cu = gw - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu == 0 {
		goto bp
	}
	gy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if gy&-1008 != 0 {
		goto N
	}
	Fn11207(m, T)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(y))) = c0
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = Fn11251(m, cv+44, n)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if cw != 0 {
		goto bq
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	av = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gD + av
	Fn9533(m, 2, 9253218, c+av)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cz&64 != 0 {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(n)))
	cA = gF - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA != 0 {
		goto b
	}
	if cz&128 != 0 {
		goto br
	}
	Fn9438(m, n)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto b
bb:
	f0 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f0 + 1
	goto bc
bd:
	Fn11591(m, G)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto K
be:
	Fn11591(m, S)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto L
u:
	gi = *(*int32)(unsafe.Add(a, uint32(x)))
	if gi == 25637016 {
		goto bs
	}
bt:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto bu
	}
bv:
	at = *(*int32)(unsafe.Add(a, uint32(cf)))
	if at == 0 {
		goto k
	}
	gl = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = gl + 1
	goto k
bw:
	Fn9438(m, l)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto u
bf:
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ci
	*(*int32)(unsafe.Add(a, uint32(ar))) = d
	*(*int32)(unsafe.Add(a, uint32(b-120))) = ch
	cj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cj&64 != 0 {
		goto u
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l)))
	ck = gb - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto u
	}
	if cj&128 == 0 {
		goto bw
	}
	Fn27978(m, l)
	a = m.M
	goto u
bg:
	Fn27978(m, l)
	a = m.M
	goto b
bs:
	co = Fn9469(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryCopy(m, co, cp, int32(156))
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	goto bt
bu:
	gk = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = gk + 1
	goto bv
l:
	z = b - 88
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if cD == 0 {
		goto m
	}
	ay = b - 76
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	gM = *(*int32)(unsafe.Add(a, uint32(p)))
	if I != gM {
		goto m
	}
	cE = b - 84
	gN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if gN != 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gO&64 == 0 {
		goto bx
	}
by:
	if I == 0 {
		goto O
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(I)))
	cF = gQ - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = cF
	if cF == 0 {
		goto bz
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if gS&-1008 != 0 {
		goto O
	}
	Fn11207(m, I)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
O:
	Fn9622(m, z)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	cG = b - 72
	U = *(*int32)(unsafe.Add(a, uint32(cG)))
	if U == 0 {
		goto P
	}
	gV = *(*int32)(unsafe.Add(a, uint32(U)))
	cH = gV - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = cH
	if cH == 0 {
		goto bA
	}
	gX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if gX&-1008 != 0 {
		goto P
	}
	Fn11207(m, U)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
P:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = c1
	*(*int64)(unsafe.Add(a, uint32(z))) = c1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = Fn11251(m, cI+44, o)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if cJ != 0 {
		goto bB
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	cM = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + cM
	*(*int32)(unsafe.Add(a, uint32(c))) = g2 + cM
	Fn9533(m, 2, 9253347, c)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cN&64 != 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(o)))
	cO = g4 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cO
	if cO != 0 {
		goto b
	}
	if cN&128 != 0 {
		goto bC
	}
	Fn9438(m, o)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b
bm:
	gq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = gq + 1
	goto bn
bo:
	Fn11591(m, H)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto M
bp:
	Fn11591(m, T)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto N
v:
	gI = *(*int32)(unsafe.Add(a, uint32(y)))
	if gI == 25637016 {
		goto bD
	}
bE:
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	if aw != 0 {
		goto bF
	}
bG:
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ax == 0 {
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = gL + 1
	goto l
bH:
	Fn9438(m, n)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto v
bq:
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cw
	*(*int32)(unsafe.Add(a, uint32(au))) = d
	*(*int32)(unsafe.Add(a, uint32(b-100))) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cx&64 != 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(n)))
	cy = gB - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cy
	if cy != 0 {
		goto v
	}
	if cx&128 == 0 {
		goto bH
	}
	Fn27978(m, n)
	a = m.M
	goto v
br:
	Fn27978(m, n)
	a = m.M
	goto b
bD:
	cB = Fn9469(m)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, cB, cC, int32(156))
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	goto bE
bF:
	gK = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = gK + 1
	goto bG
m:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	hb = *(*int32)(unsafe.Add(a, uint32(V)))
	cR = hb - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR == 0 {
		goto bI
	}
	hd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if hd&-1008 != 0 {
		goto c
	}
	Fn11207(m, V)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto c
bx:
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = gP + 1
	goto by
bz:
	Fn11591(m, I)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto O
bA:
	Fn11591(m, U)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto P
w:
	g7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if g7 == 25637016 {
		goto bJ
	}
bK:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		goto bL
	}
bM:
	aA = *(*int32)(unsafe.Add(a, uint32(cG)))
	if aA == 0 {
		goto m
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ha + 1
	goto m
bN:
	Fn9438(m, o)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto w
bB:
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	*(*int32)(unsafe.Add(a, uint32(ay))) = d
	*(*int32)(unsafe.Add(a, uint32(b-80))) = cI
	cK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cK&64 != 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(o)))
	cL = g0 - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL != 0 {
		goto w
	}
	if cK&128 == 0 {
		goto bN
	}
	Fn27978(m, o)
	a = m.M
	goto w
bC:
	Fn27978(m, o)
	a = m.M
	goto b
bJ:
	cP = Fn9469(m)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, cP, cQ, int32(156))
	*(*int32)(unsafe.Add(a, uint32(cQ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	goto bK
bL:
	g9 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = g9 + 1
	goto bM
bI:
	Fn11591(m, V)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, cd, b, ce, r, cf, cg, ch, aO, ci, aP, cj, ck, aQ, i, cl int32
	var cm, cn, af, aR, co, ag, cp, aS, aT, aU, cq, ah, ai, aj, aV, aW int32
	var cr, cs, ct, aX, cu, ak, aY, aZ, a0, a1, cv, al, P, cw, C, am int32
	var an, a2, a3, cx, cy, cz, a4, cA, a5, a6, a7, a8, ao, a9, cB, ba int32
	var D, j, k, s, cC, cD, c, Q, bb, cE, R, cF, cG, cH, cI, bc int32
	var cJ, ap, aq, cK, d, l, cL, cM, cN, E, cO, cP, t, cQ, bd, be int32
	var bf, bg, cR, cS, cT, S, cU, cV, F, G, cW, cX, cY, bh, cZ, bi int32
	var c0, bj, bk, T, c1, c2, bl, ar, U, bm, c3, n, c4, H, as, bn int32
	var c5, bo, at, bp, V, W, c6, bq, c7, c8, br, au, bs, av, X, c9 int32
	var aw, ax, da, e, o, db, dc, dd, I, de, df, u, dg, bt, bu, bv int32
	var bw, dh, di, dj, v, ay, dk, p, f, dl, bx, J, dm, by, dn, bz int32
	var do, dp, bA, g, bB, dq, dr, w, x, y, q, ds, dt, bC, du, dv int32
	var dw, K, bD, dx, bE, bF, dy, bG, bH, bI, Y, dz, dA, dB, dC, dD int32
	var dE, dF, az, bJ, bK, bL, dG, aA, bM, dH, bN, bO, bP, dI, aB, aC int32
	var Z, dJ, dK, bQ, dL, z, aa, dM, aD, dN, bR, bS, aE, A, aF, L int32
	var bT, aG, bU, bV, ab, ac, bW, bX, dO, N, dP, bY, dQ, bZ, dR, aH int32
	var aI, dS, dT, ad, ae, aJ, dU, dV, dW, dX, b0, dY, aK, b1, b2, b3 int32
	var dZ, d0, d1, d2, d3, d4, aL, aM, d5, d6, d7, d8, h, b4, d9, ea int32
	var eb, b5, ec, b6, ed, ee, B, O, b7, b8, ef, eg, eh, ei, ej, ek int32
	var b9, el, ca, em, en, eo, ep, eq, cb, er, cc, es int32
	_ = dV
	aN = 0
	cd = m.G0
	b = cd - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 9355702
	ce = *(*int32)(unsafe.Add(a, _consts[82]))
	if ce != 0 {
		goto g
	}
	r = Fn11844(m, 0, l2, l3)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if cg == 1 {
		goto H
	}
	i = r
I:
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cl == 0 {
		goto J
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if cm != 0 {
		goto K
	}
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if cn != 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if af == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aR == 0 {
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if co == 1 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto d
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	if cp != 73 {
		goto d
	}
	aS = 8640633
	aT = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if base.I32_popcnt(aT) != 1 {
		g = aS
		goto b
	}
	aU = base.I32_ctz(aT)
	if 5 <= uint32(aU) {
		g = aS
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aU<<2)+uint32(_consts[96])))
	j = cq
	k = 9355702
M:
	s = 1
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if cC == s {
		goto N
	}
	f = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	if f != 0 {
		goto P
	}
	bx = 9355702
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	J = Fn11843(m, b+148, 0, 9232016, b+128)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if f == 0 {
		w = j
		x = J
		y = k
		q = s
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if by&64 != 0 {
		w = j
		x = J
		y = k
		q = s
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = dn - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		w = j
		x = J
		y = k
		q = s
		goto e
	}
	if by&128 != 0 {
		goto R
	}
	Fn9438(m, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	w = j
	x = J
	y = k
	q = s
e:
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if ds == 1 {
		goto S
	}
	K = 0
T:
	bD = 9355702
	if l0 != 0 {
		goto U
	}
	bH = bD
V:
	if q == 0 {
		goto h
	}
	bI = w - 1
W:
	Y = bI + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dz == 95 {
		bI = Y
		goto W
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if dB == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	dE = Fn11843(m, b+156, 0, 8562329, b+112)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	az = dE
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bK = 95
	bL = Fn27947(m, bJ, bK)
	a = m.M
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if dG == bK {
		goto Z
	}
	aA = 0
aa:
	if aA != 0 {
		goto ab
	}
	aC = bJ
ac:
	if az != 0 {
		goto ad
	}
ae:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	z = dL
	aa = bH
af:
	if base.B2i32(z == 0)|(q^1) != 0 {
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if dM&1 == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, _consts[98]))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if dN == 0 {
		goto h
	}
	bR = 9214043
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bS == 0 {
		goto ag
	}
	aE = z + 1
	A = bR
	aF = 6
	L = bS
ah:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if L != bT {
		ab = A
		ac = L
		goto l
	}
	if bT == 0 {
		ab = A
		ac = L
		goto l
	}
	if aF == 0 {
		ab = A
		ac = L
		goto l
	}
	aG = 1
	bU = A + aG
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bV != 0 {
		aE = aE + aG
		A = bU
		aF = aF - aG
		L = bV
		goto ah
	}
	ab = bU
	ac = 0
l:
	bW = ab
	bX = ac
ai:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if bX-dO == 0 {
		goto aj
	}
	N = Fn9494(m, z)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	bZ = 0
	dR = Fn27955(m, N)
	a = m.M
	aH = Fn27943(m, N, 35, dR+1)
	a = m.M
	if aH == 0 {
		ad = bZ
		ae = aa
		goto p
	}
	aI = Fn9494(m, aH)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if aI == 0 {
		ad = bZ
		ae = aa
		goto p
	}
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dT)
	ad = aI
	ae = aI
p:
	aJ = *(*int32)(unsafe.Add(a, _consts[99]))
	if aJ == 0 {
		goto q
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dU == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	dV = Fn11843(m, b+156, 0, 8559507, b+80)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn9438(m, N)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if dY != 1 {
		goto am
	}
	aK = b0
	b1 = ad
	b2 = ae
	b3 = aD
an:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = aK
	*(*int32)(unsafe.Add(a, uint32(b+36))) = i
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b2
	d0 = Fn11845(m, 0, 9051788, b+16)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aL = b1
	aM = d0
ao:
	if aL == 0 {
		h = aM
		goto r
	}
	Fn9438(m, aL)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h = aM
r:
	if K != 0 {
		goto ap
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn9438(m, ea)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b5 != 0 {
		goto aq
	}
ar:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if b6&64 != 0 {
		goto s
	}
	if b6&128 != 0 {
		goto as
	}
	Fn9438(m, i)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
s:
	ee = m.G0
	B = ee - 16
	m.G0 = B
	O = B + 12
	b7 = B + 8
	if base.I32_popcnt(l1) != 1 {
		goto i
	}
	b8 = base.I32_ctz(l1)
	if 14 < uint32(b8) {
		goto i
	}
	if int32(1)<<(uint(b8)%32)&30671 == 0 {
		goto i
	}
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if ef != 0 {
		goto at
	}
	ei = Fn10016(m)
	a = m.M
	if ei == 0 {
		goto i
	}
	ej = Fn10024(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = ej
	ek = Fn10025(m)
	a = m.M
	b9 = ek
au:
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9
	el = *(*int32)(unsafe.Add(a, uint32(O)))
	if el == 0 {
		goto t
	}
av:
	eo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn11858(m, l1, eo, ep, h)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.G0 = B + 16
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cb&64 != 0 {
		goto g
	}
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = er - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto g
	}
	if cb&128 != 0 {
		goto aw
	}
	Fn9438(m, h)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
g:
	m.G0 = b + 160
	return
a:
	return
H:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aO = Fn8923(m, r+16, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aP&64 != 0 {
		goto u
	}
	if aP&128 != 0 {
		goto ax
	}
	Fn9438(m, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
u:
	ck = *(*int32)(unsafe.Add(a, _consts[71]))
	if aO != 0 {
		goto ay
	}
	aQ = ck
az:
	i = aQ
	goto I
ax:
	Fn27978(m, r)
	a = m.M
	goto u
ay:
	aQ = aO
	goto az
b:
	bB = Fn27955(m, g)
	a = m.M
	dq = Fn9495(m, g, bB)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dq
	w = g
	x = bB
	y = 9355702
	q = aN
	goto e
J:
	g = 8623902
	goto b
K:
	g = 8640992
	goto b
L:
	g = 8623882
	goto b
v:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if dp&1 != 0 {
		goto aA
	}
	bA = 8640633
aB:
	g = bA
	goto b
d:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai == ah {
		al = ah
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aV == 1 {
		a1 = aj
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+24)))
	if cr&252 == 204 {
		goto aC
	}
	ak = aj
	aY = aV
aD:
	switch aY - 1 {
	case 0:
		a1 = ak
		goto x
	case 1:
		goto aE
	default:
		al = ah
	}
w:
	P = al
aF:
	if P == 0 {
		goto v
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cw == 0 {
		goto v
	}
	C = b + 152
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if am == 0 {
		goto aG
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a2 != 1 {
		goto aH
	}
	a8 = an
aI:
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if C != 0 {
		goto aJ
	}
aK:
	if ao == 0 {
		goto aL
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	D = cB + 16
j:
	j = P
	k = D
	goto M
x:
	cv = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	al = cv + 16
	goto w
aE:
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if aZ != 0 {
		goto aM
	}
	a0 = 8675452
aN:
	P = a0
	goto aF
aC:
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	ct = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(cs+ct<<2)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ak = aX
	aY = cu
	goto aD
aM:
	a0 = aZ + 16
	goto aN
y:
	ba = 9355702
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	D = ba
	goto j
aG:
	if C != 0 {
		goto y
	}
	D = 9355702
	goto j
aO:
	if C != 0 {
		goto y
	}
	D = 9355702
	goto j
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+24)))
	if cx&252 == 204 {
		goto aP
	}
	a5 = an
	a6 = a2
aQ:
	a7 = 1
	if uint32(a7) < uint32((a6-a7)&255) {
		goto aO
	}
	a8 = a5
	goto aI
aP:
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	cz = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(cy+cz<<2)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = a4
	a6 = cA
	goto aQ
aJ:
	if ao != 0 {
		goto aR
	}
	a9 = 9355702
aS:
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	goto aK
aR:
	a9 = 9158084
	goto aS
aL:
	D = 9355702
	goto j
N:
	cD = m.G0
	c = cD - 16
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bb == 0 {
		goto k
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cE == 1 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	if cF != 73 {
		goto k
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+25)))
	if cG == 1 {
		goto aT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bc = Q + cI
aU:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9994(m, bc, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap != 0 {
		goto aV
	}
	cT = *(*int32)(unsafe.Add(a, _consts[71]))
	p = cT
c:
	m.G0 = c + 16
	f = p
	goto O
k:
	S = 0
	Fn9800(m, c, S, S, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cV != 7 {
		ay = S
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if cW&4 != 0 {
		goto aW
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+(c0|G)<<2)))
	if bj == -1 {
		ar = G
		goto n
	}
	bk = bj
aX:
	T = bk + bi
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if c1 != G {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if c2 != 0 {
		goto A
	}
	U = T
B:
	if U == 0 {
		ay = S
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	c3 = m.G0
	n = c3 - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[36]))
	H = *(*int32)(unsafe.Add(a, uint32(c4)+32))
	as = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(as+(bn|c5)<<2)))
	if bo == -1 {
		goto aY
	}
	at = bo + as
	bp = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bp == H {
		av = at
		goto C
	}
	V = at
	W = bp
aZ:
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if c6 != bn {
		goto o
	}
	if W == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bq != c7 {
		goto o
	}
	c8 = Fn27942(m, W+16, H+16, bq)
	a = m.M
	if c8 == 0 {
		av = V
		goto C
	}
o:
	br = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if br == -1 {
		goto a0
	}
	au = br + as
	bs = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bs != H {
		V = au
		W = bs
		goto aZ
	}
	av = au
C:
	X = av
D:
	if X == 0 {
		goto E
	}
	Fn9993(m, X, n+8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aw == 0 {
		goto E
	}
	ax = 0
	da = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*uint8)(unsafe.Add(a, uint32(aw+da)+16)) = uint8(ax)
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e == ax {
		v = ax
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	db = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(db) <= uint32(o) {
		goto a1
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dc&64 != 0 {
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if dd != 1 {
		goto F
	}
	I = Fn9490(m, e, 1, o, 24)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	df = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = df & -513
	v = I
f:
	m.G0 = n + 16
	ay = v
z:
	Fn11796(m, c)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	p = ay
	goto c
aT:
	cH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bc = cH
	goto aU
aV:
	aq = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+cK)+16)) = uint8(aq)
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == aq {
		p = aq
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cL) <= uint32(l) {
		goto a2
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cM&64 != 0 {
		goto G
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if cN != 1 {
		goto G
	}
	E = Fn9490(m, d, 1, l, 24)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	cP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cP & -513
	p = E
	goto c
a2:
	p = d
	goto c
G:
	t = Fn9485(m, l&-8+24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(l) < uint32(bd) {
		goto a3
	}
	be = bd
a4:
	bf = be + 1
	if bf != 0 {
		goto a5
	}
a6:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cR&64 != 0 {
		p = t
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cS - 1
	p = t
	goto c
a3:
	be = l
	goto a4
a5:
	bg = 16
	base.MemoryCopy(m, t+bg, d+bg, bf)
	goto a6
n:
	U = ar
	goto B
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if uint32(G) < uint32(cX) {
		goto a7
	}
a8:
	U = 0
	goto B
a7:
	cY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bh = cY + 0
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if cZ != 0 {
		ar = bh
		goto n
	}
	goto a8
a9:
	ar = G
	goto n
A:
	bl = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bl != -1 {
		bk = bl
		goto aX
	}
	goto a9
E:
	dj = *(*int32)(unsafe.Add(a, _consts[71]))
	v = dj
	goto f
aY:
	X = 0
	goto D
a0:
	X = 0
	goto D
a1:
	v = e
	goto f
F:
	u = Fn9485(m, o&-8+24)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(o) < uint32(bt) {
		goto ba
	}
	bu = bt
bb:
	bv = bu + 1
	if bv != 0 {
		goto bc
	}
bd:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dh&64 != 0 {
		v = u
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = di - 1
	v = u
	goto f
ba:
	bu = o
	goto bb
bc:
	bw = 16
	base.MemoryCopy(m, u+bw, e+bw, bv)
	goto bd
P:
	bx = f + 16
	goto Q
R:
	Fn27978(m, f)
	a = m.M
	w = j
	x = J
	y = k
	q = s
	goto e
aA:
	bA = 8640971
	goto aB
S:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bC = Fn8923(m, dt, x)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn9438(m, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC + 16
	K = bC
	goto T
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d7 = Fn11845(m, 0, 9051699, b)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	h = d7
	goto r
U:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dx != 35 {
		z = l0
		aa = bD
		goto af
	}
	bE = 35
	bF = Fn27947(m, l0, bE)
	a = m.M
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dy == bE {
		goto be
	}
	bG = 0
bf:
	bH = bG
	goto V
be:
	bG = bF
	goto bf
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	dC = Fn11843(m, b+156, 0, 8562346, b+96)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	az = dC
	goto Y
Z:
	aA = bL
	goto aa
ab:
	bM = aA
bg:
	dH = 45
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dH)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bO = 95
	bP = Fn27947(m, bN, bO)
	a = m.M
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if dI == bO {
		goto bh
	}
	aB = 0
bi:
	if aB != 0 {
		bM = aB
		goto bg
	}
	aC = bN
	goto ac
bh:
	aB = bP
	goto bi
ad:
	Z = aC
bj:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(dK)
	bQ = Z + 1
	if uint32(bQ) < uint32(aC+az) {
		Z = bQ
		goto bj
	}
	goto ae
am:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = i
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	d3 = Fn11845(m, 0, 9051772, b+48)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aL = ad
	aM = d3
	goto ao
ag:
	bW = bR
	bX = 0
	goto ai
aj:
	aK = z
	b1 = 0
	b2 = aa
	b3 = 9355702
	goto an
ak:
	Fn9438(m, bY)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto al
ap:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if b4&64 != 0 {
		goto m
	}
	if b4&128 != 0 {
		goto bk
	}
	Fn9438(m, K)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto m
bk:
	Fn27978(m, K)
	a = m.M
	goto m
aq:
	Fn9438(m, b5)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto ar
as:
	Fn27978(m, i)
	a = m.M
	goto s
t:
	em = *(*int32)(unsafe.Add(a, _consts[36]))
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	*(*int32)(unsafe.Add(a, uint32(O))) = en
	goto av
i:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = ca
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	goto t
at:
	eg = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(O))) = eg
	eh = *(*int32)(unsafe.Add(a, _consts[103]))
	b9 = eh
	goto au
aw:
	Fn27978(m, h)
	a = m.M
	goto g
}
func Fn8923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a, h, i, e, f, j, k, g int32
	c = 0
	d = 1
	a = Fn7548(m, l0, l1, c, 2, c, d, d)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	e = 0
	f = 1
	j = Fn7548(m, l0, l1, e, 10, e, f, f)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = j
d:
	return g
a:
	return 0
c:
	i = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if i != 0 {
		g = a
		goto d
	}
	goto b
	goto b
}
func Fn8924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	Fn8922(m, l0, l1, l2, l3)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, gK, b, C, gL, cg, ch, au, gM, q, gN, U, gO, ci, aY, av int32
	var V, cj, aZ, ck, cl, a0, D, gP, cm, a1, cn, a2, aw, W, co, a3 int32
	var cp, cq, a4, E, gQ, cr, a5, gR, gS, gT, gU, a6, cs, gV, r, ct int32
	var gW, cu, u, gX, cv, cw, gY, gZ, g0, cx, g1, g2, cy, g3, g4, cz int32
	var g5, g6, g7, cA, cB, g8, cC, g9, ax, ha, a7, a8, cD, hb, X, hc int32
	var F, hd, Y, he, a9, ay, hf, hg, cE, Z, g, j, h, cF, cG, hh int32
	var aa, cH, hi, cI, cJ, cK, ba, ab, cL, bb, cM, cN, bc, G, hj, cO int32
	var f, cP, hk, hl, hm, hn, ho, hp, hq, bd, hr, hs, ht, hu, ac, cQ int32
	var be, cR, cS, bf, v, hv, k, hw, hx, hy, hz, cT, hA, hB, hC, cU int32
	var hD, l, n, cV, cW, hE, cX, hF, cY, hG, bg, az, hH, hI, cZ, ad int32
	var c0, c1, aA, hJ, bh, c2, hK, bi, ae, hL, bj, hM, hN, bk, hO, c3 int32
	var bl, c4, c5, c6, aB, c7, hP, hQ, c8, bm, c9, aC, hR, da, hS, hT int32
	var db, hU, bn, dc, hV, hW, dd, aD, de, hX, bo, hY, H, df, dg, hZ int32
	var af, h0, aE, h1, dh, bp, aF, ag, di, bq, dj, dk, br, I, h2, dl int32
	var p, dm, ah, i, h3, h4, dn, h5, h6, aG, do, dp, aH, dq, h7, dr int32
	var h8, bs, ds, dt, h9, du, bt, ia, ib, bu, ic, id, dv, aI, ie, ai int32
	var dw, dx, ig, ih, dy, dz, dA, ii, ij, dB, dC, ik, dD, aJ, bv, dE int32
	var il, dF, aK, im, in, bw, io, ip, iq, bx, dG, by, ir, is, it, dH int32
	var bz, dI, dJ, bA, iu, dK, bB, iv, iw, ix, iy, J, dL, dM, dN, bC int32
	var dO, iz, iA, dP, iB, dQ, dR, aj, dS, aL, dT, iC, iD, iE, iF, iG int32
	var dU, iH, dV, dW, ak, dX, aM, dY, iI, iJ, iK, iL, iM, dZ, iN, d0 int32
	var d1, al, d2, aN, d3, iO, iP, iQ, iR, iS, d4, iT, d5, d6, am, iU int32
	var bD, iV, iW, d7, d8, aO, aP, an, iX, bE, iY, d9, iZ, i0, ea, eb int32
	var ec, ed, ee, bF, i1, ef, c, i2, s, i3, eg, bG, eh, bH, i4, d int32
	var i5, i6, aQ, ei, ej, i7, i8, i9, ek, ja, ao, bI, jb, w, K, jc int32
	var jd, bJ, el, bK, em, en, eo, ep, bL, eq, er, es, et, eu, ev, ew int32
	var ex, ey, bM, L, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var ap, bN, eL, eM, je, eN, jf, eO, eP, bO, eQ, N, bP, eR, jg, eS int32
	var bQ, eT, jh, eU, bR, eV, O, eW, eX, ji, eY, eZ, e0, e1, jj, x int32
	var e2, e3, e4, jk, jl, jm, jn, aq, bS, jo, y, P, jp, jq, bT, e5 int32
	var bU, e6, e7, e8, e9, bV, fa, fb, fc, fd, fe, ff, fg, fh, fi, bW int32
	var Q, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, ar, bX, fv int32
	var fw, jr, fx, js, fy, fz, bY, fA, R, bZ, fB, jt, fC, b0, fD, ju int32
	var fE, b1, fF, S, fG, fH, jv, fI, fJ, fK, fL, jw, z, fM, b2, jx int32
	var jy, jz, jA, fN, fO, fP, jB, jC, fQ, fR, fS, jD, t, jE, fT, fU int32
	var jF, jG, jH, fV, jI, jJ, fW, fX, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var fY, fZ, jS, jT, f0, f1, f2, e, jU, f3, f4, jV, jW, jX, f5, jY int32
	var jZ, f6, f7, f8, j0, j1, j2, j3, j4, j5, j6, j7, f9, ga, j8, j9 int32
	var gb, ka, gc, as, gd, ge, gf, gg, aR, T, gh, kb, aS, aT, gi, kc int32
	var kd, ke, b3, gj, b4, gk, kf, gl, gm, gn, aU, kg, b5, gp, kh, at int32
	var gq, ki, o, gr, kj, gs, A, gt, kk, kl, b6, b7, km, gu, b8, gv int32
	var aV, aW, kn, gw, ko, kp, gx, b9, gy, ca, aX, kq, cb, kr, ks, kt int32
	var ku, gz, gA, gB, gC, cc, gD, gE, gF, kv, kw, cd, gG, kx, gH, ky int32
	var kz, ce, gI, kA int32
	var gJ, cf, kB int64
	_, _ = gO, kk
	B = 0
	gK = m.G0
	b = gK - 32
	m.G0 = b
	C = Fn9477(m, 65536)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = C + 65536
	*(*int32)(unsafe.Add(a, uint32(C))) = C + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	ch = 96
	if l1&ch == ch {
		goto J
	}
	Fn9413(m, l0, 7286, b+12)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if l1&2048 == 0 {
		goto e
	}
	Fn9413(m, l0, 7287, b+12)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
e:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if gm != 0 {
		goto K
	}
L:
	gC = *(*int32)(unsafe.Add(a, _consts[104]))
	if 0 < gC {
		goto M
	}
N:
	if l1&64 == 0 {
		goto q
	}
	if l2&131072 == 0 {
		goto q
	}
	Fn9413(m, l0, 7289, 0)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
q:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gH != 0 {
		goto O
	}
r:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = kz
P:
	gI = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	Fn9438(m, ce)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if gI != 0 {
		ce = gI
		goto P
	}
	m.G0 = b + 32
	return
a:
	return
Q:
	if by == 0 {
		goto e
	}
	it = *(*int32)(unsafe.Add(a, _consts[105]))
	dH = 0
	bz = dH
	dI = dH
	dJ = by
	bA = it
R:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(iu+bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(dK+bA<<2+132)))
	if bB != 0 {
		goto S
	}
	J = dJ
	dL = bA
T:
	dM = dI + 1
	if uint32(dM) < uint32(J) {
		bz = bz + 4
		dI = dM
		dJ = J
		bA = dL
		goto R
	}
	if l2&64 == 0 {
		aj = J
		goto s
	}
	if J == 0 {
		aj = J
		goto s
	}
	dN = 0
	bC = dN
	dO = dN
U:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+bC)))
	dP = 0
	Fn9370(m, iA, dP, 9166154, dP)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	dQ = dO + 1
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dQ) < uint32(dR) {
		bC = bC + 4
		dO = dQ
		goto U
	}
	aj = dR
s:
	if l1&256 == 0 {
		ak = aj
		goto t
	}
	if aj == 0 {
		ak = aj
		goto t
	}
	dS = 0
	aL = dS
	dT = dS
V:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+aL)))
	Fn9331(m, iD, b+12)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if l2&256 != 0 {
		goto W
	}
X:
	dV = dT + 1
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dV) < uint32(dW) {
		aL = aL + 4
		dT = dV
		goto V
	}
	ak = dW
t:
	if l1&1024 == 0 {
		al = ak
		goto u
	}
	if ak == 0 {
		al = ak
		goto u
	}
	dX = 0
	aM = dX
	dY = dX
Y:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+aM)))
	Fn9317(m, iJ, b+12)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if l2&1024 != 0 {
		goto Z
	}
aa:
	d0 = dY + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d0) < uint32(d1) {
		aM = aM + 4
		dY = d0
		goto Y
	}
	al = d1
u:
	if l1&4096 == 0 {
		am = al
		goto v
	}
	if al == 0 {
		am = al
		goto v
	}
	d2 = 0
	aN = d2
	d3 = d2
ab:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(iO+aN)))
	Fn9319(m, iP)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if l2&4096 != 0 {
		goto ac
	}
ad:
	d5 = d3 + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d5) < uint32(d6) {
		aN = aN + 4
		d3 = d5
		goto ab
	}
	am = d6
v:
	if l1&2048 != 0 {
		goto ae
	}
	if am == 0 {
		goto e
	}
af:
	bF = B
ag:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = 2
	c = *(*int32)(unsafe.Add(a, uint32(i1+bF<<(uint(ef)%32))))
	i2 = *(*int32)(unsafe.Add(a, _consts[105]))
	s = *(*int32)(unsafe.Add(a, uint32(c+i2<<(uint(ef)%32)+132)))
	if s == 0 {
		goto w
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if i3 == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eg != 0 {
		goto ah
	}
ai:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jS | 33554432
	jT = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if jT == 0 {
		goto x
	}
	gb = 7288
aj:
	Fn11618(m, c, gb)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
x:
	gc = bF + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(gc) < uint32(as) {
		bF = gc
		goto ag
	}
	if as == 0 {
		goto e
	}
	gd = as & 3
	ge = *(*int32)(unsafe.Add(a, _consts[105]))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gg = 0
	if 4 <= uint32(as) {
		goto ak
	}
	gj = gg
al:
	b4 = gf + gj<<2
	gk = gd
am:
	kf = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(kf+ge<<2+132))) = 0
	gl = gk - 1
	if gl != 0 {
		b4 = b4 + 4
		gk = gl
		goto am
	}
	goto e
J:
	au = b + 12
	gM = m.G0
	q = gM - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9413(m, l0, 7280, b)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	gO = base.B2i32(uint32(U) < 1073741824)
	if uint32(U) < 1073741824 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(q))) = 4
	Fn11865(m, 1, 9228332, q)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gU = *(*int32)(unsafe.Add(a, uint32(b)))
	if gU != 0 {
		goto ap
	}
aq:
	ax = b + 12
	ha = *(*int32)(unsafe.Add(a, uint32(b)))
	if ha != 0 {
		goto ar
	}
as:
	cY = m.G0
	hG = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = hG + 31
	az = int32(uint32(bg)>>3) & 536870908
	if 262176 <= uint32(bg) {
		goto at
	}
	cZ = cY - (az+15)&1073741808
	m.G0 = cZ
	ad = cZ
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c0 != 0 {
		goto av
	}
aw:
	if 262175 < uint32(bg) {
		goto ax
	}
ay:
	m.G0 = cY
	hW = *(*int32)(unsafe.Add(a, uint32(b)))
	if hW == 0 {
		goto e
	}
	dd = 0
	aD = dd
	de = dd
az:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(hX+aD)))
	hY = *(*int32)(unsafe.Add(a, _consts[105]))
	H = *(*int32)(unsafe.Add(a, uint32(bo+hY<<2+132)))
	if H == 0 {
		goto y
	}
	df = b + 12
	dg = 0
	hZ = m.G0
	af = hZ - 16
	m.G0 = af
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if h0 == dg {
		bt = dg
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	h1 = base.B2i32(uint32(aE) < 1073741824)
	if h1 == 0 {
		goto aA
	}
	if uint32(aE) < 1073741824 {
		goto aB
	}
	dh = 1073741824
aC:
	bp = dh << 2
	aF = (bp + 4) & -8
	ag = *(*int32)(unsafe.Add(a, uint32(df)))
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(aF) <= uint32(di-bq) {
		goto aD
	}
	dj = aF + 16
	dk = di - ag
	if uint32(dk) < uint32(dj) {
		goto aE
	}
	br = dk
aF:
	I = Fn9485(m, br)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(df))) = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = br + I
	dl = I + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = dl + aF
	p = dl
aG:
	if bp != 0 {
		goto aH
	}
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if dm == 0 {
		bt = p
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	i = dm
aJ:
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h4 = base.I32_div_s(h3-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h4))) = i
	dn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dn != 0 {
		goto aK
	}
aL:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if h6 != 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aG == 0 {
		goto k
	}
	do = 0
	if aG != 1 {
		goto aM
	}
	ds = do
aN:
	dt = *(*int32)(unsafe.Add(a, uint32(i+36+ds<<2)))
	if dt == 0 {
		goto k
	}
	h9 = base.I32_div_s(dt-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h9))) = i
k:
	du = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if du != 0 {
		i = du
		goto aJ
	}
	bt = p
z:
	m.G0 = af + 16
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = bt
	ib = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(ib+aD)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+5)))
	if ic&32 == 0 {
		goto y
	}
	id = m.G0
	dv = 16
	aI = id - dv
	m.G0 = aI
	ie = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	kB = *(*int64)(unsafe.Add(a, uint32(ie-dv)))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = kB
	ai = H + 68
	dw = H + 88
	dx = Fn9378(m, l0, aI+8, dw)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if ih&16781312 == 4096 {
		goto aO
	}
	dz = 2
	dA = dx
aP:
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	ij = ii&252 | dz
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(ij)
	m.G0 = aI + 16
y:
	dB = de + 1
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dB) < uint32(dC) {
		aD = aD + 4
		de = dB
		goto az
	}
	if dC == 0 {
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, _consts[105]))
	dD = 0
	aJ = dD
	bv = ik
	dE = dD
aQ:
	il = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(il+aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(dF+bv<<2+132)))
	if aK == 0 {
		bx = bv
		goto A
	}
	im = Fn9321(m, dF, b+12, aK+8)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[105]))
	if im == 0 {
		goto aR
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(ip+aJ)))
	*(*int32)(unsafe.Add(a, uint32(iq+bw<<2+132))) = 0
	bx = bw
A:
	dG = dE + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(dG) < uint32(by) {
		aJ = aJ + 4
		bv = bx
		dE = dG
		goto aQ
	}
	goto Q
aS:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 92
	Fn11865(m, 1, 9228332, q+16)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if uint32(U) < 1073741824 {
		goto aT
	}
	ci = 1073741824
aU:
	aY = ci << 2
	av = (aY + 4) & -8
	V = *(*int32)(unsafe.Add(a, uint32(au)))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(av) <= uint32(cj-aZ) {
		goto aV
	}
	ck = av + 16
	cl = cj - V
	if uint32(cl) < uint32(ck) {
		goto aW
	}
	a0 = cl
aX:
	D = Fn9485(m, a0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(au))) = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a0 + D
	cm = D + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = cm + av
	a1 = cm
aY:
	if aY != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	gJ = base.I64_extend_i32_u(cn) * 92
	if base.I32_wrap_i64(int64(uint64(gJ)>>32)) != 0 {
		goto aS
	}
	a2 = base.I32_wrap_i64(gJ)
	aw = (a2 + 4) & -8
	W = *(*int32)(unsafe.Add(a, uint32(au)))
	co = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(aw) <= uint32(co-a3) {
		goto a1
	}
	cp = aw + 16
	cq = co - W
	if uint32(cq) < uint32(cp) {
		goto a2
	}
	a4 = cq
a3:
	E = Fn9485(m, a4)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(au))) = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a4 + E
	cr = E + 16
	*(*int32)(unsafe.Add(a, uint32(E))) = cr + aw
	a5 = cr
a4:
	if a2 != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn9413(m, l0, 7281, b)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.G0 = q + 32
	goto ao
aT:
	ci = U
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ + av
	a1 = aZ
	goto aY
aW:
	a0 = ck
	goto aX
aZ:
	base.MemoryFill(m, a1, int32(0), aY)
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + aw
	a5 = a3
	goto a4
a2:
	a4 = cp
	goto a3
a5:
	base.MemoryFill(m, a5, int32(0), a2)
	goto a6
ap:
	a6 = B
a7:
	cs = a6 << 2
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(cs+gV)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if ct == 0 {
		goto a8
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)+68))
	u = cu
a9:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(u+25))))
	if gX == 1 {
		goto ba
	}
bb:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+26))))
	if g0 == 1 {
		goto bc
	}
bd:
	cy = u + 27
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	g4 = g3 & 15
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(g4)
	cz = u + 28
	if uint32(cz) < uint32(cu+ct*28) {
		u = cz
		goto a9
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+cs)))
	cA = g5
	cB = g7
be:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cA & -33554433
	Fn9416(m, cB, b+12)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	cC = a6 + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cC) < uint32(g9) {
		a6 = cC
		goto a7
	}
	goto aq
a8:
	gW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = gW
	cB = r
	goto be
ba:
	cv = 4
	cw = u + cv
	gY = *(*int32)(unsafe.Add(a, uint32(cw)))
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+124))
	*(*int32)(unsafe.Add(a, uint32(cw))) = (gY - gZ) >> (uint(cv) % 32)
	goto bb
bc:
	cx = u + 8
	g1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+124))
	*(*int32)(unsafe.Add(a, uint32(cx))) = (g1 - g2) >> 4
	goto bd
ar:
	a7 = B
	a8 = B
	cD = B
bf:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(hb+a7)))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = hc + a8
	hd = m.G0
	Y = hd - 16
	m.G0 = Y
	he = *(*int32)(unsafe.Add(a, uint32(X)+68))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+64))
	ay = a9 << 2
	if 32769 <= uint32(ay) {
		goto bg
	}
	cE = Y - (ay+15)&-16
	m.G0 = cE
	Z = cE
bh:
	if a9 == 0 {
		goto B
	}
	g = 0
	j = he
	h = 0
	cF = a9 * 28
bi:
	cG = j + 24
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	switch hh - 50 {
	case 0, 15, 16, 17, 56, 66, 67, 70, 135, 163:
		goto bj
	default:
		l = g
		n = h
	case 9, 18, 19, 68, 78:
		goto bk
	case 10, 79, 80, 81, 152, 162:
		goto bl
	case 11, 62, 63, 159:
		goto bm
	case 69, 115:
		goto bn
	case 154, 155, 156, 157:
		goto bo
	}
b:
	cV = 28
	cW = cF - cV
	if cW != 0 {
		g = l
		j = j + cV
		h = n
		cF = cW
		goto bi
	}
	if uint32(ay) < 32769 {
		goto B
	}
	Fn9438(m, Z)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
B:
	m.G0 = Y + 16
	cX = cD + 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cX) < uint32(hF) {
		a7 = a7 + 4
		a8 = a8 + 92
		cD = cX
		goto bf
	}
	goto as
bg:
	hf = Fn9485(m, ay)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	Z = hf
	goto bh
bn:
	if g == 0 {
		goto bp
	}
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(hD)
	l = g
	n = h
	goto b
bj:
	if g == 0 {
		goto bq
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(j+26))))
	if hB == 1 {
		goto br
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(g+(cU-base.B2i32(cU != 0))<<2)+36)) = j
	l = g
	n = h
	goto b
bl:
	hz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hz | 2
	if g != 0 {
		goto bs
	}
bt:
	cT = h - 1
	hA = *(*int32)(unsafe.Add(a, uint32(Z+cT<<2)))
	l = hA
	n = cT
	goto b
bo:
	hs = *(*int32)(unsafe.Add(a, _consts[13]))
	ht = *(*int32)(unsafe.Add(a, uint32(j+16)))
	hu = *(*int32)(unsafe.Add(a, uint32(hs+ht<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(ax)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 40 <= uint32(cQ-be) {
		goto bu
	}
	cR = 56
	cS = cQ - ac
	if uint32(cS) <= uint32(cR) {
		goto bv
	}
	bf = cS
bw:
	v = Fn9485(m, bf)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ax))) = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = v + bf
	*(*int32)(unsafe.Add(a, uint32(v))) = v + 56
	k = v + 16
bx:
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cf
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hu
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(hw)
	hx = *(*int32)(unsafe.Add(a, uint32(F)+60))
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = hx
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = hy - 204
	l = g
	n = h
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(Z+h<<2))) = g
	l = 0
	n = h + 1
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(Z+h<<2))) = g
	aa = Fn9412(m, l0, X, j, Y+15)
	a = m.M
	if aa == 0 {
		goto by
	}
	cH = j + 16
	hi = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = hi << 2
	cJ = cI + 36
	cK = cI & -8
	ba = cK + 40
	ab = *(*int32)(unsafe.Add(a, uint32(ax)))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ba) <= uint32(cL-bb) {
		goto bz
	}
	cM = cK + 56
	cN = cL - ab
	if uint32(cN) < uint32(cM) {
		goto bA
	}
	bc = cN
bB:
	G = Fn9485(m, bc)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ax))) = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bc + G
	cO = G + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = cO + ba
	f = cO
bC:
	if cJ != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(cP)
	hk = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(F)+60))
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = hl
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+15)))
	*(*uint8)(unsafe.Add(a, uint32(f)+27)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if hn == 1 {
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ho != hp {
		goto m
	}
	hq = *(*int32)(unsafe.Add(a, _consts[105]))
	bd = *(*int32)(unsafe.Add(a, uint32(aa+hq<<2+132)))
	if bd == 0 {
		goto m
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hr
	*(*int32)(unsafe.Add(a, uint32(bd)+56)) = f
	l = f
	n = h + 1
	goto b
by:
	l = 0
	n = h + 1
	goto b
bz:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + ba
	f = bb
	goto bC
bA:
	bc = cM
	goto bB
bD:
	base.MemoryFill(m, f, int32(0), cJ)
	goto bE
m:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	l = f
	n = h + 1
	goto b
bu:
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 40
	k = be
	goto bx
bv:
	bf = cR
	goto bw
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	goto bt
bq:
	l = 0
	n = h
	goto b
br:
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+26)) = uint8(hC)
	l = g
	n = h
	goto b
bp:
	l = 0
	n = h
	goto b
at:
	hH = Fn9485(m, az)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ad = hH
	goto au
av:
	c1 = c0
	aA = 0
bF:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = hJ + aA*92
	c2 = *(*int32)(unsafe.Add(a, uint32(bh)+56))
	if c2 != 0 {
		goto bG
	}
	bn = c1
bH:
	dc = aA + 1
	if uint32(dc) < uint32(bn) {
		c1 = bn
		aA = dc
		goto bF
	}
	goto aw
bG:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(hK+aA<<2)))
	ae = c2
bI:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+27)))
	if hL != 0 {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bi == bj {
		goto bJ
	}
	if az != 0 {
		goto bK
	}
bL:
	hM = m.G0
	m.G0 = hM - 32
	hN = m.G0
	if hN < 0 {
		goto bM
	}
	if bi == bj {
		aC = 1
		goto n
	}
	bk = 0
	hO = *(*int32)(unsafe.Add(a, _consts[105]))
	c3 = *(*int32)(unsafe.Add(a, uint32(bj+hO<<2+132)))
	bl = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = ad + int32(uint32(bl)>>3)&536870908
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if int32(uint32(c5)>>(uint(bl)%32))&1 != 0 {
		aC = bk
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = int32(int64(int32(1)<<(uint(bl)%32)) | int64(c5))
	c6 = *(*int32)(unsafe.Add(a, uint32(c3)+56))
	if c6 == 0 {
		aC = bk
		goto n
	}
	aB = c6
	c7 = bk
bN:
	hP = *(*int32)(unsafe.Add(a, uint32(aB)))
	hQ = Fn9357(m, bi, hP, ad)
	a = m.M
	if hQ != 0 {
		goto bO
	}
	bm = c7
bP:
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if c9 != 0 {
		aB = c9
		c7 = bm
		goto bN
	}
	aC = bm
n:
	hR = m.G0
	m.G0 = hR + 32
	if aC == 0 {
		goto C
	}
	da = 640
bQ:
	hS = 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+24)) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = hT | da
C:
	db = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if db != 0 {
		ae = db
		goto bI
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = hU
	goto bH
bJ:
	da = 384
	goto bQ
bK:
	base.MemoryFill(m, ad, int32(0), az)
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+24)) = uint8(c8)
	bm = c8
	goto bP
ax:
	Fn9438(m, ad)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(af))) = aE
	Fn11865(m, 1, 9228332, af)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dh = aE
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + aF
	p = bq
	goto aG
aE:
	br = dj
	goto aF
aH:
	base.MemoryFill(m, p, int32(0), bp)
	goto aI
aK:
	h5 = base.I32_div_s(dn-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h5))) = i
	goto aL
aM:
	dp = do
	aH = i + 40
bR:
	dq = *(*int32)(unsafe.Add(a, uint32(aH-4)))
	if dq != 0 {
		goto bS
	}
bT:
	dr = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dr != 0 {
		goto bU
	}
bV:
	bs = dp + 2
	if aG&-2 != bs {
		dp = bs
		aH = aH + 8
		goto bR
	}
	if aG&1 == 0 {
		goto k
	}
	ds = bs
	goto aN
bS:
	h7 = base.I32_div_s(dq-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h7))) = i
	goto bT
bU:
	h8 = base.I32_div_s(dr-ah, int32(7))
	*(*int32)(unsafe.Add(a, uint32(p+h8))) = i
	goto bV
aO:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy
	dz = dy
	dA = dx | 1024
	goto aP
aR:
	io = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = io
	bx = bw
	goto A
S:
	iv = *(*int32)(unsafe.Add(a, uint32(bB)+64))
	Fn9322(m, dK, b+12, bB+8, iv)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, _consts[105]))
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	J = iy
	dL = ix
	goto T
W:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+aL)))
	dU = 0
	Fn9370(m, iG, dU, 9159612, dU)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto X
Z:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL+aM)))
	dZ = 0
	Fn9370(m, iM, dZ, 9203787, dZ)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto aa
ac:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(iR+aN)))
	d4 = 0
	Fn9370(m, iS, d4, 9187158, d4)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto ad
ae:
	if am == 0 {
		goto e
	}
	iU = *(*int32)(unsafe.Add(a, _consts[105]))
	bD = B
bW:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV+bD<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(iW+iU<<2+132)))
	if d7 == 0 {
		goto D
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+60))
	if d8 == 0 {
		goto D
	}
	aO = d8
bX:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if an == 0 {
		goto o
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+24)))
	if iX != 61 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(an)+44))
	d9 = bE + iY + 3
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if iZ != 1 {
		goto bY
	}
	ec = d9
bZ:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ec << 4
o:
	ed = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if ed != 0 {
		aO = ed
		goto bX
	}
D:
	ee = bD + 1
	if ee != am {
		bD = ee
		goto bW
	}
	goto af
bY:
	i0 = *(*int32)(unsafe.Add(a, uint32(an)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if uint32(ea) < uint32(bE) {
		goto b0
	}
	eb = bE
b1:
	ec = i0 + d9 - eb
	goto bZ
b0:
	eb = ea
	goto b1
w:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if f0 != 0 {
		goto b2
	}
b3:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j8 | 33554432
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if j9 == 0 {
		goto x
	}
	gb = 0
	goto aj
ah:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eh = bG + eg*28
	bH = 0
b4:
	i4 = *(*int32)(unsafe.Add(a, uint32(s)+44))
	d = bH + bG
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i6 = base.I32_div_s(d-i5, int32(28))
	aQ = i4 + i6*36
	ei = d + 25
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	switch ej {
	case 0:
		e2 = ej
		goto b5
	case 1:
		goto b6
	default:
	}
	eZ = -486539265
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if e0 == 0 {
		x = eZ
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if e1 < 0 {
		x = eZ
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e0+e1*24)))
	x = jj
g:
	e2 = x & 552599551
b5:
	e3 = d + 26
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	switch e4 {
	case 0:
		fM = e4
		goto b7
	case 1:
		goto b8
	default:
	}
	fJ = -486539265
	fK = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if fK == 0 {
		z = fJ
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if fL < 0 {
		z = fJ
		goto h
	}
	jw = *(*int32)(unsafe.Add(a, uint32(fK+fL*24)))
	z = jw
h:
	fM = z & 552599551
b7:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	if uint32((b2-34)&255) <= 3 {
		goto b9
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	if jC == 0 {
		goto ca
	}
	fQ = 552599551
	fR = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if fR == 0 {
		t = fQ
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if fS < 0 {
		t = fQ
		goto f
	}
	jD = *(*int32)(unsafe.Add(a, uint32(fR+fS*24)))
	t = jD & 552599551
f:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if jE == 1 {
		goto cb
	}
cc:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if jH == 1 {
		goto cd
	}
ce:
	switch b2 - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		goto cf
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto c
	default:
	}
	fW = b2 - 180
	if 16 < uint32(fW) {
		goto c
	}
	if int32(1)<<(uint(fW)%32)&82433 == 0 {
		goto c
	}
cf:
	fX = d + 27
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	if jK&2 == 0 {
		goto c
	}
	if uint32(eh) <= uint32(d+28) {
		goto c
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(d+52))))
	switch jL - 43 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
c:
	Fn11171(m, d, e2, fM, t)
	a = m.M
	fZ = bH + 28
	if uint32(bG+fZ) < uint32(eh) {
		bH = fZ
		goto b4
	}
	goto ai
b6:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if i7&2 != 0 {
		goto ci
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ek = 4
	ja = *(*int32)(unsafe.Add(a, uint32(d+ek)))
	ao = i9 + ja<<(uint(ek)%32)
cj:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	switch bI - 7 {
	case 0:
		goto ck
	default:
	case 4:
		x = -521143298
		goto g
	}
	eX = int32(1) << (uint(bI) % 32)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if ji != 0 {
		x = eX
		goto g
	}
	if bI == 6 {
		goto cl
	}
	eY = eX
cm:
	x = eY
	goto g
ck:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+9)))
	if jb != 0 {
		goto cn
	}
	w = -2147483520
co:
	K = *(*int32)(unsafe.Add(a, uint32(ao)))
	jc = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if jc == 0 {
		goto cp
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if jd&4 != 0 {
		goto cq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if eK == 0 {
		O = w
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)+16))
	bN = 24
	eL = eK * bN
	eM = eL - bN
	je = base.I32_div_u_s(eM, bN)
	if je&1 != 0 {
		goto cr
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if eN != 0 {
		goto cs
	}
	eP = w
ct:
	bO = eP
	eQ = ap + 24
cu:
	if uint32(eM) < 24 {
		O = bO
		goto i
	}
	N = eQ
	bP = bO
cv:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(N+8))))
	if eR != 0 {
		goto cw
	}
	bQ = bP
cx:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(N+32))))
	if eT != 0 {
		goto cy
	}
	bR = bQ
cz:
	eV = N + 48
	if eV != ap+eL {
		N = eV
		bP = bR
		goto cv
	}
	O = bR
i:
	eW = O
cA:
	x = eW
	goto g
ci:
	i8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ao = i8
	goto cj
cn:
	w = -1073741696
	goto co
cp:
	eW = w | 536870912
	goto cA
cq:
	bJ = w | 2097152
	el = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if el == 0 {
		O = bJ
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)+16))
	em = 4
	en = el << (uint(em) % 32)
	eo = en - 16
	ep = (int32(uint32(eo)>>(uint(em)%32)) + 1) & 3
	if ep == 0 {
		goto cB
	}
	bL = bK
	eq = ep << 4
	er = bJ
cC:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bL+8))))
	if es != 0 {
		goto cD
	}
	et = 0
cE:
	eu = et | er
	ev = 16
	ew = bL + ev
	ex = eq - ev
	if ex != 0 {
		bL = ew
		eq = ex
		er = eu
		goto cC
	}
	ey = ew
	bM = eu
cF:
	if uint32(eo) < 48 {
		O = bM
		goto i
	}
	L = ey
	ez = bM
cG:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(L+56))))
	if eA != 0 {
		goto cH
	}
	eB = 0
cI:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(L+40))))
	if eC != 0 {
		goto cJ
	}
	eD = 0
cK:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(L+24))))
	if eE != 0 {
		goto cL
	}
	eF = 0
cM:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(L+8))))
	if eG != 0 {
		goto cN
	}
	eH = 0
cO:
	eI = eB | (eD | (eF | (eH | ez)))
	eJ = L - -64
	if eJ != bK+en {
		L = eJ
		ez = eI
		goto cG
	}
	O = eI
	goto i
cB:
	ey = bK
	bM = bJ
	goto cF
cD:
	et = int32(1024) << (uint(es) % 32)
	goto cE
cH:
	eB = int32(1024) << (uint(eA) % 32)
	goto cI
cJ:
	eD = int32(1024) << (uint(eC) % 32)
	goto cK
cL:
	eF = int32(1024) << (uint(eE) % 32)
	goto cM
cN:
	eH = int32(1024) << (uint(eG) % 32)
	goto cO
cr:
	bO = w
	eQ = ap
	goto cu
cs:
	jf = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if jf != 0 {
		goto cP
	}
	eO = 4194304
cQ:
	eP = int32(int64(int32(1024)<<(uint(eN)%32))|int64(eO)) | w
	goto ct
cP:
	eO = 8388608
	goto cQ
cw:
	jg = *(*int32)(unsafe.Add(a, uint32(N+20)))
	if jg != 0 {
		goto cR
	}
	eS = 4194304
cS:
	bQ = int32(int64(int32(1024)<<(uint(eR)%32))|int64(eS)) | bP
	goto cx
cR:
	eS = 8388608
	goto cS
cy:
	jh = *(*int32)(unsafe.Add(a, uint32(N+44)))
	if jh != 0 {
		goto cT
	}
	eU = 4194304
cU:
	bR = int32(int64(int32(1024)<<(uint(eT)%32))|int64(eU)) | bQ
	goto cz
cT:
	eU = 8388608
	goto cU
cl:
	eY = -2147483584
	goto cm
b8:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if jk&2 != 0 {
		goto cV
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jn = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aq = jm + jn<<4
cW:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	switch bS - 7 {
	case 0:
		goto cX
	default:
	case 4:
		z = -521143298
		goto h
	}
	fH = int32(1) << (uint(bS) % 32)
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if jv != 0 {
		z = fH
		goto h
	}
	if bS == 6 {
		goto cY
	}
	fI = fH
cZ:
	z = fI
	goto h
cX:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if jo != 0 {
		goto c0
	}
	y = -2147483520
c1:
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if jp == 0 {
		goto c2
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if jq&4 != 0 {
		goto c3
	}
	fu = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if fu == 0 {
		S = y
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bX = 24
	fv = fu * bX
	fw = fv - bX
	jr = base.I32_div_u_s(fw, bX)
	if jr&1 != 0 {
		goto c4
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if fx != 0 {
		goto c5
	}
	fz = y
c6:
	bY = fz
	fA = ar + 24
c7:
	if uint32(fw) < 24 {
		S = bY
		goto j
	}
	R = fA
	bZ = bY
c8:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if fB != 0 {
		goto c9
	}
	b0 = bZ
da:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(R+32))))
	if fD != 0 {
		goto db
	}
	b1 = b0
dc:
	fF = R + 48
	if fF != ar+fv {
		R = fF
		bZ = b1
		goto c8
	}
	S = b1
j:
	fG = S
dd:
	z = fG
	goto h
cV:
	jl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aq = jl
	goto cW
c0:
	y = -1073741696
	goto c1
c2:
	fG = y | 536870912
	goto dd
c3:
	bT = y | 2097152
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if e5 == 0 {
		S = bT
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)+16))
	e6 = 4
	e7 = e5 << (uint(e6) % 32)
	e8 = e7 - 16
	e9 = (int32(uint32(e8)>>(uint(e6)%32)) + 1) & 3
	if e9 == 0 {
		goto de
	}
	bV = bU
	fa = e9 << 4
	fb = bT
df:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bV+8))))
	if fc != 0 {
		goto dg
	}
	fd = 0
dh:
	fe = fd | fb
	ff = 16
	fg = bV + ff
	fh = fa - ff
	if fh != 0 {
		bV = fg
		fa = fh
		fb = fe
		goto df
	}
	fi = fg
	bW = fe
di:
	if uint32(e8) < 48 {
		S = bW
		goto j
	}
	Q = fi
	fj = bW
dj:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(Q+56))))
	if fk != 0 {
		goto dk
	}
	fl = 0
dl:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(Q+40))))
	if fm != 0 {
		goto dm
	}
	fn = 0
dn:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(Q+24))))
	if fo != 0 {
		goto do
	}
	fp = 0
dp:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(Q+8))))
	if fq != 0 {
		goto dq
	}
	fr = 0
dr:
	fs = fl | (fn | (fp | (fr | fj)))
	ft = Q - -64
	if ft != bU+e7 {
		Q = ft
		fj = fs
		goto dj
	}
	S = fs
	goto j
de:
	fi = bU
	bW = bT
	goto di
dg:
	fd = int32(1024) << (uint(fc) % 32)
	goto dh
dk:
	fl = int32(1024) << (uint(fk) % 32)
	goto dl
dm:
	fn = int32(1024) << (uint(fm) % 32)
	goto dn
do:
	fp = int32(1024) << (uint(fo) % 32)
	goto dp
dq:
	fr = int32(1024) << (uint(fq) % 32)
	goto dr
c4:
	bY = y
	fA = ar
	goto c7
c5:
	js = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if js != 0 {
		goto ds
	}
	fy = 4194304
dt:
	fz = int32(int64(int32(1024)<<(uint(fx)%32))|int64(fy)) | y
	goto c6
ds:
	fy = 8388608
	goto dt
c9:
	jt = *(*int32)(unsafe.Add(a, uint32(R+20)))
	if jt != 0 {
		goto du
	}
	fC = 4194304
dv:
	b0 = int32(int64(int32(1024)<<(uint(fB)%32))|int64(fC)) | bZ
	goto da
du:
	fC = 8388608
	goto dv
db:
	ju = *(*int32)(unsafe.Add(a, uint32(R+44)))
	if ju != 0 {
		goto dw
	}
	fE = 4194304
dx:
	b1 = int32(int64(int32(1024)<<(uint(fD)%32))|int64(fE)) | b0
	goto dc
dw:
	fE = 8388608
	goto dx
cY:
	fI = -2147483584
	goto cZ
b9:
	jx = *(*int32)(unsafe.Add(a, uint32(s)+44))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jz = base.I32_div_s(d-jy, int32(28))
	jA = *(*int32)(unsafe.Add(a, uint32(jx+jz*36)+12))
	if jA < 0 {
		goto dy
	}
	fN = 552599551
	fO = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if fO == 0 {
		t = fN
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if fP < 0 {
		t = fN
		goto f
	}
	jB = *(*int32)(unsafe.Add(a, uint32(fO+fP*24)))
	t = jB & 552599551
	goto f
dy:
	t = 1022
	goto f
ca:
	t = 0
	goto f
cb:
	fT = 4
	fU = d + fT
	jF = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jG = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = jF + jG<<(uint(fT)%32)
	goto cc
cd:
	fV = d + 8
	jI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jJ = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = jI + jJ<<4
	goto ce
E:
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(fY)
	goto c
ch:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(d+53))))
	if jP != 2 {
		goto c
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d+32)))
	jR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if jQ != jR {
		goto c
	}
	fY = 34
	goto E
cg:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(d+53))))
	if jM != 2 {
		goto c
	}
	jN = *(*int32)(unsafe.Add(a, uint32(d+32)))
	jO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if jN != jO {
		goto c
	}
	fY = 18
	goto E
b2:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f2 = f1 + f0*28
	e = f1
dz:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e+25))))
	if jU == 1 {
		goto dA
	}
dB:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(e+26))))
	if jX == 1 {
		goto dC
	}
dD:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch f6 - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		goto dE
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto d
	default:
	}
	f7 = f6 - 180
	if 16 < uint32(f7) {
		goto d
	}
	if int32(1)<<(uint(f7)%32)&82433 == 0 {
		goto d
	}
dE:
	f8 = e + 27
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	if j0&2 == 0 {
		goto d
	}
	if uint32(f2) <= uint32(e+28) {
		goto d
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+52))))
	switch j1 - 43 {
	case 0:
		goto dF
	case 1:
		goto dG
	default:
	}
d:
	Fn11170(m, e)
	a = m.M
	ga = e + 28
	if uint32(ga) < uint32(f2) {
		e = ga
		goto dz
	}
	goto b3
dA:
	f3 = 4
	f4 = e + f3
	jV = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jW = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = jV + jW<<(uint(f3)%32)
	goto dB
dC:
	f5 = e + 8
	jY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jZ = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = jY + jZ<<4
	goto dD
F:
	*(*uint8)(unsafe.Add(a, uint32(f8))) = uint8(f9)
	goto d
dG:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+53))))
	if j5 != 2 {
		goto d
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	j7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if j6 != j7 {
		goto d
	}
	f9 = 34
	goto F
dF:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+53))))
	if j2 != 2 {
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(e+32)))
	j4 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if j3 != j4 {
		goto d
	}
	f9 = 18
	goto F
ak:
	aR = ge << 2
	T = gf
	gh = gg
dH:
	kb = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = 132
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(kb+aR+aS))) = aT
	gi = 4
	kc = *(*int32)(unsafe.Add(a, uint32(T+gi)))
	*(*int32)(unsafe.Add(a, uint32(kc+aR+aS))) = aT
	kd = *(*int32)(unsafe.Add(a, uint32(T+8)))
	*(*int32)(unsafe.Add(a, uint32(kd+aR+aS))) = aT
	ke = *(*int32)(unsafe.Add(a, uint32(T+12)))
	*(*int32)(unsafe.Add(a, uint32(ke+aR+aS))) = aT
	b3 = gh + gi
	if as&-4 != b3 {
		T = T + 16
		gh = b3
		goto dH
	}
	if gd == 0 {
		goto e
	}
	gj = b3
	goto al
K:
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	aU = gn
dI:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	switch kg {
	case 0, 14:
		goto G
	default:
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	gp = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if gp == 0 {
		goto G
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b5)+60))
	at = kh
	gq = gp * 24
dJ:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	if ki == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(at)))
	gr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gr == b5 {
		goto l
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if kj != 2 {
		goto l
	}
	gs = gr + 44
	A = *(*int32)(unsafe.Add(a, uint32(at+20)))
	gt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if gt == 0 {
		goto dK
	}
	b6 = gt
dL:
	b7 = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	km = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(b7+(km|b6)<<2)))
	if gu == -1 {
		goto dM
	}
	b8 = gu + b7
	gv = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if gv == A {
		ca = b8
		goto H
	}
	aV = b8
	aW = gv
dN:
	kn = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if kn != b6 {
		goto p
	}
	if aW == 0 {
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gw != ko {
		goto p
	}
	kp = Fn27942(m, aW+16, A+16, gw)
	a = m.M
	if kp == 0 {
		ca = aV
		goto H
	}
p:
	gx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if gx == -1 {
		goto dO
	}
	b9 = gx + b7
	gy = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if gy != A {
		aV = b9
		aW = gy
		goto dN
	}
	ca = b9
H:
	aX = ca
I:
	if aX != 0 {
		goto dP
	}
	cb = 0
dQ:
	if cb == o {
		goto l
	}
	kr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(o)+76))
	kt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(o)+48))
	base.MemoryCopy(m, o, cb, int32(156))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ku
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kt
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = ks
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = kr
l:
	gz = 24
	gA = gq - gz
	if gA != 0 {
		at = at + gz
		gq = gA
		goto dJ
	}
G:
	gB = aU + 24
	if gB != gn+gm*24 {
		aU = gB
		goto dI
	}
	goto L
dK:
	kk = Fn11765(m, A)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b6 = kl
	goto dL
dM:
	aX = 0
	goto I
dO:
	aX = 0
	goto I
dP:
	kq = *(*int32)(unsafe.Add(a, uint32(aX)))
	cb = kq
	goto dQ
M:
	cc = 25635080
	gD = 0
	gE = gC
dR:
	gF = *(*int32)(unsafe.Add(a, uint32(cc)))
	if gF != 0 {
		goto dS
	}
	cd = gE
dT:
	gG = gD + 1
	if gG < cd {
		cc = cc + 4
		gD = gG
		gE = cd
		goto dR
	}
	goto N
dS:
	m.T0[gF].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, _consts[104]))
	cd = kw
	goto dT
O:
	Fn11312(m, gH)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn17702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var fe, ff, fg, fh, fi, d, e3, O, P, Q, T, U, x, y, z, A int32
	var B, C, D, E, F, G, g, a7, a, R, h, a8, a9, H, S, e int32
	var I, i, ba, f, J, bb, bc, j, bd, be, bf, bg, k, bh, bi, bj int32
	var l, bk, bl, bm, n, bn, bo, bp, bq, br, bs, bt, K, L, bu, o int32
	var bv, bw, bx, N, by, bz, V, p, bA, W, X, Y, bB, bC, bD, Z int32
	var bE, aa, bF, ab, ac, ad, bG, bH, bI, ae, bJ, af, bK, ag, ah, ai int32
	var bL, bM, bN, aj, bO, ak, bP, bQ, bR, bS, b, q, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, ci, al, cj, ck, cl, am, r, an, ao, cm, ap int32
	var cn, aq, co, cp, cq, ar, as, at, cr, au, cs, av, ct, cu, cv, aw int32
	var ax, ay, cw, az, cx, aA, cy, cz, cA, cB, cC, s, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, e4, t, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, aB, ds, aC, dt, du, dv, u, aD, aE, aF, dw, aG, dx, aH, dy int32
	var dz, dA, aI, aJ, aK, dB, aL, dC, aM, dD, dE, dF, aN, aO, aP, dG int32
	var aQ, dH, dI, dJ, dK, dL, dM, v, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, aR, ed, ee, ef, eg, w, eh, aS, ei, aT, ej, aU, aV, aW int32
	var ek, el, em, aX, en, aY, eo, aZ, a0, a1, ep, eq, er, a2, es, a3 int32
	var et, a4, a5, eu, a6, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var e5, eW, eX, e6, eY, eZ, e7, e0, e8, e1, e2, e9, fa, fb, fc, fd int32
	if l2 != 0 {
		fe = *(*int32)(unsafe.Add(c, uint32(l0)+16))
		ff = *(*int32)(unsafe.Add(c, uint32(l0)+12))
		fg = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		fh = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		fi = *(*int32)(unsafe.Add(c, uint32(l0)))
		d = l1
		e3 = l2
		O = ff
		P = fh
		Q = fe
		T = fg
		U = fi
		for {
			x = *(*int32)(unsafe.Add(c, uint32(d+44)))
			y = *(*int32)(unsafe.Add(c, uint32(d+40)))
			z = *(*int32)(unsafe.Add(c, uint32(d+20)))
			A = *(*int32)(unsafe.Add(c, uint32(d+52)))
			B = *(*int32)(unsafe.Add(c, uint32(d+28)))
			C = *(*int32)(unsafe.Add(c, uint32(d+36)))
			D = *(*int32)(unsafe.Add(c, uint32(d+32)))
			E = *(*int32)(unsafe.Add(c, uint32(d+24)))
			F = *(*int32)(unsafe.Add(c, uint32(d+4)))
			G = *(*int32)(unsafe.Add(c, uint32(d)))
			g = 11
			a7 = base.I32_rotl(G+(P^T^O+U), g) + Q
			a = 10
			R = base.I32_rotl(T, a)
			h = 14
			a8 = base.I32_rotl(F+Q+(a7^(R^P)), h) + O
			a9 = base.I32_rotl(a8, a)
			H = *(*int32)(unsafe.Add(c, uint32(d+16)))
			S = base.I32_rotl(P, a)
			e = 8
			I = *(*int32)(unsafe.Add(c, uint32(d+e)))
			i = 15
			ba = base.I32_rotl(I+O+(S^a7^a8), i) + R
			f = 12
			J = *(*int32)(unsafe.Add(c, uint32(d+f)))
			bb = base.I32_rotl(a7, a)
			bc = base.I32_rotl(J+R+(a8^bb^ba), f) + S
			j = 5
			bd = base.I32_rotl(H+S+(ba^a9^bc), j) + bb
			be = base.I32_rotl(bc, a)
			bf = base.I32_rotl(ba, a)
			bg = base.I32_rotl(bb+z+(bc^bf^bd), e) + a9
			k = 7
			bh = base.I32_rotl(E+a9+(bd^be^bg), k) + bf
			bi = base.I32_rotl(bh, a)
			bj = base.I32_rotl(bd, a)
			l = 9
			bk = base.I32_rotl(bf+B+(bj^bg^bh), l) + be
			bl = base.I32_rotl(bg, a)
			bm = base.I32_rotl(be+D+(bh^bl^bk), g) + bj
			n = 13
			bn = base.I32_rotl(C+bj+(bk^bi^bm), n) + bl
			bo = base.I32_rotl(bm, a)
			bp = base.I32_rotl(bk, a)
			bq = base.I32_rotl(bl+y+(bm^bp^bn), h) + bi
			br = base.I32_rotl(x+bi+(bn^bo^bq), i) + bp
			bs = base.I32_rotl(br, a)
			bt = base.I32_rotl(bq, a)
			K = *(*int32)(unsafe.Add(c, uint32(d+60)))
			L = *(*int32)(unsafe.Add(c, uint32(d+48)))
			bu = base.I32_rotl(bn, a)
			o = 6
			bv = base.I32_rotl(bp+L+(bq^bu^br), o) + bo
			bw = base.I32_rotl(bo+A+(br^bt^bv), k) + bu
			bx = base.I32_rotl(bv, a)
			N = *(*int32)(unsafe.Add(c, uint32(d+56)))
			by = base.I32_rotl(bu+N+(bv^bs^bw), l) + bt
			bz = base.I32_rotl(bt+K+(bw^bx^by), e) + bs
			V = base.I32_rotl(bw, a)
			p = 1518500249
			bA = base.I32_rotl(B+bs+(bz&(by^V)^V)+p, k) + bx
			W = base.I32_rotl(bA, a)
			X = base.I32_rotl(bz, a)
			Y = base.I32_rotl(by, a)
			bB = base.I32_rotl(bx+H+(bA&(Y^bz)^Y)+p, o) + V
			bC = base.I32_rotl(V+A+(bB&(X^bA)^X)+p, e) + Y
			bD = base.I32_rotl(F+Y+(bC&(bB^W)^W)+p, n) + X
			Z = base.I32_rotl(bB, a)
			bE = base.I32_rotl(y+X+(bD&(bC^Z)^Z)+p, g) + W
			aa = base.I32_rotl(bC, a)
			bF = base.I32_rotl(E+W+(bE&(bD^aa)^aa)+p, l) + Z
			ab = base.I32_rotl(bF, a)
			ac = base.I32_rotl(bE, a)
			ad = base.I32_rotl(bD, a)
			bG = base.I32_rotl(Z+K+(bF&(ad^bE)^ad)+p, k) + aa
			bH = base.I32_rotl(aa+J+(bG&(ac^bF)^ac)+p, i) + ad
			bI = base.I32_rotl(L+ad+(bH&(bG^ab)^ab)+p, k) + ac
			ae = base.I32_rotl(bG, a)
			bJ = base.I32_rotl(G+ac+(bI&(bH^ae)^ae)+p, f) + ab
			af = base.I32_rotl(bH, a)
			bK = base.I32_rotl(C+ab+(bJ&(bI^af)^af)+p, i) + ae
			ag = base.I32_rotl(bK, a)
			ah = base.I32_rotl(bJ, a)
			ai = base.I32_rotl(bI, a)
			bL = base.I32_rotl(ae+z+(bK&(ai^bJ)^ai)+p, l) + af
			bM = base.I32_rotl(af+I+(bL&(ah^bK)^ah)+p, g) + ai
			bN = base.I32_rotl(N+ai+(bM&(bL^ag)^ag)+p, k) + ah
			aj = base.I32_rotl(bL, a)
			bO = base.I32_rotl(x+ah+(bN&(bM^aj)^aj)+p, n) + ag
			ak = base.I32_rotl(bM, a)
			bP = base.I32_rotl(D+ag+(bO&(bN^ak)^ak)+p, f) + aj
			bQ = base.I32_rotl(bP, a)
			bR = base.I32_rotl(bO, a)
			bS = base.I32_rotl(bN, a)
			b = -1
			q = 1859775393
			bT = base.I32_rotl(aj+J+(bP|(bO^b)^bS)+q, g) + ak
			bU = base.I32_rotl(ak+y+(bT|(bP^b)^bR)+q, n) + bS
			bV = base.I32_rotl(N+bS+(bU|(bT^b)^bQ)+q, o) + bR
			bW = base.I32_rotl(bT, a)
			bX = base.I32_rotl(H+bR+(bV|(bU^b)^bW)+q, k) + bQ
			bY = base.I32_rotl(bU, a)
			bZ = base.I32_rotl(C+bQ+(bX|(bV^b)^bY)+q, h) + bW
			b0 = base.I32_rotl(bZ, a)
			b1 = base.I32_rotl(bX, a)
			b2 = base.I32_rotl(bV, a)
			b3 = base.I32_rotl(bW+K+(bZ|(bX^b)^b2)+q, l) + bY
			b4 = base.I32_rotl(bY+D+(b3|(bZ^b)^b1)+q, n) + b2
			b5 = base.I32_rotl(F+b2+(b4|(b3^b)^b0)+q, i) + b1
			b6 = base.I32_rotl(b3, a)
			b7 = base.I32_rotl(I+b1+(b5|(b4^b)^b6)+q, h) + b0
			b8 = base.I32_rotl(b4, a)
			b9 = base.I32_rotl(B+b0+(b7|(b5^b)^b8)+q, e) + b6
			ca = base.I32_rotl(b9, a)
			cb = base.I32_rotl(b7, a)
			cc = base.I32_rotl(b5, a)
			cd = base.I32_rotl(b6+G+(b9|(b7^b)^cc)+q, n) + b8
			ce = base.I32_rotl(b8+E+(cd|(b9^b)^cb)+q, o) + cc
			cf = base.I32_rotl(A+cc+(ce|(cd^b)^ca)+q, j) + cb
			cg = base.I32_rotl(cd, a)
			ch = base.I32_rotl(x+cb+(cf|(ce^b)^cg)+q, f) + ca
			ci = base.I32_rotl(ce, a)
			al = base.I32_rotl(z+ca+(ch|(cf^b)^ci)+q, k) + cg
			cj = base.I32_rotl(al, a)
			ck = base.I32_rotl(ch, a)
			cl = base.I32_rotl(cf, a)
			am = base.I32_rotl(cg+L+(al|(ch^b)^cl)+q, j) + ci
			r = 1894007588
			an = base.I32_rotl(ci+F+((am^al)&ck^al)-r, g) + cl
			ao = base.I32_rotl(C+cl+((an^am)&cj^am)-r, f) + ck
			cm = base.I32_rotl(am, a)
			ap = base.I32_rotl(x+ck+((ao^an)&cm^an)-r, h) + cj
			cn = base.I32_rotl(an, a)
			aq = base.I32_rotl(y+cj+((ap^ao)&cn^ao)-r, i) + cm
			co = base.I32_rotl(aq, a)
			cp = base.I32_rotl(ap, a)
			cq = base.I32_rotl(ao, a)
			ar = base.I32_rotl(cm+G+((aq^ap)&cq^ap)-r, h) + cn
			as = base.I32_rotl(cn+D+((ar^aq)&cp^aq)-r, i) + cq
			at = base.I32_rotl(L+cq+((as^ar)&co^ar)-r, l) + cp
			cr = base.I32_rotl(ar, a)
			au = base.I32_rotl(H+cp+((at^as)&cr^as)-r, e) + co
			cs = base.I32_rotl(as, a)
			av = base.I32_rotl(A+co+((au^at)&cs^at)-r, l) + cr
			ct = base.I32_rotl(av, a)
			cu = base.I32_rotl(au, a)
			cv = base.I32_rotl(at, a)
			aw = base.I32_rotl(cr+J+((av^au)&cv^au)-r, h) + cs
			ax = base.I32_rotl(cs+B+((aw^av)&cu^av)-r, j) + cv
			ay = base.I32_rotl(K+cv+((ax^aw)&ct^aw)-r, o) + cu
			cw = base.I32_rotl(aw, a)
			az = base.I32_rotl(N+cu+((ay^ax)&cw^ax)-r, e) + ct
			cx = base.I32_rotl(ax, a)
			aA = base.I32_rotl(z+ct+((az^ay)&cx^ay)-r, o) + cw
			cy = base.I32_rotl(aA, a)
			cz = base.I32_rotl(az, a)
			cA = base.I32_rotl(ay, a)
			cB = base.I32_rotl(cw+E+((aA^az)&cA^az)-r, j) + cx
			cC = base.I32_rotl(cx+I+((cB^aA)&cz^aA)-r, f) + cA
			s = 1454113458
			cD = base.I32_rotl(H+cA+(cC^(cB|(cy^b)))-s, l) + cz
			cE = base.I32_rotl(cB, a)
			cF = base.I32_rotl(G+cz+(cD^(cC|(cE^b)))-s, i) + cy
			cG = base.I32_rotl(cC, a)
			cH = base.I32_rotl(z+cy+(cF^(cD|(cG^b)))-s, j) + cE
			cI = base.I32_rotl(cH, a)
			cJ = base.I32_rotl(cF, a)
			cK = base.I32_rotl(cD, a)
			cL = base.I32_rotl(cE+C+(cH^(cF|(cK^b)))-s, g) + cG
			cM = base.I32_rotl(cG+B+(cL^(cH|(cJ^b)))-s, o) + cK
			cN = base.I32_rotl(L+cK+(cM^(cL|(cI^b)))-s, e) + cJ
			cO = base.I32_rotl(cL, a)
			cP = base.I32_rotl(I+cJ+(cN^(cM|(cO^b)))-s, n) + cI
			cQ = base.I32_rotl(cM, a)
			cR = base.I32_rotl(y+cI+(cP^(cN|(cQ^b)))-s, f) + cO
			cS = base.I32_rotl(cR, a)
			cT = base.I32_rotl(cP, a)
			cU = base.I32_rotl(cN, a)
			cV = base.I32_rotl(cO+N+(cR^(cP|(cU^b)))-s, j) + cQ
			cW = base.I32_rotl(cQ+F+(cV^(cR|(cT^b)))-s, f) + cU
			cX = base.I32_rotl(J+cU+(cW^(cV|(cS^b)))-s, n) + cT
			cY = base.I32_rotl(cV, a)
			cZ = base.I32_rotl(D+cT+(cX^(cW|(cY^b)))-s, h) + cS
			c0 = base.I32_rotl(cW, a)
			c1 = base.I32_rotl(x+cS+(cZ^(cX|(c0^b)))-s, g) + cY
			e4 = base.I32_rotl(c1, a)
			t = 1352829926
			c2 = base.I32_rotl(U+(T|(O^b)^P)+z+t, e) + Q
			c3 = base.I32_rotl(c2, a)
			c4 = base.I32_rotl(Q+(c2^(P|(R^b)))+N+t, l) + O
			c5 = base.I32_rotl(O+B+(c4^(c2|(S^b)))+t, l) + R
			c6 = base.I32_rotl(R+G+(c5^(c4|(c3^b)))+t, g) + S
			c7 = base.I32_rotl(c4, a)
			c8 = base.I32_rotl(S+C+(c6^(c5|(c7^b)))+t, n) + c3
			c9 = base.I32_rotl(c5, a)
			da = base.I32_rotl(I+c3+(c8^(c6|(c9^b)))+t, i) + c7
			db = base.I32_rotl(da, a)
			dc = base.I32_rotl(c8, a)
			dd = base.I32_rotl(c6, a)
			de = base.I32_rotl(c7+x+(da^(c8|(dd^b)))+t, i) + c9
			df = base.I32_rotl(c9+H+(de^(da|(dc^b)))+t, j) + dd
			dg = base.I32_rotl(A+dd+(df^(de|(db^b)))+t, k) + dc
			dh = base.I32_rotl(de, a)
			di = base.I32_rotl(E+dc+(dg^(df|(dh^b)))+t, k) + db
			dj = base.I32_rotl(df, a)
			dk = base.I32_rotl(K+db+(di^(dg|(dj^b)))+t, e) + dh
			dl = base.I32_rotl(dk, a)
			dm = base.I32_rotl(di, a)
			dn = base.I32_rotl(dg, a)
			do = base.I32_rotl(dh+D+(dk^(di|(dn^b)))+t, g) + dj
			dp = base.I32_rotl(dj+F+(do^(dk|(dm^b)))+t, h) + dn
			dq = base.I32_rotl(y+dn+(dp^(do|(dl^b)))+t, h) + dm
			dr = base.I32_rotl(do, a)
			aB = base.I32_rotl(J+dm+(dq^(dp|(dr^b)))+t, f) + dl
			ds = base.I32_rotl(dp, a)
			aC = base.I32_rotl(L+dl+(aB^(dq|(ds^b)))+t, o) + dr
			dt = base.I32_rotl(aC, a)
			du = base.I32_rotl(aB, a)
			dv = base.I32_rotl(dq, a)
			u = 1548603684
			aD = base.I32_rotl(dr+E+((aB^aC)&dv^aB)+u, l) + ds
			aE = base.I32_rotl(ds+x+((aD^aC)&du^aC)+u, n) + dv
			aF = base.I32_rotl(J+dv+((aE^aD)&dt^aD)+u, i) + du
			dw = base.I32_rotl(aD, a)
			aG = base.I32_rotl(B+du+((aF^aE)&dw^aE)+u, k) + dt
			dx = base.I32_rotl(aE, a)
			aH = base.I32_rotl(G+dt+((aG^aF)&dx^aF)+u, f) + dw
			dy = base.I32_rotl(aH, a)
			dz = base.I32_rotl(aG, a)
			dA = base.I32_rotl(aF, a)
			aI = base.I32_rotl(dw+A+((aG^aH)&dA^aG)+u, e) + dx
			aJ = base.I32_rotl(dx+z+((aI^aH)&dz^aH)+u, l) + dA
			aK = base.I32_rotl(y+dA+((aJ^aI)&dy^aI)+u, g) + dz
			dB = base.I32_rotl(aI, a)
			aL = base.I32_rotl(N+dz+((aK^aJ)&dB^aJ)+u, k) + dy
			dC = base.I32_rotl(aJ, a)
			aM = base.I32_rotl(K+dy+((aL^aK)&dC^aK)+u, k) + dB
			dD = base.I32_rotl(aM, a)
			dE = base.I32_rotl(aL, a)
			dF = base.I32_rotl(aK, a)
			aN = base.I32_rotl(dB+D+((aL^aM)&dF^aL)+u, f) + dC
			aO = base.I32_rotl(dC+L+((aN^aM)&dE^aM)+u, k) + dF
			aP = base.I32_rotl(H+dF+((aO^aN)&dD^aN)+u, o) + dE
			dG = base.I32_rotl(aN, a)
			aQ = base.I32_rotl(C+dE+((aP^aO)&dG^aO)+u, i) + dD
			dH = base.I32_rotl(aO, a)
			dI = base.I32_rotl(F+dD+((aQ^aP)&dH^aP)+u, n) + dG
			dJ = base.I32_rotl(dI, a)
			dK = base.I32_rotl(aQ, a)
			dL = base.I32_rotl(aP, a)
			dM = base.I32_rotl(dG+I+((dI^aQ)&dL^aQ)+u, g) + dH
			v = 1836072691
			dN = base.I32_rotl(dH+K+(dM|(dI^b)^dK)+v, l) + dL
			dO = base.I32_rotl(z+dL+(dN|(dM^b)^dJ)+v, k) + dK
			dP = base.I32_rotl(dM, a)
			dQ = base.I32_rotl(F+dK+(dO|(dN^b)^dP)+v, i) + dJ
			dR = base.I32_rotl(dN, a)
			dS = base.I32_rotl(J+dJ+(dQ|(dO^b)^dR)+v, g) + dP
			dT = base.I32_rotl(dS, a)
			dU = base.I32_rotl(dQ, a)
			dV = base.I32_rotl(dO, a)
			dW = base.I32_rotl(dP+B+(dS|(dQ^b)^dV)+v, e) + dR
			dX = base.I32_rotl(dR+N+(dW|(dS^b)^dU)+v, o) + dV
			dY = base.I32_rotl(E+dV+(dX|(dW^b)^dT)+v, o) + dU
			dZ = base.I32_rotl(dW, a)
			d0 = base.I32_rotl(C+dU+(dY|(dX^b)^dZ)+v, h) + dT
			d1 = base.I32_rotl(dX, a)
			d2 = base.I32_rotl(x+dT+(d0|(dY^b)^d1)+v, f) + dZ
			d3 = base.I32_rotl(d2, a)
			d4 = base.I32_rotl(d0, a)
			d5 = base.I32_rotl(dY, a)
			d6 = base.I32_rotl(dZ+D+(d2|(d0^b)^d5)+v, n) + d1
			d7 = base.I32_rotl(d1+L+(d6|(d2^b)^d4)+v, j) + d5
			d8 = base.I32_rotl(I+d5+(d7|(d6^b)^d3)+v, h) + d4
			d9 = base.I32_rotl(d6, a)
			ea = base.I32_rotl(y+d4+(d8|(d7^b)^d9)+v, n) + d3
			eb = base.I32_rotl(d7, a)
			ec = base.I32_rotl(G+d3+(ea|(d8^b)^eb)+v, n) + d9
			aR = base.I32_rotl(ec, a)
			ed = base.I32_rotl(ea, a)
			ee = base.I32_rotl(d8, a)
			ef = base.I32_rotl(d9+H+(ec|(ea^b)^ee)+v, k) + eb
			eg = base.I32_rotl(eb+A+(ef|(ec^b)^ed)+v, j) + ee
			w = 2053994217
			eh = base.I32_rotl(D+ee+(eg&(aR^ef)^aR)+w, i) + ed
			aS = base.I32_rotl(ef, a)
			ei = base.I32_rotl(E+ed+(eh&(eg^aS)^aS)+w, j) + aR
			aT = base.I32_rotl(eg, a)
			ej = base.I32_rotl(H+aR+(ei&(eh^aT)^aT)+w, e) + aS
			aU = base.I32_rotl(ej, a)
			aV = base.I32_rotl(ei, a)
			aW = base.I32_rotl(eh, a)
			ek = base.I32_rotl(aS+F+(ej&(aW^ei)^aW)+w, g) + aT
			el = base.I32_rotl(aT+J+(ek&(aV^ej)^aV)+w, h) + aW
			em = base.I32_rotl(x+aW+(el&(ek^aU)^aU)+w, h) + aV
			aX = base.I32_rotl(ek, a)
			en = base.I32_rotl(K+aV+(em&(el^aX)^aX)+w, o) + aU
			aY = base.I32_rotl(el, a)
			eo = base.I32_rotl(G+aU+(en&(em^aY)^aY)+w, h) + aX
			aZ = base.I32_rotl(eo, a)
			a0 = base.I32_rotl(en, a)
			a1 = base.I32_rotl(em, a)
			ep = base.I32_rotl(aX+z+(eo&(a1^en)^a1)+w, o) + aY
			eq = base.I32_rotl(aY+L+(ep&(a0^eo)^a0)+w, l) + a1
			er = base.I32_rotl(I+a1+(eq&(ep^aZ)^aZ)+w, f) + a0
			a2 = base.I32_rotl(ep, a)
			es = base.I32_rotl(A+a0+(er&(eq^a2)^a2)+w, l) + aZ
			a3 = base.I32_rotl(eq, a)
			et = base.I32_rotl(C+aZ+(es&(er^a3)^a3)+w, f) + a2
			a4 = base.I32_rotl(et, a)
			a5 = base.I32_rotl(er, a)
			eu = base.I32_rotl(a2+B+(et&(a5^es)^a5)+w, j) + a3
			a6 = base.I32_rotl(es, a)
			ev = base.I32_rotl(a3+y+(eu&(et^a6)^a6)+w, i) + a5
			ew = base.I32_rotl(N+a5+(ev&(eu^a4)^a4)+w, e) + a6
			ex = base.I32_rotl(ev, a)
			ey = base.I32_rotl(eu, a)
			ez = base.I32_rotl(a6+L+(ev^ey^ew), e) + a4
			eA = base.I32_rotl(a4+K+(ew^ex^ez), j) + ey
			eB = base.I32_rotl(eA, a)
			eC = base.I32_rotl(ew, a)
			eD = base.I32_rotl(ey+y+(ez^eC^eA), f) + ex
			eE = base.I32_rotl(ez, a)
			eF = base.I32_rotl(ex+H+(eA^eE^eD), l) + eC
			eG = base.I32_rotl(eC+F+(eD^eB^eF), f) + eE
			eH = base.I32_rotl(eF, a)
			eI = base.I32_rotl(eD, a)
			eJ = base.I32_rotl(z+eE+(eF^eI^eG), j) + eB
			eK = base.I32_rotl(eB+D+(eG^eH^eJ), h) + eI
			eL = base.I32_rotl(eK, a)
			eM = base.I32_rotl(eG, a)
			eN = base.I32_rotl(eI+B+(eJ^eM^eK), o) + eH
			eO = base.I32_rotl(eJ, a)
			eP = base.I32_rotl(eH+E+(eK^eO^eN), e) + eM
			eQ = base.I32_rotl(eM+I+(eN^eL^eP), n) + eO
			eR = base.I32_rotl(eP, a)
			eS = base.I32_rotl(eN, a)
			eT = base.I32_rotl(eO+A+(eP^eS^eQ), o) + eL
			eU = base.I32_rotl(eL+N+(eQ^eR^eT), j) + eS
			eV = base.I32_rotl(eU, a)
			e5 = e4 + O + eV
			*(*int32)(unsafe.Add(c, uint32(l0)+8)) = e5
			eW = base.I32_rotl(eQ, a)
			eX = base.I32_rotl(eS+G+(eT^eW^eU), i) + eR
			e6 = base.I32_rotl(eX, a)
			eY = base.I32_rotl(cX, a)
			eZ = base.I32_rotl(cY+E+(c1^(cZ|(eY^b)))-s, e) + c0
			e7 = e6 + (base.I32_rotl(eZ, a) + T)
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = e7
			e0 = base.I32_rotl(cZ, a)
			e8 = base.I32_rotl(c0+K+(eZ^(c1|(e0^b)))-s, j) + eY
			e1 = base.I32_rotl(eT, a)
			e2 = base.I32_rotl(eR+J+(eU^e1^eX), n) + eW
			e9 = e8 + P + base.I32_rotl(e2, a)
			*(*int32)(unsafe.Add(c, uint32(l0))) = e9
			fa = base.I32_rotl(eW+C+(eX^eV^e2), g) + e1
			fb = fa + (e0 + U + base.I32_rotl(eY+A+(e8^(eZ|(e4^b)))-s, o))
			*(*int32)(unsafe.Add(c, uint32(l0)+16)) = fb
			fc = e0 + Q + eV + base.I32_rotl(e1+x+(e6^e2^fa), g)
			*(*int32)(unsafe.Add(c, uint32(l0)+12)) = fc
			fd = e3 - 1
			if fd != 0 {
				d = d - -64
				e3 = fd
				O = fc
				P = e7
				Q = fb
				T = e5
				U = e9
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn21013(m *base.Module, l0 int32) {
	a := m.M
	var am, fL, f, cL, fM, fN, aP, w, fO, O, cM, cN, cO, br, cP, cQ int32
	var bs, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bt, cR, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, aa, gc, cS, cT, bu, cU int32
	var aQ, cV, cW, aR, cX, gd, bv, cY, ge, gf, bw, cZ, gg, bx, c0, gh int32
	var by, c1, gi, c2, bz, c3, c4, c5, bA, c6, bB, ab, bC, c7, gj, gk int32
	var gl, gm, c8, c9, gn, da, r, d, b, ac, aS, s, an, bD, bE, db int32
	var gp, ad, ao, W, gq, gr, dc, dd, gs, gt, gu, ap, P, de, bF, df int32
	var gv, gw, dg, gx, dh, gy, gz, di, aq, dj, dk, ar, y, gA, as, gB int32
	var gC, gD, dl, dm, gE, gF, gG, aT, bG, l, ae, D, bH, dn, do, dp int32
	var bI, dq, at, dr, aU, ds, bJ, dt, du, bK, aV, dv, dw, dx, dy, dz int32
	var dA, gH, dB, E, n, gI, gJ, gK, aW, gL, dC, gM, gN, gO, gP, gQ int32
	var g, z, gR, gS, dD, gT, dE, aX, dF, gU, i, dG, gV, gW, gX, au int32
	var av, bL, aY, gY, bM, bN, gZ, g0, dH, dI, af, bO, aZ, dJ, g1, dK int32
	var dL, g2, g3, g4, dM, a0, dN, dO, bP, bQ, dP, g5, bR, dQ, bS, Q int32
	var g6, g7, g8, g9, ha, hb, hc, hd, dR, bT, he, hf, dS, hg, j, dT int32
	var hh, hi, hj, aw, ax, bU, a1, hk, bV, bW, hl, hm, dU, dV, ag, bX int32
	var a2, dW, hn, dX, dY, ho, hp, hq, dZ, a3, d0, d1, bY, bZ, d2, hr int32
	var b0, d3, b1, R, hs, ht, hu, hv, hw, hx, hy, hz, d4, b2, hA, hB int32
	var a4, hC, d5, hD, d6, b3, b4, hE, hF, d7, d8, t, d9, b5, ea, eb int32
	var ec, F, b6, ed, ee, ef, b7, eg, ay, eh, a5, ei, b8, ej, ek, b9 int32
	var a6, el, em, en, eo, ep, eq, hG, er, G, hH, A, ah, ca, a7, es int32
	var cb, hI, et, hJ, hK, hL, cc, hM, eu, ev, k, hN, hO, hP, az, aA int32
	var cd, a8, hQ, ce, cf, hR, hS, ew, ex, ai, cg, a9, ey, hT, ez, eA int32
	var hU, hV, hW, eB, ba, eC, eD, ch, ci, eE, hX, cj, eF, ck, S, hY int32
	var hZ, h0, h1, h2, h3, h4, h5, eG, cl, eH, h6, bb, aB, T, eI, h7 int32
	var h8, eJ, aC, h9, eK, cm, eL, cn, o, ia, ib, ic, H, co, eM, eN int32
	var eO, cp, eP, aD, eQ, bc, eR, cq, eS, eT, cr, bd, eU, eV, eW, eX int32
	var eY, eZ, id, e0, I, aj, be, u, ie, ig, ih, J, cs, e1, e2, e3 int32
	var ct, e4, aE, e5, bf, e6, cu, e7, e8, cv, bg, e9, fa, fb, fc, fd int32
	var fe, ii, ff, K, bh, fg, ak, ij, fh, fi, ik, bi, aF, il, im, cw int32
	var aG, aH, bj, cx, aI, in, cy, x, p, L, X, B, io, bk, ip, iq int32
	var ir, h, is, it, iu, iv, iw, fj, bl, ix, iy, Y, iz, fk, fl, al int32
	var iA, iB, c, v, C, aJ, cz, iC, fm, iD, iE, iF, fn, iG, iH, iI int32
	var iJ, cA, U, iK, iL, iM, iN, bm, cB, cC, iO, iP, aK, iQ, iR, iS int32
	var bn, iT, V, fo, fp, fq, cD, fr, fs, cE, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, i4, cF, ft, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var je, fu, aL, cG, fv, cH, jf, fw, bo, fx, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, bp, fy, fz, fA, jr, fB, js, jt, aM int32
	var fC, fD, aN, ju, e, cI, fE, q, cJ, fF, aO, N, cK, fG, bq, Z int64
	var fH, jv, jw, jx, fI, fJ, fK, jy, jz int64
	_, _, _, _, _, _, _, _, _, _, _, _ = fT, fV, f4, f6, gw, iG, iY, i0, i9, jb, jk, jm
	am = 0
	fL = m.G0
	f = fL - 288
	m.G0 = f
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cL != 0 {
		goto I
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fM == 0 {
		goto J
	}
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	w = Fn21014(m, l0)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if O != 0 {
		goto L
	}
M:
	ga = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if ga == 0 {
		c = l0
		v = f
		C = w
		aJ = am
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if gb != 0 {
		c = l0
		v = f
		C = w
		aJ = am
		goto h
	}
	aa = l0 + 44
	gc = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if 2000 <= gc {
		goto N
	}
	cS = 0
	base.MemoryFill(m, f+16, cS, int32(252))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if cS < cT {
		goto O
	}
P:
	bz = f + 16
	c3 = -32
Q:
	c4 = c3 + 32
	c5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if c5 == -1 {
		bz = bz + 4
		c3 = c4
		goto Q
	}
	bA = 0
	c6 = c4
R:
	bB = 1
	ab = c6 + bB
	if int32(uint32(c5)>>(uint(bA)%32))&bB != 0 {
		bA = bA + bB
		c6 = ab
		goto R
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bC)+148))
	gj = *(*int32)(unsafe.Add(a, uint32(bC)+68))
	gk = *(*int32)(unsafe.Add(a, uint32(bC)+120))
	Fn21124(m, l0, f+16, ab)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if gm != 0 {
		x = l0
		p = f
		L = w
		X = ab
		B = aa
		goto g
	}
	c8 = 0
	c9 = Fn21115(m, aP, c8, c8)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c9
	if c9 != 0 {
		x = l0
		p = f
		L = w
		X = ab
		B = aa
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if da == 0 {
		x = l0
		p = f
		L = w
		X = ab
		B = aa
		goto g
	}
	r = l0
	d = da
	b = f
	ac = w
	aS = ab
	s = aa
	an = gk
	bD = aP
	bE = c7
	db = gj
	gp = base.B2i32(c7 == 0)
S:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao == 0 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gq == 1 {
		goto U
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	ap = W + (ao ^ -1)
	P = gu + ap<<1
	if P <= 127 {
		goto V
	}
	if 16384 <= uint32(P) {
		goto W
	}
	if ap != 0 {
		goto X
	}
Y:
	gx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = d + gx
	gy = P & 127
	*(*uint8)(unsafe.Add(a, uint32(dh)+1)) = uint8(gy)
	gz = int32(uint32(P)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(gz)
	di = 2
Z:
	aq = W + di - 1
i:
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
T:
	dk = 40
	ar = d + dk
	y = ad + ar
	gA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = gA - ad - dk
	if bE != 0 {
		goto aa
	}
	Fn21125(m, r, b+16, ad, ar)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if gD != 0 {
		x = r
		p = b
		L = ac
		X = aS
		B = s
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dm = dl + as
	gE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if an <= dm+gE {
		aT = 0
		goto u
	}
	if as != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dm
	gG = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = gG
j:
	if aI != 0 {
		x = r
		p = b
		L = ac
		X = aS
		B = s
		goto g
	}
	in = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(in)+4))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = cy
	if cy != 0 {
		d = cy
		goto S
	}
	x = r
	p = b
	L = ac
	X = aS
	B = s
g:
	Fn21129(m, x, p+16, p+8)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bk <= 0 {
		c = x
		v = p
		C = L
		aJ = bk
		goto h
	}
	ip = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if ip == 0 {
		goto ad
	}
	h = L
ae:
	is = *(*int32)(unsafe.Add(a, uint32(B)))
	if is != 0 {
		goto n
	}
	it = *(*int32)(unsafe.Add(a, uint32(h)+40))
	iu = *(*int32)(unsafe.Add(a, uint32(h)+36))
	iv = Fn19861(m)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(B))) = 7
n:
	Fn21131(m, x, 0, h)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	c = x
	v = p
	C = h
	aJ = bk
h:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	iC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if iC != 0 {
		cA = cz
		U = C
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cz)+124))
	if fm <= 0 {
		cA = cz
		U = C
		goto v
	}
	if C == 0 {
		goto ah
	}
	fI = *(*int64)(unsafe.Add(a, uint32(C)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fJ = fI + base.I64_extend_i32_s(iE+aJ)
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = fJ
	iF = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fK = base.I64_extend_i32_s(fn)
	jy = base.I64_div_u_s(fJ, fK)
	jz = base.I64_div_u_s(fI, fK)
	iG = Fn21016(m, c, v+12, iF*(fn*base.I32_wrap_i64(jy-jz)), fm)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(c)))
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cA = iI
	U = iJ
v:
	iK = *(*int32)(unsafe.Add(a, uint32(cA)+128))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = U
	if U == 0 {
		goto ai
	}
	iM = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if iM <= 0 {
		bn = U
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if iN != 0 {
		bn = U
		goto o
	}
	bm = 1
	cB = 36
	cC = U
aj:
	iO = *(*int32)(unsafe.Add(a, uint32(cB+cC)))
	if iO < iK {
		bn = cC
		goto o
	}
	Fn21018(m, c, v+16, bm-1, 0)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Fn21131(m, c, bm, aK)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if iR == 0 {
		bm = bm + 1
		cB = cB + 12
		cC = aK
		goto aj
	}
	Fn21017(m, c, aK)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if aK != 0 {
		V = aK
		goto w
	}
k:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if fu == 0 {
		goto ak
	}
	js = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if js == 0 {
		goto al
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fu
	aM = v
l:
	m.G0 = aM + 288
	return
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cL
	aM = f
	goto l
J:
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if fN == 0 {
		aM = f
		goto l
	}
	goto K
a:
	return
L:
	cM = *(*int32)(unsafe.Add(a, uint32(O)))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM - cN
	if cM <= cN {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto M
am:
	cO = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if 0 < cO {
		goto ao
	}
ap:
	f0 = *(*int32)(unsafe.Add(a, _consts[106]))
	if f0 != 0 {
		goto aq
	}
ar:
	f8 = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[f8].(func(*base.Module, int32))(m, O)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto an
ao:
	br = O + 40
	cP = am
	cQ = cO
as:
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs != 0 {
		goto at
	}
	bt = cQ
au:
	cR = cP + 1
	if cR < bt {
		br = br + 12
		cP = cR
		cQ = bt
		goto as
	}
	goto ap
at:
	fP = *(*int32)(unsafe.Add(a, _consts[106]))
	if fP != 0 {
		goto av
	}
aw:
	fX = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[fX].(func(*base.Module, int32))(m, bs)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(O)+28))
	bt = fZ
	goto au
av:
	fQ = *(*int32)(unsafe.Add(a, _consts[108]))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = 25702016
	fU = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = fU - fR
	fV = 25702052
	fW = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = fW - 1
	goto aw
aq:
	f1 = *(*int32)(unsafe.Add(a, _consts[108]))
	f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = 25702016
	f5 = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = f5 - f2
	f6 = 25702052
	f7 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = f7 - 1
	goto ar
N:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 13
	c = l0
	v = f
	C = w
	aJ = am
	goto h
O:
	bu = am
ax:
	cU = w + 32 + bu*12
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if aQ <= 0 {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	cW = 0
	if aQ != 1 {
		goto ay
	}
	c0 = cW
az:
	gh = *(*int32)(unsafe.Add(a, uint32(cV+c0*56)))
	by = gh - 1
	if 1999 < uint32(by) {
		goto p
	}
	c1 = f + 16 + int32(uint32(by)>>3)&536870908
	gi = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = int32(int64(gi) | int64(int32(1)<<(uint(by)%32)))
p:
	c2 = bu + 1
	if c2 != cT {
		bu = c2
		goto ax
	}
	goto P
ay:
	aR = cV
	cX = cW
aA:
	gd = *(*int32)(unsafe.Add(a, uint32(aR)))
	bv = gd - 1
	if uint32(bv) <= 1999 {
		goto aB
	}
aC:
	gf = *(*int32)(unsafe.Add(a, uint32(aR+56)))
	bw = gf - 1
	if uint32(bw) <= 1999 {
		goto aD
	}
aE:
	bx = cX + 2
	if aQ&2147483646 != bx {
		aR = aR + 112
		cX = bx
		goto aA
	}
	if aQ&1 == 0 {
		goto p
	}
	c0 = bx
	goto az
aB:
	cY = f + 16 + int32(uint32(bv)>>3)&536870908
	ge = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = int32(int64(ge) | int64(int32(1)<<(uint(bv)%32)))
	goto aC
aD:
	cZ = f + 16 + int32(uint32(bw)>>3)&536870908
	gg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = int32(int64(gg) | int64(int32(1)<<(uint(bw)%32)))
	goto aE
U:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if gr == 0 {
		aq = W
		goto i
	}
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(W+d))) = uint8(dc)
	dd = W + 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if gs != dc {
		gt = 0
		*(*uint8)(unsafe.Add(a, uint32(dd+d))) = uint8(gt)
		aq = W + 2
		goto i
	}
	aq = dd
	goto i
V:
	*(*uint8)(unsafe.Add(a, uint32(ao+d))) = uint8(P)
	aq = W
	goto i
W:
	if uint32(P) < 268435456 {
		goto aF
	}
	de = 5
aG:
	if uint32(P) < 2097152 {
		goto aH
	}
	bF = de
aI:
	if ap != 0 {
		goto aJ
	}
aK:
	gv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gw = Fn20280(m, d+gv, base.I64_extend_i32_u(P))
	a = m.M
	di = bF
	goto Z
aF:
	de = 4
	goto aG
aH:
	bF = 3
	goto aI
aJ:
	df = ao + d
	base.MemoryCopy(m, df+bF, df+1, ap)
	goto aK
X:
	dg = ao + d
	base.MemoryCopy(m, dg+2, dg+1, ap)
	goto Y
u:
	if aT != 0 {
		aI = aT
		goto j
	}
	if as <= 0 {
		aI = aT
		goto j
	}
	fC = 0
	bG = 0
	fD = fC
	aN = fC
	l = as
	ae = gp
aL:
	D = bG + y
	bH = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if 0 <= bH {
		goto aM
	}
	dn = 255
	do = bH & dn
	dp = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	bI = dp & dn
	if 0 <= dp {
		goto aN
	}
	dq = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	at = (dq&127 | do<<14) & 2080895
	if 0 <= dq {
		goto aO
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aU = (bI<<14 | dr&127) & 2080895
	if 0 <= dr {
		goto aP
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	bJ = ds | at<<14
	dt = base.I32_extend8_s(ds)
	if 0 <= dt {
		goto aQ
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(D)+5)))
	bK = du&255 | aU<<14
	aV = aU | at<<7
	if 0 <= du {
		goto aR
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(D)+6)))
	dw = dv&255 | bJ<<14
	if 0 <= dv {
		goto aS
	}
	dy = int32(*(*int8)(unsafe.Add(a, uint32(D)+7)))
	dz = dy&255 | bK<<14
	dA = dw & 2080895
	if 0 <= dy {
		goto aT
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	dB = 15
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(dz<<8&532709120|(gH|dA<<(uint(dB)%32))) | base.I64_extend_i32_u(int32(uint32(dt)>>3)&dB|aV<<4)<<32
	E = 9
b:
	n = E + bG
	ju = *(*int64)(unsafe.Add(a, uint32(b)))
	e = ju + fD
	if bE == 0 {
		g = n
		z = l
		goto c
	}
	if db == 1 {
		goto aU
	}
	dC = n + y
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if gM&1 == 0 {
		g = n
		z = l
		goto c
	}
	gN = Fn21126(m, r, ac, ar, ad, e)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != 0 {
		g = n
		z = l
		goto c
	}
	gP = *(*int32)(unsafe.Add(a, uint32(s)))
	if gP == 0 {
		goto aV
	}
aW:
	aG = n + 1
	bq = aN
	aH = l
	bj = ae
q:
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if cx != 0 {
		aI = cx
		goto j
	}
	if aG < aH {
		bG = aG
		fD = e
		aN = bq
		l = aH
		ae = bj
		goto aL
	}
	aI = cx
	goto j
aa:
	gB = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = gB
	goto u
ab:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, gF+dl, y, as)
	goto ac
aM:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(bH) & 255
	E = 1
	goto b
aN:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(do<<7&16256 | bI)
	E = 2
	goto b
aO:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(at | bI<<7&16256)
	E = 3
	goto b
aP:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aU | at<<7)
	E = 4
	goto b
aQ:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(bJ|aU<<7) | base.I64_extend_i32_u(int32(uint32(at)>>18))<<32
	E = 5
	goto b
aR:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(bK|bJ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aV)>>18))<<32
	E = 6
	goto b
aS:
	dx = 7
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(dw&-266354561|bK<<(uint(dx)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aV)>>11))<<32
	E = dx
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(dz&-266354561|dA<<7) | base.I64_extend_i32_u(int32(uint32(aV)>>4))<<32
	E = 8
	goto b
c:
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if gR|ae == 0 {
		goto aX
	}
	dD = ae
aY:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if gT != 0 {
		goto aZ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = dS + hg
	q = e - aN
	if uint64(q) <= 127 {
		goto a0
	}
	if uint64(q) <= 16383 {
		goto a1
	}
	if uint64(q) <= 72057594037927935 {
		goto a2
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(q)
	b1 = base.I32_wrap_i64(q)
	R = 128
	hs = int32(uint32(b1)>>8) | R
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(hs)
	ht = int32(uint32(b1)>>15) | R
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(ht)
	hu = int32(uint32(b1)>>22) | R
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(hu)
	hv = base.I32_wrap_i64(int64(uint64(q)>>29)) | R
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(hv)
	hw = base.I32_wrap_i64(int64(uint64(q)>>36)) | R
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(hw)
	hx = base.I32_wrap_i64(int64(uint64(q)>>43)) | R
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(hx)
	hy = base.I32_wrap_i64(int64(uint64(q)>>50)) | R
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(hy)
	hz = base.I32_wrap_i64(int64(uint64(q)>>57)) | R
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(hz)
	d4 = 9
a3:
	b2 = d4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2 + dS
a4:
	hA = *(*int32)(unsafe.Add(a, uint32(s)))
	if hA != 0 {
		x = r
		p = b
		L = ac
		X = aS
		B = s
		goto g
	}
	if db == 1 {
		goto a5
	}
	t = g + y
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	b5 = d9 & 255
	if 0 <= d9 {
		A = b5
		ah = 1
		goto r
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	eb = ea & 255
	if 0 <= ea {
		goto a6
	}
	ec = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	if 0 <= ec {
		goto a7
	}
	F = b + 280
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if 0 <= b6 {
		goto a8
	}
	ed = 255
	ee = b6 & ed
	ef = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	b7 = ef & ed
	if 0 <= ef {
		goto a9
	}
	eg = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	ay = (eg&127 | ee<<14) & 2080895
	if 0 <= eg {
		goto ba
	}
	eh = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	a5 = (b7<<14 | eh&127) & 2080895
	if 0 <= eh {
		goto bb
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	b8 = ei | ay<<14
	ej = base.I32_extend8_s(ei)
	if 0 <= ej {
		goto bc
	}
	ek = int32(*(*int8)(unsafe.Add(a, uint32(t)+5)))
	b9 = ek&255 | a5<<14
	a6 = a5 | ay<<7
	if 0 <= ek {
		goto bd
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(t)+6)))
	em = el&255 | b8<<14
	if 0 <= el {
		goto be
	}
	eo = int32(*(*int8)(unsafe.Add(a, uint32(t)+7)))
	ep = eo&255 | b9<<14
	eq = em & 2080895
	if 0 <= eo {
		goto bf
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	er = 15
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(ep<<8&532709120|(hG|eq<<(uint(er)%32))) | base.I64_extend_i32_u(int32(uint32(ej)>>3)&er|a6<<4)<<32
	G = 9
d:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+280))
	A = hH & 2147483647
	ah = G
r:
	ca = int32(uint32(A) >> 1)
	if bE == 0 {
		goto z
	}
	if A&1 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	es = a7 + 9
	cb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(es) <= uint32(cb) {
		goto bg
	}
	if cb != 0 {
		goto bh
	}
	et = 64
bi:
	aO = base.I64_extend_i32_s(et)
bj:
	if uint64(aO) < uint64(base.I64_extend_i32_u(es)) {
		aO = aO << 1
		goto bj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hK = Fn19861(m)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if hK != 0 {
		goto A
	}
	cc = Fn19865(m, hJ, aO)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if cc == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(aO)
	eu = cc
bk:
	ev = A & -2
	k = a7 + eu
	if uint32(A) <= 127 {
		goto bl
	}
	if uint32(A) <= 16383 {
		goto bm
	}
	N = base.I64_extend_i32_u(ev)
	if uint64(N) <= 72057594037927935 {
		goto bn
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(N)
	ck = base.I32_wrap_i64(N)
	S = 128
	hY = int32(uint32(ck)>>8) | S
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(hY)
	hZ = int32(uint32(ck)>>15) | S
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(hZ)
	h0 = int32(uint32(ck)>>22) | S
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(h0)
	h1 = base.I32_wrap_i64(int64(uint64(N)>>29)) | S
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(h1)
	h2 = base.I32_wrap_i64(int64(uint64(N)>>36)) | S
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(h2)
	h3 = base.I32_wrap_i64(int64(uint64(N)>>43)) | S
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(h3)
	h4 = base.I32_wrap_i64(int64(uint64(N)>>50)) | S
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(h4)
	h5 = base.I32_wrap_i64(int64(uint64(N)>>57)) | S
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(h5)
	eG = 9
bo:
	cl = eG
B:
	eH = cl + a7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eH
	bb = eH
	aB = ah + g
	T = ca
C:
	eI = bb + T
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if eI+h7 <= an {
		goto bp
	}
	eJ = aB + y
	aC = 0
bq:
	h9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if h9 != 0 {
		goto D
	}
	eK = T - aC
	cm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = an - (cm + eL)
	if eK <= cn {
		ak = eK
		goto E
	}
	o = aC + eJ
	ia = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= ia {
		aj = 1
		goto s
	}
	ib = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	if 0 <= ib {
		aj = 2
		goto s
	}
	ic = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	if 0 <= ic {
		aj = 3
		goto s
	}
	H = b + 280
	co = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= co {
		goto br
	}
	eM = 255
	eN = co & eM
	eO = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	cp = eO & eM
	if 0 <= eO {
		goto bs
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	aD = (eP&127 | eN<<14) & 2080895
	if 0 <= eP {
		goto bt
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	bc = (cp<<14 | eQ&127) & 2080895
	if 0 <= eQ {
		goto bu
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	cq = eR | aD<<14
	eS = base.I32_extend8_s(eR)
	if 0 <= eS {
		goto bv
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	cr = eT&255 | bc<<14
	bd = bc | aD<<7
	if 0 <= eT {
		goto bw
	}
	eU = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	eV = eU&255 | cq<<14
	if 0 <= eU {
		goto bx
	}
	eX = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	eY = eX&255 | cr<<14
	eZ = eV & 2080895
	if 0 <= eX {
		goto by
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	e0 = 15
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(eY<<8&532709120|(id|eZ<<(uint(e0)%32))) | base.I64_extend_i32_u(int32(uint32(eS)>>3)&e0|bd<<4)<<32
	I = 9
e:
	aj = I
s:
	if cn <= aj {
		goto bz
	}
	be = aj
bA:
	u = o + be
	ie = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if 0 <= ie {
		bh = 1
		goto t
	}
	ig = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if 0 <= ig {
		bh = 2
		goto t
	}
	ih = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if 0 <= ih {
		bh = 3
		goto t
	}
	J = b + 280
	cs = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if 0 <= cs {
		goto bB
	}
	e1 = 255
	e2 = cs & e1
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	ct = e3 & e1
	if 0 <= e3 {
		goto bC
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	aE = (e4&127 | e2<<14) & 2080895
	if 0 <= e4 {
		goto bD
	}
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	bf = (ct<<14 | e5&127) & 2080895
	if 0 <= e5 {
		goto bE
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	cu = e6 | aE<<14
	e7 = base.I32_extend8_s(e6)
	if 0 <= e7 {
		goto bF
	}
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(u)+5)))
	cv = e8&255 | bf<<14
	bg = bf | aE<<7
	if 0 <= e8 {
		goto bG
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(u)+6)))
	fa = e9&255 | cu<<14
	if 0 <= e9 {
		goto bH
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(u)+7)))
	fd = fc&255 | cv<<14
	fe = fa & 2080895
	if 0 <= fc {
		goto bI
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	ff = 15
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(fd<<8&532709120|(ii|fe<<(uint(ff)%32))) | base.I64_extend_i32_u(int32(uint32(e7)>>3)&ff|bg<<4)<<32
	K = 9
f:
	bh = K
t:
	fg = be + bh
	if fg <= cn {
		be = fg
		goto bA
	}
	ak = be
E:
	if ak != 0 {
		goto bJ
	}
bK:
	fh = ak + aC
	fi = ak + cm
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fi
	if an <= fi+eL {
		goto bL
	}
bM:
	if fh < T {
		aC = fh
		goto bq
	}
D:
	cw = aB + T
F:
	aG = cw
	bq = e
	aH = z
	bj = dD
	goto q
bN:
	g = n + 2
	z = 0
	goto c
aU:
	if l <= n {
		g = n
		z = l
		goto c
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	if gI != 0 {
		g = n
		z = l
		goto c
	}
	gJ = Fn21126(m, r, ac, ar, ad, e)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if gJ != 0 {
		g = n
		z = l
		goto c
	}
	aW = n + 1
	if l <= aW {
		goto bO
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aW+y))))
	if gL == 0 {
		goto bN
	}
	aG = aW
	bq = aN
	aH = l
	bj = ae
	goto q
bO:
	aG = aW
	bq = aN
	aH = l
	bj = ae
	goto q
aV:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if gQ != 1 {
		g = n
		z = l
		goto c
	}
	goto aW
aX:
	Fn21125(m, r, b+16, ad, ar)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dD = 1
	goto aY
aZ:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dF = 8
	gU = aX<<(uint(dF)%32) | int32(uint32(aX&65280)>>(uint(dF)%32))
	*(*uint16)(unsafe.Add(a, uint32(dE))) = uint16(gU)
	i = aX + dE
	if uint64(e) <= 127 {
		goto bP
	}
	if uint64(e) <= 16383 {
		goto bQ
	}
	if uint64(e) <= 72057594037927935 {
		goto bR
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(e)
	bS = base.I32_wrap_i64(e)
	Q = 128
	g6 = int32(uint32(bS)>>8) | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(g6)
	g7 = int32(uint32(bS)>>15) | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(g7)
	g8 = int32(uint32(bS)>>22) | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(g8)
	g9 = base.I32_wrap_i64(int64(uint64(e)>>29)) | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(g9)
	ha = base.I32_wrap_i64(int64(uint64(e)>>36)) | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(ha)
	hb = base.I32_wrap_i64(int64(uint64(e)>>43)) | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(hb)
	hc = base.I32_wrap_i64(int64(uint64(e)>>50)) | Q
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(hc)
	hd = base.I32_wrap_i64(int64(uint64(e)>>57)) | Q
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(hd)
	dR = 9
bS:
	bT = dR
G:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(he)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + bT
	Fn21127(m, r, b+16, e)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto a4
bP:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(e)
	bT = 1
	goto G
bQ:
	dG = base.I32_wrap_i64(e)
	gV = dG & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(gV)
	gW = int32(uint32(dG)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gW)
	bT = 2
	goto G
bR:
	gX = m.G0
	au = gX - 16
	cI = e
	av = 1
	bL = au + 3
	aY = 0
bT:
	gY = base.I32_wrap_i64(cI) | 128
	*(*uint8)(unsafe.Add(a, uint32(aY+(au+6)))) = uint8(gY)
	bM = 1
	bN = aY + bM
	fE = int64(uint64(cI) >> 7)
	if fE != 0 {
		cI = fE
		av = av + bM
		bL = bL + bM
		aY = bN
		goto bT
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+6)))
	g0 = gZ & 127
	*(*uint8)(unsafe.Add(a, uint32(au)+6)) = uint8(g0)
	dH = av & 3
	dI = 0
	if 4 <= uint32(av) {
		goto bU
	}
	dN = aY
	dO = dI
bV:
	bP = i + dO
	bQ = au + 6 + dN
	dP = dH
bW:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(g5)
	bR = 1
	dQ = dP - bR
	if dQ != 0 {
		bP = bP + bR
		bQ = bQ - bR
		dP = dQ
		goto bW
	}
bX:
	dR = bN
	goto bS
bU:
	af = bL
	bO = dI
bY:
	aZ = i + bO
	dJ = 3
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(af+dJ))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(g1)
	dK = 1
	dL = 2
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(af+dL))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+dK))) = uint8(g2)
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(af+dK))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+dL))) = uint8(g3)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+dJ))) = uint8(g4)
	dM = 4
	a0 = bO + dM
	if av&-4 != a0 {
		af = af - dM
		bO = a0
		goto bY
	}
	if dH == 0 {
		goto bX
	}
	dN = a0 ^ -1 + bN
	dO = a0
	goto bV
a0:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	b2 = 1
	goto y
a1:
	dT = base.I32_wrap_i64(q)
	hh = dT & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(hh)
	hi = int32(uint32(dT)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(hi)
	b2 = 2
	goto y
a2:
	hj = m.G0
	aw = hj - 16
	cJ = q
	ax = 1
	bU = aw + 3
	a1 = 0
bZ:
	hk = base.I32_wrap_i64(cJ) | 128
	*(*uint8)(unsafe.Add(a, uint32(a1+(aw+6)))) = uint8(hk)
	bV = 1
	bW = a1 + bV
	fF = int64(uint64(cJ) >> 7)
	if fF != 0 {
		cJ = fF
		ax = ax + bV
		bU = bU + bV
		a1 = bW
		goto bZ
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+6)))
	hm = hl & 127
	*(*uint8)(unsafe.Add(a, uint32(aw)+6)) = uint8(hm)
	dU = ax & 3
	dV = 0
	if 4 <= uint32(ax) {
		goto b0
	}
	d0 = a1
	d1 = dV
b1:
	bY = j + d1
	bZ = aw + 6 + d0
	d2 = dU
b2:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(hr)
	b0 = 1
	d3 = d2 - b0
	if d3 != 0 {
		bY = bY + b0
		bZ = bZ - b0
		d2 = d3
		goto b2
	}
b3:
	d4 = bW
	goto a3
b0:
	ag = bU
	bX = dV
b4:
	a2 = j + bX
	dW = 3
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ag+dW))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(hn)
	dX = 1
	dY = 2
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(ag+dY))))
	*(*uint8)(unsafe.Add(a, uint32(a2+dX))) = uint8(ho)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ag+dX))))
	*(*uint8)(unsafe.Add(a, uint32(a2+dY))) = uint8(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(a2+dW))) = uint8(hq)
	dZ = 4
	a3 = bX + dZ
	if ax&-4 != a3 {
		ag = ag - dZ
		bX = a3
		goto b4
	}
	if dU == 0 {
		goto b3
	}
	d0 = a3 ^ -1 + bW
	d1 = a3
	goto b1
m:
	il = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if il+bi < an {
		cw = aF
		goto F
	}
	Fn21128(m, r, b+16)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	cw = aF
	goto F
H:
	bi = b3
	aF = b4
	goto m
a5:
	if z <= g {
		goto b5
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(g+y))))
	if hC != 0 {
		bi = a4
		aF = g
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hD = 0
	*(*uint8)(unsafe.Add(a, uint32(d5+a4))) = uint8(hD)
	d6 = 1
	b3 = a4 + d6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b4 = g + d6
	if z <= b4 {
		goto H
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(b4+y))))
	if hE != 0 {
		goto H
	}
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(d5+b3))) = uint8(hF)
	d7 = 2
	d8 = a4 + d7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	bi = d8
	aF = g + d7
	goto m
b5:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bi = hB
	aF = g
	goto m
a6:
	A = b5<<7&16256 | eb
	ah = 2
	goto r
a7:
	A = eb<<7&16256 | b5<<14&2080768 | ec
	ah = 3
	goto r
a8:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(b6) & 255
	G = 1
	goto d
a9:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(ee<<7&16256 | b7)
	G = 2
	goto d
ba:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(ay | b7<<7&16256)
	G = 3
	goto d
bb:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(a5 | ay<<7)
	G = 4
	goto d
bc:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(b8|a5<<7) | base.I64_extend_i32_u(int32(uint32(ay)>>18))<<32
	G = 5
	goto d
bd:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(b9|b8<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a6)>>18))<<32
	G = 6
	goto d
be:
	en = 7
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(em&-266354561|b9<<(uint(en)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a6)>>11))<<32
	G = en
	goto d
bf:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(ep&-266354561|eq<<7) | base.I64_extend_i32_u(int32(uint32(a6)>>4))<<32
	G = 8
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(s))) = 7
	bb = a7
	aB = ah + g
	T = ca
	goto C
z:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = h6
	aB = g
	T = ah + ca
	goto C
bg:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eu = hI
	goto bk
bh:
	et = cb
	goto bi
bl:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ev)
	cl = 1
	goto B
bm:
	hN = A & 126
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(hN)
	hO = int32(uint32(A)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(hO)
	cl = 2
	goto B
bn:
	hP = m.G0
	az = hP - 16
	cK = N
	aA = 1
	cd = az + 3
	a8 = 0
b6:
	hQ = base.I32_wrap_i64(cK) | 128
	*(*uint8)(unsafe.Add(a, uint32(a8+(az+6)))) = uint8(hQ)
	ce = 1
	cf = a8 + ce
	fG = int64(uint64(cK) >> 7)
	if fG != 0 {
		cK = fG
		aA = aA + ce
		cd = cd + ce
		a8 = cf
		goto b6
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(az)+6)))
	hS = hR & 127
	*(*uint8)(unsafe.Add(a, uint32(az)+6)) = uint8(hS)
	ew = aA & 3
	ex = 0
	if 4 <= uint32(aA) {
		goto b7
	}
	eC = a8
	eD = ex
b8:
	ch = k + eD
	ci = az + 6 + eC
	eE = ew
b9:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(hX)
	cj = 1
	eF = eE - cj
	if eF != 0 {
		ch = ch + cj
		ci = ci - cj
		eE = eF
		goto b9
	}
ca:
	eG = cf
	goto bo
b7:
	ai = cd
	cg = ex
cb:
	a9 = k + cg
	ey = 3
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ey))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(hT)
	ez = 1
	eA = 2
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(ai+eA))))
	*(*uint8)(unsafe.Add(a, uint32(a9+ez))) = uint8(hU)
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ai+ez))))
	*(*uint8)(unsafe.Add(a, uint32(a9+eA))) = uint8(hV)
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(a9+ey))) = uint8(hW)
	eB = 4
	ba = cg + eB
	if aA&-4 != ba {
		ai = ai - eB
		cg = ba
		goto cb
	}
	if ew == 0 {
		goto ca
	}
	eC = ba ^ -1 + cf
	eD = ba
	goto b8
bp:
	if T != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	goto D
cc:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, h8+bb, aB+y, T)
	goto cd
br:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(co) & 255
	I = 1
	goto e
bs:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(eN<<7&16256 | cp)
	I = 2
	goto e
bt:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(aD | cp<<7&16256)
	I = 3
	goto e
bu:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(bc | aD<<7)
	I = 4
	goto e
bv:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(cq|bc<<7) | base.I64_extend_i32_u(int32(uint32(aD)>>18))<<32
	I = 5
	goto e
bw:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(cr|cq<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bd)>>18))<<32
	I = 6
	goto e
bx:
	eW = 7
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(eV&-266354561|cr<<(uint(eW)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bd)>>11))<<32
	I = eW
	goto e
by:
	*(*int64)(unsafe.Add(a, uint32(H))) = base.I64_extend_i32_u(eY&-266354561|eZ<<7) | base.I64_extend_i32_u(int32(uint32(bd)>>4))<<32
	I = 8
	goto e
bz:
	ak = aj
	goto E
bB:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(cs) & 255
	K = 1
	goto f
bC:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(e2<<7&16256 | ct)
	K = 2
	goto f
bD:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(aE | ct<<7&16256)
	K = 3
	goto f
bE:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(bf | aE<<7)
	K = 4
	goto f
bF:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(cu|bf<<7) | base.I64_extend_i32_u(int32(uint32(aE)>>18))<<32
	K = 5
	goto f
bG:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(cv|cu<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bg)>>18))<<32
	K = 6
	goto f
bH:
	fb = 7
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(fa&-266354561|cv<<(uint(fb)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bg)>>11))<<32
	K = fb
	goto f
bI:
	*(*int64)(unsafe.Add(a, uint32(J))) = base.I64_extend_i32_u(fd&-266354561|fe<<7) | base.I64_extend_i32_u(int32(uint32(bg)>>4))<<32
	K = 8
	goto f
bJ:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, ij+cm, aC+eJ, ak)
	goto bK
bL:
	Fn21128(m, r, b+16)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto bM
ad:
	Fn21130(m, B, p+12)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = ir
	goto ae
ce:
	iy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	Y = bl + iy*56
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+48)) = Z
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(Y))) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = bl
	iz = *(*int32)(unsafe.Add(a, uint32(B)))
	if iz != 0 {
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)+36))
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fk + fl
	al = bl + fk*56
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(al))) = X
	fH = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if fH != 0 {
		goto cf
	}
cg:
	iA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = iA + 1
	goto n
af:
	fj = 56
	bl = Fn19865(m, it, base.I64_extend_i32_u(iu*fj+fj))
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if bl != 0 {
		goto ce
	}
	goto ag
cf:
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = fH
	jv = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = jv
	jw = int64(*(*int32)(unsafe.Add(a, uint32(x)+40)))
	*(*int64)(unsafe.Add(a, uint32(al)+48)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = jx + 1
	goto cg
ah:
	Fn21017(m, c, 0)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto k
ai:
	Fn21017(m, c, 0)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto k
w:
	fo = *(*int32)(unsafe.Add(a, uint32(V)))
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = fo - fp
	if fp < fo {
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if 0 < fq {
		goto ch
	}
ci:
	i5 = *(*int32)(unsafe.Add(a, _consts[106]))
	if i5 != 0 {
		goto cj
	}
ck:
	jd = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[jd].(func(*base.Module, int32))(m, V)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto k
o:
	Fn21017(m, c, bn)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	V = bn
	goto w
ch:
	cD = V + 40
	fr = 0
	fs = fq
cl:
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE != 0 {
		goto cm
	}
	cF = fs
cn:
	ft = fr + 1
	if ft < cF {
		cD = cD + 12
		fr = ft
		fs = cF
		goto cl
	}
	goto ci
cm:
	iU = *(*int32)(unsafe.Add(a, _consts[106]))
	if iU != 0 {
		goto co
	}
cp:
	i2 = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[i2].(func(*base.Module, int32))(m, cE)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(V)+28))
	cF = i4
	goto cn
co:
	iV = *(*int32)(unsafe.Add(a, _consts[108]))
	iW = m.T0[iV].(func(*base.Module, int32) int32)(m, cE)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = 25702016
	iZ = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = iZ - iW
	i0 = 25702052
	i1 = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = i1 - 1
	goto cp
cj:
	i6 = *(*int32)(unsafe.Add(a, _consts[108]))
	i7 = m.T0[i6].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = 25702016
	ja = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = ja - i7
	jb = 25702052
	jc = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = jc - 1
	goto ck
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if 0 < cG {
		goto cq
	}
	fz = cG
cr:
	fA = fz << 2
	if fA != 0 {
		goto cs
	}
ct:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fB
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = fB
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	aM = v
	goto l
cq:
	fv = cG
	cH = 0
cu:
	jf = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(jf+cH<<2)))
	if fw != 0 {
		goto cv
	}
	bp = fv
cw:
	fy = cH + 1
	if fy < bp {
		fv = bp
		cH = fy
		goto cu
	}
	fz = bp
	goto cr
cv:
	bo = fw
cx:
	fx = *(*int32)(unsafe.Add(a, uint32(bo)))
	jg = *(*int32)(unsafe.Add(a, _consts[106]))
	if jg != 0 {
		goto cy
	}
cz:
	jo = *(*int32)(unsafe.Add(a, _consts[107]))
	m.T0[jo].(func(*base.Module, int32))(m, bo)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if fx != 0 {
		bo = fx
		goto cx
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bp = jq
	goto cw
cy:
	jh = *(*int32)(unsafe.Add(a, _consts[108]))
	ji = m.T0[jh].(func(*base.Module, int32) int32)(m, bo)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	jk = 25702016
	jl = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = jl - ji
	jm = 25702052
	jn = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = jn - 1
	goto cz
cs:
	jr = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	base.MemoryFill(m, jr, int32(0), fA)
	goto ct
al:
	jt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if jt == 0 {
		aM = v
		goto l
	}
	goto x
	goto x
}
func Fn23652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, dl, b, dm, dn, do, dp, dq, dr, j, ds, aX, J, aY, K, dt int32
	var du, dv, u, dw, aZ, dx, dy, dz, dA, dB, dC, dD, dE, ae, a0, dF int32
	var dG, af, dH, dI, dJ, dK, dL, dM, dN, a1, a2, dO, dP, dQ, dR, dS int32
	var a3, dT, r, dU, s, dV, ag, dW, a4, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, z, bi, bj, bk, A, bl, v, B, L, d8, w, d9, ea, bm, eb int32
	var ec, bn, ed, ee, bo, ef, eg, bp, eh, ei, bq, ej, ek, br, bs, t int32
	var bt, k, p, el, bu, N, em, en, ah, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ai, d, e, aj, ak, bv, ez, bw, eA, eB, eC, eD int32
	var eE, bx, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var by, bz, bA, bB, al, eT, eU, bC, am, bD, eV, eW, eX, eY, eZ, e0 int32
	var an, bE, e1, ao, bF, e2, bG, bH, e3, e4, e5, e6, ap, bI, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, aq, fn int32
	var fo, bJ, O, fp, fq, fr, bK, bL, C, fs, bM, bN, bO, ft, fu, fv int32
	var bP, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, f, g, fH, fI int32
	var fJ, fK, bQ, fL, fM, fN, bR, fO, fP, fQ, fR, fS, fT, fU, fV, bS int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, bT, f4, f5, f6, f7, f8, ar, bU int32
	var f9, bV, ga, gb, gc, as, gd, ge, gf, gg, gh, gi, l, at, P, au int32
	var D, bW, gj, gk, av, gl, gm, gn, gp, gq, gr, gs, gt, gu, bX, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, Q, aw, gE, c, gF, bY, gG, gH int32
	var ax, ay, gI, bZ, az, b0, gJ, aA, R, aB, b1, S, gK, b2, b3, b4 int32
	var b5, gL, aC, aD, b6, x, gM, aE, aF, gN, b7, gO, h, gP, b8, gQ int32
	var gR, gS, T, b9, gT, gU, aG, ca, gV, cb, gW, cc, cd, gX, gY, ce int32
	var gZ, cf, cg, ch, g0, g1, U, aH, ci, g2, aI, V, cj, ck, aJ, cl int32
	var W, g3, cm, cn, co, cp, g4, aK, aL, E, g5, aM, cq, g6, cr, g7 int32
	var i, g8, cs, g9, ha, hb, X, ct, hc, cu, hd, he, cv, hf, cw, cx int32
	var hg, hh, cy, hi, aN, cz, hj, cA, hk, cB, hl, hm, aO, hn, cC, cD int32
	var ho, hp, aP, aQ, Y, hq, aR, hr, Z, aS, cE, cF, cG, cH, cI, cJ int32
	var cK, hs, ht, hu, hv, cL, hw, hx, aT, hy, cM, cN, cO, hz, hA, cP int32
	var F, G, hB, hC, hD, y, hE, cQ, hF, hG, cR, hH, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, cS, hT, hU, hV, hW, cT, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, h7, cU, cV, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, H, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, aU, cW, cX, cY, aa, ab, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, cZ, aV, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, c0 int32
	var c1, ac, c2, c3, c4, c5, c6, c7, c8, c9, da, db, jn, n, o, ad int32
	var jo, dc, dd, jp, jq, jr, js, jt, ju, jv, jw, de, q, aW, jx, jy int32
	var jz, jA, jB, jC, df, jD, dg, dh, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, di, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, dj, jZ, j0, dk, j1, j2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dB, d1, d3, er, ex, eA, eY, e5, fa, fc, fu, fA, fC, fJ, fQ, fS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fU, fY, f0, f2, f6, gd, gf, gh, gn, gr, gt, gG, g0, hg, ho, hs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hu, hz, hB, hL, hN, hP, hU, h1, h3, h5, h8, ia, ic, ie, ih, ij
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = il, in, ir, it, iv, ix, iz, iB, iD, iF, iH, iJ, iL, iN, iP, iR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iT, iV, iX, iZ, i1, i3, i5, i7, i9, jb, jd, jf, jh, jj, jl, jp
	_, _, _, _, _, _, _, _, _, _, _, _ = jt, jv, jz, jB, jE, jG, jI, jK, jM, jR, jT, jV
	I = 0
	dl = m.G0
	b = dl - 2688
	m.G0 = b
	dm = *(*int32)(unsafe.Add(a, uint32(l5)))
	if I < dm {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dn == 2 {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if do == 0 {
		goto I
	}
J:
	j = b + 2656
	ds = 17
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(ds)
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(j))) = 23903124
	J = b + 2648
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aY != 0 {
		goto K
	}
	K = 9355702
L:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K == 0 {
		goto M
	}
	dt = Fn27955(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = dt
N:
	jX = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jX
	du = Fn23432(m, b+56, j)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto O
	}
	ae = b + 2576
	a0 = 8546429
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0
	dF = Fn27955(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = dF
	jY = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jY
	Fn23653(m, b+2584, b+48, l1, l2, l5)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2516)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+2512)) = 24307284
	Fn25954(m, b+2508, b+2584, af, af, l5)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if dI <= 0 {
		goto P
	}
Q:
	jR = Fn25953(m, b+2508)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = Fn26647(m, b+2584)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
m:
	jV = Fn23435(m, j)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
e:
	m.G0 = b + 2688
	return
H:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	goto e
I:
	Fn23595(m, l0, l5)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < dq {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if dr == 0 {
		goto e
	}
	goto J
a:
	return
K:
	K = aY
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	goto N
O:
	u = b + 1216
	dw = 17
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(dw)
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(u))) = 23903124
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	dz = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, j, u)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = Fn23435(m, u)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dz != 0 {
		goto m
	}
	Fn23644(m, l1, j, l2, l3, l4, l5)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn23645(m, l1, j, l4, l5)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto m
P:
	Fn26629(m, l4)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2448)) = 0
	Fn26629(m, l4 - -64)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2452)) = 0
	Fn26629(m, l4+128)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2456)) = 0
	Fn26629(m, l4+192)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2460)) = 0
	Fn26629(m, l4+256)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+324)))
	if a1&1 != 0 {
		goto R
	}
	a2 = a1 & 30
S:
	*(*uint16)(unsafe.Add(a, uint32(l4)+324)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	Fn26629(m, l4+384)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = 0
	Fn26629(m, l4+448)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = 0
	Fn26629(m, l4+512)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = 0
	Fn26629(m, l4+576)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2484)) = 0
	Fn26629(m, l4+640)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2488)) = 0
	a3 = l4 + 704
	Fn26629(m, a3)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2492)) = 0
	r = Fn23651(m, b+2328, l1, 8715850, 8546429)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	s = Fn23651(m, b+2208, l1, 8800989, 8546429)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ag = Fn23651(m, b+2088, l1, 8800989, 8595764)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if dj == 0 {
		goto n
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 377
	Fn25401(m, b+368, dj, l5)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = dZ
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jZ
	Fn26649(m, b+1216, b+40)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn26655(m, a3, b+1216)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = Fn26647(m, b+1216)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	if d5 == 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Fn25407(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < a5 {
		goto T
	}
	ac = I
U:
	j2 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if j2 == 0 {
		goto o
	}
	c2 = 0
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if c3&1 == c2 {
		n = c3
		o = c2
		goto b
	}
	c4 = 1
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+68)))
	if c5&c4 == 0 {
		n = c5
		o = c4
		goto b
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+132)))
	if c6&1 == 0 {
		n = c6
		o = 2
		goto b
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+196)))
	if c7&1 == 0 {
		n = c7
		o = 3
		goto b
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+260)))
	if c8&1 == 0 {
		n = c8
		o = 4
		goto b
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+324)))
	if c9&1 == 0 {
		n = c9
		o = 5
		goto b
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+388)))
	if da&1 == 0 {
		n = da
		o = 6
		goto b
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+452)))
	if db&1 == 0 {
		n = db
		o = 7
		goto b
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(l4-60))))
	n = jn
	o = -1
b:
	ad = l4 + o<<6
	jo = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dc = base.I32_extend16_s(n)
	if dc < 0 {
		goto V
	}
	dd = dc >> 5
W:
	if dd == 0 {
		goto X
	}
	jr = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1220)) = uint16(jr)
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = 24307284
	Fn25957(m, b+2508, l4+704, ad, b+1216, l5)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = Fn26653(m, ad, b+1216)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = Fn26647(m, b+1216)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
o:
	de = ac & 65535
	q = l4
	aW = 0
Y:
	jx = *(*int32)(unsafe.Add(a, uint32(b+2448+aW)))
	switch jx - 2 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
p:
	di = aW + 4
	if di != 32 {
		q = q - -64
		aW = di
		goto Y
	}
q:
	Fn23658(m, ag)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	Fn23658(m, s)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	Fn23658(m, r)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto Q
R:
	a2 = 2
	goto S
T:
	a6 = b + 1280
	a7 = b + 1344
	a8 = b + 1408
	a9 = b + 1472
	ba = b + 1536
	bb = b + 1600
	bc = b + 1664
	bd = b + 1728
	be = b + 1792
	bf = b + 1856
	bg = b + 1920
	bh = b + 688
	z = b + 1008
	bi = b + 134
	bj = b + 140
	bk = b + 137
	A = l3
	bl = a5
	v = I
	B = 9355702
	L = I
ab:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d8+v<<2)))
	if v < bl-1 {
		goto ac
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)+64))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if ei != 0 {
		goto ad
	}
	bq = eh
ae:
	ej = *(*int32)(unsafe.Add(a, uint32(r)+64))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if ek != 0 {
		goto af
	}
	br = ej
ag:
	bs = A
	t = bq
	bt = B
	k = br
ah:
	p = b + 2068
	el = 17
	*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(el)
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(p))) = 23903124
	N = b + 2060
	em = *(*int32)(unsafe.Add(a, _consts[111]))
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(em+en<<2)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ah
	if ah == 0 {
		goto ai
	}
	eo = Fn27955(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = eo
aj:
	j0 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j0
	ep = Fn23432(m, b+32, p)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto ak
	}
	Fn23649(m, b+1996, l1, p, l5)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l5)))
	ev = Fn23647(m, b+1996, eu)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = Fn26647(m, b+1996)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1924)) = uint16(d)
	e = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1860)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1796)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1792)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1732)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1728)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1668)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1664)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1604)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1600)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1540)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1476)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1412)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1348)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1284)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1280)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1220)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = e
	aj = base.B2i32(ai == 1)
	if aj == 0 {
		goto al
	}
	bL = t
am:
	C = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fs = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1148)) = uint16(fs)
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = 24307284
	bM = base.B2i32(C == 30)
	if C == 30 {
		goto r
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bN)
	if uint32(C+59) < 8 {
		goto an
	}
	bO = 10
ao:
	Fn25401(m, b+128, base.I64_extend_i32_s(bO), l5)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = Fn25400(m, b+128, 112, l5)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if uint32(C+59) < 8 {
		goto ap
	}
	bP = -30
aq:
	Fn25401(m, b+128, base.I64_extend_i32_s(bP+C), l5)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+1140)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = fy
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j1
	Fn23653(m, b+368, b+24, l1, l2, l5)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = Fn26655(m, b+1144, b+368)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = Fn26647(m, b+368)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 30
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if fE == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25407(m, fF)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
r:
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1076)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+948)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+884)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+820)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+756)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+692)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+628)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+564)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+500)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+436)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(f)
	g = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g
	Fn23605(m, b+128, w, l5)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn23644(m, l1, b+128, l2, bL, b+368, l5)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = Fn23435(m, b+128)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bQ = 0
	fL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bQ < fL {
		aa = bQ
		ab = L
		goto h
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1012)))
	if fM&1 == 0 {
		goto ar
	}
as:
	l = l4
	at = 0
	P = b + 2448
	au = b + 368 | 4
	D = L
at:
	bW = l + 4
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if gj&1 != 0 {
		goto au
	}
av:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gw != 0 {
		goto aw
	}
	aw = at
ax:
	gE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(gE)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 24307284
	c = Fn26640(m, b+128, b+368+aw<<6)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+132)))
	if bY&1 == 0 {
		ay = bY
		goto s
	}
	gG = Fn26653(m, c, bh)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+132)))
	if ax&1 == 0 {
		ay = ax
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	ay = ax
s:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bZ = 0
	az = 3
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if b0&1 != 0 {
		goto ay
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = base.I32_extend16_s(b0)
	if aA < 0 {
		goto az
	}
	R = aA >> 5
aA:
	if bZ < R {
		goto aB
	}
	aB = R
aC:
	b1 = R - aB
	if az < b1 {
		goto aD
	}
	S = b1
aE:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b2 = 23909790
	if az != S {
		goto aF
	}
	b3 = 1
	if S == 0 {
		aC = b3
		goto t
	}
	if aA&2 != 0 {
		goto aG
	}
	b4 = gK
aH:
	b5 = aB<<1 + b4
	if b5 == b2 {
		aC = b3
		goto t
	}
	gL = Fn26903(m, b5, b2, S)
	a = m.M
	aC = base.B2i32(gL == 0)
t:
	aD = aC
u:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23909790
	b6 = base.I32_extend16_s(ay)
	if b6 < 0 {
		goto aI
	}
	x = b6 >> 5
aJ:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if aE < 0 {
		goto aK
	}
	aF = aE >> 5
aL:
	if aD != 0 {
		goto aM
	}
	U = 3
	aH = aF - U
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ci&1 != 0 {
		goto aN
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = base.I32_extend16_s(ci)
	if aI < 0 {
		goto aO
	}
	V = aI >> 5
aP:
	if aH < V {
		goto aQ
	}
	cj = V
aR:
	ck = 0
	if ck <= aH {
		goto aS
	}
	aJ = ck
aT:
	cl = V - aJ
	if U < cl {
		goto aU
	}
	W = cl
aV:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = 23909790
	if U != W {
		goto aW
	}
	cn = 1
	if W == 0 {
		aK = cn
		goto v
	}
	if aI&2 != 0 {
		goto aX
	}
	co = g3
aY:
	cp = aJ<<1 + co
	if cp == cm {
		aK = cn
		goto v
	}
	g4 = Fn26903(m, cp, cm, W)
	a = m.M
	aK = base.B2i32(g4 == 0)
v:
	aL = aK
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23909790
	if aL != 0 {
		goto aZ
	}
	aP = 1
	aQ = x - 2
	Y = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if Y&1 != 0 {
		cK = -1
		goto a0
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Y&2 != 0 {
		goto a1
	}
	aR = hq
a2:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y < 0 {
		goto a3
	}
	Z = Y >> 5
a4:
	if aP < Z {
		goto a5
	}
	aS = Z
a6:
	cE = Z - aS
	if aQ < cE {
		goto a7
	}
	cF = cE
a8:
	cG = 0
	if cG <= aQ {
		goto a9
	}
	cH = cG
ba:
	cI = Fn26890(m, aR+aS<<1, cH, 23909790, 3)
	a = m.M
	if cI != 0 {
		goto bb
	}
	cJ = -1
bc:
	cK = cJ
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23909790
	hs = Fn26653(m, b+304, c)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if cK == -1 {
		F = 0
		G = aP
		goto c
	}
	hu = Fn26647(m, c)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	H = D
f:
	in = Fn26647(m, b+304)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	aa = 0
	ab = H
h:
	ix = Fn26647(m, b+1072)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = Fn26647(m, z)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	iB = Fn26647(m, b+944)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = Fn26647(m, b+880)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = Fn26647(m, b+816)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = Fn26647(m, b+752)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = Fn26647(m, bh)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = Fn26647(m, b+624)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	iN = Fn26647(m, b+560)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = Fn26647(m, b+496)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = Fn26647(m, b+432)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = Fn26647(m, b+368)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	iV = Fn26647(m, b+1144)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	cZ = aa
	aV = ab
bd:
	iX = Fn26647(m, bg)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = Fn26647(m, bf)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	i1 = Fn26647(m, be)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = Fn26647(m, bd)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i5 = Fn26647(m, bc)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	i7 = Fn26647(m, bb)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = Fn26647(m, ba)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = Fn26647(m, a9)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	jd = Fn26647(m, a8)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = Fn26647(m, a7)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = Fn26647(m, a6)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = Fn26647(m, b+1216)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = Fn23435(m, p)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if cZ == 0 {
		goto q
	}
	c0 = v + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c0 < c1 {
		A = bs
		bl = c1
		v = c0
		B = bt
		L = aV
		goto ab
	}
	ac = aV
	goto U
ac:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ea != 0 {
		goto be
	}
	bm = d9
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ec != 0 {
		goto bg
	}
	bn = eb
bh:
	ed = *(*int32)(unsafe.Add(a, uint32(r)+64))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if ee != 0 {
		goto bi
	}
	bo = ed
bj:
	ef = *(*int32)(unsafe.Add(a, uint32(s)+64))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if eg != 0 {
		goto bk
	}
	bp = ef
bl:
	bs = bp
	t = bm
	bt = bo
	k = bn
	goto ah
be:
	bm = A
	goto bf
bg:
	bn = B
	goto bh
bi:
	bo = B
	goto bj
bk:
	bp = A
	goto bl
ad:
	bq = A
	goto ae
af:
	br = B
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 0
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	er = Fn23435(m, p)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto q
al:
	ak = b + 1208
	bv = 8595755
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv
	ez = Fn27955(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ez
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bw)
	dk = *(*int64)(unsafe.Add(a, uint32(ak)))
	eA = Fn25397(m, b+128, base.I32_wrap_i64(dk), base.I32_wrap_i64(int64(uint64(dk)>>32)), l5)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	Fn25401(m, b+128, base.I64_extend_i32_s(ai), l5)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = 23910280
	bx = b + 1216
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = bx
	Fn26629(m, bx)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn26629(m, a6)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn26629(m, a7)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn26629(m, a8)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn26629(m, a9)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn26629(m, ba)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn26629(m, bb)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn26629(m, bc)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn26629(m, bd)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	Fn26629(m, be)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn26629(m, bf)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn26629(m, bg)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch eR {
	case 0:
		bA = 9355702
		goto x
	case 1:
		goto bm
	case 2:
		goto bn
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	al = Fn26784(m, 8473429, bB, l5)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < eU {
		goto z
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 377
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(bC)
	am = b + 304
	bD = 8507061
	*(*int32)(unsafe.Add(a, uint32(am))) = bD
	eV = Fn27955(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eY = Fn25397(m, b+368, eW, eX, l5)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch e0 {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
bq:
	ap = b + 2672
	bI = 9215187
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI
	e7 = Fn27955(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+2676))
	fa = Fn25397(m, b+368, e8, e9, l5)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = Fn25397(m, b+368, eE, eD, l5)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+2668)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Fn26788(m, al, ff, b+1144, b+2668)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fh == 1 {
		goto br
	}
bs:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	if fj == 0 {
		goto z
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+368))
	Fn25407(m, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
z:
	if al != 0 {
		goto bt
	}
bu:
	aq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aq {
		goto bv
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if fo != 0 {
		goto bw
	}
	bJ = fn
bx:
	O = bJ
i:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if fp != 0 {
		goto by
	}
bz:
	bK = 0
	if bK < aq {
		cZ = bK
		aV = L
		goto bd
	}
	bL = O
	goto am
x:
	bB = bA
	goto y
bm:
	bA = l1 + 19
	goto x
bn:
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	by = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if by != 0 {
		goto bA
	}
	bz = 9355702
bB:
	bB = bz
	goto y
bA:
	bz = by
	goto bB
A:
	e3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	e5 = Fn25397(m, b+368, e3, e4, l5)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto bq
bp:
	ao = b + 2680
	bF = 8448655
	*(*int32)(unsafe.Add(a, uint32(ao))) = bF
	e2 = Fn27955(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = e2
	bG = ao
	bH = b + 2684
	goto A
bo:
	an = b - -64
	bE = 8423026
	*(*int32)(unsafe.Add(a, uint32(an))) = bE
	e1 = Fn27955(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = e1
	bG = an
	bH = b + 68
	goto A
br:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+2668))
	*(*int32)(unsafe.Add(a, uint32(l5))) = fi
	goto bs
bt:
	Fn26767(m, al)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto bu
bv:
	if aq != 17 {
		O = t
		goto i
	}
	if ai < 4 {
		O = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 16
	O = t
	goto i
bw:
	bJ = t
	goto bx
by:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25407(m, fq)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto bz
an:
	bO = 1024
	goto ao
ap:
	bP = 60
	goto aq
ar:
	fN = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(fN)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24307284
	if bM == 0 {
		goto bC
	}
bD:
	if aj == 0 {
		goto bE
	}
bF:
	bT = Fn25528(m, b+196, l1)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn23650(m, b+304, bT, 8546429, l5)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = Fn25523(m, bT)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if ar < 0 {
		goto bG
	}
	bU = ar >> 5
bH:
	if bU == 1 {
		goto bI
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+644)))
	if gc&1 == 0 {
		goto g
	}
	as = b + 304
B:
	gd = Fn26653(m, l4+640, as)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
g:
	gf = Fn26647(m, b+304)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = Fn26647(m, b+128)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto as
bC:
	bR = Fn25528(m, b+268, l1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn23656(m, b+304, bR, 8417330, b+368, 0, l5)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = Fn26655(m, z, b+304)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = Fn26647(m, b+304)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = Fn25523(m, bR)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto bD
bE:
	bS = Fn25528(m, b+232, l1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	Fn23656(m, b+304, bS, 8595764, b+368, 0, l5)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = Fn26655(m, z, b+304)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = Fn26647(m, b+304)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = Fn25523(m, bS)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto bF
bG:
	bU = f8
	goto bH
bI:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ar&2 != 0 {
		goto bJ
	}
	bV = f9
bK:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	switch ga - 48 {
	case 0:
		goto bL
	case 1:
	default:
		goto g
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == gb-1 {
		as = z
		goto B
	}
	goto g
bL:
	if v == 0 {
		as = z
		goto B
	}
	goto g
bJ:
	bV = b + 310
	goto bK
bM:
	aa = cX
	ab = aU
	goto h
C:
	cW = -64
	cX = 1
	cY = at + cX
	if cY != 8 {
		l = l - cW
		at = cY
		P = P + 4
		au = au - cW
		D = aU
		goto at
	}
	goto bM
au:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gk&1 != 0 {
		aU = D
		goto C
	}
	av = Fn26640(m, b+128, l)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if gm&1 == 0 {
		goto D
	}
	gn = Fn26653(m, av, l4+320)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if gq&1 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
D:
	gr = Fn26655(m, l, av)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = Fn26647(m, av)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	bX = 0
	gv = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bX < gv {
		aa = bX
		ab = D
		goto h
	}
	goto av
aw:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch gx - 100 {
	case 0:
		goto bN
	default:
	case 3:
		goto bO
	case 12:
		goto bP
	}
d:
	gD = Fn24665(m, k, l5)
	a = m.M
	Q = gD
j:
	aw = Q
	goto ax
bP:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if gA != 101 {
		goto d
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if gB != 114 {
		goto d
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if gC != 0 {
		goto d
	}
	Q = 9
	goto j
bO:
	gz = Fn27948(m, k+1, 8615097)
	a = m.M
	if gz != 0 {
		goto d
	}
	Q = 10
	goto j
bN:
	gy = Fn27948(m, k+1, 8699847)
	a = m.M
	if gy != 0 {
		goto d
	}
	Q = 8
	goto j
ay:
	aD = 0
	goto u
az:
	R = gJ
	goto aA
aB:
	aB = bZ
	goto aC
aD:
	S = az
	goto aE
aF:
	aD = 0
	goto u
aG:
	b4 = c + 6
	goto aH
aI:
	x = gI
	goto aJ
aK:
	aF = gM
	goto aL
E:
	iv = Fn26647(m, b+304)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	aU = y
	goto C
bQ:
	ip = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(ip)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24307284
	Fn25957(m, b+2508, l, b+304, b+128, l5)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = Fn26653(m, l, b+128)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = Fn26647(m, b+128)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto E
c:
	hB = Fn26647(m, c)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(P)))
	if hD == 0 {
		goto bR
	}
	y = D
bS:
	if bM == 0 {
		goto bT
	}
bU:
	if aj == 0 {
		goto bV
	}
bW:
	h7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cU = int32(*(*int16)(unsafe.Add(a, uint32(bW))))
	if cU < 0 {
		goto bX
	}
	cV = cU >> 5
bY:
	if cV != 0 {
		goto bQ
	}
	h8 = Fn26653(m, l, b+304)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	goto E
F:
	F = cP
	G = 2
	goto c
bZ:
	cL = b + 304
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+4)))
	if hw&1 != 0 {
		goto b0
	}
b1:
	aT = 0
	hy = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if cM < aT {
		goto b2
	}
	cN = cM >> 5
b3:
	cO = 3
	hz = Fn26684(m, b+304, aT, cN, c, cO, x-cO)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	cP = aT
	goto F
aM:
	if 4 <= uint32(aF) {
		goto b4
	}
	h = 65535
b5:
	if uint32(h) <= 55295 {
		goto b6
	}
	if uint32(h) <= 65535 {
		goto b7
	}
	if 1114111 < uint32(h) {
		T = 4756
		goto k
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[112]))))
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+gR<<1)+uint32(_consts[113]))))
	T = h&31 + gS<<2
k:
	b9 = 1
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(b9)%32))+uint32(_consts[113]))))
	if int32(base.Ui32(int32(28672))>>(uint(gT)%32))&b9 == 0 {
		goto bZ
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if aG < 0 {
		goto b8
	}
	ca = aG >> 5
b9:
	if 4 <= uint32(ca) {
		goto ca
	}
	cc = 65535
cb:
	cd = b + 304
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+4)))
	if gX&1 != 0 {
		goto cc
	}
cd:
	ce = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if cf < ce {
		goto ce
	}
	cg = cf >> 5
cf:
	ch = 4
	g0 = Fn26684(m, b+304, ce, cg, c, ch, x-ch)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	cP = cc
	goto F
b4:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE&2 != 0 {
		goto cg
	}
	b7 = gN + 6
ch:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	h = gO
	goto b5
cg:
	b7 = bj
	goto ch
b6:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[113]))))
	T = h&31 + gP<<2
	goto k
b7:
	if uint32(h) < 56320 {
		goto ci
	}
	b8 = 0
cj:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+b8)+uint32(_consts[113]))))
	T = h&31 + gQ<<2
	goto k
ci:
	b8 = 640
	goto cj
b8:
	ca = gU
	goto b9
ca:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG&2 != 0 {
		goto ck
	}
	cb = gV + 6
cl:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	cc = gW
	goto cb
ck:
	cb = bj
	goto cl
cc:
	gY = 2
	*(*uint16)(unsafe.Add(a, uint32(cd)+4)) = uint16(gY)
	goto cd
ce:
	cg = gZ
	goto cf
aN:
	aL = 0
	goto w
aO:
	V = g2
	goto aP
aQ:
	cj = aH
	goto aR
aS:
	aJ = cj
	goto aT
aU:
	W = U
	goto aV
aW:
	aL = 0
	goto w
aX:
	co = c + 6
	goto aY
aZ:
	E = x - 4
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if aM < 0 {
		goto cm
	}
	cq = aM >> 5
cn:
	if uint32(E) < uint32(cq) {
		goto co
	}
	i = 65535
cp:
	if uint32(i) <= 55295 {
		goto cq
	}
	if uint32(i) <= 65535 {
		goto cr
	}
	if 1114111 < uint32(i) {
		X = 4756
		goto l
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[112]))))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&126+ha<<1)+uint32(_consts[113]))))
	X = i&31 + hb<<2
l:
	ct = 1
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(ct)%32))+uint32(_consts[113]))))
	if int32(base.Ui32(int32(28672))>>(uint(hc)%32))&ct != 0 {
		goto cs
	}
	cB = b + 304
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+4)))
	if hl&1 != 0 {
		goto ct
	}
cu:
	aO = 0
	hn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if cC < aO {
		goto cv
	}
	cD = cC >> 5
cw:
	ho = Fn26684(m, b+304, aO, cD, c, 0, x-3)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	F = aO
	G = 4
	goto c
cm:
	cq = g5
	goto cn
co:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aM&2 != 0 {
		goto cx
	}
	cr = g6
cy:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1+cr))))
	i = g7
	goto cp
cx:
	cr = bi
	goto cy
cq:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[113]))))
	X = i&31 + g8<<2
	goto l
cr:
	if uint32(i) < 56320 {
		goto cz
	}
	cs = 0
cA:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454+cs)+uint32(_consts[113]))))
	X = i&31 + g9<<2
	goto l
cz:
	cs = 640
	goto cA
cs:
	cu = b + 304
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+4)))
	if hd&1 != 0 {
		goto cB
	}
cC:
	cv = 0
	hf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(b)+308)))
	if cw < cv {
		goto cD
	}
	cx = cw >> 5
cE:
	hg = Fn26684(m, b+304, cv, cx, c, 0, E)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	cy = 4
	hi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if aN < 0 {
		goto cF
	}
	cz = aN >> 5
cG:
	if uint32(cz) <= uint32(E) {
		F = 65535
		G = cy
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN&2 != 0 {
		goto cH
	}
	cA = hj
cI:
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1+cA))))
	F = hk
	G = cy
	goto c
cB:
	he = 2
	*(*uint16)(unsafe.Add(a, uint32(cu)+4)) = uint16(he)
	goto cC
cD:
	cx = hf
	goto cE
cF:
	cz = hi
	goto cG
cH:
	cA = bi
	goto cI
ct:
	hm = 2
	*(*uint16)(unsafe.Add(a, uint32(cB)+4)) = uint16(hm)
	goto cu
cv:
	cD = hn
	goto cw
a1:
	aR = c + 6
	goto a2
a3:
	Z = hr
	goto a4
a5:
	aS = aP
	goto a6
a7:
	cF = aQ
	goto a8
a9:
	cH = cF
	goto ba
bb:
	cJ = (cI - aR) >> 1
	goto bc
b0:
	hx = 2
	*(*uint16)(unsafe.Add(a, uint32(cL)+4)) = uint16(hx)
	goto b1
b2:
	cN = hy
	goto b3
bR:
	*(*int32)(unsafe.Add(a, uint32(P))) = G
	y = F
	goto bS
cJ:
	ij = Fn26647(m, b - -64)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	il = Fn25953(m, b+128)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	H = y
	goto f
cK:
	ie = Fn26647(m, b - -64)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = Fn25953(m, b+128)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	H = y
	goto f
cL:
	ic = Fn25953(m, b+128)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	H = y
	goto f
cM:
	ia = Fn25953(m, b+128)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	H = y
	goto f
bT:
	hE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(hE)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 24307284
	cQ = 1
	Fn25954(m, b+128, b+1144, cQ, cQ, l5)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < hG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24307284
	cR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(cR)
	hH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hH == cR {
		goto cN
	}
cO:
	Fn25955(m, b+128, b+304, b - -64, l5)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < hK {
		goto cK
	}
	hL = Fn26653(m, b+304, b - -64)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = Fn26647(m, b - -64)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = Fn25953(m, b+128)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto bU
cN:
	Fn26704(m, b+304, l1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto cO
bV:
	Fn23654(m, b - -64, b+1216, aw, l5)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(hS)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 24307284
	cS = 1
	Fn25954(m, b+128, b - -64, cS, cS, l5)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	hU = Fn26647(m, b - -64)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < hW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24307284
	cT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(cT)
	hX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hX == cT {
		goto cP
	}
cQ:
	Fn25955(m, b+128, b+304, b - -64, l5)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < h0 {
		goto cJ
	}
	h1 = Fn26653(m, b+304, b - -64)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = Fn26647(m, b - -64)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = Fn25953(m, b+128)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto bW
cP:
	Fn26704(m, b+304, l1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	goto cQ
bX:
	cV = h7
	goto bY
V:
	dd = jo
	goto W
X:
	jp = Fn26653(m, ad, l4+704)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto o
aa:
	if de != 0 {
		goto cR
	}
G:
	jM = Fn26628(m, q, 23909790, 0, 3)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23909790
	goto p
Z:
	jy = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1220)) = uint16(jy)
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = 24307284
	jz = Fn26628(m, b+1216, 23909790, 0, 3)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23909790
	if de != 0 {
		goto cS
	}
cT:
	df = 0
	jD = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dg = int32(*(*int16)(unsafe.Add(a, uint32(q+4))))
	if dg < df {
		goto cU
	}
	dh = dg >> 5
cV:
	jE = Fn26686(m, b+1216, q, df, dh)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	jG = Fn26653(m, q, b+1216)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	jI = Fn26647(m, b+1216)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto p
cS:
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(ac)
	jB = Fn26628(m, b+1216, b+368, 0, 1)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	goto cT
cU:
	dh = jD
	goto cV
cR:
	*(*uint16)(unsafe.Add(a, uint32(b)+1216)) = uint16(ac)
	jK = Fn26628(m, q, b+1216, 0, 1)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn23664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
