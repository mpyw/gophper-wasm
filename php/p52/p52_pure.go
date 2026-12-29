//go:build !arm64 && !amd64

package p52

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p51"
	"math"
	"unsafe"
)

func Fn123(m *base.Module, l0 int32, l1 int32) int32 {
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
	cH = Fn9467(m)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = cH
	Fn11260(m, cH, 4, 36, 0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = gs
I:
	gt = Fn28022(m, l0)
	a = m.M
	cJ = Fn11258(m, cI, l0, gt)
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
	ix = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = D
	iy = Fn11298(m, iw, l0, ix, u+16)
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
	b = Fn9498(m, 1, 144)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = Fn9499(m, l0)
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
	Fn313(m, b)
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
	aX = Fn28022(m, l0)
	a = m.M
	aY = Fn28022(m, aW)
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
	G = Fn9490(m, c1<<3)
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
	bj = Fn9490(m, c3)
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
	H = Fn9490(m, c7*6)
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
	bo = Fn9498(m, 1, c8*20+40)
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
	Fn9443(m, H)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bs = Fn9490(m, g2)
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
	bE = Fn9498(m, 1, as)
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
	fJ = Fn9462(m)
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
	Fn9443(m, G)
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
	c = Fn9498(m, 1, 48)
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
	ho = Fn9500(m, q, dr)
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
	hA = Fn9500(m, s, ej)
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
	Fn9443(m, e6)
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
	Fn9443(m, e8)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	Fn9443(m, c)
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
	h9 = Fn28022(m, aI)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fs = h9 + ck
	ft = fs + 1
	fu = Fn9491(m, fq, ft)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fu
	fv = Fn28022(m, aI)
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
	Fn9443(m, dk)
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
	K = Fn9490(m, base.I32_wrap_i64(fV)*12)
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
	bv = Fn9490(m, da<<4)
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
	Fn9443(m, K)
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
	an = Fn9490(m, base.I32_wrap_i64(f4))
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
	Fn9443(m, an)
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
	aq = Fn9490(m, base.I32_wrap_i64(f5))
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
	Fn9443(m, aq)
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
	Fn9443(m, c)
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
	Fn9443(m, fn)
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
	Fn9443(m, cj)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if fi == 0 {
		goto D
	}
	Fn9443(m, fi)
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
	Fn9443(m, fk)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	Fn9443(m, c)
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
	hl = Fn9500(m, q+1, N)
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
	Fn9443(m, O)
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
	Fn9443(m, ed)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto d
cp:
	Fn9443(m, eb)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto cq
cr:
	Fn9443(m, ec)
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
	hx = Fn9500(m, s+1, Q)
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
	fe = Fn319(m, d+12)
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
	fg = Fn319(m, d+12)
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
	Fn317(m, c)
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
	Fn9443(m, fb)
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
	Fn9443(m, fd)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	Fn9443(m, c)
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
	Fn9443(m, e4)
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
	Fn9443(m, e7)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto bN
cw:
	Fn9443(m, e9)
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
	Fn9443(m, fc)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto cA
cg:
	Fn9443(m, fj)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto ch
cc:
	Fn9443(m, fl)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto cd
ce:
	Fn9443(m, fm)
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
	h7 = Fn28015(m, aI, aK+h6)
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
	ik = Fn28022(m, U)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fB = ik + cl
	fC = fB + fA
	fD = Fn9491(m, aK, fC)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fD
	fE = Fn28022(m, U)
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
	ij = Fn28015(m, U, aK+ii)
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
	cr = Fn9490(m, W+1)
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
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	aT = Fn9463(m)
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
	G = Fn9490(m, ar)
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
	v = Fn324(m)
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
	w = Fn324(m)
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
	y = Fn328(m)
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
	Fn351(m, b, 8602407)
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
	Fn9443(m, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if p != 0 {
		goto M
	}
	Fn334(m, cv)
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
	Fn325(m, cw)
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
	Fn325(m, cx)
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
	Fn329(m, cy)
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
	Fn351(m, i, 8756046)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if l6 != 0 {
		goto Y
	}
	Fn334(m, bD)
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
	bv = Fn9498(m, bt, bu-c+bt)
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
	eB = Fn353(m, b+76, 4)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = eB
	eC = Fn353(m, b+76, 2)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = eC
	eD = Fn353(m, b+76, 2)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = eD
	eE = Fn353(m, b+76, 2)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = eE
	eF = Fn353(m, b+76, 2)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+32)) = eF
	eG = Fn353(m, b+76, 2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(O)+40)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	Fn9443(m, bv)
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
	aj = Fn9498(m, cj, d-aZ+cj)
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
	Q = Fn352(m, b+76, 12)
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
	Fn351(m, b, 8607334)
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
	Fn9443(m, aj)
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
	af = Fn9498(m, bS, 21)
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
	et = Fn352(m, b+76, 4)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(bT))) = et
	dh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh + 1
	eu = Fn352(m, b+76, 2)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = eu
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj + 1
	ev = Fn352(m, b+76, 2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dl)+16)) = ev
	dm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm + 1
	ew = Fn352(m, b+76, 2)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(do)+24)) = ew
	dp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp + 1
	ex = Fn352(m, b+76, 2)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dr)+32)) = ex
	ds = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ds + 1
	ey = Fn352(m, b+76, 2)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(du)+40)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Fn9443(m, af)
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
	a3 = Fn9498(m, bO, c-aZ+U+bO)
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
	eq = Fn352(m, b+76, 9)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(eq)
	Fn9443(m, a3)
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
	Fn351(m, b, 8450764)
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
func Fn1723(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9498(m, 1, 28)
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
	eJ = Fn28022(m, l1)
	a = m.M
	bL = eJ + l1
	if uint32(bL) < uint32(l1) {
		goto i
	}
	O = 20733615
	aH = bL
N:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eK != eL {
		goto i
	}
	aI = aH - 1
	if 20733612 <= uint32(O) {
		goto O
	}
P:
	if uint32(O) < 20733612 {
		bM = aI
		goto Q
	}
i:
	eM = Fn28022(m, l1)
	a = m.M
	bM = eM + l1
Q:
	bN = bM - l1 + 1
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if eN&1040 != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 20733612
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	eV = Fn11852(m, f+28, 4096, 8558448, f)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn28030(m, l1, 8821703)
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
	P = Fn9269(m, l1, 8992232, 8, bO, bO)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if P == 0 {
		goto j
	}
	e0 = Fn9247(m, P, c+224)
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
	R = Fn9490(m, Q)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	e7 = Fn9240(m, P, R, e6)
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
	Fn1749(m, l0, fa, 8765201, 0)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
k:
	fc = Fn9235(m, P, 3)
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
	if G == 9937512 {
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
	Fn9443(m, cB)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	a5 = aj
l:
	Fn9443(m, d)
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
	Fn9443(m, cF)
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
	r = Fn9498(m, 1, 28)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if r == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	fL = Fn12073(m, E, b+8296)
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
	s = Fn9267(m, E, 8, 0)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if s == 0 {
		v = V
		goto c
	}
	fP = Fn9268(m, s, b+4175)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP != 0 {
		goto ah
	}
	gm = Fn9235(m, s, 3)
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
	if bE == 9937512 {
		goto r
	}
	if bE == 0 {
		goto an
	}
	d7 = bE
ao:
	Fn9443(m, d7)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
r:
	Fn9443(m, r)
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
	x = Fn9464(m)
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
	y = Fn9464(m)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if y != 0 {
		goto aq
	}
	hr = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn1721(m, hr)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn1721(m, ht)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
ar:
	Fn1752(m, w, 20)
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
	fq = Fn9454(m, aM, 10793984)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	S = fq
aw:
	base.MemoryCopy(m, S, int32(9937512), int32(10793984))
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
	Fn1749(m, l0, 0, 9261531, c+96)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	G = a3
	H = k
	goto e
M:
	bK = 9937512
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 20733612
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bN
	eO = Fn11852(m, f+28, 4096, 8559731, f+16)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eR = Fn12075(m, eQ, 4)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != -1 {
		goto U
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+28))
	Fn9443(m, eT)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto S
X:
	ff = Fn9235(m, P, 3)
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
	Fn1749(m, l0, 0, 8428178, c+208)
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
	Fn1749(m, l0, e2, 9261259, c+160)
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
	bP = 8845093
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = bP
	Fn1749(m, l0, 0, 8566076, c+176)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto k
aA:
	bP = 8712430
	goto aB
az:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aJ
	Fn1749(m, l0, 0, 9261498, c+192)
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
	Fn1749(m, l0, 0, 9261561, c+144)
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
	Fn1749(m, l0, 0, 8957497, c+128)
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
	Fn1749(m, l0, 0, 8433071, c+112)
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
	Fn9443(m, cz)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto aO
ae:
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = E
	Fn1776(m, 9261987, U+80)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto af
ag:
	Fn1752(m, h, 28)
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
	Fn27998(m, l, e, 12, 1157)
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
	Fn1730(m, h, E, b+8444, b+8272)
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
	ba = Fn9116(m, b - -64, 4096, 8562068, b+32)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if ba < 0 {
		goto aR
	}
	fY = Fn12073(m, b - -64, b+8296)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != -1 {
		goto aS
	}
aT:
	f1 = Fn9268(m, s, b+4175)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 != 0 {
		goto A
	}
	f3 = Fn9235(m, s, 3)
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
	Fn27998(m, am, an, 4, 1156)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if an != 0 {
		goto aU
	}
aV:
	Fn9443(m, am)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto p
aW:
	ge = Fn9235(m, s, 3)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	am = al
	an = cV
	goto B
aR:
	fS = Fn28022(m, E)
	a = m.M
	fT = Fn28022(m, b+4175)
	a = m.M
	Fn1752(m, h, fS+fT+2)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	fW = Fn9235(m, s, 3)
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
	cR = Fn9491(m, X, cQ)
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
	Fn1752(m, h, cQ)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = Fn9235(m, s, 3)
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
	ga = Fn9500(m, b - -64, cU)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al+Y<<2))) = ga
	cV = Y + 1
	gc = Fn9268(m, s, b+4175)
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
	Fn1730(m, h, gh, b+8444, b+8272)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ao)))
	Fn9443(m, gj)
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
	Fn27998(m, l, e, 12, 1157)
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
	Fn1776(m, 8446184, 0)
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
	ad = Fn9490(m, dO)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ad
	if ad != 0 {
		goto be
	}
	Fn1752(m, h, dO)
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
	do = 9236546
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = do
	if gA != 0 {
		goto bk
	}
	dp = 9357320
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dp
	if gz&32 != 0 {
		goto bm
	}
	dq = 20733600
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dq
	gC = Fn27967(m, c0, 9313832, b+16)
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
	ax = Fn28030(m, bl, 20733600)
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
	dp = 9296934
	goto bl
bm:
	dq = 20733605
	goto bn
J:
	gG = Fn27978(m, 9321623, 39, 1, c0)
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
	Fn1749(m, h, dJ, 9229489, b)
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
	Fn9443(m, bA)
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
	Fn9443(m, g9)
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
	Fn9443(m, bC)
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
	Fn9443(m, hc)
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
	Fn9443(m, d5)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto b1
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if bG == 9937512 {
		goto L
	}
	if bG == 0 {
		goto b2
	}
	ea = bG
b3:
	Fn9443(m, ea)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
L:
	Fn9443(m, p)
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
	Fn9443(m, d8)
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
func Fn2330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, b, aG, c, aH, aI, aJ, aK, aL, aM, aN, d, aO, aP, aQ, aR int32
	var aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, f, a2, a3, a4, a5 int32
	var a6, a7, a8, g, a9, ba, bb, bc, bd, be, bf, h, bg, bh, bi, bj int32
	var bk, bl, bm, i, bn, bo, bp, bq, br, bs, bt, j, bu, bv, bw, bx int32
	var by, bz, bA, k, bB, bC, bD, bE, bF, bG, bH, l, bI, bJ, bK, bL int32
	var bM, bN, bO, n, bP, bQ, bR, bS, bT, bU, bV, o, bW, bX, bY, bZ int32
	var b0, b1, b2, p, b3, b4, b5, b6, b7, b8, b9, q, ca, cb, cc, cd int32
	var ce, cf, cg, r, ch, ci, cj, ck, cl, cm, cn, s, co, cp, cq, cr int32
	var cs, ct, cu, t, cv, cw, cx, cy, cz, cA, cB, u, cC, cD, cE, cF int32
	var cG, cH, cI, v, cJ, cK, cL, cM, cN, cO, cP, w, cQ, cR, cS, cT int32
	var cU, cV, cW, x, cX, cY, cZ, c0, c1, c2, c3, y, c4, c5, c6, c7 int32
	var c8, c9, da, z, db, dc, dd, de, df, dg, dh, A, di, dj, dk, dl int32
	var dm, dn, do, B, dp, dq, dr, ds, dt, du, dv, C, dw, dx, dy, dz int32
	var dA, dB, dC, D, dD, dE, dF, dG, dH, dI, dJ, E, dK, dL, dM, dN int32
	var dO, dP, dQ, F, dR, dS, dT, dU, dV, dW, dX, G, dY, dZ, d0, d1 int32
	var d2, d3, d4, H, d5, d6, d7, d8, d9, ea, eb, I, ec, ed, ee, ef int32
	var eg, eh, ei, J, ej, ek, el, em, en, eo, ep, K, eq, er, es, et int32
	var eu, ev, ew, L, ex, ey, ez, eA, eB, eC, eD, N, eE, eF, eG, eH int32
	var eI, eJ, eK, O, eL, eM, eN, eO, eP, eQ, eR, P, eS, eT, eU, eV int32
	var eW, eX, eY, Q, eZ, e0, e1, e2, e3, e4, e5, R, e6, e7, e8, e9 int32
	var fa, fb, fc, S, fd, fe, ff, fg, fh, fi, fj, T, fk, fl, fm, fn int32
	var fo, fp, fq, U, fr, fs, ft, fu, fv, fw, fx, V, fy, fz, fA, fB int32
	var fC, fD, fE, W, fF, fG, fH, fI, fJ, fK, fL, X, fM, fN, fO, fP int32
	var fQ, fR, fS, Y, fT, fU, fV, fW, fX, fY, fZ, Z, f0, f1, f2, f3 int32
	var f4, f5, f6, aa, f7, f8, f9, ga, gb, gc, gd, ab, ge, gf, gg, gh int32
	var gi, gj, gk, ac, gl, gm, gn, gp, gq, gr, gs, ad, gt, gu, gv, gw int32
	var gx, gy, gz, ae, gA, gB, gC, gD, gE, gF, gG, af, gH, gI, gJ, gK int32
	var gL, gM, gN, ag, gO, gP, gQ, gR, gS, gT, gU, ah, gV, gW, gX, gY int32
	var gZ, g0, g1, ai, g2, g3, g4, g5, g6, g7, g8, aj, g9, ha, hb, hc int32
	var hd, he, hf, ak, hg, hh, hi, hj, hk, hl, hm, al, hn, ho, hp, hq int32
	var hr, hs, ht, am, hu, hv, hw, hx, an, hy, hz, ao, hA, hB, hC, hD int32
	var hE, ap, hF, hG, aq, hH, hI, hJ, hK, hL, ar, hM, hN, as, hO, hP int32
	var hQ, hR, hS, at, hT, hU, au, hV, av, hW, hX, hY, hZ, aw, h0, h1 int32
	var ax, h2, h3, h4, h5, h6, ay, h7, h8, az, h9, aA, ia, ib, ic, id int32
	var aB, ie, ig, aC, ih, aD, ii, ij, ik, il, im, aE, in, io int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aS, aZ, a6, bd, bk, br, by, bF, bM, bT, b0, b7, ce, cl, cs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cz, cG, cN, cU, c1, c8, df, dm, dt, dA, dH, dO, dV, d2, d9, eg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = en, eu, eB, eI, eP, eW, e3, fa, fh, fo, fv, fC, fJ, fQ, fX, f4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gb, gi, gq, gx, gE, gL, gS, gZ, g6, hd, hk, hr, hu, hB, hI, hP
	_, _, _, _ = hW, h3, ia, ii
	aF = m.G0
	b = aF - 336
	m.G0 = b
	Fn11260(m, 25538200, 35, 0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = Fn11708(m, 9191030, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, 3, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766444
	aL = Fn11291(m, 25538200, aJ, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = Fn11708(m, 9178909, 3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[16]))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, d, 3, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766392
	aS = Fn11291(m, 25538200, aQ, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = Fn11708(m, 9176333, 3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[16]))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, e, 3, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766340
	aZ = Fn11291(m, 25538200, aX, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = Fn11708(m, 9202537, 4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[16]))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, f, 4, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767648
	a6 = Fn11291(m, 25538200, a4, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = Fn11708(m, 9182901, 6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[16]))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, g, 6, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767752
	bd = Fn11291(m, 25538200, bb, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	h = Fn11708(m, 9169137, 6)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[16]))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, h, 6, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767700
	bk = Fn11291(m, 25538200, bi, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn9443(m, h)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	i = Fn11708(m, 9179787, 6)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[16]))
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, i, 6, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767804
	br = Fn11291(m, 25538200, bp, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn9443(m, i)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	j = Fn11708(m, 9183024, 10)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[16]))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, j, 10, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767960
	by = Fn11291(m, 25538200, bw, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn9443(m, j)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	k = Fn11708(m, 9172930, 10)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, _consts[16]))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, k, 10, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767908
	bF = Fn11291(m, 25538200, bD, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn9443(m, k)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	l = Fn11708(m, 9194314, 6)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[16]))
	bK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, l, 6, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767856
	bM = Fn11291(m, 25538200, bK, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn9443(m, l)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = Fn11708(m, 9183172, 8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[16]))
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, n, 8, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20769424
	bT = Fn11291(m, 25538200, bR, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn9443(m, n)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	o = Fn11708(m, 9173173, 8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, _consts[16]))
	bY = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, o, 8, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20769476
	b0 = Fn11291(m, 25538200, bY, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn9443(m, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	p = Fn11708(m, 9181893, 8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[16]))
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, p, 8, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20769528
	b7 = Fn11291(m, 25538200, b5, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn9443(m, p)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	q = Fn11708(m, 9194868, 8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[16]))
	cc = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, q, 8, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20769580
	ce = Fn11291(m, 25538200, cc, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn9443(m, q)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	r = Fn11708(m, 9164207, 9)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, _consts[16]))
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, r, 9, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766972
	cl = Fn11291(m, 25538200, cj, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn9443(m, r)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	s = Fn11708(m, 9209120, 9)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[16]))
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, s, 9, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767024
	cs = Fn11291(m, 25538200, cq, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn9443(m, s)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	t = Fn11708(m, 9168683, 9)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, _consts[16]))
	cx = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, t, 9, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767076
	cz = Fn11291(m, 25538200, cx, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn9443(m, t)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	u = Fn11708(m, 9209760, 9)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, _consts[16]))
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, u, 9, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20767128
	cG = Fn11291(m, 25538200, cE, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn9443(m, u)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	v = Fn11708(m, 8704930, 9)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[16]))
	cL = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, v, 9, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20794600
	cN = Fn11291(m, 25538200, cL, b)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn9443(m, v)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	w = Fn11708(m, 9189498, 10)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, _consts[16]))
	cS = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, w, 10, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20794288
	cU = Fn11291(m, 25538200, cS, b)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn9443(m, w)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	x = Fn11708(m, 9189564, 10)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[16]))
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, x, 10, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20794340
	c1 = Fn11291(m, 25538200, cZ, b)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9443(m, x)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	y = Fn11708(m, 9189542, 10)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[16]))
	c6 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, y, 10, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20794392
	c8 = Fn11291(m, 25538200, c6, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9443(m, y)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	z = Fn11708(m, 9184731, 10)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, _consts[16]))
	dd = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, z, 10, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20794444
	df = Fn11291(m, 25538200, dd, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn9443(m, z)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	A = Fn11708(m, 9184797, 10)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, _consts[16]))
	dk = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, A, 10, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20794496
	dm = Fn11291(m, 25538200, dk, b)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn9443(m, A)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	B = Fn11708(m, 9184775, 10)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, _consts[16]))
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, B, 10, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20794548
	dt = Fn11291(m, 25538200, dr, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn9443(m, B)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	C = Fn11708(m, 8428902, 6)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[16]))
	dy = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, C, 6, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20769632
	dA = Fn11291(m, 25538200, dy, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn9443(m, C)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	D = Fn11708(m, 9168421, 9)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[16]))
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, D, 9, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20769632
	dH = Fn11291(m, 25538200, dF, b)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn9443(m, D)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	E = Fn11708(m, 8439207, 4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, _consts[16]))
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, E, 4, 1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20763952
	dO = Fn11291(m, 25538200, dM, b)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn9443(m, E)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	F = Fn11708(m, 8632478, 11)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, _consts[16]))
	dT = m.T0[dS].(func(*base.Module, int32, int32, int32) int32)(m, F, 11, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764004
	dV = Fn11291(m, 25538200, dT, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn9443(m, F)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	G = Fn11708(m, 9193144, 7)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[16]))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, G, 7, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20752260
	d2 = Fn11291(m, 25538200, d0, b)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn9443(m, G)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	H = Fn11708(m, 9193197, 5)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[16]))
	d7 = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, H, 5, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20755392
	d9 = Fn11291(m, 25538200, d7, b)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn9443(m, H)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	I = Fn11708(m, 8994838, 6)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[16]))
	ee = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, I, 6, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20755444
	eg = Fn11291(m, 25538200, ee, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn9443(m, I)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	J = Fn11708(m, 8973983, 6)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, _consts[16]))
	el = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, J, 6, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20755496
	en = Fn11291(m, 25538200, el, b)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn9443(m, J)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	K = Fn11708(m, 9193376, 6)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, _consts[16]))
	es = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, K, 6, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20755548
	eu = Fn11291(m, 25538200, es, b)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	Fn9443(m, K)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	L = Fn11708(m, 9193239, 7)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[16]))
	ez = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, L, 7, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20755600
	eB = Fn11291(m, 25538200, ez, b)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn9443(m, L)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	N = Fn11708(m, 9182409, 6)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, _consts[16]))
	eG = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, N, 6, 1)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20755652
	eI = Fn11291(m, 25538200, eG, b)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn9443(m, N)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	O = Fn11708(m, 9182282, 7)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[16]))
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, O, 7, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20755704
	eP = Fn11291(m, 25538200, eN, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn9443(m, O)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	P = Fn11708(m, 8495913, 5)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, _consts[16]))
	eU = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, P, 5, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766288
	eW = Fn11291(m, 25538200, eU, b)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	Fn9443(m, P)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	Q = Fn11708(m, 9005907, 8)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[16]))
	e1 = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, Q, 8, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766816
	e3 = Fn11291(m, 25538200, e1, b)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	Fn9443(m, Q)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	R = Fn11708(m, 8973960, 8)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[16]))
	e8 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, R, 8, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766868
	fa = Fn11291(m, 25538200, e8, b)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn9443(m, R)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	S = Fn11708(m, 8772738, 8)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, _consts[16]))
	ff = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, S, 8, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20766920
	fh = Fn11291(m, 25538200, ff, b)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	Fn9443(m, S)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	T = Fn11708(m, 9193174, 5)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, _consts[16]))
	fm = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, T, 5, 1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20811128
	fo = Fn11291(m, 25538200, fm, b)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn9443(m, T)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	U = Fn11708(m, 9182227, 5)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, _consts[16]))
	ft = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, U, 5, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20811180
	fv = Fn11291(m, 25538200, ft, b)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	Fn9443(m, U)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	V = Fn11708(m, 9187178, 4)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, _consts[16]))
	fA = m.T0[fz].(func(*base.Module, int32, int32, int32) int32)(m, V, 4, 1)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20811232
	fC = Fn11291(m, 25538200, fA, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	Fn9443(m, V)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	W = Fn11708(m, 9164059, 6)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, _consts[16]))
	fH = m.T0[fG].(func(*base.Module, int32, int32, int32) int32)(m, W, 6, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20811284
	fJ = Fn11291(m, 25538200, fH, b)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	Fn9443(m, W)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	X = Fn11708(m, 9189509, 10)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, _consts[16]))
	fO = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, X, 10, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764056
	fQ = Fn11291(m, 25538200, fO, b)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	Fn9443(m, X)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Y = Fn11708(m, 9189575, 10)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, _consts[16]))
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, Y, 10, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764144
	fX = Fn11291(m, 25538200, fV, b)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	Fn9443(m, Y)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	Z = Fn11708(m, 9189553, 10)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[16]))
	f2 = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, Z, 10, 1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764196
	f4 = Fn11291(m, 25538200, f2, b)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn9443(m, Z)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	aa = Fn11708(m, 9189531, 10)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[16]))
	f9 = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, aa, 10, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764248
	gb = Fn11291(m, 25538200, f9, b)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	Fn9443(m, aa)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ab = Fn11708(m, 9189520, 10)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, _consts[16]))
	gg = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, ab, 10, 1)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764300
	gi = Fn11291(m, 25538200, gg, b)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	Fn9443(m, ab)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	ac = Fn11708(m, 9184742, 10)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, _consts[16]))
	gn = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, ac, 10, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764352
	gq = Fn11291(m, 25538200, gn, b)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn9443(m, ac)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	ad = Fn11708(m, 9184808, 10)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, _consts[16]))
	gv = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, ad, 10, 1)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764404
	gx = Fn11291(m, 25538200, gv, b)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	Fn9443(m, ad)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	ae = Fn11708(m, 9184786, 10)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, _consts[16]))
	gC = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, ae, 10, 1)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764456
	gE = Fn11291(m, 25538200, gC, b)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn9443(m, ae)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	af = Fn11708(m, 9184764, 10)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, _consts[16]))
	gJ = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, af, 10, 1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764508
	gL = Fn11291(m, 25538200, gJ, b)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	Fn9443(m, af)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	ag = Fn11708(m, 9184753, 10)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, _consts[16]))
	gQ = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, ag, 10, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764560
	gS = Fn11291(m, 25538200, gQ, b)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	Fn9443(m, ag)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	ah = Fn11708(m, 9178515, 10)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, _consts[16]))
	gX = m.T0[gW].(func(*base.Module, int32, int32, int32) int32)(m, ah, 10, 1)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764612
	gZ = Fn11291(m, 25538200, gX, b)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn9443(m, ah)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ai = Fn11708(m, 9178559, 10)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[16]))
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, ai, 10, 1)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764664
	g6 = Fn11291(m, 25538200, g4, b)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	Fn9443(m, ai)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	aj = Fn11708(m, 9178548, 10)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, _consts[16]))
	hb = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, aj, 10, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764716
	hd = Fn11291(m, 25538200, hb, b)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn9443(m, aj)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	ak = Fn11708(m, 9178537, 10)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, _consts[16]))
	hi = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, ak, 10, 1)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764768
	hk = Fn11291(m, 25538200, hi, b)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	Fn9443(m, ak)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	al = Fn11708(m, 9178526, 10)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, _consts[16]))
	hp = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, al, 10, 1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = 20764820
	hr = Fn11291(m, 25538200, hp, b)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	Fn9443(m, al)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	am = 1
	hu = Fn9955(m, 9130015, 9, am, am, l1)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, _consts[17]))
	hx = Fn11258(m, hw, 8973320, 9)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, _consts[18]))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+328))
	ao = 0
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	hB = Fn9728(m, an+32, hz, ao, base.B2i32(hA != 2), 3, ao)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, _consts[17]))
	hE = Fn11258(m, hD, 8831783, 14)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, _consts[18]))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+328))
	aq = 0
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	hI = Fn9728(m, ap+32, hG, aq, base.B2i32(hH != 2), 3, aq)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, _consts[17]))
	hL = Fn11258(m, hK, 8474435, 9)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, _consts[18]))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+328))
	as = 0
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	hP = Fn9728(m, ar+32, hN, as, base.B2i32(hO != 2), 3, as)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, _consts[17]))
	hS = Fn11258(m, hR, 9190934, 11)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, _consts[18]))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+328))
	au = 0
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = 2
	hW = Fn9728(m, at+32, hU, au, base.B2i32(hV != av), av, au)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, _consts[17]))
	hZ = Fn11258(m, hY, 8532897, 11)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, _consts[18]))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+328))
	ax = 0
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	h3 = Fn9728(m, aw+32, h1, ax, base.B2i32(h2 != 2), 1, ax)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[17]))
	h6 = Fn11258(m, h5, 8532897, 11)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, _consts[18]))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+328))
	az = 0
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = 2
	ia = Fn9728(m, ay+32, h8, az, base.B2i32(h9 != aA), aA, az)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, _consts[17]))
	id = Fn11258(m, ic, 8772114, 9)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, _consts[18]))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+328))
	aC = 0
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = 2
	ii = Fn9728(m, aB+32, ig, aC, base.B2i32(ih != aD), aD, aC)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), int32(332))
	ik = *(*int32)(unsafe.Add(a, _consts[16]))
	il = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, 8435338, 11, 1)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 20812096
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = il
	aE = Fn9623(m, b, 0, 32)
	a = m.M
	in = m.ExcPending
	if in == 0 {
		*(*int32)(unsafe.Add(a, _consts[19])) = aE
		*(*int32)(unsafe.Add(a, uint32(aE)+252)) = 1555
		io = 25538248
		base.MemoryCopy(m, io, int32(23223184), int32(104))
		*(*int32)(unsafe.Add(a, _consts[20])) = 1556
		*(*int32)(unsafe.Add(a, _consts[21])) = 1557
		*(*int32)(unsafe.Add(a, _consts[22])) = 16
		m.G0 = b + 336
		return 0
	}
