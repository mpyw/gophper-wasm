//go:build !arm64 && !amd64

package p52

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p51"
	"unsafe"
)

func Fn118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gp, x, cG, cH, gq, gr, gs, cI, gt, cJ, gu, gv, g, h, cK, aU int32
	var aV, gw, aa, aW, aX, aY, aZ, a0, a1, cL, gx, cM, gy, cN, a2, cO int32
	var ab, a3, a4, gz, gA, gB, b, gC, gD, gE, e, gF, gG, cP, gH, gI int32
	var gJ, gK, a5, ac, gL, gM, cQ, gN, ad, ae, af, ag, a6, a7, y, z int32
	var i, cR, cS, a8, cT, cU, cV, cW, cX, cY, f, gO, cZ, gP, gQ, gR int32
	var gS, gT, a9, ba, bb, ah, bc, bd, A, B, j, c0, c1, be, c2, G int32
	var gU, c3, bf, bg, ai, bh, bi, bj, gV, bk, c4, gW, c5, bl, c6, c7 int32
	var H, gX, c8, bm, bn, bo, gY, I, J, bp, c9, gZ, bq, g0, br, g1 int32
	var g2, bs, g3, bt, aj, K, g4, da, bu, db, bv, g5, ak, L, bw, al int32
	var bx, dc, g6, am, an, g7, by, dd, g8, bz, ao, de, g9, ha, ap, aq int32
	var hb, bA, df, hc, bB, ar, dg, hd, he, dh, di, bC, bD, as, hf, bE int32
	var hg, dj, hh, dk, hi, dl, q, hj, d, c, hk, dm, N, dn, do, hl int32
	var hm, dp, at, hn, dq, dr, ho, hp, O, l, au, ds, dt, hq, bF, P int32
	var av, du, dv, bG, aw, ax, dw, dx, dy, dz, dA, dB, bH, dC, o, dD int32
	var bI, dE, dF, bJ, dG, dH, bK, dI, bL, ay, dJ, bM, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, bN, bO, dS, dT, r, bP, dU, dV, bQ, dW, dX, bR int32
	var dY, bS, bT, dZ, bU, d0, d1, d2, d3, d4, d5, d6, d7, bV, d8, d9 int32
	var ea, bW, hr, eb, hs, ec, ht, ed, hu, hv, s, hw, ee, Q, ef, eg int32
	var eh, hx, hy, ei, az, hz, bX, ej, hA, hB, aA, R, bY, hC, aB, n int32
	var aC, ek, el, hD, bZ, S, aD, em, en, b0, aE, aF, eo, ep, eq, er int32
	var es, et, b1, eu, p, ev, b2, ew, ex, b3, ey, ez, b4, eA, b5, aG int32
	var eB, b6, eC, eD, eE, eF, eG, eH, eI, eJ, b7, b8, eK, eL, t, b9 int32
	var eM, eN, ca, eO, eP, cb, eQ, cc, cd, eR, ce, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, cf, e0, e1, e2, cg, e3, hE, ch, ci, e4, hF, e5, e6 int32
	var hG, e7, hH, e8, hI, hJ, e9, hK, fa, fb, hL, fc, hM, fd, hN, hO int32
	var fe, hP, ff, hQ, fg, hR, hS, hT, hU, fh, cj, hV, fi, hW, fj, hX int32
	var fk, hY, hZ, fl, h0, fm, h1, fn, h2, h3, k, fo, aH, aI, fp, T int32
	var aJ, h4, h5, aK, h6, h7, h8, fq, fr, h9, ck, fs, ft, fu, ia, fv int32
	var ib, ic, id, fw, ie, fx, U, fy, V, aL, ig, ih, ii, ij, fz, fA int32
	var ik, cl, fB, fC, fD, il, fE, im, in, io, fF, ip, fG, aM, fH, aN int32
	var aO, cm, cn, co, cp, cq, C, W, cr, iq, fI, ir, fJ, is, it, fK int32
	var iu, fL, iv, D, u, iw, ix, iy, iz, cs, ct int32
	var cu, v, fM, fN, fO, fP, fQ, fR, fS, fT, iA, fU, fV, fW, iB, iC int64
	var w, fX, fY, fZ, f0, f1, f2, f3, f4, cv, f5, cw, E, f6, f7, f8 int64
	var aP, cx, f9, aQ, ga, cy, cz, cA, X, aR, F, gb, gc, gd, aS, cB int64
	var ge, aT, gf, cC, cD, cE, Y, cF, Z, gg, gh, gi, gj, gk, gl, gm int64
	var gn float64
	_ = iy
	gp = m.G0
	x = gp - 32
	m.G0 = x
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	if cG != 0 {
		goto H
	}
	cH = Fn9462(m)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = cH
	Fn11252(m, cH, 4, 36, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = gs
I:
	gt = Fn27955(m, l0)
	a = m.M
	cJ = Fn11250(m, cI, l0, gt)
	a = m.M
	if cJ != 0 {
		goto J
	}
	gv = m.G0
	g = gv - 16
	m.G0 = g
	h = x + 12
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cK != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = 6
	D = 0
	u = x
h:
	m.G0 = g + 16
	if D == 0 {
		goto M
	}
	iw = *(*int32)(unsafe.Add(a, _consts[0]))
	ix = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = D
	iy = Fn11290(m, iw, l0, ix, u+16)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	cs = D
	ct = u
n:
	m.G0 = ct + 32
	return cs
H:
	cI = cG
	goto I
a:
	return 0
J:
	gu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cs = gu
	ct = x
	goto n
N:
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(gz+aa<<3)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn9493(m, 1, 144)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = Fn9494(m, l0)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	e = gB + gA
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	cP = gF ^ 18512 | (gG ^ 80)
	if cP == 0 {
		goto O
	}
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	if gK != 1718180436 {
		goto o
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch a5 - 50 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
	if a5 == 0 {
		ac = a5
		goto e
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = 5
b:
	Fn308(m, b)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	D = 0
	u = x
	goto h
K:
	aU = cK - 1
	aV = 0
S:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = int32(uint32(aU+aV) >> 1)
	aW = *(*int32)(unsafe.Add(a, uint32(gw+aa<<3)))
	aX = Fn27955(m, l0)
	a = m.M
	aY = Fn27955(m, aW)
	a = m.M
	if l0 == aW {
		goto T
	}
	if uint32(aX) < uint32(aY) {
		goto U
	}
	aZ = aY
V:
	if aZ == 0 {
		goto p
	}
	a0 = l0
	a1 = aW
	cL = aZ
W:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+uint32(_consts[1]))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[1]))))
	if cM == cN {
		goto X
	}
	ab = cM - cN
q:
	if ab < 0 {
		goto Y
	}
	if ab == 0 {
		goto N
	}
	a3 = aU
	a4 = aa + 1
Z:
	if a4 <= a3 {
		aU = a3
		aV = a4
		goto S
	}
	goto L
T:
	ab = 0
	goto q
p:
	ab = aX - aY
	goto q
U:
	aZ = aX
	goto V
X:
	a2 = 1
	cO = cL - a2
	if cO != 0 {
		a0 = a0 + a2
		a1 = a1 + a2
		cL = cO
		goto W
	}
	goto p
Y:
	a3 = aa - 1
	a4 = aV
	goto Z
aa:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	af = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	y = 16
	z = -16711936
	i = 8
	cR = int32(uint32((a7^base.I32_rotr(a7, y))&z)>>(uint(i)%32)) ^ base.I32_rotr(a7, i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = int32(uint32((a6^base.I32_rotr(a6, y))&z)>>(uint(i)%32)) ^ base.I32_rotr(a6, i)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	a8 = int32(uint32((ag^base.I32_rotr(ag, y))&z)>>(uint(i)%32)) ^ base.I32_rotr(ag, i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	cT = int32(uint32((af^base.I32_rotr(af, y))&z)>>(uint(i)%32)) ^ base.I32_rotr(af, i)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	cU = int32(uint32((ae^base.I32_rotr(ae, y))&z)>>(uint(i)%32)) ^ base.I32_rotr(ae, i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	cV = int32(uint32((ad^base.I32_rotr(ad, y))&z)>>(uint(i)%32)) ^ base.I32_rotr(ad, i)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	cW = e + 44
	if ag != 0 {
		goto ab
	}
	cX = cW
ac:
	cY = cS*6 + cX + cR
	if af|(ad|ae) != 0 {
		goto ad
	}
	f = cY
ae:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	cZ = f + 4
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if gO^1718180436|(gP^50) == 0 {
		goto i
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if gQ^1718180436|(gR^51) == 0 {
		goto i
	}
	gS = *(*int32)(unsafe.Add(a, uint32(f)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if gS^1718180436|(gT^52) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	goto b
r:
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(gN)
	if 4294967292 < uint32(cQ-5) {
		goto aa
	}
	goto o
O:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(base.B2i32(gI == 1))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+5)))
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(gJ)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e + 4
	cQ = gH - 48
	goto r
e:
	gL = 16191
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(gL)
	gM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(gM)
	cQ = ac
	goto r
R:
	ac = 4
	goto e
Q:
	ac = 3
	goto e
P:
	ac = 2
	goto e
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+40))
	A = 16
	B = -16711936
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(uint32((bd^base.I32_rotr(bd, A))&B)>>(uint(j)%32)) ^ base.I32_rotr(bd, j))
	c0 = int32(uint32((bc^base.I32_rotr(bc, A))&B)>>(uint(j)%32)) ^ base.I32_rotr(bc, j)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(c0)
	c1 = int32(uint32((ah^base.I32_rotr(ah, A))&B)>>(uint(j)%32)) ^ base.I32_rotr(ah, j)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(c1)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(uint32((bb^base.I32_rotr(bb, A))&B)>>(uint(j)%32)) ^ base.I32_rotr(bb, j))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(uint32((ba^base.I32_rotr(ba, A))&B)>>(uint(j)%32)) ^ base.I32_rotr(ba, j))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(uint32((a9^base.I32_rotr(a9, A))&B)>>(uint(j)%32)) ^ base.I32_rotr(a9, j))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f + 20
	be = f + 44
	if ah == 0 {
		goto af
	}
	G = Fn9485(m, c1<<3)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if G == 0 {
		goto ag
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	c3 = base.I32_wrap_i64(cu)
	bf = c3 << 3
	if bf != 0 {
		goto ah
	}
ai:
	bg = bf + be
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bg
	if cu != 0 {
		goto aj
	}
ak:
	bj = Fn9485(m, c3)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if bj == 0 {
		goto al
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bk != 0 {
		goto am
	}
an:
	c4 = bk + bg
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c4
	gW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c5 = bj
	bl = c4
	c6 = G
	c7 = gW
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	H = Fn9485(m, c7*6)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if H == 0 {
		goto ap
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bm = c8 * 6
	if bm != 0 {
		goto aq
	}
ar:
	bn = bm + bl
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bn
	bo = Fn9493(m, 1, c8*20+40)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	if bo == 0 {
		dk = H
		goto s
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if fU != 0 {
		goto as
	}
at:
	Fn9438(m, H)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bs = Fn9485(m, g2)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if bs == 0 {
		goto au
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bt != 0 {
		goto av
	}
aw:
	aj = bt + bn
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	fV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if fV != 0 {
		goto ax
	}
	am = aj
ay:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if f4 != 0 {
		goto az
	}
	ap = am
aA:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if f5 != 0 {
		goto aB
	}
	dh = ap
aC:
	di = 0
	bC = dh + 1
	bD = di
aD:
	as = bD + 1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bC))))
	if hf != 10 {
		bD = as
		goto aD
	}
	bE = Fn9493(m, 1, as)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	dj = as - 1
	if dj != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bC + as
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if hh != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 9
aH:
	if base.B2i32(cP != di) == 0 {
		goto aI
	}
	gm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gm
	fJ = Fn9457(m)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = 63
	*(*uint16)(unsafe.Add(a, uint32(fJ))) = uint16(it)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fJ
	D = b
	u = x
	goto h
ab:
	cX = cW + a8<<2 + a8
	goto ac
ad:
	f = cY + cT<<3 + cU + cV
	goto ae
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	goto b
u:
	Fn9438(m, G)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	fL = fK
	goto t
af:
	c2 = 0
	c5 = c2
	bl = be
	c6 = c2
	c7 = c0
	goto ao
ag:
	fL = 1
	goto t
ah:
	base.MemoryCopy(m, G, be, bf)
	goto ai
aj:
	ai = 1
	bh = G - 8
aJ:
	bi = bh + 8
	v = *(*int64)(unsafe.Add(a, uint32(bi)))
	fM = 56
	fN = 65280
	fO = 40
	fP = 16711680
	fQ = 24
	fR = 4278190080
	fS = 8
	fT = v<<(uint(fM)%64) | v&fN<<(uint(fO)%64) | (v&fP<<(uint(fQ)%64) | v&fR<<(uint(fS)%64)) | (int64(uint64(v)>>(uint(fS)%64))&fR | int64(uint64(v)>>(uint(fQ)%64))&fP | (int64(uint64(v)>>(uint(fO)%64))&fN | int64(uint64(v)>>(uint(fM)%64))))
	*(*int64)(unsafe.Add(a, uint32(bi))) = fT
	if ai == 1 {
		goto aK
	}
	iA = *(*int64)(unsafe.Add(a, uint32(bh)))
	if !(iA < fT) {
		fK = 2
		goto u
	}
aK:
	if uint64(base.I64_extend_i32_u(ai)) < uint64(cu) {
		ai = ai + 1
		bh = bi
		goto aJ
	}
	goto ak
al:
	fK = 1
	goto u
am:
	base.MemoryCopy(m, bj, bg, bk)
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto b
aq:
	base.MemoryCopy(m, H, bl, bm)
	goto ar
aG:
	dl = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hj = m.G0
	d = hj - 16
	m.G0 = d
	c = Fn9493(m, 1, 48)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if dm == 60 {
		goto aL
	}
	if uint32((dm&223-65)&255) <= 25 {
		goto aM
	}
	dq = q
aN:
	dr = dq - q
	if dr <= 0 {
		goto j
	}
	ho = Fn9495(m, q, dr)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	O = ho
aO:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		goto v
	}
	l = d + 12
	E = 0
	f6 = 4294967296
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch ds - 43 {
	case 0:
		f7 = f6
		goto w
	default:
		bF = ds
		P = au
		f8 = f6
	case 2:
		goto aP
	}
aQ:
	if bF&255 == 48 {
		goto aR
	}
	bG = P
	aw = bF
aS:
	aP = -9999999
	if uint32((aw-48)&255) <= 9 {
		goto aT
	}
	o = bG
	dD = aw
	cx = E
aU:
	if o == P {
		X = aP
		goto f
	}
	if cx == -9999999 {
		X = aP
		goto f
	}
	if dD&255 != 58 {
		goto aV
	}
	bI = 1
	dE = o + bI
	*(*int32)(unsafe.Add(a, uint32(l))) = dE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dF == 48 {
		goto aW
	}
	bL = bI
	ay = dF
	dJ = dE
aX:
	if 9 < uint32((ay-48)&255) {
		goto aY
	}
	bM = bL
	dK = ay
	dL = 0
aZ:
	dM = 1
	dN = o + bM + dM
	*(*int32)(unsafe.Add(a, uint32(l))) = dN
	dO = 10
	dP = 48
	dQ = 255
	dR = dL*dO + (dK-dP)&dQ
	bN = bM + dM
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if uint32((bO-dP)&dQ) < uint32(dO) {
		bM = bN
		dK = bO
		dL = dR
		goto aZ
	}
	dS = bN
	dT = bO
	f9 = base.I64_extend_i32_s(dR)
	r = o + bN
a0:
	if dS == 1 {
		goto a1
	}
	aQ = f9
a2:
	if aQ == -9999999 {
		X = aP
		goto f
	}
	if dT&255 != 58 {
		goto a3
	}
	bP = 1
	dU = r + bP
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if dV == 48 {
		goto a4
	}
	bS = bP
	bT = dV
	dZ = dU
a5:
	if 9 < uint32((bT-48)&255) {
		goto a6
	}
	bU = bS
	d0 = bT
	d1 = 0
a7:
	d2 = 1
	d3 = r + bU + d2
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	d4 = 10
	d5 = 48
	d6 = 255
	d7 = d1*d4 + (d0-d5)&d6
	bV = bU + d2
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if uint32((d8-d5)&d6) < uint32(d4) {
		bU = bV
		d0 = d8
		d1 = d7
		goto a7
	}
	d9 = bV
	ga = base.I64_extend_i32_s(d7)
	ea = r + bV
a8:
	if d9 == 1 {
		goto a9
	}
	cy = ga
ba:
	if cy == -9999999 {
		X = aP
		goto f
	}
	bW = ea
	cz = cy
	cA = aQ
x:
	if bW == P {
		goto bb
	}
	X = f8 * (cA*4294967236 + cx*4294963696 - cz) >> 32
f:
	aR = X
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aR
	if aR == -9999999 {
		goto bd
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if hw == 0 {
		k = c
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aR + 3600
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ee == 60 {
		goto be
	}
	if uint32((ee&223-65)&255) <= 25 {
		goto bf
	}
	bX = s
bg:
	ej = bX - s
	if ej <= 0 {
		goto k
	}
	hA = Fn9495(m, s, ej)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	aA = bX
	R = hA
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	bY = c + 16
	if R == 0 {
		goto bi
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if aB == 0 {
		ch = aA
		ci = aB
		goto z
	}
	if aB == 44 {
		ch = aA
		ci = aB
		goto z
	}
	n = d + 12
	F = 0
	gb = 4294967296
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	switch ek - 43 {
	case 0:
		gc = gb
		goto A
	default:
		bZ = ek
		S = aC
		gd = gb
	case 2:
		goto bj
	}
bk:
	if bZ&255 == 48 {
		goto bl
	}
	b0 = S
	aE = bZ
bm:
	aS = -9999999
	if uint32((aE-48)&255) <= 9 {
		goto bn
	}
	p = b0
	ev = aE
	cB = F
bo:
	if p == S {
		Y = aS
		goto g
	}
	if cB == -9999999 {
		Y = aS
		goto g
	}
	if ev&255 != 58 {
		goto bp
	}
	b2 = 1
	ew = p + b2
	*(*int32)(unsafe.Add(a, uint32(n))) = ew
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if ex == 48 {
		goto bq
	}
	b5 = b2
	aG = ex
	eB = ew
br:
	if 9 < uint32((aG-48)&255) {
		goto bs
	}
	b6 = b5
	eC = aG
	eD = 0
bt:
	eE = 1
	eF = p + b6 + eE
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	eG = 10
	eH = 48
	eI = 255
	eJ = eD*eG + (eC-eH)&eI
	b7 = b6 + eE
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if uint32((b8-eH)&eI) < uint32(eG) {
		b6 = b7
		eC = b8
		eD = eJ
		goto bt
	}
	eK = b7
	eL = b8
	ge = base.I64_extend_i32_s(eJ)
	t = p + b7
bu:
	if eK == 1 {
		goto bv
	}
	aT = ge
bw:
	if aT == -9999999 {
		Y = aS
		goto g
	}
	if eL&255 != 58 {
		goto bx
	}
	b9 = 1
	eM = t + b9
	*(*int32)(unsafe.Add(a, uint32(n))) = eM
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if eN == 48 {
		goto by
	}
	cc = b9
	cd = eN
	eR = eM
bz:
	if 9 < uint32((cd-48)&255) {
		goto bA
	}
	ce = cc
	eS = cd
	eT = 0
bB:
	eU = 1
	eV = t + ce + eU
	*(*int32)(unsafe.Add(a, uint32(n))) = eV
	eW = 10
	eX = 48
	eY = 255
	eZ = eT*eW + (eS-eX)&eY
	cf = ce + eU
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if uint32((e0-eX)&eY) < uint32(eW) {
		ce = cf
		eS = e0
		eT = eZ
		goto bB
	}
	e1 = cf
	gf = base.I64_extend_i32_s(eZ)
	e2 = t + cf
bC:
	if e1 == 1 {
		goto bD
	}
	cC = gf
bE:
	if cC == -9999999 {
		Y = aS
		goto g
	}
	cg = e2
	cD = cC
	cE = aT
B:
	if cg == S {
		goto bF
	}
	Y = gd * (cE*4294967236 + cB*4294963696 - cD) >> 32
g:
	cF = Y
bG:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cF
	if cF == -9999999 {
		goto bH
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	ch = e3
	ci = hE
z:
	if ci&255 == 44 {
		goto bI
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e4 != 0 {
		goto bJ
	}
	e6 = R
bK:
	Fn9438(m, e6)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
bL:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e7 != 0 {
		goto bM
	}
bN:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e8 == 0 {
		goto c
	}
	Fn9438(m, e8)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
d:
	k = 0
y:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	fo = 0
	if k == fo {
		aM = fo
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	fp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if Z != 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = -9999999
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fq = h8
bQ:
	fr = aH + base.I32_wrap_i64(Z)*20
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(fr))) = fp
	h9 = Fn27955(m, aI)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fs = h9 + ck
	ft = fs + 1
	fu = Fn9486(m, fq, ft)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fu
	fv = Fn27955(m, aI)
	a = m.M
	if fv != 0 {
		goto bR
	}
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(ft)
	ib = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(ib+fs))) = uint8(ic)
	gi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gi + 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fw = base.I32_wrap_i64(gi)
	*(*int32)(unsafe.Add(a, uint32(id)+40)) = fw
	ie = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fx = ie + fw*20
	*(*int64)(unsafe.Add(a, uint32(fx)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = ck
	aM = 1
l:
	if aM != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8
	goto b
s:
	Fn9438(m, dk)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto b
as:
	I = H
	J = bo
	bp = 1
bT:
	c9 = 4
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(I+c9))))
	*(*int32)(unsafe.Add(a, uint32(J+c9))) = gZ
	bq = 8
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*int32)(unsafe.Add(a, uint32(J+bq))) = g0
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = int32(uint32((br^base.I32_rotr(br, int32(16)))&-16711936)>>(uint(bq)%32)) ^ base.I32_rotr(br, bq)
	if uint64(base.I64_extend_i32_u(bp)) < uint64(fU) {
		I = I + 6
		J = J + 20
		bp = bp + 1
		goto bT
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(h))) = 4
	goto b
av:
	base.MemoryCopy(m, bs, bn, bt)
	goto aw
ax:
	K = Fn9485(m, base.I32_wrap_i64(fV)*12)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	if K == 0 {
		goto bU
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bu = da * 12
	if bu != 0 {
		goto bV
	}
bW:
	db = bu + aj
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = db
	bv = Fn9485(m, da<<4)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	if bv == 0 {
		dk = K
		goto s
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if fW != 0 {
		goto bX
	}
bY:
	Fn9438(m, K)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	am = db
	goto ay
bU:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto b
bV:
	base.MemoryCopy(m, K, aj, bu)
	goto bW
bX:
	ak = bv
	L = K
	bw = 1
bZ:
	al = 8
	bx = *(*int32)(unsafe.Add(a, uint32(L+al)))
	dc = 16
	*(*int32)(unsafe.Add(a, uint32(ak+al))) = int32(uint32((bx^base.I32_rotr(bx, dc))&-16711936)>>(uint(al)%32)) ^ base.I32_rotr(bx, al)
	iB = int64(*(*int32)(unsafe.Add(a, uint32(L))))
	iC = int64(*(*uint32)(unsafe.Add(a, uint32(L+4))))
	w = iB + iC<<32
	fX = 56
	fY = 65280
	fZ = 40
	f0 = 16711680
	f1 = 24
	f2 = 4278190080
	f3 = 8
	*(*int64)(unsafe.Add(a, uint32(ak))) = w<<(uint(fX)%64) | w&fY<<(uint(fZ)%64) | (w&f0<<(uint(f1)%64) | w&f2<<(uint(f3)%64)) | (int64(uint64(w)>>(uint(f3)%64))&f2 | int64(uint64(w)>>(uint(f1)%64))&f0 | (int64(uint64(w)>>(uint(fZ)%64))&fY | int64(uint64(w)>>(uint(fX)%64))))
	if uint64(base.I64_extend_i32_u(bw)) < uint64(fW) {
		ak = ak + dc
		L = L + 12
		bw = bw + 1
		goto bZ
	}
	goto bY
az:
	an = Fn9485(m, base.I32_wrap_i64(f4))
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if an == 0 {
		goto b0
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	by = base.I32_wrap_i64(cv)
	if by != 0 {
		goto b1
	}
b2:
	dd = by + am
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dd
	if cv != 0 {
		goto b3
	}
b4:
	Fn9438(m, an)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	ap = dd
	goto aA
b0:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto b
b1:
	base.MemoryCopy(m, an, am, by)
	goto b2
b3:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bz = g8 + 12
	ao = 1
b5:
	de = 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+an-de))))
	*(*int32)(unsafe.Add(a, uint32(bz))) = g9
	if uint64(base.I64_extend_i32_u(ao)) < uint64(cv) {
		bz = bz + 20
		ao = ao + de
		goto b5
	}
	goto b4
aB:
	aq = Fn9485(m, base.I32_wrap_i64(f5))
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if aq == 0 {
		goto b6
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bA = base.I32_wrap_i64(cw)
	if bA != 0 {
		goto b7
	}
b8:
	df = bA + ap
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = df
	if cw != 0 {
		goto b9
	}
ca:
	Fn9438(m, aq)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	dh = df
	goto aC
b6:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto b
b7:
	base.MemoryCopy(m, aq, ap, bA)
	goto b8
b9:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bB = hc + 16
	ar = 1
cb:
	dg = 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(ar+aq-dg))))
	*(*int32)(unsafe.Add(a, uint32(bB))) = hd
	if uint64(base.I64_extend_i32_u(ar)) < uint64(cw) {
		bB = bB + 20
		ar = ar + dg
		goto cb
	}
	goto ca
aE:
	base.MemoryCopy(m, bE, bC, dj)
	goto aF
c:
	Fn9438(m, c)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto d
v:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fl != 0 {
		goto cc
	}
cd:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fm != 0 {
		goto ce
	}
cf:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fn == 0 {
		goto c
	}
	Fn9438(m, fn)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto c
C:
	if cj == 0 {
		goto D
	}
	Fn9438(m, cj)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if fi == 0 {
		goto D
	}
	Fn9438(m, fi)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
D:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fj != 0 {
		goto cg
	}
ch:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fk == 0 {
		goto c
	}
	Fn9438(m, fk)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	fh = c + 16
	cj = O
	goto C
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
aL:
	N = dl
ci:
	dn = q + N
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+1))))
	if do == 0 {
		goto j
	}
	if do != 62 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dn + 2
	if N <= 0 {
		goto j
	}
	hl = Fn9495(m, q+1, N)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	O = hl
	goto aO
cj:
	N = N + 1
	goto ci
aM:
	dp = q
ck:
	at = dp + 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if uint32((hn&223-65)&255) < 26 {
		dp = at
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	dq = at
	goto aN
w:
	dt = au + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	bF = hq
	P = dt
	f8 = f7
	goto aQ
aP:
	f7 = -4294967296
	goto w
aR:
	av = P + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	du = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	dv = av + 1
	if du == 48 {
		av = dv
		goto cl
	}
	bG = dv - 1
	aw = du
	goto aS
aT:
	ax = bG + 1
	dw = aw
	dx = 0
cm:
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	dy = 10
	dz = 48
	dA = 255
	dB = dx*dy + (dw-dz)&dA
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dC = ax + 1
	if uint32((bH-dz)&dA) < uint32(dy) {
		ax = dC
		dw = bH
		dx = dB
		goto cm
	}
	o = dC - 1
	dD = bH
	cx = base.I64_extend_i32_s(dB)
	goto aU
aV:
	bW = o
	cz = E
	cA = E
	goto x
aW:
	bJ = bI
cn:
	dG = 1
	dH = o + bJ + dG
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	bK = bJ + dG
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if dI == 48 {
		bJ = bK
		goto cn
	}
	bL = bK
	ay = dI
	dJ = o + bK
	goto aX
aY:
	dS = bL
	dT = ay
	f9 = E
	r = dJ
	goto a0
a1:
	aQ = -9999999
	goto a2
a3:
	bW = r
	cz = E
	cA = aQ
	goto x
a4:
	bQ = bP
co:
	dW = 1
	dX = r + bQ + dW
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	bR = bQ + dW
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if dY == 48 {
		bQ = bR
		goto co
	}
	bS = bR
	bT = dY
	dZ = r + bR
	goto a5
a6:
	d9 = bS
	ga = E
	ea = dZ
	goto a8
a9:
	cy = -9999999
	goto ba
bb:
	aR = -9999999
	goto bc
bd:
	Fn9438(m, O)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eb != 0 {
		goto cp
	}
cq:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ec != 0 {
		goto cr
	}
cs:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ed == 0 {
		goto c
	}
	Fn9438(m, ed)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto d
cp:
	Fn9438(m, eb)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto cq
cr:
	Fn9438(m, ec)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto cs
be:
	Q = 0
ct:
	ef = Q + s
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef+1))))
	if eg == 0 {
		goto k
	}
	if eg != 62 {
		goto cu
	}
	eh = ef + 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eh
	if Q <= 0 {
		goto k
	}
	hx = Fn9495(m, s+1, Q)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	aA = eh
	R = hx
	goto bh
cu:
	Q = Q + 1
	goto ct
bf:
	ei = s
cv:
	az = ei + 1
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if uint32((hz&223-65)&255) < 26 {
		ei = az
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	bX = az
	goto bg
bi:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	fh = bY
	cj = hC
	goto C
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ch + 1
	fe = Fn314(m, d+12)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fe
	if fe == 0 {
		goto m
	}
	ff = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if hQ != 44 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ff + 1
	fg = Fn314(m, d+12)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fg
	if fg == 0 {
		goto m
	}
	hS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	if hT == 0 {
		k = c
		goto y
	}
m:
	Fn312(m, c)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto d
bH:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e9 != 0 {
		goto cw
	}
	fb = R
cx:
	Fn9438(m, fb)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
cy:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if fc != 0 {
		goto cz
	}
cA:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fd == 0 {
		goto c
	}
	Fn9438(m, fd)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto d
A:
	el = aC + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	bZ = hD
	S = el
	gd = gc
	goto bk
bj:
	gc = -4294967296
	goto A
bl:
	aD = S + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	en = aD + 1
	if em == 48 {
		aD = en
		goto cB
	}
	b0 = en - 1
	aE = em
	goto bm
bn:
	aF = b0 + 1
	eo = aE
	ep = 0
cC:
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	eq = 10
	er = 48
	es = 255
	et = ep*eq + (eo-er)&es
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	eu = aF + 1
	if uint32((b1-er)&es) < uint32(eq) {
		aF = eu
		eo = b1
		ep = et
		goto cC
	}
	p = eu - 1
	ev = b1
	cB = base.I64_extend_i32_s(et)
	goto bo
bp:
	cg = p
	cD = F
	cE = F
	goto B
bq:
	b3 = b2
cD:
	ey = 1
	ez = p + b3 + ey
	*(*int32)(unsafe.Add(a, uint32(n))) = ez
	b4 = b3 + ey
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if eA == 48 {
		b3 = b4
		goto cD
	}
	b5 = b4
	aG = eA
	eB = p + b4
	goto br
bs:
	eK = b5
	eL = aG
	ge = F
	t = eB
	goto bu
bv:
	aT = -9999999
	goto bw
bx:
	cg = t
	cD = F
	cE = aT
	goto B
by:
	ca = b9
cE:
	eO = 1
	eP = t + ca + eO
	*(*int32)(unsafe.Add(a, uint32(n))) = eP
	cb = ca + eO
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if eQ == 48 {
		ca = cb
		goto cE
	}
	cc = cb
	cd = eQ
	eR = t + cb
	goto bz
bA:
	e1 = cc
	gf = F
	e2 = eR
	goto bC
bD:
	cC = -9999999
	goto bE
bF:
	cF = -9999999
	goto bG
bJ:
	Fn9438(m, e4)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if e5 == 0 {
		goto bL
	}
	e6 = e5
	goto bK
bM:
	Fn9438(m, e7)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto bN
cw:
	Fn9438(m, e9)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bY)))
	if fa == 0 {
		goto cy
	}
	fb = fa
	goto cx
cz:
	Fn9438(m, fc)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto cA
cg:
	Fn9438(m, fj)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto ch
cc:
	Fn9438(m, fl)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto cd
ce:
	Fn9438(m, fm)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto cf
cF:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U != 0 {
		goto cG
	}
cH:
	aM = 1
	goto l
cI:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 0 - aJ
	if aJ != 9999999 {
		goto cF
	}
	fq = aK
	goto bQ
bO:
	T = aH
	gg = Z
	aJ = dl
cJ:
	h4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if h4 != fp {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if h5 != 0 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h6 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	h7 = Fn27948(m, aI, aK+h6)
	a = m.M
	if h7 == 0 {
		goto cI
	}
E:
	gh = gg - 1
	if gh != 0 {
		T = T + 20
		gg = gh
		aJ = aJ - 1
		goto cJ
	}
	goto bP
bR:
	base.MemoryCopy(m, ck+fu, aI, fv)
	goto bS
F:
	fz = aH + base.I32_wrap_i64(Z)*20
	fA = 1
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy
	ik = Fn27955(m, U)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fB = ik + cl
	fC = fB + fA
	fD = Fn9486(m, aK, fC)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fD
	fE = Fn27955(m, U)
	a = m.M
	if fE != 0 {
		goto cK
	}
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(fC)
	im = *(*int32)(unsafe.Add(a, uint32(b)+92))
	in = 0
	*(*uint8)(unsafe.Add(a, uint32(im+fB))) = uint8(in)
	gl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gl + 1
	io = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fF = base.I32_wrap_i64(gl)
	*(*int32)(unsafe.Add(a, uint32(io)+44)) = fF
	ip = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fG = ip + fF*20
	*(*int64)(unsafe.Add(a, uint32(fG)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = cl
	aM = 1
	goto l
cG:
	fy = *(*int32)(unsafe.Add(a, uint32(k)+24))
	V = aH
	gj = Z
	aL = 0
cM:
	ig = *(*int32)(unsafe.Add(a, uint32(V)))
	if ig != fy {
		goto G
	}
	ih = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ih != 1 {
		goto G
	}
	ii = *(*int32)(unsafe.Add(a, uint32(V+8)))
	ij = Fn27948(m, U, aK+ii)
	a = m.M
	if ij == 0 {
		goto cN
	}
G:
	gk = gj - 1
	if gk != 0 {
		V = V + 20
		gj = gk
		aL = aL - 1
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = -9999999
	goto F
cN:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 0 - aL
	if aL == 9999999 {
		goto F
	}
	goto cH
cK:
	base.MemoryCopy(m, cl+fD, U, fE)
	goto cL
aI:
	fH = 12
	aN = g + fH
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aO)))
	co = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO + fH
	cp = 16
	cq = -16711936
	C = 8
	gn = float64(100000)
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(int32(uint32((co^base.I32_rotr(co, cp))&cq)>>(uint(C)%32))^base.I32_rotr(co, C)), gn), float64(-180))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_add(base.F64_div(base.F64_convert_i32_u(int32(uint32((cn^base.I32_rotr(cn, cp))&cq)>>(uint(C)%32))^base.I32_rotr(cn, C)), gn), float64(-90))
	W = int32(uint32((cm^base.I32_rotr(cm, cp))&cq)>>(uint(C)%32)) ^ base.I32_rotr(cm, C)
	cr = Fn9485(m, W+1)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cr
	fI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if W != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(aN))) = fI + W
	ir = 0
	*(*uint8)(unsafe.Add(a, uint32(cr+W))) = uint8(ir)
	D = b
	u = x
	goto h
cO:
	base.MemoryCopy(m, cr, fI, W)
	goto cP
M:
	cs = 0
	ct = u
	goto n
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cA, i, aT, cB, aU, ap, bx, by, bz, aq, bA, bB, aV, bC, aW, cC int32
	var bD, cD, ar, G, cE, aX, bE, v, cF, bF, w, cG, bG, y, cH, as int32
	var cI, cJ, cK, cL, cM, cN, aY, j, k, l, n, o, b, at, bH, ae int32
	var bI, R, S, T, aZ, c, u, B, x, bJ, bK, bL, e, cO, cP, cQ int32
	var au, a0, cR, g, a1, cS, av, H, aw, I, ax, J, ay, bM, U, a2 int32
	var cT, bN, bO, a3, cU, cV, cW, cX, cY, cZ, a4, c0, bP, a5, a6, a7 int32
	var bQ, a8, a9, az, aA, c1, c2, ba, c3, c4, c5, bb, c6, c7, c8, c9 int32
	var da, db, dc, dd, bR, bS, af, de, df, dg, bT, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, aB, dw, dx, dy, dz, bc int32
	var dA, dB, dC, dD, V, C, bd, bU, bV, W, bW, K, bX, bY, L, X int32
	var be, bZ, b0, ag, b1, bf, b2, b3, D, Y, bg, b4, b5, aC, b6, bh int32
	var b7, b8, E, b9, dE, F, Z, dF, aD, ca, aE, bi, cb, aF, cc, N int32
	var bj, cd, ah, dG, ce, ai, bk, cf, cg, aG, aH, dH, ch, aI, bl, ci int32
	var bm, d, cj, aj, dI, ck, dJ, dK, z, bn, bo, cl, dL, bp, cm, dM int32
	var dN, bq, dO, dP, cn, dQ, co, cp, dR, dS, aJ, dT, dU, dV, dW, br int32
	var dX, dY, dZ, d0, d1, d2, bs, aK, d3, d4, d5, cq, cr, bt, bu, bv int32
	var d6, cs, O, d7, d8, d9, ea, eb, ec, ed, aa, ak, al, am, an, ao int32
	var A, aL, aM, aN, aO, aP, aQ, ct, cu, f, ee, ab, aR, bw, q, r int32
	var s, t, p, h, ef, eg, cv, eh, cw, ei, ej, cx, ek, el, cy, em int32
	var en, eo, ep, aS int32
	var cz, ac, ad, P, eq, er, es, et, eu, ev, ew, ex, ey, Q, ez, eA int64
	var eB, eC, eD, eE, eF, eG int64
	cA = m.G0
	i = cA - 80
	m.G0 = i
	base.MemoryFill(m, i, int32(0), int32(76))
	aT = Fn9458(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto c
	}
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(aT))) = cz
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aT
	aU = l0 + l1 - 1
	if l1 != 0 {
		goto z
	}
	aV = l0
	bC = aU
A:
	aW = bC - aV
	if aW < 0 {
		goto B
	}
	ar = aW + 21
	G = Fn9485(m, ar)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	if ar != 0 {
		goto C
	}
D:
	aX = aW + 1
	if aX != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = G
	bE = G + ar
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bE
	v = Fn319(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	ac = -9999999
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(v))) = ac
	*(*int64)(unsafe.Add(a, uint32(v)+212)) = 4294967296
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(v)+68)) = bF
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = bF
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = ac
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = v
	w = Fn319(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	ad = -9999999
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(w))) = ad
	*(*int64)(unsafe.Add(a, uint32(w)+212)) = 4294967296
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = w
	y = Fn323(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = y
	P = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = P
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = P
	as = 0
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = as
	*(*int64)(unsafe.Add(a, uint32(y)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(y)+72)) = -9999999
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = as
	if aX < as {
		q = l2
		r = l3
		s = l4
		t = l5
		p = l6
		h = i
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+56))
	cK = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+44))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aY = G
	j = l2
	k = l3
	l = l4
	n = l5
	o = l6
	b = i
	at = cJ
	bH = bE
	ae = cI
	bI = cK
	R = cL
	S = cM
	T = cN
G:
	aZ = aY
	c = aY
	u = bH
	B = bI
H:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(x) <= 44 {
		goto I
	}
	if uint32(x) <= 79 {
		goto J
	}
	switch x - 80 {
	case 0:
		goto K
	default:
	case 2:
		goto L
	}
h:
	f = c + 1
b:
	Fn346(m, b, 8601820)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto c
	}
	ab = f
	aR = T
	bw = B
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if 20 <= aR-ab {
		aZ = ab
		c = ab
		u = aR
		B = bw
		goto H
	}
	q = j
	r = k
	s = l
	t = n
	p = o
	h = b
d:
	ef = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn9438(m, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if p != 0 {
		goto M
	}
	Fn329(m, cv)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto c
	}
N:
	cw = *(*int32)(unsafe.Add(a, uint32(h)+40))
	ei = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if ei != 0 {
		goto O
	}
	Fn320(m, cw)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto c
	}
P:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if ek != 0 {
		goto Q
	}
	Fn320(m, cx)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto c
	}
R:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+48))
	em = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if em != 0 {
		goto S
	}
	Fn324(m, cy)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto c
	}
T:
	eo = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if eo == 0 {
		aS = h
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(t))) = ep
	aS = h
m:
	m.G0 = aS + 80
	return
c:
	return
z:
	ap = l0
U:
	bx = ap + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if base.B2i32(by != 32)&base.B2i32(4 < uint32((by-9)&255)) != 0 {
		goto V
	}
	if uint32(ap) < uint32(aU) {
		ap = bx
		goto U
	}
V:
	bz = bx - 1
	aq = aU
W:
	bA = aq - 1
	if uint32(aq) <= uint32(bz) {
		goto X
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(bB == 32)|base.B2i32(uint32((bB-9)&255) < 5) != 0 {
		aq = bA
		goto W
	}
X:
	aV = bz
	bC = bA + 1
	goto A
B:
	Fn346(m, i, 8755125)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if l6 != 0 {
		goto Y
	}
	Fn329(m, bD)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	aS = i
	goto m
Y:
	*(*int32)(unsafe.Add(a, uint32(l6))) = bD
	aS = i
	goto m
C:
	base.MemoryFill(m, G, int32(0), ar)
	goto D
E:
	base.MemoryCopy(m, G, aV, aX)
	goto F
k:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = ct
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 19 < cu-aa {
		aY = aa
		j = ak
		k = al
		l = am
		n = an
		o = ao
		b = A
		at = aL
		bH = cu
		ae = aM
		bI = aN
		R = aO
		S = aP
		T = aQ
		goto G
	}
	q = ak
	r = al
	s = am
	t = an
	p = ao
	h = A
	goto d
s:
	aK = c + bs
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	if 6 <= uint32((d3-48)&255) {
		f = e
		goto b
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	if 10 <= uint32((d4-48)&255) {
		f = e
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+3)))
	if d5 != 90 {
		f = e
		goto b
	}
	cq = at | ae
	if cq != 0 {
		goto Z
	}
	cr = 68
aa:
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(b+cr))) = bt
	bu = aK + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = Fn9493(m, bt, bu-c+bt)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto c
	}
	cs = bs + 4
	if cs != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	if cq != 0 {
		goto ad
	}
	O = S
ae:
	eB = Fn348(m, b+76, 4)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = eB
	eC = Fn348(m, b+76, 2)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = eC
	eD = Fn348(m, b+76, 2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = eD
	eE = Fn348(m, b+76, 2)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = eE
	eF = Fn348(m, b+76, 2)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = eF
	eG = Fn348(m, b+76, 2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	Fn9438(m, bv)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto c
	}
	aa = bu
	ak = j
	al = k
	am = l
	an = n
	ao = o
	A = b
	aL = at
	aM = 1
	aN = B
	aO = R
	aP = S
	aQ = T
	goto k
t:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if dS != 45 {
		f = e
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(aJ) < 48 {
		f = e
		goto b
	}
	if aJ != 48 {
		goto af
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uint32((dU-49)&255) < 9 {
		goto n
	}
	f = e
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	cj = 1
	aj = Fn9493(m, cj, d-aZ+cj)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto c
	}
	ck = d - c
	if ck != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bn = dJ
	bo = aj
	cl = 0
ai:
	if bn&255 == 84 {
		goto aj
	}
	bp = cl
	cm = bn
ak:
	if cm&255 == 0 {
		goto al
	}
	Q = Fn347(m, b+76, 12)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	switch dO - 68 {
	case 0:
		goto am
	default:
	case 4:
		goto an
	case 9:
		goto ao
	case 15:
		goto ap
	case 19:
		goto aq
	case 21:
		goto ar
	}
	Fn346(m, b, 8606747)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto c
	}
e:
	cn = bq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	dQ = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	if dQ != 0 {
		goto u
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if co != 0 {
		bn = co
		bo = bq
		cl = bp
		goto ai
	}
u:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn9438(m, aj)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto c
	}
	aa = d
	ak = j
	al = k
	am = l
	an = n
	ao = o
	A = b
	aL = cp
	aM = ae
	aN = B
	aO = R
	aP = S
	aQ = T
	goto k
i:
	Z = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if 9 < uint32((dF-48)&255) {
		goto as
	}
	aD = u - F
	ca = 2
	if aD-ca < ca {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	aE = 0
	bi = aD - 4
	cb = -2
at:
	aF = F + aE
	cc = aF + 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if 72 < uint32(N) {
		goto au
	}
	if uint32(N) < 48 {
		goto av
	}
	if uint32(N) < 58 {
		goto aw
	}
	if N != 72 {
		d = Z
		goto a
	}
	ah = aF + 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 9 < uint32((dG-48)&255) {
		d = ah
		goto a
	}
	if aD-aE-4 < 2 {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	ce = bi
	ai = aF + 4
ax:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if uint32(bk) <= 76 {
		goto ay
	}
	switch bk - 77 {
	case 0:
		goto az
	default:
		d = ah
		goto a
	case 6:
		bm = ai
		goto o
	}
aA:
	if be != 84 {
		d = X
		goto a
	}
	F = X
	goto i
f:
	b9 = E + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if dE != 84 {
		d = b9
		goto a
	}
	F = b9
	goto i
g:
	Y = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if uint32(bg) < 48 {
		d = Y
		goto a
	}
	if uint32(bg) <= 57 {
		goto aB
	}
	if bg != 84 {
		d = Y
		goto a
	}
	F = Y
	goto i
j:
	X = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if uint32(be) < 48 {
		d = X
		goto a
	}
	if 57 < uint32(be) {
		goto aA
	}
	bZ = L + 2
	b0 = u - bZ
	if b0 < 3 {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	ag = bZ
	b1 = b0
aC:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(bf) <= 67 {
		goto aD
	}
	switch bf - 68 {
	case 0:
		E = ag
		goto f
	default:
		d = X
		goto a
	case 19:
		D = ag
		goto g
	}
l:
	C = V + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if uint32(bd) < 48 {
		d = C
		goto a
	}
	if uint32(bd) <= 57 {
		goto aE
	}
	if bd != 84 {
		d = C
		goto a
	}
	F = C
	goto i
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if uint32(aB) < 48 {
		f = e
		goto b
	}
	if aB != 48 {
		goto aF
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if uint32((dx-49)&255) < 9 {
		goto p
	}
	f = e
	goto b
w:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c2 != 45 {
		d = g
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uint32(ba) < 48 {
		d = g
		goto a
	}
	if 51 <= uint32(ba) {
		goto aG
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if 10 <= uint32((c4-48)&255) {
		d = g
		goto a
	}
aH:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if c5 != 84 {
		d = g
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if uint32(bb) < 48 {
		d = g
		goto a
	}
	if 50 <= uint32(bb) {
		goto aI
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if 10 <= uint32((c7-48)&255) {
		d = g
		goto a
	}
aJ:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if c8 != 58 {
		d = g
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if 6 <= uint32((c9-48)&255) {
		d = g
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if uint32((da-58)&255) < 246 {
		d = g
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if db != 58 {
		d = g
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if uint32((dc-54)&255) < 250 {
		d = g
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if uint32((dd-58)&255) < 246 {
		d = g
		goto a
	}
	bR = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	bS = 1
	af = Fn9493(m, bS, 21)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = df
	er = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(af))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	et = Fn347(m, b+76, 4)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(bT))) = et
	dh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh + 1
	eu = Fn347(m, b+76, 2)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = eu
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj + 1
	ev = Fn347(m, b+76, 2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dl)+16)) = ev
	dm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm + 1
	ew = Fn347(m, b+76, 2)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(do)+24)) = ew
	dp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp + 1
	ex = Fn347(m, b+76, 2)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dr)+32)) = ex
	ds = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ds + 1
	ey = Fn347(m, b+76, 2)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(du)+40)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Fn9438(m, af)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	aa = bR
	ak = j
	al = k
	am = l
	an = n
	ao = o
	A = b
	aL = bS
	aM = ae
	aN = B
	aO = R
	aP = S
	aQ = T
	goto k
q:
	ab = c + 1
	aR = u
	bw = B
	goto r
I:
	if uint32(x) <= 10 {
		goto aK
	}
	switch x - 32 {
	case 0, 12:
		goto q
	default:
		goto h
	}
aK:
	if x != 0 {
		goto aL
	}
aM:
	bJ = 1
	bK = B + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	bL = c + bJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	ab = bL
	aR = u
	bw = bK
	goto r
aL:
	if uint32(x) < 9 {
		goto h
	}
	if x != 10 {
		goto q
	}
	goto aM
aN:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 10 <= uint32((c1-48)&255) {
		d = g
		goto a
	}
	goto w
x:
	if uint32(az) <= 87 {
		goto aO
	}
	if az != 89 {
		d = g
		goto a
	}
	V = aA
	goto l
aP:
	bP = ay
	a5 = bM
	a6 = u - c - 6
aQ:
	a7 = bP & 255
	if uint32(a7) <= 57 {
		goto aR
	}
	if a7 != 68 {
		d = g
		goto a
	}
	E = a5
	goto f
aS:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if uint32(a4) < 48 {
		d = g
		goto a
	}
	if a4 == 48 {
		goto aN
	}
	if 50 <= uint32(a4) {
		d = g
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 3 <= uint32((c0-48)&255) {
		d = g
		goto a
	}
	goto w
aT:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if uint32((cZ-49)&255) < 9 {
		goto t
	}
	f = e
	goto b
aU:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if uint32((cY-49)&255) < 9 {
		goto v
	}
	f = e
	goto b
aV:
	if uint32(J) <= 87 {
		goto aW
	}
	if J != 89 {
		d = g
		goto a
	}
	V = ax
	goto l
aX:
	if J != 68 {
		d = g
		goto a
	}
	E = ax
	goto f
aY:
	if au == 48 {
		goto aU
	}
	if 50 <= uint32(au) {
		f = e
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 3 <= uint32((cX-48)&255) {
		f = e
		goto b
	}
	goto v
aZ:
	if H != 89 {
		d = g
		goto a
	}
	V = av
	goto l
a0:
	if H != 68 {
		d = g
		goto a
	}
	E = av
	goto f
a1:
	if uint32(I) <= 87 {
		goto a2
	}
	if I != 89 {
		d = g
		goto a
	}
	V = aw
	goto l
a3:
	if I != 68 {
		d = g
		goto a
	}
	E = aw
	goto f
a4:
	U = 2
a5:
	a2 = c + U
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if 245 < uint32((cT-58)&255) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	bO = 1
	a3 = Fn9493(m, bO, c-aZ+U+bO)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	if U != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3 + 1
	eq = Fn347(m, b+76, 9)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(eq)
	Fn9438(m, a3)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	aa = a2
	ak = j
	al = k
	am = l
	an = n
	ao = o
	A = b
	aL = at
	aM = ae
	aN = B
	aO = R
	aP = S
	aQ = T
	goto k
a9:
	av = c + 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(H) <= 76 {
		goto ba
	}
	if 87 < uint32(H) {
		goto aZ
	}
	switch H - 77 {
	case 0:
		L = av
		goto j
	default:
		d = g
		goto a
	case 10:
		D = av
		goto g
	}
L:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((cS-58)&255) < 246 {
		goto h
	}
	if uint32(u) <= uint32(c+2) {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	goto a4
K:
	g = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(a1) < 48 {
		d = g
		goto a
	}
	if uint32(a1) < 58 {
		goto a9
	}
	if a1 == 84 {
		F = g
		goto i
	}
	d = g
	goto a
bb:
	e = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 10 <= uint32((cO-48)&255) {
		f = e
		goto b
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 10 <= uint32((cP-48)&255) {
		f = e
		goto b
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 10 <= uint32((cQ-48)&255) {
		f = e
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 47 < uint32(au) {
		goto aY
	}
	if au != 45 {
		f = e
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if uint32(a0) < 48 {
		f = e
		goto b
	}
	if a0 == 48 {
		goto aT
	}
	if 50 <= uint32(a0) {
		f = e
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 3 <= uint32((cR-48)&255) {
		f = e
		goto b
	}
	goto t
J:
	if x == 45 {
		goto h
	}
	if uint32(x) < 48 {
		goto q
	}
	if uint32(x) < 58 {
		goto bb
	}
	goto h
ba:
	if 57 < uint32(H) {
		goto a0
	}
	if uint32(H) < 48 {
		d = g
		goto a
	}
	aw = c + 3
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 76 < uint32(I) {
		goto a1
	}
	if 57 < uint32(I) {
		goto a3
	}
	if uint32(I) < 48 {
		d = g
		goto a
	}
	ax = c + 4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 76 < uint32(J) {
		goto aV
	}
	if 57 < uint32(J) {
		goto aX
	}
	if uint32(J) < 48 {
		d = g
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ay == 45 {
		goto aS
	}
	bM = c + 5
	if 76 < uint32(ay) {
		az = ay
		aA = bM
		goto x
	}
	goto aP
a6:
	bN = U + 1
	if uint32(c+bN) < uint32(u) {
		U = bN
		goto a5
	}
	q = j
	r = k
	s = l
	t = n
	p = o
	h = b
	goto d
a7:
	base.MemoryCopy(m, a3, c, U)
	goto a8
a2:
	switch I - 77 {
	case 0:
		L = aw
		goto j
	default:
		d = g
		goto a
	case 10:
		D = aw
		goto g
	}
aW:
	switch J - 77 {
	case 0:
		L = ax
		goto j
	default:
		d = g
		goto a
	case 10:
		D = ax
		goto g
	}
aR:
	if uint32(a7) < 48 {
		d = g
		goto a
	}
	if a6 < 3 {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	bQ = 1
	a8 = a5 + bQ
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if uint32(a9) <= 76 {
		bP = a9
		a5 = a8
		a6 = a6 - bQ
		goto aQ
	}
	az = a9
	aA = a8
	goto x
aO:
	switch az - 77 {
	case 0:
		L = aA
		goto j
	default:
		d = g
		goto a
	case 10:
		D = aA
		goto g
	}
aG:
	if ba != 51 {
		d = g
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if c3&254 != 48 {
		d = g
		goto a
	}
	goto aH
aI:
	if bb != 50 {
		d = g
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if 5 <= uint32((c6-48)&255) {
		d = g
		goto a
	}
	goto aJ
p:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dz != 84 {
		f = e
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if uint32(bc) < 48 {
		f = e
		goto b
	}
	if 50 <= uint32(bc) {
		goto bc
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if 10 <= uint32((dB-48)&255) {
		f = e
		goto b
	}
bd:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if 6 <= uint32((dC-48)&255) {
		f = e
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 10 <= uint32((dD-48)&255) {
		f = e
		goto b
	}
	bs = 12
	goto s
be:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 10 <= uint32((dy-48)&255) {
		f = e
		goto b
	}
	goto p
aF:
	if uint32(aB) < 51 {
		goto be
	}
	if aB != 51 {
		f = e
		goto b
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if dw&254 != 48 {
		f = e
		goto b
	}
	goto p
bc:
	if bc != 50 {
		f = e
		goto b
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if 5 <= uint32((dA-48)&255) {
		f = e
		goto b
	}
	goto bd
bf:
	W = bU
	bW = bV
bg:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 68 < uint32(K) {
		goto bh
	}
	if uint32(K) < 48 {
		d = C
		goto a
	}
	if uint32(K) < 58 {
		goto bi
	}
	if K != 68 {
		d = C
		goto a
	}
	E = W
	goto f
aE:
	bU = V + 2
	bV = u - bU
	if 3 <= bV {
		goto bf
	}
	q = j
	r = k
	s = l
	t = n
	p = o
	h = b
	goto d
bh:
	if uint32(K) <= 77 {
		goto bj
	}
	if K != 87 {
		d = C
		goto a
	}
	D = W
	goto g
bi:
	bX = 1
	bY = bW - bX
	if bY < 3 {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	W = W + bX
	bW = bY
	goto bg
bj:
	if K != 77 {
		d = C
		goto a
	}
	L = W
	goto j
aD:
	if 10 <= uint32((bf-48)&255) {
		d = X
		goto a
	}
	b2 = 1
	b3 = b1 - b2
	if 3 <= b3 {
		ag = ag + b2
		b1 = b3
		goto aC
	}
	q = j
	r = k
	s = l
	t = n
	p = o
	h = b
	goto d
bk:
	aC = b4
	b6 = b5
bl:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32(bh) < 48 {
		d = Y
		goto a
	}
	if uint32(bh) < 58 {
		goto bm
	}
	if bh != 68 {
		d = Y
		goto a
	}
	E = aC
	goto f
aB:
	b4 = D + 2
	b5 = u - b4
	if 3 <= b5 {
		goto bk
	}
	q = j
	r = k
	s = l
	t = n
	p = o
	h = b
	goto d
bm:
	b7 = 1
	b8 = b6 - b7
	if b8 < 3 {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	aC = aC + b7
	b6 = b8
	goto bl
as:
	d = Z
	goto a
o:
	d = bm + 1
	goto a
y:
	aH = aG + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	if 9 < uint32((dH-48)&255) {
		d = aH
		goto a
	}
	ch = aG + 3
	if uint32(u) <= uint32(ch) {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	aI = ch
bn:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32(bl) < 48 {
		d = aH
		goto a
	}
	if uint32(bl) < 58 {
		goto bo
	}
	if bl != 83 {
		d = aH
		goto a
	}
	bm = aI
	goto o
au:
	if uint32(N) <= 77 {
		goto bp
	}
	if N != 83 {
		d = Z
		goto a
	}
	bm = cc
	goto o
av:
	d = Z
	goto a
aw:
	bj = 1
	cd = cb - bj
	if aD+cd < 2 {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	aE = aE + bj
	bi = bi - bj
	cb = cd
	goto at
bp:
	if N != 77 {
		d = Z
		goto a
	}
	aG = aF + 1
	goto y
ay:
	if 10 <= uint32((bk-48)&255) {
		d = ah
		goto a
	}
	cf = 1
	cg = ce - cf
	if 2 <= cg {
		ce = cg
		ai = ai + cf
		goto ax
	}
	q = j
	r = k
	s = l
	t = n
	p = o
	h = b
	goto d
az:
	aG = ai - 1
	goto y
bo:
	ci = aI + 1
	if uint32(u) <= uint32(ci) {
		q = j
		r = k
		s = l
		t = n
		p = o
		h = b
		goto d
	}
	aI = ci
	goto bn
ag:
	base.MemoryCopy(m, aj, c, ck)
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo + 2
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	bp = 1
	cm = dL
	goto ak
al:
	Fn346(m, b, 8450606)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto c
	}
	goto u
ao:
	if bp != 0 {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = Q
	goto e
ap:
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = Q
	goto e
an:
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = Q
	goto e
am:
	eA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eA + Q
	goto e
aq:
	ez = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ez + Q*7
	goto e
ar:
	*(*int64)(unsafe.Add(a, uint32(z))) = Q
	goto e
bq:
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = Q
	goto e
n:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if dW != 84 {
		f = e
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if uint32(br) < 48 {
		f = e
		goto b
	}
	if 50 <= uint32(br) {
		goto br
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 10 <= uint32((dY-48)&255) {
		f = e
		goto b
	}
bs:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if dZ != 58 {
		f = e
		goto b
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if 6 <= uint32((d0-48)&255) {
		f = e
		goto b
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if 10 <= uint32((d1-48)&255) {
		f = e
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if d2 != 58 {
		f = e
		goto b
	}
	bs = 16
	goto s
bt:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 10 <= uint32((dV-48)&255) {
		f = e
		goto b
	}
	goto n
af:
	if uint32(aJ) < 51 {
		goto bt
	}
	if aJ != 51 {
		f = e
		goto b
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if dT&254 != 48 {
		f = e
		goto b
	}
	goto n
br:
	if br != 50 {
		f = e
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if 5 <= uint32((dX-48)&255) {
		f = e
		goto b
	}
	goto bs
Z:
	cr = 72
	goto aa
ab:
	base.MemoryCopy(m, bv, c, cs)
	goto ac
ad:
	O = R
	goto ae
M:
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	goto T
}
func Fn1718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, eG, c, d, eH, bK, eI, f, eJ, bL, O, aH, eK, eL, aI, eM int32
	var bM, bN, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, n, bO int32
	var P, eZ, e0, e1, e2, e3, bP, e4, Q, R, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, aJ, fh, fi, g, k, F, D, bQ, fj, aK int32
	var bR, fk, aL, fl, aM, fm, fn, fo, fp, fq, fr, S, bS, ae, bT, bU int32
	var aN, aO, bV, bW, aP, bX, af, ag, fs, aQ, bY, aR, bZ, ah, T, b0 int32
	var ft, i, b1, b2, b3, fu, b4, aS, b5, b6, b7, aT, b8, b9, aU, ca int32
	var fv, cb, aV, cc, cd, aW, ce, cf, cg, ch, fw, aX, fx, j, ci, cj int32
	var ck, fy, cl, aY, cm, cn, co, aZ, cp, cq, a0, cr, fz, cs, a1, ct int32
	var cu, a2, cv, cw, cx, cy, a3, a4, fA, G, H, ai, aj, cz, fB, cA int32
	var cB, fC, a5, fD, a6, cC, cD, cE, cF, cG, cH, cI, cJ, fE, a7, cK int32
	var a8, a9, cL, cM, h, E, U, cN, V, fF, fG, W, fH, b, fI, r int32
	var fJ, fK, fL, fM, fN, s, fO, fP, fQ, X, Y, ak, ba, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, cO, cP, cQ, cR, f5 int32
	var f6, f7, f8, f9, al, cS, cT, cU, ga, gb, cV, gc, gd, ge, gf, am int32
	var an, gg, ao, cW, gh, gi, gj, gk, cX, gl, gm, gn, gp, gq, gr, cY int32
	var cZ, c0, bb, c1, c2, l, e, ap, bc, c3, gs, Z, aq, ar, I, c4 int32
	var gt, gu, bd, c5, be, bf, as, bg, J, aa, at, c6, u, c7, gv, c8 int32
	var t, c9, da, db, K, dc, au, dd, gw, gx, av, de, df, dg, dh, di int32
	var bh, bi, dj, bj, bk, dk, dl, o, dm, dn, aw, gy, ab, gz, gA, gB int32
	var do, dp, dq, gC, gD, dr, gE, bl, ax, ds, dt, gF, gG, gH, du, dv int32
	var gI, ay, gJ, bm, bn, bo, dw, gK, gL, az, bp, bq, br, gM, gN, dx int32
	var aA, gO, gP, gQ, dy, dz, dA, aB, L, dB, dC, gR, gS, gT, gU, bs int32
	var bt, dD, dE, bu, dF, dG, gV, dH, dI, ac, dJ, gW, dK, dL, dM, dN int32
	var dO, ad, gX, aC, N, bv, dP, dQ, gY, dR, gZ, g0, dS, dT, g1, dU int32
	var g2, g3, bw, bx, by, dV, bz, g4, dW, g5, g6, dX, g7, g8, dY, v int32
	var bA, dZ, bB, d0, g9, ha, d1, hb, bC, d2, bD, d3, hc, hd, d4, he int32
	var bE, d5, hf, d6, d7, hg, hh, aD, w, p, bF, aE, x, hi, bG, d8 int32
	var hj, d9, ea, hk, hl, eb, hm, hn, aF, y, ho, ec, ed, hp, hq, hr int32
	var hs, ht, hu, hv, bH, bI int32
	var aG, z, ee, ef, eg, eh, ei, ej, ek, A, el, em, en, eo, ep, eq int64
	var er, B, es, et, eu, ev, ew, ex, ey, C, ez, eA, eB, eC, eD, eE int64
	var eF, bJ int64
	_, _, _, _, _, _, _, _, _, _, _ = eO, eV, fc, ff, fW, f3, f7, ge, gm, gC, gG
	q = 0
	eG = m.G0
	c = eG - 656
	m.G0 = c
	d = Fn9493(m, 1, 28)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if l1 == 0 {
		goto M
	}
	eI = m.G0
	f = eI - 32
	m.G0 = f
	eJ = Fn27955(m, l1)
	a = m.M
	bL = eJ + l1
	if uint32(bL) < uint32(l1) {
		goto i
	}
	O = 20731999
	aH = bL
N:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eK != eL {
		goto i
	}
	aI = aH - 1
	if 20731996 <= uint32(O) {
		goto O
	}
P:
	if uint32(O) < 20731996 {
		bM = aI
		goto Q
	}
i:
	eM = Fn27955(m, l1)
	a = m.M
	bM = eM + l1
Q:
	bN = bM - l1 + 1
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if eN&1040 != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 20731996
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	eV = Fn11843(m, f+28, 4096, 8558252, f)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn27963(m, l1, 8820782)
	a = m.M
	if eX == 0 {
		goto T
	}
U:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = eY & 16
T:
	n = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.G0 = f + 32
	if n == 0 {
		goto j
	}
	bO = 0
	P = Fn9264(m, l1, 8990680, 8, bO, bO)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	e0 = Fn9242(m, P, c+224)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 < 0 {
		goto V
	}
	aG = *(*int64)(unsafe.Add(a, uint32(c)+272))
	if uint64(aG-2147483648) <= 18446744071562067975 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	Q = base.I32_wrap_i64(aG)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	R = Fn9485(m, Q)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	e7 = Fn9235(m, P, R, e6)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if e7 == e9 {
		goto X
	}
	fa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn1744(m, l0, fa, 8764280, 0)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
k:
	fc = Fn9230(m, P, 3)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
j:
	if d == 0 {
		a6 = n
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	G = fe
	H = n
e:
	if G == 9935896 {
		a5 = H
		goto l
	}
	ai = G
	aj = H
m:
	if ai == 0 {
		goto Z
	}
	cB = ai
aa:
	Fn9438(m, cB)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	a5 = aj
l:
	Fn9438(m, d)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	a6 = a5
Y:
	cC = 0
	if a6 == cC {
		h = l0
		E = l1
		U = c
		cN = q
		V = q
		goto ab
	}
	cD = l0
	cE = l1
	cF = a6
	cG = cC
	cH = c
	cI = q
	cJ = q
ac:
	Fn9438(m, cF)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	a7 = cD
	cK = cE
	a8 = cG
	a9 = cH
	cL = cI
	cM = cJ
ad:
	if a8 != 0 {
		w = a7
		p = a8
		bF = a9
		goto n
	}
	h = a7
	E = cK
	U = a9
	cN = cL
	V = cM
ab:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if fF&64 != 0 {
		goto ae
	}
af:
	W = 0
	fH = m.G0
	b = fH - 8448
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	base.MemoryFill(m, b+8296, W, int32(144))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = fI | 64
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bJ
	r = Fn9493(m, 1, 28)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if r == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	fL = Fn12064(m, E, b+8296)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL != 0 {
		goto o
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if fN&61440 != 16384 {
		goto o
	}
	s = Fn9262(m, E, 8, 0)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if s == 0 {
		v = V
		goto c
	}
	fP = Fn9263(m, s, b+4175)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP != 0 {
		goto ah
	}
	gm = Fn9230(m, s, 3)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
p:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if gp == 0 {
		goto q
	}
	v = V
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if bA != 0 {
		goto ai
	}
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if bC != 0 {
		goto ak
	}
al:
	if v != 0 {
		goto am
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if bE == 9935896 {
		goto r
	}
	if bE == 0 {
		goto an
	}
	d7 = bE
ao:
	Fn9438(m, d7)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
r:
	Fn9438(m, r)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	aD = 0
s:
	m.G0 = b + 8448
	if aD != 0 {
		w = h
		p = aD
		bF = U
		goto n
	}
	bH = U
	bI = -1
t:
	m.G0 = bH + 656
	return bI
a:
	return 0
n:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 0
	x = Fn9459(m)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if x == 0 {
		goto ap
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = eb
	*(*int32)(unsafe.Add(a, uint32(eb)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	hm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = hn
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	y = Fn9459(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if y != 0 {
		goto aq
	}
	hr = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn1716(m, hr)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn1716(m, ht)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
ar:
	Fn1747(m, w, 20)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	bH = bF
	bI = -1
	goto t
u:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D != -249691108 {
		goto as
	}
	fk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = fk
at:
	if aL != 21 {
		goto au
	}
	if l1 != 0 {
		goto v
	}
	if D == -249691108 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	fm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fm != 0 {
		goto av
	}
	fq = Fn9449(m, aM, 10793984)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	S = fq
aw:
	base.MemoryCopy(m, S, int32(9935896), int32(10793984))
	bS = S + 432
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	aN = bS
	aO = S
	bV = d + 16
	bW = d + 20
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bX = 8
	af = int32(uint32((aP^base.I32_rotr(aP, int32(16)))&-16711936)>>(uint(bX)%32)) ^ base.I32_rotr(aP, bX)
	*(*int32)(unsafe.Add(a, uint32(bW))) = af
	if uint32(af) <= uint32(F) {
		goto ay
	}
	a3 = aO
	a4 = 0
w:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = a4
	Fn1744(m, l0, 0, 9259913, c+96)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	G = a3
	H = k
	goto e
M:
	bK = 9935896
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	g = bK
	k = q
	F = 24986
	goto u
O:
	if uint32(l1) <= uint32(aI) {
		O = O - 1
		aH = aI
		goto N
	}
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 20731996
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bN
	eO = Fn11843(m, f+28, 4096, 8559535, f+16)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eR = Fn12066(m, eQ, 4)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != -1 {
		goto U
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn9438(m, eT)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto S
X:
	ff = Fn9230(m, P, 3)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	aJ = base.I32_div_u_s(Q, int32(432))
	if uint64(aG) <= 863 {
		goto az
	}
	if aJ*432 == Q {
		g = R
		k = n
		F = aJ
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 432
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = n
	Fn1744(m, l0, 0, 8428070, c+208)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ai = R
	aj = n
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = n
	e2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn1744(m, l0, e2, 9259641, c+160)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = n
	if aG < 8 {
		goto aA
	}
	bP = 8843927
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = bP
	Fn1744(m, l0, 0, 8565805, c+176)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto k
aA:
	bP = 8711509
	goto aB
az:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aJ
	Fn1744(m, l0, 0, 9259880, c+192)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	ai = R
	aj = n
	goto m
as:
	bQ = 8
	if int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(bQ)%32))^base.I32_rotr(D, bQ) == -249691108 {
		aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
		bR = 8
		aL = int32(uint32((aK^base.I32_rotr(aK, int32(16)))&-16711936)>>(uint(bR)%32)) ^ base.I32_rotr(aK, bR)
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = k
	Fn1744(m, l0, 0, 9259943, c+144)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	G = g
	H = k
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 90194313764
	Fn1744(m, l0, 0, 8955971, c+128)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	G = g
	H = k
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
	if uint32(F) < uint32(T) {
		goto aC
	}
	if l1 == 0 {
		goto y
	}
	b0 = ah + T + 1
	if F == b0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k
	Fn1744(m, l0, 0, 8432963, c+112)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	G = aR
	H = k
	goto e
ay:
	*(*int32)(unsafe.Add(a, uint32(bV))) = aN + af*432
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = 8
	aR = aO
	bZ = aN
	ah = af
	T = int32(uint32((aQ^base.I32_rotr(aQ, int32(16)))&-16711936)>>(uint(bY)%32)) ^ base.I32_rotr(aQ, bY)
	goto x
aD:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ag
	if uint32(F) < uint32(ag) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ae + ag*432
	fs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = g
	bZ = ae
	ah = ag
	T = fs
	goto x
v:
	ae = g + 432
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	bT = d + 16
	bU = d + 20
	if D == -249691108 {
		goto aD
	}
	aN = ae
	aO = g
	bV = bT
	bW = bU
	goto ax
av:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)+208))
	fo = m.T0[fn].(func(*base.Module, int32) int32)(m, 10793984)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	S = fo
	goto aw
aE:
	a3 = g
	a4 = 0
	goto w
aC:
	a3 = aR
	a4 = 1
	goto w
y:
	if D == -249691108 {
		goto z
	}
	if ah != 0 {
		goto aF
	}
	aX = T
aG:
	if aX == 0 {
		goto z
	}
	fx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = fx
	ci = aX
aH:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ck = 8
	fy = (cj<<(uint(ck)%32) | int32(uint32(cj)>>(uint(ck)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(fy)
	cl = j + 12
	aY = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 8
	*(*int32)(unsafe.Add(a, uint32(cl))) = int32(uint32((aY^base.I32_rotr(aY, int32(16)))&-16711936)>>(uint(cm)%32)) ^ base.I32_rotr(aY, cm)
	cn = 16
	co = j + cn
	aZ = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = 8
	*(*int32)(unsafe.Add(a, uint32(co))) = int32(uint32((aZ^base.I32_rotr(aZ, cn))&-16711936)>>(uint(cp)%32)) ^ base.I32_rotr(aZ, cp)
	cq = j + 20
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = 8
	*(*int32)(unsafe.Add(a, uint32(cq))) = int32(uint32((a0^base.I32_rotr(a0, int32(16)))&-16711936)>>(uint(cr)%32)) ^ base.I32_rotr(a0, cr)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	switch fz - 5 {
	case 0, 8, 12, 13, 14, 15, 36, 40, 41, 56:
		goto aI
	default:
	}
	cw = j + 32
	B = *(*int64)(unsafe.Add(a, uint32(cw)))
	es = 56
	et = 65280
	eu = 40
	ev = 16711680
	ew = 24
	ex = 4278190080
	ey = 8
	*(*int64)(unsafe.Add(a, uint32(cw))) = B<<(uint(es)%64) | B&et<<(uint(eu)%64) | (B&ev<<(uint(ew)%64) | B&ex<<(uint(ey)%64)) | (int64(uint64(B)>>(uint(ey)%64))&ex | int64(uint64(B)>>(uint(ew)%64))&ev | (int64(uint64(B)>>(uint(eu)%64))&et | int64(uint64(B)>>(uint(es)%64))))
	cx = j + 24
	C = *(*int64)(unsafe.Add(a, uint32(cx)))
	ez = 56
	eA = 65280
	eB = 40
	eC = 16711680
	eD = 24
	eE = 4278190080
	eF = 8
	*(*int64)(unsafe.Add(a, uint32(cx))) = C<<(uint(ez)%64) | C&eA<<(uint(eB)%64) | (C&eC<<(uint(eD)%64) | C&eE<<(uint(eF)%64)) | (int64(uint64(C)>>(uint(eF)%64))&eE | int64(uint64(C)>>(uint(eD)%64))&eC | (int64(uint64(C)>>(uint(eB)%64))&eA | int64(uint64(C)>>(uint(ez)%64))))
aJ:
	cy = ci - 1
	if cy != 0 {
		j = j + 432
		ci = cy
		goto aH
	}
z:
	if k == 0 {
		a7 = l0
		cK = l1
		a8 = d
		a9 = c
		cL = q
		cM = q
		goto ad
	}
	cD = l0
	cE = l1
	cF = k
	cG = d
	cH = c
	cI = q
	cJ = q
	goto ac
aF:
	i = bZ
	b1 = ah
aK:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	b3 = 8
	fu = (b2<<(uint(b3)%32) | int32(uint32(b2)>>(uint(b3)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(fu)
	b4 = i + 12
	aS = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = 8
	*(*int32)(unsafe.Add(a, uint32(b4))) = int32(uint32((aS^base.I32_rotr(aS, int32(16)))&-16711936)>>(uint(b5)%32)) ^ base.I32_rotr(aS, b5)
	b6 = 16
	b7 = i + b6
	aT = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = 8
	*(*int32)(unsafe.Add(a, uint32(b7))) = int32(uint32((aT^base.I32_rotr(aT, b6))&-16711936)>>(uint(b8)%32)) ^ base.I32_rotr(aT, b8)
	b9 = i + 20
	aU = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = 8
	*(*int32)(unsafe.Add(a, uint32(b9))) = int32(uint32((aU^base.I32_rotr(aU, int32(16)))&-16711936)>>(uint(ca)%32)) ^ base.I32_rotr(aU, ca)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	switch fv - 5 {
	case 0, 8, 12, 13, 14, 15, 36, 40, 41, 56:
		goto aL
	default:
	}
	cf = i + 32
	z = *(*int64)(unsafe.Add(a, uint32(cf)))
	ee = 56
	ef = 65280
	eg = 40
	eh = 16711680
	ei = 24
	ej = 4278190080
	ek = 8
	*(*int64)(unsafe.Add(a, uint32(cf))) = z<<(uint(ee)%64) | z&ef<<(uint(eg)%64) | (z&eh<<(uint(ei)%64) | z&ej<<(uint(ek)%64)) | (int64(uint64(z)>>(uint(ek)%64))&ej | int64(uint64(z)>>(uint(ei)%64))&eh | (int64(uint64(z)>>(uint(eg)%64))&ef | int64(uint64(z)>>(uint(ee)%64))))
	cg = i + 24
	A = *(*int64)(unsafe.Add(a, uint32(cg)))
	el = 56
	em = 65280
	en = 40
	eo = 16711680
	ep = 24
	eq = 4278190080
	er = 8
	*(*int64)(unsafe.Add(a, uint32(cg))) = A<<(uint(el)%64) | A&em<<(uint(en)%64) | (A&eo<<(uint(ep)%64) | A&eq<<(uint(er)%64)) | (int64(uint64(A)>>(uint(er)%64))&eq | int64(uint64(A)>>(uint(ep)%64))&eo | (int64(uint64(A)>>(uint(en)%64))&em | int64(uint64(A)>>(uint(el)%64))))
aM:
	ch = b1 - 1
	if ch != 0 {
		i = i + 432
		b1 = ch
		goto aK
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aX = fw
	goto aG
aL:
	cb = i + 24
	aV = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = 8
	*(*int32)(unsafe.Add(a, uint32(cb))) = int32(uint32((aV^base.I32_rotr(aV, int32(16)))&-16711936)>>(uint(cc)%32)) ^ base.I32_rotr(aV, cc)
	cd = i + 28
	aW = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = 8
	*(*int32)(unsafe.Add(a, uint32(cd))) = int32(uint32((aW^base.I32_rotr(aW, int32(16)))&-16711936)>>(uint(ce)%32)) ^ base.I32_rotr(aW, ce)
	goto aM
aI:
	cs = j + 24
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = 8
	*(*int32)(unsafe.Add(a, uint32(cs))) = int32(uint32((a1^base.I32_rotr(a1, int32(16)))&-16711936)>>(uint(ct)%32)) ^ base.I32_rotr(a1, ct)
	cu = j + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = 8
	*(*int32)(unsafe.Add(a, uint32(cu))) = int32(uint32((a2^base.I32_rotr(a2, int32(16)))&-16711936)>>(uint(cv)%32)) ^ base.I32_rotr(a2, cv)
	goto aJ
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cz != 0 {
		goto aN
	}
aO:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cA == 0 {
		a5 = aj
		goto l
	}
	cB = cA
	goto aa
aN:
	Fn9438(m, cz)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto aO
ae:
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = E
	Fn1771(m, 9260369, U+80)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto af
ag:
	Fn1747(m, h, 28)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	aD = W
	goto s
q:
	cY = b + 8272
	cZ = 12
	c0 = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = cY
	c1 = 1
	c2 = V
aP:
	l = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if e != 0 {
		goto aQ
	}
	if l == 0 {
		goto h
	}
	Fn27931(m, l, e, 12, 1157)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
h:
	dY = 1
	if c1 != 0 {
		bb = cY | cZ
		c1 = 0
		c2 = dY
		goto aP
	}
	v = dY
	goto c
o:
	Fn1725(m, h, E, b+8444, b+8272)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if gr == 0 {
		goto q
	}
	v = V
	goto c
ah:
	X = W
	Y = W
	ak = cN
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 4175
	ba = Fn9111(m, b - -64, 4096, 8561871, b+32)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if ba < 0 {
		goto aR
	}
	fY = Fn12064(m, b - -64, b+8296)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != -1 {
		goto aS
	}
aT:
	f1 = Fn9263(m, s, b+4175)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 != 0 {
		goto A
	}
	f3 = Fn9230(m, s, 3)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if X != 0 {
		am = X
		an = Y
		goto B
	}
	goto p
B:
	Fn27931(m, am, an, 4, 1156)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if an != 0 {
		goto aU
	}
aV:
	Fn9438(m, am)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto p
aW:
	ge = Fn9230(m, s, 3)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	am = al
	an = cV
	goto B
aR:
	fS = Fn27955(m, E)
	a = m.M
	fT = Fn27955(m, b+4175)
	a = m.M
	Fn1747(m, h, fS+fT+2)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	fW = Fn9230(m, s, 3)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	v = base.B2i32(fV == -1)
	goto c
aX:
	if uint32(Y) < uint32(ak) {
		al = X
		cS = ak
		goto C
	}
	cO = 2
	cP = ak<<1 | cO
	cQ = cP << (uint(cO) % 32)
	cR = Fn9486(m, X, cQ)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if cR != 0 {
		al = cR
		cS = cP
		goto C
	}
	Fn1747(m, h, cQ)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = Fn9230(m, s, 3)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	v = base.B2i32(f9 == -1)
	goto c
aS:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if f0&61440 == 32768 {
		goto aX
	}
	goto aT
C:
	cT = 4095
	if uint32(cT) <= uint32(ba) {
		goto aY
	}
	cU = ba
aZ:
	ga = Fn9495(m, b - -64, cU)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al+Y<<2))) = ga
	cV = Y + 1
	gc = Fn9263(m, s, b+4175)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		X = al
		Y = cV
		ak = cS
		goto A
	}
	goto aW
aY:
	cU = cT
	goto aZ
aU:
	ao = am
	cW = an
a0:
	gh = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn1725(m, h, gh, b+8444, b+8272)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn9438(m, gj)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cX = cW - 1
	if cX != 0 {
		ao = ao + 4
		cW = cX
		goto a0
	}
	goto aV
aQ:
	ap = 0
a1:
	bc = l + ap*12
	c3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+2)))
	if gs == 0 {
		goto a2
	}
	ay = ap + 1
D:
	if uint32(ay) < uint32(e) {
		ap = ay
		goto a1
	}
	Fn27931(m, l, e, 12, 1157)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	bm = l
	bn = l + 12
	bo = 0
a3:
	dw = *(*int32)(unsafe.Add(a, uint32(bm)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+2)))
	if gK != 0 {
		goto E
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+6)))
	if gL != 3 {
		goto E
	}
	az = bo + 1
	if uint32(az) < uint32(e) {
		goto a4
	}
	bp = az
a5:
	if uint32(e) <= uint32(az) {
		aA = bp
		goto F
	}
	bq = az
	br = bn
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(br)))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+2)))
	if gN != 0 {
		goto a7
	}
	aA = bq
F:
	if aA == e {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l+aA*12)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = gP
	Fn1771(m, 8446026, 0)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
G:
	dA = e & 3
	aB = 0
	if 4 <= uint32(e) {
		goto a8
	}
	dD = aB
	dE = aB
a9:
	bu = l + dE*12 + 4
	dF = dD
	dG = dA
ba:
	gV = *(*int32)(unsafe.Add(a, uint32(bu)))
	dH = gV + dF
	dI = dG - 1
	if dI != 0 {
		bu = bu + 12
		dF = dH
		dG = dI
		goto ba
	}
	ac = dH
bb:
	if 9942054 <= uint32(ac) {
		goto bc
	}
	dK = c2 << 2
	dL = r + 20 + dK
	dM = dK + (r + cZ)
	if ac == 0 {
		goto bd
	}
	dO = ac * 432
	ad = Fn9485(m, dO)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ad
	if ad != 0 {
		goto be
	}
	Fn1747(m, h, dO)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	v = 0
	goto c
a2:
	Z = ap + 1
	aq = c3
	ar = bc
bf:
	I = *(*int32)(unsafe.Add(a, uint32(bc)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+6)))
	switch c4 - 1 {
	case 0, 1, 3, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 41, 42, 43, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60:
		goto bg
	default:
	case 4, 12, 16, 17, 18, 19:
		goto bh
	}
H:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if gy&1 == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ar)))
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+224)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+160)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab + 224
	if gB != 0 {
		goto bi
	}
	do = 9234994
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = do
	if gA != 0 {
		goto bk
	}
	dp = 9355702
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dp
	if gz&32 != 0 {
		goto bm
	}
	dq = 20731984
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dq
	gC = Fn27900(m, c0, 9312214, b+16)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if gE&32 == 0 {
		goto d
	}
	bl = dr + 160
	ax = Fn27963(m, bl, 20731984)
	a = m.M
	if ax == 0 {
		goto d
	}
	if ax == bl {
		goto I
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	if uint32(ds-9) < 5 {
		goto I
	}
	if ds != 32 {
		goto d
	}
I:
	dt = ax + 5
	if dt-bl == 128 {
		goto J
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	switch gF {
	case 0, 9, 10, 11, 12, 13, 32:
		goto J
	default:
	}
d:
	if uint32(e) <= uint32(Z) {
		goto bo
	}
	du = ar + 12
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+2)))
	if gI != 0 {
		Z = Z + 1
		aq = dv
		ar = du
		goto bf
	}
	ay = Z
	goto D
f:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(aw)
	goto H
bh:
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bd = *(*int32)(unsafe.Add(a, uint32(I)+28))
	c5 = 1
	be = gu | int32(uint32(bd)>>(uint(c5)%32))&32 | bd<<(uint(c5)%32)&64
	if bd&96 != 0 {
		goto bp
	}
bq:
	if be&96 != 0 {
		goto H
	}
	switch c4 - 17 {
	case 0, 3:
		goto br
	default:
	}
	aw = be | 32
	goto f
bg:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	aw = gt | 32
	goto f
bp:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(be)
	goto bq
br:
	bf = aq + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+5)))
	bg = 0
	if as == 0 {
		goto bs
	}
	J = bg
	aa = bg
	at = bg
bt:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(bf+J))))
	u = c6 & 255
	if 0 <= c6 {
		goto bu
	}
	t = -1
	if u&64 == 0 {
		o = t
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[11]))))
	if c9 == 241 {
		o = t
		goto b
	}
	da = u & 32
	if da == 0 {
		goto bv
	}
	if u&16 == 0 {
		goto bw
	}
	if u&8 == 0 {
		goto bx
	}
	db = 4
	if u&db == 0 {
		K = db
		goto g
	}
	if u&2 != 0 {
		o = t
		goto b
	}
	K = 5
g:
	dc = J + 1
	if uint32(as) <= uint32(dc) {
		bj = aa
		bk = at
		goto K
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bf+dc))))
	dd = int32(uint32(c9)>>3) & 30
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[12]))))
	if uint32(au) < uint32(gw) {
		o = t
		goto b
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[13]))))
	if uint32(gx) < uint32(au) {
		o = t
		goto b
	}
	if 0 <= base.I32_extend8_s(au) {
		o = t
		goto b
	}
	if au&64 != 0 {
		o = t
		goto b
	}
	if da != 0 {
		goto by
	}
bz:
	di = J + K
	bh = aa
	bi = 1
bA:
	dj = di + 1
	if uint32(dj) < uint32(as) {
		J = dj
		aa = bh
		at = bi
		goto bt
	}
	bj = bh
	bk = bi
K:
	if bk != 0 {
		goto bB
	}
	dk = 1
bC:
	if bj != 0 {
		goto bD
	}
	dl = dk
bE:
	o = dl
b:
	dm = o
bF:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if dm <= 0 {
		aw = dn | 32
		goto f
	}
	aw = dn | 64
	goto f
bs:
	dm = 1
	goto bF
bu:
	c7 = 1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	if gv != c7 {
		goto bG
	}
	c8 = aa
bH:
	di = J
	bh = c8
	bi = at
	goto bA
bG:
	c8 = c7
	goto bH
bv:
	K = 1
	goto g
bw:
	K = 2
	goto g
bx:
	K = 3
	goto g
by:
	av = J + 2
	de = K - 1
bI:
	if uint32(as) <= uint32(av) {
		bj = aa
		bk = at
		goto K
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(bf+av))))
	if 0 <= df {
		o = t
		goto b
	}
	if df&64 != 0 {
		o = t
		goto b
	}
	dg = 1
	dh = de - dg
	if dh != 0 {
		av = av + dg
		de = dh
		goto bI
	}
	goto bz
bB:
	dk = 2
	goto bC
bD:
	dl = 0
	goto bE
bi:
	do = ab + 160
	goto bj
bk:
	dp = 9295316
	goto bl
bm:
	dq = 20731989
	goto bn
J:
	gG = Fn27911(m, 9320005, 39, 1, c0)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto d
bo:
	ay = Z
	goto D
E:
	dy = 12
	dz = bo + 1
	if e != dz {
		bm = bm + dy
		bn = bn + dy
		bo = dz
		goto a3
	}
	goto G
a4:
	bp = e
	goto a5
a7:
	dx = bq + 1
	if uint32(dx) < uint32(e) {
		bq = dx
		br = br + 12
		goto a6
	}
	aA = bp
	goto F
a8:
	L = l + 40
	dB = aB
	dC = aB
bJ:
	gR = *(*int32)(unsafe.Add(a, uint32(L)))
	gS = *(*int32)(unsafe.Add(a, uint32(L-12)))
	gT = *(*int32)(unsafe.Add(a, uint32(L-24)))
	gU = *(*int32)(unsafe.Add(a, uint32(L-36)))
	bs = gR + (gS + (gT + (gU + dB)))
	bt = dC + 4
	if e&-4 != bt {
		L = L + 48
		dB = bs
		dC = bt
		goto bJ
	}
	if dA == 0 {
		ac = bs
		goto bb
	}
	dD = bs
	dE = bt
	goto a9
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	dJ = 0
	Fn1744(m, h, dJ, 9227937, b)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	v = dJ
	goto c
bd:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	goto h
be:
	aC = 0
	if e != 1 {
		goto bK
	}
	by = aC
	dV = aC
bL:
	bz = l + dV*12
	g4 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dW = g4 * 432
	if dW != 0 {
		goto bM
	}
bN:
	g6 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	dX = g6 + by
bO:
	*(*int32)(unsafe.Add(a, uint32(dL))) = dX
	goto h
bK:
	N = l
	bv = aC
	dP = aC
bP:
	dQ = N + 4
	gY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = gY * 432
	if dR != 0 {
		goto bQ
	}
bR:
	g0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = g0 + bv
	dT = N + 16
	g1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = g1 * 432
	if dU != 0 {
		goto bS
	}
bT:
	g3 = *(*int32)(unsafe.Add(a, uint32(dT)))
	bw = g3 + dS
	bx = dP + 2
	if e&-2 != bx {
		N = N + 24
		bv = bw
		dP = bx
		goto bP
	}
	if e&1 == 0 {
		dX = bw
		goto bO
	}
	by = bw
	dV = bx
	goto bL
bQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(N)))
	base.MemoryCopy(m, ad+bv*432, gZ, dR)
	goto bR
bS:
	g2 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	base.MemoryCopy(m, ad+dS*432, g2, dU)
	goto bT
bM:
	g5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	base.MemoryCopy(m, ad+by*432, g5, dW)
	goto bN
ai:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if dZ != 0 {
		goto bU
	}
bV:
	Fn9438(m, bA)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto aj
bU:
	bB = bA
	d0 = dZ
bW:
	g9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	Fn9438(m, g9)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	d1 = d0 - 1
	if d1 != 0 {
		bB = bB + 12
		d0 = d1
		goto bW
	}
	goto bV
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if d2 != 0 {
		goto bX
	}
bY:
	Fn9438(m, bC)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto al
bX:
	bD = bC
	d3 = d2
bZ:
	hc = *(*int32)(unsafe.Add(a, uint32(bD)))
	Fn9438(m, hc)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	d4 = d3 - 1
	if d4 != 0 {
		bD = bD + 12
		d3 = d4
		goto bZ
	}
	goto bY
am:
	aD = r
	goto s
an:
	d5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d5 != 0 {
		goto b0
	}
b1:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if d6 == 0 {
		goto r
	}
	d7 = d6
	goto ao
b0:
	Fn9438(m, d5)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto b1
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if bG == 9935896 {
		goto L
	}
	if bG == 0 {
		goto b2
	}
	ea = bG
b3:
	Fn9438(m, ea)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
L:
	Fn9438(m, p)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto ar
b2:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d8 != 0 {
		goto b4
	}
b5:
	d9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if d9 == 0 {
		goto L
	}
	ea = d9
	goto b3
b4:
	Fn9438(m, d8)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto b5
aq:
	ec = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ec
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = y
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ed
	hp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(y))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = hq
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aF
	bH = bF
	bI = ed
	goto t
}
func Fn1778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, bv, fc, fd, fe, ff, fg, fh, cE, aB, cF, cG, J, fi, w, aC int64
	var aD, aE, aF, aG, aH, aI, cH, x, cI, y, aJ, aK, aL, aM, aN, aO int64
	var aP, cJ, z, cK, fj, aQ, cL, cM, cN, g, d, k int64
	var fk, b, o, r, bw, aR, cO, bx, fl, by, fm, fn, fo, cP, cQ, bz int32
	var bA, bB, cR, s, cS, ab, i, fp, cT, cU, bC, cV, cW, cX, K, fq int32
	var bD, cY, cZ, c0, c1, fr, bE, ac, fs, bF, bG, bH, c2, c3, c4, bI int32
	var c5, bJ, c6, bK, ft, t, c7, A, bL, B, c8, c9, da, L, bM, aS int32
	var fu, N, db, fv, fw, dc, fx, dd, bN, bO, bP, bQ, de, fy, bR, df int32
	var bS, H, ad, fz, fA, dg, dh, fB, fC, di, O, bT, fD, fE, dj, dk int32
	var dl, dm, fF, fG, dn, ae, aT, fH, fI, do, dp, fJ, fK, dq, h, fL int32
	var dr, fM, aU, ds, fN, dt, fO, du, fP, af, p, fQ, dv, bU, fR, dw int32
	var fS, dx, fT, dy, fU, dz, fV, dA, fW, fX, ag, ah, fY, fZ, f0, dB int32
	var f1, dC, f2, dD, dE, aV, f3, f4, dF, bV, P, f5, ai, aj, f6, f7 int32
	var f8, dG, f9, dH, ga, dI, dJ, aW, gb, gc, dK, bW, ak, al, bX, dL int32
	var gd, ge, gf, dM, gg, dN, gh, dO, dP, aX, gi, gj, dQ, bY, Q, gk int32
	var gl, gm, dR, gn, dS, gp, gq, gr, gs, gt, gu, gv, gw, dT, gx, dU int32
	var gy, bZ, gz, c, C, R, gA, dV, dW, aY, aZ, dX, dY, dZ, am, S int32
	var a0, d0, an, b0, d1, d2, d3, d4, d5, b1, d6, d7, d8, d9, ea, b2 int32
	var eb, gB, ec, ed, ee, ef, ao, a1, a2, I, eg, ap, q, b3, eh, b4 int32
	var ei, a3, ej, b5, ek, a4, el, em, b6, en, a5, eo, D, u, E, aq int32
	var gC, a6, a7, b7, b8, ep, b9, eq, er, ca, ar, as, at, T, U, V int32
	var a8, a9, es, et, cb, eu, ev, ew, ba, bb, gD, gE, ex, gF, gG, bc int32
	var gH, gI, gJ, gK, ey, cc, ez, cd, W, ce, au, eA, cf, eB, eC, bd int32
	var be, eD, eE, gL, eF, eG, av, bf, n, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, eH, cg, ch, bg, g2, g3, g4 int32
	var eI, eJ, eK, eL, ci, g5, g6, g7, g8, eM, eN, eO, eP, eQ, eR, eS int32
	var cj, ck, eT, g9, ha, hb, hc, eU, aw, X, cl, eV, cm, eW, bh, eX int32
	var cn, eY, bi, eZ, co, e0, bj, e1, F, v, G, ax, hd, bk, bl, cp int32
	var cq, e2, cr, e3, e4, cs, ay, az, aA, Y, Z, aa, bm, bn, e5, e6 int32
	var ct, e7, e8, e9, bo, bp, he, hf, l, cu, hg, hh, hi, hj, hk, hl int32
	var bq, cv, hm, hn, ho, hp, cw, hq, hr, hs, ht, cx, hu, hv, hw, hx int32
	var hy, fa, hz, cy, hA, hB, hC, cz, hD, hE, hF, hG, fb, hH, cA, hI int32
	var hJ, hK, cB, hL, hM, hN, cC, hO, hP, hQ, hR, cD, hS, hT, hU, hV int32
	var j, hW, hX, hY, hZ, h0, h1, h2, e int32
	var br, bs float32
	var bt, bu float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gE, gF, gJ, gM, g0, g3, g6, ha, hf, hi, ho, hs, hw, hB, hE, hJ
	_, _, _, _ = hM, hQ, hU, h0
	f = 0
	fk = m.G0
	b = fk - 384
	m.G0 = b
	o = l0 + 80
	r = l1 + 32
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	bw = base.I32_wrap_i64(bv)
	aR = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	switch cO - aR {
	case 0:
		goto N
	case 1, 6, 9, 54, 55, 56, 57, 58, 59:
		goto O
	case 2, 46:
		g = f
		d = f
		goto c
	case 3, 5, 7, 8, 10, 11, 13, 14, 15, 20, 21, 22:
		goto P
	case 4, 12, 60:
		goto Q
	case 16:
		goto R
	case 17, 18:
		goto S
	case 19:
		goto T
	case 23, 24, 25, 26, 27, 28, 29, 30, 31, 41, 42, 43, 51:
		goto U
	case 32, 33, 34:
		goto V
	case 35, 36, 37:
		goto W
	default:
	case 40, 44:
		e = aR
		goto b
	case 45:
		goto X
	case 47:
		goto Y
	case 48, 49, 50:
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cO
	Fn1746(m, l0, 9254466, b)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 384
	return e
c:
	k = Fn1721(m, l0, l1, g)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bq - 33 {
	case 0:
		goto aa
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto y
	case 5:
		goto ab
	case 27:
		goto ac
	case 28:
		goto ad
	case 29:
		goto ae
	default:
	}
	if bq == 94 {
		goto af
	}
	if bq != 120 {
		goto y
	}
	cv = 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hm&cv == 0 {
		j = cv
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	hn = *(*int32)(unsafe.Add(a, _consts[10]))
	ho = Fn27900(m, hn, 9206167, b+48)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	j = cv
d:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hW&1 == 0 {
		e = j
		goto b
	}
	hX = Fn1719(m, l1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hX
	hZ = *(*int32)(unsafe.Add(a, _consts[10]))
	h0 = Fn27900(m, hZ, 9302445, b+32)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	e = j
	goto b
z:
	if uint64(cM) < uint64(cL) {
		goto ag
	}
	cN = 1
ah:
	g = cN
	d = f
	goto c
i:
	g = aQ
	d = bv
	goto c
N:
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	aQ = fj
	goto i
Z:
	w = *(*int64)(unsafe.Add(a, uint32(r)))
	aC = 56
	aD = 65280
	aE = 40
	aF = 16711680
	aG = 24
	aH = 4278190080
	aI = 8
	cH = w<<(uint(aC)%64) | w&aD<<(uint(aE)%64) | (w&aF<<(uint(aG)%64) | w&aH<<(uint(aI)%64)) | (int64(uint64(w)>>(uint(aI)%64))&aH | int64(uint64(w)>>(uint(aG)%64))&aF | (int64(uint64(w)>>(uint(aE)%64))&aD | int64(uint64(w)>>(uint(aC)%64))))
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	cI = x<<(uint(aC)%64) | x&aD<<(uint(aE)%64) | (x&aF<<(uint(aG)%64) | x&aH<<(uint(aI)%64)) | (int64(uint64(x)>>(uint(aI)%64))&aH | int64(uint64(x)>>(uint(aG)%64))&aF | (int64(uint64(x)>>(uint(aE)%64))&aD | int64(uint64(x)>>(uint(aC)%64))))
	if cH != cI {
		cL = cI
		cM = cH
		goto z
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	aJ = 56
	aK = 65280
	aL = 40
	aM = 16711680
	aN = 24
	aO = 4278190080
	aP = 8
	cJ = y<<(uint(aJ)%64) | y&aK<<(uint(aL)%64) | (y&aM<<(uint(aN)%64) | y&aO<<(uint(aP)%64)) | (int64(uint64(y)>>(uint(aP)%64))&aO | int64(uint64(y)>>(uint(aN)%64))&aM | (int64(uint64(y)>>(uint(aL)%64))&aK | int64(uint64(y)>>(uint(aJ)%64))))
	z = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	cK = z<<(uint(aJ)%64) | z&aK<<(uint(aL)%64) | (z&aM<<(uint(aN)%64) | z&aO<<(uint(aP)%64)) | (int64(uint64(z)>>(uint(aP)%64))&aO | int64(uint64(z)>>(uint(aN)%64))&aM | (int64(uint64(z)>>(uint(aL)%64))&aK | int64(uint64(z)>>(uint(aJ)%64))))
	if cJ != cK {
		cL = cK
		cM = cJ
		goto z
	}
	g = 0
	d = f
	goto c
Y:
	bZ = 0
	gz = m.G0
	c = gz - 272
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if C == bZ {
		goto ai
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if R == 0 {
		goto aj
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dV = 31
	dW = gA & dV
	if dW != dV {
		goto ak
	}
	if uint32(R) < 2 {
		goto al
	}
	aY = 31
	aZ = 1
am:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(aZ+C))))
	if 0 <= dX {
		goto an
	}
	dY = aZ + 1
	if R != dY {
		aY = dX&255 + aY<<7 - 128
		aZ = dY
		goto am
	}
	l = -1
e:
	m.G0 = c + 272
	if l != -1 {
		e = l
		goto b
	}
	cu = 0
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hg&1 == cu {
		e = cu
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, _consts[10]))
	hi = Fn27911(m, 9307369, 26, 1, hh)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	e = cu
	goto b
X:
	fi = *(*int64)(unsafe.Add(a, uint32(o)))
	e = base.B2i32(fi != 0)
	goto b
R:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fK&12 != 0 {
		goto ao
	}
	dq = 1024
ap:
	h = Fn1715(m, r, fJ, dq)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dr = Fn642(m, h)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if dr == 0 {
		goto aq
	}
	du = 1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = du
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = Fn9485(m, af&-8+24)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	dv = p + 16
	if af != 0 {
		goto ar
	}
as:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(af+dv))) = uint8(bU)
	Fn646(m, dr, p, b+368, b+352, bU, 256, bU)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dw&64 != 0 {
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(p)))
	dx = fS - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto n
	}
	if dw&128 != 0 {
		goto at
	}
	Fn9438(m, p)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
n:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dy < 0 {
		goto au
	}
	cG = 1
	if dy == 0 {
		J = cG
		goto o
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if fX != 7 {
		J = cG
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ah = 0
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if fY&4 != 0 {
		goto av
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+(f2|ah)<<2)))
	if dD == -1 {
		bV = ah
		goto p
	}
	dE = dD
aw:
	aV = dE + dC
	f3 = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if f3 != ah {
		goto A
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if f4 != 0 {
		goto A
	}
	P = aV
B:
	if P == 0 {
		goto j
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if f5 != 7 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	aj = 0
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if f6&4 != 0 {
		goto ax
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+(ga|aj)<<2)))
	if dI == -1 {
		bW = aj
		goto q
	}
	dJ = dI
ay:
	aW = dJ + dH
	gb = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if gb != aj {
		goto C
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if gc != 0 {
		goto C
	}
	ak = aW
D:
	if ak == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	bX = 1
	dL = 0
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if gd&4 != 0 {
		goto az
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+(gh|bX)<<2)))
	if dO == -1 {
		bY = dL
		goto r
	}
	dP = dO
aA:
	aX = dP + dN
	gi = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if gi != bX {
		goto E
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if gj != 0 {
		goto E
	}
	Q = aX
F:
	if Q == 0 {
		goto j
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if gk == 6 {
		goto G
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if gl == 4 {
		goto G
	}
j:
	Fn11796(m, b+352)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dR&64 != 0 {
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(h)))
	dS = gn - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto k
	}
	if dR&128 == 0 {
		goto aB
	}
aC:
	Fn27978(m, h)
	a = m.M
k:
	e = -1
	goto b
T:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if s == 0 {
		goto aD
	}
	cS = 128
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if uint32(cS) <= uint32(ab) {
		goto aE
	}
	i = ab
aF:
	if ab == 0 {
		goto H
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fp != 0 {
		goto H
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cT == 0 {
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cV = cT + i
	if uint32(bC) < uint32(cV) {
		goto aH
	}
	cW = cV
aI:
	cX = bC
	K = cW
aJ:
	if ab == 1 {
		goto aK
	}
	aB = 1
	if uint32(K) < uint32(i) {
		g = aB
		d = f
		goto c
	}
	bD = K + s
	if base.B2i32(1023 < uint32(K))&base.B2i32(9 <= uint32(ab)) == 0 {
		goto aL
	}
	bK = 0
	ft = m.G0
	t = ft - 1024
	m.G0 = t
	c7 = i - 1
	if uint32(bD-s) <= uint32(c7) {
		goto aM
	}
	A = i + 1
	bL = -1024
aN:
	B = t + bL
	*(*int32)(unsafe.Add(a, uint32(B+1052))) = A
	*(*int32)(unsafe.Add(a, uint32(B+1048))) = A
	*(*int32)(unsafe.Add(a, uint32(B+1044))) = A
	*(*int32)(unsafe.Add(a, uint32(B+1040))) = A
	*(*int32)(unsafe.Add(a, uint32(B+1036))) = A
	*(*int32)(unsafe.Add(a, uint32(B+1032))) = A
	*(*int32)(unsafe.Add(a, uint32(B+1028))) = A
	*(*int32)(unsafe.Add(a, uint32(B+1024))) = A
	c8 = bL + 32
	if c8 != 0 {
		bL = c8
		goto aN
	}
	c9 = 3
	da = i & c9
	if uint32(c9) <= uint32(c7) {
		goto aO
	}
	bO = bK
aP:
	bP = i - bO
	bQ = r + bO
	de = da
aQ:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	*(*int32)(unsafe.Add(a, uint32(t+fy<<2))) = bP
	bR = 1
	df = de - bR
	if df != 0 {
		bP = bP - bR
		bQ = bQ + bR
		de = df
		goto aQ
	}
aR:
	bS = bD - i
	if uint32(bS) < uint32(s) {
		goto aS
	}
	H = s
aT:
	ad = 0
aU:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(r+ad))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(H+ad))))
	if fz != fA {
		goto aV
	}
	dg = ad + 1
	if i != dg {
		ad = dg
		goto aU
	}
	O = H
f:
	m.G0 = t + 1024
	bT = O
aW:
	if bT == 0 {
		goto aX
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dj = bT
	dk = fE
	dl = fD
aY:
	dm = dj - dk
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = dl - dm
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dm + fF
	g = 0
	d = f
	goto c
S:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if cP == 0 {
		g = f
		d = f
		goto c
	}
	cQ = cP
	bz = o
	bA = r
aZ:
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(bz))))
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(bA))))
	cE = fg - fh
	if cE != 0 {
		g = cE
		d = f
		goto c
	}
	bB = 1
	cR = cQ - bB
	if cR != 0 {
		cQ = cR
		bz = bz + bB
		bA = bA + bB
		goto aZ
	}
	g = 0
	d = f
	goto c
Q:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ff = Fn1792(m, r, o, fn, 128, fo)
	a = m.M
	g = ff
	d = f
	goto c
W:
	bt = base.F64_reinterpret_i64(bv)
	bu = *(*float64)(unsafe.Add(a, uint32(o)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch by - 33 {
	case 0:
		goto a0
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto a1
	case 27:
		goto a2
	case 28:
		goto a3
	case 29:
		goto a4
	default:
	}
	if by == 120 {
		e = aR
		goto b
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = by
	Fn1746(m, l0, 9267285, b+336)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	e = -1
	goto b
V:
	br = base.F32_reinterpret_i32(bw)
	bs = *(*float32)(unsafe.Add(a, uint32(o)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch bx - 33 {
	case 0:
		goto a5
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto a6
	case 27:
		goto a7
	case 28:
		goto a8
	case 29:
		goto a9
	default:
	}
	if bx == 120 {
		e = aR
		goto b
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bx
	Fn1746(m, l0, 9267200, b+320)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	e = -1
	goto b
U:
	fe = *(*int64)(unsafe.Add(a, uint32(o)))
	aQ = fe
	goto i
P:
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	aQ = fd
	goto i
O:
	fc = int64(*(*uint16)(unsafe.Add(a, uint32(o))))
	aQ = fc
	goto i
a7:
	e = base.F32_gt(br, bs)
	goto b
a9:
	e = base.F32_lt(br, bs)
	goto b
a8:
	e = base.F32_eq(br, bs)
	goto b
a5:
	e = base.F32_ne(br, bs)
	goto b
a:
	return 0
a2:
	e = base.F64_gt(bt, bu)
	goto b
a4:
	e = base.F64_lt(bt, bu)
	goto b
a3:
	e = base.F64_eq(bt, bu)
	goto b
a0:
	e = base.F64_ne(bt, bu)
	goto b
aD:
	e = 0
	goto b
aE:
	i = cS
	goto aF
H:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ae = 0
	aT = dn
ba:
	if uint32(dn) < uint32(ae+i) {
		goto bb
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cF = Fn1792(m, r, ae+s, i, aT, fH)
	a = m.M
	if cF == 0 {
		goto bc
	}
	do = 1
	dp = ae + do
	if uint32(dp) <= uint32(fG-1) {
		ae = dp
		aT = aT - do
		goto ba
	}
	g = cF
	d = f
	goto c
aG:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cX = cU
	K = cU
	goto aJ
aH:
	cW = bC
	goto aI
aK:
	fq = Fn27941(m, s, base.I32_extend8_s(bw), K)
	a = m.M
	bT = fq
	goto aW
aL:
	if K < i {
		g = aB
		d = f
		goto c
	}
	cY = i - 2
	cZ = bD - i
	c0 = 1
	c1 = i - c0
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(r+c1))))
	bE = s
bd:
	ac = Fn27941(m, bE, base.I32_extend8_s(bw), cZ+c0-bE)
	a = m.M
	if ac == 0 {
		g = aB
		d = f
		goto c
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ac+c1))))
	if fs == fr {
		goto be
	}
bf:
	c6 = ac + 1
	if uint32(c6) <= uint32(cZ) {
		bE = c6
		goto bd
	}
	g = aB
	d = f
	goto c
be:
	bF = 0
	if cY == bF {
		bJ = bF
		goto I
	}
	bG = l1 + 33
	bH = ac + 1
	c2 = cY
bg:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if c3 == c4 {
		goto bh
	}
	bJ = c3 - c4
I:
	if bJ == 0 {
		dj = ac
		dk = s
		dl = cX
		goto aY
	}
	goto bf
bh:
	bI = 1
	c5 = c2 - bI
	if c5 != 0 {
		bG = bG + bI
		bH = bH + bI
		c2 = c5
		goto bg
	}
	bJ = bF
	goto I
aM:
	O = bK
	goto f
aO:
	L = i
	bM = bK
bi:
	aS = r + bM
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	N = 2
	*(*int32)(unsafe.Add(a, uint32(t+fu<<(uint(N)%32)))) = L
	db = 1
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aS+db))))
	*(*int32)(unsafe.Add(a, uint32(t+fv<<(uint(N)%32)))) = L - db
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aS+N))))
	*(*int32)(unsafe.Add(a, uint32(t+fw<<(uint(N)%32)))) = L - N
	dc = 3
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aS+dc))))
	*(*int32)(unsafe.Add(a, uint32(t+fx<<(uint(N)%32)))) = L - dc
	dd = 4
	bN = bM + dd
	if i&-4 != bN {
		L = L - dd
		bM = bN
		goto bi
	}
	if da == 0 {
		goto aR
	}
	bO = bN
	goto aP
aS:
	O = 0
	goto f
bj:
	O = dh
	goto f
aV:
	if i == ad {
		goto bk
	}
	dh = 0
	if H == bS {
		O = dh
		goto f
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(H+i))))
	fC = *(*int32)(unsafe.Add(a, uint32(t+fB<<2)))
	di = H + fC
	if uint32(di) <= uint32(bS) {
		H = di
		goto aT
	}
	goto bj
bk:
	O = H
	goto f
aX:
	g = 1
	d = f
	goto c
bb:
	g = 1
	d = f
	goto c
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aT
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = fI + ae
	g = 0
	d = f
	goto c
ao:
	dq = 1032
	goto ap
aq:
	aU = -1
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ds&64 != 0 {
		e = aU
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	dt = fN - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		e = aU
		goto b
	}
	if ds&128 != 0 {
		goto bl
	}
	Fn9438(m, h)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	e = aU
	goto b
bl:
	Fn27978(m, h)
	a = m.M
	e = aU
	goto b
ar:
	base.MemoryCopy(m, dv, fP, af)
	goto as
at:
	Fn27978(m, p)
	a = m.M
	goto n
o:
	Fn11796(m, b+352)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dT&64 != 0 {
		g = J
		d = f
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(h)))
	dU = gx - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	if dU != 0 {
		g = J
		d = f
		goto c
	}
	if dT&128 != 0 {
		goto bm
	}
	Fn9438(m, h)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	g = J
	d = f
	goto c
G:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gr = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = gq + gr
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	gt = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = gs + gt
	gu = *(*int32)(unsafe.Add(a, uint32(ak)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = gv
	J = 0
	goto o
aB:
	Fn9438(m, h)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	e = -1
	goto b
au:
	Fn11796(m, b+352)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dz&64 != 0 {
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	dA = fV - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto k
	}
	if dz&128 != 0 {
		goto aC
	}
	Fn9438(m, h)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	e = -1
	goto b
p:
	P = bV
	goto B
av:
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if uint32(ah) < uint32(fZ) {
		goto bn
	}
bo:
	P = 0
	goto B
bn:
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	dB = f0 + 0
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+8)))
	if f1 != 0 {
		bV = dB
		goto p
	}
	goto bo
bp:
	bV = ah
	goto p
A:
	dF = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if dF != -1 {
		dE = dF
		goto aw
	}
	goto bp
q:
	ak = bW
	goto D
ax:
	f7 = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if uint32(aj) < uint32(f7) {
		goto bq
	}
br:
	ak = 0
	goto D
bq:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	dG = f8 + 0
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+8)))
	if f9 != 0 {
		bW = dG
		goto q
	}
	goto br
bs:
	bW = aj
	goto q
C:
	dK = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if dK != -1 {
		dJ = dK
		goto ay
	}
	goto bs
r:
	Q = bY
	goto F
az:
	ge = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if uint32(bX) < uint32(ge) {
		goto bt
	}
bu:
	Q = 0
	goto F
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(al)+16))
	dM = gf + 16
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+8)))
	if gg != 0 {
		bY = dM
		goto r
	}
	goto bu
bv:
	bY = dL
	goto r
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if dQ != -1 {
		dP = dQ
		goto aA
	}
	goto bv
bm:
	Fn27978(m, h)
	a = m.M
	g = J
	d = f
	goto c
ai:
	l = -1
	goto e
aj:
	l = -1
	goto e
J:
	if uint32(R) <= uint32(S) {
		goto bw
	}
	a0 = S + 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(S+C))))
	an = d0 & 127
	if uint32(R) <= uint32(a0+an) {
		l = -1
		goto e
	}
	b0 = base.I32_extend8_s(d0)
	if 0 <= b0 {
		goto bx
	}
	if an != 0 {
		goto by
	}
	ao = bZ
	a1 = a0
bz:
	a2 = -1
	if ao == a2 {
		l = a2
		goto e
	}
	if uint32(a1^-1) < uint32(ao) {
		l = a2
		goto e
	}
	if uint32(R) < uint32(ao+a1) {
		l = a2
		goto e
	}
	I = ao
	eg = a1
bA:
	if uint32(am) <= 36 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = am
	ex = 128
	gF = Fn9111(m, c+144, ex, 8422328, c+ex)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
bC:
	bc = l1 + 32
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if gH&1 != 0 {
		goto bD
	}
bE:
	ey = c + 144
	cc = Fn27955(m, ey)
	a = m.M
	if cc == 0 {
		goto bF
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if ez == 0 {
		goto bG
	}
	cd = c + 145
	W = bc
	ce = cc - 1
	au = ez
bH:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if au != eA {
		bd = W
		be = au
		goto s
	}
	if eA == 0 {
		bd = W
		be = au
		goto s
	}
	if ce == 0 {
		bd = W
		be = au
		goto s
	}
	cf = 1
	eB = W + cf
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if eC != 0 {
		cd = cd + cf
		W = eB
		ce = ce - cf
		au = eC
		goto bH
	}
	bd = eB
	be = 0
s:
	eD = bd
	eE = be
bI:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eF = eE - gL
bJ:
	if eF != 0 {
		goto bK
	}
	eG = *(*int32)(unsafe.Add(a, _consts[10]))
	av = cc + bc
bL:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bf == 0 {
		goto K
	}
	if bf == 61 {
		goto bM
	}
	if 9 < uint32((bf-48)&255) {
		goto bN
	}
	eN = 0
	eO = av
	eP = bf
bO:
	eQ = 10
	eR = 255
	eS = 48
	cj = eN*eQ + eP&eR - eS
	ck = eO + 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if uint32((eT-eS)&eR) < uint32(eQ) {
		eN = cj
		eO = ck
		eP = eT
		goto bO
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if g9&1 != 0 {
		goto bP
	}
bQ:
	if I == cj {
		av = ck
		goto bL
	}
	l = 0
	goto e
ak:
	am = dW
	S = 1
	goto J
al:
	l = -1
	goto e
an:
	dZ = -1
	if aY == dZ {
		l = dZ
		goto e
	}
	am = aY
	S = aZ
	goto J
bw:
	l = -1
	goto e
bx:
	I = an
	eg = a0
	goto bA
by:
	d1 = b0 & 3
	if 4 <= uint32(an) {
		goto bR
	}
	d8 = bZ
	d9 = a0
bS:
	ea = d8
	b2 = d9 + C
	eb = 0
bT:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	ec = gB | ea<<8
	ed = 1
	ee = eb + ed
	if ee&255 != d1 {
		ea = ec
		b2 = b2 + ed
		eb = ee
		goto bT
	}
	ef = ec
bU:
	ao = ef
	a1 = S + (an-1)&255 + 2
	goto bz
bR:
	d2 = b0 & 124
	d3 = S + (d2-4)&252 + 5
	d4 = 0
bV:
	d5 = d4 + 4
	if d5&255 != d2 {
		d4 = d5
		goto bV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d3+C-4)))
	d6 = 8
	d7 = int32(uint32((b1^base.I32_rotr(b1, int32(16)))&-16711936)>>(uint(d6)%32)) ^ base.I32_rotr(b1, d6)
	if d1 == 0 {
		ef = d7
		goto bU
	}
	d8 = d7
	d9 = d3
	goto bS
bB:
	ap = c + 144
	q = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[16])))
	b3 = 127
	if (ap^q)&3 != 0 {
		goto bW
	}
	if q&3 == 0 {
		goto bX
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(eh)
	if eh == 0 {
		goto bY
	}
	b4 = c + 145
	ei = 126
	a3 = q + 1
	if a3&3 == 0 {
		D = b4
		u = a3
		E = ei
		aq = 1
		goto l
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(ej)
	if ej == 0 {
		T = b4
		U = a3
		V = ei
		goto g
	}
	b5 = c + 146
	ek = 125
	a4 = q + 2
	if a4&3 == 0 {
		D = b5
		u = a4
		E = ek
		aq = 1
		goto l
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(el)
	if el == 0 {
		T = b5
		U = a4
		V = ek
		goto g
	}
	em = 3
	b6 = c + 147
	en = 124
	a5 = q + em
	if a5&em == 0 {
		D = b6
		u = a5
		E = en
		aq = 1
		goto l
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(eo)
	if eo == 0 {
		T = b6
		U = a5
		V = en
		goto g
	}
	D = c + 148
	u = q + 4
	E = 123
	aq = 1
l:
	if aq == 0 {
		ba = D
		bb = u
		goto t
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if gC == 0 {
		ar = D
		as = u
		at = E
		goto u
	}
	if uint32(E) < 4 {
		ar = D
		as = u
		at = E
		goto u
	}
	a6 = D
	a7 = u
	b7 = E
bZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ep = -2139062144
	if (16843008-b8|b8)&ep != ep {
		T = a6
		U = a7
		V = b7
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b8
	b9 = 4
	eq = a6 + b9
	er = a7 + b9
	ca = b7 - b9
	if 3 < uint32(ca) {
		a6 = eq
		a7 = er
		b7 = ca
		goto bZ
	}
	ar = eq
	as = er
	at = ca
u:
	if at == 0 {
		ba = ar
		bb = as
		goto t
	}
	T = ar
	U = as
	V = at
g:
	a8 = T
	a9 = U
	es = V
b0:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(et)
	if et == 0 {
		ba = a8
		bb = a9
		goto t
	}
	cb = 1
	eu = a8 + cb
	ev = a9 + cb
	ew = es - cb
	if ew != 0 {
		a8 = eu
		a9 = ev
		es = ew
		goto b0
	}
	ba = eu
	bb = ev
t:
	gD = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(gD)
	gE = Fn27955(m, bb)
	a = m.M
	goto bC
bW:
	ar = ap
	as = q
	at = b3
	goto u
bX:
	D = ap
	u = q
	E = b3
	aq = 1
	goto l
bY:
	T = ap
	U = q
	V = b3
	goto g
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8627093
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 144
	gI = *(*int32)(unsafe.Add(a, _consts[10]))
	gJ = Fn27900(m, gI, 9308305, c+112)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto bE
bF:
	eF = 0
	goto bJ
bG:
	eD = bc
	eE = 0
	goto bI
bK:
	l = 0
	goto e
K:
	l = 1
	goto e
L:
	aw = l0 + 80
	X = c + 144
	cl = 127
	if (aw^X)&3 != 0 {
		goto b1
	}
	if X&3 == 0 {
		goto b2
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(eV)
	if eV == 0 {
		goto b3
	}
	cm = l0 + 81
	eW = 126
	bh = c + 145
	if bh&3 == 0 {
		F = cm
		v = bh
		G = eW
		ax = 1
		goto m
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(eX)
	if eX == 0 {
		Y = cm
		Z = bh
		aa = eW
		goto h
	}
	cn = l0 + 82
	eY = 125
	bi = c + 146
	if bi&3 == 0 {
		F = cn
		v = bi
		G = eY
		ax = 1
		goto m
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(eZ)
	if eZ == 0 {
		Y = cn
		Z = bi
		aa = eY
		goto h
	}
	co = l0 + 83
	e0 = 124
	bj = c + 147
	if bj&3 == 0 {
		F = co
		v = bj
		G = e0
		ax = 1
		goto m
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(e1)
	if e1 == 0 {
		Y = co
		Z = bj
		aa = e0
		goto h
	}
	F = l0 + 84
	v = c + 148
	G = 123
	ax = 1
m:
	if ax == 0 {
		bo = F
		bp = v
		goto v
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if hd == 0 {
		ay = F
		az = v
		aA = G
		goto w
	}
	if uint32(G) < 4 {
		ay = F
		az = v
		aA = G
		goto w
	}
	bk = F
	bl = v
	cp = G
b4:
	cq = *(*int32)(unsafe.Add(a, uint32(bl)))
	e2 = -2139062144
	if (16843008-cq|cq)&e2 != e2 {
		Y = bk
		Z = bl
		aa = cp
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cq
	cr = 4
	e3 = bk + cr
	e4 = bl + cr
	cs = cp - cr
	if 3 < uint32(cs) {
		bk = e3
		bl = e4
		cp = cs
		goto b4
	}
	ay = e3
	az = e4
	aA = cs
w:
	if aA == 0 {
		bo = ay
		bp = az
		goto v
	}
	Y = ay
	Z = az
	aa = aA
h:
	bm = Y
	bn = Z
	e5 = aa
b5:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(e6)
	if e6 == 0 {
		bo = bm
		bp = bn
		goto v
	}
	ct = 1
	e7 = bm + ct
	e8 = bn + ct
	e9 = e5 - ct
	if e9 != 0 {
		bm = e7
		bn = e8
		e5 = e9
		goto b5
	}
	bo = e7
	bp = e8
v:
	he = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(he)
	hf = Fn27955(m, bp)
	a = m.M
	goto K
M:
	if eU == 0 {
		goto L
	}
	l = 0
	goto e
b6:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(av)+2)))
	eU = 0 - hc
	goto M
bM:
	n = eg + C
	switch am - 12 {
	case 0, 7, 10:
		goto b7
	default:
	case 11:
		goto b8
	}
b9:
	if I == 0 {
		goto x
	}
	eH = I
	cg = 128
	ch = n
	bg = 0
ca:
	if uint32(bg) <= 125 {
		goto cb
	}
cc:
	eI = 2
	eJ = 1
	eK = eH - eJ
	if eK != 0 {
		eH = eK
		cg = cg - eI
		ch = ch + eJ
		bg = bg + eI
		goto ca
	}
x:
	eL = 1
	ci = av + eL
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if g5&eL != 0 {
		goto cd
	}
ce:
	g8 = Fn27948(m, c+144, ci)
	a = m.M
	if g8 == 0 {
		goto L
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if eM == 120 {
		goto b6
	}
	eU = 120 - eM
	goto M
b8:
	if uint32(I) < 12 {
		goto b9
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+11)))
	*(*int32)(unsafe.Add(a, uint32(c+108))) = gZ
	*(*int32)(unsafe.Add(a, uint32(c+104))) = gY
	*(*int32)(unsafe.Add(a, uint32(c+100))) = gX
	*(*int32)(unsafe.Add(a, uint32(c+96))) = gW
	*(*int32)(unsafe.Add(a, uint32(c+92))) = gV
	*(*int32)(unsafe.Add(a, uint32(c+88))) = gU
	*(*int32)(unsafe.Add(a, uint32(c+84))) = gT
	*(*int32)(unsafe.Add(a, uint32(c+80))) = gS
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gQ
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gP
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gO
	g0 = Fn9111(m, c+144, 128, 9024945, c - -64)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto x
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	gM = Fn9111(m, c+144, 128, 8558088, c+48)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto x
cb:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g2
	g3 = Fn9111(m, c+144+bg, cg, 8421890, c+32)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8627093
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 144
	g6 = Fn27900(m, eG, 9309892, c+16)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto ce
bN:
	l = 0
	goto e
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(c))) = 8627093
	ha = Fn27900(m, eG, 9302692, c)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	goto bQ
b1:
	ay = aw
	az = X
	aA = cl
	goto w
b2:
	F = aw
	v = X
	G = cl
	ax = 1
	goto m
b3:
	Y = aw
	Z = X
	aa = cl
	goto h
ag:
	cN = -1
	goto ah
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	Fn1746(m, l0, 9267248, b+16)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	e = -1
	goto b
af:
	cD = base.B2i32(k&d != d)
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hS&1 == 0 {
		j = cD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+312))) = cD
	*(*int64)(unsafe.Add(a, uint32(b+304))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	hT = *(*int32)(unsafe.Add(a, _consts[10]))
	hU = Fn27900(m, hT, 8960293, b+288)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	j = cD
	goto d
ab:
	cC = base.B2i32(k&d == d)
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hO&1 == 0 {
		j = cC
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+280))) = cC
	*(*int64)(unsafe.Add(a, uint32(b+272))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	hP = *(*int32)(unsafe.Add(a, _consts[10]))
	hQ = Fn27900(m, hP, 8960264, b+256)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	j = cC
	goto d
ac:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fb = hG & 1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if hH&8 != 0 {
		goto cf
	}
	cB = base.B2i32(k < d)
	if fb == 0 {
		j = cB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	hL = *(*int32)(unsafe.Add(a, _consts[10]))
	hM = Fn27900(m, hL, 8960247, b+192)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	j = cB
	goto d
ae:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fa = hy & 1
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if hz&8 != 0 {
		goto cg
	}
	cz = base.B2i32(d < k)
	if fa == 0 {
		j = cz
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	hD = *(*int32)(unsafe.Add(a, _consts[10]))
	hE = Fn27900(m, hD, 8960230, b+128)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	j = cz
	goto d
ad:
	cx = base.B2i32(k == d)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hu&1 == 0 {
		j = cx
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	hv = *(*int32)(unsafe.Add(a, _consts[10]))
	hw = Fn27900(m, hv, 8960136, b+96)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	j = cx
	goto d
aa:
	cw = base.B2i32(k != d)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if hq&1 == 0 {
		j = cw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	hr = *(*int32)(unsafe.Add(a, _consts[10]))
	hs = Fn27900(m, hr, 8960154, b - -64)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	j = cw
	goto d
cg:
	cy = base.B2i32(uint64(d) < uint64(k))
	if fa == 0 {
		j = cy
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+176))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	hA = *(*int32)(unsafe.Add(a, _consts[10]))
	hB = Fn27900(m, hA, 8960119, b+160)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	j = cy
	goto d
cf:
	cA = base.B2i32(uint64(k) < uint64(d))
	if fb == 0 {
		j = cA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+240))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k
	hI = *(*int32)(unsafe.Add(a, _consts[10]))
	hJ = Fn27900(m, hI, 8960172, b+224)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	j = cA
	goto d
}
func Fn3663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ah, ed, b, bx, by, ee, bz, l, ef, bA, eg, bB, eh, bC, ei, bD int32
	var ej, bE, ek, bF, el, em, bG, c, bH, ai, en, bI, eo, bJ, aj, bK int32
	var T, ak, bL, al, am, ep, an, eq, ao, U, ap, V, bM, bN, er, es int32
	var et, bO, i, bP, W, aq, eu, bQ, bR, B, bS, C, H, t, j, r int32
	var I, ev, J, bT, x, ar, X, as, bU, bV, bW, bX, bY, bZ, at, ew int32
	var ex, b0, b1, ey, e, ez, b2, eA, b3, eB, b4, eC, b5, eD, b6, eE int32
	var b7, eF, b8, eG, n, eH, au, eI, av, b9, ca, cb, cc, cd, ce, aw int32
	var eJ, eK, cf, cg, eL, ax, eM, ch, ay, K, L, az, aA, eN, ci, aB int32
	var cj, aC, Y, eO, aD, D, E, N, O, ck, aE, cl, aF, o, Z, eP int32
	var aG, P, aH, aa, aI, cm, cn, co, aJ, cp, cq, cr, cs, ct, aK, eQ int32
	var eR, cu, cv, eS, f, eT, eU, eV, eW, eX, eY, eZ, e0, aL, cw, cx int32
	var cy, cz, cA, aM, e1, e2, cB, cC, e3, k, e4, e5, aN, aO, e6, cD int32
	var cE, aP, e7, e8, e9, s, aQ, cF, fa, fb, Q, F, u, y, z, aR int32
	var ab, fc, fd, aS, cG, cH, cI, cJ, cK, cL, aT, fe, ff, cM, cN, fg int32
	var g, fh, cO, fi, cP, fj, cQ, fk, cR, fl, cS, fm, cT, fn, cU, fo int32
	var p, fp, cV, fq, fr, ac, cW, cX, cY, cZ, aU, fs, ft, c0, c1, fu int32
	var aV, fv, aW, aX, c2, c3, fw, c4, aY, c5, c6, aZ, c7, a0, a1, c8 int32
	var a2, c9, fx, fy, fz, da, a3, a4, a5, a6, db, dc, fA, fB, a7, dd int32
	var de, df, dg, dh, di, a8, fC, fD, dj, dk, fE, a9, fF, ba, dl, dm int32
	var bb, dn, bc, do, dp, dq, R, dr, ds, fG, fH, v, dt, du, bd, ad int32
	var be, bf, fI, fJ, A, fK, fL, fM, fN, fO, dv, fP, fQ, fR, dw, fS int32
	var G, ae, bg, dx, dy, bh, dz, bi, dA, bj, fT, dB, bk, bl, fU, dC int32
	var bm, bn, bo, dD, dE, dF, bp, fV, dG, bq, br, S, dH, fW, bs, dI int32
	var fX, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bt, fY, fZ, dS, dT, f0 int32
	var af, f1, dU, f2, f3, w, dV, f4, f5, dW, dX, dY, f6, f7, f8, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, bu, f9, ga, d7, d8, gb, d, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, q, gl, d9, gm, bv, ag, gn, bw, ea int32
	var eb, ec, gp, gq, gr, h int32
	ah = 0
	ed = m.G0
	b = ed - 448
	m.G0 = b
	bx = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = by
	if by == ah {
		goto x
	}
	bz = 8
	if uint32(bz) <= uint32(l5) {
		goto y
	}
	l = l5
z:
	if l5 == 0 {
		goto A
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ef == 0 {
		c = ah
		goto b
	}
	bA = 1
	if l5 == bA {
		goto B
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if eg == 0 {
		c = bA
		goto b
	}
	bB = 2
	if l5 == bB {
		goto C
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	if eh == 0 {
		c = bB
		goto b
	}
	bC = 3
	if l5 == bC {
		goto D
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	if ei == 0 {
		c = bC
		goto b
	}
	bD = 4
	if l5 == bD {
		goto E
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if ej == 0 {
		c = bD
		goto b
	}
	bE = 5
	if l5 == bE {
		goto F
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	if ek == 0 {
		c = bE
		goto b
	}
	bF = 6
	if l5 == bF {
		goto G
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	if el == 0 {
		c = bF
		goto b
	}
	if l5 == 7 {
		goto H
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	if em != 0 {
		goto I
	}
	bG = 7
J:
	c = bG
b:
	if 73 < uint32(l6) {
		goto K
	}
	bH = l6
L:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 0
	ai = 1
M:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = m.T0[en].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+444, b+440, b - -64, 90, b+436)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if bI == 0 {
		ec = ai
		goto N
	}
	bJ = b - -64
	aj = bJ
	bK = ai
O:
	T = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bK & base.B2i32(T == 32)
	if ak != 0 {
		goto l
	}
	if uint32(T-127) < 4294967202 {
		goto i
	}
	switch T - 61 {
	case 0, 2:
		goto i
	case 1:
		goto l
	default:
	}
	if T == 95 {
		goto i
	}
l:
	bL = aj + 4
	if uint32(bL) < uint32(bJ+bI<<2) {
		aj = bL
		bK = ak
		goto O
	}
	ec = ak
N:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if gp != 0 {
		ai = ec
		goto M
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if gq&64 != 0 {
		h = l0
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = gr + 1
	h = l0
c:
	m.G0 = b + 448
	return h
x:
	ee = *(*int32)(unsafe.Add(a, _consts[17]))
	h = ee
	goto c
y:
	l = bz
	goto z
A:
	c = l
	goto b
B:
	c = l
	goto b
C:
	c = l
	goto b
D:
	c = l
	goto b
E:
	c = l
	goto b
F:
	c = l
	goto b
G:
	c = l
	goto b
H:
	c = l
	goto b
I:
	bG = l
	goto J
K:
	bH = 0
	goto L
a:
	return 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = al
	am = Fn9485(m, al+17)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = am + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al + an
	eq = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if eq != 0 {
		goto Q
	}
	s = am
	aQ = an
R:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cF
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aQ - s - 16
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cF)
	fa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fa == 4 {
		h = s
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = fb | 512
	h = s
	goto c
i:
	goto P
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ab = aR + 16
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fd = Fn27955(m, fc)
	a = m.M
	if 56 <= uint32(z+(Q+y)-ab+fd) {
		goto S
	}
	if z == ab {
		aW = F
		aX = y
		goto m
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == fr {
		goto T
	}
	aV = z
U:
	fv = 32
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + 1
	aW = F
	aX = y
m:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	c3 = Fn9485(m, c2+17)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	c4 = c3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4 + c2
	aY = i - u
	c5 = aY >> 2
	if 5 <= uint32(c5-86) {
		goto V
	}
	c6 = 1
W:
	aZ = c6
	c7 = aW
	a0 = u
	a1 = i
	c8 = aX
	a2 = c5
n:
	if aZ == 0 {
		goto X
	}
	if l3 != 0 {
		goto Y
	}
	da = 81
Z:
	a3 = c + 3
	a4 = c7
	a5 = a0
	a6 = c8
o:
	db = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fB = Fn27955(m, fA)
	a = m.M
	a7 = fB + 5
	if uint32(db-dc) < uint32(a7) {
		goto aa
	}
	a9 = dc
ab:
	fF = 16189
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(fF)
	ba = a9 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if dm != 0 {
		goto ac
	}
	R = ba
ad:
	dr = 63
	*(*uint8)(unsafe.Add(a, uint32(R)+2)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(R)+1)) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(dr)
	ds = R + 3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds
	fG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = a5
	dt = 12
	du = fH
ae:
	bd = a1 - v
	ad = bd >> 2
	be = dt
	bf = du
af:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(be) < uint32(ad) {
		goto ag
	}
	A = ad
ah:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.T0[fK].(func(*base.Module, int32, int32, int32, int32))(m, v, A, b+8, 0)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dv = 0
	fP = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.T0[fP].(func(*base.Module, int32, int32, int32, int32))(m, dv, dv, b+8, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if l3 != 0 {
		goto ai
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ae = G + 16
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bg) <= uint32(ae) {
		bs = G
		goto p
	}
	dx = 0
	if G != bg-17 {
		goto aj
	}
	dD = dx
	dE = ae
ak:
	dF = 3
	bp = int32(*(*int8)(unsafe.Add(a, uint32(dE))))
	if bp < 0 {
		bq = dF
		goto q
	}
	if bp == 61 {
		bq = dF
		goto q
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[18]))))
	if fV != 0 {
		goto al
	}
	dG = 1
am:
	bq = dG
q:
	br = bq + dD
	S = G
r:
	if uint32(br) <= uint32(fG+(a4-(ds+a6))+89) {
		bs = S
		goto p
	}
	dH = fJ + 16
	fW = base.B2i32(A != 1)
	if A != 1 {
		goto s
	}
	if dH != bf {
		goto s
	}
	bs = S
p:
	dI = v + A<<2
	if a1 == dI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fM
	dW = fO - fN + bs
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dW
	v = dI
	dt = A
	du = dW
	goto ae
Q:
	ao = c + 1
	U = 0
	ap = bH
	V = ah
ao:
	bM = V << 2
	bN = bM + (b - -64)
	er = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	es = m.T0[er].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+444, b+440, bN, 90-V, b+436)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bO = es << 2
	i = bO + bN
	bP = b - -64
	if bO|bM == 0 {
		B = bP
		goto j
	}
	W = 0
ap:
	aq = b - -64 + W
	if 299 < W {
		B = aq
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if eu != 32 {
		B = aq
		goto j
	}
	bQ = W + 4
	bR = bQ + (b - -64)
	if uint32(bR) < uint32(i) {
		W = bQ
		goto ap
	}
	B = bR
j:
	bS = 0 - U
	if uint32(B) < uint32(i) {
		goto aq
	}
	aE = bS
	cl = B
	aF = U
	o = bP
	Z = ap
ar:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if eP != 0 {
		goto as
	}
	if uint32(i) <= uint32(o) {
		goto at
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = aH + 16
	if P != aa {
		goto au
	}
av:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aN = e5
	aO = o
aw:
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(e6)
	cD = aN + 1
	cE = aO + 4
	if uint32(cE) < uint32(i) {
		aN = cD
		aO = cE
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cD
	aP = V
t:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if e7 != 0 {
		U = aF
		ap = Z
		V = aP
		goto ao
	}
at:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = e9
	aQ = e8
	goto R
aq:
	C = bS
	H = B
	t = U
	j = b - -64
	r = ap
ax:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I-127) < 4294967201 {
		Q = C
		F = t
		u = j
		y = r
		goto h
	}
	switch I - 61 {
	case 0, 2:
		Q = C
		F = t
		u = j
		y = r
		goto h
	case 1:
		goto ay
	default:
	}
	if I == 95 {
		Q = C
		F = t
		u = j
		y = r
		goto h
	}
ay:
	ev = base.B2i32(I != 32)
	J = H + 4
	bT = J - j
	if base.B2i32(ev == 0)&base.B2i32(297 <= bT) != 0 {
		Q = C
		F = t
		u = j
		y = r
		goto h
	}
	if I != 32 {
		D = J
		E = t
		N = j
		O = r
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = ar + 16
	if 76 <= uint32(x+(C+r+bT>>2)-X) {
		goto az
	}
	if X == x {
		ay = x
		K = t
		L = r
		goto u
	}
	av = (i-j)>>2 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(b9-x) < uint32(av) {
		goto aA
	}
	ax = x
aB:
	eM = 32
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(eM)
	ch = ax + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	ay = ch
	K = t
	L = r
u:
	if uint32(j) < uint32(H) {
		goto aC
	}
	cj = j
aD:
	aC = cj + 4
	if uint32(i) <= uint32(J) {
		D = J
		E = K
		N = aC
		O = L
		goto k
	}
	Y = J
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eO != 32 {
		D = Y
		E = K
		N = aC
		O = L
		goto k
	}
	aD = Y + 4
	if uint32(aD) < uint32(i) {
		Y = aD
		goto aE
	}
	D = aD
	E = K
	N = aC
	O = L
k:
	ck = 0 - E
	if uint32(D) < uint32(i) {
		C = ck
		H = D
		t = E
		j = N
		r = O
		goto ax
	}
	aE = ck
	cl = D
	aF = E
	o = N
	Z = O
	goto ar
az:
	as = ao + (i-j)>>2
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(bU-x) < uint32(as) {
		goto aF
	}
	e = x
aG:
	if c == 0 {
		n = e
		goto e
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ez)
	b2 = 1
	if c == b2 {
		n = e + b2
		goto e
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(eA)
	b3 = 2
	if c == b3 {
		n = e + b3
		goto e
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(eB)
	b4 = 3
	if c == b4 {
		n = e + b4
		goto e
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(eC)
	b5 = 4
	if c == b5 {
		n = e + b5
		goto e
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(eD)
	b6 = 5
	if c == b6 {
		n = e + b6
		goto e
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(eE)
	b7 = 6
	if c == b7 {
		n = e + b7
		goto e
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(eF)
	b8 = 7
	if c == b8 {
		n = e + b8
		goto e
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(eG)
	n = e + 8
e:
	eH = 32
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eH)
	au = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	eI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = au
	K = au - eI - 16
	L = 0
	goto u
aF:
	bV = 1
	bW = bU - X
	bX = int32(uint32(bW) >> (uint(bV) % 32))
	if uint32(as) < uint32(bX) {
		goto aH
	}
	bY = as
aI:
	bZ = bY + bW
	at = Fn9502(m, ar, bV, bZ, 17)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if at == 0 {
		goto aJ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	b0 = 16
	b1 = at + b0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + bZ
	ey = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = ey - ex + b1 - b0
	goto aG
aH:
	bY = bX
	goto aI
aJ:
	h = 0
	goto c
aA:
	ca = 1
	cb = b9 - X
	cc = int32(uint32(cb) >> (uint(ca) % 32))
	if uint32(av) < uint32(cc) {
		goto aK
	}
	cd = av
aL:
	ce = cd + cb
	aw = Fn9502(m, ar, ca, ce, 17)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if aw == 0 {
		goto aM
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	cf = 16
	cg = aw + cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cg + ce
	eL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ax = eL - eK + cg - cf
	goto aB
aK:
	cd = cc
	goto aL
aM:
	h = 0
	goto c
aC:
	az = ay
	aA = j
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(eN)
	ci = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	aB = aA + 4
	if uint32(aB) < uint32(H) {
		az = ci
		aA = aB
		goto aN
	}
	cj = aB
	goto aD
as:
	if o-(b - -64) < 17 {
		Q = aE
		F = aF
		u = o
		y = Z
		goto h
	}
	if o == i {
		goto aO
	}
	aG = i - o
	if aG != 0 {
		goto aP
	}
aQ:
	aP = aG >> 2
	goto t
aO:
	aP = 0
	goto t
aP:
	base.MemoryCopy(m, b - -64, o, aG)
	goto aQ
au:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cm = aI - P
	cn = 2
	co = (i - o) >> (uint(cn) % 32)
	if 75 <= uint32(aE+Z+(cl-o)>>(uint(cn)%32)+P-aa) {
		goto aR
	}
	aL = co + 1
	if uint32(aL) <= uint32(cm) {
		k = P
		goto d
	}
	cw = 1
	cx = aI - aa
	cy = int32(uint32(cx) >> (uint(cw) % 32))
	if uint32(aL) < uint32(cy) {
		goto aS
	}
	cz = aL
aT:
	cA = cz + cx
	aM = Fn9502(m, aH, cw, cA, 17)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if aM == 0 {
		goto aU
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	cB = 16
	cC = aM + cB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cC + cA
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = e3 - e2 + cC - cB
d:
	e4 = 32
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 1
	goto av
aR:
	aJ = ao + co
	if uint32(cm) < uint32(aJ) {
		goto aV
	}
	f = P
aW:
	if c == 0 {
		k = f
		goto d
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eT)
	if c == 1 {
		goto aX
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(eU)
	if c == 2 {
		goto aY
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(eV)
	if c == 3 {
		goto aZ
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(eW)
	if c == 4 {
		goto a0
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(eX)
	if c == 5 {
		goto a1
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(eY)
	if c == 6 {
		goto a2
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(eZ)
	if c == 7 {
		goto a3
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(e0)
	k = f + 8
	goto d
aV:
	cp = 1
	cq = aI - aa
	cr = int32(uint32(cq) >> (uint(cp) % 32))
	if uint32(aJ) < uint32(cr) {
		goto a4
	}
	cs = aJ
a5:
	ct = cs + cq
	aK = Fn9502(m, aH, cp, ct, 17)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if aK == 0 {
		goto a6
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	cu = 16
	cv = aK + cu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cv + ct
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = eS - eR + cv - cu
	goto aW
a4:
	cs = cr
	goto a5
a6:
	h = 0
	goto c
aX:
	k = f + 1
	goto d
aY:
	k = f + 2
	goto d
aZ:
	k = f + 3
	goto d
a0:
	k = f + 4
	goto d
a1:
	k = f + 5
	goto d
a2:
	k = f + 6
	goto d
a3:
	k = f + 7
	goto d
aS:
	cz = cy
	goto aT
aU:
	h = 0
	goto c
S:
	aS = ao + (i-u)>>2
	cG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(cG-z) < uint32(aS) {
		goto a7
	}
	g = z
a8:
	if c == 0 {
		p = g
		goto f
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fh)
	cO = 1
	if c == cO {
		p = g + cO
		goto f
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fi)
	cP = 2
	if c == cP {
		p = g + cP
		goto f
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(fj)
	cQ = 3
	if c == cQ {
		p = g + cQ
		goto f
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(fk)
	cR = 4
	if c == cR {
		p = g + cR
		goto f
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fl)
	cS = 5
	if c == cS {
		p = g + cS
		goto f
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(fm)
	cT = 6
	if c == cT {
		p = g + cT
		goto f
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(fn)
	cU = 7
	if c == cU {
		p = g + cU
		goto f
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(fo)
	p = g + 8
f:
	fp = 32
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(fp)
	cV = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW = cV - fq - 16
	aX = 0
	goto m
a7:
	cH = 1
	cI = cG - ab
	cJ = int32(uint32(cI) >> (uint(cH) % 32))
	if uint32(aS) < uint32(cJ) {
		goto a9
	}
	cK = aS
ba:
	cL = cK + cI
	aT = Fn9502(m, aR, cH, cL, 17)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if aT == 0 {
		goto bb
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	cM = 16
	cN = aT + cM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cN + cL
	fg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = fg - ff + cN - cM
	goto a8
a9:
	cK = cJ
	goto ba
bb:
	h = 0
	goto c
T:
	ac = 1
	cW = z - ab
	cX = int32(uint32(cW) >> (uint(ac) % 32))
	if uint32(cX) <= uint32(ac) {
		goto bc
	}
	cY = cX
bd:
	cZ = cY + cW
	aU = Fn9502(m, aR, ac, cZ, 17)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if aU == 0 {
		goto be
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	c0 = 16
	c1 = aU + c0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1 + cZ
	fu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aV = fu - ft + c1 - c0
	goto U
bc:
	cY = ac
	goto bd
be:
	h = 0
	goto c
V:
	if aY != 0 {
		goto bf
	}
bg:
	c6 = 0
	goto W
bf:
	base.MemoryCopy(m, b - -64, u, aY)
	goto bg
X:
	c9 = b - -64 + a2<<2
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fy = m.T0[fx].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+444, b+440, c9, 90-a2, b+436)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	aZ = 1
	a0 = b - -64
	a1 = fy<<2 + c9
	goto n
Y:
	da = 66
	goto Z
bh:
	aZ = 0
	c7 = bv
	a0 = v
	c8 = ag
	a2 = ad
	goto n
aa:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	de = 1
	df = db - dd - 16
	dg = int32(uint32(df) >> (uint(de) % 32))
	if uint32(a7) < uint32(dg) {
		goto bi
	}
	dh = a7
bj:
	di = dh + df
	a8 = Fn9502(m, dd, de, di, 17)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if a8 == 0 {
		goto bk
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	dj = 16
	dk = a8 + dj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dk + di
	fE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a9 = fE - fD + dk - dj
	goto ab
bi:
	dh = dg
	goto bj
bk:
	h = 0
	goto c
ac:
	bb = ba
	dn = dm
	bc = dl + 1
bl:
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(dn)
	do = 1
	dp = bb + do
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if dq != 0 {
		bb = dp
		dn = dq
		bc = bc + do
		goto bl
	}
	R = dp
	goto ad
ag:
	A = be
	goto ah
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI
	dX = S + (bf - dH) + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	if fW == 0 {
		goto bm
	}
	bw = 1
	ea = int32(uint32(A) >> (uint(bw) % 32))
	if uint32(ea) <= uint32(bw) {
		goto bn
	}
	eb = ea
bo:
	be = eb
	bf = dX
	goto af
ai:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fS = base.I32_div_u_s(fR-dw-14, int32(3))
	br = fS << 2
	S = dw
	goto r
aj:
	dy = bg - G - 16
	bh = 0
	dz = dx
bp:
	bi = 3
	dA = bh + ae
	bj = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	if bj < 0 {
		bk = bi
		goto v
	}
	if bj == 61 {
		bk = 3
		goto v
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[18]))))
	if fT != 0 {
		goto bq
	}
	dB = 1
br:
	bk = dB
v:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(dA+1))))
	if bl < 0 {
		bm = bi
		goto w
	}
	if bl == 61 {
		bm = bi
		goto w
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[18]))))
	if fU != 0 {
		goto bs
	}
	dC = 1
bt:
	bm = dC
w:
	bn = bm + (bk + dz)
	bo = bh + 2
	if dy&-2 != bo {
		bh = bo
		dz = bn
		goto bp
	}
	if dy&1 == 0 {
		br = bn
		S = G
		goto r
	}
	dD = bn
	dE = bo + ae
	goto ak
bq:
	dB = 3
	goto br
bs:
	dC = 3
	goto bt
al:
	dG = 3
	goto am
an:
	Fn3664(m, b+8, b+36, l3)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(dJ-dK) <= 1 {
		goto bu
	}
	af = dK
bv:
	f1 = 15679
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(f1)
	dU = af + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, f2)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dV
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dU - w - 16
	*(*uint8)(unsafe.Add(a, uint32(af)+2)) = uint8(dV)
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f4 == 4 {
		h = w
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f5 | 512
	h = w
	goto c
bu:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dM = 1
	dN = 2
	dO = dJ - dL - 16
	dP = int32(uint32(dO) >> (uint(dM) % 32))
	if uint32(dP) <= uint32(dN) {
		goto bw
	}
	dQ = dP
bx:
	dR = dQ + dO
	bt = Fn9502(m, dL, dM, dR, 17)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if bt == 0 {
		goto by
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	dS = 16
	dT = bt + dS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT + dR
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = f0 - fZ + dT - dS
	goto bv
bw:
	dQ = dN
	goto bx
by:
	h = 0
	goto c
bm:
	dY = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	m.T0[f6].(func(*base.Module, int32, int32, int32, int32))(m, dY, dY, b+8, 1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	Fn3664(m, b+8, b+36, l3)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(dZ-d0) < uint32(a3) {
		goto bz
	}
	d = d0
bA:
	gc = 15679
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(gc)
	if c == 0 {
		q = d + 2
		goto g
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gd)
	if c == 1 {
		q = d + 3
		goto g
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ge)
	if c == 2 {
		q = d + 4
		goto g
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(gf)
	if c == 3 {
		q = d + 5
		goto g
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(gg)
	if c == 4 {
		q = d + 6
		goto g
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(gh)
	if c == 5 {
		q = d + 7
		goto g
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(gi)
	if c == 6 {
		q = d + 8
		goto g
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gj)
	if c == 7 {
		q = d + 9
		goto g
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(gk)
	q = d + 10
g:
	gl = 32
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gl)
	d9 = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	gm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bv = d9 - gm - 16
	ag = 0
	gn = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if gn == ag {
		a4 = bv
		a5 = v
		a6 = ag
		goto o
	}
	if 4294967290 < uint32(ad-91) {
		a4 = bv
		a5 = v
		a6 = ag
		goto o
	}
	if bd != 0 {
		goto bB
	}
bC:
	goto bh
bz:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = 1
	d3 = dZ - d1 - 16
	d4 = int32(uint32(d3) >> (uint(d2) % 32))
	if uint32(a3) < uint32(d4) {
		goto bD
	}
	d5 = a3
bE:
	d6 = d5 + d3
	bu = Fn9502(m, d1, d2, d6, 17)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if bu == 0 {
		goto bF
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	d7 = 16
	d8 = bu + d7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8 + d6
	gb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = gb - ga + d8 - d7
	goto bA
bD:
	d5 = d4
	goto bE
bF:
	h = 0
	goto c
bB:
	base.MemoryCopy(m, b - -64, v, bd)
	goto bC
bn:
	eb = bw
	goto bo
}
func Fn6326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bG, b, as, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var at, au, bU, bV, bW, bX, r, bY, bZ, b0, b1, b2, b3, b4, b5, av int32
	var aw, b6, b7, b8, b9, i, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ax, ay, ck, cl, cm, cn, s, co, cp, cq, cr, cs, ct, cu, cv, az int32
	var aA, cw, cx, cy, cz, j, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var aB, aC, cK, cL, cM, cN, k, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, aD, aE, cY, cZ, c0, c1, t, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, l, d, db, dc, dd, de, df, v, n, dg, aF, dh, I, J, aG int32
	var aH, aI, w, aJ, x, aK, di, dj, dk, aL, aM, dl, dm, dn, do, dp int32
	var dq, dr, aN, ds, dt, K, L, du, aO, N, aP, y, z, dv, aQ, dw int32
	var dx, aR, O, aS, P, Q, dy, dz, dA, aT, aU, dB, dC, dD, dE, dF int32
	var dG, dH, aV, dI, dJ, dK, aW, dL, dM, dN, dO, dP, e, dQ, dR, dS int32
	var f, dT, dU, dV, dW, A, o, dX, aX, dY, R, S, aY, aZ, a0, B int32
	var a1, C, a2, dZ, d0, d1, a3, a4, d2, d3, d4, d5, d6, d7, d8, a5 int32
	var d9, ea, T, U, eb, a6, V, a7, D, E, ec, a8, ed, ee, a9, W int32
	var ba, X, Y, ef, eg, eh, bb, bc, ei, ej, ek, el, em, en, eo, bd int32
	var ep, be, eq, er, Z, aa, es, bf, ab, bg, F, G, et, bh, eu, ev int32
	var bi, ac, bj, ad, ae, ew, ex, ey, bk, bl, ez, eA, eB, eC, p, eD int32
	var eE, eF, eG, eH, bm, eI, eJ, eK, bn, eL, bo, eM, eN, bp, eO, bq int32
	var H, eP, u, br, bs, eQ, bt, eR, eS, af, eT, eU, eV, eW, eX, q int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, g, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, bu, ff, bv, fg, fh, fi, fj, fk, ag, fl, fm, fn, fo, fp int32
	var fq, fr, fs, h, ft, fu, fv, fw, fx, fy, fz, fA, fB, bw, fC, fD int32
	var fE, bx, fF, ah, fG, fH, fI, by, fJ, ai, fK, fL, fM, bz, fN, aj int32
	var fO, fP, fQ, bA, fR, ak, fS, fT, fU, bB, fV, al, fW, fX, fY, bC int32
	var fZ, am, f0, f1, f2, f3, bD, f4, an, f5, f6, f7, f8, bE, f9, ao int32
	var ga, gb, gc, gd, bF, ge, ap, gf, gg, aq int32
	var gh, gi, gj, gk, gl, gm, ar, gn, gp, gq, gr, gs, c, gt, gu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bT, bW, b5, b8, cj, cm, cv, cy, cJ, cM, cX, c0, dk, dn, ds, dA
	_, _, _, _, _, _, _, _, _, _, _, _ = dD, d1, d4, d9, eh, ek, eq, ey, eB, eZ, fa, fx
	bG = m.G0
	b = bG - 736
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(as) <= 2 {
		goto y
	}
	bv = 0
	Fn8924(m, bv, 8192, 8911892, bv)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, _consts[19]))
	if fh != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+80))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 236
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 328
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 380
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 400
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 452
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 472
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 524
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 544
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 596
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 616
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 668
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 688
	fj = Fn9560(m, fi, 9287850, b+16)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == -1 {
		goto b
	}
	ag = 2
	fl = *(*int32)(unsafe.Add(a, _consts[20]))
	if fl == ag {
		goto z
	}
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if fn == 1 {
		goto A
	}
	Fn7319(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, _consts[22]))
	if fq != 22852072 {
		goto B
	}
C:
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if fD != 0 {
		goto D
	}
E:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+704))
	*(*int32)(unsafe.Add(a, _consts[23])) = bx
	fF = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, _consts[24])) = fF
	ah = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int32)(unsafe.Add(a, _consts[25])) = ah
	if bx&65280 != 0 {
		goto F
	}
G:
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if fH != 0 {
		goto H
	}
I:
	by = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, _consts[26])) = by
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, _consts[27])) = fJ
	ai = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, _consts[28])) = ai
	if by&65280 != 0 {
		goto J
	}
K:
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if fL != 0 {
		goto L
	}
M:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, _consts[29])) = bz
	fN = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, _consts[30])) = fN
	aj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	*(*int32)(unsafe.Add(a, _consts[31])) = aj
	if bz&65280 != 0 {
		goto N
	}
O:
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if fP != 0 {
		goto P
	}
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, _consts[32])) = bA
	fR = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, _consts[33])) = fR
	ak = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, _consts[34])) = ak
	if bA&65280 != 0 {
		goto R
	}
S:
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if fT != 0 {
		goto T
	}
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, _consts[35])) = bB
	fV = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, _consts[36])) = fV
	al = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, _consts[37])) = al
	if bB&65280 != 0 {
		goto V
	}
W:
	fX = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if fX != 0 {
		goto X
	}
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, _consts[38])) = bC
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, _consts[39])) = fZ
	am = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, _consts[40])) = am
	if bC&65280 != 0 {
		goto Z
	}
aa:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if f1 == 0 {
		goto i
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if f2 != 0 {
		goto ab
	}
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, _consts[41])) = bD
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, _consts[42])) = f4
	an = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, _consts[43])) = an
	if bD&65280 == 0 {
		goto i
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f5 + 1
i:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if f6 == 0 {
		goto j
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if f7 != 0 {
		goto ad
	}
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, _consts[44])) = bE
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, _consts[45])) = f9
	ao = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, _consts[46])) = ao
	if bE&65280 == 0 {
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ga + 1
j:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gb == 0 {
		goto k
	}
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if gc != 0 {
		goto af
	}
l:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, _consts[47])) = bF
	ge = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, _consts[48])) = ge
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, _consts[49])) = ap
	if bF&65280 == 0 {
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf + 1
k:
	gg = 0
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(gg)
	aq = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
b:
	m.G0 = b + 736
	return
y:
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = 0
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 616
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 544
	bJ = Fn9560(m, as, 8989365, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == -1 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, _consts[20]))
	if bL == 2 {
		goto ag
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bN != 1 {
		goto ah
	}
	Fn6315(m, 8462232)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
a:
	return
ah:
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if bP != 0 {
		goto aj
	}
ak:
	bR = Fn11253(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 775
	bT = 25549688
	*(*int32)(unsafe.Add(a, _consts[25])) = bR
	at = *(*int32)(unsafe.Add(a, uint32(b)+616))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
	bV = *(*int32)(unsafe.Add(a, _consts[25]))
	bW = Fn11300(m, bV, at)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	r = Fn9459(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1852141679
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	Fn9591(m, 25549688, r)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if b1 != 0 {
		goto al
	}
am:
	b3 = Fn11253(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 775
	b5 = 25549704
	*(*int32)(unsafe.Add(a, _consts[28])) = b3
	av = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6 + 1
	b7 = *(*int32)(unsafe.Add(a, _consts[28]))
	b8 = Fn11300(m, b7, av)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	i = Fn9459(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cc
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(cd)
	Fn9591(m, 25549704, i)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if cf != 0 {
		goto an
	}
ao:
	ch = Fn11253(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 775
	cj = 25549720
	*(*int32)(unsafe.Add(a, _consts[31])) = ch
	ax = *(*int32)(unsafe.Add(a, uint32(b)+616))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	ck = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ck + 1
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
	cm = Fn11300(m, cl, ax)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	s = Fn9459(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1684104562
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	Fn9591(m, 25549720, s)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if cr != 0 {
		goto ap
	}
aq:
	ct = Fn11253(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 775
	cv = 25549736
	*(*int32)(unsafe.Add(a, _consts[34])) = ct
	az = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
	cx = *(*int32)(unsafe.Add(a, _consts[34]))
	cy = Fn11300(m, cx, az)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	j = Fn9459(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cC
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(cD)
	Fn9591(m, 25549736, j)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if cF != 0 {
		goto ar
	}
as:
	cH = Fn11253(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 775
	cJ = 25549752
	*(*int32)(unsafe.Add(a, _consts[37])) = cH
	aB = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cK + 1
	cL = *(*int32)(unsafe.Add(a, _consts[37]))
	cM = Fn11300(m, cL, aB)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	k = Fn9459(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+23)) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cQ
	cR = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(k)+19)) = cR
	Fn9591(m, 25549752, k)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if cT != 0 {
		goto at
	}
au:
	cV = Fn11253(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 775
	cX = 25549768
	*(*int32)(unsafe.Add(a, _consts[40])) = cV
	aD = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	cY = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cY + 1
	cZ = *(*int32)(unsafe.Add(a, _consts[40]))
	c0 = Fn11300(m, cZ, aD)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	t = Fn9459(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(c3)
	c4 = 25447
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(c4)
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	Fn9591(m, 25549768, t)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if c9 != 0 {
		goto av
	}
aw:
	l = c8 + 44
	d = Fn9460(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(dc)
	dd = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dd)
	gh = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gh
	de = *(*int32)(unsafe.Add(a, uint32(b)+616))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	v = *(*int32)(unsafe.Add(a, uint32(df)+16))
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if v != n {
		goto ax
	}
ay:
	di = Fn11253(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 775
	dk = 25549784
	*(*int32)(unsafe.Add(a, _consts[43])) = di
	aL = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = dl + 1
	dm = *(*int32)(unsafe.Add(a, _consts[43]))
	dn = Fn11300(m, dm, aL)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dp&64 == 0 {
		goto az
	}
aA:
	Fn9591(m, 25549784, d)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
n:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dJ&64 != 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = dK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
o:
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if dM != 0 {
		goto aB
	}
aC:
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if dO != 0 {
		goto aD
	}
aE:
	e = Fn9460(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dR)
	gi = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gi
	dS = int32(*(*uint16)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(dS)
	f = Fn9460(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(dU)
	gj = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(f)+23)) = gj
	gk = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gk
	dV = *(*int32)(unsafe.Add(a, uint32(b)+616))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	A = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	o = *(*int32)(unsafe.Add(a, _consts[65]))
	if A != o {
		goto aF
	}
aG:
	dZ = Fn11253(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 775
	d1 = 25549800
	*(*int32)(unsafe.Add(a, _consts[46])) = dZ
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = d2 + 1
	d3 = *(*int32)(unsafe.Add(a, _consts[46]))
	d4 = Fn11300(m, d3, a3)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d6&64 == 0 {
		goto aH
	}
aI:
	Fn9591(m, 25549800, e)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
aJ:
	ew = Fn11253(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 775
	ey = 25549816
	*(*int32)(unsafe.Add(a, _consts[49])) = ew
	bk = *(*int32)(unsafe.Add(a, uint32(b)+616))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ez = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ez + 1
	eA = *(*int32)(unsafe.Add(a, _consts[49]))
	eB = Fn11300(m, eA, bk)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	p = Fn9460(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+31)) = uint8(eE)
	gl = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(p)+23)) = gm
	Fn9591(m, 25549816, p)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
aK:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if eG&64 != 0 {
		goto p
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = eH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto p
	}
	Fn9438(m, e)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
p:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if eJ&64 != 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = eK - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto q
	}
	Fn9438(m, f)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
q:
	bo = 1
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(bo)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	if eM == bo {
		goto aL
	}
	Fn7319(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
aM:
	e2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e2 == 2 {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e3 == 22852072 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[68]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+140))
	g = Fn9461(m)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(e7)
	e8 = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(e8)
	gr = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gs
	e9 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = e9
	fa = Fn11407(m, g, e5)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(fc)
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if fd&64 != 0 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	bu = fe - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto c
	}
	Fn9438(m, g)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
ag:
	Fn6317(m, 2, 8776151)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ai
aj:
	Fn11796(m, 25549688)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ak
al:
	Fn11796(m, 25549704)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto am
an:
	Fn11796(m, 25549720)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ao
ap:
	Fn11796(m, 25549736)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aq
ar:
	Fn11796(m, 25549752)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto as
at:
	Fn11796(m, 25549768)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto au
av:
	Fn11796(m, 25549784)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	goto aw
aN:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aN == 0 {
		goto aO
	}
	K = aN
aP:
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	du = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(L+(du|K)<<2)))
	if aO == -1 {
		goto aQ
	}
	N = aO + L
	aP = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aP == d {
		P = N
		goto r
	}
	y = N
	z = aP
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if dv != K {
		goto d
	}
	if z == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aQ != dw {
		goto d
	}
	dx = Fn27942(m, z+16, d+16, aQ)
	a = m.M
	if dx == 0 {
		P = y
		goto r
	}
d:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aR == -1 {
		goto aS
	}
	O = aR + L
	aS = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aS != d {
		y = O
		z = aS
		goto aR
	}
	P = O
r:
	Q = P
s:
	if Q != 0 {
		goto aT
	}
	aV = 0
	Fn8924(m, aV, 8192, 8912154, aV)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto n
ax:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dg&1 != 0 {
		goto aU
	}
	aI = v
aV:
	w = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = base.B2i32(w == n)
	if w == n {
		x = aJ
		goto e
	}
	if w != 0 {
		aI = w
		goto aV
	}
	x = aJ
e:
	aK = x
aW:
	if aK == 0 {
		goto aN
	}
	goto ay
aU:
	aF = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if aF == 0 {
		goto aX
	}
	dh = *(*int32)(unsafe.Add(a, uint32(v)+288))
	I = dh
	J = aF - 1
aY:
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	aH = base.B2i32(aG == n)
	if aG == n {
		x = aH
		goto e
	}
	if J != 0 {
		I = I + 4
		J = J - 1
		goto aY
	}
	x = aH
	goto e
aX:
	aK = 0
	goto aW
az:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dq + 1
	goto aA
aO:
	ds = Fn11765(m, d)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = dt
	goto aP
aQ:
	Q = 0
	goto s
aS:
	Q = 0
	goto s
aT:
	dy = Fn11253(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 775
	dA = 25549784
	*(*int32)(unsafe.Add(a, _consts[43])) = dy
	aT = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	dB = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dB + 1
	dC = *(*int32)(unsafe.Add(a, _consts[43]))
	dD = Fn11300(m, dC, aT)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dF&64 == 0 {
		goto aZ
	}
a0:
	Fn9591(m, 25549784, d)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto n
aZ:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dG + 1
	goto a0
aB:
	Fn11796(m, 25549800)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto aC
aD:
	Fn11796(m, 25549816)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = 0
	goto aE
a1:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a5 == 0 {
		goto a2
	}
	T = a5
a3:
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(U+(eb|T)<<2)))
	if a6 == -1 {
		goto a4
	}
	V = a6 + U
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if a7 == e {
		X = V
		goto t
	}
	D = V
	E = a7
a5:
	ec = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if ec != T {
		goto f
	}
	if E == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a8 != ed {
		goto f
	}
	ee = Fn27942(m, E+16, e+16, a8)
	a = m.M
	if ee == 0 {
		X = D
		goto t
	}
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a9 == -1 {
		goto a6
	}
	W = a9 + U
	ba = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if ba != e {
		D = W
		E = ba
		goto a5
	}
	X = W
t:
	Y = X
u:
	if Y != 0 {
		goto a7
	}
	bd = 0
	Fn8924(m, bd, 8192, 8912273, bd)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
a8:
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if be == 0 {
		goto a9
	}
	Z = be
ba:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+16))
	es = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aa+(es|Z)<<2)))
	if bf == -1 {
		goto bb
	}
	ab = bf + aa
	bg = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bg == f {
		ad = ab
		goto v
	}
	F = ab
	G = bg
bc:
	et = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if et != Z {
		goto g
	}
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bh != eu {
		goto g
	}
	ev = Fn27942(m, G+16, f+16, bh)
	a = m.M
	if ev == 0 {
		ad = F
		goto v
	}
g:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bi == -1 {
		goto bd
	}
	ac = bi + aa
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bj != f {
		F = ac
		G = bj
		goto bc
	}
	ad = ac
v:
	ae = ad
w:
	if ae == 0 {
		goto aK
	}
	goto aJ
aF:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dX&1 != 0 {
		goto be
	}
	a0 = A
bf:
	B = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = base.B2i32(B == o)
	if B == o {
		C = a1
		goto h
	}
	if B != 0 {
		a0 = B
		goto bf
	}
	C = a1
h:
	a2 = C
bg:
	if a2 == 0 {
		goto a1
	}
	goto aG
be:
	aX = *(*int32)(unsafe.Add(a, uint32(A)+272))
	if aX == 0 {
		goto bh
	}
	dY = *(*int32)(unsafe.Add(a, uint32(A)+288))
	R = dY
	S = aX - 1
bi:
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	aZ = base.B2i32(aY == o)
	if aY == o {
		C = aZ
		goto h
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto bi
	}
	C = aZ
	goto h
bh:
	a2 = 0
	goto bg
aH:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
	goto aI
a2:
	d9 = Fn11765(m, e)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = ea
	goto a3
a4:
	Y = 0
	goto u
a6:
	Y = 0
	goto u
a7:
	ef = Fn11253(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 775
	eh = 25549800
	*(*int32)(unsafe.Add(a, _consts[46])) = ef
	bb = *(*int32)(unsafe.Add(a, uint32(b)+616))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ei = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ei + 1
	ej = *(*int32)(unsafe.Add(a, _consts[46]))
	ek = Fn11300(m, ej, bb)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if em&64 == 0 {
		goto bj
	}
bk:
	Fn9591(m, 25549800, e)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto a8
bj:
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = en + 1
	goto bk
a9:
	eq = Fn11765(m, f)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = er
	goto ba
bb:
	ae = 0
	goto w
bd:
	ae = 0
	goto w
aL:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+692)) = ar
	eN = *(*int32)(unsafe.Add(a, _consts[73]))
	bp = Fn11250(m, eN, 8640788, 25)
	a = m.M
	if bp != 0 {
		goto bl
	}
	bq = 0
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bq
	H = b + 688
	eP = m.G0
	u = eP - 16
	m.G0 = u
	br = *(*int32)(unsafe.Add(a, _consts[74]))
	if br == 0 {
		goto bn
	}
	af = br
bo:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if eT&128 != 0 {
		goto bp
	}
	eW = Fn9460(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	q = eW
bq:
	eY = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = eY
	gn = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(q))) = gq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	eZ = Fn11292(m, af, 8640814, 16, u)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	m.G0 = u + 16
	goto aM
bl:
	eO = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = eO
	goto bm
bn:
	bs = Fn9462(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = bs
	bt = 0
	Fn11252(m, bs, bt, 5667, bt)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[74]))
	af = eS
	goto bo
bp:
	eU = Fn9436(m, 28)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	q = eU
	goto bq
z:
	Fn6317(m, 2, 8776151)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aq = ag
	goto m
A:
	Fn6315(m, 8462232)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aq = ag
	goto m
B:
	fr = *(*int32)(unsafe.Add(a, _consts[68]))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+140))
	h = Fn9461(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(fu)
	fv = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(fv)
	gt = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gu
	fw = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = fw
	fx = Fn11407(m, h, fs)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = 0
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(fz)
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if fA&64 != 0 {
		goto x
	}
	fB = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = fB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto x
	}
	Fn9438(m, h)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
x:
	goto C
D:
	Fn11796(m, 25549688)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto E
F:
	fG = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = fG + 1
	goto G
H:
	Fn11796(m, 25549704)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto I
J:
	fK = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = fK + 1
	goto K
L:
	Fn11796(m, 25549720)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto M
N:
	fO = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = fO + 1
	goto O
P:
	Fn11796(m, 25549736)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto Q
R:
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = fS + 1
	goto S
T:
	Fn11796(m, 25549752)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto U
V:
	fW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fW + 1
	goto W
X:
	Fn11796(m, 25549768)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto Y
Z:
	f0 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = f0 + 1
	goto aa
ab:
	Fn11796(m, 25549784)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto ac
ad:
	Fn11796(m, 25549800)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto ae
af:
	Fn11796(m, 25549816)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn9323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, V, H, W, d9, y, ea, X, eb, ec, bb, Y, Z, ed, bc, ee int32
	var z, bd, A, aa, ef, ab, ac, eg, be, ad, I, i, e, bf, eh, c int32
	var ae, J, af, ag, ah, bg, bh, bi, B, d, bj, ei, ej, bk, f, bl int32
	var ek, b, o, el, em, ai, en, eo, ep, eq, bm, er, es, et, eu, ev int32
	var ew, ex, bn, ey, bo, bp, ez, eA, eB, aj, eC, eD, eE, eF, bq, eG int32
	var eH, eI, eJ, eK, eL, eM, br, eN, bs, bt, eO, eP, eQ, ak, eR, eS int32
	var eT, eU, bu, eV, eW, eX, eY, eZ, e0, bv, e1, bw, bx, e2, e3, by int32
	var e4, e5, e6, e7, K, e8, e9, fa, fb, fc, al, am, fd, bz, fe, bA int32
	var bB, ff, bC, fg, fh, fi, fj, fk, bD, bE, fl, fm, fn, fo, L, fp int32
	var fq, fr, fs, ft, bF, fu, fv, fw, fx, fy, bG, bH, fz, an, ao, fA int32
	var bI, fB, bJ, bK, fC, fD, N, fE, ap, aq, fF, fG, fH, fI, ar, bL int32
	var as, bM, bN, at, bO, bP, fJ, bQ, fK, au, bR, fL, bS, fM, bT, bU int32
	var p, O, bV, fN, fO, fP, bW, fQ, bX, fR, bY, bZ, P, fS, fT, b0 int32
	var av, aw, fU, ax, k, b1, fV, fW, ay, az, fX, b2, aA, b3, Q, R int32
	var fY, b4, fZ, f0, b5, aB, b6, aC, aD, aE, f1, f2, f3, f4, S, f5 int32
	var b7, f6, b8, f7, f8, b9, ca, cb, aF, cc, cd, f9, ce, ga, aG, cf int32
	var gb, cg, gc, gd, ge, gf, gg, gh, gi, gj, ch, ci, gk, aH, gl, cj int32
	var gm, ck, cl, gn, gp, cm, gq, cn, gr, co, cp, cq, cr, gs, gt, gu int32
	var gv, gw, C, aI, gx, l, q, gy, gz, aJ, cs, aK, ct, cu, cv, cw int32
	var aL, cx, cy, cz, cA, cB, cC, cD, cE, cF, aM, r, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, D, aN, cS, cT, gA, cU, gB, cV int32
	var cW, aO, cX, s, aP, cY, gC, cZ, aQ, c0, gD, c1, aR, c2, t, c3 int32
	var c4, gE, c5, c6, c7, gF, T, aS, gG, gH, gI, gJ, aT, gK, c8, gL int32
	var c9, da, gM, gN, gO, gP, gQ, db, dc, gR, dd, gS, gT, de, gU, df int32
	var dg, dh, di, gV, gW, gX, gY, gZ, g0, E, aU, g1, n, u, g2, g3 int32
	var aV, dj, aW, dk, dl, dm, dn, aX, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, aY, v, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, F int32
	var aZ, dJ, dK, g4, dL, g5, dM, dN, a0, dO, w, a1, dP, g6, dQ, a2 int32
	var dR, g7, dS, a3, dT, x, dU, dV, g8, dW, dX, dY, g9, U, dZ, ha int32
	var hb, d0, a4, hc, hd, he, hf, d1, d2, hg, hh, d3, hi, G, hj, hk int32
	var j, a5, hl, hm, d4, a6, a7, hn, d5, ho, a8, a9, hp, d6, g, h int32
	var d7, d8 int32
	_ = fV
	ba = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= uint32(V) {
		goto C
	}
	A = V
D:
	aa = 0
	if A == aa {
		ad = aa
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = ef + 4
	ac = aa
E:
	eg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eg < 0 {
		ad = ac
		goto p
	}
	be = ac + 1
	if A != be {
		ab = ab + 56
		ac = be
		goto E
	}
	return 0
C:
	H = 1
	W = V
F:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = d9 + H*56
	ea = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 <= ea {
		z = W
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if X != 0 {
		goto G
	}
H:
	Fn9328(m, l0, l1, y, H)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = ee
q:
	bd = H + 1
	if uint32(bd) < uint32(z) {
		H = bd
		W = z
		goto F
	}
	A = z
	goto D
G:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = 28
	Y = eb + (ec*bb + X*bb) - 4
	Z = X - 1
I:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ed != 0 {
		z = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	bc = Z - 1
	if bc != -1 {
		Y = Y - 28
		Z = bc
		goto I
	}
	goto H
p:
	if uint32(ad) < uint32(A) {
		goto J
	}
	d8 = ba
K:
	return d8
J:
	I = A
	i = ad
	e = ba
L:
	bf = i * 56
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = bf + eh
	ae = 1
	J = i + ae
	if uint32(I) <= uint32(J) {
		B = ae
		d = J
		goto r
	}
	af = c + 60
	ag = ae
	ah = J
M:
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	if bg < 0 {
		B = ag
		d = ah
		goto r
	}
	bh = base.B2i32(bg&2048 == 0) & ag
	bi = ah + 1
	if I != bi {
		af = af + 56
		ag = bh
		ah = bi
		goto M
	}
	B = bh
	d = I
r:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bj == 0 {
		g = d
		h = e
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = bj + ej - 1
	f = ei + bk*36
	bl = bk * 28
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = bl + ek
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch o {
	case 0:
		j = e
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 45:
		g = d
		h = e
		goto a
	case 42:
		goto c
	case 43:
		goto s
	case 44:
		goto l
	case 46:
		goto N
	case 47:
		goto O
	default:
	}
	switch o - 152 {
	case 0:
		goto P
	default:
		g = d
		h = e
	case 17:
		goto Q
	case 35, 36, 43:
		goto R
	case 46:
		goto S
	}
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(g) < uint32(d7) {
		I = d7
		i = g
		e = h
		goto L
	}
	d8 = h
	goto K
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 != 0 {
		goto T
	}
U:
	if i == 0 {
		g = d
		h = j
		goto a
	}
	Fn9328(m, l0, l1, c, i)
	a = m.M
	if i <= 0 {
		g = d
		h = j
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = ho + bf - 52
	a9 = J
V:
	hp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 0 <= hp {
		goto W
	}
	g = a9 - 2
	h = j
	goto a
c:
	hj = *(*int32)(unsafe.Add(a, uint32(c)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	if base.B2i32(hk == d)&B == 0 {
		g = d
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	j = e + 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = G
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	hi = 70
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(hi)
	g = d
	h = e
	goto a
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 <= dZ {
		goto X
	}
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= a4 {
		goto Z
	}
aa:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 <= d2 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	j = e + 1
	goto b
k:
	if U&1984 != 0 {
		goto d
	}
	goto j
ad:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dX == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if dY < 0 {
		goto d
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dX+dY*24)))
	U = g9
	goto k
ae:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if gX&2 != 0 {
		goto af
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = gZ + g0<<4
ag:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	switch aU - 7 {
	case 0:
		goto ah
	default:
	case 4:
		goto d
	}
	dV = int32(1) << (uint(aU) % 32)
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if g8 != 0 {
		U = dV
		goto k
	}
	if aU == 6 {
		goto ai
	}
	dW = dV
aj:
	U = dW
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gW = 49
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(gW)
	g = d
	h = e
	goto a
s:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aS == 1 {
		goto ak
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	gS = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(gS == d)&B == 0 {
		g = d
		h = e
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gT == 2 {
		goto al
	}
	dg = aS
am:
	switch dg&255 - 1 {
	case 0:
		goto ae
	default:
		goto ad
	case 7:
		goto an
	}
l:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cg == 1 {
		goto ao
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gp != 2 {
		g = d
		h = e
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	gq = *(*int32)(unsafe.Add(a, uint32(cm)))
	if base.B2i32(gq == d)&B == 0 {
		g = d
		h = e
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if d != cn {
		goto ap
	}
	co = cg
aq:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cp
	switch co&255 - cp {
	case 0:
		goto ar
	default:
	case 7:
		goto as
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c6 == 0 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c7 < 0 {
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c6+c7*24)))
	T = gF
m:
	if T&1984 == 0 {
		goto j
	}
	goto d
R:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fD != 1 {
		g = d
		h = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = N + fE<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if o != 187 {
		goto t
	}
	if aq&255 != 4 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(N+fF<<4)))
	p = fG
at:
	O = *(*int32)(unsafe.Add(a, uint32(ap)))
	bV = 0
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if fN&4 != 0 {
		goto au
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+(fR|O)<<2)))
	if bY == -1 {
		av = bV
		goto n
	}
	bZ = bY
av:
	P = bZ + bX
	fS = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if fS != O {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if fT != 0 {
		goto u
	}
	aw = P
v:
	aE = aw
aw:
	if aE != 0 {
		goto ax
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = b + f3 - f4
w:
	f5 = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(f5)
	b7 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + f6
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(b8)
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f8 = base.I32_div_s(S, int32(7))
	b9 = *(*int32)(unsafe.Add(a, uint32(f7+f8)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ca != 0 {
		goto ay
	}
az:
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
S:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fm != 1 {
		g = d
		h = e
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	L = fn + fo<<5
	fp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 <= fp {
		g = d
		h = e
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if fq != 0 {
		g = d
		h = e
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fr+fs<<4)+8)))
	if ft == 1 {
		goto aA
	}
	an = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	ao = e + 1
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fA != 2 {
		j = ao
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	fB = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fB == bJ {
		G = ao
		goto f
	}
	Fn9428(m, l1, i, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	fC = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	*(*int32)(unsafe.Add(a, uint32(bK))) = fC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = ao
	goto b
Q:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if e5 != 1 {
		g = d
		h = e
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	K = e6 + e7<<5
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if 0 <= e8 {
		g = d
		h = e
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if e9 != 0 {
		g = d
		h = e
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fa+fb<<4)+8)))
	if fc == 1 {
		goto aB
	}
	bC = -1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bC
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fg
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(fh)
	fi = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fi)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(fj)
	fk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fk != 2 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != fl {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
P:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ak = eP + eQ<<5
	eR = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if 0 <= eR {
		goto x
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if eS != 0 {
		goto x
	}
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(eT)
	eU = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eU)
	bu = -1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bu
	goto l
O:
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = eA + eB<<5
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 0 <= eC {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if eD != 0 {
		goto y
	}
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(eE)
	eF = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eF)
	bq = -1
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bq
	goto l
N:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	em = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = el + em<<5
	en = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if 0 <= en {
		goto aE
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if eo == 0 {
		ep = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(ep)
		eq = 43
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eq)
		bm = -1
		*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bm
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = bm
		goto s
	}
aE:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if er != 1 {
		g = d
		h = e
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eu = Fn11659(m, es+et<<4)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto g
	}
	if eu == 0 {
		g = d
		h = e
		goto a
	}
	ew = 52
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ex != 2 {
		g = d
		h = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	ey = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ey != bo {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = d
	h = e
	goto a
g:
	return 0
aF:
	Fn9428(m, l1, i, bo)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	ez = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ez
	goto aG
y:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if eG != 1 {
		g = d
		h = e
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eJ = Fn11659(m, eH+eI<<4)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto g
	}
	if eJ != 0 {
		g = d
		h = e
		goto a
	}
	eL = 52
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(eL)
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eM != 2 {
		g = d
		h = e
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	eN = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if eN != bs {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = d
	h = e
	goto a
aH:
	Fn9428(m, l1, i, bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	eO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(bt))) = eO
	goto aI
x:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if eV != 1 {
		g = d
		h = e
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eY = Fn11659(m, eW+eX<<4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto g
	}
	if eY != 0 {
		g = d
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e0 == 2 {
		goto aJ
	}
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = by
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(e4+e3<<5)+8)) = by
	j = e + 1
	goto b
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if e1 != bw {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto aK
aL:
	Fn9428(m, l1, i, bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(bx))) = e2
	goto aM
aB:
	al = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	am = e + 1
	fd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fd != 2 {
		j = am
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	fe = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if fe == bA {
		G = am
		goto f
	}
	Fn9428(m, l1, i, bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	ff = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB))) = ff
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = am
	goto b
aC:
	Fn9428(m, l1, i, bE)
	a = m.M
	goto aD
aA:
	bF = -1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bF
	fu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(fv)
	fw = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(fw)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(fx)
	fy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fy != 2 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != fz {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
aN:
	Fn9428(m, l1, i, bH)
	a = m.M
	goto aO
z:
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b1 == 0 {
		goto aP
	}
	ay = b1
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(az+(fX|ay)<<2)))
	if b2 == -1 {
		goto aR
	}
	aA = b2 + az
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if b3 == k {
		aC = aA
		goto A
	}
	Q = aA
	R = b3
aS:
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fY != ay {
		goto o
	}
	if R == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b4 != fZ {
		goto o
	}
	f0 = Fn27942(m, R+16, k+16, b4)
	a = m.M
	if f0 == 0 {
		aC = Q
		goto A
	}
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if b5 == -1 {
		goto aT
	}
	aB = b5 + az
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if b6 != k {
		Q = aB
		R = b6
		goto aS
	}
	aC = aB
A:
	aD = aC
B:
	aE = aD
	goto aw
aU:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = fU + bl
	goto w
t:
	if o != 188 {
		goto aV
	}
	if aq&255 == 6 {
		fH = *(*int32)(unsafe.Add(a, uint32(b)+8))
		fI = *(*int32)(unsafe.Add(a, uint32(N+fH<<4)))
		ax = fI
		goto z
	}
aV:
	if o == 195 {
		goto aW
	}
aX:
	if o == 195 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+as<<2-4)))
	if as != 0 {
		goto aY
	}
	bS = bL
aZ:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bM
	G = e + 1
	goto f
a0:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bT = 4
	bU = *(*int32)(unsafe.Add(a, uint32(N+fM<<(uint(bT)%32))))
	if ar != bT {
		ax = bU
		goto z
	}
	p = bU
	goto at
aW:
	ar = aq & 255
	if base.B2i32(ar == 4)|base.B2i32(ar == 6) != 0 {
		goto a0
	}
	goto aX
aY:
	bN = 0
	at = bN
	bO = as
	bP = bN
a1:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(fJ+at)))
	if bM != bQ {
		goto a2
	}
	au = bO
a3:
	bR = bP + 1
	if uint32(bR) < uint32(au) {
		at = at + 4
		bO = au
		bP = bR
		goto a1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = fL
	goto aZ
a2:
	Fn9428(m, l1, i, bQ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = fK
	goto a3
n:
	aw = av
	goto v
au:
	fO = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(O) < uint32(fO) {
		goto a4
	}
a5:
	aw = 0
	goto v
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bW = fP + O<<4
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	if fQ != 0 {
		av = bW
		goto n
	}
	goto a5
a6:
	av = bV
	goto n
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if b0 != -1 {
		bZ = b0
		goto av
	}
	goto a6
aP:
	fV = Fn11765(m, k)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = fW
	goto aQ
aR:
	aD = 0
	goto B
aT:
	aD = 0
	goto B
ax:
	f1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = b + f1 - f2
	goto w
ay:
	cb = 0
	aF = cb
	cc = cb
	cd = ca
a7:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(f9+aF)))
	if b9 != ce {
		goto a8
	}
	aG = cd
a9:
	cf = cc + 1
	if uint32(cf) < uint32(aG) {
		aF = aF + 4
		cc = cf
		cd = aG
		goto a7
	}
	goto az
a8:
	Fn9428(m, l1, i, ce)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = ga
	goto a9
ao:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = Fn11659(m, gc+gd<<4)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto g
	}
	if ge != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	aH = e + 1
	gl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gl != 2 {
		j = aH
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	gm = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gm == ck {
		G = aH
		goto f
	}
	Fn9428(m, l1, i, ck)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(cl))) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = aH
	goto b
ba:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gg
	gh = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(gh)
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gj != 2 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci != gk {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
bb:
	Fn9428(m, l1, i, ci)
	a = m.M
	goto bc
ap:
	Fn9428(m, l1, i, cn)
	a = m.M
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	co = gr
	goto aq
ar:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if gt&2 != 0 {
		goto bd
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = gv + gw<<4
be:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	switch aI - 7 {
	case 0:
		goto bf
	default:
	case 4:
		goto d
	}
	c4 = int32(1) << (uint(aI) % 32)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if gE != 0 {
		T = c4
		goto m
	}
	if aI == 6 {
		goto bg
	}
	c5 = c4
bh:
	T = c5
	goto m
as:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cq == 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if cr < 0 {
		goto e
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cq+cr*24))))
	if gs&1 != 0 {
		goto e
	}
	goto j
bf:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if gx != 0 {
		goto bi
	}
	l = -2147483520
bj:
	q = *(*int32)(unsafe.Add(a, uint32(C)))
	gy = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if gy == 0 {
		goto bk
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if gz&4 != 0 {
		goto bl
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if cR == 0 {
		t = l
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aN = 24
	cS = cR * aN
	cT = cS - aN
	gA = base.I32_div_u_s(cT, aN)
	if gA&1 != 0 {
		goto bm
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if cU != 0 {
		goto bn
	}
	cW = l
bo:
	aO = cW
	cX = D + 24
bp:
	if uint32(cT) < 24 {
		t = aO
		goto h
	}
	s = cX
	aP = aO
bq:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if cY != 0 {
		goto br
	}
	aQ = aP
bs:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+32))))
	if c0 != 0 {
		goto bt
	}
	aR = aQ
bu:
	c2 = s + 48
	if c2 != D+cS {
		s = c2
		aP = aR
		goto bq
	}
	t = aR
h:
	c3 = t
bv:
	T = c3
	goto m
bd:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = gu
	goto be
bi:
	l = -1073741696
	goto bj
bk:
	c3 = l | 536870912
	goto bv
bl:
	aJ = l | 2097152
	cs = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if cs == 0 {
		t = aJ
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ct = 4
	cu = cs << (uint(ct) % 32)
	cv = cu - 16
	cw = (int32(uint32(cv)>>(uint(ct)%32)) + 1) & 3
	if cw == 0 {
		goto bw
	}
	aL = aK
	cx = cw << 4
	cy = aJ
bx:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aL+8))))
	if cz != 0 {
		goto by
	}
	cA = 0
bz:
	cB = cA | cy
	cC = 16
	cD = aL + cC
	cE = cx - cC
	if cE != 0 {
		aL = cD
		cx = cE
		cy = cB
		goto bx
	}
	cF = cD
	aM = cB
bA:
	if uint32(cv) < 48 {
		t = aM
		goto h
	}
	r = cF
	cG = aM
bB:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(r+56))))
	if cH != 0 {
		goto bC
	}
	cI = 0
bD:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+40))))
	if cJ != 0 {
		goto bE
	}
	cK = 0
bF:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(r+24))))
	if cL != 0 {
		goto bG
	}
	cM = 0
bH:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if cN != 0 {
		goto bI
	}
	cO = 0
bJ:
	cP = cI | (cK | (cM | (cO | cG)))
	cQ = r - -64
	if cQ != aK+cu {
		r = cQ
		cG = cP
		goto bB
	}
	t = cP
	goto h
bw:
	cF = aK
	aM = aJ
	goto bA
by:
	cA = int32(1024) << (uint(cz) % 32)
	goto bz
bC:
	cI = int32(1024) << (uint(cH) % 32)
	goto bD
bE:
	cK = int32(1024) << (uint(cJ) % 32)
	goto bF
bG:
	cM = int32(1024) << (uint(cL) % 32)
	goto bH
bI:
	cO = int32(1024) << (uint(cN) % 32)
	goto bJ
bm:
	aO = l
	cX = D
	goto bp
bn:
	gB = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if gB != 0 {
		goto bK
	}
	cV = 4194304
bL:
	cW = int32(int64(int32(1024)<<(uint(cU)%32))|int64(cV)) | l
	goto bo
bK:
	cV = 8388608
	goto bL
br:
	gC = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if gC != 0 {
		goto bM
	}
	cZ = 4194304
bN:
	aQ = int32(int64(int32(1024)<<(uint(cY)%32))|int64(cZ)) | aP
	goto bs
bM:
	cZ = 8388608
	goto bN
bt:
	gD = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if gD != 0 {
		goto bO
	}
	c1 = 4194304
bP:
	aR = int32(int64(int32(1024)<<(uint(c0)%32))|int64(c1)) | aQ
	goto bu
bO:
	c1 = 8388608
	goto bP
bg:
	c5 = -2147483584
	goto bh
ak:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = Fn11659(m, gG+gH<<4)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto g
	}
	if gI != 0 {
		goto bQ
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	gO = 42
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(gO)
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(gP)
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gQ != 2 {
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(db)))
	if dc != gR {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	aT = e + 1
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gK != 2 {
		j = aT
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	gL = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if gL == c9 {
		G = aT
		goto f
	}
	Fn9428(m, l1, i, c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	gM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	*(*int32)(unsafe.Add(a, uint32(da))) = gM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	j = aT
	goto b
bR:
	Fn9428(m, l1, i, dc)
	a = m.M
	goto bS
al:
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if d != de {
		goto bT
	}
	df = aS
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	dg = df
	goto am
bT:
	Fn9428(m, l1, i, de)
	a = m.M
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	df = gU
	goto bU
an:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dh == 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if di < 0 {
		goto e
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(dh+di*24))))
	if gV&1 == 0 {
		goto j
	}
	goto e
ah:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if g1 != 0 {
		goto bV
	}
	n = -2147483520
bW:
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if g2 == 0 {
		goto bX
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if g3&4 != 0 {
		goto bY
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if dI == 0 {
		x = n
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aZ = 24
	dJ = dI * aZ
	dK = dJ - aZ
	g4 = base.I32_div_u_s(dK, aZ)
	if g4&1 != 0 {
		goto bZ
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if dL != 0 {
		goto b0
	}
	dN = n
b1:
	a0 = dN
	dO = F + 24
b2:
	if uint32(dK) < 24 {
		x = a0
		goto i
	}
	w = dO
	a1 = a0
b3:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if dP != 0 {
		goto b4
	}
	a2 = a1
b5:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(w+32))))
	if dR != 0 {
		goto b6
	}
	a3 = a2
b7:
	dT = w + 48
	if dT != F+dJ {
		w = dT
		a1 = a3
		goto b3
	}
	x = a3
i:
	dU = x
b8:
	U = dU
	goto k
af:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = gY
	goto ag
bV:
	n = -1073741696
	goto bW
bX:
	dU = n | 536870912
	goto b8
bY:
	aV = n | 2097152
	dj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if dj == 0 {
		x = aV
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dk = 4
	dl = dj << (uint(dk) % 32)
	dm = dl - 16
	dn = (int32(uint32(dm)>>(uint(dk)%32)) + 1) & 3
	if dn == 0 {
		goto b9
	}
	aX = aW
	do = dn << 4
	dp = aV
ca:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aX+8))))
	if dq != 0 {
		goto cb
	}
	dr = 0
cc:
	ds = dr | dp
	dt = 16
	du = aX + dt
	dv = do - dt
	if dv != 0 {
		aX = du
		do = dv
		dp = ds
		goto ca
	}
	dw = du
	aY = ds
cd:
	if uint32(dm) < 48 {
		x = aY
		goto i
	}
	v = dw
	dx = aY
ce:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(v+56))))
	if dy != 0 {
		goto cf
	}
	dz = 0
cg:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(v+40))))
	if dA != 0 {
		goto ch
	}
	dB = 0
ci:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(v+24))))
	if dC != 0 {
		goto cj
	}
	dD = 0
ck:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if dE != 0 {
		goto cl
	}
	dF = 0
cm:
	dG = dz | (dB | (dD | (dF | dx)))
	dH = v - -64
	if dH != aW+dl {
		v = dH
		dx = dG
		goto ce
	}
	x = dG
	goto i
b9:
	dw = aW
	aY = aV
	goto cd
cb:
	dr = int32(1024) << (uint(dq) % 32)
	goto cc
cf:
	dz = int32(1024) << (uint(dy) % 32)
	goto cg
ch:
	dB = int32(1024) << (uint(dA) % 32)
	goto ci
cj:
	dD = int32(1024) << (uint(dC) % 32)
	goto ck
cl:
	dF = int32(1024) << (uint(dE) % 32)
	goto cm
bZ:
	a0 = n
	dO = F
	goto b2
b0:
	g5 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if g5 != 0 {
		goto cn
	}
	dM = 4194304
co:
	dN = int32(int64(int32(1024)<<(uint(dL)%32))|int64(dM)) | n
	goto b1
cn:
	dM = 8388608
	goto co
b4:
	g6 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if g6 != 0 {
		goto cp
	}
	dQ = 4194304
cq:
	a2 = int32(int64(int32(1024)<<(uint(dP)%32))|int64(dQ)) | a1
	goto b5
cp:
	dQ = 8388608
	goto cq
b6:
	g7 = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if g7 != 0 {
		goto cr
	}
	dS = 4194304
cs:
	a3 = int32(int64(int32(1024)<<(uint(dR)%32))|int64(dS)) | a2
	goto b7
cr:
	dS = 8388608
	goto cs
ai:
	dW = -2147483584
	goto aj
X:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hb = base.I32_div_s(f-ha, int32(36))
	Fn9424(m, l1, hb, dZ)
	a = m.M
	d0 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d0
	goto Y
Z:
	hc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hc != a4 {
		goto ct
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = hf
cu:
	d1 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	goto aa
ct:
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	he = base.I32_div_s(f-hd, int32(36))
	Fn9424(m, l1, he, a4)
	a = m.M
	goto cu
ab:
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hh = base.I32_div_s(f-hg, int32(36))
	Fn9424(m, l1, hh, d2)
	a = m.M
	d3 = -1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d3
	goto ac
T:
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d4 = 28
	a6 = hl + (hm*d4 + a5*d4) - 4
	a7 = a5 - 1
cv:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if hn != 0 {
		g = d
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	d5 = a7 - 1
	if d5 != -1 {
		a6 = a6 - 28
		a7 = d5
		goto cv
	}
	goto U
W:
	d6 = a9 - 1
	if 2 <= d6 {
		a8 = a8 - 56
		a9 = d6
		goto V
	}
	g = d
	h = j
	goto a
}
func Fn13436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ak, en, b, bN, bO, bP, cL, eo, ep, eq, er, cM, b9, es, cN, ca int32
	var cO, bQ, cP, et, eu, ev, ew, cQ, cb, ex, cR, cc, bR, cS, ey, ez int32
	var eA, eB, cT, cd, eC, cU, ce, bS, cV, eD, eE, eF, eG, cW, cf, eH int32
	var cX, cg, bw, bT, eI, eJ, cY, bU, cZ, eK, eL, eM, eN, ch, eO, A int32
	var c0, ci, c1, c2, eP, bV, eQ, c, eR, cj, y, eS, B, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, ck, d, c3, c4, cl, c5, e, cm, c6 int32
	var c7, c8, c9, da, db, dc, al, dd, de, df, dg, dh, di, bx, f, G int32
	var D, am, dj, e3, e4, e5, cn, dk, dl, dm, an, ao, ap, aq, H, g int32
	var ar, as, e6, e7, e8, co, dn, do, dp, by, bz, dq, cp, at, au, I int32
	var h, av, aw, e9, fa, fb, cq, dr, ds, dt, bA, bB, J, K, i, ax int32
	var L, ay, fc, fd, fe, cr, du, dv, dw, bC, bD, az, aA, aB, j, N int32
	var aC, ff, fg, fh, cs, dx, dy, dz, bE, bF, aD, aE, k, aF, O, aG int32
	var fi, fj, fk, ct, dA, dB, dC, bG, bH, P, Q, bI, l, aH, aI, fl int32
	var cu, dD, dE, dF, bW, bX, aJ, aK, n, aL, R, aM, fm, fn, fo, cv int32
	var dG, aN, aO, aP, aQ, aR, o, S, aS, fp, fq, fr, cw, dH, aT, aU int32
	var T, U, p, aV, V, aW, fs, ft, fu, cx, dI, aX, aY, aZ, a0, a1 int32
	var q, W, a2, fv, fw, fx, cy, dJ, a3, a4, X, Y, r, Z, a5, a6 int32
	var fy, fz, fA, cz, dK, bJ, bK, bY, bZ, z, fB, fC, fD, b0, b1, s int32
	var a7, aa, a8, fE, fF, fG, cA, dL, a9, ba, bb, bc, bd, t, ab, be int32
	var fH, fI, fJ, cB, dM, bf, bg, ac, ad, u, bh, ae, bi, fK, fL, fM int32
	var cC, dN, bj, bk, bl, bm, af, v, E, bn, dO, fN, fO, fP, cD, dP int32
	var ag, ah, bo, bp, w, bq, bL, br, fQ, cE, dQ, dR, dS, b2, b3, bM int32
	var cF, F, fR, fS, cG, cH, fT, dT, dU, dV, b4, ai, aj, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, bs, d4, d5, b5, d6, fU, fV, fW, fX, d7, cI int32
	var fY, d8, cJ, fZ, f0, f1, d9, cK, f2, f3, f4, f5, f6, f7, f8, C int32
	var f9, ga, ea, x, b6, gb, gc, gd, bt, ge, gf, gg, gh, b7, gi, eb int32
	var ec, ed, ee, ef, gj, gk, gl, gm, eg, eh, gn, ei, ej, b8, gp, gq int32
	var gr, gs, ek, gt, bu, gu, gv, gw, el, gx, gy, gz, gA, em, gB, gC int32
	var gD, gE, gF, bv int32
	ak = 0
	en = m.G0
	b = en - 16
	m.G0 = b
	if l3 == ak {
		bv = ak
		goto c
	}
	if l2 == 0 {
		bv = ak
		goto c
	}
	if l4 == 0 {
		bv = ak
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = 9179680
	bP = 0
ao:
	cL = l4 + bP
	eo = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	ep = Fn15801(m, eo)
	a = m.M
	eq = int32(*(*int8)(unsafe.Add(a, uint32(bP)+uint32(_consts[75]))))
	er = Fn15801(m, eq)
	a = m.M
	cM = ep - er
	if cM != 0 {
		ca = cM
		goto v
	}
	b9 = 0
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if es == b9 {
		ca = b9
		goto v
	}
	cN = bP + 1
	if uint32(cN) < 13 {
		bP = cN
		goto ao
	}
	ca = b9
v:
	if ca == 0 {
		goto ap
	}
	cO = 196608
	bQ = 0
aq:
	cP = l4 + bQ
	et = int32(*(*int8)(unsafe.Add(a, uint32(cP))))
	eu = Fn15801(m, et)
	a = m.M
	ev = int32(*(*int8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[76]))))
	ew = Fn15801(m, ev)
	a = m.M
	cQ = eu - ew
	if cQ != 0 {
		cc = cQ
		goto w
	}
	cb = 0
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if ex == cb {
		cc = cb
		goto w
	}
	cR = bQ + 1
	if uint32(cR) < 11 {
		bQ = cR
		goto aq
	}
	cc = cb
w:
	if cc == 0 {
		goto ar
	}
	bR = 0
as:
	cS = l4 + bR
	ey = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	ez = Fn15801(m, ey)
	a = m.M
	eA = int32(*(*int8)(unsafe.Add(a, uint32(bR)+uint32(_consts[77]))))
	eB = Fn15801(m, eA)
	a = m.M
	cT = ez - eB
	if cT != 0 {
		ce = cT
		goto x
	}
	cd = 0
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if eC == cd {
		ce = cd
		goto x
	}
	cU = bR + 1
	if uint32(cU) < 9 {
		bR = cU
		goto as
	}
	ce = cd
x:
	if ce == 0 {
		bw = cO
		bT = bO
		goto h
	}
	bS = 0
at:
	cV = l4 + bS
	eD = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	eE = Fn15801(m, eD)
	a = m.M
	eF = int32(*(*int8)(unsafe.Add(a, uint32(bS)+uint32(_consts[78]))))
	eG = Fn15801(m, eF)
	a = m.M
	cW = eE - eG
	if cW != 0 {
		cg = cW
		goto y
	}
	cf = 0
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if eH == cf {
		cg = cf
		goto y
	}
	cX = bS + 1
	if uint32(cX) < 9 {
		bS = cX
		goto at
	}
	cg = cf
y:
	if cg != 0 {
		goto au
	}
	bw = 131072
	bT = bO
h:
	eI = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = eI&-196609 | bw
	bU = bw
	cZ = bT
av:
	eK = *(*int32)(unsafe.Add(a, uint32(bN)+116))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+40)))
	if eL&16 != 0 {
		goto aw
	}
	Fn14959(m)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn14960(m, 8982751, 1209, 8441923)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ch = 0
	Fn14961(m, 20, 158, ch, ch)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bv = ch
c:
	m.G0 = b + 16
	return bv
d:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+1012))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	eP = *(*int32)(unsafe.Add(a, uint32(bN)+104))
	bV = m.T0[eP].(func(*base.Module) int32)(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if bV <= 0 {
		dq = ak
		goto z
	}
	c = Fn15743(m, bV, 20, 8982751, 1427)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	cj = 0
	y = ak
ax:
	eS = *(*int32)(unsafe.Add(a, uint32(bN)+108))
	B = m.T0[eS].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if B == 0 {
		d = y
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(B)))
	if eU == 0 {
		d = y
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if eV&c2 != 0 {
		d = y
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if eW&c1 != 0 {
		d = y
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if eX&ci != 0 {
		d = y
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if eY&c0 != 0 {
		d = y
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bN)+116))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+40)))
	if e0&8 == 0 {
		goto ay
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if e2 == 0 {
		d = y
		goto b
	}
az:
	ck = c + y*20
	*(*int64)(unsafe.Add(a, uint32(ck)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ck))) = B
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = 0
	d = y + 1
b:
	c3 = cj + 1
	if bV != c3 {
		cj = c3
		y = d
		goto ax
	}
	if d <= 0 {
		dq = c
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if d != 1 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	dg = 20
	dh = c + d*dg
	di = 0
	*(*int32)(unsafe.Add(a, uint32(dh-8))) = di
	bx = dh - dg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	if bx == di {
		goto aC
	}
	f = c
	G = c
	D = bx
aD:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+16)))
	if e3&4 == 0 {
		an = G
		ao = D
		goto i
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+20)))
	if e4&8 == 0 {
		an = G
		ao = D
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e5 != 0 {
		an = G
		ao = D
		goto i
	}
	if f != D {
		goto aE
	}
	dl = G
	dm = D
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	an = dl
	ao = dm
i:
	if f == bx {
		ap = an
		aq = ao
		goto A
	}
	if am != 0 {
		f = am
		G = an
		D = ao
		goto aD
	}
	ap = an
	aq = ao
A:
	if aq == 0 {
		goto B
	}
	if ap == 0 {
		goto B
	}
	H = aq
	g = ap
	ar = ap
aG:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+16)))
	if e7&4 == 0 {
		by = H
		bz = ar
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e8 != 0 {
		by = H
		bz = ar
		goto C
	}
	if H != g {
		goto aH
	}
	do = H
	dp = ar
aI:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	by = do
	bz = dp
C:
	if g == aq {
		at = by
		au = bz
		goto D
	}
	if as != 0 {
		H = by
		g = as
		ar = bz
		goto aG
	}
	at = by
	au = bz
D:
	if au == 0 {
		goto E
	}
	if at == 0 {
		goto E
	}
	I = au
	h = at
	av = at
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+16)))
	if fa&4 == 0 {
		bA = I
		bB = av
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fb == 0 {
		bA = I
		bB = av
		goto F
	}
	if I != h {
		goto aK
	}
	ds = I
	dt = av
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	bA = ds
	bB = dt
F:
	if h == au {
		J = bA
		K = bB
		goto G
	}
	if aw != 0 {
		I = bA
		h = aw
		av = bB
		goto aJ
	}
	J = bA
	K = bB
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	if K == 0 {
		goto H
	}
	if J == 0 {
		goto H
	}
	i = J
	ax = J
	L = K
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+25)))
	if fd&48 == 0 {
		bC = ax
		bD = L
		goto I
	}
	fe = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fe != 0 {
		bC = ax
		bD = L
		goto I
	}
	if i != L {
		goto aN
	}
	dv = ax
	dw = L
aO:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	bC = dv
	bD = dw
I:
	if i == K {
		az = bC
		aA = bD
		goto J
	}
	if ay != 0 {
		i = ay
		ax = bC
		L = bD
		goto aM
	}
	az = bC
	aA = bD
J:
	if aA == 0 {
		goto K
	}
	if az == 0 {
		goto K
	}
	aB = az
	j = az
	N = aA
aP:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(j)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+26)))
	if fg&8 == 0 {
		bE = aB
		bF = N
		goto L
	}
	fh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if fh != 0 {
		bE = aB
		bF = N
		goto L
	}
	if j != N {
		goto aQ
	}
	dy = aB
	dz = N
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	bE = dy
	bF = dz
L:
	if j == aA {
		aD = bE
		aE = bF
		goto M
	}
	if aC != 0 {
		aB = bE
		j = aC
		N = bF
		goto aP
	}
	aD = bE
	aE = bF
M:
	if aE == 0 {
		goto N
	}
	if aD == 0 {
		goto N
	}
	k = aD
	aF = aD
	O = aE
aS:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(k)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+24))
	if fj&245952 == 0 {
		bG = aF
		bH = O
		goto O
	}
	fk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fk != 0 {
		bG = aF
		bH = O
		goto O
	}
	if k != O {
		goto aT
	}
	dB = aF
	dC = O
aU:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	bG = dB
	bH = dC
O:
	if k == aE {
		P = bG
		Q = bH
		goto P
	}
	if aG != 0 {
		k = aG
		aF = bG
		O = bH
		goto aS
	}
	P = bG
	Q = bH
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	if Q == 0 {
		goto Q
	}
	if P == 0 {
		goto Q
	}
	bI = P
	l = P
	aH = Q
aV:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if fl == 0 {
		goto aW
	}
	bW = bI
	bX = aH
aX:
	if l == Q {
		aJ = bW
		aK = bX
		goto R
	}
	if aI != 0 {
		bI = bW
		l = aI
		aH = bX
		goto aV
	}
	aJ = bW
	aK = bX
R:
	if aK == 0 {
		goto S
	}
	if aJ == 0 {
		goto S
	}
	n = aJ
	aL = aJ
	R = aK
aY:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+28)))
	if fn&1 == 0 {
		aN = aL
		aO = R
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fo == 0 {
		aN = aL
		aO = R
		goto j
	}
	if n == R {
		aN = aL
		aO = R
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cv != 0 {
		goto aZ
	}
a0:
	if aM != 0 {
		goto a1
	}
a2:
	if n == aL {
		goto a3
	}
	dG = aL
a4:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	aN = dG
	aO = n
j:
	if n == aK {
		aP = aN
		aQ = aO
		goto T
	}
	if aM != 0 {
		n = aM
		aL = aN
		R = aO
		goto aY
	}
	aP = aN
	aQ = aO
T:
	if aQ == 0 {
		goto U
	}
	if aP == 0 {
		goto U
	}
	aR = aP
	o = aP
	S = aQ
a5:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(o)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+20)))
	if fq&4 == 0 {
		aT = aR
		aU = S
		goto k
	}
	fr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if fr == 0 {
		aT = aR
		aU = S
		goto k
	}
	if o == S {
		aT = aR
		aU = S
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cw != 0 {
		goto a6
	}
a7:
	if aS != 0 {
		goto a8
	}
a9:
	if aR == o {
		goto ba
	}
	dH = aR
bb:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	aT = dH
	aU = o
k:
	if o == aQ {
		T = aT
		U = aU
		goto V
	}
	if aS != 0 {
		aR = aT
		o = aS
		S = aU
		goto a5
	}
	T = aT
	U = aU
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	if U == 0 {
		goto W
	}
	if T == 0 {
		goto W
	}
	p = T
	aV = T
	V = U
bc:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+16)))
	if ft&1 == 0 {
		aX = aV
		aY = V
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if fu == 0 {
		aX = aV
		aY = V
		goto l
	}
	if p == V {
		aX = aV
		aY = V
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cx != 0 {
		goto bd
	}
be:
	if aW != 0 {
		goto bf
	}
bg:
	if p == aV {
		goto bh
	}
	dI = aV
bi:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aX = dI
	aY = p
l:
	if p == U {
		aZ = aX
		a0 = aY
		goto X
	}
	if aW != 0 {
		p = aW
		aV = aX
		V = aY
		goto bc
	}
	aZ = aX
	a0 = aY
X:
	if a0 == 0 {
		goto Y
	}
	if aZ == 0 {
		goto Y
	}
	a1 = aZ
	q = aZ
	W = a0
bj:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(q)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+16)))
	if fw&8 == 0 {
		a3 = a1
		a4 = W
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if fx == 0 {
		a3 = a1
		a4 = W
		goto m
	}
	if q == W {
		a3 = a1
		a4 = W
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cy != 0 {
		goto bk
	}
bl:
	if a2 != 0 {
		goto bm
	}
bn:
	if a1 == q {
		goto bo
	}
	dJ = a1
bp:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	a3 = dJ
	a4 = q
m:
	if q == a0 {
		X = a3
		Y = a4
		goto Z
	}
	if a2 != 0 {
		a1 = a3
		q = a2
		W = a4
		goto bj
	}
	X = a3
	Y = a4
Z:
	if Y == 0 {
		bY = X
		bZ = Y
		z = c
		goto n
	}
	if X == 0 {
		bY = X
		bZ = Y
		z = c
		goto n
	}
	r = X
	Z = Y
	a5 = X
bq:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+24)))
	if fz&4 == 0 {
		bJ = Z
		bK = a5
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fA == 0 {
		bJ = Z
		bK = a5
		goto o
	}
	if r == Z {
		bJ = Z
		bK = a5
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cz != 0 {
		goto br
	}
bs:
	if a6 != 0 {
		goto bt
	}
bu:
	if r == a5 {
		goto bv
	}
	dK = a5
bw:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bJ = r
	bK = dK
o:
	if r != Y {
		goto bx
	}
by:
	bY = bK
	bZ = bJ
	z = c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	fB = Fn13437(m, b+12, b+8)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		goto bz
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b1 == 0 {
		goto aa
	}
	if b0 == 0 {
		goto aa
	}
	s = b0
	a7 = b0
	aa = b1
bA:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(s)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+32))
	if fF != 771 {
		a9 = a7
		ba = aa
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fG == 0 {
		a9 = a7
		ba = aa
		goto p
	}
	if s == aa {
		a9 = a7
		ba = aa
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cA != 0 {
		goto bB
	}
bC:
	if a8 != 0 {
		goto bD
	}
bE:
	if s == a7 {
		goto bF
	}
	dL = a7
bG:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	a9 = dL
	ba = s
p:
	if s == b1 {
		bb = a9
		bc = ba
		goto ab
	}
	if a8 != 0 {
		s = a8
		a7 = a9
		aa = ba
		goto bA
	}
	bb = a9
	bc = ba
ab:
	if bc == 0 {
		goto ac
	}
	if bb == 0 {
		goto ac
	}
	bd = bb
	t = bb
	ab = bc
bH:
	be = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(t)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+28)))
	if fI&64 == 0 {
		bf = bd
		bg = ab
		goto q
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fJ == 0 {
		bf = bd
		bg = ab
		goto q
	}
	if t == ab {
		bf = bd
		bg = ab
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cB != 0 {
		goto bI
	}
bJ:
	if be != 0 {
		goto bK
	}
bL:
	if bd == t {
		goto bM
	}
	dM = bd
bN:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	bf = dM
	bg = t
q:
	if t == bc {
		ac = bf
		ad = bg
		goto ad
	}
	if be != 0 {
		bd = bf
		t = be
		ab = bg
		goto bH
	}
	ac = bf
	ad = bg
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	if ad == 0 {
		goto ae
	}
	if ac == 0 {
		goto ae
	}
	u = ac
	bh = ac
	ae = ad
bO:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(u)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+16)))
	if fL&6 == 0 {
		bj = bh
		bk = ae
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fM == 0 {
		bj = bh
		bk = ae
		goto r
	}
	if u == ae {
		bj = bh
		bk = ae
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cC != 0 {
		goto bP
	}
bQ:
	if bi != 0 {
		goto bR
	}
bS:
	if u == bh {
		goto bT
	}
	dN = bh
bU:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	bj = dN
	bk = u
r:
	if u == ad {
		bl = bj
		bm = bk
		goto af
	}
	if bi != 0 {
		u = bi
		bh = bj
		ae = bk
		goto bO
	}
	bl = bj
	bm = bk
af:
	if bm == 0 {
		goto ag
	}
	if bl == 0 {
		goto ag
	}
	af = bl
	v = bl
	E = bm
bV:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+16)))
	if fN&6 == 0 {
		ag = af
		ah = E
		goto f
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+28)))
	if fO&64 == 0 {
		ag = af
		ah = E
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fP == 0 {
		ag = af
		ah = E
		goto f
	}
	if v == E {
		ag = af
		ah = E
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if cD != 0 {
		goto bW
	}
bX:
	if bn != 0 {
		goto bY
	}
bZ:
	if af == v {
		goto b0
	}
	dP = af
b1:
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	ag = dP
	ah = v
f:
	if v == bm {
		bo = ag
		bp = ah
		goto ah
	}
	if bn != 0 {
		af = ag
		v = bn
		E = ah
		goto bV
	}
	bo = ag
	bp = ah
ah:
	if bp == 0 {
		goto ai
	}
	if bo == 0 {
		goto ai
	}
	w = bo
	bq = bp
	bL = bo
b2:
	br = *(*int32)(unsafe.Add(a, uint32(w)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if fQ != 0 {
		goto b3
	}
	b2 = bq
	b3 = bL
b4:
	if w == bp {
		bM = b2
		cF = b3
		goto aj
	}
	if br != 0 {
		w = br
		bq = b2
		bL = b3
		goto b2
	}
	bM = b2
	cF = b3
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	F = Fn15743(m, bV+78, 4, 8982751, 1538)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if F == 0 {
		goto b5
	}
	if bM != 0 {
		goto b6
	}
	dV = F
b7:
	b4 = -1
	ai = 0
	aj = dV
b8:
	dW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[79])))
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[80])))
	dY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[81])))
	if dY&(c2^b4) != 0 {
		goto b9
	}
	dZ = dY
ca:
	if dZ != 0 {
		bs = aj
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[82])))
	if d0&(c1^b4) != 0 {
		goto cb
	}
	d1 = d0
cc:
	if d1 != 0 {
		bs = aj
		goto g
	}
	if dX&(ci^b4) != 0 {
		goto cd
	}
	d2 = dX
ce:
	if d2 != 0 {
		bs = aj
		goto g
	}
	if dW&(c0^b4) != 0 {
		goto cf
	}
	d3 = dW
cg:
	if d3 != 0 {
		bs = aj
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 23313280
	bs = aj + 4
g:
	d4 = ai - -64
	if d4 != 4928 {
		ai = d4
		aj = bs
		goto b8
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = d5
	b5 = d5
ch:
	d6 = A + b5
	fU = int32(*(*int8)(unsafe.Add(a, uint32(d6))))
	fV = Fn15801(m, fU)
	a = m.M
	fW = int32(*(*int8)(unsafe.Add(a, uint32(b5)+uint32(_consts[83]))))
	fX = Fn15801(m, fW)
	a = m.M
	d7 = fV - fX
	if d7 != 0 {
		cJ = d7
		goto ak
	}
	cI = 0
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if fY == cI {
		cJ = cI
		goto ak
	}
	d8 = b5 + 1
	if uint32(d8) < 7 {
		b5 = d8
		goto ch
	}
	cJ = cI
ak:
	if cJ == 0 {
		goto ci
	}
	cK = A
cj:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if f2 == 0 {
		goto ck
	}
	f3 = Fn13438(m, cK, b+12, b+8, F, l5)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn15841(m, F, 8982751, 1564)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f3 == 0 {
		goto al
	}
cl:
	C = Fn16444(m)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if C != 0 {
		goto cm
	}
cn:
	if C != 0 {
		goto co
	}
	Fn15841(m, z, 8982751, 1576)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
e:
	bv = 0
	goto c
au:
	eJ = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	cY = eJ & 196608
	if cY == 0 {
		A = l4
		goto d
	}
	bU = cY
	cZ = bO
	goto av
ap:
	bw = 65536
	bT = bO
	goto h
ar:
	bw = cO
	bT = 9179710
	goto h
cp:
	A = 9170446
	goto d
aw:
	if bU == 65536 {
		goto cp
	}
	if bU == 131072 {
		A = 9179710
		goto d
	}
	if bU != 196608 {
		A = l4
		goto d
	}
	A = cZ
	goto d
a:
	return 0
B:
	at = aq
	au = ap
	goto D
z:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	bY = 0
	bZ = cp
	z = dq
	goto n
ay:
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if e1 != 0 {
		goto az
	}
	d = y
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	if uint32(d) < 3 {
		goto am
	}
	c4 = d - 2
	cl = 3
	c5 = c4 & cl
	if uint32(cl) <= uint32(d-cl) {
		goto cq
	}
	db = 1
cr:
	dc = 20
	al = db*dc + c + dc
	dd = c5
cs:
	*(*int32)(unsafe.Add(a, uint32(al-8))) = al
	*(*int32)(unsafe.Add(a, uint32(al-4))) = al - 40
	de = dd - 1
	if de != 0 {
		al = al + 20
		dd = de
		goto cs
	}
am:
	df = c + d*20
	*(*int32)(unsafe.Add(a, uint32(df-4))) = df - 40
	goto aB
cq:
	e = c + 100
	cm = 0
ct:
	c6 = 80
	*(*int32)(unsafe.Add(a, uint32(e-44))) = e - c6
	c7 = e - 60
	*(*int32)(unsafe.Add(a, uint32(e-68))) = c7
	*(*int32)(unsafe.Add(a, uint32(e+-64))) = e - 100
	*(*int32)(unsafe.Add(a, uint32(e-24))) = c7
	c8 = e - 40
	*(*int32)(unsafe.Add(a, uint32(e-48))) = c8
	c9 = 4
	*(*int32)(unsafe.Add(a, uint32(e-c9))) = c8
	*(*int32)(unsafe.Add(a, uint32(e-28))) = e - 20
	*(*int32)(unsafe.Add(a, uint32(e-8))) = e
	da = cm + c9
	if c4&-4 != da {
		e = e + c6
		cm = da
		goto ct
	}
	if c5 == 0 {
		goto am
	}
	db = cm + 5
	goto cr
aC:
	ap = c
	aq = bx
	goto A
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cn != 0 {
		goto cu
	}
cv:
	if am != 0 {
		goto cw
	}
cx:
	if f == G {
		goto cy
	}
	dk = G
cz:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	dl = dk
	dm = f
	goto aF
cu:
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = am
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = cn
	goto cx
cy:
	dk = am
	goto cz
aH:
	co = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if co != 0 {
		goto cA
	}
cB:
	if as != 0 {
		goto cC
	}
cD:
	if g == ar {
		goto cE
	}
	dn = ar
cF:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	do = g
	dp = dn
	goto aI
cA:
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = as
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = co
	goto cD
cE:
	dn = as
	goto cF
E:
	J = au
	K = at
	goto G
aK:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cq != 0 {
		goto cG
	}
cH:
	if aw != 0 {
		goto cI
	}
cJ:
	if h == av {
		goto cK
	}
	dr = av
cL:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ds = h
	dt = dr
	goto aL
cG:
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = aw
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cq
	goto cJ
cK:
	dr = aw
	goto cL
H:
	az = J
	aA = K
	goto J
aN:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cr != 0 {
		goto cM
	}
cN:
	if ay != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	if i == ax {
		goto cQ
	}
	du = ax
cR:
	dv = du
	dw = i
	goto aO
cM:
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = ay
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = cr
	goto cP
cQ:
	du = ay
	goto cR
K:
	aD = az
	aE = aA
	goto M
aQ:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cs != 0 {
		goto cS
	}
cT:
	if aC != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	if aB == j {
		goto cW
	}
	dx = aB
cX:
	dy = dx
	dz = j
	goto aR
cS:
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = aC
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = cs
	goto cV
cW:
	dx = aC
	goto cX
N:
	P = aD
	Q = aE
	goto P
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ct != 0 {
		goto cY
	}
cZ:
	if aG != 0 {
		goto c0
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	if k == aF {
		goto c2
	}
	dA = aF
c3:
	dB = dA
	dC = k
	goto aU
cY:
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = aG
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = ct
	goto c1
c2:
	dA = aG
	goto c3
Q:
	aJ = P
	aK = Q
	goto R
aW:
	if l != aH {
		goto c4
	}
	dE = bI
	dF = aH
c5:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	bW = dE
	bX = dF
	goto aX
c4:
	cu = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cu != 0 {
		goto c6
	}
c7:
	if aI != 0 {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	if bI == l {
		goto da
	}
	dD = bI
db:
	dE = dD
	dF = l
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = aI
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = cu
	goto c9
da:
	dD = aI
	goto db
S:
	aP = aJ
	aQ = aK
	goto T
aZ:
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = aM
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = cv
	goto a2
a3:
	dG = aM
	goto a4
U:
	T = aP
	U = aQ
	goto V
a6:
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = aS
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = cw
	goto a9
ba:
	dH = aS
	goto bb
W:
	aZ = T
	a0 = U
	goto X
bd:
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = aW
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = cx
	goto bg
bh:
	dI = aW
	goto bi
Y:
	X = aZ
	Y = a0
	goto Z
bk:
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = a2
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = cy
	goto bn
bo:
	dJ = a2
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = a6
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = cz
	goto bu
bv:
	dK = a6
	goto bw
bx:
	if a6 != 0 {
		r = a6
		Z = bJ
		a5 = bK
		goto bq
	}
	goto by
bz:
	Fn15841(m, z, 8982751, 1495)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto e
aa:
	bb = b0
	bc = b1
	goto ab
bB:
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = a8
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cA
	goto bE
bF:
	dL = a8
	goto bG
ac:
	ac = bb
	ad = bc
	goto ad
bI:
	*(*int32)(unsafe.Add(a, uint32(cB)+16)) = be
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cB
	goto bL
bM:
	dM = be
	goto bN
ae:
	bl = ac
	bm = ad
	goto af
bP:
	*(*int32)(unsafe.Add(a, uint32(cC)+16)) = bi
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cC
	goto bS
bT:
	dN = bi
	goto bU
ag:
	bo = bl
	bp = bm
	goto ah
bW:
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = bn
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cD
	goto bZ
b0:
	dP = bn
	goto b1
ai:
	bM = bp
	cF = bo
	goto aj
b3:
	if w != bq {
		goto dc
	}
	dR = bq
	dS = bL
dd:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	b2 = dR
	b3 = dS
	goto b4
dc:
	cE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cE != 0 {
		goto de
	}
df:
	if br != 0 {
		goto dg
	}
dh:
	if w == bL {
		goto di
	}
	dQ = bL
dj:
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	dR = w
	dS = dQ
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(cE)+16)) = br
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cE
	goto dh
di:
	dQ = br
	goto dj
b5:
	Fn15841(m, z, 8982751, 1540)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto e
b6:
	cG = bM
	cH = F
dk:
	fT = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = fT
	dT = cH + 4
	dU = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	if dU != 0 {
		cG = dU
		cH = dT
		goto dk
	}
	dV = dT
	goto b7
b9:
	dZ = 0
	goto ca
cb:
	d1 = 0
	goto cc
cd:
	d2 = 0
	goto ce
cf:
	d3 = 0
	goto cg
ck:
	Fn15841(m, F, 8982751, 1564)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto cl
al:
	Fn15841(m, z, 8982751, 1567)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto e
dl:
	Fn15841(m, F, 8982751, 1564)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto al
ci:
	fZ = Fn13438(m, 9080352, b+12, b+8, F, l5)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ == 0 {
		goto dl
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+7)))
	if f1 == 58 {
		goto dm
	}
	d9 = A + 7
dn:
	cK = d9
	goto cj
dm:
	d9 = A + 8
	goto dn
cm:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 9046
	goto cn
co:
	if l1 == 0 {
		goto do
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = ga
dp:
	if 0 < ea {
		goto dq
	}
dr:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ej != 0 {
		goto ds
	}
dt:
	Fn15841(m, z, 8982751, 1623)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	bu = Fn16443(m, C)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if bu != 0 {
		goto du
	}
	em = 0
dv:
	if em == 0 {
		goto s
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn16448(m, gB)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	bv = C
	goto c
s:
	Fn16448(m, C)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto e
do:
	ea = -1
	goto dp
dq:
	x = 0
dw:
	b6 = 0
	if l1 == b6 {
		bt = b6
		goto t
	}
	if x < 0 {
		bt = b6
		goto t
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gb <= x {
		bt = b6
		goto t
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc+x<<2)))
	bt = gd
t:
	ge = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if ge&ci == 0 {
		goto dx
	}
dy:
	if l1 == 0 {
		goto u
	}
	if x < 0 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b7 <= x {
		goto u
	}
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = gi + x<<2
	if b7-1 != x {
		goto dz
	}
	ee = b7
	ef = x
dA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ef
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(gj != 0) | base.B2i32(ee < 3)
u:
	eg = x - 1
dB:
	eh = eg + 1
	if l1 == 0 {
		goto dC
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = gn
dD:
	if eh < ei {
		x = eh
		goto dw
	}
	goto dr
dE:
	gk = Fn16457(m, C, bt)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk != 0 {
		eg = x
		goto dB
	}
	Fn15841(m, z, 8982751, 1597)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto s
dx:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+52)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg<<3)+uint32(_consts[84])))
	if gf&gh == 0 {
		goto dE
	}
	goto dy
dz:
	ec = (b7 + (x ^ -1)) << 2
	if ec != 0 {
		goto dF
	}
dG:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = ed
	ef = ed - 1
	goto dA
dF:
	base.MemoryCopy(m, eb, eb+4, ec)
	goto dG
dC:
	ei = -1
	goto dD
dH:
	Fn15841(m, z, 8982751, 1614)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto s
ds:
	b8 = ej
dI:
	gp = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if gp != 0 {
		goto dJ
	}
dK:
	ek = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if ek != 0 {
		b8 = ek
		goto dI
	}
	goto dt
dJ:
	gq = *(*int32)(unsafe.Add(a, uint32(b8)))
	gr = Fn16457(m, C, gq)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr == 0 {
		goto dH
	}
	goto dK
du:
	gv = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn16448(m, gv)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bu
	el = 9048
	gx = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if gx == el {
		goto an
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gy < 2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
an:
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = el
	gz = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn16464(m, gz)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	em = 1
	goto dv
}
func Fn17520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.M
	var dN, dO, dP, dQ, dR, j, dx, n, o, p, aq, bu, bv, k, l, d int32
	var q, bw, r, bx, by, bz, bA, bB, bC, bD, bE, bF, ar, c, s, t int32
	var bG, as, bH, at, bI, bJ, bK, bL, bM, dy, bN, u, v, w, x, y int32
	var z, bO, au, bP, av, bQ, dz, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, aw, bR, al, am, an int32
	var ao, bS, bT, dA, dB, ap, bU, ax, a, f, bV, b, ay, az, bW, aA int32
	var bX, bY, aB, aC, bZ, b0, aD, aE, b1, aF, b2, b3, aG, aH, b4, b5 int32
	var aI, aJ, b6, aK, b7, b8, aL, aM, b9, ca, aN, aO, aP, cb, cc, cd int32
	var ce, cf, cg, g, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, aQ, aR, cR, aS, h, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, cS, bt, cT, cU, i, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dC, dp, dD, dq, dr, ds, dE, dF, dt, du, dG, dH int32
	var dv, dw, dI, dJ, dK, dL, dM int32
	dN = *(*int32)(unsafe.Add(e, uint32(l0)+16))
	dO = *(*int32)(unsafe.Add(e, uint32(l0)+12))
	dP = *(*int32)(unsafe.Add(e, uint32(l0)+8))
	dQ = *(*int32)(unsafe.Add(e, uint32(l0)+4))
	dR = *(*int32)(unsafe.Add(e, uint32(l0)))
	j = l1
	dx = l2
	n = dP
	o = dO
	p = dR
	aq = dQ
	bu = dN
	for {
		bv = *(*int32)(unsafe.Add(e, uint32(j+60)))
		k = 16
		l = -16711936
		d = 8
		q = int32(uint32((bv^base.I32_rotr(bv, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bv, d)
		bw = *(*int32)(unsafe.Add(e, uint32(j+52)))
		r = int32(uint32((bw^base.I32_rotr(bw, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bw, d)
		bx = *(*int32)(unsafe.Add(e, uint32(j+28)))
		by = int32(uint32((bx^base.I32_rotr(bx, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bx, d)
		bz = *(*int32)(unsafe.Add(e, uint32(j+20)))
		bA = int32(uint32((bz^base.I32_rotr(bz, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bz, d)
		bB = *(*int32)(unsafe.Add(e, uint32(j+k)))
		bC = int32(uint32((bB^base.I32_rotr(bB, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bB, d)
		bD = *(*int32)(unsafe.Add(e, uint32(j+d)))
		bE = int32(uint32((bD^base.I32_rotr(bD, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bD, d)
		bF = *(*int32)(unsafe.Add(e, uint32(j+40)))
		ar = int32(uint32((bF^base.I32_rotr(bF, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bF, d)
		c = 1
		s = base.I32_rotl(bC^bE^ar^q, c)
		t = base.I32_rotl(by^bA^r^s, c)
		bG = *(*int32)(unsafe.Add(e, uint32(j+48)))
		as = int32(uint32((bG^base.I32_rotr(bG, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bG, d)
		bH = *(*int32)(unsafe.Add(e, uint32(j+36)))
		at = int32(uint32((bH^base.I32_rotr(bH, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bH, d)
		bI = *(*int32)(unsafe.Add(e, uint32(j+24)))
		bJ = int32(uint32((bI^base.I32_rotr(bI, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bI, d)
		bK = *(*int32)(unsafe.Add(e, uint32(j+12)))
		bL = int32(uint32((bK^base.I32_rotr(bK, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bK, d)
		bM = *(*int32)(unsafe.Add(e, uint32(j+4)))
		dy = int32(uint32((bM^base.I32_rotr(bM, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bM, d)
		bN = *(*int32)(unsafe.Add(e, uint32(j+56)))
		u = int32(uint32((bN^base.I32_rotr(bN, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bN, d)
		v = base.I32_rotl(bL^dy^at^u, c)
		w = base.I32_rotl(bJ^bC^as^v, c)
		x = base.I32_rotl(at^by^q^w, c)
		y = base.I32_rotl(as^ar^s^x, c)
		z = base.I32_rotl(q^r^t^y, c)
		bO = *(*int32)(unsafe.Add(e, uint32(j+44)))
		au = int32(uint32((bO^base.I32_rotr(bO, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bO, d)
		bP = *(*int32)(unsafe.Add(e, uint32(j+32)))
		av = int32(uint32((bP^base.I32_rotr(bP, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bP, d)
		bQ = *(*int32)(unsafe.Add(e, uint32(j)))
		dz = int32(uint32((bQ^base.I32_rotr(bQ, k))&l)>>(uint(d)%32)) ^ base.I32_rotr(bQ, d)
		A = base.I32_rotl(bE^dz^av^r, c)
		B = base.I32_rotl(A^(bA^bL^au), c)
		C = base.I32_rotl(av^bJ^u^B, c)
		D = base.I32_rotl(au^at^v^C, c)
		E = base.I32_rotl(D^(u^as^w), c)
		F = base.I32_rotl(E^(q^v^x), c)
		G = base.I32_rotl(s^w^y^F, c)
		H = base.I32_rotl(G^(t^x^z), c)
		I = base.I32_rotl(ar^av^A^t, c)
		J = base.I32_rotl(I^(r^au^B), c)
		K = base.I32_rotl(J^(u^A^C), c)
		L = base.I32_rotl(K^(v^B^D), c)
		N = base.I32_rotl(L^(w^C^E), c)
		O = base.I32_rotl(N^(x^D^F), c)
		P = base.I32_rotl(O^(y^E^G), c)
		Q = base.I32_rotl(z^F^H^P, c)
		R = base.I32_rotl(s^A^I^z, c)
		S = base.I32_rotl(R^(t^B^J), c)
		T = base.I32_rotl(y^I^R^H, c)
		U = base.I32_rotl(S^(z^J)^T, c)
		V = base.I32_rotl(G^R^T^Q, c)
		W = base.I32_rotl(V^(H^S^U), c)
		X = base.I32_rotl(C^I^K^S, c)
		Y = base.I32_rotl(X^(D^J^L), c)
		Z = base.I32_rotl(Y^(E^K^N), c)
		aa = base.I32_rotl(Z^(F^L^O), c)
		ab = base.I32_rotl(aa^(G^N^P), c)
		ac = base.I32_rotl(ab^(H^O^Q), c)
		ad = base.I32_rotl(ac^(P^T^V), c)
		ae = base.I32_rotl(Q^U^W^ad, c)
		af = base.I32_rotl(K^R^X^U, c)
		ag = base.I32_rotl(af^(L^S^Y), c)
		ah = base.I32_rotl(ag^(N^X^Z), c)
		ai = base.I32_rotl(ah^(O^Y^aa), c)
		aj = base.I32_rotl(ai^(P^Z^ab), c)
		ak = base.I32_rotl(aj^(Q^aa^ac), c)
		aw = base.I32_rotl(V^ab^ad^ak, c)
		bR = base.I32_rotl(aw^(W^ac^ae), c)
		al = base.I32_rotl(T^X^af^W, c)
		am = base.I32_rotl(al^(U^Y^ag), c)
		an = base.I32_rotl(am^(Z^af^ah), c)
		ao = base.I32_rotl(an^(aa^ag^ai), c)
		bS = base.I32_rotl(ao^(ab^ah^aj), c)
		bT = base.I32_rotl(bS^(ac^ai^ak), c)
		dA = base.I32_rotl(bT^(ad^aj^aw), c)
		dB = base.I32_rotl(ae^ak^bR^dA, c)
		ap = base.I32_rotl(V^af^al^ae, c)
		bU = base.I32_rotl(ap^(ad^al)^bR, c)
		ax = base.I32_rotl(W^ag^am^ap, c)
		a = 5
		f = 1518500249
		bV = bu + base.I32_rotl(p, a) + ((n^o)&aq ^ o) + dz + f
		b = 30
		ay = base.I32_rotl(bV, b)
		az = base.I32_rotl(aq, b)
		bW = o + ((az^n)&p ^ n) + dy + base.I32_rotl(bV, a) + f
		aA = base.I32_rotl(p, b)
		bX = n + (bV&(az^aA) ^ az) + bE + base.I32_rotl(bW, a) + f
		bY = az + (bW&(ay^aA) ^ aA) + bL + base.I32_rotl(bX, a) + f
		aB = base.I32_rotl(bX, b)
		aC = base.I32_rotl(bW, b)
		bZ = aA + (bX&(ay^aC) ^ ay) + bC + base.I32_rotl(bY, a) + f
		b0 = bA + (ay + (bY&(aB^aC) ^ aC)) + base.I32_rotl(bZ, a) + f
		aD = base.I32_rotl(b0, b)
		aE = base.I32_rotl(bY, b)
		b1 = aC + (bZ&(aB^aE) ^ aB) + bJ + base.I32_rotl(b0, a) + f
		aF = base.I32_rotl(bZ, b)
		b2 = aB + (b0&(aE^aF) ^ aE) + by + base.I32_rotl(b1, a) + f
		b3 = aE + (b1&(aD^aF) ^ aF) + av + base.I32_rotl(b2, a) + f
		aG = base.I32_rotl(b2, b)
		aH = base.I32_rotl(b1, b)
		b4 = aF + (b2&(aH^aD) ^ aD) + at + base.I32_rotl(b3, a) + f
		b5 = ar + (aD + (b3&(aG^aH) ^ aH)) + base.I32_rotl(b4, a) + f
		aI = base.I32_rotl(b5, b)
		aJ = base.I32_rotl(b3, b)
		b6 = aH + (b4&(aJ^aG) ^ aG) + au + base.I32_rotl(b5, a) + f
		aK = base.I32_rotl(b4, b)
		b7 = aG + (b5&(aJ^aK) ^ aJ) + as + base.I32_rotl(b6, a) + f
		b8 = aJ + (b6&(aI^aK) ^ aK) + r + base.I32_rotl(b7, a) + f
		aL = base.I32_rotl(b7, b)
		aM = base.I32_rotl(b6, b)
		b9 = aK + (b7&(aI^aM) ^ aI) + u + base.I32_rotl(b8, a) + f
		ca = q + (aI + (b8&(aL^aM) ^ aM)) + base.I32_rotl(b9, a) + f
		aN = base.I32_rotl(ca, b)
		aO = base.I32_rotl(b9, b)
		aP = base.I32_rotl(b8, b)
		cb = A + aM + (b9&(aL^aP) ^ aL) + base.I32_rotl(ca, a) + f
		cc = aL + v + (ca&(aO^aP) ^ aP) + base.I32_rotl(cb, a) + f
		cd = base.I32_rotl(cc, b)
		ce = base.I32_rotl(cb, b)
		cf = s + aP + (cb&(aN^aO) ^ aO) + base.I32_rotl(cc, a) + f
		cg = aO + B + (cc&(aN^ce) ^ aN) + base.I32_rotl(cf, a) + f
		g = 1859775393
		ch = w + aN + (cd ^ ce ^ cf) + base.I32_rotl(cg, a) + g
		ci = base.I32_rotl(ch, b)
		cj = base.I32_rotl(cg, b)
		ck = base.I32_rotl(cf, b)
		cl = t + ce + (ck ^ cd ^ cg) + base.I32_rotl(ch, a) + g
		cm = cd + C + (cj ^ ck ^ ch) + base.I32_rotl(cl, a) + g
		cn = base.I32_rotl(cm, b)
		co = base.I32_rotl(cl, b)
		cp = ck + x + (ci ^ cj ^ cl) + base.I32_rotl(cm, a) + g
		cq = cj + I + (ci ^ co ^ cm) + base.I32_rotl(cp, a) + g
		cr = D + ci + (cn ^ co ^ cp) + base.I32_rotl(cq, a) + g
		cs = base.I32_rotl(cr, b)
		ct = base.I32_rotl(cq, b)
		cu = base.I32_rotl(cp, b)
		cv = co + y + (cu ^ cn ^ cq) + base.I32_rotl(cr, a) + g
		cw = cn + J + (ct ^ cu ^ cr) + base.I32_rotl(cv, a) + g
		cx = base.I32_rotl(cw, b)
		cy = base.I32_rotl(cv, b)
		cz = cu + E + (cs ^ ct ^ cv) + base.I32_rotl(cw, a) + g
		cA = ct + z + (cs ^ cy ^ cw) + base.I32_rotl(cz, a) + g
		cB = K + cs + (cx ^ cy ^ cz) + base.I32_rotl(cA, a) + g
		cC = base.I32_rotl(cB, b)
		cD = base.I32_rotl(cA, b)
		cE = base.I32_rotl(cz, b)
		cF = cy + F + (cE ^ cx ^ cA) + base.I32_rotl(cB, a) + g
		cG = cx + R + (cD ^ cE ^ cB) + base.I32_rotl(cF, a) + g
		cH = base.I32_rotl(cG, b)
		cI = base.I32_rotl(cF, b)
		cJ = cE + L + (cC ^ cD ^ cF) + base.I32_rotl(cG, a) + g
		cK = cD + G + (cC ^ cI ^ cG) + base.I32_rotl(cJ, a) + g
		cL = S + cC + (cH ^ cI ^ cJ) + base.I32_rotl(cK, a) + g
		cM = base.I32_rotl(cL, b)
		cN = base.I32_rotl(cJ, b)
		cO = cI + N + (cN ^ cH ^ cK) + base.I32_rotl(cL, a) + g
		cP = base.I32_rotl(cK, b)
		cQ = cH + H + (cN ^ cP ^ cL) + base.I32_rotl(cO, a) + g
		aQ = X + cN + (cO ^ (cM ^ cP)) + base.I32_rotl(cQ, a) + g
		aR = base.I32_rotl(cQ, b)
		cR = base.I32_rotl(cO, b)
		aS = cP + O + (cM ^ cR ^ cQ) + base.I32_rotl(aQ, a) + g
		h = 1894007588
		aT = T + cM + ((aQ|aR)&cR | aQ&aR) + base.I32_rotl(aS, a) - h
		aU = base.I32_rotl(aT, b)
		aV = base.I32_rotl(aQ, b)
		aW = cR + Y + ((aV|aS)&aR | aV&aS) + base.I32_rotl(aT, a) - h
		aX = base.I32_rotl(aS, b)
		aY = aR + P + ((aX|aT)&aV | aX&aT) + base.I32_rotl(aW, a) - h
		aZ = U + aV + ((aW|aU)&aX | aU&aW) + base.I32_rotl(aY, a) - h
		a0 = base.I32_rotl(aY, b)
		a1 = base.I32_rotl(aW, b)
		a2 = aX + Z + ((aY|a1)&aU | aY&a1) + base.I32_rotl(aZ, a) - h
		a3 = Q + aU + ((aZ|a0)&a1 | aZ&a0) + base.I32_rotl(a2, a) - h
		a4 = base.I32_rotl(a3, b)
		a5 = base.I32_rotl(aZ, b)
		a6 = a1 + af + ((a2|a5)&a0 | a2&a5) + base.I32_rotl(a3, a) - h
		a7 = base.I32_rotl(a2, b)
		a8 = a0 + aa + ((a7|a3)&a5 | a7&a3) + base.I32_rotl(a6, a) - h
		a9 = V + a5 + ((a6|a4)&a7 | a4&a6) + base.I32_rotl(a8, a) - h
		ba = base.I32_rotl(a8, b)
		bb = base.I32_rotl(a6, b)
		bc = a7 + ag + ((a8|bb)&a4 | a8&bb) + base.I32_rotl(a9, a) - h
		bd = ab + a4 + ((a9|ba)&bb | a9&ba) + base.I32_rotl(bc, a) - h
		be = base.I32_rotl(bd, b)
		bf = base.I32_rotl(a9, b)
		bg = bb + W + ((bc|bf)&ba | bc&bf) + base.I32_rotl(bd, a) - h
		bh = base.I32_rotl(bc, b)
		bi = ba + ah + ((bh|bd)&bf | bh&bd) + base.I32_rotl(bg, a) - h
		bj = ac + bf + ((bg|be)&bh | be&bg) + base.I32_rotl(bi, a) - h
		bk = base.I32_rotl(bi, b)
		bl = base.I32_rotl(bg, b)
		bm = bh + al + ((bi|bl)&be | bi&bl) + base.I32_rotl(bj, a) - h
		bn = ai + be + ((bj|bk)&bl | bj&bk) + base.I32_rotl(bm, a) - h
		bo = base.I32_rotl(bn, b)
		bp = base.I32_rotl(bj, b)
		bq = base.I32_rotl(bm, b)
		br = bl + ad + ((bm|bp)&bk | bm&bp) + base.I32_rotl(bn, a) - h
		bs = bk + am + (bp&(bn|bq) | bn&bq) + base.I32_rotl(br, a) - h
		cS = base.I32_rotl(bs, b)
		bt = base.I32_rotl(br, b)
		cT = bp + aj + ((br|bo)&bq | br&bo) + base.I32_rotl(bs, a) - h
		cU = bq + ae + ((bs|bt)&bo | bs&bt) + base.I32_rotl(cT, a) - h
		i = 899497514
		cV = an + bo + (cS ^ bt ^ cT) + base.I32_rotl(cU, a) - i
		cW = base.I32_rotl(cV, b)
		cX = base.I32_rotl(cU, b)
		cY = base.I32_rotl(cT, b)
		cZ = bt + ak + (cY ^ cS ^ cU) + base.I32_rotl(cV, a) - i
		c0 = cS + ap + (cX ^ cY ^ cV) + base.I32_rotl(cZ, a) - i
		c1 = base.I32_rotl(c0, b)
		c2 = base.I32_rotl(cZ, b)
		c3 = cY + ao + (cW ^ cX ^ cZ) + base.I32_rotl(c0, a) - i
		c4 = cX + aw + (cW ^ c2 ^ c0) + base.I32_rotl(c3, a) - i
		c5 = ax + cW + (c1 ^ c2 ^ c3) + base.I32_rotl(c4, a) - i
		c6 = base.I32_rotl(c5, b)
		c7 = base.I32_rotl(c4, b)
		c8 = base.I32_rotl(c3, b)
		c9 = c2 + bS + (c8 ^ c1 ^ c4) + base.I32_rotl(c5, a) - i
		da = c1 + bR + (c7 ^ c8 ^ c5) + base.I32_rotl(c9, a) - i
		db = base.I32_rotl(da, b)
		dc = base.I32_rotl(c9, b)
		dd = base.I32_rotl(ah^al^an^ax, c)
		de = dd + c8 + (c6 ^ c7 ^ c9) + base.I32_rotl(da, a) - i
		df = c7 + bT + (c6 ^ dc ^ da) + base.I32_rotl(de, a) - i
		dg = bU + c6 + (db ^ dc ^ de) + base.I32_rotl(df, a) - i
		dh = base.I32_rotl(dg, b)
		di = base.I32_rotl(df, b)
		dj = base.I32_rotl(de, b)
		dk = base.I32_rotl(ai^am^ao^dd, c)
		dl = dk + dc + (dj ^ db ^ df) + base.I32_rotl(dg, a) - i
		dm = db + dA + (di ^ dj ^ dg) + base.I32_rotl(dl, a) - i
		dn = base.I32_rotl(dm, b)
		do = base.I32_rotl(dl, b)
		dC = base.I32_rotl(ae^am^ax^bU, c)
		dp = dC + dj + (dh ^ di ^ dl) + base.I32_rotl(dm, a) - i
		dD = base.I32_rotl(aj^an^bS^dk, c)
		dq = dD + di + (dh ^ do ^ dm) + base.I32_rotl(dp, a) - i
		dr = dB + dh + (dn ^ do ^ dp) + base.I32_rotl(dq, a) - i
		ds = base.I32_rotl(dr, b)
		dE = ds + bu
		*(*int32)(unsafe.Add(e, uint32(l0)+16)) = dE
		dF = base.I32_rotl(an^ap^dd^dC, c)
		dt = base.I32_rotl(dp, b)
		du = dF + do + (dt ^ dn ^ dq) + base.I32_rotl(dr, a) - i
		dG = base.I32_rotl(du, b)
		dH = dG + o
		*(*int32)(unsafe.Add(e, uint32(l0)+12)) = dH
		dv = base.I32_rotl(dq, b)
		dw = base.I32_rotl(ak^ao^bT^dD, c) + dn + (dv ^ dt ^ dr) + base.I32_rotl(du, a) - i
		dI = base.I32_rotl(dw, b) + n
		*(*int32)(unsafe.Add(e, uint32(l0)+8)) = dI
		dJ = base.I32_rotl(ap^aw^bU^dB, c) + dt + (dv ^ ds ^ du) + base.I32_rotl(dw, a) - i
		dK = dJ + aq
		*(*int32)(unsafe.Add(e, uint32(l0)+4)) = dK
		dL = p + base.I32_rotl(ao^ax^dk^dF, c) + dv + (ds ^ dG ^ dw) + base.I32_rotl(dJ, a) - i
		*(*int32)(unsafe.Add(e, uint32(l0))) = dL
		dM = dx - c
		if dM != 0 {
			j = j - -64
			dx = dM
			n = dI
			o = dH
			p = dL
			aq = dK
			bu = dE
			continue
		}
		break
		break
	}
	return
}
func Fn20373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, eE, O, d, b, e, P, eF, n, aS, eG, eH, r, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, aj, eQ, eR, ce, cf, Q, eS, ak, al, eT, eU int32
	var eV, aT, f, j, cg, eW, eX, am, ch, ci, eY, eZ, e0, e1, e2, e3 int32
	var cj, ck, cl, e4, e5, e6, e7, R, aU, an, e8, cm, cn, co, ao, aV int32
	var cp, e9, S, T, fa, fb, fc, fd, fe, ff, fg, fh, fi, D, fj, cq int32
	var cr, U, aW, aX, ap, E, aq, cs, fk, aY, h, k, ct, fl, fm, ar int32
	var cu, cv, fn, fo, fp, fq, fr, fs, cw, cx, cy, ft, fu, fv, fw, V int32
	var aZ, as, fx, cz, cA, cB, fy, fz, fA, fB, fC, fD, fE, cC, fF, fG int32
	var fH, fI, W, cD, cE, fJ, fK, fL, a0, cF, fM, a1, a2, cG, fN, a3 int32
	var a4, fO, fP, at, B, fQ, a5, cH, a6, fR, X, fS, fT, F, a7, fU int32
	var a8, a9, cI, fV, cJ, cK, cL, ba, bb, fW, bc, cM, bd, be, cN, fX int32
	var bf, au, cO, bg, cP, fY, fZ, bh, f0, f1, f2, f3, cQ, f4, f5, cR int32
	var cS, bi, G, bj, Y, cT, bk, cU, cV, av, aw, cW, cX, f6, cY, f7 int32
	var f8, ax, ay, f9, ga, cZ, gb, az, bl, c0, c1, c2, gc, c3, aA, c4 int32
	var gd, ge, c5, c6, c7, gf, gg, gh, gi, gj, c8, gk, g, l, c9, gl int32
	var gm, aB, da, db, gn, gp, gq, gr, gs, gt, dc, dd, de, gu, gv, gw int32
	var gx, Z, bm, aC, gy, df, dg, dh, gz, aa, gA, gB, H, bn, gC, bo int32
	var bp, di, gD, dj, dk, dl, bq, br, gE, bs, dm, bt, bu, dn, gF, bv int32
	var gG, gH, gI, bw, do, bx, u, gJ, gK, dp, by, dq, dr, gL, gM, ds int32
	var gN, bz, bA, bB, bC, bD, gO, bE, bF, gP, gQ, gR, gS, gT, gU, dt int32
	var du, bG, aD, dv, dw, dx, gV, gW, aE, dy, dz, gX, gY, bH, dA, dB int32
	var gZ, g0, dC, bI, dD, dE, g1, g2, w, dF, ab, x, bJ, bK, ac, aF int32
	var aG, g3, dG, dH, dI, g4, bL, dJ, bM, dK, s, bN, dL, aH, g5, g6 int32
	var I, dM, dN, dO, bO, dP, g7, dQ, ad, aI, g8, dR, g9, dS, dT, bP int32
	var J, bQ, ae, dU, bR, dV, dW, aJ, aK, dX, dY, ha, dZ, hb, hc, hd int32
	var d0, d1, bS, K, bT, af, d2, bU, d3, d4, aL, aM, d5, d6, he, d7 int32
	var hf, hg, hh, hi, hj, d8, d9, C, y, ea, hk, ag, bV, eb, hl, ec int32
	var hm, ed, ee, hn, o, z, v, bW, ef, ho, hp, hq, hr, hs, ht, hu int32
	var hv, eg, hw, hx, hy, hz, hA, eh, hB, hC, ei, hD, ej, ek, hE, hF int32
	var hG, hH, hI, p, bX, hJ, hK, hL, t, hM, hN, hO, hP, hQ, hR, hS int32
	var hT, aN, hU, el, bY, hV, hW, em, en, bZ, hX, L, eo, b0, hY, ah int32
	var hZ, h0, N, b1, h1, b2, b3, ep, h2, eq, er, es, b4, b5, h3, b6 int32
	var et, b7, b8, eu, h4, b9, aO, ev, ca, ew, h5, h6, h7, cb, ex, cc int32
	var h8, cd, ey, i, ez, h9, ia, ai, ib, ic, id, ie, eA, ig, q, c int32
	var eB int32
	var ih, eC, aP, aQ, ii, eD, aR int64
	_, _, _, _, _ = fS, f1, gA, hZ, ic
	A = 0
	eE = m.G0
	O = eE - 16
	m.G0 = O
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = l1
F:
	e = b + d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch P {
	case 0:
		goto ad
	default:
	case 9, 10, 13, 32:
		goto ae
	case 11, 12, 47, 194, 225, 226, 227, 239:
		goto af
	case 34:
		d8 = P
		goto G
	case 39:
		goto ag
	case 43:
		goto ah
	case 44:
		goto ai
	case 45, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		bw = P
		goto H
	case 46:
		goto aj
	case 58:
		goto ak
	case 91:
		goto al
	case 93:
		goto am
	case 102:
		goto an
	case 110:
		goto ao
	case 116:
		goto ap
	case 123:
		goto aq
	case 125:
		goto ar
	}
I:
	ax = A
as:
	ay = ax << 4
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[85]))))
	if f9 != P {
		goto at
	}
au:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ay)+uint32(_consts[86]))))
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[87])))
	az = gb
	bl = e
	c0 = cZ + 1
av:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if c1 != 0 {
		goto aw
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[88]))))
	c5 = 0
	c6 = ge
ax:
	if c5 != c6&255 {
		goto s
	}
ay:
	c7 = b + cZ
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(d+c7))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[89]))))
	if gg&6 != 0 {
		goto s
	}
	if uint32(ax) <= 1 {
		goto az
	}
	Fn20398(m, l0, 0)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto b
	}
aA:
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(gj)
	c = c7
a:
	m.G0 = O + 16
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	c = -1
	goto a
m:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = Fn20397(m, l0, bX, ib-bY)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto b
	}
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	eA = 1
	ig = ie - eA
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(ig)
	c = ai + eA
	goto a
aB:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h9 == bY {
		ai = ez
		goto m
	}
	ia = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(ia)
	ai = ez
	goto m
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ey
	c = -1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	c = -1
	goto a
al:
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = hI - b
	eD = base.I64_extend_i32_u(p)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint64(ii) < uint64(eD+base.I64_extend_i32_u(bX)+9) {
		goto aD
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = hL + bX
	if uint32(p) <= 11 {
		goto aE
	}
	if uint32(p) <= 255 {
		goto aF
	}
	if uint32(p) <= 65535 {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(p)
	hQ = 235
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(hQ)
	hR = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(hR)
	hS = int32(uint32(p) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(hS)
	hT = int32(uint32(p) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(hT)
	aN = 5
t:
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = aN + hU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = el
	bY = el
aH:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if hV != 0 {
		c = -1
		goto a
	}
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	em = hW + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(em)
	if 1000 < uint32(em&65535) {
		q = b
		goto g
	}
	en = b + 1
	bZ = Fn20373(m, l0, en)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto b
	}
	if 0 < bZ {
		goto aI
	}
	cd = bZ
	ey = en
aJ:
	switch cd + 3 {
	case 0:
		goto aB
	default:
		goto aC
	case 2:
		c = cd
		goto a
	}
G:
	d9 = b + 1
	C = d9
	y = 7
p:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(C+d))))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[90]))))
	if hk == 0 {
		o = C
		z = ea
		goto u
	}
	ag = C + 1
aK:
	bV = ag + d
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[90]))))
	if hl == 0 {
		o = ag
		z = eb
		goto u
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bV+1))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[90]))))
	if hm == 0 {
		goto aL
	}
	ed = ag + 3
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bV+2))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[90]))))
	if hn != 0 {
		ag = ed
		goto aK
	}
	o = ed - 1
	z = ee
u:
	if z != d8&255 {
		goto aM
	}
	Fn20390(m, l0, y&255, base.I64_extend_i32_u(o+(b^-1)), d+d9)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto b
	}
	c = o + 1
	goto a
ag:
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hi)
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d8 = hj
	goto G
ap:
	d0 = 8779819
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d1 == 0 {
		goto aN
	}
	bS = e + 1
	K = d0
	bT = 3
	af = d1
aO:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if af != d2 {
		aL = K
		aM = af
		goto v
	}
	if d2 == 0 {
		aL = K
		aM = af
		goto v
	}
	if bT == 0 {
		aL = K
		aM = af
		goto v
	}
	bU = 1
	d3 = K + bU
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if d4 != 0 {
		bS = bS + bU
		K = d3
		bT = bT - bU
		af = d4
		goto aO
	}
	aL = d3
	aM = 0
v:
	d5 = aL
	d6 = aM
aP:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if d6-he != 0 {
		q = b
		goto g
	}
	d7 = b + 4
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(d+d7))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[89]))))
	if hg&6 != 0 {
		q = b
		goto g
	}
	Fn20398(m, l0, 1)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	c = d7
	goto a
an:
	dS = 8799752
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dT == 0 {
		goto aQ
	}
	bP = e + 1
	J = dS
	bQ = 4
	ae = dT
aR:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ae != dU {
		aJ = J
		aK = ae
		goto w
	}
	if dU == 0 {
		aJ = J
		aK = ae
		goto w
	}
	if bQ == 0 {
		aJ = J
		aK = ae
		goto w
	}
	bR = 1
	dV = J + bR
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if dW != 0 {
		bP = bP + bR
		J = dV
		bQ = bQ - bR
		ae = dW
		goto aR
	}
	aJ = dV
	aK = 0
w:
	dX = aJ
	dY = aK
aS:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if dY-ha != 0 {
		q = b
		goto g
	}
	dZ = b + 5
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d+dZ))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[89]))))
	if hc&6 != 0 {
		q = b
		goto g
	}
	Fn20398(m, l0, 2)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto b
	}
	c = dZ
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = do
	c = -1
	goto a
q:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dR = b + base.B2i32(g8 == 43)
	Fn20390(m, l0, (aI+3)&255, base.I64_extend_i32_u(ad-dR), dR+d)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto b
	}
	c = ad
	goto a
l:
	dF = b
	ab = w
aT:
	x = dF - 2
aU:
	bJ = x + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+d+3))))
	if 245 < uint32((bK-58)&255) {
		x = bJ
		goto aU
	}
	if bK&255 != 46 {
		goto aV
	}
	if ab&2 == 0 {
		dF = x + 3
		ab = w | 2
		goto aT
	}
	i = x + 3
	goto f
aW:
	if u != 48 {
		w = A
		goto l
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if 246 <= uint32((dB-58)&255) {
		goto J
	}
	if dB|32 != 120 {
		w = A
		goto l
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[89]))))
	if g0&8 == 0 {
		w = A
		goto l
	}
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(dC)
	bI = b + 3
aX:
	dD = 1
	dE = bI + dD
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bI+d+dD))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[89]))))
	if g2&8 != 0 {
		bI = dE
		goto aX
	}
	ad = dE
	aI = dC
	goto q
aY:
	if base.B2i32(u != 105)&base.B2i32(u != 73) != 0 {
		q = b
		goto g
	}
	if u&223 != 73 {
		goto aZ
	}
	bz = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	if bA == bz {
		goto a0
	}
	if bA&223 != 78 {
		goto a1
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+2)))
	if bB == 0 {
		goto a2
	}
	if bB&223 == 70 {
		goto a3
	}
	bC = bB + 23762144
	bD = 8769106
K:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bE = gO
	bF = bD
L:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[88]))))
	if bE != gQ {
		q = b
		goto g
	}
a3:
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(gR)
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gS == 45 {
		goto a4
	}
	Fn20390(m, l0, 5, 5, 9158428)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto b
	}
a5:
	dt = 4
	du = e + dt
	if du == 0 {
		goto a6
	}
	bG = du
	aD = 8393375
	dv = 6
a7:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dw == 0 {
		goto a8
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[88]))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[88]))))
	if dx != gW {
		dz = dx
		goto M
	}
	aE = 1
	dy = dv - aE
	if uint32(aE) < uint32(dy) {
		bG = bG + aE
		aD = aD + aE
		dv = dy
		goto a7
	}
	bH = 0
N:
	if bH != 0 {
		goto a9
	}
	dA = 9
ba:
	c = dA + b
	goto a
O:
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(gN)
	w = ds
	goto l
H:
	if 48 < base.I32_extend8_s(bw) {
		w = A
		goto l
	}
	do = b + 1
	bx = d + do
	u = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if bw&255 == 48 {
		goto bb
	}
	if 245 < uint32((u-58)&255) {
		goto aW
	}
	if u != 46 {
		goto aY
	}
	ds = 1
	goto O
ah:
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bw = gI
	goto H
aj:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if uint32((gG-58)&255) <= 245 {
		q = b
		goto g
	}
	ds = 3
	goto O
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	c = -2
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	c = -3
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	c = -4
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	c = -5
	goto a
ae:
	aa = e + 1
	gA = 23768800
	gB = m.G0
	H = gB - 32
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(H))) = aQ
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if bn == 0 {
		goto bc
	}
	gC = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if gC != 0 {
		goto bd
	}
	bu = 0
be:
	dn = bu + 1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aa+bu))))
	if gF == bn {
		bu = dn
		goto be
	}
	bv = dn - 1
P:
	b = bv + b + 1
	goto F
af:
	g = 0
i:
	l = e + g
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch c9 - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto bf
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto c
	case 38:
		goto bg
	default:
	}
	switch c9 - 194 {
	case 0:
		goto bh
	default:
	case 31:
		goto bi
	case 32:
		goto bj
	case 33:
		goto bk
	case 45:
		goto bl
	}
c:
	if g == 0 {
		q = b
		goto g
	}
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(gz)
	b = b + g
	goto F
bm:
	Fn20398(m, l0, 0)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto b
	}
	c = cY
	goto a
ao:
	cR = 8710061
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cS == 0 {
		goto bn
	}
	bi = e + 1
	G = cR
	bj = 3
	Y = cS
bo:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Y != cT {
		av = G
		aw = Y
		goto x
	}
	if cT == 0 {
		av = G
		aw = Y
		goto x
	}
	if bj == 0 {
		av = G
		aw = Y
		goto x
	}
	bk = 1
	cU = G + bk
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cV != 0 {
		bi = bi + bk
		G = cU
		bj = bj - bk
		Y = cV
		goto bo
	}
	av = cU
	aw = 0
x:
	cW = av
	cX = aw
bp:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if cX-f6 != 0 {
		goto I
	}
	cY = b + 4
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+cY))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[89]))))
	if f8&6 == 0 {
		goto bm
	}
	goto I
ad:
	c = 0
	goto a
aq:
	ih = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = eF - b
	eC = base.I64_extend_i32_u(n)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint64(ih) < uint64(eC+base.I64_extend_i32_u(aS)+9) {
		goto bq
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = eH + aS
	if uint32(n) <= 11 {
		goto br
	}
	if uint32(n) <= 255 {
		goto bs
	}
	if uint32(n) <= 65535 {
		goto bt
	}
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(n)
	eM = 236
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(eM)
	eN = int32(uint32(n) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(eN)
	eO = int32(uint32(n) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(eO)
	eP = int32(uint32(n) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(eP)
	aj = 5
y:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj + eQ
bu:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	ce = eR + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(ce)
	if 1001 <= uint32(ce&65535) {
		q = b
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = b
z:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = Q + 1
	al = Fn20373(m, l0, ak)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto b
	}
	if al <= 0 {
		goto bv
	}
	W = al
	cD = ak
bw:
	cE = -1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if fJ != 0 {
		c = cE
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+eS))))
	if 4294967291 < uint32(fL&15-11) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cD
	c = cE
	goto a
bq:
	Fn20396(m, l0, 12, eC, 0)
	a = m.M
	eG = m.ExcPending
	if eG == 0 {
		goto bu
	}
b:
	return 0
br:
	eI = n<<4 | 12
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(eI)
	aj = 1
	goto y
bs:
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(n)
	eJ = 204
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(eJ)
	aj = 2
	goto y
bt:
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(n)
	eK = 220
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(eK)
	eL = int32(uint32(n) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(eL)
	aj = 3
	goto y
by:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = f5
	goto z
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = Fn20397(m, l0, aS, f0-cf)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto b
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	cQ = 1
	f4 = f3 - cQ
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(f4)
	c = bh + cQ
	goto a
B:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bh = fZ
	goto A
bx:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(W+d))))
	if cF == 58 {
		goto bz
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[93]))))
	if fM != 0 {
		goto bA
	}
	a3 = W
bB:
	a4 = Fn20373(m, l0, a3)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto b
	}
	if a4 != -5 {
		goto bC
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = fP + 1
Q:
	B = Fn20373(m, l0, at)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto b
	}
	if B <= 0 {
		goto bD
	}
	cH = B + d
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if a6 == 44 {
		Q = B
		goto z
	}
	if a6 == 125 {
		bh = B
		goto A
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[93]))))
	if fR != 0 {
		goto bE
	}
	bg = B
bF:
	cP = Fn20373(m, l0, bg)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto b
	}
	if cP == -4 {
		goto by
	}
	if cP != -2 {
		q = bg
		goto g
	}
	goto B
R:
	a0 = -1
	if al == a0 {
		c = a0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ao
	c = a0
	goto a
bv:
	if al == -2 {
		goto bG
	}
	aT = d + ak
	f = 0
j:
	j = aT + f
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch cg - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto bH
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto d
	case 38:
		goto bI
	default:
	}
	switch cg - 194 {
	case 0:
		goto bJ
	default:
	case 31:
		goto bK
	case 32:
		goto bL
	case 33:
		goto bM
	case 45:
		goto bN
	}
d:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 7
	ao = f + ak
	aV = d + ao
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[89]))))
	if e9&66 == 0 {
		goto bO
	}
	cq = 7
bP:
	cr = cq
	U = ao
bQ:
	aW = 0 - (Q + f)
	aX = d
	ap = 1
bR:
	E = aX + U
	aq = E + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[89]))))
	if fk&70 == 0 {
		goto bS
	}
	aY = 1
	h = 0
k:
	k = aq + h
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ct - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto bT
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto e
	case 38:
		goto bU
	default:
	}
	switch ct - 194 {
	case 0:
		goto bV
	default:
	case 31:
		goto bW
	case 32:
		goto bX
	case 33:
		goto bY
	case 45:
		goto bZ
	}
e:
	if h == 0 {
		aW = aW + aY
		aX = aX + aY
		ap = ap + aY
		goto bR
	}
bS:
	if cs != 92 {
		goto n
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	if fy != 117 {
		goto n
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(E+3))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[89]))))
	if fA&8 == 0 {
		goto n
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(E+4))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[89]))))
	if fC&8 == 0 {
		goto n
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[89]))))
	if fE&8 == 0 {
		goto n
	}
	cC = 8
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(E+6))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[89]))))
	if fG&cC != 0 {
		cr = cC
		U = ap + U
		goto bQ
	}
n:
	Fn20390(m, l0, cr&255, base.I64_extend_i32_u(aW+U), aV)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto b
	}
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(fI)
	W = ap + U
	cD = ao
	goto bw
bG:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eU == cf {
		goto B
	}
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(eV)
	goto B
b0:
	R = f + 2
b1:
	aU = aT + R
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if an != 226 {
		goto b2
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+1))))
	if e8 != 128 {
		goto C
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aU+2))))
	if cm&254 == 168 {
		goto b3
	}
C:
	R = R + 1
	goto b1
bJ:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if e7 != 160 {
		goto d
	}
	f = f + 2
	goto j
bK:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if e5 != 154 {
		goto d
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if e6 != 128 {
		goto d
	}
	f = f + 3
	goto j
bL:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	switch e3 - 128 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
		goto d
	}
bM:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if e1 != 128 {
		goto d
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if e2 != 128 {
		goto d
	}
	f = f + 3
	goto j
bN:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if eZ != 187 {
		goto d
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if e0 != 191 {
		goto d
	}
	f = f + 3
	goto j
bI:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	switch eW - 42 {
	case 0:
		goto b6
	default:
		goto d
	case 5:
		goto b0
	}
bH:
	f = f + 1
	goto j
b6:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if eX == 0 {
		goto d
	}
	am = f + 4
b7:
	ch = aT + am
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch-1))))
	if ci != 47 {
		goto b8
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ch-2))))
	if eY == 42 {
		f = am
		goto j
	}
b9:
	am = am + 1
	goto b7
b8:
	if ci == 0 {
		goto d
	}
	goto b9
b5:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if e4 != 159 {
		goto d
	}
	f = f + 3
	goto j
b4:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if 0 <= base.I32_extend8_s(cj) {
		goto d
	}
	ck = cj & 255
	if 139 <= uint32(ck) {
		goto ca
	}
cb:
	f = f + 3
	goto j
ca:
	cl = ck - 168
	if 7 < uint32(cl) {
		goto d
	}
	if int32(1)<<(uint(cl)%32)&131 == 0 {
		goto d
	}
	goto cb
S:
	f = cn + base.B2i32(co != 0)
	goto j
b3:
	cn = R + 2
	co = cm
	goto S
b2:
	if 13 < uint32(an) {
		goto C
	}
	if int32(1)<<(uint(an)%32)&9217 == 0 {
		goto C
	}
	cn = R
	co = an
	goto S
bO:
	if cp != 92 {
		goto R
	}
	S = 0
	T = aV + 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fa != 117 {
		D = S
		goto o
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[89]))))
	if fc&8 == 0 {
		D = S
		goto o
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[89]))))
	if fe&8 == 0 {
		D = S
		goto o
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[89]))))
	if fg&8 == 0 {
		D = S
		goto o
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[89]))))
	if fi&8 == 0 {
		D = S
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O+12))) = 8
	D = 1
o:
	if D == 0 {
		goto R
	}
	fj = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cq = fj
	goto bP
cc:
	V = h + 2
cd:
	aZ = aq + V
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if as != 226 {
		goto ce
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if fx != 128 {
		goto D
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+2))))
	if cz&254 == 168 {
		goto cf
	}
D:
	V = V + 1
	goto cd
bV:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fw != 160 {
		goto e
	}
	h = h + 2
	goto k
bW:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fu != 154 {
		goto e
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fv != 128 {
		goto e
	}
	h = h + 3
	goto k
bX:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	switch fs - 128 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
		goto e
	}
bY:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fq != 128 {
		goto e
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fr != 128 {
		goto e
	}
	h = h + 3
	goto k
bZ:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if fo != 187 {
		goto e
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fp != 191 {
		goto e
	}
	h = h + 3
	goto k
bU:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	switch fl - 42 {
	case 0:
		goto ci
	default:
		goto e
	case 5:
		goto cc
	}
bT:
	h = h + 1
	goto k
ci:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if fm == 0 {
		goto e
	}
	ar = h + 4
cj:
	cu = aq + ar
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu-1))))
	if cv != 47 {
		goto ck
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cu-2))))
	if fn == 42 {
		h = ar
		goto k
	}
cl:
	ar = ar + 1
	goto cj
ck:
	if cv == 0 {
		goto e
	}
	goto cl
ch:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if ft != 159 {
		goto e
	}
	h = h + 3
	goto k
cg:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if 0 <= base.I32_extend8_s(cw) {
		goto e
	}
	cx = cw & 255
	if 139 <= uint32(cx) {
		goto cm
	}
cn:
	h = h + 3
	goto k
cm:
	cy = cx - 168
	if 7 < uint32(cy) {
		goto e
	}
	if int32(1)<<(uint(cy)%32)&131 == 0 {
		goto e
	}
	goto cn
T:
	h = cA + base.B2i32(cB != 0)
	goto k
cf:
	cA = V + 2
	cB = cz
	goto T
ce:
	if 13 < uint32(as) {
		goto D
	}
	if int32(1)<<(uint(as)%32)&9217 == 0 {
		goto D
	}
	cA = V
	cB = as
	goto T
bz:
	at = W + 1
	goto Q
bA:
	a1 = W + 1
co:
	a2 = a1 + 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a1+d))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[93]))))
	if fN != 0 {
		a1 = a2
		goto co
	}
	if cG == 58 {
		at = a2
		goto Q
	}
	a3 = a2 - 1
	goto bB
bC:
	if a4 == -1 {
		c = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a3
	c = -1
	goto a
bD:
	a5 = -1
	if B == a5 {
		c = a5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = at
	c = a5
	goto a
bE:
	X = cH + 1
	fS = 23768800
	fT = m.G0
	F = fT - 32
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = aP
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(F))) = aP
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if a7 == 0 {
		goto cp
	}
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if fU != 0 {
		goto cq
	}
	be = 0
cr:
	cN = be + 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(X+be))))
	if fX == a7 {
		be = cN
		goto cr
	}
	bf = cN - 1
U:
	au = bf + B + 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d+au))))
	if cO == 44 {
		Q = au
		goto z
	}
	if cO == 125 {
		bh = au
		goto A
	}
	bg = au
	goto bF
cp:
	bf = 0
	goto U
cq:
	a8 = 23768801
	a9 = a7
cs:
	cI = F + int32(uint32(a9)>>3)&28
	fV = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = int32(int64(fV) | int64(cJ<<(uint(a9)%32)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cK != 0 {
		a8 = a8 + cJ
		a9 = cK
		goto cs
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cL == 0 {
		bd = X
		goto V
	}
	ba = X
	bb = cL
ct:
	fW = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(bb)>>3)&28)))
	if int32(uint32(fW)>>(uint(bb)%32))&1 == 0 {
		bd = ba
		goto V
	}
	bc = ba + 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cM != 0 {
		ba = bc
		bb = cM
		goto ct
	}
	bd = bc
V:
	bf = bd - X
	goto U
bn:
	cW = cR
	cX = 0
	goto bp
cu:
	q = b
	goto g
s:
	c8 = ax + 1
	if c8 != 5 {
		ax = c8
		goto as
	}
	goto cu
at:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[94]))))
	if P != ga {
		goto s
	}
	goto au
aw:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[88]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[88]))))
	if c2 != c3 {
		c5 = c2
		c6 = c3
		goto ax
	}
	aA = 1
	c4 = c0 - aA
	if uint32(aA) < uint32(c4) {
		az = az + aA
		bl = bl + aA
		c0 = c4
		goto av
	}
	goto ay
az:
	Fn20390(m, l0, 5, 5, 9158428)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto b
	}
	goto aA
cv:
	Z = g + 2
cw:
	bm = e + Z
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if aC != 226 {
		goto cx
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(bm+1))))
	if gy != 128 {
		goto E
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bm+2))))
	if df&254 == 168 {
		goto cy
	}
E:
	Z = Z + 1
	goto cw
bh:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if gx != 160 {
		goto c
	}
	g = g + 2
	goto i
bi:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if gv != 154 {
		goto c
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if gw != 128 {
		goto c
	}
	g = g + 3
	goto i
bj:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	switch gt - 128 {
	case 0:
		goto cz
	case 1:
		goto cA
	default:
		goto c
	}
bk:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if gr != 128 {
		goto c
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if gs != 128 {
		goto c
	}
	g = g + 3
	goto i
bl:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if gp != 187 {
		goto c
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if gq != 191 {
		goto c
	}
	g = g + 3
	goto i
bg:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	switch gl - 42 {
	case 0:
		goto cB
	default:
		goto c
	case 5:
		goto cv
	}
bf:
	g = g + 1
	goto i
cB:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if gm == 0 {
		goto c
	}
	aB = g + 4
cC:
	da = e + aB
	db = int32(*(*uint8)(unsafe.Add(a, uint32(da-1))))
	if db != 47 {
		goto cD
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(da-2))))
	if gn == 42 {
		g = aB
		goto i
	}
cE:
	aB = aB + 1
	goto cC
cD:
	if db == 0 {
		goto c
	}
	goto cE
cA:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if gu != 159 {
		goto c
	}
	g = g + 3
	goto i
cz:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if 0 <= base.I32_extend8_s(dc) {
		goto c
	}
	dd = dc & 255
	if 139 <= uint32(dd) {
		goto cF
	}
cG:
	g = g + 3
	goto i
cF:
	de = dd - 168
	if 7 < uint32(de) {
		goto c
	}
	if int32(1)<<(uint(de)%32)&131 == 0 {
		goto c
	}
	goto cG
W:
	g = dg + base.B2i32(dh != 0)
	goto i
cy:
	dg = Z + 2
	dh = df
	goto W
cx:
	if 13 < uint32(aC) {
		goto E
	}
	if int32(1)<<(uint(aC)%32)&9217 == 0 {
		goto E
	}
	dg = Z
	dh = aC
	goto W
bc:
	bv = 0
	goto P
bd:
	bo = 23768801
	bp = bn
cH:
	di = H + int32(uint32(bp)>>3)&28
	gD = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(di))) = int32(int64(gD) | int64(dj<<(uint(bp)%32)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if dk != 0 {
		bo = bo + dj
		bp = dk
		goto cH
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dl == 0 {
		bt = aa
		goto X
	}
	bq = aa
	br = dl
cI:
	gE = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(br)>>3)&28)))
	if int32(uint32(gE)>>(uint(br)%32))&1 == 0 {
		bt = bq
		goto X
	}
	bs = bq + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if dm != 0 {
		bq = bs
		br = dm
		goto cI
	}
	bt = bs
X:
	bv = bt - aa
	goto P
bb:
	if u|32 == 120 {
		goto cJ
	}
	if uint32((u-58)&255) < 246 {
		w = A
		goto l
	}
	goto J
cJ:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+uint32(_consts[89]))))
	if gK&8 == 0 {
		w = A
		goto l
	}
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(dp)
	by = b + 2
cK:
	dq = 1
	dr = by + dq
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(by+d+dq))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[89]))))
	if gM&8 != 0 {
		by = dr
		goto cK
	}
	ad = dr
	aI = dp
	goto q
aZ:
	bC = u + 23762144
	bD = 8769104
	goto K
a0:
	bE = bz
	bF = 8769105
	goto L
a1:
	bC = bA + 23762144
	bD = 8769105
	goto K
a2:
	bE = bz
	bF = 8769106
	goto L
a4:
	Fn20390(m, l0, 5, 6, 9158427)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto b
	}
	goto a5
a6:
	bH = -1
	goto N
M:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[88]))))
	bH = dz - gY
	goto N
a8:
	dz = 0
	goto M
a9:
	dA = dt
	goto ba
aV:
	ac = x + 3
	aF = bJ + d
	aG = int32(*(*int8)(unsafe.Add(a, uint32(aF+1))))
	if bK&223 != 69 {
		goto cL
	}
	if aG <= 47 {
		goto cM
	}
	dH = ab
cN:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aF+3))))
	switch dI - 43 {
	case 0, 2:
		goto cO
	default:
		bL = ac
		dJ = dI
	}
cP:
	if uint32((dJ-58)&255) < 246 {
		i = bL
		goto f
	}
	bM = bL
cQ:
	dK = 1
	s = bM + dK
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+d+dK))))
	if 245 < uint32((bN-58)&255) {
		bM = s
		goto cQ
	}
	if bN&255 == 46 {
		i = s
		goto f
	}
	dL = s + d
	aH = int32(*(*int8)(unsafe.Add(a, uint32(dL-1))))
	if bN&223 != 69 {
		goto cR
	}
	if 47 < aH {
		i = s
		goto f
	}
	if aH != 46 {
		i = s
		goto f
	}
	if uint32(s-2) < uint32(b) {
		i = s
		goto f
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dL-2))))
	if uint32((g5-58)&255) < 246 {
		i = s
		goto f
	}
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(g6)
	i = s
	goto f
Y:
	if dM == 0 {
		ad = I
		aI = bO
		goto q
	}
	if dO != 46 {
		i = I
		goto f
	}
	dP = dN - 1
	if uint32(dP) < uint32(b) {
		i = I
		goto f
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dP+d))))
	if uint32((g7-58)&255) < 246 {
		i = I
		goto f
	}
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(dQ)
	ad = I
	aI = bO | dQ
	goto q
cL:
	I = ac
	dM = base.B2i32(aG < 48)
	dN = x + 2
	dO = aG
	bO = ab
	goto Y
cM:
	if aG != 46 {
		i = ac
		goto f
	}
	if uint32(bJ) < uint32(b) {
		i = ac
		goto f
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if uint32((g3-58)&255) < 246 {
		i = ac
		goto f
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(dG)
	dH = ab | dG
	goto cN
cO:
	eB = 4
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+eB))))
	bL = x + eB
	dJ = g4
	goto cP
cR:
	I = s
	dM = base.B2i32(aH < 48)
	dN = s - 1
	dO = aH
	bO = dH | 2
	goto Y
aQ:
	dX = dS
	dY = 0
	goto aS
aN:
	d5 = d0
	d6 = 0
	goto aP
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bW
	c = -1
	goto a
aL:
	o = ag + 1
	z = ec
	goto u
h:
	goto cS
r:
	hH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hH)
	C = o + 2
	y = 9
	goto p
cT:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if hF != 128 {
		goto h
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if hG&254 != 168 {
		goto h
	}
	goto r
aM:
	if z == 92 {
		goto cU
	}
	if base.I32_extend8_s(z) <= 31 {
		goto cV
	}
	if z == 34 {
		goto cW
	}
	ej = y
cX:
	ek = ej
cY:
	C = o + 1
	y = ek
	goto p
cU:
	v = o + d
	bW = o + 1
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d+bW))))
	switch ef - 10 {
	case 0, 29, 108:
		goto r
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 83, 84, 85, 86, 87, 89, 90, 91, 93, 94, 95, 96, 97, 98, 99, 101, 102, 103, 105, 109:
		goto h
	case 3:
		goto cZ
	case 24, 37, 82, 88, 92, 100, 104, 106:
		goto Z
	case 38:
		goto c0
	case 107:
		goto c1
	case 110:
		goto c2
	default:
	}
	if ef == 226 {
		goto cT
	}
	goto h
cZ:
	eh = o + 2
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d+eh))))
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hC)
	if hB == 10 {
		goto c3
	}
	ei = bW
c4:
	C = ei + 1
	y = 9
	goto p
c2:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+uint32(_consts[89]))))
	if hy&8 == 0 {
		goto h
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[89]))))
	if hA&8 == 0 {
		goto h
	}
	goto r
c0:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if uint32((hw-58)&255) < 246 {
		goto r
	}
	goto h
Z:
	if y&255 == 7 {
		goto c5
	}
	eg = y
c6:
	C = o + 2
	y = eg
	goto p
c1:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[89]))))
	if hp&8 == 0 {
		goto h
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[89]))))
	if hr&8 == 0 {
		goto h
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[89]))))
	if ht&8 == 0 {
		goto h
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[89]))))
	if hv&8 == 0 {
		goto h
	}
	goto Z
c5:
	eg = 8
	goto c6
c3:
	ei = eh
	goto c4
cV:
	if z != 0 {
		hD = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(hD)
		ek = 9
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
	c = -1
	goto a
cW:
	ej = 9
	goto cX
aD:
	Fn20396(m, l0, 11, eD, 0)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = hK
	goto aH
aE:
	hM = p<<4 | 11
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(hM)
	aN = 1
	goto t
aF:
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(p)
	hN = 203
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(hN)
	aN = 2
	goto t
aG:
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(p)
	hO = 219
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(hO)
	hP = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(hP)
	aN = 3
	goto t
aI:
	L = bZ
c7:
	eo = L + d
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if b0 == 44 {
		cb = L
		goto aa
	}
	if b0 == 93 {
		ai = L
		goto m
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[93]))))
	if hY != 0 {
		goto c8
	}
	ca = L
c9:
	ew = Fn20373(m, l0, ca)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto b
	}
	if ew != -4 {
		goto da
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cb = h7
aa:
	ex = cb + 1
	cc = Fn20373(m, l0, ex)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto b
	}
	if 0 < cc {
		L = cc
		goto c7
	}
	cd = cc
	ey = ex
	goto aJ
c8:
	ah = eo + 1
	hZ = 23768800
	h0 = m.G0
	N = h0 - 32
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(N))) = aR
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if b1 == 0 {
		goto db
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if h1 != 0 {
		goto dc
	}
	b8 = 0
dd:
	eu = b8 + 1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+b8))))
	if h4 == b1 {
		b8 = eu
		goto dd
	}
	b9 = eu - 1
ab:
	aO = b9 + L + 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d+aO))))
	if ev == 44 {
		cb = aO
		goto aa
	}
	if ev == 93 {
		ai = aO
		goto m
	}
	ca = aO
	goto c9
db:
	b9 = 0
	goto ab
dc:
	b2 = 23768801
	b3 = b1
de:
	ep = N + int32(uint32(b3)>>3)&28
	h2 = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(ep))) = int32(int64(h2) | int64(eq<<(uint(b3)%32)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if er != 0 {
		b2 = b2 + eq
		b3 = er
		goto de
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if es == 0 {
		b7 = ah
		goto ac
	}
	b4 = ah
	b5 = es
df:
	h3 = *(*int32)(unsafe.Add(a, uint32(N+int32(uint32(b5)>>3)&28)))
	if int32(uint32(h3)>>(uint(b5)%32))&1 == 0 {
		b7 = b4
		goto ac
	}
	b6 = b4 + 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if et != 0 {
		b4 = b6
		b5 = et
		goto df
	}
	b7 = b6
ac:
	b9 = b7 - ah
	goto ab
da:
	if ew != -3 {
		i = ca
		goto f
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = h6
	goto m
}
func Fn20542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, cG, B, cH, aa, cI, ba, e, f, n, b, ao, ap, cJ, cK, cL int32
	var bb, cM, C, v, g, ab, cN, cO, cP, cQ, bc, cR, bd, aq, be, bf int32
	var c, h, D, bg, ar, cS, cT, cU, cV, E, bh, bi, w, as, at, bj int32
	var bk, bl, au, av, aw, bm, cW, bn, cX, cY, bo, cZ, ax, bp, bq, c0 int32
	var r, ac, br, bs, bt, x, bu, bv, bw, bx, by, ad, ae, ay, az, bz int32
	var bA, bB, bC, aA, bD, bE, bF, aB, bG, bH, s, o, k, t, c1, c2 int32
	var l, d, bI, c3, c4, c5, c6, c7, c8, aC, aD, c9, da, db, bJ, dc int32
	var F, af, bK, dd, bL, bM, de, bN, bO, bP, i, aE, aF, df, dg, dh int32
	var di, G, ag, ah, bQ, dj, dk, dl, dm, H, aG, dn, do, dp, dq, I int32
	var dr, bR, ds, bS, bT, dt, u, aH, du, dv, dw, dx, J, bU, aI, dy int32
	var dz, dA, dB, K, bV, dC, dD, aJ, dE, aK, dF, dG, dH, aL, bW, dI int32
	var bX, bY, dJ, L, aM, dK, dL, dM, dN, N, bZ, b0, b1, b2, aN, dO int32
	var dP, dQ, dR, O, dS, dT, dU, dV, dW, b3, dX, b4, b5, dY, y, dZ int32
	var d0, d1, aO, d2, d3, d4, d5, P, b6, d6, d7, b7, d8, aP, d9, aQ int32
	var ea, eb, ec, ed, ai, b8, ee, ef, eg, eh, b9, aR, ei, ca, ej, ek int32
	var el, aj, aS, em, en, eo, ep, Q, cb, cc, R, aT, cd, ce, cf, cg int32
	var aU, ch, ci, cj, eq, ck, er, cl, aV, cm, z, cn, co, cp, cq, cr int32
	var cs, es, aW, ct, p, j, q, aX, aY, cu, ak, et, eu, ev, ew, S int32
	var al, am, aZ, ex, ey, ez, eA, T, cv, a0, eB, eC, eD, eE, U, cw int32
	var cx, eF, eG, a1, an, cy, eH, cz, a2, eI, eJ, eK, eL, V, cA, cB int32
	var cC, a3, eM, eN, eO, eP, W, cD, a4, eQ, eR, eS, eT, X, a5, eU int32
	var eV, eW, eX, Y, eY, eZ, e0, e1, cE, a6, e2, a7, e3, e4, a8, a9 int32
	var e5, e6, e7, e8, Z, cF int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cK, cT, da, dg, dk, do, dv, dz, dL, dP, dS, dU, d0, d3, d6, eb
	_, _, _, _, _, _, _, _, _, _ = ef, ej, en, ey, eC, eJ, eN, eR, eV, e6
	A = 0
	cG = m.G0
	B = cG - 16
	m.G0 = B
	if l4 != 0 {
		goto s
	}
	aa = A
t:
	if l3 != 0 {
		goto u
	}
	e = A
v:
	f = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto f
	}
	if aa != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ao <= 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cJ <= ap {
		goto w
	}
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + bb
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = cM + ap*20
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(C))) = 61
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	ab = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if ab == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g+ab <= bf {
		c = ab
		h = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bf + g
	c = ab
	h = A
l:
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = g
	if 0 <= l2 {
		goto y
	}
	bi = 1
	switch n - bi {
	case 0:
		goto z
	default:
	case 6, 7, 10:
		w = bi
		goto A
	}
	w = 0
A:
	if e == 0 {
		goto B
	}
	if aa != 0 {
		goto C
	}
	if n == 10 {
		goto D
	}
	if n == 12 {
		goto E
	}
	as = w | 12
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if at < bk {
		goto F
	}
	r = v
G:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if ac <= 0 {
		goto H
	}
	br = ac & 3
	if uint32(ac) < 4 {
		goto I
	}
	bs = 0
	bt = c
	x = r + 68
	bu = g
J:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(x-16))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(x-32))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(x-48))))
	if bv|bw|(bx|by) != 0 {
		goto K
	}
	ad = bt
L:
	ae = 0
	ay = bu - base.B2i32(by != ae) - base.B2i32(bx != ae) - base.B2i32(bw != ae) - base.B2i32(bv != ae)
	az = bs + 4
	if ac&2147483644 != az {
		bs = az
		bt = ad
		x = x - -64
		bu = ay
		goto J
	}
	if br == 0 {
		s = ad
		o = ay
		k = as
		t = r
		goto e
	}
	bz = az
	bA = ad
	bB = ay
M:
	bC = bA
	aA = bz<<4 + r + 20
	bD = bB
	bE = br
N:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bF != 0 {
		goto O
	}
	aB = bC
P:
	bG = bD - base.B2i32(bF != 0)
	bH = bE - 1
	if bH != 0 {
		bC = aB
		aA = aA + 16
		bD = bG
		bE = bH
		goto N
	}
	s = aB
	o = bG
	k = as
	t = r
e:
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c1 == 0 {
		goto i
	}
	if k&8 == 0 {
		goto i
	}
	if h <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B + 8
	l = 0
	d = o
g:
	if aa == 0 {
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c5 = Fn20724(m, l0, bI, c3, l6, c4, c)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn20556(m, l0, bI, c5, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aC <= 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c9 <= aD {
		goto Q
	}
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD + bJ
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = dc + aD*20
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(F))) = 61
h:
	switch n - 1 {
	case 0:
		goto R
	default:
	case 2, 5, 9, 11:
		goto S
	case 3, 4:
		goto T
	case 6, 10:
		goto U
	case 7:
		goto V
	case 8:
		goto W
	case 12:
		goto X
	}
b:
	if e != 0 {
		goto d
	}
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a8 == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e5 <= a9 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = e8 + a9*20
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(Z))) = 63
d:
	m.G0 = B + 16
	return
s:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	aa = cH
	goto t
u:
	cI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cI != 0 {
		goto Z
	}
	ba = 0
aa:
	e = ba
	goto v
Z:
	ba = l3
	goto aa
w:
	cK = Fn20060(m, b, 61, ao, l6, 1)
	a = m.M
	cL = m.ExcPending
	if cL == 0 {
		goto f
	}
a:
	return
x:
	if e == 0 {
		goto ab
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	bc = cP + (cQ^-1)&1
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bd = bc
	aq = bc + cR
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + aq
	be = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = be
	c = be
	h = bd
	goto l
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bd = A
	aq = cN
	goto ac
y:
	if g <= 0 {
		goto ad
	}
	D = 0
ae:
	bg = D + c
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cS <= ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar + 1
	cV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = cV + ar*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(E))) = 96
ag:
	bh = D + 1
	if g != bh {
		D = bh
		goto ae
	}
	l = c
	d = g
	goto g
ad:
	l = c
	d = g
	goto g
af:
	cT = Fn20060(m, b, 96, l2, D, bg)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ag
z:
	l = c
	d = g
	goto g
B:
	s = c
	o = g
	k = w
	t = v
	goto e
C:
	s = c
	o = g
	k = w
	t = v
	goto e
D:
	s = c
	o = g
	k = w
	t = v
	goto e
E:
	s = c
	o = g
	k = w
	t = v
	goto e
F:
	bl = bk
	au = at<<4 + 20
	av = at
	aw = bj
ah:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(au+aw))))
	if bm != 0 {
		goto ai
	}
	ax = bl
	bp = aw
aj:
	bq = av + 1
	if bq < ax {
		bl = ax
		au = au + 16
		av = bq
		aw = bp
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = c0
	goto G
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bn = 4
	cX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = av - cX + 1
	*(*uint16)(unsafe.Add(a, uint32(cW+bm<<(uint(bn)%32)+bn))) = uint16(cY)
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	ax = cZ
	bp = bo
	goto aj
H:
	s = c
	o = g
	k = as
	t = r
	goto e
I:
	bz = 0
	bA = c
	bB = g
	goto M
K:
	ad = 0
	goto L
O:
	aB = 0
	goto P
i:
	Fn20549(m, l0, t, c, 0, k)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	l = s
	d = o
	goto g
Q:
	da = Fn20060(m, b, 61, aC, l6, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto h
T:
	cc = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	R = *(*int32)(unsafe.Add(a, uint32(cc)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aT != 0 {
		goto ak
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cl = 1
	aV = er + cl
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aV
	cm = R + 2
	if cm == cl {
		cs = aV
		goto m
	}
	z = cm
	cn = aV
al:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z <= co {
		goto am
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cq + z
	cr = cq + 1
an:
	p = z
	j = cr
	q = cn
	aX = 0
n:
	aY = j + R
	if n != 4 {
		al = 0
		goto o
	}
	cu = f + 1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	et = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if et <= ak {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak + 1
	ew = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = ew + ak*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cu
	*(*int32)(unsafe.Add(a, uint32(S))) = 64797
	al = ak
o:
	am = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ex <= aZ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 1
	eA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = eA + aZ*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(T))) = 99
aq:
	if n != 4 {
		goto p
	}
	cv = f + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eB <= a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = eE + a0*20
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(U))) = 140
as:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cx <= 0 {
		goto p
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eG = 16
	*(*uint16)(unsafe.Add(a, uint32(eF+cx*20-18))) = uint16(eG)
p:
	if 0 < R {
		goto at
	}
au:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eM <= a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3 + 1
	eP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = eP + a3*20
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(W))) = 128
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eQ <= a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 1
	eT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	X = eT + a4*20
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(X))) = 99
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eU <= a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5 + 1
	eX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Y = eX + a5*20
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Y))) = 64908
aA:
	if al != 0 {
		goto aB
	}
aC:
	if q == 0 {
		goto q
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(a6) {
		goto q
	}
	e2 = a6 + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(l0+a6<<2)+136)) = q
q:
	if aX != 0 {
		goto aD
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p <= e4 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	goto b
U:
	if e != 0 {
		goto aE
	}
	if n == 11 {
		goto aF
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	em = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if em <= aS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS + 1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = ep + aS*20
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Q))) = 86
	goto c
V:
	if e != 0 {
		goto aH
	}
	if c == f {
		goto c
	}
	ef = Fn20354(m, b, 82, c, f, d-1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto c
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ea <= aQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = ed + aQ*20
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = b8
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(ai))) = 4294967369
	goto b
W:
	if e != 0 {
		goto aJ
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if b3 == 0 {
		goto aK
	}
	b5 = b3 - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(b5)
	dY = *(*int32)(unsafe.Add(a, uint32(l0+b5&255<<2)+136))
	y = dY
aL:
	dZ = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	d0 = Fn20477(m, b, 99, c, d, y, dZ, d)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 <= aO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = d5 + aO*20
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(P))) = 64908
aN:
	b6 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if b6 != 0 {
		goto aO
	}
aP:
	if y == 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aP) {
		goto c
	}
	d9 = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(l0+aP<<2)+136)) = y
	goto c
X:
	if e != 0 {
		goto aQ
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bW == 0 {
		goto aR
	}
	bY = bW - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bY)
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+bY&255<<2)+136))
	L = dJ
aS:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dK <= aM {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM + 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = dN + aM*20
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(N))) = 51
aU:
	b0 = int32(uint32(aL) >> 31)
	b1 = d - b0
	b2 = c + b0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dO <= aN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN + 1
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = dR + aN*20
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(O))) = 99
aW:
	if aL < 0 {
		goto aX
	}
	dU = Fn20061(m, b, 140, f, L, c, aL)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto c
S:
	af = h + 1
	if h == 0 {
		goto aY
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h < bN {
		goto aZ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bP + af
	i = bP + 1
j:
	aE = i + h
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	df = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if df <= aF {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = di + aF*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G))) = 99
a1:
	if n != 3 {
		goto r
	}
	ag = f + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bQ = ah + 4
	dj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dj <= ah {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = dm + ah*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(H))) = 64797
a3:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dn <= aG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG + 1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = dq + aG*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(I))) = 64908
r:
	if e != 0 {
		goto a5
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bR == 0 {
		goto a6
	}
	bT = bR - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bT)
	dt = *(*int32)(unsafe.Add(a, uint32(l0+bT&255<<2)+136))
	u = dt
a7:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	du = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if du <= aH {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = dx + aH*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(J))) = 129
a9:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dy <= aI {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = dB + aI*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(K))) = 130
bb:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bV {
		goto bc
	}
bd:
	if u == 0 {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aJ) {
		goto k
	}
	dE = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(l0+aJ<<2)+136)) = u
k:
	if h == 0 {
		goto be
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h < dG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = af
	goto b
aY:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bK != 0 {
		bM = bK - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bM)
		de = *(*int32)(unsafe.Add(a, uint32(l0+bM&255<<2)+136))
		i = de
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bL = dd + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bL
	i = bL
	goto j
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bN - af
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO + af
	i = bO
	goto j
a0:
	dg = Fn20060(m, b, 99, c, d, aE)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto a1
a2:
	dk = Fn20049(m, b, 29, ag, bQ, i, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a3
a4:
	do = Fn20049(m, b, 140, ag, i, c, d)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto r
a5:
	Fn20725(m, l0, e, l1, aE, l, 1, h)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto k
a6:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bS = ds + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bS
	u = bS
	goto a7
a8:
	dv = Fn20060(m, b, 129, f, u, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto a9
ba:
	dz = Fn20060(m, b, 130, f, i, u)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bb
bc:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dD = 8
	*(*uint16)(unsafe.Add(a, uint32(dC+bV*20-18))) = uint16(dD)
	goto bd
be:
	if i == 0 {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aK) {
		goto b
	}
	dF = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l0+aK<<2)+136)) = i
	goto b
aQ:
	Fn20725(m, l0, e, l1, c, l, d, h)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto d
aR:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bX = dI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bX
	L = bX
	goto aS
aT:
	dL = Fn20060(m, b, 51, c, l7, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aU
aV:
	dP = Fn20060(m, b, 99, b2, b1, L)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aW
aX:
	dS = Fn20354(m, b, 130, f, L, c)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto c
aJ:
	Fn20725(m, l0, e, l1, c, l, d, h)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = 0
	goto d
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b4 = dX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b4
	y = b4
	goto aL
aM:
	d3 = Fn20049(m, b, 140, f, y, c, d)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aN
aO:
	d6 = Fn20061(m, b, 185, b6, 0, c, d)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	b7 = 0
	Fn20536(m, l0, b7, 9058585, b7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aP
aI:
	eb = Fn20060(m, b, 73, 1, f, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
aH:
	Fn20725(m, l0, e, l1, c, l, d, h)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = c
	goto d
aE:
	Fn20725(m, l0, e, l1, c, l, d, h)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto d
aF:
	b9 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(ei <= aR) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
		el = *(*int32)(unsafe.Add(a, uint32(b)+104))
		aj = el + aR*20
		*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(aj)+4)) = b9
		*(*int32)(unsafe.Add(a, uint32(aj))) = 12
		goto c
	}
	ca = 0
	ej = Fn20060(m, b, 12, b9, ca, ca)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto c
aG:
	en = Fn20060(m, b, 86, c, d, 0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto c
m:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aW = 1
	ct = es + aW
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ct
	p = aW
	j = ct
	q = cs
	aX = aW
	goto n
ak:
	cd = 1
	ce = aT - cd
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ce)
	cf = ce & 255
	cg = 2
	aU = *(*int32)(unsafe.Add(a, uint32(l0+cf<<(uint(cg)%32))+136))
	ch = R + cg
	if ch != cd {
		z = ch
		cn = aU
		goto al
	}
	if cf == 0 {
		cs = aU
		goto m
	}
	ci = 2
	cj = aT - ci
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(cj)
	eq = *(*int32)(unsafe.Add(a, uint32(l0+cj&255<<(uint(ci)%32))+136))
	ck = 1
	p = ck
	j = eq
	q = aU
	aX = ck
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = co - z
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cp + z
	cr = cp
	goto an
ao:
	eu = Fn20049(m, b, 29, cu, 0, c, d)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	al = eu
	goto o
ap:
	ey = Fn20060(m, b, 99, c, d, am)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aq
ar:
	eC = Fn20060(m, b, 140, cv, am, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto as
at:
	a1 = cc + 20
	an = j
	cy = R
bf:
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	cz = c - 1 + eH
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eI <= a2 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2 + 1
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = eL + a2*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(V))) = 83
bh:
	cB = 1
	cC = cy - cB
	if cC != 0 {
		a1 = a1 + 16
		an = an + cB
		cy = cC
		goto bf
	}
	goto au
bg:
	eJ = Fn20060(m, b, 83, cz, an, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bh
av:
	eN = Fn20060(m, b, 128, f, aY, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aw
ax:
	eR = Fn20060(m, b, 99, j, p, q)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto ay
az:
	eV = Fn20049(m, b, 140, f, q, j, p)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto aA
aB:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+87)))
	if e0 != 0 {
		goto bi
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cE = e1 + al*20
bj:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = eY
	goto aC
bi:
	cE = 25702520
	goto bj
aD:
	if j == 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(a7) {
		goto b
	}
	e3 = a7 + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(l0+a7<<2)+136)) = j
	goto b
Y:
	e6 = Fn20060(m, b, 63, a8, l7, 0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, cv, g, f, cw, cx, cy, h, cz, F, aU, cA, aV, aW, cB, aX int32
	var cC, cD, c, af, aY, cE, cF, cG, cH, d, aZ, cI, b, a0, a1, a2 int32
	var cJ, cK, cL, ag, cM, a3, a4, cN, a5, cO, G, cP, cQ, cR, cS, a6 int32
	var ah, ai, aj, a7, cT, cU, cV, a8, a9, e, cW, cX, ba, bb, H, cY int32
	var bc, cZ, bd, c0, be, bf, c1, u, ak, c2, c3, c4, c5, v, i, c6 int32
	var I, bg, c7, q, c8, bh, r, al, c9, bi, bj, da, am, an, bk, db int32
	var dc, ao, dd, de, df, dg, w, bl, ap, dh, di, bm, dj, dk, bn, dl int32
	var bo, dm, dn, bp, do, bq, br, dp, dq, bs, dr, aq, ds, dt, du, dv int32
	var x, bt, ar, dw, bu, dx, dy, dz, J, bv, bw, bx, K, dA, dB, dC int32
	var dD, dE, as, dF, at, dG, dH, L, au, dI, by, bz, bA, dJ, bB, bC int32
	var dK, bD, bE, bF, av, N, O, aw, bG, dL, bH, ax, dM, dN, dO, dP int32
	var y, bI, bJ, bK, bL, ay, dQ, k, dR, az, aA, aB, P, n, aC, dS int32
	var bM, bN, dT, bO, dU, dV, dW, dX, bP, dY, dZ, aD, d0, p, aE, d1 int32
	var bQ, bR, d2, aF, aG, bS, d3, d4, d5, bT, aH, d6, d7, d8, d9, z int32
	var bU, bV, ea, Q, aI, eb, ec, ed, ee, A, R, ef, aJ, eg, eh, ei int32
	var S, ej, ek, el, em, en, eo, bW, bX, ep, eq, er, es, et, bY, eu int32
	var ev, o, aK, aL, aM, ew, ex, ey, ez, B, bZ, aN, eA, b0, eB, eC int32
	var eD, T, b1, b2, U, eE, eF, eG, eH, eI, V, eJ, eK, eL, eM, C int32
	var b3, b4, eN, b5, aO, b6, W, X, b7, b8, eO, b9, ca, eP, s, aP int32
	var eQ, cb, cc, eR, cd, eS, eT, eU, eV, ce, eW, eX, t, eY, eZ, e0 int32
	var e1, Y, e2, cf, e3, Z, e4, e5, cg, ch, aQ, e6, e7, e8, e9, D int32
	var fa, fb, fc, aR, fd, ci, cj, aS, fe, ck, ff, fg, fh, aa, cl, cm int32
	var ab, fi, fj, fk, fl, fm, cn, ac, co, fn, fo, fp, fq, E, cp, aT int32
	var fr, cq, fs, ft, fu, ad, cr, fv, fw, fx, fy, cs, fz, j, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, l int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7 int32
	var ct, cu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c3, de, dj, dm, dt, dx, dG, dN, d7, ec, ep, es, ex, eB, e7, fb
	_, _, _, _, _, _, _ = ff, fo, fs, fL, fN, f2, f4
	ae = 0
	cv = m.G0
	g = cv - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cx = Fn20655(m, l0, l1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto d
	}
	h = Fn20656(m, l0, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aU == 176 {
		goto G
	}
	aV = aU
H:
	aW = aV & 255
	if aW != 177 {
		goto I
	}
	aX = F
J:
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	c = cD
K:
	af = c << 2
	ct = base.I64_extend_i32_u(af)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aY != 0 {
		goto L
	}
	cG = Fn19863(m, ct)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d = cG
M:
	if d == 0 {
		goto m
	}
	if af == 0 {
		goto m
	}
	base.MemoryFill(m, d, int32(0), af)
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if cI == 0 {
		goto N
	}
	j = aZ
O:
	if d == 0 {
		goto g
	}
	if j == 0 {
		goto n
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)+356))
	if uint32(fA) <= uint32(d) {
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(j)+348))
	if uint32(fB) <= uint32(d) {
		goto P
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)+352))
	if uint32(d) < uint32(fD) {
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	*(*int32)(unsafe.Add(a, uint32(j)+336)) = d
g:
	if h == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto p
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l)+356))
	if uint32(fR) <= uint32(h) {
		goto q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l)+348))
	if uint32(fS) <= uint32(h) {
		goto Q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l)+352))
	if uint32(h) < uint32(fU) {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)+336))
	*(*int32)(unsafe.Add(a, uint32(h))) = fV
	*(*int32)(unsafe.Add(a, uint32(l)+336)) = h
d:
	m.G0 = g + 16
	return
a:
	return
G:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	aV = cA
	goto H
I:
	if aW != 139 {
		c = 1
		goto K
	}
	cB = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aX = cB
	goto J
L:
	cE = Fn19876(m, aY, ct)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d = cE
	goto M
N:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = base.B2i32(l2 != l3)
	if l2 != l3 {
		goto R
	}
	a1 = 0
S:
	a2 = Fn20657(m, l0, l1, 3, a1, d, g+4)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cL = cK & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cL)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ag == 176 {
		goto T
	}
	a3 = ag
U:
	a4 = a3 & 255
	if a4 != 177 {
		goto V
	}
	a5 = f
W:
	cO = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	G = *(*int32)(unsafe.Add(a, uint32(cO)))
	if G != 1 {
		goto X
	}
Y:
	cP = Fn20643(m, l0, f, g+8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e = cP
i:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cX = cW&65407 | cw&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cX)
	switch a2 - 1 {
	case 0:
		k = e
		goto j
	default:
	case 4:
		goto Z
	}
	at = 0
	dG = Fn20477(m, b, 98, e, c, at, h, c)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if c <= 0 {
		bz = at
		goto r
	}
	L = at
	au = d
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(au)))
	if L != dI {
		bz = L
		goto r
	}
	by = L + 1
	if c != by {
		L = by
		au = au + 4
		goto aa
	}
	k = e
j:
	if l2 != l3 {
		goto ab
	}
	aA = l2
	aB = ae
ac:
	if 0 < c {
		goto ad
	}
ae:
	if a2 == 1 {
		goto af
	}
	if a0 == 0 {
		goto ag
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eu = Fn20061(m, b, 29, bY, 0, k, c)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	o = bY
	aK = eu
s:
	if c != 1 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aL == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ew <= aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM + 1
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = ez + aM*20
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(B))) = 52
k:
	if l2 != l3 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eA <= aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN + 1
	eD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = eD + aN*20
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(T))) = 9
t:
	if aB == 0 {
		goto u
	}
	b2 = aB ^ -1
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(U)+64))
	eF = *(*int32)(unsafe.Add(a, uint32(U)+68))
	if eE+eF < 0 {
		goto aj
	}
	eH = *(*int32)(unsafe.Add(a, uint32(U)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eH+b2<<2))) = eI
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eJ <= V {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V + 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = eM + V*20
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = b3
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C))) = 36
	b4 = V
al:
	if 2 <= c {
		goto am
	}
	if c <= 0 {
		cj = l2
		goto an
	}
	aO = l2
ao:
	b6 = l0 + 136
	W = d
	X = 8
	b7 = c
ap:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if b8 == 0 {
		goto aq
	}
	ca = b8 - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ca)
	eP = *(*int32)(unsafe.Add(a, uint32(b6+ca&255<<2)))
	s = eP
ar:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aP == 176 {
		goto as
	}
	cb = aP
at:
	cc = cb & 255
	if cc != 177 {
		goto au
	}
	cd = f
av:
	eS = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if eT < 2 {
		t = f
		goto v
	}
	if aP != 139 {
		goto aw
	}
ax:
	eV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ce = eV
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+X)))
	t = eX
v:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if eY&16 == 0 {
		goto az
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if eZ&2 != 0 {
		goto aA
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(e1+X)))
	if Y != 0 {
		goto aB
	}
aC:
	cf = Fn20086(m, l0, t)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if cf != 0 {
		cg = cf
		goto aD
	}
	Z = Y
l:
	e4 = Fn20086(m, l0, Z)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cg = e4
aD:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e6 <= aQ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = e9 + aQ*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D))) = 96
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(W)))
	fb = Fn20477(m, b, 53, fa+k, aO, s, cg, -2)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if s == 0 {
		goto w
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(aR) {
		goto w
	}
	fd = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(b6+aR<<2))) = s
w:
	ci = b7 - 1
	if ci != 0 {
		W = W + 4
		X = X + 16
		b7 = ci
		goto ap
	}
	cj = aO
an:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fe <= aS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS + 1
	fh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aa = fh + aS*20
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(aa))) = 9
aH:
	if c < 2 {
		goto x
	}
	cm = cj ^ -1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	if fi+fj < 0 {
		goto aI
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fm+cm<<2))) = cn
	ac = cn
aJ:
	co = b4 + 1
	fn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fn <= ac {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac + 1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = fq + ac*20
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(E))) = 40
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fr <= aT {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT + 1
	fu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = fu + aT*20
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(ad))) = 9
x:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(b)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+87)))
	if fx != 0 {
		goto aN
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cs = fy + aK*20
aO:
	*(*int32)(unsafe.Add(a, uint32(cs)+8)) = fv
e:
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = fz
	goto O
R:
	a1 = g + 12
	goto S
X:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	if ag == 139 {
		goto aP
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a6 + G
	ah = a6 + 1
	if G <= 0 {
		e = ah
		goto i
	}
	ai = 8
	aj = ah
	a7 = G
aQ:
	cT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+ai)))
	Fn20599(m, l0, cU, aj)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a8 = 1
	a9 = a7 - a8
	if a9 != 0 {
		ai = ai + 16
		aj = aj + a8
		a7 = a9
		goto aQ
	}
	e = ah
	goto i
T:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a3 = cM
	goto U
V:
	if a4 != 139 {
		goto Y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a5 = cN
	goto W
aP:
	cR = Fn20642(m, l0, f)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e = cR
	goto i
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bb = ba - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bb
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = Fn20086(m, l0, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if l2 == l3 {
		i = 0
		goto y
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bd == 0 {
		goto aR
	}
	bf = bd - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bf)
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+bf&255<<2)+136))
	u = c1
aS:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c2 <= ak {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = c5 + ak*20
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v))) = 103
	i = u
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < c6 {
		goto aU
	}
aV:
	if i == 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ds <= aq {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	dv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = dv + aq*20
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x))) = 51
aX:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dw <= ar {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar + 1
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = dz + ar*20
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(J))) = 9
z:
	bw = 0
	bx = bw - ba
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(K)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if dA+dB < bw {
		goto aZ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)+72))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(dD+bx<<2))) = dE
a0:
	if i == 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(as) {
		goto e
	}
	dF = as + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l0+as<<2)+136)) = i
	goto e
aR:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	be = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = be
	u = be
	goto aS
aT:
	c3 = Fn20060(m, b, 103, e, e, u)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	i = u
	goto y
aU:
	I = 0
a1:
	bg = H + 8 + I<<4
	c7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	q = Fn20643(m, l0, c7, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	bh = bg
a2:
	r = *(*int32)(unsafe.Add(a, uint32(bh)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 2 <= uint32(al-173) {
		goto a3
	}
	bh = r + 12
	goto a2
b:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl == 0 {
		goto A
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ap) {
		goto A
	}
	dh = ap + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(l0+136+ap<<2))) = bl
A:
	if a0 == 0 {
		goto a4
	}
a5:
	if q == e {
		goto a6
	}
	bm = 54
a7:
	dj = Fn20477(m, b, bm, e, bb, q, bc, -2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn <= 0 {
		goto B
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bq = bn
	br = dl
a8:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dq = base.I32_extend8_s(br)
	*(*uint16)(unsafe.Add(a, uint32(dp+bq*20-18))) = uint16(dq)
B:
	bs = I + 1
	dr = *(*int32)(unsafe.Add(a, uint32(H)))
	if bs < dr {
		I = bs
		goto a1
	}
	goto aV
a3:
	if al == 176 {
		goto a9
	}
	bi = al
ba:
	bj = bi & 255
	switch bj - 154 {
	case 0, 1, 2:
		goto b
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto h
	case 14:
		goto bb
	default:
	}
	if bj == 118 {
		goto b
	}
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dd <= ao {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao + 1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = dg + ao*20
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w))) = 103
	goto b
bb:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if da&32 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if am == 0 {
		goto h
	}
	an = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	if an < 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bk == 0 {
		goto b
	}
	db = int32(*(*int16)(unsafe.Add(a, uint32(am)+34)))
	if db <= an {
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bk+an*12)+4)))
	if dc&15 != 0 {
		goto b
	}
	goto h
a9:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bi = c9
	goto ba
bc:
	de = Fn20060(m, b, 103, i, q, i)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
bd:
	if q == e {
		goto be
	}
	bo = 53
bf:
	dm = Fn20477(m, b, bo, e, l2, q, bc, -2)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp <= 0 {
		goto B
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bq = bp
	br = do | 16
	goto a8
a4:
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	if di-1 <= I {
		goto bd
	}
	goto a5
a6:
	bm = 52
	goto a7
be:
	bo = 51
	goto bf
aW:
	dt = Fn20060(m, b, 51, i, l3, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aX
aY:
	bu = 0
	dx = Fn20060(m, b, 9, bu, l2, bu)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto z
aZ:
	Fn20617(m, K, b, bx)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto a0
r:
	if bz == c {
		k = e
		goto j
	}
	if c == 1 {
		goto bg
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c <= bD {
		goto bh
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bF + c
	av = bF + 1
bi:
	if c <= 0 {
		bL = av
		goto bj
	}
	N = av
C:
	O = e
	aw = d
	bG = c
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(aw)))
	bH = dL + N
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dM <= ax {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = dP + ax*20
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(y))) = 82
bm:
	bJ = 1
	bK = bG - bJ
	if bK != 0 {
		O = O + bJ
		aw = aw + 4
		bG = bK
		goto bk
	}
	bL = N
bj:
	if e == 0 {
		goto D
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(ay) {
		goto D
	}
	dQ = ay + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(l0+ay<<2)+136)) = e
D:
	k = bL
	goto j
bg:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if bA != 0 {
		bC = bA - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bC)
		dK = *(*int32)(unsafe.Add(a, uint32(l0+bC&255<<2)+136))
		N = dK
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bB = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bB
	N = bB
	goto C
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bD - c
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bE + c
	av = bE
	goto bi
bl:
	dN = Fn20060(m, b, 82, O, bH, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto bm
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = dR - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = az
	aA = az
	aB = az
	goto ac
ad:
	P = 0
bn:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC == 176 {
		goto bo
	}
	bM = aC
bp:
	bN = bM & 255
	if bN != 177 {
		goto bq
	}
	bO = n
br:
	dU = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if dV < 2 {
		aD = n
		goto E
	}
	if aC != 139 {
		goto bs
	}
bt:
	dX = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bP = dX
bu:
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+P<<4)+8))
	aD = dZ
E:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d0 != 0 {
		goto e
	}
	p = aD
bv:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 2 <= uint32(aE-173) {
		goto bw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)+12))
	p = ea
	goto bv
bo:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	bM = dS
	goto bp
bq:
	if bN != 139 {
		aD = n
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bO = dT
	goto br
bs:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if dW != 139 {
		bP = n
		goto bu
	}
	goto bt
bw:
	if aE == 176 {
		goto bx
	}
	bQ = aE
by:
	bR = bQ & 255
	switch bR - 154 {
	case 0, 1, 2:
		goto c
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto f
	case 14:
		goto bz
	default:
	}
	if bR != 118 {
		goto f
	}
c:
	bV = P + 1
	if bV != c {
		P = bV
		goto bn
	}
	goto ae
f:
	d5 = *(*int32)(unsafe.Add(a, uint32(d+P<<2)))
	bT = d5 + k
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d6 <= aH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = d9 + aH*20
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(z))) = 51
	goto c
bz:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if d2&32 != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if aF == 0 {
		goto f
	}
	aG = int32(*(*int16)(unsafe.Add(a, uint32(p)+32)))
	if aG < 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bS == 0 {
		goto c
	}
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(aF)+34)))
	if d3 <= aG {
		goto c
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bS+aG*12)+4)))
	if d4&15 != 0 {
		goto c
	}
	goto f
bx:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	bQ = d1
	goto by
bA:
	d7 = Fn20060(m, b, 51, bT, aA, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto c
af:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eb <= aI {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = ee + aI*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(A))) = 30
bC:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ef <= R {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R + 1
	ei = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = ei + R*20
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(S)+1)) = cu
	ej = 9
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ej)
	*(*int64)(unsafe.Add(a, uint32(S)+9)) = cu
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	o = Q
	aK = R
	goto s
bB:
	ec = Fn20060(m, b, 30, Q, l2, k)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto bC
bD:
	aJ = 0
	eg = Fn20060(m, b, 9, aJ, aJ, aJ)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	o = Q
	aK = eg
	goto s
ag:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ek&2 == 0 {
		goto F
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+87)))
	if em != 0 {
		goto bE
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bW = en + eo*20
bF:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if bX <= 0 {
		goto F
	}
	ep = Fn20061(m, b, 66, bX, l2, k, c)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
F:
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = Fn20061(m, b, 28, er, l2, k, c)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto e
bE:
	bW = 25702520
	goto bF
ah:
	ex = Fn20060(m, b, 52, aL, l2, 0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto k
ai:
	b0 = 0
	eB = Fn20060(m, b, 9, b0, l2, b0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto t
aj:
	Fn20617(m, U, b, b2)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto u
ak:
	eK = Fn20060(m, b, 36, o, l2, 0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	b4 = eK
	goto al
am:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b5 = eN - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b5
	aO = b5
	goto ao
aq:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b9 = eO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b9
	s = b9
	goto ar
as:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cb = eQ
	goto at
au:
	if cc != 139 {
		t = f
		goto v
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cd = eR
	goto av
aw:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if eU != 139 {
		ce = f
		goto ay
	}
	goto ax
az:
	Z = t
	goto l
aA:
	Z = t
	goto l
aB:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+5)))
	if e2&2 != 0 {
		Z = Y
		goto l
	}
	goto aC
aE:
	e7 = Fn20060(m, b, 96, o, ch, s)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto aF
aG:
	ck = 0
	ff = Fn20060(m, b, 9, ck, l3, ck)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto aH
aI:
	Fn20617(m, ab, b, cm)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ac = fl
	goto aJ
aK:
	fo = Fn20060(m, b, 40, o, co, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto aL
aM:
	cq = 0
	fs = Fn20060(m, b, 9, cq, l2, cq)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto x
aN:
	cs = 25702520
	goto aO
n:
	fH = *(*int32)(unsafe.Add(a, _consts[95]))
	if fH != 0 {
		goto bG
	}
bH:
	fP = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[fP].(func(*base.Module, int32))(m, d)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto g
o:
	fF = *(*int32)(unsafe.Add(a, uint32(j)+528))
	if fF == 0 {
		goto n
	}
	Fn19856(m, j, d)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto g
P:
	fC = *(*int32)(unsafe.Add(a, uint32(j)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = fC
	*(*int32)(unsafe.Add(a, uint32(j)+344)) = d
	goto g
bG:
	fI = *(*int32)(unsafe.Add(a, _consts[97]))
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = 25702016
	fM = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = fM - fJ
	fN = 25702052
	fO = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = fO - 1
	goto bH
p:
	fY = *(*int32)(unsafe.Add(a, _consts[95]))
	if fY != 0 {
		goto bI
	}
bJ:
	f6 = *(*int32)(unsafe.Add(a, _consts[96]))
	m.T0[f6].(func(*base.Module, int32))(m, h)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto d
q:
	fW = *(*int32)(unsafe.Add(a, uint32(l)+528))
	if fW == 0 {
		goto p
	}
	Fn19856(m, l, h)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto d
Q:
	fT = *(*int32)(unsafe.Add(a, uint32(l)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = fT
	*(*int32)(unsafe.Add(a, uint32(l)+344)) = h
	goto d
bI:
	fZ = *(*int32)(unsafe.Add(a, _consts[97]))
	f0 = m.T0[fZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = 25702016
	f3 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = f3 - f0
	f4 = 25702052
	f5 = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = f5 - 1
	goto bJ
}
func Fn21416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, iS, b, iT, ej, ek, iU, el, s, f, t, A, B, u, v, w int32
	var x, em, aU, ck, aV, en, Y, eo, iV, aW, cl, ep, eq, er, es, iW int32
	var aX, et, eu, ev, iX, cm, ew, cn, ex, ey, ez, eA, iY, eB, eC, aY int32
	var co, aZ, eD, Z, eE, iZ, a0, cp, eF, eG, eH, eI, i0, a1, eJ, eK int32
	var eL, au, cq, eM, cr, eN, eO, a2, i1, eP, i2, i3, i4, eQ, i5, i6 int32
	var i7, eR, i8, i9, av, eS, cs, aa, ct, aw, eT, cu, eU, eV, a3, a4 int32
	var eW, eX, ja, eY, cv, ab, cw, ax, eZ, cx, e0, e1, a5, a6, e2, e3 int32
	var jb, e4, jc, jd, e5, e6, e7, je, jf, jg, e8, jh, ji, jj, jk, e9 int32
	var jl, jm, fa, fb, fc, jn, jo, jp, fd, jq, jr, fe, ff, fg, js, jt int32
	var ju, fh, jv, jw, fi, fj, fk, jx, jy, jz, fl, fm, fn, jA, a7, fo int32
	var fp, jB, jC, jD, V, a8, cy, fq, cz, cA, cB, cC, fr, jE, jF, jG int32
	var fs, cD, cE, a9, ft, cF, cG, cH, jH, jI, jJ, ba, fu, fv, H, jK int32
	var fw, cI, jL, cJ, bb, fx, fy, cK, ac, cL, ay, fz, cM, fA, fB, bc int32
	var bd, fC, fD, jM, fE, jN, cN, K, be, ad, bf, cO, cP, cQ, fF, jO int32
	var jP, jQ, fG, cR, cS, bg, fH, bh, bi, bj, jR, jS, jT, fI, bk, jU int32
	var jV, jW, fJ, jX, jY, fK, cT, jZ, fL, fM, fN, fO, fP, j0, j1, j2 int32
	var fQ, j3, cU, j4, fR, fS, fT, fU, fV, fW, bl, fX, fY, cV, fZ, j5 int32
	var az, j6, f0, f1, f2, j7, j8, j9, f3, aA, ka, f4, kb, kc, kd, ke int32
	var aB, kf, f5, f6, f7, kg, kh, ki, f8, kj, kk, kl, g, h, i, j int32
	var n, o, k, p, q, f9, ga, km, gb, gc, kn, aC, ae, gd, ko, kp int32
	var ge, kq, cW, gf, gg, cX, af, cY, aD, gh, cZ, gi, gj, bm, bn, gk int32
	var gl, kr, ks, c0, kt, gm, c, c1, ku, kv, L, c2, kw, kx, c3, c4 int32
	var gn, ky, gp, gq, gr, c5, c6, kz, c7, gs, bo, d, gt, kA, kB, gu int32
	var gv, gw, gx, gy, kC, gz, gA, c8, ag, c9, aE, gB, da, gC, gD, bp int32
	var bq, gE, gF, kD, gG, gH, db, ah, dc, aF, gI, dd, gJ, gK, br, bs int32
	var gL, gM, kE, gN, gO, gP, de, kF, gQ, gR, kG, df, gS, bt, kH, kI int32
	var kJ, kK, gT, kL, kM, dg, kN, gU, kO, kP, aG, kQ, kR, bu, bv, dh int32
	var di, dj, gV, kS, kT, kU, gW, dk, dl, bw, gX, bx, by, bz, kV, kW int32
	var kX, gY, bA, kY, kZ, gZ, g0, g1, g2, g3, g4, bB, g5, g6, dm, g7 int32
	var ai, k0, g8, dn, aj, do, aH, g9, dp, ha, hb, bC, bD, hc, hd, k1 int32
	var k2, he, dq, ak, dr, aI, hf, ds, hg, hh, bE, bF, hi, hj, k3, k4 int32
	var hk, k5, bG, bH, dt, du, dv, hl, k6, k7, k8, hm, dw, dx, bI, hn int32
	var bJ, bK, bL, k9, la, lb, ho, bM, lc, bN, bO, N, hp, hq, F, ld int32
	var hr, le, hs, ht, dy, hu, dz, hv, hw, hx, hy, dA, hz, dB, dC, hA int32
	var bP, aJ, hB, hC, dD, lf, hD, hE, lg, hF, dE, bQ, lh, li, lj, lk int32
	var hG, ll, lm, dF, hH, ln, lo, hI, lp, lq, hJ, lr, ls, hK, e, l int32
	var al, aK, dG, lt, lu, hL, lv, hM, hN, lw, lx, O, aL, ly, bR, hO int32
	var hP, hQ, bS, bT, dH, dI, hR, lz, lA, hS, hT, lB, dJ, hU, hV, hW int32
	var aM, dK, am, I, lC, lD, lE, bU, an, P, dL, ao, bV, dM, dN, dO int32
	var hX, lF, lG, lH, hY, dP, dQ, bW, hZ, bX, bY, bZ, lI, lJ, lK, h0 int32
	var b0, lL, aN, Q, h1, dR, ap, b1, dS, dT, dU, h2, lM, lN, lO, h3 int32
	var dV, dW, b2, h4, b3, b4, b5, lP, lQ, lR, h5, b6, lS, W, dX, lT int32
	var lU, lV, h6, h7, lW, dY, lX, dZ, h8, h9, d0, aq, d1, aO, ia, d2 int32
	var ib, ic, b7, b8, id, ie, lY, ig, aP, lZ, ih, l6, l7, l8, l9, ma int32
	var mb, mc, ar, aQ, ii, d3, d4, ij, md, me, mf, ik, il, im, in, mg int32
	var d5, mh, mi, io, aR, aS, as, b9, ca, d6, d7, mj, ip, iq, mk, ml int32
	var E, G, ir, at, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx int32
	var my, mz, mA, mB, cb, r, mC, R, aT, mD, cc, is, it, iu, cd, ce int32
	var d8, d9, iv, mE, mF, iw, ix, mG, ea, iy, J, iz, cf, eb, iA, mH int32
	var iB, mI, mJ, mK, iC, mL, iD, mM, mN, ec, mO, mP, D, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, cg int32
	var S, y, iE, ed, iF, m2, iG, iH, m3, m4, X, ee, ef, iI, T, iJ int64
	var m5, ch, m6, iK, iL, iM, ci, iN, m7, m8, m9, eg, U, iO, na, z int64
	var cj, iP, eh, iQ, nb, iR, nc, nd, ne, nf, ei, ng int64
	_, _, _ = j6, kf, ku
	C = 0
	iS = m.G0
	b = iS - 272
	m.G0 = b
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if 49 < uint32(iT) {
		cg = C
		goto n
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	ej = l5 & 4
	ek = l5 & 1
	if ek != 0 {
		goto aE
	}
	gf = 9004771
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if gg == 0 {
		goto aF
	}
	cX = l2 + 1
	af = gf
	cY = 9
	aD = gg
aG:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aD != gh {
		bm = af
		bn = aD
		goto o
	}
	if gh == 0 {
		bm = af
		bn = aD
		goto o
	}
	if cY == 0 {
		bm = af
		bn = aD
		goto o
	}
	cZ = 1
	gi = af + cZ
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if gj != 0 {
		cX = cX + cZ
		af = gi
		cY = cY - cZ
		aD = gj
		goto aG
	}
	bm = gi
	bn = 0
o:
	gk = bm
	gl = bn
aH:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	if gl-kr == 0 {
		goto aI
	}
	c0 = l2
aJ:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if kt == 35 {
		e = C
		l = C
		goto c
	}
	gm = b + 128
	c = c0
	c1 = C
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	ku = 9350793
	kv = m.G0
	L = kv - 32
	m.G0 = L
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if c2 != 0 {
		goto aL
	}
aM:
	kx = Fn27947(m, c, base.I32_extend8_s(c2))
	a = m.M
	bo = kx
p:
	m.G0 = L + 32
	d = bo - c
	gt = c + d
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	switch c1 {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		aG = c
		goto R
	case 4:
		goto aQ
	case 5:
		goto aR
	case 6:
		goto aS
	default:
		N = c1
	}
h:
	hp = N + 1
	if kA&255 == 9 {
		goto aT
	}
aU:
	F = 0
	switch hp - 6 {
	case 0:
		goto aV
	case 1:
		goto S
	default:
		e = F
		l = F
	}
c:
	if l == 0 {
		D = e
		goto e
	}
	if e != 0 {
		D = e
		goto e
	}
	al = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if aK&18 == 16 {
		D = al
		goto e
	}
	if aK&32 != 0 {
		goto aW
	}
aX:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1024)))
	if hL&3 == 2 {
		goto aY
	}
aZ:
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+1020))
	hM = lv + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+1020)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hM
	hN = 2
	lw = hL<<(uint(hN)%32)&4 | aK&251
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(lw)
	if l5&hN == 0 {
		goto a0
	}
a1:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aL = 0
	if O == aL {
		dJ = aL
		goto T
	}
	ly = Fn21362(m, O)
	a = m.M
	if ly != 0 {
		dJ = aL
		goto T
	}
	bR = Fn27955(m, O)
	a = m.M
	hO = Fn21413(m, O, 46, bR)
	a = m.M
	if hO == 0 {
		bS = bR
		bT = aL
		goto U
	}
	hP = Fn21413(m, O, 46, hO-O)
	a = m.M
	if hP == 0 {
		bS = bR
		bT = aL
		goto U
	}
	hQ = hP + 1
	bS = O + bR - hQ
	bT = hQ
U:
	if bS == 0 {
		goto a2
	}
	if bT != 0 {
		goto a3
	}
	dH = O
a4:
	dI = dH
	hR = 5381
a5:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	lA = int32(*(*int8)(unsafe.Add(a, uint32(lz)+uint32(_consts[101]))))
	hS = lA ^ hR*33
	hT = dI + 1
	if uint32(hT) < uint32(dH+bS) {
		dI = hT
		hR = hS
		goto a5
	}
	lB = base.I32_rem_u_s(hS, int32(63))
	dJ = lB
T:
	hU = dJ
a6:
	hV = *(*int32)(unsafe.Add(a, uint32(l1+hU<<4)))
	if hV == 0 {
		goto a7
	}
	hW = 0
	aM = hV
	dK = hW
	am = hW
a8:
	I = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(I)+32))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lE = Fn27948(m, lC, lD)
	a = m.M
	if lE != 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	an = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if an != 0 {
		goto a9
	}
	if bU != 0 {
		goto f
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if W == 0 {
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dX == 0 {
		goto f
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+60)))
	if lT&2 == 0 {
		goto f
	}
	if l5&4 != 0 {
		goto f
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if lU&2 != 0 {
		goto f
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if lV == 0 {
		goto V
	}
	h6 = 47
	h7 = Fn27947(m, W+1, h6)
	a = m.M
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(h7))))
	if lW == h6 {
		goto ba
	}
	dY = 0
bb:
	if dY == 0 {
		goto V
	}
	dZ = dY - W
bc:
	if dZ == 0 {
		goto bd
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if h8 == 0 {
		goto be
	}
	h9 = 1
	d0 = W + h9
	aq = dX
	d1 = dZ - h9
	aO = h8
bf:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if aO != ia {
		b7 = aq
		b8 = aO
		goto q
	}
	if ia == 0 {
		b7 = aq
		b8 = aO
		goto q
	}
	if d1 == 0 {
		b7 = aq
		b8 = aO
		goto q
	}
	d2 = 1
	ib = aq + d2
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if ic != 0 {
		d0 = d0 + d2
		aq = ib
		d1 = d1 - d2
		aO = ic
		goto bf
	}
	b7 = ib
	b8 = 0
q:
	id = b7
	ie = b8
bg:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	ig = ie - lY
bh:
	if ig != 0 {
		goto f
	}
	aP = 0
	if l0 == aP {
		D = aP
		goto e
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if lZ&8 == 0 {
		D = aP
		goto e
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ih != 0 {
		goto bi
	}
bj:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l8
	Fn21450(m, l0, 8842079, b+32)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	D = aP
e:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mR = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[mR].(func(*base.Module, int32))(m, mQ)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mU = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[mU].(func(*base.Module, int32))(m, mT)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mX = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[mX].(func(*base.Module, int32))(m, mW)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m0 = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[m0].(func(*base.Module, int32))(m, mZ)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	cg = D
n:
	m.G0 = b + 272
	return cg
b:
	hK = 0
	e = hK
	l = hK
	goto c
W:
	if l0 == 0 {
		goto b
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if lq&8 == 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hJ != 0 {
		goto bk
	}
bl:
	Fn21450(m, l0, 8918940, 0)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto b
r:
	if j != 0 {
		goto bm
	}
	if g == 0 {
		goto X
	}
	lo = *(*int32)(unsafe.Add(a, _consts[103]))
	hI = m.T0[lo].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hI
	if hI == 0 {
		e = aC
		l = ae
		goto c
	}
X:
	e = 0
	l = 1
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dF
	if dF == 0 {
		e = aC
		l = ae
		goto c
	}
	goto r
bn:
	if bQ != 1 {
		goto bo
	}
	hG = 1
bp:
	ll = Fn22113(m, dE, hG)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	dF = ll
	goto Y
k:
	lh = *(*int32)(unsafe.Add(a, _consts[103]))
	li = m.T0[lh].(func(*base.Module, int32) int32)(m, 9215187)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	dF = li
	goto Y
Z:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if hB != 34 {
		goto bq
	}
	hC = aJ - 1
	if hC == 0 {
		goto k
	}
	dD = bP + 1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(dD+aJ-2))))
	if lf == 34 {
		goto br
	}
	hE = hC
bs:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	hF = lg
	dE = dD
	bQ = hE
bt:
	if hF&255 == 47 {
		goto bn
	}
	goto k
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l2
	iU = Fn27955(m, l2)
	a = m.M
	if 5000 < uint32(iU) {
		e = C
		l = C
		goto c
	}
	el = b + 128
	s = l3
	y = 0
	f = C
	t = C
	A = C
	B = C
	u = C
	v = C
	w = C
	x = C
bu:
	em = b + 164
	aU = b + 156
	ck = *(*int32)(unsafe.Add(a, uint32(em)))
	aV = Fn27950(m, ck, 9155396)
	a = m.M
	if aV != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aV
	en = 2
bw:
	if en != 0 {
		g = s
		z = y
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	Y = b + 156
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if eo == 0 {
		goto s
	}
	iV = *(*int32)(unsafe.Add(a, uint32(Y)))
	aW = eo - 1
	cl = iV
bx:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if base.B2i32(ep != 32)&base.B2i32(ep != 9) == 0 {
		goto by
	}
	iW = *(*int32)(unsafe.Add(a, uint32(Y)))
	aX = aW
bz:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aX+iW))))
	if base.B2i32(et != 32)&base.B2i32(et != 9) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aX
	eu = aX - 1
	if eu != -1 {
		aX = eu
		goto bz
	}
s:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev == 0 {
		goto aa
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cm = iX
	ew = ev
bA:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if cn == 0 {
		goto aa
	}
	if uint32(cn) < 32 {
		goto ab
	}
	if cn == 127 {
		goto ab
	}
	ex = 1
	ey = ew - ex
	if ey != 0 {
		cm = cm + ex
		ew = ey
		goto bA
	}
aa:
	ez = b + 164
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if iY == 61 {
		goto bB
	}
	eB = 5
bC:
	if eB != 0 {
		goto bD
	}
	eC = b + 164
	aY = b + 148
	co = *(*int32)(unsafe.Add(a, uint32(eC)))
	aZ = Fn27950(m, co, 9350577)
	a = m.M
	if aZ != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aZ
	eD = 2
bF:
	if eD == 0 {
		goto bG
	}
bH:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	au = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if au == 0 {
		goto ac
	}
	cq = eL
	eM = au
bI:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if cr == 0 {
		goto ac
	}
	if uint32(cr) < 32 {
		goto ad
	}
	if cr == 127 {
		goto ad
	}
	eN = 1
	eO = eM - eN
	if eO != 0 {
		cq = cq + eN
		eM = eO
		goto bI
	}
ac:
	if f != 0 {
		goto bJ
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a2 != 0 {
		goto bK
	}
	goto W
bL:
	if h == 0 {
		goto b
	}
	gc = Fn22113(m, o, h)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gc
	aC = 27
	ae = 0
	if gc == ae {
		e = aC
		l = ae
		goto c
	}
	gd = Fn22113(m, p, q)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gd
	if gd == 0 {
		e = aC
		l = ae
		goto c
	}
	if i == 0 {
		goto bM
	}
	if k != 0 {
		bP = k
		aJ = i
		goto Z
	}
	goto r
d:
	f9 = b + 164
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if km == 59 {
		goto bN
	}
	gb = 5
bO:
	if gb == 0 {
		s = g
		y = z
		f = h
		t = i
		A = j
		B = n
		u = o
		v = k
		w = p
		x = q
		goto bu
	}
	goto bL
bv:
	*(*int32)(unsafe.Add(a, uint32(aU))) = ck
	*(*int32)(unsafe.Add(a, uint32(em))) = aV + ck
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aV
	en = 0
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aW
	eq = 1
	er = cl + eq
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	es = aW - eq
	if es != -1 {
		aW = es
		cl = er
		goto bx
	}
	goto s
ae:
	g = s
	z = y
	h = a2
	i = t
	j = A
	n = B
	o = av
	k = v
	p = eL
	q = au
	goto d
bJ:
	fe = b + 156
	ff = 8738387
	fg = Fn27955(m, ff)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if fg == js {
		goto bP
	}
	fh = 0
bQ:
	if fh != 0 {
		goto bR
	}
	fi = b + 156
	fj = 8675213
	fk = Fn27955(m, fj)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if fk == jx {
		goto bS
	}
	fl = 0
bT:
	if fl == 0 {
		goto af
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fm == 0 {
		goto af
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if jA == 46 {
		goto bU
	}
	V = fn
	a8 = fm
bV:
	if a8 == 9 {
		goto bW
	}
bX:
	fu = 9158226
	fv = Fn27941(m, V, 46, a8)
	a = m.M
	if fv == 0 {
		H = fu
		goto ag
	}
	if uint32(V+a8-fv) < 2 {
		H = fu
		goto ag
	}
bY:
	if s == 0 {
		goto bZ
	}
	H = s
ag:
	jK = m.G0
	fw = 16
	cI = jK - fw
	m.G0 = cI
	jL = Fn22109(m, 1, H, cI+12)
	a = m.M
	m.G0 = cI + fw
	if 0 < jL {
		goto b0
	}
	cN = Fn27955(m, H)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(cN) < uint32(K) {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ad = H + cN - K
	if be == 0 {
		goto ah
	}
	if ad == 0 {
		goto ah
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if K == 0 {
		goto b1
	}
	if bf == 0 {
		goto b2
	}
	cO = be + 1
	cP = ad
	cQ = K
	fF = bf
b3:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[101]))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[101]))))
	if jO != jQ {
		goto b4
	}
	fG = 1
	cR = cP + fG
	cS = cQ - fG
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if bg == 0 {
		bh = cR
		bi = bg
		bj = cS
		goto t
	}
	fH = 1
	if cQ != fH {
		cO = cO + fH
		cP = cR
		cQ = cS
		fF = bg
		goto b3
	}
	bh = cR
	bi = bg
	bj = cS
t:
	if bj == 0 {
		goto b5
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[101]))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[101]))))
	bk = base.B2i32(jR == jT)
u:
	if bk == 0 {
		goto i
	}
	if cN != K {
		goto b6
	}
b7:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f5 = H
	f6 = jW
	f7 = jV
b8:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	kh = kg | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(kh)
	g = f5
	z = y
	h = f
	i = t
	j = f6
	n = f7
	o = u
	k = v
	p = w
	q = x
	goto d
bD:
	*(*int64)(unsafe.Add(a, uint32(b+148))) = 0
	if f == 0 {
		goto W
	}
	e5 = b + 156
	e6 = 8805228
	e7 = Fn27955(m, e6)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e7 == je {
		goto b9
	}
	e8 = 0
ca:
	if e8 != 0 {
		goto cb
	}
	fa = b + 156
	fb = 8401484
	fc = Fn27955(m, fb)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if fc == jn {
		goto cc
	}
	fd = 0
cd:
	if fd == 0 {
		g = s
		z = y
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	jr = jq | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(jr)
	g = s
	z = y
	h = f
	i = t
	j = A
	n = B
	o = u
	k = v
	p = w
	q = x
	goto d
bK:
	if 4097 <= uint32(a2+au) {
		goto ce
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if eS == 0 {
		goto cf
	}
	cs = 9225462
	aa = av
	ct = 8
	aw = eS
cg:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aw != eT {
		a3 = aa
		a4 = aw
		goto v
	}
	if eT == 0 {
		a3 = aa
		a4 = aw
		goto v
	}
	if ct == 0 {
		a3 = aa
		a4 = aw
		goto v
	}
	cu = 1
	eU = aa + cu
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if eV != 0 {
		cs = cs + cu
		aa = eU
		ct = ct - cu
		aw = eV
		goto cg
	}
	a3 = eU
	a4 = 0
v:
	eW = a3
	eX = a4
ch:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if eX-ja != 0 {
		goto ci
	}
	e4 = 16
cj:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	jd = e4 | jc
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(jd)
	goto ae
ad:
	if l0 == 0 {
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if i4&8 == 0 {
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eQ != 0 {
		goto ck
	}
cl:
	Fn21450(m, l0, 8918760, 0)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	goto b
ab:
	if l0 == 0 {
		goto b
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if i1&8 == 0 {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eP != 0 {
		goto cm
	}
cn:
	Fn21450(m, l0, 8918800, 0)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA + 1
	eB = 0
	goto bC
bE:
	*(*int32)(unsafe.Add(a, uint32(aY))) = co
	*(*int32)(unsafe.Add(a, uint32(eC))) = aZ + co
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aZ
	eD = 0
	goto bF
bG:
	Z = b + 148
	eE = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if eE == 0 {
		goto w
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	a0 = eE - 1
	cp = iZ
co:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if base.B2i32(eF != 32)&base.B2i32(eF != 9) == 0 {
		goto cp
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a1 = a0
cq:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1+i0))))
	if base.B2i32(eJ != 32)&base.B2i32(eJ != 9) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a1
	eK = a1 - 1
	if eK != -1 {
		a1 = eK
		goto cq
	}
w:
	goto bH
cp:
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = a0
	eG = 1
	eH = cp + eG
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	eI = a0 - eG
	if eI != -1 {
		a0 = eI
		cp = eH
		goto co
	}
	goto w
cm:
	i2 = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if i2 <= 0 {
		goto b
	}
	goto cn
a:
	return 0
ck:
	i5 = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	if i5 <= 0 {
		goto b
	}
	goto cl
ce:
	if l0 == 0 {
		goto b
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if i7&8 == 0 {
		goto b
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eR != 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	Fn21450(m, l0, 8540038, b+48)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto b
cr:
	i8 = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if i8 <= 0 {
		goto b
	}
	goto cs
cf:
	eW = av
	eX = 0
	goto ch
ci:
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if eY == 0 {
		goto ct
	}
	cv = 9225395
	ab = av
	cw = 6
	ax = eY
cu:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ax != eZ {
		a5 = ab
		a6 = ax
		goto x
	}
	if eZ == 0 {
		a5 = ab
		a6 = ax
		goto x
	}
	if cw == 0 {
		a5 = ab
		a6 = ax
		goto x
	}
	cx = 1
	e0 = ab + cx
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if e1 != 0 {
		cv = cv + cx
		ab = e0
		cw = cw - cx
		ax = e1
		goto cu
	}
	a5 = e0
	a6 = 0
x:
	e2 = a5
	e3 = a6
cv:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if e3-jb != 0 {
		goto ae
	}
	e4 = 32
	goto cj
ct:
	e2 = av
	e3 = 0
	goto cv
b9:
	jf = *(*int32)(unsafe.Add(a, uint32(e5)))
	jg = Fn21887(m, jf, e6, e7)
	a = m.M
	e8 = base.B2i32(jg != 0)
	goto ca
cb:
	if ej == 0 {
		goto cw
	}
cx:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	jj = ji | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(jj)
	g = s
	z = y
	h = f
	i = t
	j = A
	n = B
	o = u
	k = v
	p = w
	q = x
	goto d
cy:
	if l0 == 0 {
		goto b
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if jk&8 == 0 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e9 != 0 {
		goto cz
	}
cA:
	Fn21450(m, l0, 9266244, 0)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto b
cw:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1024)))
	if jh&1 != 0 {
		goto cy
	}
	goto cx
cz:
	jl = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	if jl <= 0 {
		goto b
	}
	goto cA
cc:
	jo = *(*int32)(unsafe.Add(a, uint32(fa)))
	jp = Fn21887(m, jo, fb, fc)
	a = m.M
	fd = base.B2i32(jp != 0)
	goto cd
bP:
	jt = *(*int32)(unsafe.Add(a, uint32(fe)))
	ju = Fn21887(m, jt, ff, fg)
	a = m.M
	fh = base.B2i32(ju != 0)
	goto bQ
bR:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g = s
	z = y
	h = f
	i = jw
	j = A
	n = B
	o = u
	k = jv
	p = w
	q = x
	goto d
i:
	if l0 == 0 {
		goto b
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ki&8 == 0 {
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if f8 != 0 {
		goto cB
	}
cC:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kk
	Fn21450(m, l0, 8572717, b - -64)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto b
af:
	fN = b + 156
	fO = 8849649
	fP = Fn27955(m, fO)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if fP == j0 {
		goto cD
	}
	fQ = 0
cE:
	if fQ == 0 {
		goto ai
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if j3 == 0 {
		goto ai
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cU
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if j4 == 34 {
		goto cF
	}
cG:
	fR = b + 176
	iE = 0
	*(*int64)(unsafe.Add(a, uint32(el))) = iE
	fS = 8
	fT = *(*int32)(unsafe.Add(a, uint32(fR)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if uint32((fU-58)&255) < 246 {
		cV = fS
		goto aj
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[106]))))
	if fV == 0 {
		cV = fS
		goto aj
	}
	fW = fV
	bl = fT + 1
	ed = iE
cH:
	iF = base.I64_extend_i32_u(fW) & 15
	m2 = base.I64_div_s(9223372036854775807-iF, int64(10))
	if m2 < ed {
		goto cI
	}
	iG = ed*10 + iF
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32((fX-58)&255) < 246 {
		goto cJ
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[106]))))
	if fY != 0 {
		fW = fY
		bl = bl + 1
		ed = iG
		goto cH
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(fR))) = bl
	*(*int64)(unsafe.Add(a, uint32(el))) = iG
	cV = 0
aj:
	fZ = cV
cK:
	if y == 0 {
		goto cL
	}
	X = y
cM:
	switch fZ {
	case 0:
		goto cN
	default:
	case 7:
		T = 9223372036854775807
		goto y
	}
	T = 1
y:
	if 9223372036820215776 < X {
		ch = T
		goto z
	}
	if T == 0 {
		ch = T
		goto z
	}
	if T <= X+34560000 {
		ch = T
		goto z
	}
	iJ = X + 34560030
	m5 = base.I64_rem_s(iJ, int64(60))
	ch = iJ - m5
z:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	g = s
	z = X
	h = f
	i = t
	j = A
	n = B
	o = u
	k = v
	p = w
	q = x
	goto d
bS:
	jy = *(*int32)(unsafe.Add(a, uint32(fi)))
	jz = Fn21887(m, jy, fj, fk)
	a = m.M
	fl = base.B2i32(jz != 0)
	goto bT
bU:
	a7 = b + 148
	fo = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if fo != 0 {
		goto cO
	}
cP:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	V = jD
	a8 = jC
	goto bV
cO:
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = fo - fp
	jB = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = jB + fp
	goto cP
bZ:
	fJ = 0
	jX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jY = m.G0
	fK = 16
	cT = jY - fK
	m.G0 = cT
	jZ = Fn22109(m, 1, jX, cT+12)
	a = m.M
	m.G0 = cT + fK
	fL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if base.B2i32(fJ < jZ) == 0 {
		f5 = fJ
		f6 = fM
		f7 = fL
		goto b8
	}
	g = 0
	z = y
	h = f
	i = t
	j = fM
	n = fL
	o = u
	k = v
	p = w
	q = x
	goto d
bW:
	cy = 8438660
	fq = 9
	if V == 0 {
		goto cQ
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cz == 0 {
		goto cR
	}
	cA = V + 1
	cB = cy
	cC = fq
	fr = cz
cS:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[101]))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[101]))))
	if jE != jG {
		goto cT
	}
	fs = 1
	cD = cB + fs
	cE = cC - fs
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if a9 == 0 {
		cF = cD
		cG = a9
		cH = cE
		goto ak
	}
	ft = 1
	if cC != ft {
		cA = cA + ft
		cB = cD
		cC = cE
		fr = a9
		goto cS
	}
	cF = cD
	cG = a9
	cH = cE
ak:
	if cH == 0 {
		goto cU
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[101]))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[101]))))
	ba = base.B2i32(jH == jJ)
A:
	if ba != 0 {
		goto bY
	}
	goto bX
cQ:
	ba = base.B2i32(V|cy == 0) & 1
	goto A
cR:
	cF = cy
	cG = cz
	cH = fq
	goto ak
cT:
	ba = 0
	goto A
cU:
	ba = 1
	goto A
b0:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bb == 0 {
		goto cV
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if fx == 0 {
		goto cW
	}
	fy = 1
	cK = cJ + fy
	ac = H
	cL = bb - fy
	ay = fx
cX:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ay != fz {
		bc = ac
		bd = ay
		goto B
	}
	if fz == 0 {
		bc = ac
		bd = ay
		goto B
	}
	if cL == 0 {
		bc = ac
		bd = ay
		goto B
	}
	cM = 1
	fA = ac + cM
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if fB != 0 {
		cK = cK + cM
		ac = fA
		cL = cL - cM
		ay = fB
		goto cX
	}
	bc = fA
	bd = 0
B:
	fC = bc
	fD = bd
cY:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	fE = fD - jM
cZ:
	if fE != 0 {
		goto i
	}
	jN = Fn27955(m, H)
	a = m.M
	if jN == bb {
		g = H
		z = y
		h = f
		i = t
		j = bb
		n = cJ
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	goto i
cV:
	fE = 0
	goto cZ
cW:
	fC = H
	fD = 0
	goto cY
ah:
	fI = 0
	bk = base.B2i32(be|ad == fI) & base.B2i32(K != fI)
	goto u
b1:
	bh = ad
	bi = bf
	bj = K
	goto t
b2:
	bh = ad
	bi = bf
	bj = K
	goto t
b4:
	bk = 0
	goto u
b5:
	bk = 1
	goto u
b6:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ad-1))))
	if jU != 46 {
		goto i
	}
	goto b7
ai:
	f0 = b + 156
	f1 = 8544516
	f2 = Fn27955(m, f1)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	if f2 == j7 {
		goto c0
	}
	f3 = 0
c1:
	if f3 == 0 {
		g = s
		z = y
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aA == 0 {
		g = s
		z = y
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if m6 != 0 {
		g = s
		z = y
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	if 79 < uint32(aA) {
		g = s
		z = y
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	iK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iK
	if aA != 0 {
		goto c2
	}
c3:
	f4 = b + 176
	kb = 0
	*(*uint8)(unsafe.Add(a, uint32(f4+aA))) = uint8(kb)
	kc = Fn21683(m, f4, b+168)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		ci = iK
		goto al
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if iL != 0 {
		ci = iL
		goto al
	}
	iM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iM
	ci = iM
al:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	if y == 0 {
		goto c4
	}
	eg = ci
	U = y
c5:
	if 9223372036820215776 < U {
		g = s
		z = U
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	if eg == 0 {
		g = s
		z = U
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	if eg <= U+34560000 {
		g = s
		z = U
		h = f
		i = t
		j = A
		n = B
		o = u
		k = v
		p = w
		q = x
		goto d
	}
	iO = U + 34560030
	na = base.I64_rem_s(iO, int64(60))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iO - na
	g = s
	z = U
	h = f
	i = t
	j = A
	n = B
	o = u
	k = v
	p = w
	q = x
	goto d
cD:
	j1 = *(*int32)(unsafe.Add(a, uint32(fN)))
	j2 = Fn21887(m, j1, fO, fP)
	a = m.M
	fQ = base.B2i32(j2 != 0)
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cU + 1
	goto cG
cI:
	fZ = 7
	goto cK
cL:
	j5 = m.G0
	az = j5 - 16
	m.G0 = az
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	iH = 1000000000
	j6 = Fn27713(m, 0, iH, az+8)
	a = m.M
	m3 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	m4 = base.I64_div_u_s(m3, iH)
	m.G0 = az + 16
	X = m4
	goto cM
cN:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if ee == 0 {
		goto c6
	}
	ef = ee + X
	if base.B2i32(ee < 0)^base.B2i32(ef < X) != 0 {
		goto c7
	}
	iI = ef
c8:
	T = iI
	goto y
c6:
	T = 1
	goto y
c7:
	iI = ef>>63 ^ int64(-9223372036854775807-1)
	goto c8
c0:
	j8 = *(*int32)(unsafe.Add(a, uint32(f0)))
	j9 = Fn21887(m, j8, f1, f2)
	a = m.M
	f3 = base.B2i32(j9 != 0)
	goto c1
c2:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+148))
	base.MemoryCopy(m, b+176, ka, aA)
	goto c3
c4:
	ke = m.G0
	aB = ke - 16
	m.G0 = aB
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 0
	iN = 1000000000
	kf = Fn27713(m, 0, iN, aB+8)
	a = m.M
	m7 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	m8 = base.I64_div_u_s(m7, iN)
	m.G0 = aB + 16
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	eg = m9
	U = m8
	goto c5
cB:
	kj = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	if kj <= 0 {
		goto b
	}
	goto cC
bN:
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga + 1
	gb = 0
	goto bO
bM:
	if l4 == 0 {
		goto r
	}
	kp = Fn27955(m, l4)
	a = m.M
	ge = Fn27943(m, l4, 47, kp+1)
	a = m.M
	if ge != 0 {
		goto c9
	}
	kq = Fn27955(m, l4)
	a = m.M
	cW = kq
da:
	if cW == 0 {
		goto k
	}
	bP = l4
	aJ = cW
	goto Z
c9:
	cW = ge - l4 + 1
	goto da
aF:
	gk = gf
	gl = 0
	goto aH
aI:
	ks = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ks)
	c0 = l2 + 10
	goto aJ
db:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cj
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cj
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(L))) = cj
	c3 = 9350794
	c4 = c2
dc:
	gn = L + int32(uint32(c4)>>3)&28
	ky = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = 1
	*(*int32)(unsafe.Add(a, uint32(gn))) = int32(int64(ky) | int64(gp<<(uint(c4)%32)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if gq != 0 {
		c3 = c3 + gp
		c4 = gq
		goto dc
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gr == 0 {
		bo = c
		goto p
	}
	c5 = c
	c6 = gr
dd:
	kz = *(*int32)(unsafe.Add(a, uint32(L+int32(uint32(c6)>>3)&28)))
	if int32(uint32(kz)>>(uint(c6)%32))&1 != 0 {
		bo = c5
		goto p
	}
	c7 = c5 + 1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if gs != 0 {
		c5 = c7
		c6 = gs
		goto dd
	}
	bo = c7
	goto p
aL:
	kw = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if kw != 0 {
		goto db
	}
	goto aM
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bO)
	N = bN
	goto h
aO:
	bG = 9102907
	if c == 0 {
		goto de
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d == 0 {
		goto df
	}
	if bH == 0 {
		goto dg
	}
	dt = c + 1
	du = bG
	dv = d
	hl = bH
dh:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[101]))))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+uint32(_consts[101]))))
	if k6 != k8 {
		goto di
	}
	hm = 1
	dw = du + hm
	dx = dv - hm
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if bI == 0 {
		bJ = dw
		bK = bI
		bL = dx
		goto C
	}
	hn = 1
	if dv != hn {
		dt = dt + hn
		du = dw
		dv = dx
		hl = bI
		goto dh
	}
	bJ = dw
	bK = bI
	bL = dx
C:
	if bL == 0 {
		goto dj
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[101]))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(la)+uint32(_consts[101]))))
	bM = base.B2i32(k9 == lb)
D:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bN = 1
	bO = lc&-2 | base.B2i32(bM != 0)
	goto l
E:
	e = 27
	l = 0
	goto c
aS:
	hk = Fn22113(m, c, d)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hk
	if hk == 0 {
		goto E
	}
	N = 6
	goto h
aR:
	ai = Fn22113(m, c, d)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	if ai == 0 {
		goto E
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if g8 == 0 {
		goto dk
	}
	dn = 9225462
	aj = ai
	do = 8
	aH = g8
dl:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aH != g9 {
		bC = aj
		bD = aH
		goto F
	}
	if g9 == 0 {
		bC = aj
		bD = aH
		goto F
	}
	if do == 0 {
		bC = aj
		bD = aH
		goto F
	}
	dp = 1
	ha = aj + dp
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if hb != 0 {
		dn = dn + dp
		aj = ha
		do = do - dp
		aH = hb
		goto dl
	}
	bC = ha
	bD = 0
F:
	hc = bC
	hd = bD
dm:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	if hd-k1 == 0 {
		goto dn
	}
	he = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if he == 0 {
		goto do
	}
	dq = 9225395
	ak = ai
	dr = 6
	aI = he
dp:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aI != hf {
		bE = ak
		bF = aI
		goto G
	}
	if hf == 0 {
		bE = ak
		bF = aI
		goto G
	}
	if dr == 0 {
		bE = ak
		bF = aI
		goto G
	}
	ds = 1
	hg = ak + ds
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if hh != 0 {
		dq = dq + ds
		ak = hg
		dr = dr - ds
		aI = hh
		goto dp
	}
	bE = hg
	bF = 0
G:
	hi = bE
	hj = bF
dq:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if hj-k3 != 0 {
		goto dr
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bN = 5
	bO = k4 | 32
	goto l
aQ:
	gZ = b + 176
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(gm))) = iP
	g0 = 8
	g1 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	if uint32((g2-58)&255) < 246 {
		dm = g0
		goto am
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[106]))))
	if g3 == 0 {
		dm = g0
		goto am
	}
	g4 = g3
	bB = g1 + 1
	eh = iP
ds:
	iQ = base.I64_extend_i32_u(g4) & 15
	nb = base.I64_div_s(9223372036854775807-iQ, int64(10))
	if nb < eh {
		goto dt
	}
	iR = eh*10 + iQ
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if uint32((g5-58)&255) < 246 {
		goto du
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5)+uint32(_consts[106]))))
	if g6 != 0 {
		g4 = g6
		bB = bB + 1
		eh = iR
		goto ds
	}
du:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = bB
	*(*int64)(unsafe.Add(a, uint32(gm))) = iR
	dm = 0
am:
	g7 = dm
dv:
	if g7 != 0 {
		goto b
	}
	N = 4
	goto h
R:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	kR = kQ & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(kR)
	bu = 9102907
	if aG == 0 {
		goto dw
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if d == 0 {
		goto dx
	}
	if bv == 0 {
		goto dy
	}
	dh = aG + 1
	di = bu
	dj = d
	gV = bv
dz:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[101]))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+uint32(_consts[101]))))
	if kS != kU {
		goto dA
	}
	gW = 1
	dk = di + gW
	dl = dj - gW
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if bw == 0 {
		bx = dk
		by = bw
		bz = dl
		goto H
	}
	gX = 1
	if dj != gX {
		dh = dh + gX
		di = dk
		dj = dl
		gV = bw
		goto dz
	}
	bx = dk
	by = bw
	bz = dl
H:
	if bz == 0 {
		goto dB
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[101]))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+uint32(_consts[101]))))
	bA = base.B2i32(kV == kX)
I:
	if bA == 0 {
		goto dC
	}
	if ej == 0 {
		goto dD
	}
dE:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bN = 3
	bO = kZ | 2
	goto l
aP:
	if d == 0 {
		goto dF
	}
	gA = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if gA == 0 {
		goto dG
	}
	c8 = 9102908
	ag = c
	c9 = d - 1
	aE = gA
dH:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aE != gB {
		bp = ag
		bq = aE
		goto J
	}
	if gB == 0 {
		bp = ag
		bq = aE
		goto J
	}
	if c9 == 0 {
		bp = ag
		bq = aE
		goto J
	}
	da = 1
	gC = ag + da
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if gD != 0 {
		c8 = c8 + da
		ag = gC
		c9 = c9 - da
		aE = gD
		goto dH
	}
	bp = gC
	bq = 0
J:
	gE = bp
	gF = bq
dI:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	gG = gF - kD
dJ:
	if gG == 0 {
		goto an
	}
	if d == 0 {
		goto dK
	}
	gH = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if gH == 0 {
		goto dL
	}
	db = 9106001
	ah = c
	dc = d - 1
	aF = gH
dM:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aF != gI {
		br = ah
		bs = aF
		goto K
	}
	if gI == 0 {
		br = ah
		bs = aF
		goto K
	}
	if dc == 0 {
		br = ah
		bs = aF
		goto K
	}
	dd = 1
	gJ = ah + dd
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if gK != 0 {
		db = db + dd
		ah = gJ
		dc = dc - dd
		aF = gK
		goto dM
	}
	br = gJ
	bs = 0
K:
	gL = br
	gM = bs
dN:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	gN = gM - kE
dO:
	if gN == 0 {
		goto an
	}
	if d == 0 {
		goto L
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gO != 34 {
		goto dP
	}
	gP = d - 1
	if gP == 0 {
		goto L
	}
	de = c + 1
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(de+d-2))))
	if kF == 34 {
		goto dQ
	}
	gR = gP
dR:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	df = de
	gS = kG
	bt = gR
dS:
	if gS&255 == 47 {
		goto dT
	}
L:
	kH = *(*int32)(unsafe.Add(a, _consts[103]))
	kI = m.T0[kH].(func(*base.Module, int32) int32)(m, 9215187)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	dg = kI
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	if dg == 0 {
		goto E
	}
	N = 2
	goto h
aN:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if kB == 46 {
		goto dV
	}
	gw = c
	gx = d
dW:
	gy = Fn22113(m, gw, gx)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gy
	gz = 0
	if gy != 0 {
		N = gz
		goto h
	}
	e = 27
	l = gz
	goto c
dV:
	gu = 1
	gv = c + gu
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gv
	gw = gv
	gx = d - gu
	goto dW
an:
	kN = *(*int32)(unsafe.Add(a, _consts[103]))
	gU = m.T0[kN].(func(*base.Module, int32) int32)(m, 9215187)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gU
	if gU == 0 {
		goto dX
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aG = kP
	goto R
dF:
	gG = 0
	goto dJ
dG:
	gE = c
	gF = 0
	goto dI
dK:
	gN = 0
	goto dO
dL:
	gL = c
	gM = 0
	goto dN
dT:
	if bt != 1 {
		goto dY
	}
	gT = 1
dZ:
	kL = Fn22113(m, df, gT)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	dg = kL
	goto dU
dP:
	df = c
	gS = gO
	bt = d
	goto dS
dQ:
	gQ = d - 2
	if gQ == 0 {
		goto L
	}
	gR = gQ
	goto dR
dY:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(df+bt-1))))
	gT = bt - base.B2i32(kK == 47)
	goto dZ
dX:
	e = 27
	l = 0
	goto c
dw:
	gY = 0
	bA = base.B2i32(aG|bu == gY) & base.B2i32(d != gY)
	goto I
dx:
	bx = bu
	by = bv
	bz = d
	goto H
dy:
	bx = bu
	by = bv
	bz = d
	goto H
dA:
	bA = 0
	goto I
dB:
	bA = 1
	goto I
dC:
	N = 3
	goto h
dD:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1024)))
	if kY&1 == 0 {
		goto b
	}
	goto dE
dt:
	g7 = 7
	goto dv
dk:
	hc = ai
	hd = 0
	goto dm
dn:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	bN = 5
	bO = k2 | 16
	goto l
do:
	hi = ai
	hj = 0
	goto dq
dr:
	N = 5
	goto h
de:
	ho = 0
	bM = base.B2i32(c|bG == ho) & base.B2i32(d != ho)
	goto D
df:
	bJ = bG
	bK = bH
	bL = d
	goto C
dg:
	bJ = bG
	bK = bH
	bL = d
	goto C
di:
	bM = 0
	goto D
dj:
	bM = 1
	goto D
aT:
	hq = gt + 1
	if hq != 0 {
		c = hq
		c1 = hp
		goto aK
	}
	goto aU
S:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ht = Fn27955(m, hs)
	a = m.M
	if ht == 0 {
		goto ao
	}
	dy = hs
	hu = ht
d0:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if dz == 0 {
		goto ao
	}
	if uint32(dz) < 32 {
		e = F
		l = F
		goto c
	}
	if dz == 127 {
		e = F
		l = F
		goto c
	}
	hv = 1
	hw = hu - hv
	if hw != 0 {
		dy = dy + hv
		hu = hw
		goto d0
	}
ao:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hy = Fn27955(m, hx)
	a = m.M
	if hy == 0 {
		goto ap
	}
	dA = hx
	hz = hy
d1:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	if dB == 0 {
		goto ap
	}
	if uint32(dB) < 32 {
		goto d2
	}
	if dB == 127 {
		goto d3
	}
	dC = 1
	hA = hz - dC
	if hA != 0 {
		dA = dA + dC
		hz = hA
		goto d1
	}
	e = F
	l = dC
	goto c
aV:
	ld = *(*int32)(unsafe.Add(a, _consts[103]))
	hr = m.T0[ld].(func(*base.Module, int32) int32)(m, 9355702)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	if hr != 0 {
		goto S
	}
	e = 27
	l = F
	goto c
ap:
	e = F
	l = 1
	goto c
d2:
	e = F
	l = 0
	goto c
d3:
	e = F
	l = 0
	goto c
bq:
	hF = hB
	dE = bP
	bQ = aJ
	goto bt
br:
	hD = aJ - 2
	if hD == 0 {
		goto k
	}
	hE = hD
	goto bs
bo:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(dE+bQ-1))))
	hG = bQ - base.B2i32(lk == 47)
	goto bp
bm:
	hH = Fn22113(m, n, j)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hH
	if hH != 0 {
		goto X
	}
	e = aC
	l = ae
	goto c
bk:
	lr = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	if lr <= 0 {
		goto b
	}
	goto bl
aW:
	if aK&2 == 0 {
		D = al
		goto e
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dG == 0 {
		D = al
		goto e
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if lt != 47 {
		D = al
		goto e
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+1)))
	if lu|aK&1 != 0 {
		D = al
		goto e
	}
	goto aX
aY:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	if nc == 0 {
		D = al
		goto e
	}
	goto aZ
a0:
	Fn21417(m, l1)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto a1
M:
	r = Fn22112(m, b+80, 64)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if r == 0 {
		goto d4
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)+44))
	aT = 0
	if R == aT {
		ea = aT
		goto aq
	}
	mD = Fn21362(m, R)
	a = m.M
	if mD != 0 {
		ea = aT
		goto aq
	}
	cc = Fn27955(m, R)
	a = m.M
	is = Fn21413(m, R, 46, cc)
	a = m.M
	if is == 0 {
		cd = cc
		ce = aT
		goto ar
	}
	it = Fn21413(m, R, 46, is-R)
	a = m.M
	if it == 0 {
		cd = cc
		ce = aT
		goto ar
	}
	iu = it + 1
	cd = R + cc - iu
	ce = iu
ar:
	if cd == 0 {
		goto d5
	}
	if ce != 0 {
		goto d6
	}
	d8 = R
d7:
	d9 = d8
	iv = 5381
d8:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	mF = int32(*(*int8)(unsafe.Add(a, uint32(mE)+uint32(_consts[101]))))
	iw = mF ^ iv*33
	ix = d9 + 1
	if uint32(ix) < uint32(d8+cd) {
		d9 = ix
		iv = iw
		goto d8
	}
	mG = base.I32_rem_u_s(iw, int32(63))
	ea = mG
aq:
	iy = ea
d9:
	J = l1 + iy<<4
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	iz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if iz == 0 {
		goto ea
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eb = cf + 12
	if cf != 0 {
		goto eb
	}
	iA = J
ec:
	mH = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = mH
	if cf != 0 {
		goto ed
	}
	mI = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(mI)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(J))) = r
as:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = iz + 1
	if l0 == 0 {
		goto m
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1024)))
	if mJ&1 == 0 {
		goto m
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mK&8 == 0 {
		goto m
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iC != 0 {
		goto ee
	}
ef:
	nd = *(*int64)(unsafe.Add(a, uint32(r)+40))
	ne = *(*int64)(unsafe.Add(a, uint32(r)+32))
	nf = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = base.I64_rotl(nd, int64(32))
	if cb&1 != 0 {
		goto eg
	}
	iD = 8935271
eh:
	*(*int32)(unsafe.Add(a, uint32(b))) = iD
	Fn21450(m, l0, 8885857, b)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
m:
	if cb&1 == 0 {
		goto ei
	}
ej:
	ei = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if ei == 0 {
		goto at
	}
	ng = *(*int64)(unsafe.Add(a, uint32(l1)+1008))
	if ng <= ei {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+1008)) = ei
at:
	ec = 0
	if ek == ec {
		cg = ec
		goto n
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	mP = mO + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+276)) = uint8(mP)
	cg = ec
	goto n
a2:
	hU = 26
	goto a6
a3:
	dH = bT
	goto a4
a7:
	cb = 0
	goto M
ek:
	if E == 0 {
		cb = G
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(at)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mm
	Fn21569(m, E)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	mp = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[mp].(func(*base.Module, int32))(m, mo)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(at)+40))
	ms = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[ms].(func(*base.Module, int32))(m, mr)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(at)+32))
	mv = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[mv].(func(*base.Module, int32))(m, mu)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint32(at)+36))
	my = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[my].(func(*base.Module, int32))(m, mx)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, _consts[102]))
	m.T0[mA].(func(*base.Module, int32))(m, at)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	cb = G
	goto M
f:
	if dK != 0 {
		E = dK
		G = am
		goto g
	}
	ma = *(*int32)(unsafe.Add(a, uint32(I)+32))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mc = Fn27948(m, ma, mb)
	a = m.M
	if mc != 0 {
		E = 0
		G = am
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if aQ != 0 {
		goto el
	}
	as = 0
	if (base.B2i32(ar == as)|am)&1 == as {
		E = as
		G = as
		goto g
	}
	b9 = as
	ca = as
au:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d7 = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if d7 == 0 {
		goto av
	}
	if d6 == 0 {
		goto av
	}
	mj = Fn27948(m, d7, d6)
	a = m.M
	if mj == 0 {
		goto aw
	}
	E = b9
	G = ca
g:
	ir = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if ir != 0 {
		aM = ir
		dK = E
		am = G
		goto a8
	}
	goto ek
a9:
	if bU == 0 {
		goto f
	}
	P = Fn27955(m, an)
	a = m.M
	dL = Fn27955(m, bU)
	a = m.M
	if uint32(dL) < uint32(P) {
		goto ax
	}
	ao = bU + dL - P
	if an == 0 {
		goto ay
	}
	if ao == 0 {
		goto ay
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if P == 0 {
		goto em
	}
	if bV == 0 {
		goto en
	}
	dM = an + 1
	dN = ao
	dO = P
	hX = bV
eo:
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[101]))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG)+uint32(_consts[101]))))
	if lF != lH {
		goto ep
	}
	hY = 1
	dP = dN + hY
	dQ = dO - hY
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if bW == 0 {
		bX = dP
		bY = bW
		bZ = dQ
		goto N
	}
	hZ = 1
	if dO != hZ {
		dM = dM + hZ
		dN = dP
		dO = dQ
		hX = bW
		goto eo
	}
	bX = dP
	bY = bW
	bZ = dQ
N:
	if bZ == 0 {
		goto eq
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[101]))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+uint32(_consts[101]))))
	b0 = base.B2i32(lI == lK)
O:
	if b0 == 0 {
		goto ax
	}
	if P == dL {
		goto j
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(ao-1))))
	if lL == 46 {
		goto j
	}
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Q = Fn27955(m, aN)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(I)+44))
	dR = Fn27955(m, h1)
	a = m.M
	if uint32(dR) < uint32(Q) {
		goto f
	}
	ap = dR + h1 - Q
	if aN == 0 {
		goto az
	}
	if ap == 0 {
		goto az
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if Q == 0 {
		goto er
	}
	if b1 == 0 {
		goto es
	}
	dS = aN + 1
	dT = ap
	dU = Q
	h2 = b1
et:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[101]))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+uint32(_consts[101]))))
	if lM != lO {
		goto eu
	}
	h3 = 1
	dV = dT + h3
	dW = dU - h3
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if b2 == 0 {
		b3 = dV
		b4 = b2
		b5 = dW
		goto P
	}
	h4 = 1
	if dU != h4 {
		dS = dS + h4
		dT = dV
		dU = dW
		h2 = b2
		goto et
	}
	b3 = dV
	b4 = b2
	b5 = dW
P:
	if b5 == 0 {
		goto ev
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[101]))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+uint32(_consts[101]))))
	b6 = base.B2i32(lP == lR)
Q:
	if b6 == 0 {
		goto f
	}
	if Q == dR {
		goto j
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(ap-1))))
	if lS == 46 {
		goto j
	}
	goto f
ay:
	h0 = 0
	b0 = base.B2i32(an|ao == h0) & base.B2i32(P != h0)
	goto O
em:
	bX = ao
	bY = bV
	bZ = P
	goto N
en:
	bX = ao
	bY = bV
	bZ = P
	goto N
ep:
	b0 = 0
	goto O
eq:
	b0 = 1
	goto O
az:
	h5 = 0
	b6 = base.B2i32(aN|ap == h5) & base.B2i32(Q != h5)
	goto Q
er:
	b3 = ap
	b4 = b1
	b5 = Q
	goto P
es:
	b3 = ap
	b4 = b1
	b5 = Q
	goto P
eu:
	b6 = 0
	goto Q
ev:
	b6 = 1
	goto Q
V:
	lX = Fn27955(m, W)
	a = m.M
	dZ = lX
	goto bc
ba:
	dY = h7
	goto bb
bd:
	ig = 0
	goto bh
be:
	id = dX
	ie = 0
	goto bg
bi:
	l6 = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	if l6 <= 0 {
		D = aP
		goto e
	}
	goto bj
el:
	if ar == 0 {
		goto aA
	}
	if aQ == 0 {
		goto aB
	}
	if ar == 0 {
		goto aB
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ii != 0 {
		goto ew
	}
	in = ar
ex:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	d5 = base.B2i32(mg == 0)
aC:
	if d5 == 0 {
		goto aA
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(I)+60)))
	io = 1
	aR = 0
	if (base.B2i32((mh^mi)&io == aR)|am)&io != 0 {
		b9 = aR
		ca = aR
		goto au
	}
	E = aR
	G = aR
	goto g
aA:
	aS = 0
	if am&1 == aS {
		E = aS
		G = aS
		goto g
	}
	b9 = aS
	ca = aS
	goto au
aB:
	d5 = base.B2i32(aQ|ar == 0)
	goto aC
ew:
	d3 = aQ + 1
	d4 = ar
	ij = ii
ey:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[101]))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+uint32(_consts[101]))))
	if md != mf {
		goto ez
	}
	ik = 1
	il = d4 + ik
	im = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if im != 0 {
		d3 = d3 + ik
		d4 = il
		ij = im
		goto ey
	}
	in = il
	goto ex
ez:
	d5 = 0
	goto aC
aw:
	iq = 1
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if mk&4 != 0 {
		goto eA
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(I)+60)))
	if ml&4 == 0 {
		E = aM
		G = iq
		goto g
	}
	D = 0
	goto e
av:
	ip = 0
	if base.B2i32(d7 == ip) == base.B2i32(d6 != ip) {
		E = b9
		G = ca
		goto g
	}
	goto aw
eA:
	E = aM
	G = iq
	goto g
d4:
	D = 27
	goto e
d5:
	iy = 26
	goto d9
d6:
	d8 = ce
	goto d7
ea:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r
	goto as
eb:
	iA = eb
	goto ec
aD:
	*(*int32)(unsafe.Add(a, uint32(eb))) = r
	goto as
eB:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r
	goto aD
ed:
	iB = *(*int32)(unsafe.Add(a, uint32(eb)))
	if iB == 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(iB)+8)) = r
	goto aD
ee:
	mL = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	if mL <= 0 {
		goto m
	}
	goto ef
eg:
	iD = 8935879
	goto eh
ei:
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+1016))
	*(*int32)(unsafe.Add(a, uint32(l1)+1016)) = mN + 1
	goto ej
}
func Fn24627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var cC, d, aK, aL, aM, V, ak, aN, p, r, cD, cE, cF, cG, aO, aP int32
	var aQ, aR, W, cH, cI, aS, al, aT, cJ, cK, aU, aV, aW, q, l, f int32
	var aX, cL, cM, cN, cO, cP, cQ, cR, aY, cS, g, aZ, a0, a1, a2, n int32
	var a3, H, cT, cU, a4, cV, cW, cX, A, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, X, a5, a6, a7, c7, a8, Y, am, c8, an, a9, ba, c9, bb int32
	var da, ao, bc, db, I, bd, be, dc, bf, bg, ap, bh, dd, de, df, dg int32
	var dh, di, dj, dk, bi, bj, aq, dl, dm, u, bk, bl, bm, dn, do, dp int32
	var dq, s, v, B, dr, ds, dt, bn, du, dv, dw, dx, bo, dy, C, dz int32
	var dA, dB, bp, dC, dD, dE, dF, bq, dG, D, dH, dI, dJ, br, dK, dL int32
	var dM, dN, bs, dO, dP, dQ, bt, dR, dS, bu, dT, dU, dV, ar, as, dW int32
	var dX, dY, dZ, d0, d1, Z, aa, bv, at, d2, d3, bw, d4, d5, d6, bx int32
	var au, d7, d8, d9, ea, by, J, K, w, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, bz, E, en, ab, eo, ep, x, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, ac, ad, F, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, av, eN, bA, eO, bB, bC, eP, eQ, bD, eR int32
	var eS, aw, ax, eT, eU, eV, eW, eX, eY, bE, bF, eZ, e0, j, e1, e2 int32
	var bG, bH, e3, bI, e4, e, e5, i, e6, e7, bJ, e8, e9, fa, fb, fc int32
	var fd, fe, bK, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, bL, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, h, bM, bN, gw, bO, bP, gx, gy, gz, gA, L, N, ae, bQ int32
	var gB, gC, gD, bR, gE, gF, gG, bS, gH, gI, gJ, gK, O, P, af, bT int32
	var gL, gM, gN, bU, gO, gP, gQ, bV, gR, gS, gT, gU, Q, R, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, bW, ay, bX, az, g6, bY, bZ int32
	var g7, g8, b0, S, g9, ha, aA, aB, ag, hb, b1, hc, hd, he, aC, hf int32
	var hg, hh, aD, hi, hj, T, y, hk, b2, aE, hl, aF, hm, hn, b3, ah int32
	var G, b4, aG, ho, b5, b6, hp, hq, b7, hr, b8, b9, ca, cb, b, c int32
	var hs, ht, cc, cd, hu, aH, aI, hv, aJ, ce, t, cf, cg, ch, z, o int32
	var hw, ci, hx, hy, hz, ai, hA, hB, hC, cj, hD, ck, hE, hF, aj, hG int32
	var U, hH, hI, hJ, cl, cm, cn, hK, co, cp, hL, hM, hN, hO, hP, hQ int32
	var hR, cq, cr, cs, ct, hS, cu, cv, hT, hU, hV int32
	var cw, cx, cy, cz, cA, cB int64
	var k float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cH, c8, dU, eP, eR, e8, fc, ff, fh, fl, fp, ft, fx, fB, fF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fJ, fN, fR, fV, fZ, f3, f7, gb, gf, gj, gn, gs, gu, gx, gz, g7
	_, _, _ = hp, hL, hQ
	cC = m.G0
	d = cC - 320
	m.G0 = d
	aK = 452
	if 5 < uint32(l3) {
		goto x
	}
	aL = 460
y:
	if l3 == 4 {
		goto z
	}
	aM = aL
A:
	if l3 < 4 {
		goto B
	}
	V = aM
C:
	ak = l0 + 284
	aN = l0 + 80
	p = l2
	r = l6
d:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if cD == 0 {
		goto D
	}
E:
	cK = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < cK {
		goto e
	}
	aU = p & 65535
	if uint32(aU) <= 127 {
		goto F
	}
	q = 38
G:
	if q == 38 {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aX = q << 2
	if uint32(q) <= 34 {
		goto I
	}
	g = 0
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if aZ != 0 {
		goto K
	}
	a2 = aN
L:
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	if n == 0 {
		goto M
	}
	switch q {
	case 0:
		goto N
	case 1, 18:
		goto O
	case 2, 26:
		goto P
	default:
	case 4:
		goto Q
	case 8:
		goto R
	case 9:
		goto S
	case 14:
		goto T
	case 15:
		goto U
	case 17, 23, 24, 29, 31, 32, 33:
		goto V
	case 19:
		goto W
	case 25:
		goto X
	case 27:
		goto Y
	case 28:
		goto Z
	case 30:
		goto aa
	case 35:
		goto ab
	case 36:
		goto ac
	case 37:
		goto ad
	}
	Fn24630(m, l0, n, l1, g, l3, 10)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	b8 = 0
	if f < b8 {
		goto ae
	}
	b9 = f >> 5
af:
	b = b9
	c = b8
b:
	if l5 != 0 {
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if hs == 0 {
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cc < 0 {
		goto ag
	}
	cd = cc >> 5
ah:
	if cd <= b {
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aH < 0 {
		goto ai
	}
	aI = aH >> 5
aj:
	if uint32(aI) <= uint32(b) {
		z = 65535
		goto g
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aH&2 != 0 {
		goto ak
	}
	aJ = hv
al:
	ce = aJ + b<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if t&63488 != 55296 {
		z = t
		goto g
	}
	if t&1024 == 0 {
		goto am
	}
	if b <= 0 {
		z = t
		goto g
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(ce-2))))
	if ch&64512 != 55296 {
		z = t
		goto g
	}
	z = t + ch<<10 - 56613888
g:
	o = z
an:
	if uint32(o) <= 55295 {
		goto ao
	}
	if uint32(o) <= 65535 {
		goto ap
	}
	if 1114111 < uint32(o) {
		ai = 4756
		goto h
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[111]))))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+hy<<1)+uint32(_consts[112]))))
	ai = o&31 + hz<<2
h:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[112]))))
	if base.B2i32(hA&31 == 2) == 0 {
		goto f
	}
	switch l4 - 258 {
	case 0:
		goto m
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
f:
	cq = r & 65535
	if uint32(cq) <= 127 {
		goto as
	}
	ct = 38
at:
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cu < 0 {
		goto au
	}
	cv = cu >> 5
av:
	hT = *(*int32)(unsafe.Add(a, uint32(l7)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	m.T0[hU].(func(*base.Module, int32, int32, int32, int32))(m, l7, ct, b, cv)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
e:
	m.G0 = d + 320
	return
x:
	aL = aK
	goto y
z:
	aM = aK
	goto A
B:
	V = 444
	goto C
aw:
	ca = 0
	if f < ca {
		goto ax
	}
	cb = f >> 5
ay:
	b = cb
	c = ca
	goto b
az:
	aG = 0
	ho = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b5 = base.I32_extend16_s(b4)
	if b5 < aG {
		goto aA
	}
	b6 = b5 >> 5
aB:
	hp = Fn26686(m, l1, G, aG, b6)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if f < 0 {
		goto aC
	}
	b7 = f >> 5
aD:
	b = b7
	c = aG
	goto b
D:
	cE = Fn23655(m, 25704376, 23937672)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if cG != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[114]))
	if aO == 0 {
		goto aE
	}
	aQ = aO
aF:
	aR = *(*int32)(unsafe.Add(a, _consts[115]))
	if aR == 32 {
		goto aG
	}
	aS = aQ
	al = aR
aH:
	*(*int32)(unsafe.Add(a, _consts[115])) = al + 1
	aT = aS + al<<2
	*(*int32)(unsafe.Add(a, uint32(aT+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = 16889
n:
	cJ = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(cJ)
	goto E
a:
	return
aE:
	aP = 25709212
	*(*int32)(unsafe.Add(a, _consts[114])) = aP
	aQ = aP
	goto aF
aG:
	W = Fn27979(m, 260, 1)
	a = m.M
	if W == 0 {
		goto n
	}
	cH = 25709200
	cI = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(W))) = cI
	*(*int32)(unsafe.Add(a, _consts[114])) = W
	aS = W
	al = 0
	goto aH
F:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[116]))))
	if aV == 255 {
		goto aI
	}
	aW = aV
aJ:
	q = base.I32_extend8_s(aW)
	goto G
aI:
	aW = 38
	goto aJ
H:
	if p&65535 == 108 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = 3
	goto e
I:
	if q != 34 {
		goto aK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l8)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+220))
	cQ = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, l8, l9)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aY = cQ
aL:
	cS = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < cS {
		goto e
	}
	g = aY
	goto J
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[117])))
	cM = Fn22823(m, l8, cL, l9)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aY = cM
	goto aL
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(aX+aZ)))
	if a0 != 0 {
		goto aM
	}
	a1 = aN
aN:
	a2 = a1
	goto L
aM:
	a1 = a0 + 16
	goto aN
M:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 5
	goto e
ac:
	S = Fn24611(m, ak, l9)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < ha {
		goto aw
	}
	aA = 66
	aB = 97
	if S == 0 {
		p = aB
		r = aA
		goto d
	}
	ag = Fn22823(m, l8, 11, l9)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	b1 = 1
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if hc != 0 {
		goto aO
	}
	aC = b1
aP:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+337)))
	if hf != 0 {
		goto aQ
	}
	aD = b1
aR:
	if ag|(aC^1) != 0 {
		goto o
	}
	if aD == 0 {
		goto o
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if hi == 0 {
		goto i
	}
p:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	hn = *(*int32)(unsafe.Add(a, uint32(hm+V)))
	b3 = *(*int32)(unsafe.Add(a, uint32(S+ag<<2+4)))
	ah = b3
	G = hn + b3<<6
j:
	if ah&-2 == 10 {
		p = aB
		r = aA
		goto d
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if b4&1 != 0 {
		p = aB
		r = aA
		goto d
	}
	goto az
ab:
	Q = 98
	R = 97
	gV = Fn22823(m, l8, 11, l9)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if gV != 12 {
		p = R
		r = Q
		goto d
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+336)))
	if gX != 0 {
		goto aS
	}
aT:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+337)))
	if g0 != 0 {
		goto aU
	}
aV:
	g3 = Fn22823(m, l8, 9, l9)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bW = *(*int32)(unsafe.Add(a, uint32(g5+V)))
	if bW == 0 {
		p = R
		r = Q
		goto d
	}
	ay = bW + g3<<6
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+4)))
	if bX&1 != 0 {
		p = R
		r = Q
		goto d
	}
	az = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bY = base.I32_extend16_s(bX)
	if bY < az {
		goto aW
	}
	bZ = bY >> 5
aX:
	g7 = Fn26686(m, l1, ay, az, bZ)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if f < 0 {
		goto aY
	}
	b0 = f >> 5
aZ:
	b = b0
	c = az
	goto b
Z:
	O = 0
	if f < O {
		goto a0
	}
	P = f >> 5
a1:
	af = base.I32_div_s(g, int32(3))
	if 5 <= l3 {
		goto a2
	}
	switch l3 - 3 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	Fn24630(m, l0, n, l1, af+1, l3, 10)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	b = P
	c = O
	goto b
Y:
	L = 0
	if f < L {
		goto a5
	}
	N = f >> 5
a6:
	ae = base.I32_div_s(g, int32(3))
	if 5 <= l3 {
		goto a7
	}
	switch l3 - 3 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	Fn24630(m, l0, n, l1, ae+1, l3, 10)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	b = N
	c = L
	goto b
V:
	bE = d - -64
	bF = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	if bE == bF {
		goto ba
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bE
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(e0)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 128
bb:
	j = *(*int32)(unsafe.Add(a, uint32(l8)+136))
	k = Fn22818(m, l8, l9)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn26494(m, 25704444)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if bG != 0 {
		e = bG
		goto q
	}
	bH = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(l9)))
	if bH < e3 {
		e = bH
		goto q
	}
	bI = Fn24738(m, ak, l9)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = bI
	e = bI
q:
	e5 = *(*int32)(unsafe.Add(a, _consts[118]))
	Fn27779(m, e5)
	a = m.M
	i = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(l9)))
	if i < e6 {
		h = i
		goto c
	}
	switch q - 17 {
	case 0:
		goto bc
	default:
	case 6:
		goto bd
	case 7:
		goto be
	case 12:
		goto bf
	case 14:
		goto bg
	case 15:
		goto bh
	case 16:
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aw = 0
	if f < aw {
		goto bj
	}
	ax = f >> 5
bk:
	if g == 0 {
		goto bl
	}
	Fn24630(m, l0, n, l1, g, l3, 10)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	b = ax
	c = aw
	goto b
ad:
	eL = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(eL)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 24307284
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	av = Fn24593(m, eM, d - -64)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bA = 0
	eO = *(*int32)(unsafe.Add(a, uint32(av)+8))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(av)+4)))
	if bB < bA {
		goto bm
	}
	bC = bB >> 5
bn:
	eP = Fn26686(m, l1, av, bA, bC)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if f < 0 {
		goto bo
	}
	bD = f >> 5
bp:
	eR = Fn26647(m, d - -64)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	b = bD
	c = 0
	goto b
T:
	ac = 0
	if f < ac {
		goto bq
	}
	ad = f >> 5
br:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
	eI = *(*int32)(unsafe.Add(a, uint32(F)+140))
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+144))
	Fn24631(m, l1, g, eI, eJ)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b = ad
	c = ac
	goto b
X:
	bz = 0
	if f < bz {
		goto bu
	}
	E = f >> 5
bv:
	if l3 <= 2 {
		goto bw
	}
	ab = Fn22823(m, l8, 7, l9)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 0 < ep {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	default:
	}
	ez = *(*int32)(unsafe.Add(a, uint32(x)+116))
	eA = *(*int32)(unsafe.Add(a, uint32(x)+120))
	Fn24631(m, l1, ab, ez, eA)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	b = E
	c = 5
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2:
		goto bC
	default:
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)+84))
	el = *(*int32)(unsafe.Add(a, uint32(w)+88))
	Fn24631(m, l1, J, ek, el)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	b = K
	c = 4
	goto b
S:
	if f < 0 {
		goto bD
	}
	by = f >> 5
bE:
	J = g
	K = by
	goto r
W:
	bx = 0
	if f < bx {
		goto bF
	}
	au = f >> 5
bG:
	if l3 <= 2 {
		goto bH
	}
	d8 = Fn22823(m, l8, 7, l9)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l9)))
	if ea <= 0 {
		J = d8
		K = au
		goto r
	}
	goto e
R:
	Z = 0
	if f < Z {
		goto bI
	}
	aa = f >> 5
bJ:
	bv = 3
	if bv <= l3 {
		goto bK
	}
	at = l3
bL:
	switch l3 - 1 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
	}
	Fn24630(m, l0, n, l1, g, at, 10)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if l3 < 4 {
		b = aa
		c = Z
		goto b
	}
	Fn24630(m, l0, n, l1, 0, l3-3, 10)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	b = aa
	c = Z
	goto b
Q:
	ar = 0
	if f < ar {
		goto bO
	}
	as = f >> 5
bP:
	if g == 0 {
		goto bQ
	}
	Fn24630(m, l0, n, l1, g, l3, 10)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	b = as
	c = ar
	goto b
P:
	df = *(*int32)(unsafe.Add(a, uint32(l8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df-4)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	di = *(*int32)(unsafe.Add(a, _consts[119]))
	if dh == di {
		goto bR
	}
	u = g
bS:
	bk = 0
	bl = 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	dn = *(*int32)(unsafe.Add(a, uint32(bm)+276))
	if dn == bk {
		s = bl
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(bm)+280))
	if do < 7 {
		s = bl
		goto s
	}
	dp = Fn22823(m, l8, 22, l9)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	s = base.B2i32(dp == 0)
s:
	if f < bk {
		goto bT
	}
	v = f >> 5
bU:
	switch l3 - 3 {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	dP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 24307284
	Fn24630(m, l0, n, d - -64, u+1, l3, 10)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bt = 0
	if s != 0 {
		goto bY
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+276))
	bu = dS + 384
bZ:
	Fn24632(m, l1, bt, d - -64, 1, bu, l9)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = Fn26647(m, d - -64)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b = v
	c = bt
	goto b
k:
	am = l0 + 156
	c8 = 25704376
	an = int32(*(*int16)(unsafe.Add(a, uint32(am)+4)))
	a9 = int32(*(*uint16)(unsafe.Add(a, _consts[120])))
	if a9&1 != 0 {
		goto b0
	}
	ba = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an < ba {
		goto b1
	}
	bb = an >> 5
b2:
	da = *(*int32)(unsafe.Add(a, _consts[121]))
	ao = base.I32_extend16_s(a9)
	if ao&2 != 0 {
		goto b3
	}
	bc = da
b4:
	db = *(*int32)(unsafe.Add(a, _consts[122]))
	if ao < 0 {
		goto b5
	}
	I = ao >> 5
b6:
	bd = 0
	if bd < I {
		goto b7
	}
	be = bd
b8:
	dc = Fn26661(m, am, ba, bb, bc, I&(I>>31), be)
	a = m.M
	bf = dc
b9:
	if bf != 0 {
		goto ca
	}
	bg = g - 5000
cb:
	if uint32(g-5001) < 999 {
		goto cc
	}
	ap = g
cd:
	if l3 == 2 {
		goto ce
	}
	Fn24630(m, l0, n, l1, ap, l3, 10)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b = Y
	c = 0
	goto b
O:
	if f < 0 {
		goto cf
	}
	a8 = f >> 5
cg:
	Y = a8
	goto k
aa:
	if f < 0 {
		goto ch
	}
	X = f >> 5
ci:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+284))
	if a6 == 0 {
		Y = X
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+288))
	if a7 < g {
		Y = X
		goto k
	}
	Fn24631(m, l1, g-1, a6, a7)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	b = X
	c = 0
	goto b
N:
	a3 = 0
	if f < a3 {
		goto cj
	}
	H = f >> 5
ck:
	cT = *(*int32)(unsafe.Add(a, uint32(l8)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT-4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = *(*int32)(unsafe.Add(a, _consts[123]))
	if a4 != cV {
		goto cl
	}
cm:
	Fn24630(m, l0, n, l1, g, 1, 9)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	b = H
	c = a3
	goto b
cj:
	H = l
	goto ck
cn:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	switch l3 - 4 {
	case 0:
		goto co
	case 1:
		goto cp
	default:
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn24631(m, l1, g, c4, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	b = H
	c = 8
	goto b
cl:
	cW = *(*int32)(unsafe.Add(a, _consts[124]))
	if a4 != cW {
		goto cn
	}
	goto cm
co:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Fn24631(m, l1, g, c1, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	b = H
	c = 7
	goto b
cp:
	cY = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+24))
	Fn24631(m, l1, g, cY, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	b = H
	c = 9
	goto b
ch:
	X = l
	goto ci
cf:
	a8 = l
	goto cg
b0:
	bf = (an ^ -1) & 1
	goto b9
b1:
	bb = c9
	goto b2
b3:
	bc = 25704382
	goto b4
b5:
	I = db
	goto b6
b7:
	be = I
	goto b8
ca:
	bg = g
	goto cb
cc:
	ap = bg
	goto cd
ce:
	bh = 2
	Fn24630(m, l0, n, l1, ap, bh, bh)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	b = Y
	c = 0
	goto b
bR:
	dj = Fn22823(m, l8, 1, l9)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cw = 12
	cx = base.I64_rem_s(base.I64_extend_i32_s(dj)*cw+17, int64(19))
	if cx < 0 {
		goto cq
	}
	cy = cw
cr:
	if cy <= cx {
		goto cs
	}
	bi = g
ct:
	if g == 6 {
		goto cu
	}
	bj = g
cv:
	if 2 < l3 {
		goto cw
	}
	aq = g
cx:
	dl = Fn22823(m, l8, 1, l9)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	cz = 12
	cA = base.I64_rem_s(base.I64_extend_i32_s(dl)*cz+17, int64(19))
	if cA < 0 {
		goto cy
	}
	cB = cz
cz:
	u = aq - base.B2i32(base.B2i32(cB <= cA) == 0)&base.B2i32(5 < aq)&base.B2i32(l3 < 3)
	goto bS
cq:
	cy = -7
	goto cr
cs:
	bi = 13
	goto ct
cu:
	bj = bi
	goto cv
cw:
	aq = bj
	goto cx
cy:
	cB = -7
	goto cz
bT:
	v = l
	goto bU
bV:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if q == 2 {
		goto cA
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D)+60))
	dM = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if s != 0 {
		goto cB
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D)+276))
	bs = dN + 256
cC:
	Fn24632(m, l1, u, dL, dM, bs, l9)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b = v
	c = 2
	goto b
bW:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if q == 2 {
		goto cD
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)+52))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if s != 0 {
		goto cE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)+276))
	bq = dF + 192
cF:
	Fn24632(m, l1, u, dD, dE, bq, l9)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	b = v
	c = 2
	goto b
bX:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if q == 2 {
		goto cG
	}
	dv = *(*int32)(unsafe.Add(a, uint32(B)+68))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if s != 0 {
		goto cH
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B)+276))
	bo = dx + 320
cI:
	Fn24632(m, l1, u, dv, dw, bo, l9)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	b = v
	c = 3
	goto b
cG:
	dr = *(*int32)(unsafe.Add(a, uint32(B)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if s != 0 {
		goto cJ
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)+276))
	bn = dt + 128
cK:
	Fn24632(m, l1, u, dr, ds, bn, l9)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	b = v
	c = 3
	goto b
cJ:
	bn = 0
	goto cK
cH:
	bo = 0
	goto cI
cD:
	dz = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if s != 0 {
		goto cL
	}
	dB = *(*int32)(unsafe.Add(a, uint32(C)+276))
	bp = dB
cM:
	Fn24632(m, l1, u, dz, dA, bp, l9)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	b = v
	c = 1
	goto b
cL:
	bp = 0
	goto cM
cE:
	bq = 0
	goto cF
cA:
	dH = *(*int32)(unsafe.Add(a, uint32(D)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if s != 0 {
		goto cN
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+276))
	br = dJ - -64
cO:
	Fn24632(m, l1, u, dH, dI, br, l9)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b = v
	c = 1
	goto b
cN:
	br = 0
	goto cO
cB:
	bs = 0
	goto cC
bY:
	bu = 0
	goto bZ
bO:
	as = l
	goto bP
bQ:
	dW = *(*int32)(unsafe.Add(a, uint32(l8)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+64))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, l8, 11)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn24630(m, l0, n, l1, dY+1, l3, 10)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b = as
	c = ar
	goto b
bI:
	aa = l
	goto bJ
bK:
	at = bv
	goto bL
t:
	Fn24630(m, l0, n, l1, bw, at, 10)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	b = aa
	c = Z
	goto b
bN:
	d3 = base.I32_div_s(g, int32(10))
	bw = d3
	goto t
bM:
	d2 = base.I32_div_s(g, int32(100))
	bw = d2
	goto t
bF:
	au = l
	goto bG
bH:
	Fn24630(m, l0, n, l1, g, l3, 10)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	b = au
	c = bx
	goto b
bD:
	by = l
	goto bE
bC:
	eh = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ei = *(*int32)(unsafe.Add(a, uint32(w)+96))
	Fn24631(m, l1, J, eh, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b = K
	c = 4
	goto b
bA:
	ee = *(*int32)(unsafe.Add(a, uint32(w)+76))
	ef = *(*int32)(unsafe.Add(a, uint32(w)+80))
	Fn24631(m, l1, J, ee, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	b = K
	c = 4
	goto b
bB:
	eb = *(*int32)(unsafe.Add(a, uint32(w)+100))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+104))
	Fn24631(m, l1, J, eb, ec)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b = K
	c = 6
	goto b
bu:
	E = l
	goto bv
bw:
	Fn24630(m, l0, n, l1, g, 1, 10)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	b = E
	c = bz
	goto b
bz:
	ew = *(*int32)(unsafe.Add(a, uint32(x)+124))
	ex = *(*int32)(unsafe.Add(a, uint32(x)+128))
	Fn24631(m, l1, ab, ew, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	b = E
	c = 5
	goto b
bx:
	et = *(*int32)(unsafe.Add(a, uint32(x)+108))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+112))
	Fn24631(m, l1, ab, et, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b = E
	c = 5
	goto b
by:
	eq = *(*int32)(unsafe.Add(a, uint32(x)+132))
	er = *(*int32)(unsafe.Add(a, uint32(x)+136))
	Fn24631(m, l1, ab, eq, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	b = E
	c = 6
	goto b
bq:
	ad = l
	goto br
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(F)+156))
	eG = *(*int32)(unsafe.Add(a, uint32(F)+160))
	Fn24631(m, l1, g, eF, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	b = ad
	c = ac
	goto b
bs:
	eC = *(*int32)(unsafe.Add(a, uint32(F)+148))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+152))
	Fn24631(m, l1, g, eC, eD)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	b = ad
	c = ac
	goto b
bm:
	bC = eO
	goto bn
bo:
	bD = l
	goto bp
bj:
	ax = l
	goto bk
bl:
	eT = *(*int32)(unsafe.Add(a, uint32(l8)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+80))
	eV = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, l8, 10)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	Fn24630(m, l0, n, l1, eV+1, l3, 10)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	b = ax
	c = aw
	goto b
ba:
	eZ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(eZ)
	goto bb
c:
	if f < 0 {
		goto cP
	}
	bM = f >> 5
cQ:
	bN = 0
	gw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if bO < bN {
		goto cR
	}
	bP = bO >> 5
cS:
	gx = Fn26686(m, l1, d, bN, bP)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = Fn26647(m, d)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	b = bM
	c = h
	goto b
u:
	h = 12
	goto c
cT:
	gu = m.T0[bJ].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 3, j, k, d, 0)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto u
bi:
	switch l3 - 1 {
	case 0:
		goto cU
	case 1:
		goto cV
	case 2:
		goto cW
	case 3:
		goto cX
	case 4:
		goto cY
	default:
		h = i
		goto c
	}
bh:
	switch l3 - 1 {
	case 0:
		goto cZ
	case 1:
		goto c0
	case 2:
		goto c1
	case 3:
		goto c2
	case 4:
		goto c3
	default:
		h = i
		goto c
	}
bg:
	switch l3 - 1 {
	case 0:
		goto c4
	default:
		h = i
		goto c
	case 3:
		goto c5
	}
bf:
	switch l3 - 1 {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2:
		goto c8
	case 3:
		goto c9
	default:
		h = i
		goto c
	}
be:
	switch l3 - 1 {
	case 0:
		goto da
	default:
		h = i
		goto c
	case 3:
		goto db
	}
bd:
	if l3 <= 3 {
		goto dc
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(fe)+32))
	if l3 == 5 {
		goto dd
	}
	fh = m.T0[bK].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 5, j, k, d, 0)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	h = i
	goto c
bc:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e7)+32))
	if 3 < l3 {
		goto cT
	}
	e8 = m.T0[bJ].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 4, j, k, d, 0)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	h = 13
	goto c
dc:
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+32))
	fc = m.T0[fb].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 12, j, k, d, 0)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	h = i
	goto c
dd:
	ff = m.T0[bK].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 15, j, k, d, 0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	h = i
	goto c
db:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+32))
	fp = m.T0[fo].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 1, j, k, d, 0)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto u
da:
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+32))
	fl = m.T0[fk].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 2, j, k, d, 0)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	h = 13
	goto c
c9:
	bL = 0
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+32))
	fF = m.T0[fE].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, bL, j, k, d, bL)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	h = 10
	goto c
c8:
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+32))
	fB = m.T0[fA].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 19, j, k, d, 0)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	h = i
	goto c
c7:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+32))
	fx = m.T0[fw].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 17, j, k, d, 0)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	h = i
	goto c
c6:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+32))
	ft = m.T0[fs].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 18, j, k, d, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	h = i
	goto c
c5:
	fL = *(*int32)(unsafe.Add(a, uint32(e)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+32))
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 5, j, k, d, 0)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	h = i
	goto c
c4:
	fH = *(*int32)(unsafe.Add(a, uint32(e)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+32))
	fJ = m.T0[fI].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 6, j, k, d, 0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	h = i
	goto c
c3:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+32))
	f7 = m.T0[f6].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 15, j, k, d, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	h = i
	goto c
c2:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+32))
	f3 = m.T0[f2].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 11, j, k, d, 0)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	h = i
	goto c
c1:
	fX = *(*int32)(unsafe.Add(a, uint32(e)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+32))
	fZ = m.T0[fY].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 13, j, k, d, 0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	h = i
	goto c
c0:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+32))
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 9, j, k, d, 0)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	h = i
	goto c
cZ:
	fP = *(*int32)(unsafe.Add(a, uint32(e)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+32))
	fR = m.T0[fQ].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 7, j, k, d, 0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	h = i
	goto c
cY:
	gq = *(*int32)(unsafe.Add(a, uint32(e)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+32))
	gs = m.T0[gr].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 16, j, k, d, 0)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	h = i
	goto c
cX:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+32))
	gn = m.T0[gm].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 12, j, k, d, 0)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	h = i
	goto c
cW:
	gh = *(*int32)(unsafe.Add(a, uint32(e)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+32))
	gj = m.T0[gi].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 14, j, k, d, 0)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	h = i
	goto c
cV:
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+32))
	gf = m.T0[ge].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 10, j, k, d, 0)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	h = i
	goto c
cU:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+32))
	gb = m.T0[ga].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, e, 8, j, k, d, 0)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	h = i
	goto c
cP:
	bM = l
	goto cQ
cR:
	bP = gw
	goto cS
a5:
	N = l
	goto a6
a7:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gB = *(*int32)(unsafe.Add(a, uint32(bQ)+244))
	gC = *(*int32)(unsafe.Add(a, uint32(bQ)+248))
	Fn24631(m, l1, ae, gB, gC)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	b = N
	c = L
	goto b
a8:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gH = *(*int32)(unsafe.Add(a, uint32(bS)+236))
	gI = *(*int32)(unsafe.Add(a, uint32(bS)+240))
	Fn24631(m, l1, ae, gH, gI)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	b = N
	c = L
	goto b
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gE = *(*int32)(unsafe.Add(a, uint32(bR)+228))
	gF = *(*int32)(unsafe.Add(a, uint32(bR)+232))
	Fn24631(m, l1, ae, gE, gF)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	b = N
	c = L
	goto b
a0:
	P = l
	goto a1
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gL = *(*int32)(unsafe.Add(a, uint32(bT)+268))
	gM = *(*int32)(unsafe.Add(a, uint32(bT)+272))
	Fn24631(m, l1, af, gL, gM)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	b = P
	c = O
	goto b
a3:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gR = *(*int32)(unsafe.Add(a, uint32(bV)+260))
	gS = *(*int32)(unsafe.Add(a, uint32(bV)+264))
	Fn24631(m, l1, af, gR, gS)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	b = P
	c = O
	goto b
a4:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gO = *(*int32)(unsafe.Add(a, uint32(bU)+252))
	gP = *(*int32)(unsafe.Add(a, uint32(bU)+256))
	Fn24631(m, l1, af, gO, gP)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = P
	c = O
	goto b
aS:
	gY = Fn22823(m, l8, 12, l9)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY != 0 {
		p = R
		r = Q
		goto d
	}
	goto aT
aU:
	g1 = Fn22823(m, l8, 13, l9)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 != 0 {
		p = R
		r = Q
		goto d
	}
	goto aV
aW:
	bZ = g6
	goto aX
aY:
	b0 = l
	goto aZ
aO:
	hd = Fn22823(m, l8, 12, l9)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	aC = base.B2i32(hd == 0)
	goto aP
aQ:
	hg = Fn22823(m, l8, 13, l9)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	aD = base.B2i32(hg == 0)
	goto aR
v:
	if 1 < uint32(aF) {
		ah = aF
		G = 0
		goto j
	}
	goto p
l:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	b2 = *(*int32)(unsafe.Add(a, uint32(hk+V)))
	if b2 == 0 {
		aF = y
		goto v
	}
	aE = b2 + y<<6
	if 1 < uint32(y) {
		ah = y
		G = aE
		goto j
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+4)))
	if hl&1 != 0 {
		goto p
	}
	ah = y
	G = aE
	goto j
i:
	T = *(*int32)(unsafe.Add(a, uint32(S+ag<<2+4)))
	if 11 < uint32(T) {
		y = T
		goto l
	}
	if int32(1)<<(uint(T)%32)&3073 != 0 {
		aF = T
		goto v
	}
	y = T
	goto l
o:
	if base.B2i32(ag == 12)&aC&aD == 0 {
		goto i
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if hj != 0 {
		y = 1
		goto l
	}
	goto i
aA:
	b6 = ho
	goto aB
aC:
	b7 = l
	goto aD
ae:
	b9 = l
	goto af
ax:
	cb = l
	goto ay
ag:
	cd = ht
	goto ah
ai:
	aI = hu
	goto aj
ak:
	aJ = l1 + 6
	goto al
am:
	cf = b + 1
	if cf == aI {
		z = t
		goto g
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+cf<<1))))
	if cg&64512 != 56320 {
		z = t
		goto g
	}
	o = t<<10 + cg - 56613888
	goto an
ao:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[112]))))
	ai = o&31 + hw<<2
	goto h
ap:
	if uint32(o) < 56320 {
		goto de
	}
	ci = 0
df:
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+ci)+uint32(_consts[112]))))
	ai = o&31 + hx<<2
	goto h
de:
	ci = 640
	goto df
m:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	hE = *(*int32)(unsafe.Add(a, uint32(ck)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+16))
	aj = m.T0[hF].(func(*base.Module, int32) int32)(m, ck)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	U = Fn26643(m, d - -64, l1, b)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	Fn26708(m, U, aj, ak, 768)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cl < 0 {
		goto dg
	}
	cm = cl >> 5
dh:
	cn = 0
	hK = *(*int32)(unsafe.Add(a, uint32(U)+8))
	co = int32(*(*int16)(unsafe.Add(a, uint32(U)+4)))
	if co < cn {
		goto di
	}
	cp = co >> 5
dj:
	hL = Fn26684(m, l1, b, cm-b, U, cn, cp)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if aj != 0 {
		goto dk
	}
dl:
	hQ = Fn26647(m, U)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto f
w:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if hD == 0 {
		goto f
	}
	goto m
ar:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cj = hC + c<<1 + 417
	goto w
aq:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cj = hB + c<<1 + 416
	goto w
dg:
	cm = hJ
	goto dh
di:
	cp = hK
	goto dj
dk:
	hN = *(*int32)(unsafe.Add(a, uint32(aj)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	m.T0[hO].(func(*base.Module, int32))(m, aj)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	goto dl
as:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[116]))))
	if cr == 255 {
		goto dm
	}
	cs = cr
dn:
	ct = base.I32_extend8_s(cs)
	goto at
dm:
	cs = 38
	goto dn
au:
	cv = hS
	goto av
}
func Fn25746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, gp, b, gq, gr, cY, gs, gt, cZ, gu, gv, gw, gx, gy, bD, c0 int32
	var gz, bE, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, bF int32
	var c1, gN, c2, c3, at, aR, aS, gO, gP, gQ, gR, c4, gS, gT, bG, c5 int32
	var gU, c6, c7, gV, L, aT, gW, gX, gY, gZ, c8, g0, g1, c9, g2, g3 int32
	var g4, g5, g6, da, g7, g8, k, g9, ha, db, dc, hb, dd, bH, l, de int32
	var df, bI, hc, bJ, bK, hd, bL, dg, r, dh, di, dj, N, dk, dl, aU int32
	var he, hf, bM, hg, dm, dn, Y, do, dp, dq, hh, aV, C, dr, hi, ds int32
	var dt, au, hj, du, aW, dv, dw, n, hk, dx, dy, bN, hl, bO, bP, hm int32
	var bQ, dz, s, dA, dB, dC, O, bR, dD, hn, ho, hp, hq, dE, hr, hs int32
	var ht, hu, dF, hv, dG, dH, hw, hx, bS, bT, hy, hz, hA, aX, av, hB int32
	var dI, dJ, hC, hD, hE, hF, dK, hG, hH, hI, hJ, dL, bU, aw, bV, bW int32
	var hK, hL, hM, aY, hN, bX, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, bY, dM, dN, hZ, dO, dP, h0, dQ, aZ, bZ, dR, dS, e, h1, dT int32
	var dU, dV, b0, h2, h3, h4, h5, h6, dW, t, ax, o, ay, b1, h7, h8 int32
	var b2, h9, ia, ib, ic, id, ie, dX, ig, ih, ii, dY, dZ, b3, ij, d0 int32
	var d1, Z, d2, d3, d4, ik, a0, D, d5, il, d6, d7, az, im, d8, a1 int32
	var d9, ea, b4, b5, d, in, a2, io, ip, iq, ir, eb, is, it, ec, a3 int32
	var iu, iv, iw, ix, ed, iy, iz, ee, f, iA, ef, a4, iB, iC, iD, iE int32
	var eg, iF, iG, eh, P, iH, iI, u, iJ, iK, ei, ej, ek, iL, iM, iN int32
	var i, h, b6, iO, iP, iQ, iR, el, em, iS, iT, iU, iV, p, iW, iX int32
	var iY, iZ, b7, i0, b8, b9, i1, ca, en, v, eo, ep, eq, Q, er, i2 int32
	var i3, i4, i5, i6, i7, a5, es, a6, a7, et, i8, i9, eu, ja, jb, jc int32
	var ev, jd, je, jf, ew, w, ex, jg, jh, ji, jj, jk, jl, ey, cb, jm int32
	var cc, cd, jn, ce, ez, x, eA, eB, eC, R, a8, cf, eD, eE, cg, jo int32
	var eF, eG, aa, eH, eI, eJ, jp, a9, E, eK, jq, eL, eM, aA, jr, eN int32
	var ba, eO, eP, bb, js, eQ, eR, F, aB, ch, jt, ci, cj, ju, ck, eS int32
	var y, eT, eU, eV, S, bc, eW, cl, jv, eX, eY, ab, eZ, e0, e1, jw int32
	var bd, G, e2, jx, e3, e4, aC, jy, e5, be, e6, e7, bf, jz, e8, e9 int32
	var aD, fa, jA, jB, fb, jC, fc, cm, H, fd, jD, jE, jF, jG, jH, jI int32
	var T, cn, jJ, fe, ff, ac, fg, fh, fi, jK, bg, I, fj, jL, fk, fl int32
	var aE, jM, fm, bh, fn, fo, co, fp, jN, jO, jP, jQ, jR, jS, c, jT int32
	var jU, jV, jW, bi, jX, fq, jY, jZ, j0, fr, j1, fs, j2, bj, j3, j4 int32
	var j5, j6, ft, j7, j8, fu, j9, bk, ka, kb, fv, z, cp, aF, cq, aG int32
	var cr, ad, cs, kc, fw, fx, ae, af, kd, ag, J, fy, ke, fz, fA, aH int32
	var kf, fB, bl, fC, fD, ct, aI, fE, bm, kg, kh, fF, ah, g, cu, cv int32
	var ki, fG, fH, ai, aj, kj, ak, K, fI, kk, fJ, fK, aJ, kl, fL, bn int32
	var fM, fN, cw, aK, fO, bo, km, kn, fP, al, U, cx, ko, am, kp, fQ int32
	var cy, bp, fR, fS, cz, fT, fU, fV, cA, fW, cB, cC, kq, kr, ks, kt int32
	var ku, an, kv, fX, fY, cD, cE, fZ, cF, kw, cG, cH, aL, f0, bq, kx int32
	var ky, f1, ao, ap, kz, cI, cJ, kA, cK, f2, A, f3, f4, f5, V, br int32
	var cL, kB, cM, cN, kC, cO, f6, B, f7, f8, f9, W, bs, kD, kE, kF int32
	var kG, bt, kH, kI, kJ, kK, ga, kL, kM, kN, kO, aq, kP, kQ, gb, bu int32
	var bv, bw, kR, kS, kT, kU, gc, kV, kW, kX, kY, gd, j, cP, kZ, k0 int32
	var ge, bx, k1, k2, k3, k4, gf, k5, k6, by, cQ, gg, gh, bz, aM, cR int32
	var k7, k8, k9, aN, cS, cT, la, lb, lc, X, ld, le, lf, lg, bA, lh int32
	var li, lj, lk, gi, ll, lm, aO, gj, ar, ln, lo, aP, lp, lq, gk, lr int32
	var ls, gl, aQ, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, as, cU, lD int32
	var lE, lF, cV, lG, lH, cW int32
	var cX, bB, gm, lI, lJ, bC, lK, lL, lM, gn, lN, lO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gL, he, ht, hw, hR, hT, hV, hX, h3, jQ, kq, kD, kF, kN, lt, lv
	_, _, _, _ = lx, lz, lB, lG
	q = 0
	gp = m.G0
	b = gp - 400
	m.G0 = b
	if l3 <= l2 {
		cW = q
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gq {
		cW = q
		goto r
	}
	gr = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(gr)
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 24307284
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cY
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if gs&4 == cY {
		goto ah
	}
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	bB = base.I64_extend_i32_s(l2)
	if bB < cX {
		bC = bB
		goto o
	}
	gm = base.I64_extend_i32_s(l3)
	lI = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if lI < gm {
		bC = bB
		goto o
	}
	lJ = int64(*(*int32)(unsafe.Add(a, uint32(l1)+28)))
	if lJ < gm-cX {
		bC = bB
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gt + l2<<(uint(cZ)%32) - base.I32_wrap_i64(cX)<<(uint(cZ)%32)
	Fn26639(m, b+336, 0, b+328, l3-l2)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b))) = gv
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	g2 = *(*int32)(unsafe.Add(a, uint32(c9)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+44))
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, c9, b+336, l6)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 == 0 {
		goto ai
	}
aj:
	bY = b + 336
	dM = 0
	dN = 2147483647
	hZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+4)))
	if dO&2 != 0 {
		goto ak
	}
	dP = hZ
al:
	h0 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	dQ = base.I32_extend16_s(dO)
	if dQ < 0 {
		goto am
	}
	aZ = dQ >> 5
an:
	if dM < aZ {
		goto ao
	}
	bZ = aZ
ap:
	dR = aZ - bZ
	if dN < dR {
		goto aq
	}
	dS = dR
ar:
	e = Fn26901(m, dP+bZ<<1, dS)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if dT < 0 {
		goto as
	}
	dU = dT >> 5
at:
	if e == dU {
		goto A
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dV == 0 {
		goto au
	}
av:
	dW = 0
	t = dW
	ax = dW
aw:
	o = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dV != 0 {
		goto ax
	}
	if -1 <= ay {
		goto ay
	}
az:
	ic = Fn27028(m, o, ay+1, l6)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic == 0 {
		goto B
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dX = ie
aA:
	ig = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(ig+dX<<2))) = l2 + t
	ih = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ih + 1
B:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if dY < 0 {
		goto aB
	}
	dZ = dY >> 5
aC:
	if t == dZ {
		goto A
	}
	b3 = b + 336
	ij = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+4)))
	d1 = base.I32_extend16_s(d0)
	if d1 < 0 {
		goto aD
	}
	Z = d1 >> 5
aE:
	if t < Z {
		goto aF
	}
	d2 = Z
aG:
	d3 = 0
	if d3 <= t {
		goto aH
	}
	d4 = d3
aI:
	ik = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if d0&2 != 0 {
		goto aJ
	}
	a0 = ik
aK:
	D = d4
	d5 = 2
aL:
	if D < Z {
		goto aM
	}
	if 0 <= Z {
		b4 = D
		goto C
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(a0+D<<1))))
	if d6 == 0 {
		b4 = D
		goto C
	}
	d7 = d6
aN:
	az = D + 1
	if d7&64512 != 55296 {
		a1 = az
		goto D
	}
	if az == Z {
		a1 = az
		goto D
	}
	im = int32(*(*uint16)(unsafe.Add(a, uint32(a0+az<<1))))
	if im&64512 == 56320 {
		goto aO
	}
	d8 = az
aP:
	a1 = d8
D:
	d9 = 1
	ea = d5 - d9
	if d9 < ea {
		D = a1
		d5 = ea
		goto aL
	}
	b4 = a1
C:
	t = b4
	ax = ax + 1
	goto aw
r:
	m.G0 = b + 400
	return cW
s:
	lG = Fn26647(m, b+336)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	cW = cV
	goto r
m:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cU == 0 {
		cV = as
		goto s
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cU)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+4))
	m.T0[lE].(func(*base.Module, int32))(m, cU)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	cV = as
	goto s
o:
	Fn26919(m, l1, bC)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lK = Fn26917(m, l1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if lK < base.I64_extend_i32_s(l3) {
		goto aQ
	}
	bD = l3
aR:
	c0 = Fn25405(m, 20)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if c0 != 0 {
		goto aS
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gC {
		as = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	cV = q
	goto s
ah:
	bC = base.I64_extend_i32_s(l2)
	goto o
a:
	return 0
aQ:
	lL = Fn26917(m, l1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bD = base.I32_wrap_i64(lL)
	goto aR
E:
	lM = Fn26918(m, l1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gn = base.I64_extend_i32_s(bD)
	if lM < gn {
		goto F
	}
aT:
	L = *(*int32)(unsafe.Add(a, uint32(b)+332))
	aT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if -1 <= aT {
		goto aU
	}
aV:
	gX = Fn27028(m, L, aT+1, l6)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX == 0 {
		goto z
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = gZ
aW:
	g0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(g0+c8<<2))) = bD
	g1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = g1 + 1
	goto z
aX:
	gD = *(*int32)(unsafe.Add(a, uint32(bE)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	m.T0[gE].(func(*base.Module, int32))(m, bE)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gG {
		as = q
		goto m
	}
	goto E
aS:
	bE = Fn27020(m, c0, l6)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bE
	goto E
F:
	lN = Fn26918(m, l1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = Fn26915(m, l1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = Fn26658(m, b+336, gJ)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	c1 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+344))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if c2 < 0 {
		goto aY
	}
	c3 = c2 >> 5
aZ:
	if c1 < c3 {
		goto a0
	}
a1:
	lO = Fn26918(m, l1)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if lO < gn {
		goto F
	}
	goto aT
aY:
	c3 = gN
	goto aZ
a0:
	at = c1
	aR = bF
	aS = bF + 4
a2:
	if -1 <= at {
		goto a3
	}
a4:
	gP = Fn27028(m, aR, at+1, l6)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	if gP == 0 {
		goto a5
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aS)))
	c4 = gR
a6:
	gS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	*(*int32)(unsafe.Add(a, uint32(gS+c4<<2))) = base.I32_wrap_i64(lN)
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = gT + 1
a5:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+344))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if c6 < 0 {
		goto a7
	}
	c7 = c6 >> 5
a8:
	if c5 < c7 {
		at = c5
		aR = bG
		aS = bG + 4
		goto a2
	}
	goto a1
a3:
	gO = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if at < gO {
		c4 = at
		goto a6
	}
	goto a4
a7:
	c7 = gU
	goto a8
aU:
	gW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aT < gW {
		c8 = aT
		goto aW
	}
	goto aV
G:
	Fn26927(m, b+24)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	c = Fn27021(m, b+4, b5, l6)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if e < 0 {
		goto t
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jU <= e {
		goto t
	}
	jV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(jV+e<<2)))
	if jW != -1 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= bi {
		goto a9
	}
ba:
	fq = 1
	jY = Fn27028(m, c, bi+fq, l6)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if jY == 0 {
		j = fq
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = j0
bb:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j1+fr<<2))) = e
	fs = 1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j2 + fs
	j = fs
b:
	cP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if cP != 0 {
		goto bc
	}
bd:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= bx {
		goto be
	}
bf:
	k2 = Fn27028(m, c, bx+1, l6)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if k2 == 0 {
		goto bg
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = k4
bh:
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(k5+gf<<2))) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k6 + 1
bg:
	by = j + 1
bi:
	cQ = 0
	if cQ < by {
		goto bj
	}
	ar = cQ
bk:
	ln = Fn26922(m, l1, base.I64_extend_i32_s(l3))
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aP == 0 {
		aQ = ar
		goto p
	}
	if aP <= 0 {
		goto bl
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(lp+aP<<2-4)))
	gk = lq
bm:
	if gk != l3 {
		aQ = ar
		goto p
	}
	if l5 != 0 {
		goto bn
	}
	if 0 < aP {
		goto bo
	}
bp:
	aQ = ar - 1
p:
	lt = Fn27022(m, c)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = Fn27022(m, u)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	lx = Fn27022(m, P)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = Fn27022(m, f)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = Fn27022(m, d)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	as = aQ
	goto m
u:
	jQ = Fn26647(m, b+24)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	as = q
	goto m
bq:
	jN = *(*int32)(unsafe.Add(a, uint32(k)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	m.T0[jO].(func(*base.Module, int32))(m, k)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto u
ai:
	g6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g6)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	da = Fn25405(m, 20)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if da == 0 {
		goto br
	}
	k = Fn27020(m, da, l6)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ha {
		goto bq
	}
	db = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+268)) = uint16(db)
	dc = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dc
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dc
	hb = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dd = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if dd < 0 {
		goto bs
	}
	bH = dd >> 5
bt:
	if 0 < bH {
		goto bu
	}
	aw = bH
bv:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bV != 0 {
		goto bw
	}
	aY = l2 + aw
v:
	Fn24181(m, k, aY, l6)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bX != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	hR = Fn26655(m, b+336, b+24)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = Fn26647(m, b+200)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = Fn26647(m, b+264)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = Fn26647(m, b+24)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	goto aj
br:
	g8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < g8 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto u
bs:
	bH = hb
	goto bt
bu:
	l = 0
bz:
	de = int32(*(*uint16)(unsafe.Add(a, uint32(b)+268)))
	if de&1 != 0 {
		goto bA
	}
	df = de & 30
bB:
	*(*uint16)(unsafe.Add(a, uint32(b)+268)) = uint16(df)
	bI = b + 336
	hc = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(bI)+4)))
	if bJ < 0 {
		goto bC
	}
	bK = bJ >> 5
bD:
	if uint32(bK) <= uint32(l) {
		N = 65535
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if bJ&2 != 0 {
		goto bE
	}
	bL = hd
bF:
	dg = bL + l<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	if r&63488 != 55296 {
		N = r
		goto c
	}
	if r&1024 == 0 {
		goto bG
	}
	if l <= 0 {
		N = r
		goto c
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(dg-2))))
	if dj&64512 != 55296 {
		N = r
		goto c
	}
	N = r + dj<<10 - 56613888
c:
	dk = N
bH:
	dl = dk
	aU = l
bI:
	he = Fn26658(m, b+264, dl)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	bM = b + 336
	hg = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bM)+4)))
	dn = base.I32_extend16_s(dm)
	if dn < 0 {
		goto bJ
	}
	Y = dn >> 5
bK:
	if aU < Y {
		goto bL
	}
	do = Y
bM:
	dp = 0
	if dp <= aU {
		goto bN
	}
	dq = dp
bO:
	hh = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if dm&2 != 0 {
		goto bP
	}
	aV = hh
bQ:
	C = dq
	dr = 2
bR:
	if C < Y {
		goto bS
	}
	if 0 <= Y {
		n = C
		goto H
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(aV+C<<1))))
	if ds == 0 {
		n = C
		goto H
	}
	dt = ds
bT:
	au = C + 1
	if dt&64512 != 55296 {
		aW = au
		goto I
	}
	if au == Y {
		aW = au
		goto I
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(aV+au<<1))))
	if hj&64512 == 56320 {
		goto bU
	}
	du = au
bV:
	aW = du
I:
	dv = 1
	dw = dr - dv
	if dv < dw {
		C = aW
		dr = dw
		goto bR
	}
	n = aW
H:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if dx < 0 {
		goto bW
	}
	dy = dx >> 5
bX:
	if n == dy {
		goto bY
	}
	bN = b + 336
	hl = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(bN)+4)))
	if bO < 0 {
		goto bZ
	}
	bP = bO >> 5
b0:
	if uint32(bP) <= uint32(n) {
		O = 65535
		goto d
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	if bO&2 != 0 {
		goto b1
	}
	bQ = hm
b2:
	dz = bQ + n<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if s&63488 != 55296 {
		O = s
		goto d
	}
	if s&1024 == 0 {
		goto b3
	}
	if n <= 0 {
		O = s
		goto d
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dz-2))))
	if dC&64512 != 55296 {
		O = s
		goto d
	}
	O = s + dC<<10 - 56613888
d:
	bR = O
b4:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	hn = *(*int32)(unsafe.Add(a, uint32(dD)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+60))
	hp = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, dD, bR)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	if hp == 0 {
		dl = bR
		aU = n
		goto bI
	}
bY:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	hr = *(*int32)(unsafe.Add(a, uint32(dE)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	ht = m.T0[hs].(func(*base.Module, int32, int32, int32, int32) int32)(m, dE, b+264, b+200, l6)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	dF = 0
	hv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(b)+204)))
	if dG < dF {
		goto b5
	}
	dH = dG >> 5
b6:
	hw = Fn26686(m, b+24, b+200, dF, dH)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bS != 0 {
		goto b7
	}
	aX = l2 + l
q:
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dI = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if dI < 0 {
		goto b8
	}
	dJ = dI >> 5
b9:
	if av < dJ {
		goto ca
	}
cb:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dL = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if dL < 0 {
		goto cc
	}
	bU = dL >> 5
cd:
	if n < bU {
		l = n
		goto bz
	}
	aw = bU
	goto bv
bA:
	df = 2
	goto bB
bC:
	bK = hc
	goto bD
bE:
	bL = b + 342
	goto bF
bG:
	dh = l + 1
	if dh == bK {
		N = r
		goto c
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bL+dh<<1))))
	if di&64512 != 56320 {
		N = r
		goto c
	}
	dk = r<<10 + di - 56613888
	goto bH
bJ:
	Y = hg
	goto bK
bL:
	do = aU
	goto bM
bN:
	dq = do
	goto bO
bP:
	aV = b + 342
	goto bQ
bS:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(aV+C<<1))))
	dt = hi
	goto bT
bU:
	du = C + 2
	goto bV
bW:
	dy = hk
	goto bX
bZ:
	bP = hl
	goto b0
b1:
	bQ = b + 342
	goto b2
b3:
	dA = n + 1
	if dA == bP {
		O = s
		goto d
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+dA<<1))))
	if dB&64512 != 56320 {
		O = s
		goto d
	}
	bR = s<<10 + dB - 56613888
	goto b4
b5:
	dH = hv
	goto b6
b7:
	bT = 0
	if l < bT {
		aX = bT
		goto q
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if hy <= l {
		aX = bT
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(hz+l<<2)))
	aX = hA
	goto q
b8:
	dJ = hB
	goto b9
ca:
	if -1 <= av {
		goto ce
	}
cf:
	hD = Fn27028(m, k, av+1, l6)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	if hD == 0 {
		goto cg
	}
	hF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = hF
ch:
	hG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(hG+dK<<2))) = aX
	hH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = hH + 1
cg:
	hI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if hI <= 0 {
		goto q
	}
	goto cb
ce:
	hC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if av < hC {
		dK = av
		goto ch
	}
	goto cf
cc:
	bU = hJ
	goto cd
bw:
	bW = 0
	if aw < bW {
		aY = bW
		goto v
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if hK <= aw {
		aY = bW
		goto v
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	hM = *(*int32)(unsafe.Add(a, uint32(hL+aw<<2)))
	aY = hM
	goto v
bx:
	hO = *(*int32)(unsafe.Add(a, uint32(bX)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	m.T0[hP].(func(*base.Module, int32))(m, bX)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto by
A:
	b5 = e + 1
	d = Fn27021(m, b+200, b5, l6)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= a2 {
		goto ci
	}
cj:
	ip = Fn27028(m, d, a2+1, l6)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == 0 {
		goto ck
	}
	ir = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eb = ir
cl:
	is = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(is+eb<<2))) = 0
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = it + 1
ck:
	if 0 < e {
		goto cm
	}
cn:
	f = Fn27021(m, b+180, b5, l6)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if 0 <= e {
		goto co
	}
cp:
	P = Fn27021(m, b+160, e, l6)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	Fn27024(m, P, e)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	u = Fn27021(m, b+140, e, l6)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	Fn27024(m, u, e)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	ei = b + 24
	ej = 112
	base.MemoryFill(m, ei, int32(0), ej)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 878368812
	ek = Fn26929(m, ei, b+336, l6)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l6)))
	if iM <= 0 {
		goto cq
	}
cr:
	if e <= 0 {
		goto G
	}
	i = 0
	h = q
	b6 = q
cs:
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i < iO {
		goto ct
	}
cu:
	Fn26919(m, b+24, base.I64_extend_i32_s(h))
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	em = 0
	iS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	iT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(el)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+8))
	p = m.T0[iV].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, el, b+24, 20, e, em, iS, iT, em)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if p == 0 {
		goto J
	}
	iX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if iX <= 0 {
		goto J
	}
	iY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	if iZ == 1 {
		a5 = p
		goto K
	}
J:
	b7 = b + 336
	i0 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(b7)+4)))
	if b8 < 0 {
		goto cv
	}
	b9 = b8 >> 5
cw:
	if uint32(b9) <= uint32(h) {
		Q = 65535
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if b8&2 != 0 {
		goto cx
	}
	ca = i1
cy:
	en = ca + h<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	if v&63488 != 55296 {
		Q = v
		goto e
	}
	if v&1024 == 0 {
		goto cz
	}
	if h <= 0 {
		Q = v
		goto e
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(en-2))))
	if eq&64512 != 55296 {
		Q = v
		goto e
	}
	Q = v + eq<<10 - 56613888
e:
	er = Q
cA:
	i2 = Fn26551(m, l0+156, er)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 != 0 {
		a5 = p
		goto K
	}
	if p < 0 {
		goto L
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if i4 <= p {
		goto L
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(i5+p<<2))) = 255
L:
	if p < 0 {
		goto M
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if i6 <= p {
		goto M
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(i7+p<<2))) = 1
M:
	a5 = p + 1
K:
	if 0 < a5 {
		goto cB
	}
cC:
	cb = b + 336
	jm = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(cb)+4)))
	if cc < 0 {
		goto cD
	}
	cd = cc >> 5
cE:
	if uint32(cd) <= uint32(h) {
		R = 65535
		goto f
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if cc&2 != 0 {
		goto cF
	}
	ce = jn
cG:
	ez = ce + h<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if x&63488 != 55296 {
		R = x
		goto f
	}
	if x&1024 == 0 {
		goto cH
	}
	if h <= 0 {
		R = x
		goto f
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ez-2))))
	if eC&64512 != 55296 {
		R = x
		goto f
	}
	R = x + eC<<10 - 56613888
f:
	a8 = R
cI:
	cf = base.B2i32(uint32(a8-65382) < 58) | base.B2i32(a8 != 12539)&base.B2i32(uint32(a8-12449) < 94)
	if cf == 0 {
		goto cJ
	}
	eD = 1
	if (b6^eD)&eD == 0 {
		T = cf
		goto g
	}
	eE = 1
	cg = b + 336
	jo = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+4)))
	eG = base.I32_extend16_s(eF)
	if eG < 0 {
		goto cK
	}
	aa = eG >> 5
cL:
	if h < aa {
		goto cM
	}
	eH = aa
cN:
	eI = 0
	if eI <= h {
		goto cO
	}
	eJ = eI
cP:
	jp = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if eF&2 != 0 {
		goto cQ
	}
	a9 = jp
cR:
	E = eJ
	eK = 2
cS:
	if E < aa {
		goto cT
	}
	if 0 <= aa {
		bb = E
		goto N
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(a9+E<<1))))
	if eL == 0 {
		bb = E
		goto N
	}
	eM = eL
cU:
	aA = E + 1
	if eM&64512 != 55296 {
		ba = aA
		goto O
	}
	if aA == aa {
		ba = aA
		goto O
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(a9+aA<<1))))
	if jr&64512 == 56320 {
		goto cV
	}
	eN = aA
cW:
	ba = eN
O:
	eO = 1
	eP = eK - eO
	if eO < eP {
		E = ba
		eK = eP
		goto cS
	}
	bb = ba
N:
	js = *(*int32)(unsafe.Add(a, uint32(b)+344))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if eQ < 0 {
		goto cX
	}
	eR = eQ >> 5
cY:
	if eR <= bb {
		aD = eE
		goto P
	}
	F = bb
	aB = eE
cZ:
	ch = b + 336
	jt = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(ch)+4)))
	if ci < 0 {
		goto c0
	}
	cj = ci >> 5
c1:
	if uint32(cj) <= uint32(F) {
		S = 65535
		goto h
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if ci&2 != 0 {
		goto c2
	}
	ck = ju
c3:
	eS = ck + F<<1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	if y&63488 != 55296 {
		S = y
		goto h
	}
	if y&1024 == 0 {
		goto c4
	}
	if F <= 0 {
		S = y
		goto h
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eS-2))))
	if eV&64512 != 55296 {
		S = y
		goto h
	}
	S = y + eV<<10 - 56613888
h:
	bc = S
c5:
	if uint32(bc-65382) < 58 {
		goto Q
	}
	if base.B2i32(bc != 12539)&base.B2i32(uint32(bc-12449) < 94) != 0 {
		goto Q
	}
	aD = aB
P:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i < fa {
		goto c6
	}
	fb = 0
c7:
	if uint32(aD) <= 8 {
		goto c8
	}
	fc = 8192
c9:
	cm = 1
	H = aD + i
	if fa <= H {
		T = cm
		goto g
	}
	fd = fb + fc
	jD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(jD+H<<2)))
	if uint32(jE) <= uint32(fd) {
		T = cm
		goto g
	}
	if H < 0 {
		goto R
	}
	jF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jF <= H {
		goto R
	}
	jG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jG+H<<2))) = fd
R:
	if H < 0 {
		goto S
	}
	jH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if jH <= H {
		goto S
	}
	jI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(jI+H<<2))) = i
S:
	T = cm
g:
	cn = b + 336
	jJ = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+4)))
	ff = base.I32_extend16_s(fe)
	if ff < 0 {
		goto da
	}
	ac = ff >> 5
db:
	if h < ac {
		goto dc
	}
	fg = ac
dd:
	fh = 0
	if fh <= h {
		goto de
	}
	fi = fh
df:
	jK = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if fe&2 != 0 {
		goto dg
	}
	bg = jK
dh:
	I = fi
	fj = 2
di:
	if I < ac {
		goto dj
	}
	if 0 <= ac {
		co = I
		goto T
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(bg+I<<1))))
	if fk == 0 {
		co = I
		goto T
	}
	fl = fk
dk:
	aE = I + 1
	if fl&64512 != 55296 {
		bh = aE
		goto U
	}
	if aE == ac {
		bh = aE
		goto U
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(bg+aE<<1))))
	if jM&64512 == 56320 {
		goto dl
	}
	fm = aE
dm:
	bh = fm
U:
	fn = 1
	fo = fj - fn
	if fn < fo {
		I = bh
		fj = fo
		goto di
	}
	co = bh
T:
	fp = i + 1
	if fp != e {
		i = fp
		h = co
		b6 = T
		goto cs
	}
	goto G
ak:
	dP = b + 342
	goto al
am:
	aZ = h0
	goto an
ao:
	bZ = dM
	goto ap
aq:
	dS = dN
	goto ar
as:
	dU = h1
	goto at
au:
	b0 = Fn25405(m, 20)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if b0 != 0 {
		goto dn
	}
do:
	Fn22809(m, b+332, b0, l6)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < h6 {
		as = q
		goto m
	}
	goto av
dn:
	h3 = Fn27020(m, b0, l6)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto do
ax:
	b1 = 0
	if t < b1 {
		b2 = b1
		goto V
	}
	if ay <= t {
		b2 = b1
		goto V
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7+t<<2)))
	b2 = h8
V:
	if ax < 0 {
		goto W
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if h9 <= ax {
		goto W
	}
	ia = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(ia+ax<<2))) = b2
W:
	goto B
ay:
	ib = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ay < ib {
		dX = ay
		goto aA
	}
	goto az
aB:
	dZ = ii
	goto aC
aD:
	Z = ij
	goto aE
aF:
	d2 = t
	goto aG
aH:
	d4 = d2
	goto aI
aJ:
	a0 = b + 342
	goto aK
aM:
	il = int32(*(*uint16)(unsafe.Add(a, uint32(a0+D<<1))))
	d7 = il
	goto aN
aO:
	d8 = D + 2
	goto aP
ci:
	io = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 < io {
		eb = a2
		goto cl
	}
	goto cj
cm:
	ec = e
dp:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= a3 {
		goto dq
	}
dr:
	iv = Fn27028(m, d, a3+1, l6)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if iv == 0 {
		goto ds
	}
	ix = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = ix
dt:
	iy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(iy+ed<<2))) = -1
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iz + 1
ds:
	ee = ec - 1
	if ee != 0 {
		ec = ee
		goto dp
	}
	goto cn
dq:
	iu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 < iu {
		ed = a3
		goto dt
	}
	goto dr
co:
	ef = e + 1
du:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if -1 <= a4 {
		goto dv
	}
dw:
	iC = Fn27028(m, f, a4+1, l6)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if iC == 0 {
		goto dx
	}
	iE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eg = iE
dy:
	iF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(iF+eg<<2))) = -1
	iG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = iG + 1
dx:
	eh = ef - 1
	if eh != 0 {
		ef = eh
		goto du
	}
	goto cp
dv:
	iB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a4 < iB {
		eg = a4
		goto dy
	}
	goto dw
cq:
	iN = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	*(*int32)(unsafe.Add(a, uint32(ek)+8)) = iN | 8
	goto cr
ct:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+i<<2)))
	if iQ == -1 {
		T = b6
		goto g
	}
	goto cu
cv:
	b9 = i0
	goto cw
cx:
	ca = b + 342
	goto cy
cz:
	eo = h + 1
	if eo == b9 {
		Q = v
		goto e
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(ca+eo<<1))))
	if ep&64512 != 56320 {
		Q = v
		goto e
	}
	er = v<<10 + ep - 56613888
	goto cA
cB:
	es = 0
	a6 = es
	a7 = es
dz:
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i < et {
		goto dA
	}
	eu = 0
dB:
	ja = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if a6 < ja {
		goto dC
	}
	ev = 0
dD:
	jd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if a6 < jd {
		goto dE
	}
	ew = 0
dF:
	w = ew + i
	if w < 0 {
		goto n
	}
	if et <= w {
		goto n
	}
	ex = eu + ev
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(jg+w<<2)))
	if uint32(jh) <= uint32(ex) {
		goto n
	}
	if w < 0 {
		goto X
	}
	ji = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ji <= w {
		goto X
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jj+w<<2))) = ex
X:
	if w < 0 {
		goto n
	}
	jk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if jk <= w {
		goto n
	}
	jl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(jl+w<<2))) = i
n:
	ey = a6 + 1
	if a5 != ey {
		a6 = ey
		a7 = a7 + 4
		goto dz
	}
	goto cC
dA:
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+i<<2)))
	eu = i9
	goto dB
dC:
	jb = *(*int32)(unsafe.Add(a, uint32(P)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+a7)))
	ev = jc
	goto dD
dE:
	je = *(*int32)(unsafe.Add(a, uint32(u)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(je+a7)))
	ew = jf
	goto dF
cD:
	cd = jm
	goto cE
cF:
	ce = b + 342
	goto cG
cH:
	eA = h + 1
	if eA == cd {
		R = x
		goto f
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(ce+eA<<1))))
	if eB&64512 != 56320 {
		R = x
		goto f
	}
	a8 = x<<10 + eB - 56613888
	goto cI
cJ:
	T = cf
	goto g
cK:
	aa = jo
	goto cL
cM:
	eH = h
	goto cN
cO:
	eJ = eH
	goto cP
cQ:
	a9 = b + 342
	goto cR
cT:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(a9+E<<1))))
	eM = jq
	goto cU
cV:
	eN = E + 2
	goto cW
cX:
	eR = js
	goto cY
dG:
	if 18 < uint32(aB) {
		T = 1
		goto g
	}
	aD = eW
	goto P
Q:
	eW = aB + 1
	cl = b + 336
	jv = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(cl)+4)))
	eY = base.I32_extend16_s(eX)
	if eY < 0 {
		goto dH
	}
	ab = eY >> 5
dI:
	if F < ab {
		goto dJ
	}
	eZ = ab
dK:
	e0 = 0
	if e0 <= F {
		goto dL
	}
	e1 = e0
dM:
	jw = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	if eX&2 != 0 {
		goto dN
	}
	bd = jw
dO:
	G = e1
	e2 = 2
dP:
	if G < ab {
		goto dQ
	}
	if 0 <= ab {
		bf = G
		goto Y
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(bd+G<<1))))
	if e3 == 0 {
		bf = G
		goto Y
	}
	e4 = e3
dR:
	aC = G + 1
	if e4&64512 != 55296 {
		be = aC
		goto Z
	}
	if aC == ab {
		be = aC
		goto Z
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(bd+aC<<1))))
	if jy&64512 == 56320 {
		goto dS
	}
	e5 = aC
dT:
	be = e5
Z:
	e6 = 1
	e7 = e2 - e6
	if e6 < e7 {
		G = be
		e2 = e7
		goto dP
	}
	bf = be
Y:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+344))
	e8 = int32(*(*int16)(unsafe.Add(a, uint32(b)+340)))
	if e8 < 0 {
		goto dU
	}
	e9 = e8 >> 5
dV:
	if base.B2i32(bf < e9)&base.B2i32(uint32(aB) < 19) != 0 {
		F = bf
		aB = eW
		goto cZ
	}
	goto dG
c0:
	cj = jt
	goto c1
c2:
	ck = b + 342
	goto c3
c4:
	eT = F + 1
	if eT == cj {
		S = y
		goto h
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(ck+eT<<1))))
	if eU&64512 != 56320 {
		S = y
		goto h
	}
	bc = y<<10 + eU - 56613888
	goto c5
dH:
	ab = jv
	goto dI
dJ:
	eZ = F
	goto dK
dL:
	e1 = eZ
	goto dM
dN:
	bd = b + 342
	goto dO
dQ:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(bd+G<<1))))
	e4 = jx
	goto dR
dS:
	e5 = G + 2
	goto dT
dU:
	e9 = jz
	goto dV
c6:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(jA+i<<2)))
	fb = jB
	goto c7
c8:
	jC = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[125])))
	fc = jC
	goto c9
da:
	ac = jJ
	goto db
dc:
	fg = h
	goto dd
de:
	fi = fg
	goto df
dg:
	bg = b + 342
	goto dh
dj:
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(bg+I<<1))))
	fl = jL
	goto dk
dl:
	fm = I + 2
	goto dm
t:
	if l5 == 0 {
		goto dW
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= bj {
		goto dX
	}
dY:
	j4 = Fn27028(m, c, bj+1, l6)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 == 0 {
		goto dZ
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = j6
d0:
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j7+ft<<2))) = e
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j8 + 1
dZ:
	fu = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if fu < j9 {
		j = fu
		goto b
	}
	bk = 1
	if e < 0 {
		j = bk
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ka <= e {
		j = bk
		goto b
	}
	kb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(kb+e<<2)))
	if fv <= 0 {
		j = bk
		goto b
	}
	cp = fv
	cq = bk
	cr = e
	z = cp
	aF = cq
	aG = cr
d1:
	ad = b + 336
	cs = 0
	kc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	fx = base.I32_extend16_s(fw)
	if fx < cs {
		goto d2
	}
	ae = fx >> 5
d3:
	if cs < ae {
		goto d4
	}
	af = ae
d5:
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if fw&2 != 0 {
		goto d6
	}
	ag = kd
d7:
	if 0 < z {
		goto d8
	}
	if z == 0 {
		g = af
		goto i
	}
	if af <= 0 {
		g = af
		goto i
	}
	ct = 0 - z
	aI = af
d9:
	fE = 1
	bm = aI - fE
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(ag+bm<<(uint(fE)%32)))))
	if kg&64512 != 56320 {
		goto ea
	}
	if uint32(aI) < 2 {
		ah = bm
		goto aa
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(ag+aI<<1-4))))
	if kh&64512 == 55296 {
		goto eb
	}
	fF = bm
ec:
	ah = fF
aa:
	if ct < 2 {
		g = ah
		goto i
	}
	if 0 < ah {
		ct = ct - 1
		aI = ah
		goto d9
	}
	g = ah
i:
	cu = b + 336
	cv = 0
	ki = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+4)))
	fH = base.I32_extend16_s(fG)
	if fH < cv {
		goto ed
	}
	ai = fH >> 5
ee:
	if cv < ai {
		goto ef
	}
	aj = ai
eg:
	kj = *(*int32)(unsafe.Add(a, uint32(cu)+16))
	if fG&2 != 0 {
		goto eh
	}
	ak = kj
ei:
	if 0 < aG {
		goto ej
	}
	if aG == 0 {
		U = aj
		goto j
	}
	if aj <= 0 {
		U = aj
		goto j
	}
	cw = 0 - aG
	aK = aj
ek:
	fO = 1
	bo = aK - fO
	km = int32(*(*uint16)(unsafe.Add(a, uint32(ak+bo<<(uint(fO)%32)))))
	if km&64512 != 56320 {
		goto el
	}
	if uint32(aK) < 2 {
		al = bo
		goto ab
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(ak+aK<<1-4))))
	if kn&64512 == 55296 {
		goto em
	}
	fP = bo
en:
	al = fP
ab:
	if cw < 2 {
		U = al
		goto j
	}
	if 0 < al {
		cw = cw - 1
		aK = al
		goto ek
	}
	U = al
j:
	cx = U - g
	ko = m.G0
	am = ko - 16
	m.G0 = am
	kp = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	cy = base.I32_extend16_s(fQ)
	if cy < 0 {
		goto eo
	}
	bp = cy >> 5
ep:
	if g < bp {
		goto eq
	}
	fR = bp
er:
	fS = 0
	if fS <= g {
		goto es
	}
	cz = fS
et:
	if fQ&17 == 0 {
		goto eu
	}
ev:
	cB = -2
	cC = b + 342
ac:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = cC + cz<<1
	kq = Fn26636(m, b+264, 0, am+12, cB)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = kr
	m.G0 = am + 16
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	kt = Fn26388(m, ks, b+264)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if kt == 0 {
		goto ew
	}
	kN = Fn26647(m, b+264)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	aq = aF
w:
	kP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if kP <= z {
		j = aq
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(kQ+z<<2)))
	if 0 < gb {
		cp = gb
		cq = aq
		cr = z
		z = cp
		aF = cq
		aG = cr
		goto d1
	}
	j = aq
	goto b
a9:
	jX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bi < jX {
		fr = bi
		goto bb
	}
	goto ba
ex:
	bu = 1
	bv = e
ey:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= bw {
		goto ez
	}
eA:
	kS = Fn27028(m, c, bw+1, l6)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if kS == 0 {
		goto eB
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = kU
eC:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(kV+gc<<2))) = bv
	kW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = kW + 1
eB:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if kX <= bv {
		j = bu
		goto b
	}
	kY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(kY+bv<<2)))
	if 0 < gd {
		bu = bu + 1
		bv = gd
		goto ey
	}
	j = bu
	goto b
dW:
	if 0 < e {
		goto ex
	}
	j = 0
	goto b
dX:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj < j3 {
		ft = bj
		goto d0
	}
	goto dY
d2:
	ae = kc
	goto d3
d4:
	af = cs
	goto d5
d6:
	ag = b + 342
	goto d7
d8:
	J = af
	fy = z + 1
eD:
	if J < ae {
		goto eE
	}
	if 0 <= ae {
		g = J
		goto i
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(ag+J<<1))))
	if fz == 0 {
		g = J
		goto i
	}
	fA = fz
eF:
	aH = J + 1
	if fA&64512 != 55296 {
		bl = aH
		goto ad
	}
	if aH == ae {
		bl = aH
		goto ad
	}
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(ag+aH<<1))))
	if kf&64512 == 56320 {
		goto eG
	}
	fB = aH
eH:
	bl = fB
ad:
	fC = 1
	fD = fy - fC
	if fC < fD {
		J = bl
		fy = fD
		goto eD
	}
	g = bl
	goto i
eE:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(ag+J<<1))))
	fA = ke
	goto eF
eG:
	fB = J + 2
	goto eH
ea:
	ah = bm
	goto aa
eb:
	fF = aI - 2
	goto ec
ed:
	ai = ki
	goto ee
ef:
	aj = cv
	goto eg
eh:
	ak = b + 342
	goto ei
ej:
	K = aj
	fI = aG + 1
eI:
	if K < ai {
		goto eJ
	}
	if 0 <= ai {
		U = K
		goto j
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(ak+K<<1))))
	if fJ == 0 {
		U = K
		goto j
	}
	fK = fJ
eK:
	aJ = K + 1
	if fK&64512 != 55296 {
		bn = aJ
		goto ae
	}
	if aJ == ai {
		bn = aJ
		goto ae
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(ak+aJ<<1))))
	if kl&64512 == 56320 {
		goto eL
	}
	fL = aJ
eM:
	bn = fL
ae:
	fM = 1
	fN = fI - fM
	if fM < fN {
		K = bn
		fI = fN
		goto eI
	}
	U = bn
	goto j
eJ:
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(ak+K<<1))))
	fK = kk
	goto eK
eL:
	fL = K + 2
	goto eM
el:
	al = bo
	goto ab
em:
	fP = aK - 2
	goto en
eo:
	bp = kp
	goto ep
eq:
	fR = g
	goto er
es:
	cz = fR
	goto et
eu:
	fT = bp - cz
	if cx < fT {
		goto eN
	}
	fU = fT
eO:
	fV = 0
	if fV <= cx {
		goto eP
	}
	cA = fV
eQ:
	if cy&2 != 0 {
		goto eR
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if fW != 0 {
		cB = cA
		cC = fW
		goto ac
	}
	goto ev
eN:
	fU = cx
	goto eO
eP:
	cA = fU
	goto eQ
eR:
	cB = cA
	cC = b + 342
	goto ac
ew:
	an = b + 336
	kv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	fY = base.I32_extend16_s(fX)
	if fY < 0 {
		goto eS
	}
	cD = fY >> 5
eT:
	if g < cD {
		goto eU
	}
	cE = cD
eV:
	fZ = 0
	if fZ <= g {
		goto eW
	}
	cF = fZ
eX:
	kw = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if fX&2 != 0 {
		goto eY
	}
	cG = kw
eZ:
	if cF <= 0 {
		ap = cF
		goto af
	}
	cH = 1
	aL = cE
e0:
	f0 = 1
	bq = aL - f0
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(cG+bq<<(uint(f0)%32)))))
	if kx&64512 != 56320 {
		goto e1
	}
	if uint32(aL) < 2 {
		ao = bq
		goto ag
	}
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(cG+aL<<1-4))))
	if ky&64512 == 55296 {
		goto e2
	}
	f1 = bq
e3:
	ao = f1
ag:
	if cH < 2 {
		ap = ao
		goto af
	}
	if 0 < ao {
		cH = cH - 1
		aL = ao
		goto e0
	}
	ap = ao
af:
	kz = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	if cI < 0 {
		goto e4
	}
	cJ = cI >> 5
e5:
	if uint32(cJ) <= uint32(ap) {
		V = 65535
		goto k
	}
	kA = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if cI&2 != 0 {
		goto e6
	}
	cK = kA
e7:
	f2 = cK + ap<<1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f2))))
	if A&63488 != 55296 {
		V = A
		goto k
	}
	if A&1024 == 0 {
		goto e8
	}
	if ap <= 0 {
		V = A
		goto k
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(f2-2))))
	if f5&64512 != 55296 {
		V = A
		goto k
	}
	V = A + f5<<10 - 56613888
k:
	br = V
e9:
	if 58 <= uint32(br-65382) {
		goto fa
	}
fb:
	cL = b + 336
	kB = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(cL)+4)))
	if cM < 0 {
		goto fc
	}
	cN = cM >> 5
fd:
	if uint32(cN) <= uint32(g) {
		W = 65535
		goto l
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	if cM&2 != 0 {
		goto fe
	}
	cO = kC
ff:
	f6 = cO + g<<1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	if B&63488 != 55296 {
		W = B
		goto l
	}
	if B&1024 == 0 {
		goto fg
	}
	if g <= 0 {
		W = B
		goto l
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(f6-2))))
	if f9&64512 != 55296 {
		W = B
		goto l
	}
	W = B + f9<<10 - 56613888
l:
	bs = W
fh:
	kD = Fn26647(m, b+264)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if uint32(bs-65382) < 58 {
		aq = aF
		goto w
	}
	if base.B2i32(bs != 12539)&base.B2i32(uint32(bs-12449) < 94) != 0 {
		aq = aF
		goto w
	}
fi:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= bt {
		goto fj
	}
fk:
	kI = Fn27028(m, c, bt+1, l6)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if kI == 0 {
		goto fl
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = kK
fm:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(kL+ga<<2))) = z
	kM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = kM + 1
fl:
	aq = aF + 1
	goto w
fn:
	kF = Fn26647(m, b+264)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto fi
eS:
	cD = kv
	goto eT
eU:
	cE = g
	goto eV
eW:
	cF = cE
	goto eX
eY:
	cG = b + 342
	goto eZ
e1:
	ao = bq
	goto ag
e2:
	f1 = aL - 2
	goto e3
e4:
	cJ = kz
	goto e5
e6:
	cK = b + 342
	goto e7
e8:
	f3 = ap + 1
	if f3 == cJ {
		V = A
		goto k
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(cK+f3<<1))))
	if f4&64512 != 56320 {
		V = A
		goto k
	}
	br = A<<10 + f4 - 56613888
	goto e9
fa:
	if base.B2i32(br != 12539)&base.B2i32(uint32(br-12449) < 94) == 0 {
		goto fn
	}
	goto fb
fc:
	cN = kB
	goto fd
fe:
	cO = b + 342
	goto ff
fg:
	f7 = g + 1
	if f7 == cN {
		W = B
		goto l
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(cO+f7<<1))))
	if f8&64512 != 56320 {
		W = B
		goto l
	}
	bs = B<<10 + f8 - 56613888
	goto fh
fj:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt < kH {
		ga = bt
		goto fm
	}
	goto fk
ez:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bw < kR {
		gc = bw
		goto eC
	}
	goto eA
bc:
	if cP <= 0 {
		goto fo
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ+cP<<2-4)))
	ge = k0
fp:
	if l2 <= ge {
		by = j
		goto bi
	}
	goto bd
fo:
	ge = 0
	goto fp
be:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx < k1 {
		gf = bx
		goto bh
	}
	goto bf
bj:
	gg = 0
	gh = -1
	bz = by
	aM = cQ
	cR = by<<2 - 4
fq:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bz <= k7 {
		goto fr
	}
	aN = 0
fs:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cS != 0 {
		goto ft
	}
	X = l2 + aN
x:
	if X <= gh {
		aO = aM
		goto y
	}
	if l2 == X {
		goto fu
	}
fv:
	bA = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= bA {
		goto fw
	}
fx:
	li = Fn27028(m, l4, bA+1, l6)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li == 0 {
		goto fy
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gi = lk
fz:
	ll = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(ll+gi<<2))) = X
	lm = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = lm + 1
fy:
	aO = aM + 1
y:
	gj = 1
	if uint32(gj) < uint32(bz) {
		gh = X
		bz = bz - gj
		aM = aO
		cR = cR - 4
		goto fq
	}
	ar = aO
	goto bk
fr:
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8+cR)))
	aN = k9
	goto fs
ft:
	cT = 0
	if aN < cT {
		X = cT
		goto x
	}
	la = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if la <= aN {
		X = cT
		goto x
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(lb+aN<<2)))
	X = lc
	goto x
fu:
	if base.B2i32(l5 != gg)&base.B2i32(gg < l2) == 0 {
		aO = aM
		goto y
	}
	ld = Fn26922(m, l1, base.I64_extend_i32_u(l2-1))
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = Fn26551(m, l0+460, ld)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if lf == 0 {
		aO = aM
		goto y
	}
	goto fv
fw:
	lh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bA < lh {
		gi = bA
		goto fz
	}
	goto fx
bl:
	gk = 0
	goto bm
bn:
	lr = Fn26551(m, l0+308, ln)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if lr != 0 {
		aQ = ar
		goto p
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if 0 < gl {
		goto fA
	}
fB:
	aQ = ar - 1
	goto p
fA:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gl - 1
	goto fB
bo:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aP - 1
	goto bp
}