a:
	return 0
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aa, dq, bG, bH, c, q, l, r, s, j, o, t, n, p, b, bI int32
	var J, ae, aU, az, ap, ab, bJ, u, af, aA, bK, aV, aW, dr, bL, aX int32
	var ds, bM, aB, K, dt, bN, aY, aZ, du, bO, a0, dv, bP, aC, ac, dw int32
	var bQ, dx, dy, bR, bS, d, f, g, h, i, a1, aq, bT, H, dz, dA int32
	var dB, a2, bU, a3, dC, a4, dD, dE, bV, dF, bW, bX, bY, dG, dH, v int32
	var bZ, ag, a5, b0, a6, dI, a7, dJ, dK, b1, dL, b2, a8, b3, b4, ar int32
	var dM, dN, dO, dP, b5, dQ, b6, dR, b7, a9, ba, bb, dS, bc, b8, dT int32
	var dU, b9, dV, ca, cb, aD, cc, dW, cd, O, dX, dY, dZ, ce, d0, cf int32
	var cg, ch, aE, d1, d2, d3, d4, ci, d5, bd, as, aF, d6, d7, d8, d9 int32
	var cj, ea, ck, aG, eb, ec, ed, ee, cl, ef, eg, cm, cn, be, eh, co int32
	var aH, ei, cp, ej, ek, cq, el, cr, em, aI, en, cs, eo, I, ep, at int32
	var bf, ct, bg, eq, bh, er, es, cu, et, aJ, cv, cw, cx, cy, eu, bi int32
	var ev, ew, ex, cz, ey, cA, cB, bj, ez, eA, eB, eC, cC, eD, aK, eE int32
	var eF, eG, eH, cD, eI, cE, aL, eJ, eK, eL, eM, cF, eN, eO, bk, eP int32
	var cG, bl, eQ, cH, eR, cI, eS, eT, ah, cJ, cK, cL, ai, cM, cN, eU int32
	var au, eV, eW, eX, eY, eZ, e0, e1, bm, cO, cP, cQ, cR, cS, bn, cT int32
	var cU, e2, e3, cV, cW, cX, bo, e4, cY, e5, aM, bp, av, cZ, aj, aN int32
	var e6, c0, e7, bq, e8, e9, br, fa, bs, fb, fc, fd, c1, aw, fe, c2 int32
	var ff, fg, aO, fh, fi, fj, fk, c3, c4, c5, fl, c6, c7, bt, fm, aP int32
	var bu, bv, fn, fo, fp, bw, aQ, bx, by, c8, c9, da, fq, db, bz, bA int32
	var dc, bB, fr, bC, dd, fs, ft, de, fu, df, dg, dh, di, fv, fw, aR int32
	var fx, ak, aS, fy, fz, dj, bD, fA, dk, aT, al, am, an, P, Q, R int32
	var S, T, U, V, W, X, Y, e, ao, L, ad, N, Z, fB, fC, dl int32
	var fD, fE, fF, w, x, y, z, A, B, C, D, E, F, k, G, fG int32
	var dm, dn, bE, do, dp, fH, bF, fI, fJ, fK, fL, fM, fN, fO, ax, ay int32
	var fP int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dx, dA, dD, dJ, dN, dT, dY, d2, d7, ec, er, ew, eF, eK, fb, fi
	_, _ = fn, fs
	aa = 0
	dq = m.G0
	bG = dq - 224
	m.G0 = bG
	if l7 != 0 {
		goto t
	}
	bH = 12
u:
	c = l0
	q = l1
	l = l2
	r = l3
	s = l4
	j = l5
	o = l6
	t = l7
	n = l8
	p = l9
	b = bG
	bI = -1
	J = aa
	ae = aa
	aU = aa
	az = aa
	ap = aa
	ab = aa
	bJ = aa
	u = bH
v:
	if bI != 1 {
		goto w
	}
	d = ae
	f = aU
	g = az
	h = ap
	i = ab
	a1 = bJ
x:
	aq = 0
	if a1 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	H = Fn9504(m, 1, j, 5)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	if H == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dA = Fn2348(m, c, q, l, h)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2 == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = bU + 2
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a3) < uint32(dC) {
		bW = a2
		bX = a3
		bY = bU
		goto B
	}
	a4 = a3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dD = Fn11745(m, c, a4, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	dF = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = bV
	bX = a4
	bY = dF
B:
	dG = 8250
	*(*uint16)(unsafe.Add(a, uint32(bW+bY)+16)) = uint16(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = s
	v = J
	bZ = j - l
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = bZ - 2
	if uint32(a5) < uint32(f+u+g) {
		goto E
	}
	if ag == 0 {
		goto F
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	b7 = ag
	a9 = dR
	ba = a5
G:
	bb = a9 + 2
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bb) < uint32(dS) {
		ca = b7
		cb = a9
		aD = bb
		cc = ba
		goto H
	}
	bc = bb
	b8 = ba
I:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dT = Fn11745(m, c, bc, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = b9
	cb = dV
	aD = bc
	cc = b8
H:
	dW = 16189
	*(*uint16)(unsafe.Add(a, uint32(ca+cb)+16)) = uint16(dW)
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = aD
	O = aD + f
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dX) <= uint32(O) {
		goto J
	}
	cf = cd
	cg = aD
K:
	if f != 0 {
		goto L
	}
M:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = O
	aE = O + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d1) <= uint32(aE) {
		goto N
	}
	ci = ch
O:
	d5 = 63
	*(*uint8)(unsafe.Add(a, uint32(aE+ci+15))) = uint8(d5)
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = aE
	as = cc - f
	if t&1 == 0 {
		goto P
	}
	aK = O + 2
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eE) <= uint32(aK) {
		goto Q
	}
	cD = bd
R:
	eI = 81
	*(*uint8)(unsafe.Add(a, uint32(aK+cD+15))) = uint8(eI)
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = aK
	aL = O + 3
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eJ) <= uint32(aL) {
		goto S
	}
	cF = cE
T:
	eN = 63
	*(*uint8)(unsafe.Add(a, uint32(aL+cF+15))) = uint8(eN)
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = aL
	bk = as - 7
	if bk == 0 {
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bl = bk
V:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eQ = Fn27878(m, d, b+196, b+192, b+188, b+184)
	a = m.M
	if eQ == -1 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	cI = 0
	eS = Fn27878(m, d, cI, cI, b+188, b+184)
	a = m.M
	if eS == -1 {
		goto Y
	}
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(ah) <= uint32(H) {
		aM = ah
		goto i
	}
	cJ = ah - H
	cK = cJ & 3
	cL = 0
	if uint32(H-ah) <= 4294967292 {
		goto aa
	}
	cR = H
	cS = cL
ab:
	bn = cR
	cT = cS
	cU = cK
ac:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2<<2)+uint32(_consts[23])))
	cV = e3 + cT
	cW = 1
	cX = cU - cW
	if cX != 0 {
		bn = bn + cW
		cT = cV
		cU = cX
		goto ac
	}
	bo = cV
ad:
	if uint32(bo) <= uint32(bk) {
		aM = ah
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	e4 = base.I32_div_u_s(bo+(9-as), int32(3))
	cY = bl - e4
	if cY != 0 {
		bl = cY
		goto V
	}
	aM = ah
i:
	bp = as - 5
	if uint32(H) < uint32(aM) {
		goto ae
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if db != 0 {
		bz = db
		bA = bp
		goto l
	}
	bC = 2
	dd = bp
af:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fs = Fn11745(m, c, bC, 0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	fu = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = de
	dg = bC
	dh = fu
	di = dd
ag:
	fv = 15679
	*(*uint16)(unsafe.Add(a, uint32(df+dh)+16)) = uint16(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	aR = 0
	fx = Fn27878(m, d, aR, aR, aR, aR)
	a = m.M
	if fx != -1 {
		ak = v
		aS = di
		goto e
	}
j:
	al = v
	am = H
	an = 6
b:
	P = c
	Q = q
	R = l
	S = r
	T = s
	U = j
	V = o
	W = t
	X = n
	Y = p
	e = b
	ao = an
	L = al
	ad = am
	N = aq
	Z = u
c:
	*(*int32)(unsafe.Add(a, _consts[24])) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	if d&1 == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	if h&1 == 0 {
		goto aj
	}
ak:
	if N == 0 {
		goto k
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if fB&64 != 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	dl = fC - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	Fn9443(m, N)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		k = e
		G = Z
		goto a
	}
k:
	if ad != 0 {
		goto al
	}
am:
	if a1 == 0 {
		ax = e
		ay = ao
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	Fn11862(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		k = e
		G = Z
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bH = 11
	goto u
d:
	m.G0 = ax + 224
	return ay
a:
	fG = int32(m.ExcTag)
	fP = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fG == 0 {
		goto an
	}
	m.ExcPending = 1
ao:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aU
	af = Fn28022(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	aA = Fn28022(m, o)
	a = m.M
	bK = 3
	if uint32(j) <= uint32(l+2) {
		ax = b
		ay = bK
		goto d
	}
	if uint32(j) <= uint32(af+12) {
		ax = b
		ay = bK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	aV = Fn27877(m, 9090212)
	a = m.M
	if aV == -1 {
		goto m
	}
	aW = Fn27877(m, p)
	a = m.M
	if aW == -1 {
		goto m
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[25]))))
	if uint32(dr) < 216 {
		goto ap
	}
m:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	K = -1
f:
	if K == -1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	aY = Fn27877(m, n)
	a = m.M
	if aY == -1 {
		goto n
	}
	aZ = Fn27877(m, p)
	a = m.M
	if aZ == -1 {
		goto n
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[25]))))
	if uint32(du) < 216 {
		goto ar
	}
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	ac = -1
g:
	if ac == -1 {
		goto as
	}
	dx = 25638312
	dy = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = b + 16
	bR = b + 16
	bS = b + 12
	if bS == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	d = ac
	f = af
	g = aA
	h = K
	i = dy
	a1 = 0
	goto x
ap:
	bL = 1
	aX = aV<<(uint(bL)%32) | aW<<16 | bL
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[25]))))
	bM = ds - 202
	if 8 < uint32(bM) {
		goto au
	}
	if int32(1)<<(uint(bM)%32)&263 == 0 {
		goto av
	}
	aB = Fn28044(m, 8)
	a = m.M
	if aB == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = aX
	K = aB
	goto f
au:
	K = aX
	goto f
av:
	K = aX
	goto f
aw:
	K = -1
	goto f
aq:
	dt = *(*int32)(unsafe.Add(a, _consts[2]))
	if dt == 28 {
		goto ax
	}
	bN = 1
ay:
	ax = b
	ay = bN
	goto d
ax:
	bN = 2
	goto ay
ar:
	bO = 1
	a0 = aY<<(uint(bO)%32) | aZ<<16 | bO
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[25]))))
	bP = dv - 202
	if 8 < uint32(bP) {
		goto az
	}
	if int32(1)<<(uint(bP)%32)&263 == 0 {
		goto aA
	}
	aC = Fn28044(m, 8)
	a = m.M
	if aC == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = a0
	ac = aC
	goto g
az:
	ac = a0
	goto g
aA:
	ac = a0
	goto g
aB:
	ac = -1
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = af
	dw = *(*int32)(unsafe.Add(a, _consts[2]))
	if K&1 == 0 {
		goto aC
	}
aD:
	if dw == 28 {
		goto aE
	}
	bQ = 1
aF:
	ax = b
	ay = bQ
	goto d
aC:
	Fn28045(m, K)
	a = m.M
	goto aD
aE:
	bQ = 2
	goto aF
at:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bT = 0
	P = c
	Q = q
	R = l
	S = r
	T = s
	U = j
	V = o
	W = t
	X = n
	Y = p
	e = b
	ao = bT
	L = J
	ad = bT
	N = aq
	Z = u
	goto c
z:
	al = J
	am = 0
	an = 8
	goto b
A:
	a4 = 2
	goto C
h:
	al = v
	am = H
	an = aT
	goto b
o:
	aT = 3
	goto h
aG:
	dj = 0
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD == dj {
		al = ak
		am = H
		an = dj
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(bD+fA)+16)) = uint8(dk)
	al = ak
	am = H
	an = dk
	goto b
E:
	if ag != 0 {
		goto aH
	}
	a7 = g
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dJ = Fn11745(m, c, a7, 0)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = b1
	a8 = a7
	b3 = dL
aJ:
	if g != 0 {
		goto aK
	}
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = a8
	ar = a8 + 1
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(dM) <= uint32(ar) {
		goto aM
	}
	b5 = b4
aN:
	dQ = 32
	*(*uint8)(unsafe.Add(a, uint32(b5+ar+15))) = uint8(dQ)
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = ar
	b7 = b6
	a9 = ar
	ba = j - 1
	goto G
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a6 = b0 + g
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(a6) < uint32(dI) {
		b2 = ag
		a8 = a6
		b3 = b0
		goto aJ
	}
	a7 = a6
	goto aI
aK:
	base.MemoryCopy(m, b2+b3+16, o, g)
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dN = Fn11745(m, c, ar, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = dP
	goto aN
F:
	bc = 2
	b8 = a5
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	dY = Fn11745(m, c, O, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cf = ce
	cg = d0
	goto K
L:
	base.MemoryCopy(m, cf+cg+16, n, f)
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	d2 = Fn11745(m, c, aE, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = d4
	goto O
e:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fy != 0 {
		goto aO
	}
aP:
	goto aG
U:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aM = e5
	goto i
p:
	al = v
	am = H
	an = 4
	goto b
P:
	aF = O + 2
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(d6) <= uint32(aF) {
		goto aQ
	}
	cj = bd
aR:
	ea = 66
	*(*uint8)(unsafe.Add(a, uint32(aF+cj+15))) = uint8(ea)
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ck)+12)) = aF
	aG = O + 3
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(eb) <= uint32(aG) {
		goto aS
	}
	cl = ck
aT:
	ef = 63
	*(*uint8)(unsafe.Add(a, uint32(aG+cl+15))) = uint8(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eg)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	cm = as - 7
	if uint32(cm) < 8 {
		P = c
		Q = q
		R = l
		S = r
		T = s
		U = j
		V = o
		W = t
		X = n
		Y = p
		e = b
		ao = 3
		L = v
		ad = H
		N = aq
		Z = u
		goto c
	}
	cn = as - 5
	be = int32(uint32(cm)>>2) * 3
	eh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	co = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aH = 4
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be - aH
	ei = Fn27878(m, d, b+196, b+192, b+188, b+184)
	a = m.M
	if ei == -1 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	ek = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ek + aH
	cq = 0
	el = Fn27878(m, d, cq, cq, b+188, b+184)
	a = m.M
	if el == -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	I = Fn7285(m, H, be-eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(cn) < uint32(at) {
		goto aY
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf != 0 {
		goto aZ
	}
	bh = at
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	er = Fn11745(m, c, bh, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	et = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aJ = bh
	cv = cu
	cw = et
a1:
	if at != 0 {
		goto a2
	}
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = aJ
	eu = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bi = aJ + 2
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ev) <= uint32(bi) {
		goto a4
	}
	cA = aJ
	cB = cy
a5:
	bj = cn - eu
	ez = 15679
	*(*uint16)(unsafe.Add(a, uint32(cA+cB)+16)) = uint16(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(eA)+12)) = bi
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if eB&64 != 0 {
		ak = I
		aS = bj
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = eC - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = cC
	if cC != 0 {
		ak = I
		aS = bj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	Fn9443(m, I)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	ak = I
	aS = bj
	goto e
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	d7 = Fn11745(m, c, aF, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = d9
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	ec = Fn11745(m, c, aG, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = ee
	goto aT
aV:
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	if cp != 1 {
		goto a6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if co == ej {
		goto o
	}
	goto aW
a6:
	switch cp - 25 {
	case 0:
		goto p
	default:
		aT = 6
		goto h
	case 3:
		P = c
		Q = q
		R = l
		S = r
		T = s
		U = j
		V = o
		W = t
		X = n
		Y = p
		e = b
		ao = 5
		L = v
		ad = H
		N = aq
		Z = u
		goto c
	}
aX:
	cr = 6
	em = *(*int32)(unsafe.Add(a, _consts[2]))
	if em != 1 {
		aT = cr
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	aI = 0
	en = Fn27878(m, d, aI, aI, aI, aI)
	a = m.M
	if en == -1 {
		aT = cr
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	cs = aH + 4
	if uint32(cs) < uint32(be) {
		aH = cs
		goto aU
	}
	goto o
aY:
	P = c
	Q = q
	R = l
	S = r
	T = s
	U = j
	V = o
	W = t
	X = n
	Y = p
	e = b
	ao = 6
	L = I
	ad = H
	N = I
	Z = u
	goto c
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = ct + at
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bg) < uint32(eq) {
		aJ = bg
		cv = bf
		cw = ct
		goto a1
	}
	bh = bg
	goto a0
a2:
	cx = 16
	base.MemoryCopy(m, cv+cw+cx, I+cx, at)
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	ew = Fn11745(m, c, bi, 0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	ey = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cA = ey
	cB = cz
	goto a5
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eF = Fn11745(m, c, aK, 0)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = eH
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	eK = Fn11745(m, c, aL, 0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = eM
	goto T
W:
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	if cH != 1 {
		goto a7
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cG == eR {
		goto j
	}
	goto X
a7:
	switch cH - 25 {
	case 0:
		goto p
	default:
		goto j
	case 3:
		P = c
		Q = q
		R = l
		S = r
		T = s
		U = j
		V = o
		W = t
		X = n
		Y = p
		e = b
		ao = 5
		L = v
		ad = H
		N = aq
		Z = u
		goto c
	}
Y:
	eT = *(*int32)(unsafe.Add(a, _consts[2]))
	if eT != 1 {
		goto j
	}
	goto Z
aa:
	ai = H
	cM = cL
	cN = cJ & -4
a8:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ai+3))))
	au = 2
	eV = *(*int32)(unsafe.Add(a, uint32(eU<<(uint(au)%32))+uint32(_consts[23])))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(ai+au))))
	eX = *(*int32)(unsafe.Add(a, uint32(eW<<(uint(au)%32))+uint32(_consts[23])))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ai+1))))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY<<(uint(au)%32))+uint32(_consts[23])))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<(uint(au)%32))+uint32(_consts[23])))
	bm = eV + (eX + (eZ + (e1 + cM)))
	cO = 4
	cP = ai + cO
	cQ = cN - cO
	if cQ != 0 {
		ai = cP
		cM = bm
		cN = cQ
		goto a8
	}
	if cK == 0 {
		bo = bm
		goto ad
	}
	cR = cP
	cS = bm
	goto ab
l:
	dc = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = dc + 2
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bB) < uint32(fr) {
		df = bz
		dg = bB
		dh = dc
		di = bA
		goto ag
	}
	bC = bB
	dd = bA
	goto af
ae:
	av = H
	cZ = bp
a9:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	e6 = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[23])))
	if e6 == 1 {
		goto ba
	}
	if aj == 0 {
		goto bb
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	br = e9 + 1
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(br) < uint32(fa) {
		c1 = aj
		aw = br
		goto bc
	}
	bs = br
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fb = Fn11745(m, c, bs, 0)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = fd
	aw = bs
bc:
	fe = 61
	*(*uint8)(unsafe.Add(a, uint32(c1+aw+15))) = uint8(fe)
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = aw
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ff)>>4))+uint32(_consts[26]))))
	aO = aw + 1
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(fh) <= uint32(aO) {
		goto be
	}
	c3 = c2
bf:
	c4 = 15
	*(*uint8)(unsafe.Add(a, uint32(c3+aO+c4))) = uint8(fg)
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = aO
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(fl&c4)+uint32(_consts[26]))))
	c7 = -3
	bt = aw + 2
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(bt) < uint32(fm) {
		bw = c5
		aQ = bt
		bx = c6
		by = c7
		goto q
	}
	aP = bt
	bu = c6
	bv = c7
r:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fn = Fn11745(m, c, aP, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = fp
	aQ = aP
	bx = bu
	by = bv
q:
	*(*uint8)(unsafe.Add(a, uint32(bw+aQ+15))) = uint8(bx)
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = aQ
	c9 = cZ + by
	da = av + 1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if uint32(da) < uint32(fq) {
		av = da
		cZ = c9
		goto a9
	}
	bz = c8
	bA = c9
	goto l
ba:
	if aj == 0 {
		goto bg
	}
	c0 = -1
	e7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bq = e7 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(e8) <= uint32(bq) {
		aP = bq
		bu = aN
		bv = c0
		goto r
	}
	bw = aj
	aQ = bq
	bx = aN
	by = c0
	goto q
bg:
	aP = 1
	bu = aN
	bv = -1
	goto r
bb:
	bs = 1
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fi = Fn11745(m, c, aO, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		w = c
		x = q
		y = l
		z = r
		A = s
		B = j
		C = o
		D = t
		E = n
		F = p
		k = b
		G = u
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = fk
	goto bf
aO:
	fz = *(*int32)(unsafe.Add(a, _consts[27]))
	if fz == 0 {
		v = ak
		bZ = aS
		goto D
	}
	goto aP
ah:
	Fn28045(m, d)
	a = m.M
	goto ai
aj:
	Fn28045(m, h)
	a = m.M
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+220)) = f
	Fn9443(m, ad)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		w = P
		x = Q
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		k = e
		G = Z
		goto a
	}
	goto am
an:
	dm = int32(fP)
	m.G0 = k
	dn = *(*int32)(unsafe.Add(a, uint32(dm+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = k + 12
	dp = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if dp == 0 {
		goto s
	}
	if do == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if fH == do {
		goto bh
	}
	bF = 0
bi:
	if bF != 0 {
		goto bj
	}
	Fn12165(m, bE, dn)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bF = dp
	goto bi
bj:
	fI = *(*int32)(unsafe.Add(a, uint32(k)+220))
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+216))
	fK = *(*int32)(unsafe.Add(a, uint32(k)+212))
	fL = *(*int32)(unsafe.Add(a, uint32(k)+208))
	fM = *(*int32)(unsafe.Add(a, uint32(k)+204))
	fN = *(*int32)(unsafe.Add(a, uint32(k)+200))
	c = w
	q = x
	l = y
	r = z
	s = A
	j = B
	o = C
	t = D
	n = E
	p = F
	b = k
	bI = bF
	J = fN
	ae = fL
	aU = fI
	az = fJ
	ap = fK
	ab = fM
	bJ = dn
	u = G
	goto v
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aY, fd, ay, b, R, w, E, c, az, aA, u, g, aB, cp, aC, al int32
	var fe, cq, ff, fg, fh, cr, aZ, cs, fi, a0, fj, a1, fk, fl, fm, ct int32
	var a2, fn, a3, cu, cv, a4, a5, S, a6, x, y, z, T, A, cw, aD int32
	var aE, aF, aG, cx, cy, cz, cA, cB, fo, cC, aH, a7, a8, cD, a9, ba int32
	var cE, cF, fp, bb, cG, cH, cI, aI, bc, bd, be, bf, fq, U, L, cJ int32
	var V, W, X, cK, cL, aJ, bg, cM, cN, bh, bi, cO, cP, fr, cQ, cR int32
	var am, h, d, D, F, G, N, e, t, s, i, O, cS, bj, fs, cT int32
	var cU, cV, bk, cW, ft, fu, cX, P, Y, fv, f, an, Q, cY, bl, fw int32
	var fx, cZ, fy, c0, bm, bn, c1, c2, c3, c4, c5, c6, bo, H, ao, c7 int32
	var c8, bp, bq, fz, fA, c9, da, br, fB, fC, db, ap, fD, fE, dc, dd int32
	var de, aq, df, bs, bt, fF, fG, dg, dh, bu, fH, fI, di, aK, bv, fJ int32
	var dj, dk, fK, fL, dl, dm, ar, dn, do, bw, bx, fM, fN, dp, dq, by int32
	var fO, fP, dr, aL, ds, fQ, dt, du, fR, fS, bz, bA, Z, fT, dv, dw int32
	var dx, bB, dy, aa, dz, dA, fU, bC, as, dB, dC, fV, fW, dD, bD, fX int32
	var fY, dE, bE, dF, aM, dG, dH, dI, dJ, dK, bF, dL, fZ, bG, bH, dM int32
	var f0, f1, bI, dN, dO, f2, dP, bJ, f3, aN, bK, dQ, dR, dS, dT, dU int32
	var f4, dV, f5, f6, f7, dW, dX, f8, f9, dY, ga, gb, aO, aP, dZ, d0 int32
	var d1, d2, bL, d3, d4, bM, bN, d5, d6, d7, bO, bP, gc, d8, d9, ea int32
	var gd, ge, gf, gg, gh, eb, gi, aQ, aR, aS, aT, aU, ec, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, ed, gj, j, k, l, n, o, p int32
	var q, r, ee, ef, eg, eh, ei, ej, ek, el, em, ab, ac, v, ad, B int32
	var ae, C, af, ag, at, en, gk, eo, gl, gm, gn, ep, b1, gp, b2, gq int32
	var b3, gr, gs, gt, eq, b4, gu, gv, b5, er, es, b6, I, ah, au, gw int32
	var et, gx, gy, gz, gA, b7, eu, ev, gB, ew, gC, ex, ey, gD, ez, gE int32
	var gF, gG, eA, gH, b8, eB, eC, b9, gI, eD, ca, ai, eE, cb, eF, gJ int32
	var eG, gK, gL, gM, eH, cc, aV, cd, ce, cf, eI, cg, gN, eJ, eK, ch int32
	var eL, gO, gP, eM, gQ, ci, eN, eO, eP, eQ, eR, gR, J, eS, eT, aj int32
	var av, gS, eU, gT, gU, gV, gW, eV, cj, eW, gX, gY, eX, eY, gZ, eZ int32
	var g0, g1, g2, e0, g3, e1, ck, e2, e3, g4, g5, g6, g7, e4, g8 int32
	var g9, ha, hb, hc, hd, he, hf, cl, K, e5, e6, e7, aW, e8, hg, hh int64
	var hi, hj, aX, cm, e9, hk, hl, hm, hn, aw, cn, fa, ho, hp, hq, hr int64
	var fb, co, fc int64
	var hs, ht, ax, hu, hv, ak float64
	_, _, _, _, _, _ = fk, fs, gr, gE, gO, g0
	aY = 0
	fd = m.G0
	ay = fd - 1120
	m.G0 = ay
	b = l0
	R = l1
	w = l2
	E = l3
	c = ay
	az = aY
	aA = aY
	u = l0 + 4
	g = aY
	aB = ay + 1109
	cp = ay + 32 | 1
h:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aC != 37 {
		goto F
	}
	a3 = 1
	cu = 0
	cv = 32
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if a4 < cu {
		goto r
	}
	if uint32((a4-97)&255) < 26 {
		goto r
	}
	a5 = 0
	S = w + 2
	a6 = a4
	x = a5
	y = a5
	z = a5
	T = a3
	A = cv
G:
	cw = a6 & 255
	switch cw - 32 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	case 11:
		goto J
	case 13:
		cx = 0
		cy = x
		cz = y
		cA = z
		cB = A
		goto s
	case 16:
		goto K
	}
	cC = (a6 - 48) & 255
	if uint32(cC) <= 9 {
		goto L
	}
	if cw != 42 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	cG = bb >> 31
	cH = 0
	if cH <= bb {
		goto N
	}
	cI = cH
O:
	aI = S
	bc = E + 4
	bd = bb ^ cG - cG
	be = cI
	bf = 1
t:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	U = aI
	L = bc
	cJ = fq
	V = bd
	W = be
	X = bf
P:
	if cJ&255 != 46 {
		goto Q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	cL = cK - 48
	if uint32(cL&255) <= 9 {
		goto R
	}
	cQ = 1
	if cK != 42 {
		goto S
	}
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	h = U + 2
	d = L + 4
	D = x
	F = y
	G = z
	N = W
	e = cR | cR>>31
	t = V
	s = cQ
	i = A
	O = X
e:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch cS - 76 {
	case 0:
		goto T
	default:
		f = h
		an = cS
		Q = cu
	case 28:
		goto U
	case 30:
		goto V
	case 32:
		goto W
	case 36:
		goto X
	case 40:
		goto Y
	case 46:
		goto Z
	}
aa:
	cY = an & 255
	switch cY {
	case 0:
		goto u
	default:
	case 37:
		goto ab
	case 69, 70, 101, 102:
		goto ac
	case 71, 72, 103, 107:
		goto ad
	case 83:
		d1 = f
		goto v
	case 88, 120:
		goto ae
	case 90:
		goto af
	case 99:
		goto ag
	case 100, 105:
		goto ah
	case 110:
		goto ai
	case 111:
		goto aj
	case 112:
		goto ak
	case 115:
		goto al
	case 117:
		goto am
	}
an:
	gg = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(gg)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(gh)
	j = f
	k = d
	l = 2
	n = c + 30
	o = 0
	p = e
	q = 32
	r = g
b:
	ee = j
	ef = k
	eg = l
	eh = n
	ei = o
	ej = 0
	ek = p
	el = q
	em = r
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = eg
	ab = ee
	ac = ef
	v = eh
	ad = ei
	B = ej
	ae = ek
	C = el
	af = em
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if O&base.B2i32(N == 1) == 0 {
		goto w
	}
	if uint32(t) <= uint32(ag) {
		goto w
	}
	if ad^1|base.B2i32(C != 48) == 0 {
		goto ap
	}
	es = ag
	b6 = v
	I = t
aq:
	ah = I - es
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 0 {
		goto ar
	}
	if au == 0 {
		goto as
	}
	ex = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ey = ex + ah
	gD = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ey) < uint32(gD) {
		b8 = ah
		eB = au
		eC = ex
		goto at
	}
	ez = ey
au:
	gE = Fn11745(m, b, ez, 0)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	eA = *(*int32)(unsafe.Add(a, uint32(b)))
	gH = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	b8 = I - gG
	eB = eA
	eC = gH
at:
	if b8 != 0 {
		goto av
	}
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	gI = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = gI + (I - eD)
	aV = eD
	cd = b6
	ce = b9
	cf = I
ax:
	eI = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cg = eI + aV
	gN = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(cg) < uint32(gN) {
		ci = aV
		eN = cd
		eO = ce
		eP = cg
		eQ = eI
		eR = cf
		goto ay
	}
	eJ = aV
	eK = cd
	ch = cg
	eL = cf
az:
	gO = Fn11745(m, b, ch, 0)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	gQ = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	ci = eJ
	eN = eK
	eO = eM
	eP = ch
	eQ = gQ
	eR = eL
ay:
	if ci != 0 {
		goto aA
	}
aB:
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gR)+12)) = eP
	J = eR
aC:
	eS = 0
	if O&base.B2i32(N == eS) == eS {
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if uint32(J) <= uint32(eT) {
		goto j
	}
	aj = J - eT
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 0 {
		goto aD
	}
	if av == 0 {
		goto aE
	}
	eX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	eY = eX + aj
	gZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(eY) < uint32(gZ) {
		e1 = av
		ck = aj
		e2 = eX
		goto aF
	}
	eZ = eY
aG:
	g0 = Fn11745(m, b, eZ, 0)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	g3 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	e1 = e0
	ck = J - g2
	e2 = g3
aF:
	if ck != 0 {
		goto aH
	}
aI:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)))
	g4 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = g4 + (J - g5)
j:
	if B == 0 {
		goto k
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if g6&64 != 0 {
		goto k
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(B)))
	e4 = g7 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = e4
	if e4 != 0 {
		goto k
	}
	Fn9443(m, B)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
k:
	w = ab + 1
	E = ac
	az = ae
	aA = J
	g = af
	goto h
l:
	b0 = 1
	ed = bX - b0
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(bW)
	gj = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = f
	k = bV
	l = gj + b0
	n = ed
	o = b0
	p = bY
	q = i
	r = bZ
	goto b
m:
	bV = bS
	bW = bQ
	bX = bR
	bY = bT
	bZ = bU
	goto l
n:
	if aQ != 0 {
		bQ = aQ
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		goto m
	}
	ec = 0
	ab = f
	ac = aS
	v = aR
	ad = ec
	B = ec
	ae = aT
	C = i
	af = aU
	goto f
x:
	ab = f
	ac = aq
	v = aK
	ad = bv
	B = 0
	ae = e
	C = i
	af = g
	goto f
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bM
	eb = 16
	Fn11874(m, eb, 9284169, c+eb)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = c + 1120
	return
F:
	if aC == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 0 {
		goto aK
	}
	if al == 0 {
		goto aL
	}
	fi = *(*int32)(unsafe.Add(a, uint32(al)+12))
	a0 = fi + 1
	fj = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a0) < uint32(fj) {
		ct = al
		a2 = a0
		goto aM
	}
	a1 = a0
aN:
	fk = Fn11745(m, b, a1, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = fm
	a2 = a1
aM:
	*(*uint8)(unsafe.Add(a, uint32(ct+a2+15))) = uint8(aC)
	fn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = a2
	w = w + 1
	goto h
aK:
	if al != 0 {
		goto aO
	}
aP:
	Fn11750(m, b, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = fg
	aZ = fh
aQ:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + cs
	*(*uint8)(unsafe.Add(a, uint32(cr+aZ))) = uint8(aC)
	w = w + cs
	goto h
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1 < uint32(fe-cq) {
		cr = al
		aZ = cq
		goto aQ
	}
	goto aP
a:
	return
aL:
	a1 = 1
	goto aN
r:
	am = 0
	h = w + a3
	d = E
	D = am
	F = am
	G = am
	N = a3
	e = az
	t = aA
	s = am
	i = cv
	O = am
	goto e
s:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	S = S + 1
	a6 = fo
	x = cy
	y = cz
	z = cA
	T = cx
	A = cB
	goto G
i:
	cx = T
	cy = aD
	cz = aE
	cA = aF
	cB = aG
	goto s
K:
	aD = x
	aE = y
	aF = z
	aG = 48
	goto i
H:
	aD = x
	aE = y
	aF = 1
	aG = A
	goto i
I:
	aD = 1
	aE = y
	aF = z
	aG = A
	goto i
J:
	aD = x
	aE = 1
	aF = z
	aG = A
	goto i
L:
	aH = S
	a7 = cC
aR:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if 9 < uint32((a8-48)&255) {
		goto aS
	}
	cD = aH + 1
	a9 = a7*10 + a8 - 48
	if a9 < 214748364 {
		aH = cD
		a7 = a9
		goto aR
	}
	ba = cD
aT:
	cE = 1
	cF = ba + cE
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32((fp-48)&255) < 10 {
		ba = cF
		goto aT
	}
	aI = cF
	bc = E
	bd = a9
	be = T
	bf = cE
	goto t
aS:
	U = aH
	L = E
	cJ = a8
	V = a7
	W = T
	X = 1
	goto P
M:
	aI = S - 1
	bc = E
	bd = aA
	be = T
	bf = 0
	goto t
N:
	cI = T
	goto O
Q:
	h = U
	d = L
	D = x
	F = y
	G = z
	N = W
	e = az
	t = V
	s = 0
	i = A
	O = X
	goto e
R:
	aJ = U + 2
	bg = cL
aU:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if 9 < uint32((cM-48)&255) {
		goto aV
	}
	cN = aJ + 1
	bh = bg*10 + cM - 48
	if bh < 214748364 {
		aJ = cN
		bg = bh
		goto aU
	}
	bi = cN
aW:
	cO = 1
	cP = bi + cO
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if uint32((fr-48)&255) < 10 {
		bi = cP
		goto aW
	}
	h = cP
	d = L
	D = x
	F = y
	G = z
	N = W
	e = bh
	t = V
	s = cO
	i = A
	O = X
	goto e
aV:
	h = aJ
	d = L
	D = x
	F = y
	G = z
	N = W
	e = bg
	t = V
	s = 1
	i = A
	O = X
	goto e
S:
	h = U + 1
	d = L
	D = x
	F = y
	G = z
	N = W
	e = 0
	t = V
	s = cQ
	i = A
	O = X
	goto e
aX:
	bQ = 43
	bR = ap
	bS = H
	bT = e
	bU = g
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	Fn11872(m, 1, 8712858, c)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto an
aY:
	if d0 != 112 {
		goto aZ
	}
	bN = dZ
a0:
	d5 = 4
	d6 = d + d5
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	co = fb
	d7 = 0
a1:
	bO = d7 - 1
	bP = bO + aB
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(co)&15)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(gc)
	fc = int64(uint64(co) >> (uint(base.I64_extend_i32_u(d5)) % 64))
	if fc != 0 {
		co = fc
		d7 = bO
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bO
	if fb == 0 {
		goto a2
	}
	d9 = 2
	ea = bP - d9
	gd = 30768
	*(*uint16)(unsafe.Add(a, uint32(ea))) = uint16(gd)
	ge = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = bN
	k = d6
	l = ge + d9
	n = ea
	o = 0
	p = e
	q = 32
	r = g
	goto b
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if uint32(e) < uint32(bL) {
		goto a3
	}
	d3 = bL
a4:
	if s != 0 {
		goto a5
	}
	d4 = bL
a6:
	j = d1
	k = d + 4
	l = d4
	n = d2 + 16
	o = 0
	p = e
	q = i
	r = g
	goto b
o:
	dZ = aO + 1
	d0 = aP & 255
	if d0 != 83 {
		goto aY
	}
	d1 = dZ
	goto v
d:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	f = P
	an = fv
	Q = Y
	goto aa
U:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fu == 104 {
		goto a7
	}
	cX = h + 1
a8:
	P = cX
	Y = 0
	goto d
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cW = bk - 100
	if 20 < uint32(cW) {
		aO = h
		aP = bk
		goto o
	}
	if int32(1)<<(uint(cW)%32)&1181697 == 0 {
		aO = h
		aP = bk
		goto o
	}
	Fn11874(m, 16, 9026594, 0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	P = h + 1
	Y = 2
	goto d
V:
	cV = 1
	P = h + cV
	Y = cV
	goto d
Z:
	P = h + 1
	Y = 4
	goto d
W:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	fs = base.B2i32(bj == 108)
	if bj == 108 {
		goto a9
	}
	cT = h + 1
ba:
	if bj == 108 {
		goto bb
	}
	cU = 5
bc:
	P = cT
	Y = cU
	goto d
T:
	P = h + 1
	Y = 6
	goto d
a9:
	cT = h + 2
	goto ba
bb:
	cU = 3
	goto bc
a7:
	cX = h + 2
	goto a8
ak:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aO = f
	aP = gb
	goto o
ai:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto bd
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)))
	dY = f9 + 12
be:
	ga = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga
	w = f + 1
	E = d + 4
	az = e
	aA = t
	goto h
y:
	j = f
	k = dW
	l = 1
	n = dX
	o = 0
	p = e
	q = 32
	r = g
	goto b
ab:
	f7 = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(f7)
	dW = d
	dX = c + 30
	goto y
ag:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(f6)
	dW = d + 4
	dX = c + 30
	goto y
ad:
	switch Q {
	case 0:
		goto bf
	default:
		goto c
	case 6:
		goto bg
	}
ac:
	switch Q {
	case 0:
		goto bh
	default:
		goto c
	case 6:
		goto bi
	}
al:
	bz = d + 4
	bA = 32
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z == 0 {
		goto bj
	}
	if s == 0 {
		goto bk
	}
	dv = 0
	dw = Fn28008(m, Z, dv, e)
	a = m.M
	if dw != 0 {
		goto bl
	}
	dx = e
bm:
	j = f
	k = bz
	l = dx
	n = Z
	o = dv
	p = e
	q = bA
	r = g
	goto b
ae:
	switch Q - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	default:
	case 5:
		goto c
	}
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	ar = d + 4
	aw = hk
p:
	if base.I32_extend8_s(an) == 88 {
		goto bq
	}
	dn = 23127216
br:
	cn = aw
	do = 0
bs:
	bw = do - 1
	bx = bw + aB
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(dn+base.I32_wrap_i64(cn)&15))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(fM)
	fa = int64(uint64(cn) >> (uint(base.I64_extend_i32_u(int32(4))) % 64))
	if fa != 0 {
		cn = fa
		do = bw
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bw
	fN = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(uint32(fN) < uint32(e))&s != 0 {
		goto bt
	}
	aL = bx
bu:
	ds = 0
	if (base.B2i32(aw == 0)|(D^-1))&1 != 0 {
		goto bv
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dt = 2
	du = aL - dt
	fR = 48
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(fR)
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(fQ)
	fS = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = f
	k = ar
	l = fS + dt
	n = du
	o = ds
	p = e
	q = i
	r = g
	goto b
aj:
	switch Q - 1 {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2:
		goto by
	default:
	case 5:
		goto c
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	aq = d + 4
	aX = hg
q:
	cm = aX
	df = 0
bz:
	bs = df - 1
	bt = bs + aB
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cm)&7)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(fF)
	e9 = int64(uint64(cm) >> (uint(base.I64_extend_i32_u(int32(3))) % 64))
	if e9 != 0 {
		cm = e9
		df = bs
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bs
	fG = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(uint32(fG) < uint32(e))&s != 0 {
		goto bA
	}
	aK = bt
bB:
	bv = 0
	if D&1 == bv {
		goto x
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if fJ == 48 {
		goto x
	}
	dj = 1
	dk = aK - dj
	fK = 48
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(fK)
	fL = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	j = f
	k = aq
	l = fL + dj
	n = dk
	o = bv
	p = e
	q = i
	r = g
	goto b
g:
	if ao != 0 {
		goto bC
	}
	e5 = 63
	e6 = K >> (uint(e5) % 64)
	e7 = K ^ e6 - e6
	c7 = base.I32_wrap_i64(int64(uint64(K) >> (uint(e5) % 64)))
bD:
	*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(c7)
	c8 = 0
	aW = e7
bE:
	bp = c8 - 1
	bq = bp + aB
	e8 = base.I64_div_u_s(aW, int64(10))
	fz = base.I32_wrap_i64(e8*246+aW) + 48
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(fz)
	if 9 < uint64(aW) {
		c8 = bp
		aW = e8
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c+1116))) = 0 - bp
	fA = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	if base.B2i32(uint32(fA) < uint32(e))&s != 0 {
		goto bF
	}
	ap = bq
bG:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fD == 117 {
		goto bH
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if fE != 0 {
		goto bI
	}
	if F&1 != 0 {
		goto aX
	}
	if G&1 != 0 {
		goto bJ
	}
	dc = 0
bK:
	aQ = dc
	aR = ap
	aS = H
	aT = e
	aU = g
	goto n
ah:
	switch Q - 1 {
	case 0:
		goto bL
	default:
	case 2:
		goto bM
	case 5:
		goto c
	}
	hf = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	bo = d + 4
	cl = hf
z:
	H = bo
	K = cl
	ao = 0
	goto g
am:
	switch Q - 1 {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
	case 5:
		goto c
	}
	g9 = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	H = d + 4
	K = g9
	ao = 1
	goto g
af:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if fw == 6 {
		goto bQ
	}
	cZ = Fn11655(m, bl)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c0 = cZ
	bm = cZ
bR:
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if uint32(e) < uint32(bn) {
		goto bS
	}
	c1 = bn
bT:
	if s != 0 {
		goto bU
	}
	c2 = bn
bV:
	ee = f
	ef = d + 4
	eg = c2
	eh = bm + 16
	ei = 0
	ej = c0
	ek = e
	el = i
	em = g
	goto ao
bQ:
	fx = *(*int32)(unsafe.Add(a, uint32(bl)))
	c0 = 0
	bm = fx
	goto bR
bS:
	c1 = e
	goto bT
bU:
	c2 = c1
	goto bV
bO:
	hc = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	H = d + 4
	K = hc
	ao = 1
	goto g
bN:
	c4 = (d + 7) & -8
	hb = *(*int64)(unsafe.Add(a, uint32(c4)))
	H = c4 + 8
	K = hb
	ao = 1
	goto g
bP:
	c3 = (d + 7) & -8
	ha = *(*int64)(unsafe.Add(a, uint32(c3)))
	H = c3 + 8
	K = ha
	ao = 1
	goto g
bL:
	c6 = (d + 7) & -8
	he = *(*int64)(unsafe.Add(a, uint32(c6)))
	bo = c6 + 8
	cl = he
	goto z
bM:
	c5 = (d + 7) & -8
	hd = *(*int64)(unsafe.Add(a, uint32(c5)))
	bo = c5 + 8
	cl = hd
	goto z
bC:
	e7 = K
	c7 = 0
	goto bD
bF:
	c9 = bq
bW:
	da = 1
	br = c9 - da
	fB = 48
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	db = fC + da
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = db
	if uint32(db) < uint32(e) {
		c9 = br
		goto bW
	}
	ap = br
	goto bG
bH:
	ab = f
	ac = H
	v = ap
	ad = 0
	B = 0
	ae = e
	C = i
	af = g
	goto f
bI:
	bQ = 45
	bR = ap
	bS = H
	bT = e
	bU = g
	goto m
bJ:
	dc = 32
	goto bK
bx:
	hj = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	aq = d + 4
	aX = hj
	goto q
bw:
	de = (d + 7) & -8
	hi = *(*int64)(unsafe.Add(a, uint32(de)))
	aq = de + 8
	aX = hi
	goto q
by:
	dd = (d + 7) & -8
	hh = *(*int64)(unsafe.Add(a, uint32(dd)))
	aq = dd + 8
	aX = hh
	goto q
bA:
	dg = bt
bX:
	dh = 1
	bu = dg - dh
	fH = 48
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	di = fI + dh
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = di
	if uint32(di) < uint32(e) {
		dg = bu
		goto bX
	}
	aK = bu
	goto bB
bo:
	hn = int64(*(*int32)(unsafe.Add(a, uint32(d))))
	ar = d + 4
	aw = hn
	goto p
bn:
	dm = (d + 7) & -8
	hm = *(*int64)(unsafe.Add(a, uint32(dm)))
	ar = dm + 8
	aw = hm
	goto p
bp:
	dl = (d + 7) & -8
	hl = *(*int64)(unsafe.Add(a, uint32(dl)))
	ar = dl + 8
	aw = hl
	goto p
bq:
	dn = 23127248
	goto br
bt:
	dp = bx
bY:
	dq = 1
	by = dp - dq
	fO = 48
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	dr = fP + dq
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = dr
	if uint32(dr) < uint32(e) {
		dp = by
		goto bY
	}
	aL = by
	goto bu
bv:
	ab = f
	ac = ar
	v = aL
	ad = ds
	B = 0
	ae = e
	C = i
	af = g
	goto f
bj:
	j = f
	k = bz
	l = 6
	n = 9237190
	o = 0
	p = e
	q = bA
	r = g
	goto b
bk:
	fT = Fn28022(m, Z)
	a = m.M
	j = f
	k = bz
	l = fT
	n = Z
	o = 0
	p = e
	q = bA
	r = g
	goto b
bl:
	dx = dw - Z
	goto bm
A:
	dz = 3
	if base.F64_ne(ax, ax) != 0 {
		goto bZ
	}
	if base.F64_eq(base.F64_abs(ax), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b0
	}
	if s != 0 {
		goto b1
	}
	dA = 6
b2:
	if g == 0 {
		goto b3
	}
	bC = an
	as = g
b4:
	dB = bC & 255
	if dB == 102 {
		goto b5
	}
	dC = bC
b6:
	if dB == 102 {
		goto b7
	}
	dD = 46
b8:
	bD = Fn9111(m, base.I32_extend8_s(dC), ax, D&1, dA, base.I32_extend8_s(dD), c+29, cp, c+1116)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if fY != 0 {
		goto b9
	}
	if F&1 == 0 {
		goto ca
	}
	bV = aa
	bW = 43
	bX = bD
	bY = e
	bZ = as
	goto l
bh:
	dy = (d + 7) & -8
	ht = *(*float64)(unsafe.Add(a, uint32(dy)))
	aa = dy + 8
	ax = ht
	goto A
bi:
	bB = (d + 15) & -16
	ho = *(*int64)(unsafe.Add(a, uint32(bB)))
	hp = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	hs = Fn28052(m, ho, hp)
	a = m.M
	aa = bB + 16
	ax = hs
	goto A
bZ:
	j = f
	k = aa
	l = dz
	n = 8688717
	o = 0
	p = e
	q = i
	r = g
	goto b
b0:
	j = f
	k = aa
	l = dz
	n = 8770025
	o = 0
	p = e
	q = i
	r = g
	goto b
b1:
	dA = e
	goto b2
b3:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bC = fU
	as = 24601556
	goto b4
b5:
	dC = 70
	goto b6
b7:
	fV = *(*int32)(unsafe.Add(a, uint32(as)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	dD = fW
	goto b8
b9:
	bV = aa
	bW = 45
	bX = bD
	bY = e
	bZ = as
	goto l
ca:
	if G&1 != 0 {
		goto cb
	}
	dE = 0
cc:
	aQ = dE
	aR = bD
	aS = aa
	aT = e
	aU = as
	goto n
cb:
	dE = 32
	goto cc
B:
	if base.F64_ne(ak, ak) != 0 {
		goto cd
	}
	if base.F64_eq(base.F64_abs(ak), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ce
	}
	dJ = 1
	if uint32(e) <= uint32(dJ) {
		goto cf
	}
	dK = e
cg:
	if s != 0 {
		goto ch
	}
	bF = 6
ci:
	dL = 46
	if g == 0 {
		goto cj
	}
	bG = an
	bH = g
ck:
	dM = bG & 255
	if dM == 72 {
		bI = dL
		goto C
	}
	if dM == 107 {
		bI = dL
		goto C
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	bI = f1
C:
	if uint32((bG-71)&255) < 2 {
		goto cl
	}
	dN = 101
cm:
	dO = Fn11802(m, ak, bF, base.I32_extend8_s(bI), dN, cp)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	bJ = 45
	f3 = base.B2i32(dP == bJ)
	aN = dO + f3
	bK = Fn28022(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = bK
	if G&1 != 0 {
		goto cn
	}
	dQ = 0
co:
	if F&1 != 0 {
		goto cp
	}
	dR = dQ
cq:
	if dP == bJ {
		goto cr
	}
	dS = dR
cs:
	if D&1 == 0 {
		goto D
	}
	dT = 46
	dU = Fn28014(m, aN, dT)
	a = m.M
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if f4 == dT {
		goto ct
	}
	dV = 0
cu:
	if dV != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = bK + 1
	f5 = 46
	*(*uint8)(unsafe.Add(a, uint32(aN+bK))) = uint8(f5)
D:
	aQ = dS
	aR = aN
	aS = aM
	aT = bF
	aU = bH
	goto n
bf:
	dF = (d + 7) & -8
	hv = *(*float64)(unsafe.Add(a, uint32(dF)))
	aM = dF + 8
	ak = hv
	goto B
bg:
	bE = (d + 15) & -16
	hq = *(*int64)(unsafe.Add(a, uint32(bE)))
	hr = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	hu = Fn28052(m, hq, hr)
	a = m.M
	aM = bE + 16
	ak = hu
	goto B
cd:
	j = f
	k = aM
	l = 3
	n = 9076268
	o = 0
	p = e
	q = i
	r = g
	goto b
ce:
	dG = base.F64_gt(ak, float64(0))
	if dG != 0 {
		goto cv
	}
	dH = 9100822
cw:
	if dG != 0 {
		goto cx
	}
	dI = 4
cy:
	j = f
	k = aM
	l = dI
	n = dH
	o = 0
	p = e
	q = i
	r = g
	goto b
cv:
	dH = 9100823
	goto cw
cx:
	dI = 3
	goto cy
cf:
	dK = dJ
	goto cg
ch:
	bF = dK
	goto ci
cj:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bG = fZ
	bH = 24601556
	goto ck
cl:
	dN = 69
	goto cm
cn:
	dQ = 32
	goto co
cp:
	dR = 43
	goto cq
cr:
	dS = bJ
	goto cs
ct:
	dV = dU
	goto cu
bd:
	dY = u
	goto be
a3:
	d3 = e
	goto a4
a5:
	d4 = d3
	goto a6
aZ:
	bM = base.I32_extend8_s(aP)
	if base.B2i32(uint32(bM-48) < 10)|base.B2i32(uint32(bM|32-97) < 26) != 0 {
		goto aJ
	}
	bN = aO
	goto a0
a2:
	d8 = 0
	ab = bN
	ac = d6
	v = bP
	ad = d8
	B = d8
	ae = e
	C = 32
	af = g
	goto f
cz:
	if ca == 0 {
		eJ = ag
		eK = v
		ch = ag
		eL = t
		goto az
	}
	aV = ag
	cd = v
	ce = ca
	cf = t
	goto ax
E:
	if cb != 0 {
		goto cA
	}
cB:
	Fn11750(m, b, ai)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eH = gL
	cc = gM
cC:
	if ai != 0 {
		goto cD
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + cc
	J = eF
	goto aC
w:
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if R == 0 {
		goto cz
	}
	ai = ag
	eE = v
	cb = ca
	eF = t
	goto E
ap:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if R != 0 {
		goto cF
	}
	if at == 0 {
		goto cG
	}
	gp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	b2 = gp + 1
	gq = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(b2) < uint32(gq) {
		eq = at
		b4 = b2
		goto cH
	}
	b3 = b2
cI:
	gr = Fn11745(m, b, b3, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)))
	eq = gt
	b4 = b3
cH:
	*(*uint8)(unsafe.Add(a, uint32(eq+b4+15))) = uint8(en)
	gu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(gu)+12)) = b4
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	b5 = 1
	er = gv - b5
	*(*int32)(unsafe.Add(a, uint32(c)+1116)) = er
	es = er
	b6 = v + b5
	I = t - b5
	goto aq
cF:
	if at != 0 {
		goto cK
	}
cL:
	Fn11750(m, b, 1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ep = gm
	b1 = gn
cM:
	*(*int32)(unsafe.Add(a, uint32(u))) = b1 + 1
	*(*uint8)(unsafe.Add(a, uint32(ep+b1))) = uint8(en)
	goto cJ
cK:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 1 < uint32(gk-eo) {
		ep = at
		b1 = eo
		goto cM
	}
	goto cL
cG:
	b3 = 1
	goto cI
ar:
	if au != 0 {
		goto cN
	}
cO:
	Fn11750(m, b, ah)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	gz = *(*int32)(unsafe.Add(a, uint32(b)))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = I - gy
	eu = gz
	ev = gA
cP:
	if b7 != 0 {
		goto cQ
	}
cR:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB + (I - ew)
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = ew
	eE = b6
	cb = gC
	eF = I
	goto E
cN:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ah) < uint32(gw-et) {
		b7 = ah
		eu = au
		ev = et
		goto cP
	}
	goto cO
cQ:
	base.MemoryFill(m, eu+ev, C, b7)
	goto cR
as:
	ez = ah
	goto au
av:
	base.MemoryFill(m, eB+eC+16, C, b8)
	goto aw
cA:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(ai) < uint32(gJ-eG) {
		eH = cb
		cc = eG
		goto cC
	}
	goto cB
cD:
	base.MemoryCopy(m, eH+cc, eE, ai)
	goto cE
aA:
	base.MemoryCopy(m, eO+eQ+16, eN, ci)
	goto aB
aD:
	if av != 0 {
		goto cS
	}
cT:
	Fn11750(m, b, aj)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eV = gV
	cj = J - gU
	eW = gW
cU:
	if cj != 0 {
		goto cV
	}
cW:
	gX = *(*int32)(unsafe.Add(a, uint32(u)))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+1116))
	*(*int32)(unsafe.Add(a, uint32(u))) = gX + (J - gY)
	goto j
cS:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aj) < uint32(gS-eU) {
		eV = av
		cj = aj
		eW = eU
		goto cU
	}
	goto cT
cV:
	base.MemoryFill(m, eV+eW, C, cj)
	goto cW
aE:
	eZ = aj
	goto aG
aH:
	base.MemoryFill(m, e1+e2+16, C, ck)
	goto aI
}
func Fn13503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bO = 9181232
	bP = 0
ao:
	cL = l4 + bP
	eo = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	ep = Fn15868(m, eo)
	a = m.M
	eq = int32(*(*int8)(unsafe.Add(a, uint32(bP)+uint32(_consts[29]))))
	er = Fn15868(m, eq)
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
	eu = Fn15868(m, et)
	a = m.M
	ev = int32(*(*int8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[30]))))
	ew = Fn15868(m, ev)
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
	ez = Fn15868(m, ey)
	a = m.M
	eA = int32(*(*int8)(unsafe.Add(a, uint32(bR)+uint32(_consts[31]))))
	eB = Fn15868(m, eA)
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
	eE = Fn15868(m, eD)
	a = m.M
	eF = int32(*(*int8)(unsafe.Add(a, uint32(bS)+uint32(_consts[32]))))
	eG = Fn15868(m, eF)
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
	Fn15026(m)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn15027(m, 8984303, 1209, 8442031)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ch = 0
	Fn15028(m, 20, 158, ch, ch)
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
	c = Fn15810(m, bV, 20, 8984303, 1427)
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
	fB = Fn13504(m, b+12, b+8)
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
	F = Fn15810(m, bV+78, 4, 8984303, 1538)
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
	dW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[33])))
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	dY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[35])))
	if dY&(c2^b4) != 0 {
		goto b9
	}
	dZ = dY
ca:
	if dZ != 0 {
		bs = aj
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 23315312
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
	fV = Fn15868(m, fU)
	a = m.M
	fW = int32(*(*int8)(unsafe.Add(a, uint32(b5)+uint32(_consts[37]))))
	fX = Fn15868(m, fW)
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
	f3 = Fn13505(m, cK, b+12, b+8, F, l5)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Fn15908(m, F, 8984303, 1564)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f3 == 0 {
		goto al
	}
cl:
	C = Fn16511(m)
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
	Fn15908(m, z, 8984303, 1576)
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
	bT = 9181262
	goto h
cp:
	A = 9171998
	goto d
aw:
	if bU == 65536 {
		goto cp
	}
	if bU == 131072 {
		A = 9181262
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
	Fn15908(m, z, 8984303, 1495)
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
	Fn15908(m, z, 8984303, 1540)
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
	Fn15908(m, F, 8984303, 1564)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto cl
al:
	Fn15908(m, z, 8984303, 1567)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto e
dl:
	Fn15908(m, F, 8984303, 1564)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto al
ci:
	fZ = Fn13505(m, 9081904, b+12, b+8, F, l5)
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
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 9069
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
	Fn15908(m, z, 8984303, 1623)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	bu = Fn16510(m, C)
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
	Fn16515(m, gB)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	bv = C
	goto c
s:
	Fn16515(m, C)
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
	gk = Fn16524(m, C, bt)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk != 0 {
		eg = x
		goto dB
	}
	Fn15908(m, z, 8984303, 1597)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto s
dx:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+52)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg<<3)+uint32(_consts[38])))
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
	Fn15908(m, z, 8984303, 1614)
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
	gr = Fn16524(m, C, gq)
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
	Fn16515(m, gv)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bu
	el = 9071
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
	Fn16531(m, gz)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	em = 1
	goto dv
}
func Fn14024(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, aS, cm, cn, co, aT, cp, cq, aU, cr, cs, ct, aV, cu, cv, cw int32
	var aW, cx, cy, s, aX, cz, R, cA, ag, cB, aY, aZ, cC, a0, a1, cD int32
	var a2, cE, a3, y, cF, a4, cG, cH, cI, e, cJ, cK, a5, cL, ah, ai int32
	var cM, cN, cO, E, a6, a7, cP, cQ, a8, aj, cR, S, cS, cT, a9, ba int32
	var cU, bb, cV, cW, cX, cY, ak, cZ, bc, F, G, al, T, c0, c1, c2 int32
	var H, k, c3, c4, c5, bd, am, an, c6, c7, ao, c8, ap, c9, be, da int32
	var db, aq, bf, dc, dd, bg, ar, de, bh, bi, df, bj, as, bk, dg, dh int32
	var di, bl, bm, bn, bo, dj, dk, dl, dm, dn, f, bp, bq, do, at, I int32
	var au, U, dp, dq, dr, c, t, ds, h, dt, du, br, bs, av, bt, dv int32
	var bu, J, aw, V, dw, dx, dy, K, ax, ay, az, bv, bw, bx, aA, by int32
	var aB, bz, bA, dz, bB, W, L, dA, bC, z, dB, bD, dC, dD, b, dE int32
	var dF, dG, bE, aC, dH, dI, dJ, dK, dL, dM, bF, bG, dN, bH, dO, dP int32
	var dQ, dR, dS, dT, dU, N, A, dV, i, O, dW, dX, dY, bI, dZ, aD int32
	var X, d0, d1, d2, n, u, d3, aE, P, v, Y, Z, d4, aF, d5, bJ int32
	var bK, bL, bM, d6, Q, bN, d7, bO, d8, d9, aa, ea, eb, bP, ec, bQ int32
	var bR, ed, ee, ef, eg, eh, ei, ej, aG, ek, el, em, en, eo, bS, w int32
	var ep, eq, er, es, et, eu, ev, B, bT, ew, ex, ey, ez, eA, bU, eB int32
	var eC, eD, eE, bV, eF, aH, eG, eH, eI, aI, aJ, aK, bW, bX, bY, aL int32
	var bZ, aM, eJ, eK, b0, eL, eM, eN, b1, eO, g, eP, eQ, b2, eR, eS int32
	var eT, eU, eV, l, eW, d, aN, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, b3, b4, b5, ab, e8, e9, fa, fb, fc, fd, b6, b7, fe, ff int32
	var fg, b8, fh, fi, fj, j, fk, fl, b9, fm, fn, fo, aO, fp, ac, fq int32
	var x, fr, ca, o, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, ad, aP, cb, cc, aQ, fJ, fK, cd, fL, fM, fN int32
	var ce, fO, fP, fQ, cf, fR, fS, fT, p, ae, cg, ch, fU, q, fV, af int32
	var fW, fX, fY, fZ, f0, aR, f1, C int32
	var ci, cj, ck, f2, f3, f4, cl, f5, f6, f7, r, f8, f9, ga, gb, gc int64
	var gd, ge int64
	D = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = Fn14023(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		C = D
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2096))
	if co == -1 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+372))
	if aT == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(aS)+376))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, cp, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aU == 0 {
		goto K
	}
	if 0 <= aU {
		goto j
	}
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3406, 8478711)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aW = 0
	Fn13998(m, l0, 80, 305, aW, aW)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	return 0
e:
	return C
a:
	return 0
j:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	if cy == 0 {
		q = l0
		goto r
	}
	s = 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if aX == 0 {
		p = s
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	if cz == 0 {
		p = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(aX)+672))
	if R == 0 {
		p = s
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	if cA != 0 {
		p = s
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+1988))
	if ag == 0 {
		p = s
		goto c
	}
	if ag == 0 {
		goto L
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	aY = cB
M:
	if aY < 2 {
		p = s
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	if aZ == 0 {
		goto N
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cC
O:
	if a0 <= 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	if a1 == 0 {
		goto s
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cD&254 == 2 {
		p = s
		goto c
	}
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+672))
	y = Fn15906(m, 32, 8974754, 31)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if y == 0 {
		e = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cE
	if a3 == 0 {
		goto u
	}
	a4 = Fn15919(m, a3, 8974754, 39)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = a4
	if a4 != 0 {
		goto u
	}
	Fn15908(m, y, 8974754, 41)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = 0
t:
	if e == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1988))
	ai = 0
	if ah == ai {
		E = ai
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cM <= 1 {
		E = ai
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+4)))
	E = cO
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+112))
	*(*int32)(unsafe.Add(a, uint32(R)+112)) = a6 + 1
	if 0 < a6 {
		goto Q
	}
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+112))
	*(*int32)(unsafe.Add(a, uint32(E)+112)) = a7 + 1
	if 0 < a7 {
		goto S
	}
T:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+292))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cQ
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if a8 == 0 {
		goto U
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(a8)+696))
	f4 = base.I64_div_u_s(f3, int64(1000000000))
	cl = f4
V:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cl * 1000
	aj = 0
	cR = m.G0
	S = cR - 16
	m.G0 = S
	if l0 == aj {
		f = aj
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS != 0 {
		f = aj
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+2592))
	if cT == 0 {
		goto W
	}
X:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2588))
	f = dn
f:
	m.G0 = S + 16
	bp = 0
	if f == bp {
		aQ = 1
		goto w
	}
	bq = 1
	if f == 0 {
		goto Y
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	at = do
Z:
	if 0 < at {
		goto aa
	}
	cc = bq
ab:
	aQ = cc
w:
	if aQ < 0 {
		goto ac
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+2580))
	ce = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, e, f, fM)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if 0 < ce {
		goto ad
	}
	Fn15026(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6941, 8493735)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cf = 0
	Fn13998(m, l0, 40, 234, cf, cf)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
x:
	Fn14720(m, e)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = 71
	ae = l0
	cg = D
	ch = 0
ae:
	if ch != 0 {
		q = ae
		goto r
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1952)))
	if fU&1 != 0 {
		C = cg
		goto e
	}
	q = ae
r:
	fV = *(*int32)(unsafe.Add(a, uint32(q)+2284))
	if fV == 0 {
		goto af
	}
	af = 1
	fW = *(*int32)(unsafe.Add(a, uint32(q)+2400))
	if fW != af {
		C = af
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(q)+2424))
	if fX == 1 {
		C = af
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(q)+2436))
	if fY == 1 {
		C = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+2428)) = 1
	Fn15026(m)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3427, 8478711)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	aR = 0
	Fn13998(m, q, 121, 424, aR, aR)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	C = aR
	goto e
K:
	Fn15026(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15027(m, 8976964, 3401, 8478711)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aV = 0
	Fn13998(m, l0, 113, 328, aV, aV)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	return 0
c:
	ae = l0
	cg = D
	ch = p
	goto ae
L:
	aY = -1
	goto M
N:
	a0 = -1
	goto O
ad:
	Fn14720(m, e)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	p = ce
	goto c
u:
	ci = Fn16118(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cj = ci + 300000000000
	if uint64(cj) < uint64(ci) {
		goto ag
	}
	ck = cj
ah:
	f2 = base.I64_div_u_s(ck, int64(1000000))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = f2
	e = y
	goto t
ag:
	ck = -1
	goto ah
P:
	Fn15026(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6904, 8493735)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a5 = 0
	Fn13998(m, l0, 80, 524338, a5, a5)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto x
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	goto T
U:
	cl = 0
	goto V
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+2100))
	if a9 != 0 {
		goto ai
	}
aj:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if ak == 0 {
		goto y
	}
	if ak == 0 {
		goto ak
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	bc = cZ
al:
	if bc <= 0 {
		goto y
	}
	F = D
	G = D
am:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	T = 0
	if al == T {
		H = T
		goto k
	}
	if G < 0 {
		H = T
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c0 <= G {
		H = T
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+G<<2)))
	H = c2
k:
	if H == 0 {
		as = F
		goto z
	}
	k = Fn16179(m, H)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if k == 0 {
		as = F
		goto z
	}
	if k == 0 {
		goto an
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c5 = Fn16528(m, c4)
	a = m.M
	bd = c5
ao:
	if 0 < bd {
		goto ap
	}
	ar = F
aq:
	Fn16175(m, k)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bh = G + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	if bi == 0 {
		goto ar
	}
	df = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = df
as:
	if bh < bj {
		F = ar
		G = bh
		goto am
	}
	as = ar
z:
	bk = 0
	Fn16175(m, bk)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if 0 <= as {
		goto A
	}
	f = bk
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = a9
	ba = 0
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2104)))
	bb = Fn14717(m, ba, S+12, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn13602(m, l0+2588, bb, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn14722(m, bb)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cW < 0 {
		f = ba
		goto f
	}
	goto aj
A:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+672))
	if bm == 0 {
		goto B
	}
	bn = 0
	bo = Fn16915(m, bm, 951, bn)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn13602(m, l0+2588, bo, 2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn14722(m, bo)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dk < 0 {
		f = bn
		goto f
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+2592)) = 1
	goto X
y:
	Fn16175(m, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto A
ak:
	bc = -1
	goto al
C:
	Fn16175(m, k)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f = 0
	goto f
an:
	bd = -1
	goto ao
ap:
	am = 0
	an = F
at:
	if k == 0 {
		goto au
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c7 = Fn16529(m, c6, am)
	a = m.M
	ao = c7
av:
	if ao != 0 {
		goto aw
	}
	aq = an
ax:
	bf = am + 1
	if k == 0 {
		goto ay
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dd = Fn16528(m, dc)
	a = m.M
	bg = dd
az:
	if bf < bg {
		am = bf
		an = aq
		goto at
	}
	ar = aq
	goto aq
au:
	ao = 0
	goto av
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ap = Fn16756(m, c8, 954, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if ap == 0 {
		goto C
	}
	be = Fn13602(m, l0+2588, ap, 3)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn14722(m, ap)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if be < 0 {
		goto C
	}
	aq = an + be
	goto ax
ay:
	bg = -1
	goto az
ar:
	bj = -1
	goto as
aA:
	aQ = -1
	goto w
Y:
	at = -1
	goto Z
aa:
	I = bp
	au = bq
aB:
	U = 0
	if f == U {
		c = U
		goto l
	}
	if I < 0 {
		c = U
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if dp <= I {
		c = U
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+I<<2)))
	c = dr
l:
	if c != 0 {
		goto aC
	}
	aP = au
aD:
	cb = I + 1
	if at != cb {
		I = cb
		au = aP
		goto aB
	}
	cc = aP
	goto ab
aC:
	t = 0
	ds = m.G0
	h = ds - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if dt != 0 {
		goto aE
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = 0
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bt == bs {
		goto aF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = dv
aG:
	if bu <= 0 {
		W = bs
		goto D
	}
	J = t
aH:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	V = 0
	if aw == V {
		K = V
		goto m
	}
	if J < 0 {
		K = V
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dw <= J {
		K = V
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+J<<2)))
	K = dy
m:
	ax = 0
	if br == ax {
		aB = ax
		goto E
	}
	ay = K + 12
	az = du
	bv = br
aI:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bw == bx {
		goto aJ
	}
	aB = bw - bx
E:
	if aB == 0 {
		goto aK
	}
	bz = J + 1
	bA = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bA == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dz
aM:
	if bz < bB {
		J = bz
		goto aH
	}
	W = 0
D:
	if W == 0 {
		goto aN
	}
	L = -1
	dA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	z = Fn15906(m, 56, 8974820, 25)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if z != 0 {
		goto aO
	}
aP:
	b = 0
F:
	if b == 0 {
		o = L
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)+44))
	dF = Fn17071(m, h+8, dE)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF != 1 {
		o = L
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = Fn17073(m, bE)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if aC != 0 {
		goto aQ
	}
	bG = 0
aR:
	if bG != 1 {
		o = L
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dN == 1 {
		goto aS
	}
aT:
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f5
	N = 0
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	dV = m.G0
	i = dV - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	O = Fn16913(m, A, 952, -1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if 0 <= O {
		goto aU
	}
	if O != -1 {
		aD = t
		goto G
	}
	bI = Fn17094(m, A, i+12)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bI < 0 {
		aG = N
		goto n
	}
	aD = bI
G:
	X = Fn16913(m, A, 951, -1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if 0 <= X {
		goto aV
	}
aW:
	if X == -1 {
		goto aX
	}
	n = X
aY:
	if n < 0 {
		goto aZ
	}
	u = Fn17096(m, A)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	aE = 0
	P = u + 56
	if P == aE {
		aa = aE
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(P)))
	Y = 0
	if v == Y {
		Q = Y
		goto p
	}
	if n < 0 {
		Q = Y
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z <= n {
		Q = Y
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aF = d4 + n<<2
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if Z-1 != n {
		goto a0
	}
	bL = Z
	bM = n
a1:
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = base.B2i32(d6 != 0) | base.B2i32(bL < 3)
	Q = d5
p:
	if Q == 0 {
		aa = aE
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if bN == 0 {
		goto a2
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = d7
a3:
	if bO == 0 {
		goto a4
	}
a5:
	aa = Q
H:
	if aa != 0 {
		goto a6
	}
a7:
	Fn17047(m, aa)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn17047(m, 0)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = 1
	bP = Fn14188(m, u, i+8, 23567464)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if bP <= 0 {
		aG = u
		goto n
	}
	bQ = bP
	bR = u
a8:
	Fn17095(m, bR)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15908(m, ee, 8974820, 197)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15908(m, eh, 8974820, 201)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ej
	bS = 1
a9:
	m.G0 = i + 16
	if bS != 1 {
		goto ba
	}
	w = 0
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ep + 1 {
	case 0:
		B = w
		goto g
	case 1:
		goto bb
	default:
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = base.B2i32(ev != 0)
g:
	bT = B
bc:
	if bT == 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)))
	if ew == 0 {
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch ex + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto bd
	}
be:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC != 0 {
		goto bf
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH == eG {
		goto bg
	}
bh:
	Fn15026(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn15027(m, 8974074, 110, 8404778)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b0 = 0
	Fn15028(m, 50, 114, b0, b0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	x = 0
h:
	fr = base.B2i32(x == 1)
	if x == 1 {
		goto bi
	}
	ca = 3
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ca
	o = fr
d:
	fs = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn17069(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn17069(m, fu)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if b != 0 {
		goto bk
	}
bl:
	ad = o
I:
	m.G0 = h + 16
	if ad < 0 {
		goto aA
	}
	aP = ad & au
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 5
	ad = t
	goto I
aF:
	bu = -1
	goto aG
aK:
	W = K
	goto D
aJ:
	aA = 1
	by = bv - aA
	if by != 0 {
		ay = ay + aA
		az = az + aA
		bv = by
		goto aI
	}
	aB = ax
	goto E
aL:
	bB = -1
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	ad = t
	goto I
aO:
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = dA
	if bC == 0 {
		b = z
		goto F
	}
	bD = Fn15919(m, bC, 8974820, 32)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = bD
	if bD != 0 {
		b = z
		goto F
	}
	Fn15908(m, z, 8974820, 34)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aP
aQ:
	dI = Fn14726(m, b, bE, b+4, b+8)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto bm
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15665(m, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	bF = 1
bn:
	bG = bF
	goto aR
bm:
	Fn15665(m, aC)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bF = 0
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 4
	o = 0
	goto d
aS:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bH == 0 {
		goto bo
	}
	dO = Fn16901(m, bH)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = Fn17071(m, h+12, dO)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 1 {
		o = L
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dT = Fn14726(m, b, dS, b+12, b+16)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 1 {
		o = L
		goto d
	}
	goto aT
n:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn15908(m, ek, 8974820, 207)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn15908(m, em, 8974820, 208)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn17095(m, aG)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bS = 0
	goto a9
o:
	aG = 0
	goto n
aU:
	dX = Fn16913(m, A, 952, O)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX < 0 {
		aD = t
		goto G
	}
	goto o
aV:
	d1 = Fn16913(m, A, 951, X)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if 0 <= d1&O {
		goto o
	}
	goto aW
aX:
	n = O
	goto aY
aZ:
	bQ = 0
	bR = N
	goto a8
a0:
	bJ = (Z + (n ^ -1)) << 2
	if bJ != 0 {
		goto bp
	}
bq:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	bL = bK
	bM = bK - 1
	goto a1
bp:
	base.MemoryCopy(m, aF, aF+4, bJ)
	goto bq
a2:
	bO = -1
	goto a3
a4:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn16515(m, d8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = 1
	goto a7
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 4
	o = N
	goto d
i:
	Fn15026(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn15027(m, 8974074, 102, 8404778)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bU = 0
	Fn15028(m, 50, 106, bU, bU)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	x = 0
	goto h
bb:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eq == 0 {
		B = w
		goto g
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if er != 4 {
		B = w
		goto g
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if es&253 != 1 {
		B = w
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if et == 0 {
		B = w
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bT = base.B2i32(eu != 0)
	goto bc
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ey != 0 {
		goto be
	}
	goto i
bf:
	Fn15026(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn15027(m, 8974074, 106, 8404778)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bV = 0
	Fn15028(m, 50, 115, bV, bV)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	x = 0
	goto h
br:
	f6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if uint64(f7) < uint64(f6) {
		goto bs
	}
	g = Fn15082(m)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if g == 0 {
		goto bt
	}
	b2 = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	eU = Fn15545(m, g, b2, 9173235, eR, eS, eT, b2)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		ac = w
		goto q
	}
	l = 0
	eW = m.G0
	d = eW - 16
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch aN + 1 {
	case 0:
		j = l
		goto b
	default:
	case 2:
		goto bu
	}
bv:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(eZ)
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aN)
	e0 = int32(uint32(aN) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(e0)
	f8 = int64(uint64(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(f8)
	f9 = int64(uint64(r) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(f9)
	ga = int64(uint64(r) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ga)
	gb = int64(uint64(r) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(gb)
	gc = int64(uint64(r) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gc)
	gd = int64(uint64(r) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(gd)
	ge = int64(uint64(r) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ge)
	e1 = Fn15090(m, g, d+4, 12)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 0 {
		j = l
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e3 == 0 {
		goto bw
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e6 = Fn15090(m, g, e4, e5)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		j = l
		goto b
	}
	b3 = 32
	b4 = 28
bx:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+b)))
	if b5 == 0 {
		j = l
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+b3)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(ab)
	e8 = int32(uint32(ab) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(e8)
	e9 = int32(uint32(ab) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(e9)
	fa = Fn15090(m, g, d+4, 3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		j = l
		goto b
	}
	fc = Fn15090(m, g, b5, ab)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		j = l
		goto b
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	b7 = 8
	fe = b6<<(uint(b7)%32) | int32(uint32(b6)>>(uint(b7)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(fe)
	ff = Fn15090(m, g, d+4, 2)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		j = l
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if b8 != 0 {
		goto by
	}
bz:
	j = 1
b:
	m.G0 = d + 16
	if j == 0 {
		ac = w
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b9 = Fn15551(m, g, fk, fl)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if b9 != 0 {
		ac = b9
		goto q
	}
	Fn15026(m)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	Fn15027(m, 8974074, 133, 8404778)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aO = 0
	Fn15028(m, 50, 107, aO, aO)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	ac = aO
q:
	Fn15083(m, g)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	x = ac
	goto h
bg:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = 0
	if aH == aI {
		aM = aI
		goto J
	}
	aJ = eH
	aK = eI
	bW = aH
bA:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bX == bY {
		goto bB
	}
	aM = bX - bY
J:
	if aM == 0 {
		goto br
	}
	goto bh
bB:
	aL = 1
	bZ = bW - aL
	if bZ != 0 {
		aJ = aJ + aL
		aK = aK + aL
		bW = bZ
		goto bA
	}
	aM = aI
	goto J
bs:
	Fn15026(m)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn15027(m, 8974074, 114, 8404778)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	b1 = 0
	Fn15028(m, 50, 116, b1, b1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	x = 0
	goto h
bt:
	Fn15083(m, g)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	x = 0
	goto h
bu:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eX == 0 {
		j = l
		goto b
	}
	goto bv
bw:
	b3 = 24
	b4 = 20
	goto bx
by:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fi = Fn15090(m, g, fh, b8)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		j = l
		goto b
	}
	goto bz
bi:
	ca = 2
	goto bj
bk:
	fw = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15665(m, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, fy, 8974820, 47)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, fA, 8974820, 48)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15908(m, fC, 8974820, 49)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15908(m, fE, 8974820, 50)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn15908(m, fG, 8974820, 51)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn15908(m, b, 8974820, 52)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bl
ac:
	Fn15026(m)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6933, 8493735)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cd = 0
	Fn13998(m, l0, 40, 208, cd, cd)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto x
af:
	return 1
}
func Fn14343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20440(m *base.Module, l0 int32, l1 int32) int32 {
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
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[39]))))
	if f9 != P {
		goto at
	}
au:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ay)+uint32(_consts[40]))))
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[41])))
	az = gb
	bl = e
	c0 = cZ + 1
av:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if c1 != 0 {
		goto aw
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+uint32(_consts[42]))))
	c5 = 0
	c6 = ge
ax:
	if c5 != c6&255 {
		goto s
	}
ay:
	c7 = b + cZ
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(d+c7))))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+uint32(_consts[43]))))
	if gg&6 != 0 {
		goto s
	}
	if uint32(ax) <= 1 {
		goto az
	}
	Fn20465(m, l0, 0)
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
	ic = Fn20464(m, l0, bX, ib-bY)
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
	bZ = Fn20440(m, l0, en)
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
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[44]))))
	if hk == 0 {
		o = C
		z = ea
		goto u
	}
	ag = C + 1
aK:
	bV = ag + d
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[44]))))
	if hl == 0 {
		o = ag
		z = eb
		goto u
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bV+1))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+uint32(_consts[44]))))
	if hm == 0 {
		goto aL
	}
	ed = ag + 3
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bV+2))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[44]))))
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
	Fn20457(m, l0, y&255, base.I64_extend_i32_u(o+(b^-1)), d+d9)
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
	d0 = 8780740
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
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[43]))))
	if hg&6 != 0 {
		q = b
		goto g
	}
	Fn20465(m, l0, 1)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	c = d7
	goto a
an:
	dS = 8800673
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
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[43]))))
	if hc&6 != 0 {
		q = b
		goto g
	}
	Fn20465(m, l0, 2)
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
	Fn20457(m, l0, (aI+3)&255, base.I64_extend_i32_u(ad-dR), dR+d)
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
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[43]))))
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
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[43]))))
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
	bC = bB + 23764176
	bD = 8770027
K:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bE = gO
	bF = bD
L:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[42]))))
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
	Fn20457(m, l0, 5, 5, 9159980)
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
	aD = 8393385
	dv = 6
a7:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dw == 0 {
		goto a8
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[42]))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[42]))))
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
	gA = 23770832
	gB = m.G0
	H = gB - 32
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(H))) = aQ
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if bn == 0 {
		goto bc
	}
	gC = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	Fn20465(m, l0, 0)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto b
	}
	c = cY
	goto a
ao:
	cR = 8710982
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
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[43]))))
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
	al = Fn20440(m, l0, ak)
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
	Fn20463(m, l0, 12, eC, 0)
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
	f1 = Fn20464(m, l0, aS, f0-cf)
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
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[47]))))
	if fM != 0 {
		goto bA
	}
	a3 = W
bB:
	a4 = Fn20440(m, l0, a3)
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
	B = Fn20440(m, l0, at)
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
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[47]))))
	if fR != 0 {
		goto bE
	}
	bg = B
bF:
	cP = Fn20440(m, l0, bg)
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
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[43]))))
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
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[43]))))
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
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[43]))))
	if fA&8 == 0 {
		goto n
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(E+4))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[43]))))
	if fC&8 == 0 {
		goto n
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(E+5))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[43]))))
	if fE&8 == 0 {
		goto n
	}
	cC = 8
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(E+6))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[43]))))
	if fG&cC != 0 {
		cr = cC
		U = ap + U
		goto bQ
	}
n:
	Fn20457(m, l0, cr&255, base.I64_extend_i32_u(aW+U), aV)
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
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[43]))))
	if fc&8 == 0 {
		D = S
		goto o
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[43]))))
	if fe&8 == 0 {
		D = S
		goto o
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[43]))))
	if fg&8 == 0 {
		D = S
		goto o
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+uint32(_consts[43]))))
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
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[47]))))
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
	fS = 23770832
	fT = m.G0
	F = fT - 32
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = aP
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(F))) = aP
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if a7 == 0 {
		goto cp
	}
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	a8 = 23770833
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
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[48]))))
	if P != ga {
		goto s
	}
	goto au
aw:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[42]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[42]))))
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
	Fn20457(m, l0, 5, 5, 9159980)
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
	bo = 23770833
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
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+uint32(_consts[43]))))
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
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[43]))))
	if gM&8 != 0 {
		by = dr
		goto cK
	}
	ad = dr
	aI = dp
	goto q
aZ:
	bC = u + 23764176
	bD = 8770025
	goto K
a0:
	bE = bz
	bF = 8770026
	goto L
a1:
	bC = bA + 23764176
	bD = 8770026
	goto K
a2:
	bE = bz
	bF = 8770027
	goto L
a4:
	Fn20457(m, l0, 5, 6, 9159979)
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
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[42]))))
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
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx)+uint32(_consts[43]))))
	if hy&8 == 0 {
		goto h
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz)+uint32(_consts[43]))))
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
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+uint32(_consts[43]))))
	if hp&8 == 0 {
		goto h
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+uint32(_consts[43]))))
	if hr&8 == 0 {
		goto h
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[43]))))
	if ht&8 == 0 {
		goto h
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu)+uint32(_consts[43]))))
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
	Fn20463(m, l0, 11, eD, 0)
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
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[47]))))
	if hY != 0 {
		goto c8
	}
	ca = L
c9:
	ew = Fn20440(m, l0, ca)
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
	cc = Fn20440(m, l0, ex)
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
	hZ = 23770832
	h0 = m.G0
	N = h0 - 32
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(N))) = aR
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if b1 == 0 {
		goto db
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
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
	b2 = 23770833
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
func Fn20609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	c5 = Fn20791(m, l0, bI, c3, l6, c4, c)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn20623(m, l0, bI, c5, c7)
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
	cK = Fn20127(m, b, 61, ao, l6, 1)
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
	cT = Fn20127(m, b, 96, l2, D, bg)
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
	Fn20616(m, l0, t, c, 0, k)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	l = s
	d = o
	goto g
Q:
	da = Fn20127(m, b, 61, aC, l6, 1)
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
	ef = Fn20421(m, b, 82, c, f, d-1)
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
	d0 = Fn20544(m, b, 99, c, d, y, dZ, d)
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
	dU = Fn20128(m, b, 140, f, L, c, aL)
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
	dg = Fn20127(m, b, 99, c, d, aE)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto a1
a2:
	dk = Fn20116(m, b, 29, ag, bQ, i, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto a3
a4:
	do = Fn20116(m, b, 140, ag, i, c, d)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto r
a5:
	Fn20792(m, l0, e, l1, aE, l, 1, h)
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
	dv = Fn20127(m, b, 129, f, u, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto a9
ba:
	dz = Fn20127(m, b, 130, f, i, u)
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
	Fn20792(m, l0, e, l1, c, l, d, h)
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
	dL = Fn20127(m, b, 51, c, l7, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aU
aV:
	dP = Fn20127(m, b, 99, b2, b1, L)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aW
aX:
	dS = Fn20421(m, b, 130, f, L, c)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto c
aJ:
	Fn20792(m, l0, e, l1, c, l, d, h)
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
	d3 = Fn20116(m, b, 140, f, y, c, d)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aN
aO:
	d6 = Fn20128(m, b, 185, b6, 0, c, d)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	b7 = 0
	Fn20603(m, l0, b7, 9060137, b7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aP
aI:
	eb = Fn20127(m, b, 73, 1, f, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
aH:
	Fn20792(m, l0, e, l1, c, l, d, h)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = c
	goto d
aE:
	Fn20792(m, l0, e, l1, c, l, d, h)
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
	ej = Fn20127(m, b, 12, b9, ca, ca)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto c
aG:
	en = Fn20127(m, b, 86, c, d, 0)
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
	eu = Fn20116(m, b, 29, cu, 0, c, d)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	al = eu
	goto o
ap:
	ey = Fn20127(m, b, 99, c, d, am)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aq
ar:
	eC = Fn20127(m, b, 140, cv, am, 0)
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
	eJ = Fn20127(m, b, 83, cz, an, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bh
av:
	eN = Fn20127(m, b, 128, f, aY, 0)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aw
ax:
	eR = Fn20127(m, b, 99, j, p, q)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto ay
az:
	eV = Fn20116(m, b, 140, f, q, j, p)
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
	cE = 25704920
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
	e6 = Fn20127(m, b, 63, a8, l7, 0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cx = Fn20722(m, l0, l1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto d
	}
	h = Fn20723(m, l0, l1)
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
	cG = Fn19930(m, ct)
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
	cE = Fn19943(m, aY, ct)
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
	a2 = Fn20724(m, l0, l1, 3, a1, d, g+4)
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
	cP = Fn20710(m, l0, f, g+8)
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
	dG = Fn20544(m, b, 98, e, c, at, h, c)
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
	eu = Fn20128(m, b, 29, bY, 0, k, c)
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
	cf = Fn20153(m, l0, t)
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
	e4 = Fn20153(m, l0, Z)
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
	fb = Fn20544(m, b, 53, fa+k, aO, s, cg, -2)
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
	Fn20666(m, l0, cU, aj)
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
	cR = Fn20709(m, l0, f)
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
	bc = Fn20153(m, l0, cY)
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
	c3 = Fn20127(m, b, 103, e, e, u)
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
	q = Fn20710(m, l0, c7, g)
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
	dj = Fn20544(m, b, bm, e, bb, q, bc, -2)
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
	de = Fn20127(m, b, 103, i, q, i)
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
	dm = Fn20544(m, b, bo, e, l2, q, bc, -2)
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
	dt = Fn20127(m, b, 51, i, l3, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aX
aY:
	bu = 0
	dx = Fn20127(m, b, 9, bu, l2, bu)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto z
aZ:
	Fn20684(m, K, b, bx)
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
	dN = Fn20127(m, b, 82, O, bH, 0)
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
	d7 = Fn20127(m, b, 51, bT, aA, 0)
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
	ec = Fn20127(m, b, 30, Q, l2, k)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto bC
bD:
	aJ = 0
	eg = Fn20127(m, b, 9, aJ, aJ, aJ)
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
	ep = Fn20128(m, b, 66, bX, l2, k, c)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
F:
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = Fn20128(m, b, 28, er, l2, k, c)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto e
bE:
	bW = 25704920
	goto bF
ah:
	ex = Fn20127(m, b, 52, aL, l2, 0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto k
ai:
	b0 = 0
	eB = Fn20127(m, b, 9, b0, l2, b0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto t
aj:
	Fn20684(m, U, b, b2)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto u
ak:
	eK = Fn20127(m, b, 36, o, l2, 0)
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
	e7 = Fn20127(m, b, 96, o, ch, s)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto aF
aG:
	ck = 0
	ff = Fn20127(m, b, 9, ck, l3, ck)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto aH
aI:
	Fn20684(m, ab, b, cm)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ac = fl
	goto aJ
aK:
	fo = Fn20127(m, b, 40, o, co, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto aL
aM:
	cq = 0
	fs = Fn20127(m, b, 9, cq, l2, cq)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto x
aN:
	cs = 25704920
	goto aO
n:
	fH = *(*int32)(unsafe.Add(a, _consts[49]))
	if fH != 0 {
		goto bG
	}
bH:
	fP = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn19923(m, j, d)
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
	fI = *(*int32)(unsafe.Add(a, _consts[51]))
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = 25704416
	fM = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = fM - fJ
	fN = 25704452
	fO = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fO - 1
	goto bH
p:
	fY = *(*int32)(unsafe.Add(a, _consts[49]))
	if fY != 0 {
		goto bI
	}
bJ:
	f6 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn19923(m, l, h)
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
	fZ = *(*int32)(unsafe.Add(a, _consts[51]))
	f0 = m.T0[fZ].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = 25704416
	f3 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = f3 - f0
	f4 = 25704452
	f5 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = f5 - 1
	goto bJ
}
func Fn21483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	gf = 9006323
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
	ku = 9352411
	kv = m.G0
	L = kv - 32
	m.G0 = L
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if c2 != 0 {
		goto aL
	}
aM:
	kx = Fn28014(m, c, base.I32_extend8_s(c2))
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
	ly = Fn21429(m, O)
	a = m.M
	if ly != 0 {
		dJ = aL
		goto T
	}
	bR = Fn28022(m, O)
	a = m.M
	hO = Fn21480(m, O, 46, bR)
	a = m.M
	if hO == 0 {
		bS = bR
		bT = aL
		goto U
	}
	hP = Fn21480(m, O, 46, hO-O)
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
	lA = int32(*(*int8)(unsafe.Add(a, uint32(lz)+uint32(_consts[55]))))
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
	lE = Fn28015(m, lC, lD)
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
	h7 = Fn28014(m, W+1, h6)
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
	Fn21517(m, l0, 8843245, b+32)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	D = aP
e:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mR = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[mR].(func(*base.Module, int32))(m, mQ)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mU = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[mU].(func(*base.Module, int32))(m, mT)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mX = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[mX].(func(*base.Module, int32))(m, mW)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m0 = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn21517(m, l0, 8920298, 0)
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
	lo = *(*int32)(unsafe.Add(a, _consts[57]))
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
	ll = Fn22180(m, dE, hG)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	dF = ll
	goto Y
k:
	lh = *(*int32)(unsafe.Add(a, _consts[57]))
	li = m.T0[lh].(func(*base.Module, int32) int32)(m, 9216739)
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
	iU = Fn28022(m, l2)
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
	aV = Fn28017(m, ck, 9156948)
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
	aZ = Fn28017(m, co, 9352195)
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
	gc = Fn22180(m, o, h)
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
	gd = Fn22180(m, p, q)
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
	ff = 8739308
	fg = Fn28022(m, ff)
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
	fj = 8675994
	fk = Fn28022(m, fj)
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
	fu = 9159778
	fv = Fn28008(m, V, 46, a8)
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
	jL = Fn22176(m, 1, H, cI+12)
	a = m.M
	m.G0 = cI + fw
	if 0 < jL {
		goto b0
	}
	cN = Fn28022(m, H)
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
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+uint32(_consts[55]))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[55]))))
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
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[55]))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[55]))))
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
	e6 = 8806149
	e7 = Fn28022(m, e6)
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
	fb = 8401494
	fc = Fn28022(m, fb)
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
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if eS == 0 {
		goto cf
	}
	cs = 9227014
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
	Fn21517(m, l0, 8920118, 0)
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
	Fn21517(m, l0, 8920158, 0)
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
	Fn21517(m, l0, 8540234, b+48)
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
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if eY == 0 {
		goto ct
	}
	cv = 9226947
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
	jg = Fn21954(m, jf, e6, e7)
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
	Fn21517(m, l0, 9267862, 0)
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
	jp = Fn21954(m, jo, fb, fc)
	a = m.M
	fd = base.B2i32(jp != 0)
	goto cd
bP:
	jt = *(*int32)(unsafe.Add(a, uint32(fe)))
	ju = Fn21954(m, jt, ff, fg)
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
	Fn21517(m, l0, 8573134, b - -64)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto b
af:
	fN = b + 156
	fO = 8850815
	fP = Fn28022(m, fO)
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
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[60]))))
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
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[60]))))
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
	jz = Fn21954(m, jy, fj, fk)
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
	jZ = Fn22176(m, 1, jX, cT+12)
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
	cy = 8438768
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
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[55]))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[55]))))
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
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[55]))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[55]))))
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
	jN = Fn28022(m, H)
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
	f1 = 8544712
	f2 = Fn28022(m, f1)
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
	kc = Fn21750(m, f4, b+168)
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
	j2 = Fn21954(m, j1, fO, fP)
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
	j6 = Fn27780(m, 0, iH, az+8)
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
	j9 = Fn21954(m, j8, f1, f2)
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
	kf = Fn27780(m, 0, iN, aB+8)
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
	kp = Fn28022(m, l4)
	a = m.M
	ge = Fn28010(m, l4, 47, kp+1)
	a = m.M
	if ge != 0 {
		goto c9
	}
	kq = Fn28022(m, l4)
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
	c3 = 9352412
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
	kw = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if kw != 0 {
		goto db
	}
	goto aM
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(bO)
	N = bN
	goto h
aO:
	bG = 9104459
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
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[55]))))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+uint32(_consts[55]))))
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
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[55]))))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(la)+uint32(_consts[55]))))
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
	hk = Fn22180(m, c, d)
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
	ai = Fn22180(m, c, d)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	if ai == 0 {
		goto E
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if g8 == 0 {
		goto dk
	}
	dn = 9227014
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
	he = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if he == 0 {
		goto do
	}
	dq = 9226947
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
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2)+uint32(_consts[60]))))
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
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5)+uint32(_consts[60]))))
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
	bu = 9104459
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
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[55]))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kT)+uint32(_consts[55]))))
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
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[55]))))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW)+uint32(_consts[55]))))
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
	gA = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if gA == 0 {
		goto dG
	}
	c8 = 9104460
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
	gH = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if gH == 0 {
		goto dL
	}
	db = 9107553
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
	kH = *(*int32)(unsafe.Add(a, _consts[57]))
	kI = m.T0[kH].(func(*base.Module, int32) int32)(m, 9216739)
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
	gy = Fn22180(m, gw, gx)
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
	kN = *(*int32)(unsafe.Add(a, _consts[57]))
	gU = m.T0[kN].(func(*base.Module, int32) int32)(m, 9216739)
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
	kL = Fn22180(m, df, gT)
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
	ht = Fn28022(m, hs)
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
	hy = Fn28022(m, hx)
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
	ld = *(*int32)(unsafe.Add(a, _consts[57]))
	hr = m.T0[ld].(func(*base.Module, int32) int32)(m, 9357320)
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
	hH = Fn22180(m, n, j)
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
	Fn21484(m, l1)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto a1
M:
	r = Fn22179(m, b+80, 64)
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
	mD = Fn21429(m, R)
	a = m.M
	if mD != 0 {
		ea = aT
		goto aq
	}
	cc = Fn28022(m, R)
	a = m.M
	is = Fn21480(m, R, 46, cc)
	a = m.M
	if is == 0 {
		cd = cc
		ce = aT
		goto ar
	}
	it = Fn21480(m, R, 46, is-R)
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
	mF = int32(*(*int8)(unsafe.Add(a, uint32(mE)+uint32(_consts[55]))))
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
	iD = 8936756
eh:
	*(*int32)(unsafe.Add(a, uint32(b))) = iD
	Fn21517(m, l0, 8887091, b)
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
	Fn21636(m, E)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	mp = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[mp].(func(*base.Module, int32))(m, mo)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(at)+40))
	ms = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[ms].(func(*base.Module, int32))(m, mr)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(at)+32))
	mv = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[mv].(func(*base.Module, int32))(m, mu)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint32(at)+36))
	my = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[my].(func(*base.Module, int32))(m, mx)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, _consts[56]))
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
	mc = Fn28015(m, ma, mb)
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
	mj = Fn28015(m, d7, d6)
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
	P = Fn28022(m, an)
	a = m.M
	dL = Fn28022(m, bU)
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
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(hX)+uint32(_consts[55]))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(lG)+uint32(_consts[55]))))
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
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[55]))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+uint32(_consts[55]))))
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
	Q = Fn28022(m, aN)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(I)+44))
	dR = Fn28022(m, h1)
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
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[55]))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+uint32(_consts[55]))))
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
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[55]))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+uint32(_consts[55]))))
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
	lX = Fn28022(m, W)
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
	md = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[55]))))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+uint32(_consts[55]))))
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
	iD = 8937364
	goto eh
ei:
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+1016))
	*(*int32)(unsafe.Add(a, uint32(l1)+1016)) = mN + 1
	goto ej
}
func Fn24367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b1, h7, eD, b, h8, eE, eF, d, c, b2, b3, c3, h9, eG, J, eH int32
	var eI, ia, eJ, ib, ic, eK, aN, Q, c4, c5, id, aO, ie, b4, f, aP int32
	var bu, b5, eL, eM, aQ, ig, eN, ih, ii, eO, b6, R, aj, ij, eP, eQ int32
	var c6, eR, eS, c7, c8, c9, ik, eT, eU, eV, il, s, ak, da, eW, b7 int32
	var D, db, im, eX, K, eY, eZ, in, e0, io, ip, e1, aR, S, dc, iq int32
	var aS, ir, b8, g, aT, bv, b9, e2, e3, aU, is, e4, it, iu, e5, ca int32
	var T, al, iv, e6, e7, dd, e8, e9, de, df, dg, iw, fa, fb, fc, ix int32
	var t, am, dh, fd, cb, U, di, fe, ff, fg, fh, fi, bw, cc, cd, ce int32
	var dj, iy, fj, V, iz, fk, iA, iB, fl, aV, dk, fm, an, fn, dl, dm int32
	var iC, aW, iD, cf, h, aX, bx, cg, fo, fp, aY, iE, fq, iF, iG, fr int32
	var ch, W, ao, iH, fs, ft, dn, fu, fv, do, dp, dq, iI, fw, fx, fy int32
	var iJ, u, E, dr, fz, ds, fA, dt, i, du, iK, fB, X, iL, fC, iM int32
	var iN, fD, aZ, dv, fE, ap, fF, dw, iO, a0, iP, ci, j, a1, by, cj int32
	var fG, fH, a2, iQ, fI, iR, iS, fJ, ck, Y, aq, iT, fK, fL, dx, fM int32
	var fN, dy, dz, dA, iU, fO, fP, fQ, iV, v, F, dB, fR, dC, fS, dD int32
	var w, dE, fT, fU, fV, fW, fX, cl, cm, cn, co, cp, iW, bz, dF, fY int32
	var fZ, ar, iX, iY, f0, bA, a3, dG, dH, iZ, a4, i0, cq, k, a5, bB int32
	var cr, f1, f2, a6, i1, f3, i2, i3, f4, cs, Z, as, i4, f5, f6, dI int32
	var f7, f8, dJ, dK, dL, i5, f9, ga, gb, i6, x, aa, ct, bC, at, cu int32
	var gc, dM, gd, ge, dN, bD, bE, cv, G, au, i7, bF, dO, gf, gg, av int32
	var i8, i9, gh, bG, a7, dP, ja, a8, jb, cw, l, a9, bH, cx, gi, gj int32
	var ba, jc, gk, jd, je, gl, cy, ab, aw, jf, gm, gn, dQ, gp, gq, dR int32
	var dS, dT, jg, gr, gs, gt, jh, y, ac, cz, bI, ax, cA, gu, dU, gv int32
	var gw, dV, bJ, bK, cB, ay, ad, dW, gx, dX, dY, gy, gz, gA, bb, ji int32
	var dZ, d0, d1, cC, cD, cE, cF, cG, jj, bL, d2, gB, gC, az, jk, jl int32
	var gD, bM, bc, d3, d4, jm, bd, jn, cH, n, be, bN, cI, gE, gF, bf int32
	var jo, gG, jp, jq, gH, cJ, ae, aA, jr, gI, gJ, d5, gK, gL, d6, d7 int32
	var d8, js, gM, gN, gO, jt, z, aB, gP, cK, L, bO, gQ, gR, gS, gT int32
	var gU, gV, d9, gW, ea, r, N, ju, bP, eb, gX, gY, aC, jv, jw, gZ int32
	var bQ, bg, ec, jx, bh, jy, cL, o, bi, bR, cM, g0, g1, bj, jz, g2 int32
	var jA, jB, g3, cN, af, aD, jC, g4, g5, ed, g6, g7, ee, ef, eg, jD int32
	var g8, g9, ha, jE, A, aE, hb, cO, O, bS, hc, hd, he, hf, hg, hh int32
	var eh, hi, ei, P, H, ej, hj, bT, bU, hk, hl, hm, hn, ho, hp, cP int32
	var cQ, cR, cS, cT, jF, bV, ek, hq, hr, aF, jG, jH, hs, bW, bk, el int32
	var em, jI, bl, jJ, cU, p, bm, bX, cV, ht, hu, bn, jK, hv, jL, jM int32
	var hw, cW, ag, aG, jN, hx, hy, en, hz, hA, eo, ep, eq, jO, hB, hC int32
	var hD, jP, B, bo, hE, er, aH, cX, hF, hG, hH, es, hI, et, aI, I int32
	var jQ, bY, eu, hJ, hK, aJ, jR, jS, hL, bZ, bp, ev, jT, bq, jU, cY int32
	var q, br, b0, cZ, hM, hN, bs, jV, hO, jW, jX, hP, c0, ah, aK, jY int32
	var hQ, hR, ew, hS, hT, ex, ey, ez, jZ, hU, hV, hW, j0, C, bt, hX int32
	var eA, aL, c1, hY, hZ, h0, eB, h1, eC, ai, aM, c2, h2, h3, h4, h5 int32
	var h6, e int32
	_ = ji
	b1 = 0
	h7 = m.G0
	eD = 16
	b = h7 - eD
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	eE = l2 & 2
	eF = l2 & 65535
	d = int32(uint32(l2) >> (uint(eD) % 32))
	c = l0 + h8<<1
	b2 = b1
	b3 = b1
Z:
	if b2 != 0 {
		D = b2
		goto z
	}
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c3 == h9 {
		goto bo
	}
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3 + eG
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l3+c3<<(uint(eG)%32)))))
	if uint32(J) <= 383 {
		goto bp
	}
	eJ = base.B2i32(J&65472 != 8192)
	if eJ == 0 {
		goto bq
	}
	if eJ == 0 {
		goto br
	}
	if J == 65534 {
		Q = 3
		goto aa
	}
	if J == 65535 {
		goto bs
	}
	eK = 1
bt:
	aN = eK
H:
	if uint32(aN) < 4096 {
		Q = aN
		goto aa
	}
	D = aN & 64512
z:
	if b3 != 0 {
		U = b3
		goto A
	}
bu:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	im = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if db == im {
		goto bv
	}
	eX = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = db + eX
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l5+db<<(uint(eX)%32)))))
	if uint32(K) <= 383 {
		goto bw
	}
	e0 = base.B2i32(K&65472 != 8192)
	if e0 == 0 {
		goto bx
	}
	if e0 == 0 {
		goto by
	}
	if K == 65534 {
		S = 3
		goto ab
	}
	if K == 65535 {
		goto bz
	}
	e1 = 1
bA:
	aR = e1
I:
	if uint32(aR) < 4096 {
		S = aR
		goto ab
	}
	U = aR & 64512
A:
	if D == U {
		goto bB
	}
	fe = 65535
	ff = D & fe
	fg = U & fe
	if ff != fg {
		goto bC
	}
	if D == 2 {
		goto ac
	}
	fi = 16
	b2 = int32(uint32(D) >> (uint(fi) % 32))
	b3 = int32(uint32(U) >> (uint(fi) % 32))
	goto Z
a:
	m.G0 = b + 16
	return e
bD:
	bw = l2 & 61440
	if bw == 0 {
		goto J
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = cc
	ce = cc
ad:
	if cd != 0 {
		i = cd
		goto l
	}
ae:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dj == iy {
		goto bE
	}
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj + fj
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l3+dj<<(uint(fj)%32)))))
	if uint32(V) <= 383 {
		goto bF
	}
	fk = base.B2i32(V&65472 != 8192)
	if fk == 0 {
		goto bG
	}
	if fk == 0 {
		goto bH
	}
	if V == 65534 {
		an = 3
		goto af
	}
	if V == 65535 {
		goto bI
	}
	fl = 1
bJ:
	aV = fl
K:
	if uint32(aV) < 4096 {
		an = aV
		goto af
	}
	dk = aV & 992
	if uint32(dk) < 384 {
		goto bK
	}
	fm = dk<<16 + 2097344
bL:
	i = fm
l:
	if ce != 0 {
		w = ce
		goto m
	}
ag:
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if du == iK {
		goto bM
	}
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = du + fB
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l5+du<<(uint(fB)%32)))))
	if uint32(X) <= 383 {
		goto bN
	}
	fC = base.B2i32(X&65472 != 8192)
	if fC == 0 {
		goto bO
	}
	if fC == 0 {
		goto bP
	}
	if X == 65534 {
		ap = 3
		goto ah
	}
	if X == 65535 {
		goto bQ
	}
	fD = 1
bR:
	aZ = fD
L:
	if uint32(aZ) < 4096 {
		ap = aZ
		goto ah
	}
	dv = aZ & 992
	if uint32(dv) < 384 {
		goto bS
	}
	fE = dv<<16 + 2097344
bT:
	w = fE
m:
	if i == w {
		goto bU
	}
	fT = 65535
	fU = i & fT
	fV = w & fT
	if fU != fV {
		goto bV
	}
	if i == 2 {
		goto J
	}
	fW = 16
	cd = int32(uint32(i) >> (uint(fW) % 32))
	ce = int32(uint32(w) >> (uint(fW) % 32))
	goto ad
bW:
	D = b7
	goto z
bo:
	D = 2
	goto z
aa:
	if uint32(d) < uint32(Q) {
		goto bX
	}
	c4 = b + 4
	c5 = b + 12
	if uint32(Q-3072) < 4294965248 {
		s = Q
		goto b
	}
	if 2048 <= uint32(Q) {
		goto bY
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c5)))
	if J != 0 {
		goto ai
	}
	if 0 <= aO {
		goto ai
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ie - 1
	ak = 2
aj:
	if ak == 1 {
		goto bZ
	}
	da = ak & 65535
	if 4096 <= uint32(da) {
		b7 = ak & -67044352
		goto ak
	}
	if uint32(d) < uint32(da) {
		b7 = ak & -458760
		goto ak
	}
	if uint32(da) <= 3071 {
		goto b0
	}
	eW = 0
b1:
	b7 = eW
ak:
	if b7 == 0 {
		goto bn
	}
	goto bW
bp:
	eH = J << 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eH))))
	if eI != 0 {
		D = eI
		goto z
	}
	if eE == 0 {
		goto b2
	}
	if !(uint32((J-58)&65535) <= 65525) {
		e = -2
		goto a
	}
b2:
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(c+eH))))
	aN = ia
	goto H
bq:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1-15616))))
	aN = ib
	goto H
br:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1-15616))))
	aN = ic
	goto H
bs:
	eK = 64680
	goto bt
bX:
	D = Q & 4088
	goto z
b:
	ak = s
	goto aj
bY:
	id = *(*int32)(unsafe.Add(a, uint32(c+Q&1023<<1+896)))
	ak = id
	goto aj
ai:
	b4 = Q&1023 + 448
	f = *(*int32)(unsafe.Add(a, uint32(c4)))
	if f == aO {
		c7 = b4
		goto al
	}
	aP = f + 1
	if l3 != 0 {
		goto b3
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(0+f))))
	eL = base.I32_extend8_s(b5)
	if 0 <= eL {
		b6 = b5
		goto am
	}
	if uint32((eL+58)&255) < 252 {
		goto M
	}
	if aP == aO {
		goto M
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < eM {
		goto M
	}
	R = eM&255 + b5<<6 - 12416
	aj = f + 2
p:
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(c+b4<<1))))
	eP = b4
	eQ = ij
b4:
	c6 = int32(uint32(eQ)>>9) + eP
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+c6<<1))))
	eS = eR & 511
	if eS < R {
		eP = c6
		eQ = eR
		goto b4
	}
	if R != eS {
		c7 = b4
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = aj
	c7 = c6
al:
	c8 = 1
	c9 = c + c7<<(uint(c8)%32)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	eT = int32(uint32(ik) >> 9)
	if eT == c8 {
		s = c8
		goto b
	}
	eU = 2
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c9+eU))))
	if eT == eU {
		s = eV
		goto b
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(c9+4))))
	s = il<<16 | eV
	goto b
am:
	if b6 != 0 {
		goto b5
	}
	if 0 <= aO {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f
	R = -1
	aj = aP
	goto p
b3:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l3+f<<1))))
	if uint32(bu) < 384 {
		b6 = bu
		goto am
	}
	if bu&65472 == 8192 {
		goto b7
	}
	if 65533 < uint32(bu) {
		R = -1
		aj = aP
		goto p
	}
	s = 1
	goto b
b7:
	R = bu - 7808
	aj = aP
	goto p
M:
	aQ = 1
	if base.B2i32(aO <= f+2)&base.B2i32(0 <= aO) != 0 {
		s = aQ
		goto b
	}
	switch b5 - 226 {
	case 0:
		goto b8
	default:
		s = aQ
		goto b
	case 13:
		goto b9
	}
an:
	R = eO
	aj = f + 3
	goto p
b9:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if ih != 191 {
		s = aQ
		goto b
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if ii&254 != 190 {
		s = aQ
		goto b
	}
	eO = -1
	goto an
b8:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if ig != 128 {
		s = aQ
		goto b
	}
	eN = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < eN {
		s = aQ
		goto b
	}
	eO = eN&255 | 256
	goto an
b5:
	R = b6
	aj = aP
	goto p
b6:
	R = b6
	aj = aP
	goto p
bZ:
	e = -2
	goto a
b0:
	eW = ak
	goto b1
ca:
	U = cb
	goto A
bv:
	U = 2
	goto A
ab:
	if uint32(d) < uint32(S) {
		goto cb
	}
	dc = b + 8
	if uint32(S-3072) < 4294965248 {
		t = S
		goto c
	}
	if 2048 <= uint32(S) {
		goto cc
	}
	aS = *(*int32)(unsafe.Add(a, uint32(dc)))
	if K != 0 {
		goto ao
	}
	if 0 <= aS {
		goto ao
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ir - 1
	am = 2
ap:
	if am == 1 {
		goto cd
	}
	dh = am & 65535
	if 4096 <= uint32(dh) {
		cb = am & -67044352
		goto aq
	}
	if uint32(d) < uint32(dh) {
		cb = am & -458760
		goto aq
	}
	if uint32(dh) <= 3071 {
		goto ce
	}
	fd = 0
cf:
	cb = fd
aq:
	if cb == 0 {
		goto bu
	}
	goto ca
bw:
	eY = K << 1
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eY))))
	if eZ != 0 {
		U = eZ
		goto A
	}
	if eE == 0 {
		goto cg
	}
	if !(uint32((K-58)&65535) <= 65525) {
		e = -2
		goto a
	}
cg:
	in = int32(*(*uint16)(unsafe.Add(a, uint32(c+eY))))
	aR = in
	goto I
bx:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1-15616))))
	aR = io
	goto I
by:
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1-15616))))
	aR = ip
	goto I
bz:
	e1 = 64680
	goto bA
cb:
	U = S & 4088
	goto A
c:
	am = t
	goto ap
cc:
	iq = *(*int32)(unsafe.Add(a, uint32(c+S&1023<<1+896)))
	am = iq
	goto ap
ao:
	b8 = S&1023 + 448
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == aS {
		de = b8
		goto ar
	}
	aT = g + 1
	if l5 != 0 {
		goto ch
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(0+g))))
	e2 = base.I32_extend8_s(b9)
	if 0 <= e2 {
		ca = b9
		goto as
	}
	if uint32((e2+58)&255) < 252 {
		goto N
	}
	if aT == aS {
		goto N
	}
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	if -65 < e3 {
		goto N
	}
	T = e3&255 + b9<<6 - 12416
	al = g + 2
q:
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(c+b8<<1))))
	e6 = b8
	e7 = iv
ci:
	dd = int32(uint32(e7)>>9) + e6
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+dd<<1))))
	e9 = e8 & 511
	if e9 < T {
		e6 = dd
		e7 = e8
		goto ci
	}
	if T != e9 {
		de = b8
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	de = dd
ar:
	df = 1
	dg = c + de<<(uint(df)%32)
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	fa = int32(uint32(iw) >> 9)
	if fa == df {
		t = df
		goto c
	}
	fb = 2
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(dg+fb))))
	if fa == fb {
		t = fc
		goto c
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(dg+4))))
	t = ix<<16 | fc
	goto c
as:
	if ca != 0 {
		goto cj
	}
	if 0 <= aS {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = g
	T = -1
	al = aT
	goto q
ch:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(l5+g<<1))))
	if uint32(bv) < 384 {
		ca = bv
		goto as
	}
	if bv&65472 == 8192 {
		goto cl
	}
	if 65533 < uint32(bv) {
		T = -1
		al = aT
		goto q
	}
	t = 1
	goto c
cl:
	T = bv - 7808
	al = aT
	goto q
N:
	aU = 1
	if base.B2i32(aS <= g+2)&base.B2i32(0 <= aS) != 0 {
		t = aU
		goto c
	}
	switch b9 - 226 {
	case 0:
		goto cm
	default:
		t = aU
		goto c
	case 13:
		goto cn
	}
at:
	T = e5
	al = g + 3
	goto q
cn:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if it != 191 {
		t = aU
		goto c
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if iu&254 != 190 {
		t = aU
		goto c
	}
	e5 = -1
	goto at
cm:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if is != 128 {
		t = aU
		goto c
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -65 < e4 {
		t = aU
		goto c
	}
	e5 = e4&255 | 256
	goto at
cj:
	T = ca
	al = aT
	goto q
ck:
	T = ca
	al = aT
	goto q
cd:
	e = -2
	goto a
ce:
	fd = am
	goto cf
ac:
	goto bD
bB:
	di = 0
	if base.B2i32(D == 2) == di {
		b2 = di
		b3 = di
		goto Z
	}
	goto ac
bC:
	if uint32(ff) < uint32(fg) {
		goto co
	}
	fh = 1
cp:
	e = fh
	goto a
co:
	fh = -1
	goto cp
J:
	if l2&1024 == 0 {
		goto O
	}
	cl = 0
	cm = cl
	cn = cl
	co = cl
	cp = cl
au:
	if cm != 0 {
		G = cm
		au = co
		goto B
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bz = co
	dF = iW
cq:
	if bz == dF {
		goto cr
	}
	fY = 1
	fZ = bz + fY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l3+bz<<(uint(fY)%32)))))
	if uint32(ar) <= 383 {
		goto cs
	}
	if ar&65472 == 8192 {
		goto ct
	}
	if ar == 65534 {
		a3 = 3
		goto cu
	}
	if ar == 65535 {
		goto cv
	}
	f0 = 1
cw:
	bA = f0
av:
	if 3071 < uint32(bA) {
		at = bA
		cu = fZ
		gc = dF
		goto cx
	}
	a3 = bA
cu:
	dG = b + 4
	dH = b + 12
	if uint32(a3-3072) < 4294965248 {
		x = a3
		goto d
	}
	if 2048 <= uint32(a3) {
		goto cy
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ar != 0 {
		goto aw
	}
	if 0 <= a4 {
		goto aw
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = i0 - 1
	aa = 2
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(aa) {
		goto cz
	}
	at = aa
	cu = bC
	gc = ct
cx:
	if 4096 <= uint32(at) {
		goto cA
	}
	if uint32(at) <= uint32(d) {
		goto cB
	}
	G = 8
	au = cu
B:
	if cp != 0 {
		ay = cn
		ad = cp
		goto C
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = cn
	dO = i7
cC:
	if bF == dO {
		goto cD
	}
	gf = 1
	gg = bF + gf
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l5+bF<<(uint(gf)%32)))))
	if uint32(av) <= 383 {
		goto cE
	}
	if av&65472 == 8192 {
		goto cF
	}
	if av == 65534 {
		a7 = 3
		goto cG
	}
	if av == 65535 {
		goto cH
	}
	gh = 1
cI:
	bG = gh
ay:
	if 3071 < uint32(bG) {
		ax = bG
		cA = gg
		gu = dO
		goto cJ
	}
	a7 = bG
cG:
	dP = b + 8
	if uint32(a7-3072) < 4294965248 {
		y = a7
		goto e
	}
	if 2048 <= uint32(a7) {
		goto cK
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if av != 0 {
		goto az
	}
	if 0 <= a8 {
		goto az
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = jb - 1
	ac = 2
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(ac) {
		goto cL
	}
	ax = ac
	cA = bI
	gu = cz
cJ:
	if 4096 <= uint32(ax) {
		goto cM
	}
	if uint32(ax) <= uint32(d) {
		goto cN
	}
	ay = cA
	ad = 8
C:
	if G == ad {
		goto cO
	}
	gx = 65535
	dX = G & gx
	dY = ad & gx
	if dX != dY {
		goto cP
	}
	if G == 2 {
		goto O
	}
	gA = 16
	cm = int32(uint32(G) >> (uint(gA) % 32))
	cn = ay
	co = au
	cp = int32(uint32(ad) >> (uint(gA) % 32))
	goto au
cQ:
	if uint32(fU) < uint32(fV) {
		goto cR
	}
	fX = 1
cS:
	e = fX
	goto a
cT:
	i = E&65012704 + 2097184
	goto l
bE:
	i = 2
	goto l
af:
	fn = 192
	if uint32(d) < uint32(an) {
		i = fn
		goto l
	}
	dl = b + 4
	dm = b + 12
	if uint32(an-3072) < 4294965248 {
		u = an
		goto f
	}
	if 2048 <= uint32(an) {
		goto cU
	}
	aW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if V != 0 {
		goto aB
	}
	if 0 <= aW {
		goto aB
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = iD - 1
	E = 2
aC:
	if uint32(E) <= 65535 {
		goto cV
	}
	fA = E & 65535
	if uint32(fA) <= 4095 {
		goto cW
	}
	goto cT
bF:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(c+V<<1))))
	aV = iz
	goto K
bG:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(c+V<<1-15616))))
	aV = iA
	goto K
bH:
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(c+V<<1-15616))))
	aV = iB
	goto K
bI:
	fl = 64680
	goto bJ
bK:
	fm = dk + 32
	goto bL
f:
	E = u
	goto aC
cU:
	iC = *(*int32)(unsafe.Add(a, uint32(c+an&1023<<1+896)))
	E = iC
	goto aC
aB:
	cf = an&1023 + 448
	h = *(*int32)(unsafe.Add(a, uint32(dl)))
	if h == aW {
		do = cf
		goto aD
	}
	aX = h + 1
	if l3 != 0 {
		goto cX
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(0+h))))
	fo = base.I32_extend8_s(cg)
	if 0 <= fo {
		ch = cg
		goto aE
	}
	if uint32((fo+58)&255) < 252 {
		goto P
	}
	if aX == aW {
		goto P
	}
	fp = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	if -65 < fp {
		goto P
	}
	W = fp&255 + cg<<6 - 12416
	ao = h + 2
r:
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(c+cf<<1))))
	fs = cf
	ft = iH
cY:
	dn = int32(uint32(ft)>>9) + fs
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(c+dn<<1))))
	fv = fu & 511
	if fv < W {
		fs = dn
		ft = fu
		goto cY
	}
	if W != fv {
		do = cf
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ao
	do = dn
aD:
	dp = 1
	dq = c + do<<(uint(dp)%32)
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	fw = int32(uint32(iI) >> 9)
	if fw == dp {
		u = dp
		goto f
	}
	fx = 2
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(dq+fx))))
	if fw == fx {
		u = fy
		goto f
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(dq+4))))
	u = iJ<<16 | fy
	goto f
aE:
	if ch != 0 {
		goto cZ
	}
	if 0 <= aW {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = h
	W = -1
	ao = aX
	goto r
cX:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l3+h<<1))))
	if uint32(bx) < 384 {
		ch = bx
		goto aE
	}
	if bx&65472 == 8192 {
		goto c1
	}
	if 65533 < uint32(bx) {
		W = -1
		ao = aX
		goto r
	}
	u = 1
	goto f
c1:
	W = bx - 7808
	ao = aX
	goto r
P:
	aY = 1
	if base.B2i32(aW <= h+2)&base.B2i32(0 <= aW) != 0 {
		u = aY
		goto f
	}
	switch cg - 226 {
	case 0:
		goto c2
	default:
		u = aY
		goto f
	case 13:
		goto c3
	}
aF:
	W = fr
	ao = h + 3
	goto r
c3:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if iF != 191 {
		u = aY
		goto f
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if iG&254 != 190 {
		u = aY
		goto f
	}
	fr = -1
	goto aF
c2:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if iE != 128 {
		u = aY
		goto f
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	if -65 < fq {
		u = aY
		goto f
	}
	fr = fq&255 | 256
	goto aF
cZ:
	W = ch
	ao = aX
	goto r
c0:
	W = ch
	ao = aX
	goto r
cV:
	if 4096 <= uint32(E) {
		goto c4
	}
	if uint32(d) < uint32(E) {
		i = fn
		goto l
	}
	if uint32(E) <= 3071 {
		goto c5
	}
	ds = 0
c6:
	if ds == 0 {
		goto ae
	}
	i = ds
	goto l
c4:
	dr = E & 992
	if uint32(dr) < 384 {
		goto c7
	}
	fz = dr<<16 + 2097344
c8:
	i = fz
	goto l
c7:
	fz = dr + 32
	goto c8
c5:
	ds = E
	goto c6
cW:
	if uint32(d) < uint32(fA) {
		goto c9
	}
	dt = 0
da:
	if dt == 0 {
		goto ae
	}
	i = dt
	goto l
c9:
	dt = 12583104
	goto da
db:
	w = F&65012704 + 2097184
	goto m
bM:
	w = 2
	goto m
ah:
	fF = 192
	if uint32(d) < uint32(ap) {
		w = fF
		goto m
	}
	dw = b + 8
	if uint32(ap-3072) < 4294965248 {
		v = ap
		goto g
	}
	if 2048 <= uint32(ap) {
		goto dc
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if X != 0 {
		goto aG
	}
	if 0 <= a0 {
		goto aG
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = iP - 1
	F = 2
aH:
	if uint32(F) <= 65535 {
		goto dd
	}
	fS = F & 65535
	if uint32(fS) <= 4095 {
		goto de
	}
	goto db
bN:
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(c+X<<1))))
	aZ = iL
	goto L
bO:
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(c+X<<1-15616))))
	aZ = iM
	goto L
bP:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(c+X<<1-15616))))
	aZ = iN
	goto L
bQ:
	fD = 64680
	goto bR
bS:
	fE = dv + 32
	goto bT
g:
	F = v
	goto aH
dc:
	iO = *(*int32)(unsafe.Add(a, uint32(c+ap&1023<<1+896)))
	F = iO
	goto aH
aG:
	ci = ap&1023 + 448
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == a0 {
		dy = ci
		goto aI
	}
	a1 = j + 1
	if l5 != 0 {
		goto df
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(0+j))))
	fG = base.I32_extend8_s(cj)
	if 0 <= fG {
		ck = cj
		goto aJ
	}
	if uint32((fG+58)&255) < 252 {
		goto Q
	}
	if a1 == a0 {
		goto Q
	}
	fH = int32(*(*int8)(unsafe.Add(a, uint32(j+1))))
	if -65 < fH {
		goto Q
	}
	Y = fH&255 + cj<<6 - 12416
	aq = j + 2
s:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(c+ci<<1))))
	fK = ci
	fL = iT
dg:
	dx = int32(uint32(fL)>>9) + fK
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(c+dx<<1))))
	fN = fM & 511
	if fN < Y {
		fK = dx
		fL = fM
		goto dg
	}
	if Y != fN {
		dy = ci
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	dy = dx
aI:
	dz = 1
	dA = c + dy<<(uint(dz)%32)
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	fO = int32(uint32(iU) >> 9)
	if fO == dz {
		v = dz
		goto g
	}
	fP = 2
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(dA+fP))))
	if fO == fP {
		v = fQ
		goto g
	}
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(dA+4))))
	v = iV<<16 | fQ
	goto g
aJ:
	if ck != 0 {
		goto dh
	}
	if 0 <= a0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = j
	Y = -1
	aq = a1
	goto s
df:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l5+j<<1))))
	if uint32(by) < 384 {
		ck = by
		goto aJ
	}
	if by&65472 == 8192 {
		goto dj
	}
	if 65533 < uint32(by) {
		Y = -1
		aq = a1
		goto s
	}
	v = 1
	goto g
dj:
	Y = by - 7808
	aq = a1
	goto s
Q:
	a2 = 1
	if base.B2i32(a0 <= j+2)&base.B2i32(0 <= a0) != 0 {
		v = a2
		goto g
	}
	switch cj - 226 {
	case 0:
		goto dk
	default:
		v = a2
		goto g
	case 13:
		goto dl
	}
aK:
	Y = fJ
	aq = j + 3
	goto s
dl:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if iR != 191 {
		v = a2
		goto g
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if iS&254 != 190 {
		v = a2
		goto g
	}
	fJ = -1
	goto aK
dk:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if iQ != 128 {
		v = a2
		goto g
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(j+2))))
	if -65 < fI {
		v = a2
		goto g
	}
	fJ = fI&255 | 256
	goto aK
dh:
	Y = ck
	aq = a1
	goto s
di:
	Y = ck
	aq = a1
	goto s
dd:
	if 4096 <= uint32(F) {
		goto dm
	}
	if uint32(d) < uint32(F) {
		w = fF
		goto m
	}
	if uint32(F) <= 3071 {
		goto dn
	}
	dC = 0
do:
	if dC == 0 {
		goto ag
	}
	w = dC
	goto m
dm:
	dB = F & 992
	if uint32(dB) < 384 {
		goto dp
	}
	fR = dB<<16 + 2097344
dq:
	w = fR
	goto m
dp:
	fR = dB + 32
	goto dq
dn:
	dC = F
	goto do
de:
	if uint32(d) < uint32(fS) {
		goto dr
	}
	dD = 0
ds:
	if dD == 0 {
		goto ag
	}
	w = dD
	goto m
dr:
	dD = 12583104
	goto ds
bU:
	dE = 0
	if base.B2i32(i == 2) == dE {
		cd = dE
		ce = dE
		goto ad
	}
	goto J
bV:
	if l2&2048 == 0 {
		goto cQ
	}
	e = -2
	goto a
cR:
	fX = -1
	goto cS
O:
	if uint32(eF) < 8192 {
		goto dt
	}
	bb = l2 & 1536
	ji = base.B2i32(bb == 512)
	if bb == 512 {
		goto du
	}
	dZ = 32
dv:
	if bb == 512 {
		goto dw
	}
	d0 = 458759
dx:
	if bb == 512 {
		goto dy
	}
	d1 = 2097184
dz:
	cC = 0
	cD = cC
	cE = cC
	cF = cC
	cG = cC
aL:
	if cD != 0 {
		r = cD
		N = cF
		goto n
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bL = cF
	d2 = jj
dA:
	if bL == d2 {
		goto dB
	}
	gB = 1
	gC = bL + gB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gC
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l3+bL<<(uint(gB)%32)))))
	if uint32(az) <= 383 {
		goto dC
	}
	if az&65472 == 8192 {
		goto dD
	}
	if az == 65534 {
		bc = 3
		goto dE
	}
	if az == 65535 {
		goto dF
	}
	gD = 1
dG:
	bM = gD
aM:
	if 3071 < uint32(bM) {
		L = bM
		bO = gC
		gQ = d2
		goto dH
	}
	bc = bM
dE:
	d3 = b + 4
	d4 = b + 12
	if uint32(bc-3072) < 4294965248 {
		z = bc
		goto h
	}
	if 2048 <= uint32(bc) {
		goto dI
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d4)))
	if az != 0 {
		goto aN
	}
	if 0 <= bd {
		goto aN
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = jn - 1
	aB = 2
aO:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(aB) {
		goto dJ
	}
	L = aB
	bO = cK
	gQ = gP
dH:
	if 4096 <= uint32(L) {
		goto dK
	}
	if uint32(L) <= uint32(d) {
		goto dL
	}
	r = L&7 | dZ
	N = bO
n:
	if cG != 0 {
		P = cE
		H = cG
		goto o
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = cE
	eb = ju
dM:
	if bP == eb {
		goto dN
	}
	gX = 1
	gY = bP + gX
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l5+bP<<(uint(gX)%32)))))
	if uint32(aC) <= 383 {
		goto dO
	}
	if aC&65472 == 8192 {
		goto dP
	}
	if aC == 65534 {
		bg = 3
		goto dQ
	}
	if aC == 65535 {
		goto dR
	}
	gZ = 1
dS:
	bQ = gZ
aP:
	if 3071 < uint32(bQ) {
		O = bQ
		bS = gY
		hc = eb
		goto dT
	}
	bg = bQ
dQ:
	ec = b + 8
	if uint32(bg-3072) < 4294965248 {
		A = bg
		goto i
	}
	if 2048 <= uint32(bg) {
		goto dU
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if aC != 0 {
		goto aQ
	}
	if 0 <= bh {
		goto aQ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = jy - 1
	aE = 2
aR:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(aE) {
		goto dV
	}
	O = aE
	bS = cO
	hc = hb
dT:
	if 4096 <= uint32(O) {
		goto dW
	}
	if uint32(O) <= uint32(d) {
		goto dX
	}
	P = bS
	H = O&7 | dZ
o:
	if r == H {
		goto dY
	}
	hj = 65535
	bT = r & hj
	bU = H & hj
	if bT != bU {
		goto dZ
	}
	if r == 2 {
		goto aS
	}
	hp = 16
	cD = int32(uint32(r) >> (uint(hp) % 32))
	cE = P
	cF = N
	cG = int32(uint32(H) >> (uint(hp) % 32))
	goto aL
d0:
	G = bD
	au = bE
	goto B
cr:
	G = 2
	au = bz
	goto B
F:
	if bD == 0 {
		bz = bE
		dF = cv
		goto cq
	}
	goto d0
R:
	bD = dN
	bE = cu
	cv = gc
	goto F
cB:
	if uint32(at) <= 3071 {
		goto d1
	}
	ge = 0
d2:
	dN = ge
	goto R
cz:
	gd = aa & 65535
	if 4096 <= uint32(gd) {
		goto d3
	}
	if uint32(gd) <= uint32(d) {
		bD = 0
		bE = bC
		cv = ct
		goto F
	}
	G = 524296
	au = bC
	goto B
cs:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(c+ar<<1))))
	bA = iX
	goto av
ct:
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(c+ar<<1-15616))))
	bA = iY
	goto av
cv:
	f0 = 64680
	goto cw
d:
	aa = x
	goto ax
cy:
	iZ = *(*int32)(unsafe.Add(a, uint32(c+a3&1023<<1+896)))
	aa = iZ
	goto ax
aw:
	cq = a3&1023 + 448
	k = *(*int32)(unsafe.Add(a, uint32(dG)))
	if k == a4 {
		dJ = cq
		goto aT
	}
	a5 = k + 1
	if l3 != 0 {
		goto d4
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(0+k))))
	f1 = base.I32_extend8_s(cr)
	if 0 <= f1 {
		cs = cr
		goto aU
	}
	if uint32((f1+58)&255) < 252 {
		goto S
	}
	if a5 == a4 {
		goto S
	}
	f2 = int32(*(*int8)(unsafe.Add(a, uint32(k+1))))
	if -65 < f2 {
		goto S
	}
	Z = f2&255 + cr<<6 - 12416
	as = k + 2
t:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+cq<<1))))
	f5 = cq
	f6 = i4
d5:
	dI = int32(uint32(f6)>>9) + f5
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+dI<<1))))
	f8 = f7 & 511
	if f8 < Z {
		f5 = dI
		f6 = f7
		goto d5
	}
	if Z != f8 {
		dJ = cq
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = as
	dJ = dI
aT:
	dK = 1
	dL = c + dJ<<(uint(dK)%32)
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	f9 = int32(uint32(i5) >> 9)
	if f9 == dK {
		x = dK
		goto d
	}
	ga = 2
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(dL+ga))))
	if f9 == ga {
		x = gb
		goto d
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(dL+4))))
	x = i6<<16 | gb
	goto d
aU:
	if cs != 0 {
		goto d6
	}
	if 0 <= a4 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = k
	Z = -1
	as = a5
	goto t
d4:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l3+k<<1))))
	if uint32(bB) < 384 {
		cs = bB
		goto aU
	}
	if bB&65472 == 8192 {
		goto d8
	}
	if 65533 < uint32(bB) {
		Z = -1
		as = a5
		goto t
	}
	x = 1
	goto d
d8:
	Z = bB - 7808
	as = a5
	goto t
S:
	a6 = 1
	if base.B2i32(a4 <= k+2)&base.B2i32(0 <= a4) != 0 {
		x = a6
		goto d
	}
	switch cr - 226 {
	case 0:
		goto d9
	default:
		x = a6
		goto d
	case 13:
		goto ea
	}
aV:
	Z = f4
	as = k + 3
	goto t
ea:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if i2 != 191 {
		x = a6
		goto d
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if i3&254 != 190 {
		x = a6
		goto d
	}
	f4 = -1
	goto aV
d9:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if i1 != 128 {
		x = a6
		goto d
	}
	f3 = int32(*(*int8)(unsafe.Add(a, uint32(k+2))))
	if -65 < f3 {
		x = a6
		goto d
	}
	f4 = f3&255 | 256
	goto aV
d6:
	Z = cs
	as = a5
	goto t
d7:
	Z = cs
	as = a5
	goto t
cA:
	dM = at & 24
	if bw == 0 {
		dN = dM
		goto R
	}
	if uint32(at&896) < 384 {
		dN = dM
		goto R
	}
	G = dM | 524288
	au = cu
	goto B
d3:
	if bw != 0 {
		goto eb
	}
	if !(67108863 < uint32(aa)) {
		bD = aa & 24
		bE = bC
		cv = ct
		goto F
	}
eb:
	bD = aa & 1572888
	bE = bC
	cv = ct
	goto F
d1:
	ge = at
	goto d2
ec:
	ay = bJ
	ad = bK
	goto C
cD:
	ay = bF
	ad = 2
	goto C
G:
	if bK == 0 {
		bF = bJ
		dO = cB
		goto cC
	}
	goto ec
T:
	bJ = cA
	bK = dV
	cB = gu
	goto G
cN:
	if uint32(ax) <= 3071 {
		goto ed
	}
	gw = 0
ee:
	dV = gw
	goto T
cL:
	gv = ac & 65535
	if 4096 <= uint32(gv) {
		goto ef
	}
	if uint32(gv) <= uint32(d) {
		bJ = bI
		bK = 0
		cB = cz
		goto G
	}
	ay = bI
	ad = 524296
	goto C
cE:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+av<<1))))
	bG = i8
	goto ay
cF:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+av<<1-15616))))
	bG = i9
	goto ay
cH:
	gh = 64680
	goto cI
e:
	ac = y
	goto aA
cK:
	ja = *(*int32)(unsafe.Add(a, uint32(c+a7&1023<<1+896)))
	ac = ja
	goto aA
az:
	cw = a7&1023 + 448
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == a8 {
		dR = cw
		goto aW
	}
	a9 = l + 1
	if l5 != 0 {
		goto eg
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(0+l))))
	gi = base.I32_extend8_s(cx)
	if 0 <= gi {
		cy = cx
		goto aX
	}
	if uint32((gi+58)&255) < 252 {
		goto U
	}
	if a9 == a8 {
		goto U
	}
	gj = int32(*(*int8)(unsafe.Add(a, uint32(l+1))))
	if -65 < gj {
		goto U
	}
	ab = gj&255 + cx<<6 - 12416
	aw = l + 2
u:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(c+cw<<1))))
	gm = cw
	gn = jf
eh:
	dQ = int32(uint32(gn)>>9) + gm
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(c+dQ<<1))))
	gq = gp & 511
	if gq < ab {
		gm = dQ
		gn = gp
		goto eh
	}
	if ab != gq {
		dR = cw
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	dR = dQ
aW:
	dS = 1
	dT = c + dR<<(uint(dS)%32)
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	gr = int32(uint32(jg) >> 9)
	if gr == dS {
		y = dS
		goto e
	}
	gs = 2
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(dT+gs))))
	if gr == gs {
		y = gt
		goto e
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(dT+4))))
	y = jh<<16 | gt
	goto e
aX:
	if cy != 0 {
		goto ei
	}
	if 0 <= a8 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = l
	ab = -1
	aw = a9
	goto u
eg:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l5+l<<1))))
	if uint32(bH) < 384 {
		cy = bH
		goto aX
	}
	if bH&65472 == 8192 {
		goto ek
	}
	if 65533 < uint32(bH) {
		ab = -1
		aw = a9
		goto u
	}
	y = 1
	goto e
ek:
	ab = bH - 7808
	aw = a9
	goto u
U:
	ba = 1
	if base.B2i32(a8 <= l+2)&base.B2i32(0 <= a8) != 0 {
		y = ba
		goto e
	}
	switch cx - 226 {
	case 0:
		goto el
	default:
		y = ba
		goto e
	case 13:
		goto em
	}
aY:
	ab = gl
	aw = l + 3
	goto u
em:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if jd != 191 {
		y = ba
		goto e
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if je&254 != 190 {
		y = ba
		goto e
	}
	gl = -1
	goto aY
el:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if jc != 128 {
		y = ba
		goto e
	}
	gk = int32(*(*int8)(unsafe.Add(a, uint32(l+2))))
	if -65 < gk {
		y = ba
		goto e
	}
	gl = gk&255 | 256
	goto aY
ei:
	ab = cy
	aw = a9
	goto u
ej:
	ab = cy
	aw = a9
	goto u
cM:
	dU = ax & 24
	if bw == 0 {
		dV = dU
		goto T
	}
	if uint32(ax&896) < 384 {
		dV = dU
		goto T
	}
	ay = cA
	ad = dU | 524288
	goto C
ef:
	if bw != 0 {
		goto en
	}
	if !(67108863 < uint32(ac)) {
		bJ = bI
		bK = ac & 24
		cB = cz
		goto G
	}
en:
	bJ = bI
	bK = ac & 1572888
	cB = cz
	goto G
ed:
	gw = ax
	goto ee
cO:
	dW = 0
	if base.B2i32(G == 2) == dW {
		cm = dW
		cn = ay
		co = au
		cp = dW
		goto au
	}
	goto O
cP:
	if l2&256 == 0 {
		goto eo
	}
	if uint32(dX) < uint32(dY) {
		goto ep
	}
	gz = -1
eq:
	e = gz
	goto a
eo:
	if uint32(dX) < uint32(dY) {
		goto er
	}
	gy = 1
es:
	e = gy
	goto a
er:
	gy = -1
	goto es
ep:
	gz = 1
	goto eq
dt:
	e = 0
	goto a
du:
	dZ = 40
	goto dv
dw:
	d0 = 2031647
	goto dx
dy:
	d1 = 2621480
	goto dz
et:
	if uint32(eF) < 12288 {
		goto eu
	}
	cP = 0
	cQ = cP
	cR = cP
	cS = cP
	cT = cP
aZ:
	if cT != 0 {
		aI = cQ
		I = cT
		goto D
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bV = cQ
	ek = jF
ev:
	if bV == ek {
		goto ew
	}
	hq = 1
	hr = bV + hq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hr
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l3+bV<<(uint(hq)%32)))))
	if uint32(aF) <= 383 {
		goto ex
	}
	if aF&65472 == 8192 {
		goto ey
	}
	if aF == 65534 {
		bk = 3
		goto ez
	}
	if aF == 65535 {
		goto eA
	}
	hs = 1
eB:
	bW = hs
a0:
	if 3071 < uint32(bW) {
		aH = bW
		cX = hr
		hF = ek
		goto eC
	}
	bk = bW
ez:
	el = b + 4
	em = b + 12
	if uint32(bk-3072) < 4294965248 {
		B = bk
		goto j
	}
	if 2048 <= uint32(bk) {
		goto eD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(em)))
	if aF != 0 {
		goto a1
	}
	if 0 <= bl {
		goto a1
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = jJ - 1
	bo = 2
a2:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 65535 < uint32(bo) {
		goto eE
	}
	aH = bo
	cX = er
	hF = hE
eC:
	if 4096 <= uint32(aH) {
		goto eF
	}
	if uint32(aH) <= uint32(d) {
		goto eG
	}
	aI = cX
	I = 64512
D:
	if cR != 0 {
		ai = cR
		aM = cS
		goto E
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = cS
	eu = jQ
eH:
	if bY == eu {
		goto eI
	}
	hJ = 1
	hK = bY + hJ
	*(*int32)(unsafe.Add(a, uint32(b))) = hK
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l5+bY<<(uint(hJ)%32)))))
	if uint32(aJ) <= 383 {
		goto eJ
	}
	if aJ&65472 == 8192 {
		goto eK
	}
	if aJ == 65534 {
		bp = 3
		goto eL
	}
	if aJ == 65535 {
		goto eM
	}
	hL = 1
eN:
	bZ = hL
a3:
	if 3071 < uint32(bZ) {
		aL = bZ
		c1 = hK
		hY = eu
		goto eO
	}
	bp = bZ
eL:
	ev = b + 8
	if uint32(bp-3072) < 4294965248 {
		C = bp
		goto k
	}
	if 2048 <= uint32(bp) {
		goto eP
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ev)))
	if aJ != 0 {
		goto a4
	}
	if 0 <= bq {
		goto a4
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = jU - 1
	bt = 2
a5:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 65535 < uint32(bt) {
		goto eQ
	}
	aL = bt
	c1 = eA
	hY = hX
eO:
	if 4096 <= uint32(aL) {
		goto eR
	}
	if uint32(aL) <= uint32(d) {
		goto eS
	}
	ai = 64512
	aM = c1
E:
	if ai == I {
		goto eT
	}
	h2 = 65535
	h3 = I & h2
	h4 = ai & h2
	if h3 != h4 {
		goto eU
	}
	if I == 2 {
		goto a6
	}
	h6 = 16
	cQ = aI
	cR = int32(uint32(ai) >> (uint(h6) % 32))
	cS = aM
	cT = int32(uint32(I) >> (uint(h6) % 32))
	goto aZ
eV:
	r = ea
	N = d9
	goto n
dB:
	r = 2
	N = bL
	goto n
a7:
	if ea == 0 {
		bL = d9
		d2 = gW
		goto dA
	}
	goto eV
dL:
	if uint32(L) <= 3071 {
		goto eW
	}
	gV = 0
eX:
	d9 = bO
	gW = gQ
	ea = gV
	goto a7
dJ:
	gU = aB & 65535
	if 4096 <= uint32(gU) {
		goto eY
	}
	if uint32(gU) <= uint32(d) {
		d9 = cK
		gW = gP
		ea = 0
		goto a7
	}
	r = aB&458759 | d1
	N = cK
	goto n
dC:
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(c+az<<1))))
	bM = jk
	goto aM
dD:
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(c+az<<1-15616))))
	bM = jl
	goto aM
dF:
	gD = 64680
	goto dG
h:
	aB = z
	goto aO
dI:
	jm = *(*int32)(unsafe.Add(a, uint32(c+bc&1023<<1+896)))
	aB = jm
	goto aO
aN:
	cH = bc&1023 + 448
	n = *(*int32)(unsafe.Add(a, uint32(d3)))
	if n == bd {
		d6 = cH
		goto a8
	}
	be = n + 1
	if l3 != 0 {
		goto eZ
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(0+n))))
	gE = base.I32_extend8_s(cI)
	if 0 <= gE {
		cJ = cI
		goto a9
	}
	if uint32((gE+58)&255) < 252 {
		goto V
	}
	if be == bd {
		goto V
	}
	gF = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	if -65 < gF {
		goto V
	}
	ae = gF&255 + cI<<6 - 12416
	aA = n + 2
v:
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(c+cH<<1))))
	gI = cH
	gJ = jr
e0:
	d5 = int32(uint32(gJ)>>9) + gI
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(c+d5<<1))))
	gL = gK & 511
	if gL < ae {
		gI = d5
		gJ = gK
		goto e0
	}
	if ae != gL {
		d6 = cH
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = aA
	d6 = d5
a8:
	d7 = 1
	d8 = c + d6<<(uint(d7)%32)
	js = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	gM = int32(uint32(js) >> 9)
	if gM == d7 {
		z = d7
		goto h
	}
	gN = 2
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(d8+gN))))
	if gM == gN {
		z = gO
		goto h
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(d8+4))))
	z = jt<<16 | gO
	goto h
a9:
	if cJ != 0 {
		goto e1
	}
	if 0 <= bd {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = n
	ae = -1
	aA = be
	goto v
eZ:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l3+n<<1))))
	if uint32(bN) < 384 {
		cJ = bN
		goto a9
	}
	if bN&65472 == 8192 {
		goto e3
	}
	if 65533 < uint32(bN) {
		ae = -1
		aA = be
		goto v
	}
	z = 1
	goto h
e3:
	ae = bN - 7808
	aA = be
	goto v
V:
	bf = 1
	if base.B2i32(bd <= n+2)&base.B2i32(0 <= bd) != 0 {
		z = bf
		goto h
	}
	switch cI - 226 {
	case 0:
		goto e4
	default:
		z = bf
		goto h
	case 13:
		goto e5
	}
ba:
	ae = gH
	aA = n + 3
	goto v
e5:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if jp != 191 {
		z = bf
		goto h
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if jq&254 != 190 {
		z = bf
		goto h
	}
	gH = -1
	goto ba
e4:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if jo != 128 {
		z = bf
		goto h
	}
	gG = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	if -65 < gG {
		z = bf
		goto h
	}
	gH = gG&255 | 256
	goto ba
e1:
	ae = cJ
	aA = be
	goto v
e2:
	ae = cJ
	aA = be
	goto v
dK:
	gR = L & 896
	if bb == 512 {
		goto e6
	}
	if 383 < uint32(gR) {
		goto e7
	}
	gT = 32
e8:
	r = L&7 | gT
	N = bO
	goto n
e6:
	if 383 < uint32(gR) {
		goto e9
	}
	gS = 32
fa:
	r = L&31 | gS
	N = bO
	goto n
e9:
	gS = 2621472
	goto fa
e7:
	gT = 2097184
	goto e8
eY:
	r = aB&d0 | 2097184
	N = cK
	goto n
eW:
	gV = L
	goto eX
fb:
	P = eh
	H = ei
	goto o
dN:
	P = bP
	H = 2
	goto o
bb:
	if ei == 0 {
		bP = eh
		eb = hi
		goto dM
	}
	goto fb
dX:
	if uint32(O) <= 3071 {
		goto fc
	}
	hh = 0
fd:
	eh = bS
	hi = hc
	ei = hh
	goto bb
dV:
	hg = aE & 65535
	if 4096 <= uint32(hg) {
		goto fe
	}
	if uint32(hg) <= uint32(d) {
		eh = cO
		hi = hb
		ei = 0
		goto bb
	}
	P = cO
	H = aE&458759 | d1
	goto o
dO:
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(c+aC<<1))))
	bQ = jv
	goto aP
dP:
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(c+aC<<1-15616))))
	bQ = jw
	goto aP
dR:
	gZ = 64680
	goto dS
i:
	aE = A
	goto aR
dU:
	jx = *(*int32)(unsafe.Add(a, uint32(c+bg&1023<<1+896)))
	aE = jx
	goto aR
aQ:
	cL = bg&1023 + 448
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == bh {
		ee = cL
		goto bc
	}
	bi = o + 1
	if l5 != 0 {
		goto ff
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(0+o))))
	g0 = base.I32_extend8_s(cM)
	if 0 <= g0 {
		cN = cM
		goto bd
	}
	if uint32((g0+58)&255) < 252 {
		goto W
	}
	if bi == bh {
		goto W
	}
	g1 = int32(*(*int8)(unsafe.Add(a, uint32(o+1))))
	if -65 < g1 {
		goto W
	}
	af = g1&255 + cM<<6 - 12416
	aD = o + 2
w:
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(c+cL<<1))))
	g4 = cL
	g5 = jC
fg:
	ed = int32(uint32(g5)>>9) + g4
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ed<<1))))
	g7 = g6 & 511
	if g7 < af {
		g4 = ed
		g5 = g6
		goto fg
	}
	if af != g7 {
		ee = cL
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	ee = ed
bc:
	ef = 1
	eg = c + ee<<(uint(ef)%32)
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(eg))))
	g8 = int32(uint32(jD) >> 9)
	if g8 == ef {
		A = ef
		goto i
	}
	g9 = 2
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(eg+g9))))
	if g8 == g9 {
		A = ha
		goto i
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(eg+4))))
	A = jE<<16 | ha
	goto i
bd:
	if cN != 0 {
		goto fh
	}
	if 0 <= bh {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = o
	af = -1
	aD = bi
	goto w
ff:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l5+o<<1))))
	if uint32(bR) < 384 {
		cN = bR
		goto bd
	}
	if bR&65472 == 8192 {
		goto fj
	}
	if 65533 < uint32(bR) {
		af = -1
		aD = bi
		goto w
	}
	A = 1
	goto i
fj:
	af = bR - 7808
	aD = bi
	goto w
W:
	bj = 1
	if base.B2i32(bh <= o+2)&base.B2i32(0 <= bh) != 0 {
		A = bj
		goto i
	}
	switch cM - 226 {
	case 0:
		goto fk
	default:
		A = bj
		goto i
	case 13:
		goto fl
	}
be:
	af = g3
	aD = o + 3
	goto w
fl:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if jA != 191 {
		A = bj
		goto i
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if jB&254 != 190 {
		A = bj
		goto i
	}
	g3 = -1
	goto be
fk:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if jz != 128 {
		A = bj
		goto i
	}
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(o+2))))
	if -65 < g2 {
		A = bj
		goto i
	}
	g3 = g2&255 | 256
	goto be
fh:
	af = cN
	aD = bi
	goto w
fi:
	af = cN
	aD = bi
	goto w
dW:
	hd = O & 896
	if bb == 512 {
		goto fm
	}
	if 383 < uint32(hd) {
		goto fn
	}
	hf = 32
fo:
	P = bS
	H = O&7 | hf
	goto o
fm:
	if 383 < uint32(hd) {
		goto fp
	}
	he = 32
fq:
	P = bS
	H = O&31 | he
	goto o
fp:
	he = 2621472
	goto fq
fn:
	hf = 2097184
	goto fo
fe:
	P = cO
	H = aE&d0 | 2097184
	goto o
fc:
	hh = O
	goto fd
aS:
	goto et
dY:
	ej = 0
	if base.B2i32(r == 2) == ej {
		cD = ej
		cE = P
		cF = N
		cG = ej
		goto aL
	}
	goto aS
dZ:
	if l2&1792 == 768 {
		goto fr
	}
	hm = bU
	hn = bT
fs:
	if uint32(hn) < uint32(hm) {
		goto ft
	}
	ho = 1
fu:
	e = ho
	goto a
fr:
	if 3 < uint32(bU) {
		goto fv
	}
	hk = bU
fw:
	if 3 < uint32(bT) {
		goto fx
	}
	hl = bT
fy:
	hm = hk
	hn = hl
	goto fs
fv:
	hk = bU ^ 24
	goto fw
fx:
	hl = bT ^ 24
	goto fy
ft:
	ho = -1
	goto fu
eu:
	e = 0
	goto a
a6:
	e = 0
	goto a
fz:
	aI = es
	I = et
	goto D
ew:
	aI = bV
	I = 2
	goto D
bf:
	if et == 0 {
		bV = es
		ek = hI
		goto ev
	}
	goto fz
eG:
	if 3071 < uint32(aH) {
		goto fA
	}
	hH = aH
fB:
	es = cX
	hI = hF
	et = hH
	goto bf
eE:
	if uint32(bo&65535) <= uint32(d) {
		es = er
		hI = hE
		et = bo & -458760
		goto bf
	}
	aI = er
	I = -67044352
	goto D
ex:
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(c+aF<<1))))
	bW = jG
	goto a0
ey:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(c+aF<<1-15616))))
	bW = jH
	goto a0
eA:
	hs = 64680
	goto eB
j:
	bo = B
	goto a2
eD:
	jI = *(*int32)(unsafe.Add(a, uint32(c+bk&1023<<1+896)))
	bo = jI
	goto a2
a1:
	cU = bk&1023 + 448
	p = *(*int32)(unsafe.Add(a, uint32(el)))
	if p == bl {
		eo = cU
		goto bg
	}
	bm = p + 1
	if l3 != 0 {
		goto fC
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(0+p))))
	ht = base.I32_extend8_s(cV)
	if 0 <= ht {
		cW = cV
		goto bh
	}
	if uint32((ht+58)&255) < 252 {
		goto X
	}
	if bm == bl {
		goto X
	}
	hu = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if -65 < hu {
		goto X
	}
	ag = hu&255 + cV<<6 - 12416
	aG = p + 2
x:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(c+cU<<1))))
	hx = cU
	hy = jN
fD:
	en = int32(uint32(hy)>>9) + hx
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(c+en<<1))))
	hA = hz & 511
	if hA < ag {
		hx = en
		hy = hz
		goto fD
	}
	if ag != hA {
		eo = cU
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = aG
	eo = en
bg:
	ep = 1
	eq = c + eo<<(uint(ep)%32)
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	hB = int32(uint32(jO) >> 9)
	if hB == ep {
		B = ep
		goto j
	}
	hC = 2
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(eq+hC))))
	if hB == hC {
		B = hD
		goto j
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(eq+4))))
	B = jP<<16 | hD
	goto j
bh:
	if cW != 0 {
		goto fE
	}
	if 0 <= bl {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = p
	ag = -1
	aG = bm
	goto x
fC:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l3+p<<1))))
	if uint32(bX) < 384 {
		cW = bX
		goto bh
	}
	if bX&65472 == 8192 {
		goto fG
	}
	if 65533 < uint32(bX) {
		ag = -1
		aG = bm
		goto x
	}
	B = 1
	goto j
fG:
	ag = bX - 7808
	aG = bm
	goto x
X:
	bn = 1
	if base.B2i32(bl <= p+2)&base.B2i32(0 <= bl) != 0 {
		B = bn
		goto j
	}
	switch cV - 226 {
	case 0:
		goto fH
	default:
		B = bn
		goto j
	case 13:
		goto fI
	}
bi:
	ag = hw
	aG = p + 3
	goto x
fI:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if jL != 191 {
		B = bn
		goto j
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if jM&254 != 190 {
		B = bn
		goto j
	}
	hw = -1
	goto bi
fH:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if jK != 128 {
		B = bn
		goto j
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(p+2))))
	if -65 < hv {
		B = bn
		goto j
	}
	hw = hv&255 | 256
	goto bi
fE:
	ag = cW
	aG = bm
	goto x
fF:
	ag = cW
	aG = bm
	goto x
eF:
	if 383 < uint32(aH&896) {
		goto fJ
	}
	hG = 64512
fK:
	aI = cX
	I = hG
	goto D
fJ:
	hG = -67044352
	goto fK
fA:
	hH = aH & 4088
	goto fB
fL:
	ai = eC
	aM = eB
	goto E
eI:
	ai = 2
	aM = bY
	goto E
bj:
	if eC == 0 {
		bY = eB
		eu = h1
		goto eH
	}
	goto fL
eS:
	if 3071 < uint32(aL) {
		goto fM
	}
	h0 = aL
fN:
	eB = c1
	h1 = hY
	eC = h0
	goto bj
eQ:
	if uint32(bt&65535) <= uint32(d) {
		eB = eA
		h1 = hX
		eC = bt & -458760
		goto bj
	}
	ai = -67044352
	aM = eA
	goto E
eJ:
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(c+aJ<<1))))
	bZ = jR
	goto a3
eK:
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(c+aJ<<1-15616))))
	bZ = jS
	goto a3
eM:
	hL = 64680
	goto eN
k:
	bt = C
	goto a5
eP:
	jT = *(*int32)(unsafe.Add(a, uint32(c+bp&1023<<1+896)))
	bt = jT
	goto a5
a4:
	cY = bp&1023 + 448
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == bq {
		ex = cY
		goto bk
	}
	br = q + 1
	if l5 != 0 {
		goto fO
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(0+q))))
	hM = base.I32_extend8_s(cZ)
	if 0 <= hM {
		c0 = cZ
		goto bl
	}
	if uint32((hM+58)&255) < 252 {
		goto Y
	}
	if br == bq {
		goto Y
	}
	hN = int32(*(*int8)(unsafe.Add(a, uint32(q+1))))
	if -65 < hN {
		goto Y
	}
	ah = hN&255 + cZ<<6 - 12416
	aK = q + 2
y:
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(c+cY<<1))))
	hQ = cY
	hR = jY
fP:
	ew = int32(uint32(hR)>>9) + hQ
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(c+ew<<1))))
	hT = hS & 511
	if hT < ah {
		hQ = ew
		hR = hS
		goto fP
	}
	if ah != hT {
		ex = cY
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	ex = ew
bk:
	ey = 1
	ez = c + ex<<(uint(ey)%32)
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	hU = int32(uint32(jZ) >> 9)
	if hU == ey {
		C = ey
		goto k
	}
	hV = 2
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(ez+hV))))
	if hU == hV {
		C = hW
		goto k
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(ez+4))))
	C = j0<<16 | hW
	goto k
bl:
	if c0 != 0 {
		goto fQ
	}
	if 0 <= bq {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = q
	ah = -1
	aK = br
	goto y
fO:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l5+q<<1))))
	if uint32(b0) < 384 {
		c0 = b0
		goto bl
	}
	if b0&65472 == 8192 {
		goto fS
	}
	if 65533 < uint32(b0) {
		ah = -1
		aK = br
		goto y
	}
	C = 1
	goto k
fS:
	ah = b0 - 7808
	aK = br
	goto y
Y:
	bs = 1
	if base.B2i32(bq <= q+2)&base.B2i32(0 <= bq) != 0 {
		C = bs
		goto k
	}
	switch cZ - 226 {
	case 0:
		goto fT
	default:
		C = bs
		goto k
	case 13:
		goto fU
	}
bm:
	ah = hP
	aK = q + 3
	goto y
fU:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if jW != 191 {
		C = bs
		goto k
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if jX&254 != 190 {
		C = bs
		goto k
	}
	hP = -1
	goto bm
fT:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if jV != 128 {
		C = bs
		goto k
	}
	hO = int32(*(*int8)(unsafe.Add(a, uint32(q+2))))
	if -65 < hO {
		C = bs
		goto k
	}
	hP = hO&255 | 256
	goto bm
fQ:
	ah = c0
	aK = br
	goto y
fR:
	ah = c0
	aK = br
	goto y
eR:
	if 383 < uint32(aL&896) {
		goto fV
	}
	hZ = 64512
fW:
	ai = hZ
	aM = c1
	goto E
fV:
	hZ = -67044352
	goto fW
fM:
	h0 = aL & 4088
	goto fN
eT:
	c2 = 0
	if base.B2i32(I == 2) == c2 {
		cQ = aI
		cR = c2
		cS = aM
		cT = c2
		goto aZ
	}
	e = c2
	goto a
eU:
	if uint32(h3) < uint32(h4) {
		goto fX
	}
	h5 = 1
fY:
	e = h5
	goto a
fX:
	h5 = -1
	goto fY
	goto a6
}
func Fn24694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	Fn24697(m, l0, n, l1, g, l3, 10)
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
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[65]))))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+hy<<1)+uint32(_consts[66]))))
	ai = o&31 + hz<<2
h:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[66]))))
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
	hp = Fn26753(m, l1, G, aG, b6)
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
	cE = Fn23722(m, 25706776, 23939704)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if cG != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, _consts[68]))
	if aO == 0 {
		goto aE
	}
	aQ = aO
aF:
	aR = *(*int32)(unsafe.Add(a, _consts[69]))
	if aR == 32 {
		goto aG
	}
	aS = aQ
	al = aR
aH:
	*(*int32)(unsafe.Add(a, _consts[69])) = al + 1
	aT = aS + al<<2
	*(*int32)(unsafe.Add(a, uint32(aT+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(aT+4))) = 16912
n:
	cJ = 1
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(cJ)
	goto E
a:
	return
aE:
	aP = 25711612
	*(*int32)(unsafe.Add(a, _consts[68])) = aP
	aQ = aP
	goto aF
aG:
	W = Fn28046(m, 260, 1)
	a = m.M
	if W == 0 {
		goto n
	}
	cH = 25711600
	cI = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(W))) = cI
	*(*int32)(unsafe.Add(a, _consts[68])) = W
	aS = W
	al = 0
	goto aH
F:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[70]))))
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
	cL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[71])))
	cM = Fn22890(m, l8, cL, l9)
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
	S = Fn24678(m, ak, l9)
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
	ag = Fn22890(m, l8, 11, l9)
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
	gV = Fn22890(m, l8, 11, l9)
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
	g3 = Fn22890(m, l8, 9, l9)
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
	g7 = Fn26753(m, l1, ay, az, bZ)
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
	Fn24697(m, l0, n, l1, af+1, l3, 10)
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
	Fn24697(m, l0, n, l1, ae+1, l3, 10)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	if bE == bF {
		goto ba
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bE
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(e0)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 128
bb:
	j = *(*int32)(unsafe.Add(a, uint32(l8)+136))
	k = Fn22885(m, l8, l9)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn26561(m, 25706844)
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
	bI = Fn24805(m, ak, l9)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = bI
	e = bI
q:
	e5 = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn27846(m, e5)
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
	Fn24697(m, l0, n, l1, g, l3, 10)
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
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 24309316
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	av = Fn24660(m, eM, d - -64)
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
	eP = Fn26753(m, l1, av, bA, bC)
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
	eR = Fn26714(m, d - -64)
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
	Fn24698(m, l1, g, eI, eJ)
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
	ab = Fn22890(m, l8, 7, l9)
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
	Fn24698(m, l1, ab, ez, eA)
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
	Fn24698(m, l1, J, ek, el)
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
	d8 = Fn22890(m, l8, 7, l9)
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
	Fn24697(m, l0, n, l1, g, at, 10)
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
	Fn24697(m, l0, n, l1, 0, l3-3, 10)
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
	Fn24697(m, l0, n, l1, g, l3, 10)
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
	di = *(*int32)(unsafe.Add(a, _consts[73]))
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
	dp = Fn22890(m, l8, 22, l9)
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
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 24309316
	Fn24697(m, l0, n, d - -64, u+1, l3, 10)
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
	Fn24699(m, l1, bt, d - -64, 1, bu, l9)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = Fn26714(m, d - -64)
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
	c8 = 25706776
	an = int32(*(*int16)(unsafe.Add(a, uint32(am)+4)))
	a9 = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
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
	da = *(*int32)(unsafe.Add(a, _consts[75]))
	ao = base.I32_extend16_s(a9)
	if ao&2 != 0 {
		goto b3
	}
	bc = da
b4:
	db = *(*int32)(unsafe.Add(a, _consts[76]))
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
	dc = Fn26728(m, am, ba, bb, bc, I&(I>>31), be)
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
	Fn24697(m, l0, n, l1, ap, l3, 10)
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
	Fn24698(m, l1, g-1, a6, a7)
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
	cV = *(*int32)(unsafe.Add(a, _consts[77]))
	if a4 != cV {
		goto cl
	}
cm:
	Fn24697(m, l0, n, l1, g, 1, 9)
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
	Fn24698(m, l1, g, c4, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	b = H
	c = 8
	goto b
cl:
	cW = *(*int32)(unsafe.Add(a, _consts[78]))
	if a4 != cW {
		goto cn
	}
	goto cm
co:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Fn24698(m, l1, g, c1, c2)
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
	Fn24698(m, l1, g, cY, cZ)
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
	bc = 25706782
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
	Fn24697(m, l0, n, l1, ap, bh, bh)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	b = Y
	c = 0
	goto b
bR:
	dj = Fn22890(m, l8, 1, l9)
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
	dl = Fn22890(m, l8, 1, l9)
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
	Fn24699(m, l1, u, dL, dM, bs, l9)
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
	Fn24699(m, l1, u, dD, dE, bq, l9)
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
	Fn24699(m, l1, u, dv, dw, bo, l9)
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
	Fn24699(m, l1, u, dr, ds, bn, l9)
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
	Fn24699(m, l1, u, dz, dA, bp, l9)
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
	Fn24699(m, l1, u, dH, dI, br, l9)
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
	Fn24697(m, l0, n, l1, dY+1, l3, 10)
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
	Fn24697(m, l0, n, l1, bw, at, 10)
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
	Fn24697(m, l0, n, l1, g, l3, 10)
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
	Fn24698(m, l1, J, eh, ei)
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
	Fn24698(m, l1, J, ee, ef)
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
	Fn24698(m, l1, J, eb, ec)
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
	Fn24697(m, l0, n, l1, g, 1, 10)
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
	Fn24698(m, l1, ab, ew, ex)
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
	Fn24698(m, l1, ab, et, eu)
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
	Fn24698(m, l1, ab, eq, er)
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
	Fn24698(m, l1, g, eF, eG)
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
	Fn24698(m, l1, g, eC, eD)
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
	Fn24697(m, l0, n, l1, eV+1, l3, 10)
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
	gx = Fn26753(m, l1, d, bN, bP)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = Fn26714(m, d)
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
	Fn24698(m, l1, ae, gB, gC)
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
	Fn24698(m, l1, ae, gH, gI)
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
	Fn24698(m, l1, ae, gE, gF)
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
	Fn24698(m, l1, af, gL, gM)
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
	Fn24698(m, l1, af, gR, gS)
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
	Fn24698(m, l1, af, gO, gP)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	b = P
	c = O
	goto b
aS:
	gY = Fn22890(m, l8, 12, l9)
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
	g1 = Fn22890(m, l8, 13, l9)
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
	hd = Fn22890(m, l8, 12, l9)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	aC = base.B2i32(hd == 0)
	goto aP
aQ:
	hg = Fn22890(m, l8, 13, l9)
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
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[66]))))
	ai = o&31 + hw<<2
	goto h
ap:
	if uint32(o) < 56320 {
		goto de
	}
	ci = 0
df:
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+ci)+uint32(_consts[66]))))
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
	U = Fn26710(m, d - -64, l1, b)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	Fn26775(m, U, aj, ak, 768)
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
	hL = Fn26751(m, l1, b, cm-b, U, cn, cp)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	if aj != 0 {
		goto dk
	}
dl:
	hQ = Fn26714(m, U)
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
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[70]))))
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
func Fn25813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 24309316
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
	Fn26706(m, b+336, 0, b+328, l3-l2)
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
	e = Fn26968(m, dP+bZ<<1, dS)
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
	ic = Fn27095(m, o, ay+1, l6)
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
	lG = Fn26714(m, b+336)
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
	Fn26986(m, l1, bC)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lK = Fn26984(m, l1)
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
	c0 = Fn25472(m, 20)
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
	lL = Fn26984(m, l1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	bD = base.I32_wrap_i64(lL)
	goto aR
E:
	lM = Fn26985(m, l1)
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
	gX = Fn27095(m, L, aT+1, l6)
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
	bE = Fn27087(m, c0, l6)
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
	lN = Fn26985(m, l1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = Fn26982(m, l1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = Fn26725(m, b+336, gJ)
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
	lO = Fn26985(m, l1)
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
	gP = Fn27095(m, aR, at+1, l6)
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
	Fn26994(m, b+24)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	c = Fn27088(m, b+4, b5, l6)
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
	jY = Fn27095(m, c, bi+fq, l6)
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
	k2 = Fn27095(m, c, bx+1, l6)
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
	ln = Fn26989(m, l1, base.I64_extend_i32_s(l3))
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
	lt = Fn27089(m, c)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = Fn27089(m, u)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	lx = Fn27089(m, P)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = Fn27089(m, f)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = Fn27089(m, d)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	as = aQ
	goto m
u:
	jQ = Fn26714(m, b+24)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24309316
	da = Fn25472(m, 20)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if da == 0 {
		goto br
	}
	k = Fn27087(m, da, l6)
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
	dc = 24309316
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
	Fn24248(m, k, aY, l6)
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
	hR = Fn26722(m, b+336, b+24)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = Fn26714(m, b+200)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = Fn26714(m, b+264)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = Fn26714(m, b+24)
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
	he = Fn26725(m, b+264, dl)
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
	hw = Fn26753(m, b+24, b+200, dF, dH)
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
	hD = Fn27095(m, k, av+1, l6)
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
	d = Fn27088(m, b+200, b5, l6)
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
	ip = Fn27095(m, d, a2+1, l6)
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
	f = Fn27088(m, b+180, b5, l6)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if 0 <= e {
		goto co
	}
cp:
	P = Fn27088(m, b+160, e, l6)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	Fn27091(m, P, e)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	u = Fn27088(m, b+140, e, l6)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	Fn27091(m, u, e)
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
	ek = Fn26996(m, ei, b+336, l6)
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
	Fn26986(m, b+24, base.I64_extend_i32_s(h))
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
	i2 = Fn26618(m, l0+156, er)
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
	b0 = Fn25472(m, 20)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if b0 != 0 {
		goto dn
	}
do:
	Fn22876(m, b+332, b0, l6)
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
	h3 = Fn27087(m, b0, l6)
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
	iv = Fn27095(m, d, a3+1, l6)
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
	iC = Fn27095(m, f, a4+1, l6)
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
	jC = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[79])))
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
	j4 = Fn27095(m, c, bj+1, l6)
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
	kq = Fn26703(m, b+264, 0, am+12, cB)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = kr
	m.G0 = am + 16
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	kt = Fn26455(m, ks, b+264)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	if kt == 0 {
		goto ew
	}
	kN = Fn26714(m, b+264)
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
	kS = Fn27095(m, c, bw+1, l6)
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
	kD = Fn26714(m, b+264)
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
	kI = Fn27095(m, c, bt+1, l6)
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
	kF = Fn26714(m, b+264)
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
	li = Fn27095(m, l4, bA+1, l6)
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
	ld = Fn26989(m, l1, base.I64_extend_i32_u(l2-1))
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = Fn26618(m, l0+460, ld)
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
	lr = Fn26618(m, l0+308, ln)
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
