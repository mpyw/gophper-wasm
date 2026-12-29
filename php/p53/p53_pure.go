//go:build !arm64 && !amd64

package p53

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p52"
	"unsafe"
)

func Fn1783(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1751(m, l0, 9256084, b)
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
	k = Fn1726(m, l0, l1, g)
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
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	ho = Fn27967(m, hn, 9207719, b+48)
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
	hX = Fn1724(m, l1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hX
	hZ = *(*int32)(unsafe.Add(a, _consts[0]))
	h0 = Fn27967(m, hZ, 9304063, b+32)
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
	hh = *(*int32)(unsafe.Add(a, _consts[0]))
	hi = Fn27978(m, 9308987, 26, 1, hh)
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
	h = Fn1720(m, r, fJ, dq)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dr = Fn647(m, h)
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
	p = Fn9490(m, af&-8+24)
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
	Fn651(m, dr, p, b+368, b+352, bU, 256, bU)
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
	Fn9443(m, p)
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
	Fn11805(m, b+352)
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
	Fn28045(m, h)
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
	ff = Fn1797(m, r, o, fn, 128, fo)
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
	Fn1751(m, l0, 9268903, b+336)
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
	Fn1751(m, l0, 9268818, b+320)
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
	cF = Fn1797(m, r, ae+s, i, aT, fH)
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
	fq = Fn28008(m, s, base.I32_extend8_s(bw), K)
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
	ac = Fn28008(m, bE, base.I32_extend8_s(bw), cZ+c0-bE)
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
	Fn9443(m, h)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	e = aU
	goto b
bl:
	Fn28045(m, h)
	a = m.M
	e = aU
	goto b
ar:
	base.MemoryCopy(m, dv, fP, af)
	goto as
at:
	Fn28045(m, p)
	a = m.M
	goto n
o:
	Fn11805(m, b+352)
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
	Fn9443(m, h)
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
	Fn9443(m, h)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	e = -1
	goto b
au:
	Fn11805(m, b+352)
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
	Fn9443(m, h)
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
	Fn28045(m, h)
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
	gF = Fn9116(m, c+144, ex, 8422389, c+ex)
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
	cc = Fn28022(m, ey)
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
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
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
	q = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[1])))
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
	gE = Fn28022(m, bb)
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
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8627680
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 144
	gI = *(*int32)(unsafe.Add(a, _consts[0]))
	gJ = Fn27967(m, gI, 9309923, c+112)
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
	hf = Fn28022(m, bp)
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
	g8 = Fn28015(m, c+144, ci)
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
	g0 = Fn9116(m, c+144, 128, 9026497, c - -64)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	goto x
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I
	gM = Fn9116(m, c+144, 128, 8558284, c+48)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto x
cb:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g2
	g3 = Fn9116(m, c+144+bg, cg, 8421951, c+32)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8627680
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 144
	g6 = Fn27967(m, eG, 9311510, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8627680
	ha = Fn27967(m, eG, 9304310, c)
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
	Fn1751(m, l0, 9268866, b+16)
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
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	hU = Fn27967(m, hT, 8961819, b+288)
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
	hP = *(*int32)(unsafe.Add(a, _consts[0]))
	hQ = Fn27967(m, hP, 8961790, b+256)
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
	hL = *(*int32)(unsafe.Add(a, _consts[0]))
	hM = Fn27967(m, hL, 8961773, b+192)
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
	hD = *(*int32)(unsafe.Add(a, _consts[0]))
	hE = Fn27967(m, hD, 8961756, b+128)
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
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	hw = Fn27967(m, hv, 8961662, b+96)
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
	hr = *(*int32)(unsafe.Add(a, _consts[0]))
	hs = Fn27967(m, hr, 8961680, b - -64)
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
	hA = *(*int32)(unsafe.Add(a, _consts[0]))
	hB = Fn27967(m, hA, 8961645, b+160)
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
	hI = *(*int32)(unsafe.Add(a, _consts[0]))
	hJ = Fn27967(m, hI, 8961698, b+224)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	j = cA
	goto d
}
func Fn2296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ih, b, bR, c, C, bb, bS, bT, bc, bd, bU, ii, q, bV, be, bW int32
	var aa, n, k, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, bf, b8 int32
	var b9, bg, o, l, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, bh, p int32
	var ij, r, ck, cl, cm, e, h, ik, cn, bi, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, il, im, in, io, ip, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var d, bj, bk, bl, bm, bn, bo, bp, bq, iq, ir, is, it, iu, iv, iw int64
	var ix, br, bs, bt, bu, bv, bw, bx, by, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, iy, c0, s, t, c1, iz, c2, c3, c4, c5, iA, c6, c7 int64
	var iB, c8, c9, da, db, iC, dc, dd, iD, de, df, dg, dh, iE, di, dj int64
	var iF, dk, dl, bz, bA, bB, bC, bD, bE, bF, bG, u, v, dm, dn, do int64
	var dp, dq, dr, ds, dt, bH, bI, bJ, bK, bL, bM, bN, bO, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, iG, dE, w, x, dF, iH, dG, dH, dI int64
	var dJ, iI, dK, dL, iJ, dM, dN, dO, dP, iK, dQ, dR, iL, dS, dT, dU int64
	var dV, iM, dW, dX, iN, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, iO, iP, iQ, iR, iS, iT, eg, eh, ei int64
	var ej, ek, el, iU, em, en, iV, eo, D, y, ad, ep, iW, iX, eq, ae int64
	var er, es, et, eu, ev, ew, ex, iY, ey, E, z, af, ez, iZ, eA, ag int64
	var eB, eC, eD, eE, eF, eG, eH, i0, eI, F, A, ah, eJ, i1, eK, ai int64
	var eL, eM, eN, eO, eP, eQ, eR, i2, eS, G, B, aj, eT, i3, eU, ak int64
	var eV, eW, eX, eY, eZ, e0, e1, i4, i5, i6, i7, e2, e3, f, i8, ab int64
	var e4, i9, i, H, e5, e6, al, e7, e8, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, ja, fj, fk, jb, jc, fl, bP, fm, fn, fo, jd, je, jf int64
	var fp, fq, fr, fs, ft, fu, am, jg, an, fv, jh, ao, I, fw, fx, ap int64
	var fy, fz, fA, fB, fC, ji, aq, fD, jj, ar, J, fE, fF, as, fG, fH int64
	var fI, fJ, fK, jk, jl, fL, jm, at, fM, jn, au, K, fN, fO, av, fP int64
	var fQ, fR, fS, fT, jo, aw, fU, jp, ax, L, fV, fW, ay, fX, fY, fZ int64
	var f0, f1, jq, jr, f2, js, az, f3, jt, aA, N, f4, f5, aB, f6, f7 int64
	var f8, f9, ga, ju, aC, gb, jv, aD, O, gc, gd, aE, ge, gf, gg, gh int64
	var gi, jw, jx, gj, jy, aF, gk, jz, aG, P, gl, gm, aH, gn, gp, gq int64
	var gr, gs, jA, aI, gt, jB, aJ, Q, gu, gv, aK, gw, gx, gy, gz, gA int64
	var jC, jD, gB, gC, jE, jF, jG, jH, ac, gD, jI, jJ, jK, j, R, gE int64
	var gF, aL, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, jL, gS int64
	var gT, jM, jN, jO, jP, bQ, gU, gV, gW, gX, gY, jQ, jR, gZ, g0, g1 int64
	var aM, jS, jT, aN, g2, jU, jV, aO, S, g3, g4, aP, g5, g6, g7, g8 int64
	var g9, jW, jX, aQ, ha, jY, jZ, aR, T, hb, hc, aS, hd, he, hf, hg int64
	var hh, j0, j1, hi, j2, j3, aT, hj, j4, j5, aU, U, hk, hl, aV, hm int64
	var hn, ho, hp, hq, j6, j7, aW, hr, j8, j9, aX, V, hs, ht, aY, hu int64
	var hv, hw, hx, hy, ka, kb, hz, kc, kd, aZ, hA, ke, kf, a0, W, hB int64
	var hC, a1, hD, hE, hF, hG, hH, kg, kh, a2, hI, ki, kj, a3, X, hJ int64
	var hK, a4, hL, hM, hN, hO, hP, kk, kl, hQ, km, kn, a5, hR, ko, kp int64
	var a6, Y, hS, hT, a7, hU, hV, hW, hX, hY, kq, kr, a8, hZ, ks, kt int64
	var a9, Z, h0, h1, ba, h2, h3, h4, h5, h6, ku, kv, h7, h8, kw, g int64
	var h9, ia, ib, ic, id, ie, ig int64
	ih = m.G0
	b = ih - 416
	m.G0 = b
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if bR != 0 {
		c = bR
	} else {
		c = l1 - -64
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(d) {
		bj = *(*int64)(unsafe.Add(a, uint32(l1)+56))
		bk = *(*int64)(unsafe.Add(a, uint32(l1)+48))
		bl = *(*int64)(unsafe.Add(a, uint32(l1)+40))
		bm = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		bn = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		bo = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		bq = *(*int64)(unsafe.Add(a, uint32(l1)))
		C = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if 64 <= uint32(C) {
			bb = l1 + 256
			bS = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			bT = c + bS<<3
			bc = int32(uint32(C-1) >> 6)
			bd = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			bU = bd - bS
			if uint32(bc) < uint32(bU) {
				b8 = bT
				bH = bj
				bI = bk
				bJ = bl
				bK = bm
				bL = bn
				bM = bo
				bN = bp
				b9 = bb
				bO = bq
				bg = bc
			} else {
				ii = *(*int32)(unsafe.Add(a, uint32(l1)+540))
				q = c + ii
				iq = *(*int64)(unsafe.Add(a, uint32(q)+56))
				ir = *(*int64)(unsafe.Add(a, uint32(q)+48))
				is = *(*int64)(unsafe.Add(a, uint32(q)+40))
				it = *(*int64)(unsafe.Add(a, uint32(q)+32))
				iu = *(*int64)(unsafe.Add(a, uint32(q)+24))
				iv = *(*int64)(unsafe.Add(a, uint32(q)+16))
				iw = *(*int64)(unsafe.Add(a, uint32(q)+8))
				ix = *(*int64)(unsafe.Add(a, uint32(q)))
				bV = bT
				br = bj
				bs = bk
				bt = bl
				bu = bm
				bv = bn
				bw = bo
				bx = bp
				be = bb
				by = bq
				bW = bc
				aa = bU
				for {
					if aa != 0 {
						n = bV
						cQ = br
						k = be
						cR = bs
						cS = bt
						cT = bu
						cU = bv
						cV = bw
						cW = bx
						bX = aa
						cX = by
						for {
							bY = 48
							cY = *(*int64)(unsafe.Add(a, uint32(k+bY)))
							bZ = 56
							cZ = *(*int64)(unsafe.Add(a, uint32(k+bZ)))
							iy = *(*int64)(unsafe.Add(a, uint32(n+bZ)))
							c0 = cZ ^ iy
							s = 4294967295
							t = 32
							c1 = cY + cQ + c0&s*int64(uint64(c0)>>(uint(t)%64))
							iz = *(*int64)(unsafe.Add(a, uint32(n+bY)))
							c2 = iz ^ cY
							c3 = cR + cZ + c2&s*int64(uint64(c2)>>(uint(t)%64))
							b0 = 32
							c4 = *(*int64)(unsafe.Add(a, uint32(k+b0)))
							b1 = 40
							c5 = *(*int64)(unsafe.Add(a, uint32(k+b1)))
							iA = *(*int64)(unsafe.Add(a, uint32(n+b1)))
							c6 = c5 ^ iA
							c7 = c4 + cS + c6&s*int64(uint64(c6)>>(uint(t)%64))
							iB = *(*int64)(unsafe.Add(a, uint32(n+b0)))
							c8 = iB ^ c4
							c9 = cT + c5 + c8&s*int64(uint64(c8)>>(uint(t)%64))
							b2 = 16
							da = *(*int64)(unsafe.Add(a, uint32(k+b2)))
							b3 = 24
							db = *(*int64)(unsafe.Add(a, uint32(k+b3)))
							iC = *(*int64)(unsafe.Add(a, uint32(n+b3)))
							dc = db ^ iC
							dd = da + cU + dc&s*int64(uint64(dc)>>(uint(t)%64))
							iD = *(*int64)(unsafe.Add(a, uint32(n+b2)))
							de = iD ^ da
							df = cV + db + de&s*int64(uint64(de)>>(uint(t)%64))
							dg = *(*int64)(unsafe.Add(a, uint32(k)))
							b4 = 8
							dh = *(*int64)(unsafe.Add(a, uint32(k+b4)))
							b5 = n + b4
							iE = *(*int64)(unsafe.Add(a, uint32(b5)))
							di = dh ^ iE
							dj = dg + cW + di&s*int64(uint64(di)>>(uint(t)%64))
							iF = *(*int64)(unsafe.Add(a, uint32(n)))
							dk = iF ^ dg
							dl = dh + cX + dk&s*int64(uint64(dk)>>(uint(t)%64))
							b6 = bX - 1
							if b6 != 0 {
								n = b5
								cQ = c1
								k = k - -64
								cR = c3
								cS = c7
								cT = c9
								cU = dd
								cV = df
								cW = dj
								bX = b6
								cX = dl
								continue
							}
							break
							break
						}
						bz = c1
						bA = c3
						bB = c7
						bC = c9
						bD = dd
						bE = df
						bF = dj
						bG = dl
					} else {
						bz = br
						bA = bs
						bB = bt
						bC = bu
						bD = bv
						bE = bw
						bF = bx
						bG = by
					}
					b7 = be + aa<<6
					u = 47
					v = 2654435761
					dm = (iq ^ int64(uint64(bz)>>(uint(u)%64)) ^ bz) * v
					dn = (ir ^ int64(uint64(bA)>>(uint(u)%64)) ^ bA) * v
					do = (is ^ int64(uint64(bB)>>(uint(u)%64)) ^ bB) * v
					dp = (it ^ int64(uint64(bC)>>(uint(u)%64)) ^ bC) * v
					dq = (iu ^ int64(uint64(bD)>>(uint(u)%64)) ^ bD) * v
					dr = (iv ^ int64(uint64(bE)>>(uint(u)%64)) ^ bE) * v
					ds = (iw ^ int64(uint64(bF)>>(uint(u)%64)) ^ bF) * v
					dt = (ix ^ int64(uint64(bG)>>(uint(u)%64)) ^ bG) * v
					bf = bW - aa
					if uint32(bd) <= uint32(bf) {
						bV = c
						br = dm
						bs = dn
						bt = do
						bu = dp
						bv = dq
						bw = dr
						bx = ds
						be = b7
						by = dt
						bW = bf
						aa = bd
						continue
					}
					break
					break
				}
				b8 = c
				bH = dm
				bI = dn
				bJ = do
				bK = dp
				bL = dq
				bM = dr
				bN = ds
				b9 = b7
				bO = dt
				bg = bf
			}
			if bg != 0 {
				o = b8
				du = bH
				dv = bI
				dw = bJ
				dx = bK
				dy = bL
				dz = bM
				dA = bN
				l = b9
				dB = bO
				ca = bg
				for {
					cb = 48
					dC = *(*int64)(unsafe.Add(a, uint32(l+cb)))
					cc = 56
					dD = *(*int64)(unsafe.Add(a, uint32(l+cc)))
					iG = *(*int64)(unsafe.Add(a, uint32(o+cc)))
					dE = dD ^ iG
					w = 4294967295
					x = 32
					dF = dC + du + dE&w*int64(uint64(dE)>>(uint(x)%64))
					iH = *(*int64)(unsafe.Add(a, uint32(o+cb)))
					dG = iH ^ dC
					dH = dv + dD + dG&w*int64(uint64(dG)>>(uint(x)%64))
					cd = 32
					dI = *(*int64)(unsafe.Add(a, uint32(l+cd)))
					ce = 40
					dJ = *(*int64)(unsafe.Add(a, uint32(l+ce)))
					iI = *(*int64)(unsafe.Add(a, uint32(o+ce)))
					dK = dJ ^ iI
					dL = dI + dw + dK&w*int64(uint64(dK)>>(uint(x)%64))
					iJ = *(*int64)(unsafe.Add(a, uint32(o+cd)))
					dM = iJ ^ dI
					dN = dx + dJ + dM&w*int64(uint64(dM)>>(uint(x)%64))
					cf = 16
					dO = *(*int64)(unsafe.Add(a, uint32(l+cf)))
					cg = 24
					dP = *(*int64)(unsafe.Add(a, uint32(l+cg)))
					iK = *(*int64)(unsafe.Add(a, uint32(o+cg)))
					dQ = dP ^ iK
					dR = dO + dy + dQ&w*int64(uint64(dQ)>>(uint(x)%64))
					iL = *(*int64)(unsafe.Add(a, uint32(o+cf)))
					dS = iL ^ dO
					dT = dz + dP + dS&w*int64(uint64(dS)>>(uint(x)%64))
					dU = *(*int64)(unsafe.Add(a, uint32(l)))
					ch = 8
					dV = *(*int64)(unsafe.Add(a, uint32(l+ch)))
					ci = o + ch
					iM = *(*int64)(unsafe.Add(a, uint32(ci)))
					dW = dV ^ iM
					dX = dU + dA + dW&w*int64(uint64(dW)>>(uint(x)%64))
					iN = *(*int64)(unsafe.Add(a, uint32(o)))
					dY = iN ^ dU
					dZ = dV + dB + dY&w*int64(uint64(dY)>>(uint(x)%64))
					cj = ca - 1
					if cj != 0 {
						o = ci
						du = dF
						dv = dH
						dw = dL
						dx = dN
						dy = dR
						dz = dT
						dA = dX
						l = l - -64
						dB = dZ
						ca = cj
						continue
					}
					break
					break
				}
				d0 = dF
				d1 = dH
				d2 = dL
				d3 = dN
				d4 = dR
				d5 = dT
				d6 = dX
				d7 = dZ
			} else {
				d0 = bH
				d1 = bI
				d2 = bJ
				d3 = bK
				d4 = bL
				d5 = bM
				d6 = bN
				d7 = bO
			}
			d8 = d0
			d9 = d1
			ea = d2
			eb = d3
			ec = d4
			ed = d5
			ee = d6
			ef = d7
			p = C + bb + -64
		} else {
			bh = 64 - C
			if bh != 0 {
				base.MemoryCopy(m, b+352, l1+C+448, bh)
			} else {
			}
			if C != 0 {
				base.MemoryCopy(m, b+352+bh, l1+256, C)
			} else {
			}
			d8 = bj
			d9 = bk
			ea = bl
			eb = bm
			ec = bn
			ed = bo
			ee = bp
			ef = bq
			p = b + 352
		}
		ij = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		r = c + ij
		iO = *(*int64)(unsafe.Add(a, uint32(r)+49))
		iP = *(*int64)(unsafe.Add(a, uint32(r)+41))
		iQ = *(*int64)(unsafe.Add(a, uint32(r)+33))
		iR = *(*int64)(unsafe.Add(a, uint32(r)+25))
		iS = *(*int64)(unsafe.Add(a, uint32(r)+17))
		iT = *(*int64)(unsafe.Add(a, uint32(r)+9))
		eg = *(*int64)(unsafe.Add(a, uint32(p)+56))
		eh = *(*int64)(unsafe.Add(a, uint32(p)+48))
		ei = *(*int64)(unsafe.Add(a, uint32(p)+40))
		ej = *(*int64)(unsafe.Add(a, uint32(p)+32))
		ek = *(*int64)(unsafe.Add(a, uint32(p)+24))
		el = *(*int64)(unsafe.Add(a, uint32(p)+16))
		ck = b + 48
		iU = *(*int64)(unsafe.Add(a, uint32(c)+19))
		em = *(*int64)(unsafe.Add(a, uint32(p)))
		en = *(*int64)(unsafe.Add(a, uint32(p)+8))
		iV = *(*int64)(unsafe.Add(a, uint32(r)+1))
		eo = en ^ iV
		D = 4294967295
		y = 32
		ad = iU ^ (em + ee + eo&D*int64(uint64(eo)>>(uint(y)%64)))
		ep = 0
		iW = *(*int64)(unsafe.Add(a, uint32(c)+11))
		iX = *(*int64)(unsafe.Add(a, uint32(r-7)))
		eq = iX ^ em
		ae = iW ^ (en + ef + eq&D*int64(uint64(eq)>>(uint(y)%64)))
		er = int64(uint64(ae) >> (uint(y) % 64))
		es = int64(uint64(ad) >> (uint(y) % 64))
		et = ae & D
		eu = ad & D
		ev = et * eu
		ew = int64(uint64(ev)>>(uint(y)%64)) + et*es
		ex = eu*er + ew&D
		*(*int64)(unsafe.Add(a, uint32(ck)+8)) = ad*ep + ep*ae + er*es + int64(uint64(ew)>>(uint(y)%64)) + int64(uint64(ex)>>(uint(y)%64))
		*(*int64)(unsafe.Add(a, uint32(ck))) = ev&D | ex<<(uint(y)%64)
		cl = b + 32
		iY = *(*int64)(unsafe.Add(a, uint32(c)+35))
		ey = ek ^ iS
		E = 4294967295
		z = 32
		af = iY ^ (ec + el + ey&E*int64(uint64(ey)>>(uint(z)%64)))
		ez = 0
		iZ = *(*int64)(unsafe.Add(a, uint32(c)+27))
		eA = el ^ iT
		ag = iZ ^ (ed + ek + eA&E*int64(uint64(eA)>>(uint(z)%64)))
		eB = int64(uint64(ag) >> (uint(z) % 64))
		eC = int64(uint64(af) >> (uint(z) % 64))
		eD = ag & E
		eE = af & E
		eF = eD * eE
		eG = int64(uint64(eF)>>(uint(z)%64)) + eD*eC
		eH = eE*eB + eG&E
		*(*int64)(unsafe.Add(a, uint32(cl)+8)) = af*ez + ez*ag + eB*eC + int64(uint64(eG)>>(uint(z)%64)) + int64(uint64(eH)>>(uint(z)%64))
		*(*int64)(unsafe.Add(a, uint32(cl))) = eF&E | eH<<(uint(z)%64)
		cm = b + 16
		i0 = *(*int64)(unsafe.Add(a, uint32(c)+51))
		eI = ei ^ iQ
		F = 4294967295
		A = 32
		ah = i0 ^ (ea + ej + eI&F*int64(uint64(eI)>>(uint(A)%64)))
		eJ = 0
		i1 = *(*int64)(unsafe.Add(a, uint32(c)+43))
		eK = ej ^ iR
		ai = i1 ^ (eb + ei + eK&F*int64(uint64(eK)>>(uint(A)%64)))
		eL = int64(uint64(ai) >> (uint(A) % 64))
		eM = int64(uint64(ah) >> (uint(A) % 64))
		eN = ai & F
		eO = ah & F
		eP = eN * eO
		eQ = int64(uint64(eP)>>(uint(A)%64)) + eN*eM
		eR = eO*eL + eQ&F
		*(*int64)(unsafe.Add(a, uint32(cm)+8)) = ah*eJ + eJ*ai + eL*eM + int64(uint64(eQ)>>(uint(A)%64)) + int64(uint64(eR)>>(uint(A)%64))
		*(*int64)(unsafe.Add(a, uint32(cm))) = eP&F | eR<<(uint(A)%64)
		i2 = *(*int64)(unsafe.Add(a, uint32(c)+67))
		eS = eg ^ iO
		G = 4294967295
		B = 32
		aj = i2 ^ (d8 + eh + eS&G*int64(uint64(eS)>>(uint(B)%64)))
		eT = 0
		i3 = *(*int64)(unsafe.Add(a, uint32(c)+59))
		eU = eh ^ iP
		ak = i3 ^ (d9 + eg + eU&G*int64(uint64(eU)>>(uint(B)%64)))
		eV = int64(uint64(ak) >> (uint(B) % 64))
		eW = int64(uint64(aj) >> (uint(B) % 64))
		eX = ak & G
		eY = aj & G
		eZ = eX * eY
		e0 = int64(uint64(eZ)>>(uint(B)%64)) + eX*eW
		e1 = eY*eV + e0&G
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj*eT + eT*ak + eV*eW + int64(uint64(e0)>>(uint(B)%64)) + int64(uint64(e1)>>(uint(B)%64))
		*(*int64)(unsafe.Add(a, uint32(b))) = eZ&G | e1<<(uint(B)%64)
		i4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
		i5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
		i6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
		i7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
		e2 = d*-7046029288634856825 + (i4 ^ ae*ad) + (i5 ^ af*ag) + (i6 ^ ah*ai) + (i7 ^ aj*ak)
		e3 = (int64(uint64(e2)>>37) ^ e2) * 1609587791953885689
		g = int64(uint64(e3)>>32) ^ e3
	} else {
		e = l1 + 256
		h = base.I32_wrap_i64(d)
		ik = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if ik != 0 {
			f = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			if uint64(d) <= 16 {
				if 9 <= uint64(d) {
					cn = b + 208
					i8 = *(*int64)(unsafe.Add(a, uint32(h+e-8)))
					ab = i8 ^ (-5812251307325107654 - f)
					e4 = 0
					i9 = *(*int64)(unsafe.Add(a, uint32(e)))
					i = i9 ^ (f + 7458650908927343033)
					H = 32
					e5 = int64(uint64(i) >> (uint(H) % 64))
					e6 = int64(uint64(ab) >> (uint(H) % 64))
					al = 4294967295
					e7 = i & al
					e8 = ab & al
					e9 = e7 * e8
					fa = int64(uint64(e9)>>(uint(H)%64)) + e7*e6
					fb = e8*e5 + fa&al
					*(*int64)(unsafe.Add(a, uint32(cn)+8)) = ab*e4 + e4*i + e5*e6 + int64(uint64(fa)>>(uint(H)%64)) + int64(uint64(fb)>>(uint(H)%64))
					*(*int64)(unsafe.Add(a, uint32(cn))) = e9&al | fb<<(uint(H)%64)
					fc = 56
					fd = 65280
					fe = 40
					ff = 16711680
					fg = 24
					fh = 4278190080
					fi = 8
					ja = *(*int64)(unsafe.Add(a, uint32(b)+216))
					fj = i<<(uint(fc)%64) | i&fd<<(uint(fe)%64) | (i&ff<<(uint(fg)%64) | i&fh<<(uint(fi)%64)) | (int64(uint64(i)>>(uint(fi)%64))&fh | int64(uint64(i)>>(uint(fg)%64))&ff | (int64(uint64(i)>>(uint(fe)%64))&fd | int64(uint64(i)>>(uint(fc)%64)))) + d + ab + (ja ^ i*ab)
					fk = (int64(uint64(fj)>>37) ^ fj) * 1609587791953885689
					g = int64(uint64(fk)>>32) ^ fk
				} else {
					if 4 <= uint64(d) {
						jb = int64(*(*uint32)(unsafe.Add(a, uint32(h+e-4))))
						jc = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
						fl = 32
						bi = base.I32_wrap_i64(f)
						co = 8
						bP = jb | jc<<(uint(fl)%64) ^ (-4090762196417718878 - (base.I64_extend_i32_u(int32(uint32((bi^base.I32_rotr(bi, int32(16)))&-16711936)>>(uint(co)%32))^base.I32_rotr(bi, co))<<(uint(fl)%64) ^ f))
						fm = -6939452855193903323
						fn = (base.I64_rotl(bP, int64(49)) ^ base.I64_rotl(bP, int64(24)) ^ bP) * fm
						fo = (int64(uint64(fn)>>35) + d ^ fn) * fm
						g = int64(uint64(fo)>>28) ^ fo
					} else {
						if d != 0 {
							cp = 1
							jd = int64(*(*uint8)(unsafe.Add(a, uint32(h+e-cp))))
							je = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
							jf = int64(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(h)>>(uint(cp)%32))))))
							fp = f + 2267503259
							fq = (jd | (je<<16 | d<<8 | jf<<24) ^ int64(uint64(fp)>>33) ^ fp) * -4417276706812531889
							fr = (int64(uint64(fq)>>29) ^ fq) * 1609587929392839161
							g = int64(uint64(fr)>>32) ^ fr
						} else {
							fs = f ^ -8707998980786479652
							ft = (int64(uint64(fs)>>33) ^ fs) * -4417276706812531889
							fu = (int64(uint64(ft)>>29) ^ ft) * 1609587929392839161
							g = int64(uint64(fu)>>32) ^ fu
						}
					}
				}
			} else {
				if uint64(d) <= 128 {
					am = d * -7046029288634856825
					if 33 <= uint64(d) {
						if 65 <= uint64(d) {
							if 97 <= uint64(d) {
								cq = b + 336
								jg = *(*int64)(unsafe.Add(a, uint32(l1)+312))
								an = jg ^ (2111919702937427193 - f)
								fv = 0
								jh = *(*int64)(unsafe.Add(a, uint32(l1)+304))
								ao = jh ^ (f + 4554437623014685352)
								I = 32
								fw = int64(uint64(ao) >> (uint(I) % 64))
								fx = int64(uint64(an) >> (uint(I) % 64))
								ap = 4294967295
								fy = ao & ap
								fz = an & ap
								fA = fy * fz
								fB = int64(uint64(fA)>>(uint(I)%64)) + fy*fx
								fC = fz*fw + fB&ap
								*(*int64)(unsafe.Add(a, uint32(cq)+8)) = an*fv + fv*ao + fw*fx + int64(uint64(fB)>>(uint(I)%64)) + int64(uint64(fC)>>(uint(I)%64))
								*(*int64)(unsafe.Add(a, uint32(cq))) = fA&ap | fC<<(uint(I)%64)
								cr = b + 320
								cs = h + e
								ji = *(*int64)(unsafe.Add(a, uint32(cs-56)))
								aq = ji ^ (7238261902898274248 - f)
								fD = 0
								jj = *(*int64)(unsafe.Add(a, uint32(cs+-64)))
								ar = jj ^ (f + 3556072174620004746)
								J = 32
								fE = int64(uint64(ar) >> (uint(J) % 64))
								fF = int64(uint64(aq) >> (uint(J) % 64))
								as = 4294967295
								fG = ar & as
								fH = aq & as
								fI = fG * fH
								fJ = int64(uint64(fI)>>(uint(J)%64)) + fG*fF
								fK = fH*fE + fJ&as
								*(*int64)(unsafe.Add(a, uint32(cr)+8)) = aq*fD + fD*ar + fE*fF + int64(uint64(fJ)>>(uint(J)%64)) + int64(uint64(fK)>>(uint(J)%64))
								*(*int64)(unsafe.Add(a, uint32(cr))) = fI&as | fK<<(uint(J)%64)
								jk = *(*int64)(unsafe.Add(a, uint32(b)+344))
								jl = *(*int64)(unsafe.Add(a, uint32(b)+328))
								fL = jk ^ an*ao + am + (jl ^ aq*ar)
							} else {
								fL = am
							}
							ct = b + 304
							jm = *(*int64)(unsafe.Add(a, uint32(l1)+296))
							at = jm ^ (-6688317018830679928 - f)
							fM = 0
							jn = *(*int64)(unsafe.Add(a, uint32(l1)+288))
							au = jn ^ (f - 3818837453329782724)
							K = 32
							fN = int64(uint64(au) >> (uint(K) % 64))
							fO = int64(uint64(at) >> (uint(K) % 64))
							av = 4294967295
							fP = au & av
							fQ = at & av
							fR = fP * fQ
							fS = int64(uint64(fR)>>(uint(K)%64)) + fP*fO
							fT = fQ*fN + fS&av
							*(*int64)(unsafe.Add(a, uint32(ct)+8)) = at*fM + fM*au + fN*fO + int64(uint64(fS)>>(uint(K)%64)) + int64(uint64(fT)>>(uint(K)%64))
							*(*int64)(unsafe.Add(a, uint32(ct))) = fR&av | fT<<(uint(K)%64)
							cu = b + 288
							cv = h + e
							jo = *(*int64)(unsafe.Add(a, uint32(cv-40)))
							aw = jo ^ (-2833645246901970632 - f)
							fU = 0
							jp = *(*int64)(unsafe.Add(a, uint32(cv-48)))
							ax = jp ^ (f + 5690594596133299313)
							L = 32
							fV = int64(uint64(ax) >> (uint(L) % 64))
							fW = int64(uint64(aw) >> (uint(L) % 64))
							ay = 4294967295
							fX = ax & ay
							fY = aw & ay
							fZ = fX * fY
							f0 = int64(uint64(fZ)>>(uint(L)%64)) + fX*fW
							f1 = fY*fV + f0&ay
							*(*int64)(unsafe.Add(a, uint32(cu)+8)) = aw*fU + fU*ax + fV*fW + int64(uint64(f0)>>(uint(L)%64)) + int64(uint64(f1)>>(uint(L)%64))
							*(*int64)(unsafe.Add(a, uint32(cu))) = fZ&ay | f1<<(uint(L)%64)
							jq = *(*int64)(unsafe.Add(a, uint32(b)+312))
							jr = *(*int64)(unsafe.Add(a, uint32(b)+296))
							f2 = jq ^ at*au + fL + (jr ^ aw*ax)
						} else {
							f2 = am
						}
						cw = b + 272
						js = *(*int64)(unsafe.Add(a, uint32(l1)+280))
						az = js ^ (2410270004345854594 - f)
						f3 = 0
						jt = *(*int64)(unsafe.Add(a, uint32(l1)+272))
						aA = jt ^ (f + 8711581037947681227)
						N = 32
						f4 = int64(uint64(aA) >> (uint(N) % 64))
						f5 = int64(uint64(az) >> (uint(N) % 64))
						aB = 4294967295
						f6 = aA & aB
						f7 = az & aB
						f8 = f6 * f7
						f9 = int64(uint64(f8)>>(uint(N)%64)) + f6*f5
						ga = f7*f4 + f9&aB
						*(*int64)(unsafe.Add(a, uint32(cw)+8)) = az*f3 + f3*aA + f4*f5 + int64(uint64(f9)>>(uint(N)%64)) + int64(uint64(ga)>>(uint(N)%64))
						*(*int64)(unsafe.Add(a, uint32(cw))) = f8&aB | ga<<(uint(N)%64)
						cx = b + 256
						cy = h + e
						ju = *(*int64)(unsafe.Add(a, uint32(cy-24)))
						aC = ju ^ (5487137525590930912 - f)
						gb = 0
						jv = *(*int64)(unsafe.Add(a, uint32(cy-32)))
						aD = jv ^ (f - 8204357891075471176)
						O = 32
						gc = int64(uint64(aD) >> (uint(O) % 64))
						gd = int64(uint64(aC) >> (uint(O) % 64))
						aE = 4294967295
						ge = aD & aE
						gf = aC & aE
						gg = ge * gf
						gh = int64(uint64(gg)>>(uint(O)%64)) + ge*gd
						gi = gf*gc + gh&aE
						*(*int64)(unsafe.Add(a, uint32(cx)+8)) = aC*gb + gb*aD + gc*gd + int64(uint64(gh)>>(uint(O)%64)) + int64(uint64(gi)>>(uint(O)%64))
						*(*int64)(unsafe.Add(a, uint32(cx))) = gg&aE | gi<<(uint(O)%64)
						jw = *(*int64)(unsafe.Add(a, uint32(b)+280))
						jx = *(*int64)(unsafe.Add(a, uint32(b)+264))
						gj = jw ^ az*aA + f2 + (jx ^ aC*aD)
					} else {
						gj = am
					}
					cz = b + 240
					jy = *(*int64)(unsafe.Add(a, uint32(l1)+264))
					aF = jy ^ (2066345149520216444 - f)
					gk = 0
					jz = *(*int64)(unsafe.Add(a, uint32(l1)+256))
					aG = jz ^ (f - 4734510112055689544)
					P = 32
					gl = int64(uint64(aG) >> (uint(P) % 64))
					gm = int64(uint64(aF) >> (uint(P) % 64))
					aH = 4294967295
					gn = aG & aH
					gp = aF & aH
					gq = gn * gp
					gr = int64(uint64(gq)>>(uint(P)%64)) + gn*gm
					gs = gp*gl + gr&aH
					*(*int64)(unsafe.Add(a, uint32(cz)+8)) = aF*gk + gk*aG + gl*gm + int64(uint64(gr)>>(uint(P)%64)) + int64(uint64(gs)>>(uint(P)%64))
					*(*int64)(unsafe.Add(a, uint32(cz))) = gq&aH | gs<<(uint(P)%64)
					cA = b + 224
					cB = h + e
					jA = *(*int64)(unsafe.Add(a, uint32(cB-8)))
					aI = jA ^ (2262974939099578482 - f)
					gt = 0
					jB = *(*int64)(unsafe.Add(a, uint32(cB-16)))
					aJ = jB ^ (f - 2623469361688619810)
					Q = 32
					gu = int64(uint64(aJ) >> (uint(Q) % 64))
					gv = int64(uint64(aI) >> (uint(Q) % 64))
					aK = 4294967295
					gw = aJ & aK
					gx = aI & aK
					gy = gw * gx
					gz = int64(uint64(gy)>>(uint(Q)%64)) + gw*gv
					gA = gx*gu + gz&aK
					*(*int64)(unsafe.Add(a, uint32(cA)+8)) = aI*gt + gt*aJ + gu*gv + int64(uint64(gz)>>(uint(Q)%64)) + int64(uint64(gA)>>(uint(Q)%64))
					*(*int64)(unsafe.Add(a, uint32(cA))) = gy&aK | gA<<(uint(Q)%64)
					jC = *(*int64)(unsafe.Add(a, uint32(b)+248))
					jD = *(*int64)(unsafe.Add(a, uint32(b)+232))
					gB = jC ^ aF*aG + gj + (jD ^ aJ*aI)
					gC = (int64(uint64(gB)>>37) ^ gB) * 1609587791953885689
					g = int64(uint64(gC)>>32) ^ gC
				} else {
					jE = Fn2297(m, e, h, 20811392, f)
					a = m.M
					g = jE
				}
			}
		} else {
			if uint64(d) <= 16 {
				if 9 <= uint64(d) {
					cC = b - -64
					jF = *(*int64)(unsafe.Add(a, uint32(h+e-8)))
					jG = *(*int64)(unsafe.Add(a, uint32(c)+48))
					jH = *(*int64)(unsafe.Add(a, uint32(c)+40))
					ac = jF ^ (jG ^ jH)
					gD = 0
					jI = *(*int64)(unsafe.Add(a, uint32(e)))
					jJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
					jK = *(*int64)(unsafe.Add(a, uint32(c)+24))
					j = jI ^ (jJ ^ jK)
					R = 32
					gE = int64(uint64(j) >> (uint(R) % 64))
					gF = int64(uint64(ac) >> (uint(R) % 64))
					aL = 4294967295
					gG = j & aL
					gH = ac & aL
					gI = gG * gH
					gJ = int64(uint64(gI)>>(uint(R)%64)) + gG*gF
					gK = gH*gE + gJ&aL
					*(*int64)(unsafe.Add(a, uint32(cC)+8)) = ac*gD + gD*j + gE*gF + int64(uint64(gJ)>>(uint(R)%64)) + int64(uint64(gK)>>(uint(R)%64))
					*(*int64)(unsafe.Add(a, uint32(cC))) = gI&aL | gK<<(uint(R)%64)
					gL = 56
					gM = 65280
					gN = 40
					gO = 16711680
					gP = 24
					gQ = 4278190080
					gR = 8
					jL = *(*int64)(unsafe.Add(a, uint32(b)+72))
					gS = j<<(uint(gL)%64) | j&gM<<(uint(gN)%64) | (j&gO<<(uint(gP)%64) | j&gQ<<(uint(gR)%64)) | (int64(uint64(j)>>(uint(gR)%64))&gQ | int64(uint64(j)>>(uint(gP)%64))&gO | (int64(uint64(j)>>(uint(gN)%64))&gM | int64(uint64(j)>>(uint(gL)%64)))) + d + ac + (jL ^ j*ac)
					gT = (int64(uint64(gS)>>37) ^ gS) * 1609587791953885689
					g = int64(uint64(gT)>>32) ^ gT
				} else {
					if 4 <= uint64(d) {
						jM = int64(*(*uint32)(unsafe.Add(a, uint32(h+e-4))))
						jN = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
						jO = *(*int64)(unsafe.Add(a, uint32(c)+16))
						jP = *(*int64)(unsafe.Add(a, uint32(c)+8))
						bQ = jM | jN<<32 ^ (jO ^ jP)
						gU = -6939452855193903323
						gV = (base.I64_rotl(bQ, int64(49)) ^ base.I64_rotl(bQ, int64(24)) ^ bQ) * gU
						gW = (int64(uint64(gV)>>35) + d ^ gV) * gU
						g = int64(uint64(gW)>>28) ^ gW
					} else {
						if d != 0 {
							cD = 1
							il = int32(*(*uint8)(unsafe.Add(a, uint32(h+e-cD))))
							im = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(h)>>(uint(cD)%32))))))
							in = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
							io = *(*int32)(unsafe.Add(a, uint32(c)+4))
							ip = *(*int32)(unsafe.Add(a, uint32(c)))
							gX = base.I64_extend_i32_u(il|(im<<24|in<<16)|h<<8^(io^ip)) * -4417276706812531889
							gY = (int64(uint64(gX)>>29) ^ gX) * 1609587929392839161
							g = int64(uint64(gY)>>32) ^ gY
						} else {
							jQ = *(*int64)(unsafe.Add(a, uint32(c)+64))
							jR = *(*int64)(unsafe.Add(a, uint32(c)+56))
							gZ = jQ ^ jR
							g0 = (int64(uint64(gZ)>>33) ^ gZ) * -4417276706812531889
							g1 = (int64(uint64(g0)>>29) ^ g0) * 1609587929392839161
							g = int64(uint64(g1)>>32) ^ g1
						}
					}
				}
			} else {
				if uint64(d) <= 128 {
					aM = d * -7046029288634856825
					if 33 <= uint64(d) {
						if 65 <= uint64(d) {
							if 97 <= uint64(d) {
								cE = b + 192
								jS = *(*int64)(unsafe.Add(a, uint32(c)+104))
								jT = *(*int64)(unsafe.Add(a, uint32(l1)+312))
								aN = jS ^ jT
								g2 = 0
								jU = *(*int64)(unsafe.Add(a, uint32(c)+96))
								jV = *(*int64)(unsafe.Add(a, uint32(l1)+304))
								aO = jU ^ jV
								S = 32
								g3 = int64(uint64(aO) >> (uint(S) % 64))
								g4 = int64(uint64(aN) >> (uint(S) % 64))
								aP = 4294967295
								g5 = aO & aP
								g6 = aN & aP
								g7 = g5 * g6
								g8 = int64(uint64(g7)>>(uint(S)%64)) + g5*g4
								g9 = g6*g3 + g8&aP
								*(*int64)(unsafe.Add(a, uint32(cE)+8)) = aN*g2 + g2*aO + g3*g4 + int64(uint64(g8)>>(uint(S)%64)) + int64(uint64(g9)>>(uint(S)%64))
								*(*int64)(unsafe.Add(a, uint32(cE))) = g7&aP | g9<<(uint(S)%64)
								cF = b + 176
								jW = *(*int64)(unsafe.Add(a, uint32(c)+120))
								cG = h + e
								jX = *(*int64)(unsafe.Add(a, uint32(cG-56)))
								aQ = jW ^ jX
								ha = 0
								jY = *(*int64)(unsafe.Add(a, uint32(c)+112))
								jZ = *(*int64)(unsafe.Add(a, uint32(cG+-64)))
								aR = jY ^ jZ
								T = 32
								hb = int64(uint64(aR) >> (uint(T) % 64))
								hc = int64(uint64(aQ) >> (uint(T) % 64))
								aS = 4294967295
								hd = aR & aS
								he = aQ & aS
								hf = hd * he
								hg = int64(uint64(hf)>>(uint(T)%64)) + hd*hc
								hh = he*hb + hg&aS
								*(*int64)(unsafe.Add(a, uint32(cF)+8)) = aQ*ha + ha*aR + hb*hc + int64(uint64(hg)>>(uint(T)%64)) + int64(uint64(hh)>>(uint(T)%64))
								*(*int64)(unsafe.Add(a, uint32(cF))) = hf&aS | hh<<(uint(T)%64)
								j0 = *(*int64)(unsafe.Add(a, uint32(b)+200))
								j1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
								hi = j0 ^ aN*aO + aM + (j1 ^ aQ*aR)
							} else {
								hi = aM
							}
							cH = b + 160
							j2 = *(*int64)(unsafe.Add(a, uint32(c)+72))
							j3 = *(*int64)(unsafe.Add(a, uint32(l1)+296))
							aT = j2 ^ j3
							hj = 0
							j4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
							j5 = *(*int64)(unsafe.Add(a, uint32(l1)+288))
							aU = j4 ^ j5
							U = 32
							hk = int64(uint64(aU) >> (uint(U) % 64))
							hl = int64(uint64(aT) >> (uint(U) % 64))
							aV = 4294967295
							hm = aU & aV
							hn = aT & aV
							ho = hm * hn
							hp = int64(uint64(ho)>>(uint(U)%64)) + hm*hl
							hq = hn*hk + hp&aV
							*(*int64)(unsafe.Add(a, uint32(cH)+8)) = aT*hj + hj*aU + hk*hl + int64(uint64(hp)>>(uint(U)%64)) + int64(uint64(hq)>>(uint(U)%64))
							*(*int64)(unsafe.Add(a, uint32(cH))) = ho&aV | hq<<(uint(U)%64)
							cI = b + 144
							j6 = *(*int64)(unsafe.Add(a, uint32(c)+88))
							cJ = h + e
							j7 = *(*int64)(unsafe.Add(a, uint32(cJ-40)))
							aW = j6 ^ j7
							hr = 0
							j8 = *(*int64)(unsafe.Add(a, uint32(c)+80))
							j9 = *(*int64)(unsafe.Add(a, uint32(cJ-48)))
							aX = j8 ^ j9
							V = 32
							hs = int64(uint64(aX) >> (uint(V) % 64))
							ht = int64(uint64(aW) >> (uint(V) % 64))
							aY = 4294967295
							hu = aX & aY
							hv = aW & aY
							hw = hu * hv
							hx = int64(uint64(hw)>>(uint(V)%64)) + hu*ht
							hy = hv*hs + hx&aY
							*(*int64)(unsafe.Add(a, uint32(cI)+8)) = aW*hr + hr*aX + hs*ht + int64(uint64(hx)>>(uint(V)%64)) + int64(uint64(hy)>>(uint(V)%64))
							*(*int64)(unsafe.Add(a, uint32(cI))) = hw&aY | hy<<(uint(V)%64)
							ka = *(*int64)(unsafe.Add(a, uint32(b)+168))
							kb = *(*int64)(unsafe.Add(a, uint32(b)+152))
							hz = ka ^ aT*aU + hi + (kb ^ aW*aX)
						} else {
							hz = aM
						}
						cK = b + 128
						kc = *(*int64)(unsafe.Add(a, uint32(c)+40))
						kd = *(*int64)(unsafe.Add(a, uint32(l1)+280))
						aZ = kc ^ kd
						hA = 0
						ke = *(*int64)(unsafe.Add(a, uint32(c)+32))
						kf = *(*int64)(unsafe.Add(a, uint32(l1)+272))
						a0 = ke ^ kf
						W = 32
						hB = int64(uint64(a0) >> (uint(W) % 64))
						hC = int64(uint64(aZ) >> (uint(W) % 64))
						a1 = 4294967295
						hD = a0 & a1
						hE = aZ & a1
						hF = hD * hE
						hG = int64(uint64(hF)>>(uint(W)%64)) + hD*hC
						hH = hE*hB + hG&a1
						*(*int64)(unsafe.Add(a, uint32(cK)+8)) = aZ*hA + hA*a0 + hB*hC + int64(uint64(hG)>>(uint(W)%64)) + int64(uint64(hH)>>(uint(W)%64))
						*(*int64)(unsafe.Add(a, uint32(cK))) = hF&a1 | hH<<(uint(W)%64)
						cL = b + 112
						kg = *(*int64)(unsafe.Add(a, uint32(c)+56))
						cM = h + e
						kh = *(*int64)(unsafe.Add(a, uint32(cM-24)))
						a2 = kg ^ kh
						hI = 0
						ki = *(*int64)(unsafe.Add(a, uint32(c)+48))
						kj = *(*int64)(unsafe.Add(a, uint32(cM-32)))
						a3 = ki ^ kj
						X = 32
						hJ = int64(uint64(a3) >> (uint(X) % 64))
						hK = int64(uint64(a2) >> (uint(X) % 64))
						a4 = 4294967295
						hL = a3 & a4
						hM = a2 & a4
						hN = hL * hM
						hO = int64(uint64(hN)>>(uint(X)%64)) + hL*hK
						hP = hM*hJ + hO&a4
						*(*int64)(unsafe.Add(a, uint32(cL)+8)) = a2*hI + hI*a3 + hJ*hK + int64(uint64(hO)>>(uint(X)%64)) + int64(uint64(hP)>>(uint(X)%64))
						*(*int64)(unsafe.Add(a, uint32(cL))) = hN&a4 | hP<<(uint(X)%64)
						kk = *(*int64)(unsafe.Add(a, uint32(b)+136))
						kl = *(*int64)(unsafe.Add(a, uint32(b)+120))
						hQ = kk ^ aZ*a0 + hz + (kl ^ a2*a3)
					} else {
						hQ = aM
					}
					cN = b + 96
					km = *(*int64)(unsafe.Add(a, uint32(c)+8))
					kn = *(*int64)(unsafe.Add(a, uint32(l1)+264))
					a5 = km ^ kn
					hR = 0
					ko = *(*int64)(unsafe.Add(a, uint32(c)))
					kp = *(*int64)(unsafe.Add(a, uint32(l1)+256))
					a6 = ko ^ kp
					Y = 32
					hS = int64(uint64(a6) >> (uint(Y) % 64))
					hT = int64(uint64(a5) >> (uint(Y) % 64))
					a7 = 4294967295
					hU = a6 & a7
					hV = a5 & a7
					hW = hU * hV
					hX = int64(uint64(hW)>>(uint(Y)%64)) + hU*hT
					hY = hV*hS + hX&a7
					*(*int64)(unsafe.Add(a, uint32(cN)+8)) = a5*hR + hR*a6 + hS*hT + int64(uint64(hX)>>(uint(Y)%64)) + int64(uint64(hY)>>(uint(Y)%64))
					*(*int64)(unsafe.Add(a, uint32(cN))) = hW&a7 | hY<<(uint(Y)%64)
					cO = b + 80
					kq = *(*int64)(unsafe.Add(a, uint32(c)+24))
					cP = h + e
					kr = *(*int64)(unsafe.Add(a, uint32(cP-8)))
					a8 = kq ^ kr
					hZ = 0
					ks = *(*int64)(unsafe.Add(a, uint32(c)+16))
					kt = *(*int64)(unsafe.Add(a, uint32(cP-16)))
					a9 = ks ^ kt
					Z = 32
					h0 = int64(uint64(a9) >> (uint(Z) % 64))
					h1 = int64(uint64(a8) >> (uint(Z) % 64))
					ba = 4294967295
					h2 = a9 & ba
					h3 = a8 & ba
					h4 = h2 * h3
					h5 = int64(uint64(h4)>>(uint(Z)%64)) + h2*h1
					h6 = h3*h0 + h5&ba
					*(*int64)(unsafe.Add(a, uint32(cO)+8)) = a8*hZ + hZ*a9 + h0*h1 + int64(uint64(h5)>>(uint(Z)%64)) + int64(uint64(h6)>>(uint(Z)%64))
					*(*int64)(unsafe.Add(a, uint32(cO))) = h4&ba | h6<<(uint(Z)%64)
					ku = *(*int64)(unsafe.Add(a, uint32(b)+104))
					kv = *(*int64)(unsafe.Add(a, uint32(b)+88))
					h7 = ku ^ a5*a6 + hQ + (kv ^ a8*a9)
					h8 = (int64(uint64(h7)>>37) ^ h7) * 1609587791953885689
					g = int64(uint64(h8)>>32) ^ h8
				} else {
					kw = Fn2297(m, e, h, c, 0)
					a = m.M
					g = kw
				}
			}
		}
	}
	h9 = 56
	ia = 65280
	ib = 40
	ic = 16711680
	id = 24
	ie = 4278190080
	ig = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = g<<(uint(h9)%64) | g&ia<<(uint(ib)%64) | (g&ic<<(uint(id)%64) | g&ie<<(uint(ig)%64)) | (int64(uint64(g)>>(uint(ig)%64))&ie | int64(uint64(g)>>(uint(id)%64))&ic | (int64(uint64(g)>>(uint(ib)%64))&ia | int64(uint64(g)>>(uint(h9)%64))))
	m.G0 = b + 416
	return
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, ep, b, H, bD, I, eq, J, er, es, bE, et, bF, bG, bH, eu int32
	var ev, ew, K, ex, ey, bI, L, bJ, N, B, bK, bL, ez, O, eA, eB int32
	var bM, C, P, bN, bO, eC, Q, D, R, bP, S, eD, T, eE, eF, bQ int32
	var eG, bR, bS, bT, eH, eI, eJ, eK, h, bU, bV, eL, bW, bX, eM, bY int32
	var eN, d, U, bZ, V, eO, W, eP, eQ, b0, eR, b1, b2, b3, b4, eS int32
	var X, Y, b5, eT, Z, aa, b6, eU, eV, b7, ab, ac, eW, ad, eX, ae int32
	var b8, eY, eZ, e0, b9, af, u, e1, e2, ca, cb, e, i, v, cc, e3 int32
	var cd, ce, j, E, f, cf, cg, e4, ch, ag, ci, cj, e5, ck, ah, w int32
	var ai, cl, aj, e6, ak, e7, e8, cm, e9, cn, al, co, cp, x, g, fa int32
	var fb, am, cq, an, fc, ao, fd, fe, cr, ff, cs, ct, cu, fg, fh, k int32
	var cv, l, fi, c, cw, ap, fj, aq, fk, fl, cx, fm, cy, cz, cA, cB int32
	var fn, fo, fp, cC, ar, fq, as, fr, fs, cD, ft, cE, cF, cG, cH, fu int32
	var fv, fw, at, fx, fy, fz, cI, fA, cJ, cK, fB, F, au, cL, av, fC int32
	var aw, fD, fE, cM, fF, cN, cO, cP, fG, cQ, cR, cS, ax, cT, ay, fH int32
	var az, fI, fJ, cU, fK, aA, cV, cW, y, fL, aB, fM, fN, fO, fP, n int32
	var aC, cX, aD, fQ, aE, fR, fS, cY, fT, aF, cZ, c0, z, fU, aG, fV int32
	var fW, fX, fY, c1, aH, o, c2, aI, fZ, aJ, f0, f1, c3, f2, c4, c5 int32
	var c6, c7, f3, f4, f5, c8, aK, f6, aL, f7, f8, c9, f9, da, db, dc int32
	var ga, gb, aM, dd, aN, gc, aO, gd, ge, de, gf, df, dg, dh, gg, gh int32
	var p, gi, aP, gj, aQ, gk, gl, gm, di, aR, gn, gp, dj, aS, gq, aT int32
	var gr, gs, dk, gt, dl, dm, dn, gu, gv, aU, do, aV, gw, aW, gx, gy int32
	var dp, gz, dq, dr, ds, gA, gB, aX, dt, aY, gC, aZ, gD, gE, du, gF int32
	var dv, dw, dx, gG, gH, a0, dy, a1, gI, a2, gJ, gK, dz, gL, dA, dB int32
	var dC, gM, gN, a3, dD, a4, gO, a5, gP, gQ, dE, gR, dF, dG, dH, gS int32
	var gT, a6, dI, a7, gU, a8, gV, gW, dJ, gX, dK, dL, dM, gY, gZ, q int32
	var dN, a9, g0, ba, g1, g2, dO, g3, dP, dQ, dR, dS, g4, g5, g6, g7 int32
	var bb, g8, bc, g9, ha, hb, dT, bd, hc, hd, r, dU, be, he, bf, hf int32
	var hg, dV, hh, dW, dX, dY, dZ, hi, hj, hk, hl, bg, hm, bh, hn, ho int32
	var hp, d0, bi, hq, hr, s, d1, bj, hs, bk, ht, hu, d2, hv, d3, d4 int32
	var d5, d6, hw, hx, hy, hz, bl, hA, bm, hB, hC, hD, d7, bn, hE, hF int32
	var t, d8, bo, hG, bp, hH, hI, d9, hJ, ea, eb, ec, ed, hK, hL, hM int32
	var hN, bq, hO, br, hP, hQ, hR, ee, bs, hS, hT, bt, ef, bu, hU, bv int32
	var hV, hW, eg, hX, bw, eh, ei, bx, hY, hZ, ej, by, ek, h0, bz, h1 int32
	var el, em, bA, h2, bB, h3, h4, h5, en, bC, h6, h7, A int32
	var eo float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = er, eE, eJ, eP, eY, e7, fd, fk, fr, fy, fD, fI, fR, f0, f7, gd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gk, gr, gx, gD, gJ, gP, gV, g1, g9, hf, hn, ht, hB, hH, hP, hV
	_ = h3
	G = 0
	ep = m.G0
	b = ep - 1104
	m.G0 = b
	if l2 == G {
		goto k
	}
	if l3&32 == 0 {
		goto e
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < ew {
		goto e
	}
	K = 0
	ex = Fn11638(m, l1, l2, b+4, b+8, K, K, K)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	switch ex - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	b5 = l2 + Y + 2
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b5) < uint32(eT) {
		ab = X
		ac = Y
		goto i
	}
	Z = b5
	aa = Y
o:
	b6 = -1
	eU = Fn11745(m, l0, Z, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if Z == -1 {
		A = b6
		goto c
	}
	if eU == 0 {
		A = b6
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 != 0 {
		ab = b7
		ac = aa
		goto i
	}
	ae = 1
	b8 = aa
p:
	eY = Fn11745(m, l0, ae, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = e0
	af = ae
	u = b8
q:
	e1 = 34
	*(*uint8)(unsafe.Add(a, uint32(b9+af+15))) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	ca = l3 & 256
	cb = l3 & 1
	e = l1
	i = l2
	v = G
r:
	if i&1 != 0 {
		goto s
	}
	j = v
	E = i
t:
	if i != 1 {
		goto u
	}
	w = j
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai != 0 {
		goto w
	}
	ak = w
x:
	e7 = Fn11745(m, l0, ak, 0)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = cm
	al = ak
	co = e9
y:
	if w != 0 {
		goto z
	}
A:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = al
	el = cp
	em = al
B:
	bA = em + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bA) < uint32(h2) {
		en = el
		bC = bA
		goto C
	}
	bB = bA
D:
	h3 = Fn11745(m, l0, bB, 0)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = h5
	bC = bB
C:
	h6 = 34
	*(*uint8)(unsafe.Add(a, uint32(en+bC+15))) = uint8(h6)
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h7)+12)) = bC
f:
	A = 0
c:
	m.G0 = b + 1104
	return A
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H == 0 {
		goto E
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = bD + 2
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(eq) {
		bF = I
		bG = H
		bH = bD
		goto F
	}
	J = I
G:
	er = Fn11745(m, l0, J, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = J
	bG = bE
	bH = et
F:
	eu = 8738
	*(*uint16)(unsafe.Add(a, uint32(bG+bH)+16)) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ev)+12)) = bF
	goto f
E:
	J = 2
	goto G
a:
	return 0
m:
	eo = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(eo)<<1) {
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, _consts[2]))
	eJ = Fn11802(m, eo, eI, 46, 101, b+16)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	h = Fn28022(m, b+16)
	a = m.M
	if l3&1024 == 0 {
		d = h
		goto g
	}
	bU = 46
	bV = Fn28014(m, b+16, bU)
	a = m.M
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eL == bU {
		goto H
	}
	bW = 0
I:
	if bW != 0 {
		d = h
		goto g
	}
	if 1074 < uint32(h) {
		d = h
		goto g
	}
	bX = b + 16
	eM = 12334
	*(*uint16)(unsafe.Add(a, uint32(bX+h))) = uint16(eM)
	bY = h + 2
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(bY+bX))) = uint8(eN)
	d = bY
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		goto J
	}
	W = d
K:
	eP = Fn11745(m, l0, W, 0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eR = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	b1 = W
	b2 = b0
	b3 = eR
L:
	if d != 0 {
		goto M
	}
N:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = b1
	goto f
l:
	bI = b + 47
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L < 0 {
		goto O
	}
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(eB)
	bM = bI
	C = L
P:
	P = bM - 1
	bN = 10
	bO = base.I32_div_u_s(C, bN)
	eC = C - bO*bN | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(eC)
	if 9 < uint32(C) {
		bM = P
		C = bO
		goto P
	}
	Q = P
Q:
	D = bI - Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		goto R
	}
	T = D
S:
	eE = Fn11745(m, l0, T, 0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eG = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = T
	bS = bQ
	bT = eG
T:
	if D != 0 {
		goto U
	}
V:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(eH)+12)) = bR
	goto f
O:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(bJ)
	N = b + 46
	B = bJ - L
W:
	bK = 10
	bL = base.I32_div_u_s(B, bK)
	ez = B - bL*bK | 48
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ez)
	O = N - 1
	if 9 < uint32(B) {
		N = O
		B = bL
		goto W
	}
	eA = 45
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(eA)
	Q = O
	goto Q
R:
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = bP + D
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(eD) {
		bR = S
		bS = R
		bT = bP
		goto T
	}
	T = S
	goto S
U:
	base.MemoryCopy(m, bS+bT+16, Q, D)
	goto V
H:
	bW = bV
	goto I
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = bZ + d
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(V) < uint32(eO) {
		b1 = V
		b2 = U
		b3 = bZ
		goto L
	}
	W = V
	goto K
M:
	b4 = 16
	base.MemoryCopy(m, b2+b3+b4, b+b4, d)
	goto N
i:
	eW = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = eW + 1
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(eX) {
		b9 = ab
		af = ad
		u = ac
		goto q
	}
	ae = ad
	b8 = ac
	goto p
n:
	Z = l2 + 2
	aa = G
	goto o
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bz == 0 {
		bB = 1
		goto D
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	el = bz
	em = h1
	goto B
h:
	fa = *(*int32)(unsafe.Add(a, _consts[3]))
	if fa != 0 {
		goto Y
	}
	if g != 0 {
		goto Z
	}
	k = e
aa:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if cv < 0 {
		goto ab
	}
	aH = cv & 255
	switch aH - 8 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	case 4:
		goto af
	case 5:
		goto ag
	case 26:
		goto ah
	case 30:
		goto ai
	case 31:
		goto aj
	case 39:
		goto ak
	case 52:
		goto al
	case 54:
		goto am
	case 84:
		goto an
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		goto ao
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = ef + 6
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bu) < uint32(hU) {
		bw = bt
		eh = bu
		ei = ef
		goto ap
	}
	bv = bu
aq:
	hV = Fn11745(m, l0, bv, 0)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	hX = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bw = eg
	eh = bv
	ei = hX
ap:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eh
	bx = bw + ei
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = 808482140
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aH&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bx)+21)) = uint8(hY)
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>4))+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(bx)+20)) = uint8(hZ)
b:
	ej = 1
	by = x - ej
	ek = k + ej
ar:
	if by != 0 {
		goto as
	}
	goto X
s:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e+v))))
	e3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cc)>>3)&28)+uint32(_consts[5])))
	if int32(uint32(e3)>>(uint(cc)%32))&1 == 0 {
		cd = 1
		ce = v + cd
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
		j = ce
		E = i - cd
		goto t
	}
	x = i
	g = v
	goto h
at:
	x = E - f
	g = f + j
	goto h
au:
	x = f ^ -1 + E
	g = ci
	goto h
u:
	f = 0
av:
	cf = f + (e + j)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cg)>>3)&28)+uint32(_consts[5])))
	if int32(uint32(e4)>>(uint(cg)%32))&1 != 0 {
		goto at
	}
	ch = f + j
	ag = 1
	ci = ch + ag
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(cf+ag))))
	e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cj)>>3)&28)+uint32(_consts[5])))
	if int32(uint32(e5)>>(uint(cj)%32))&ag != 0 {
		goto au
	}
	ck = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch + ck
	ah = f + ck
	if E != ah {
		f = ah
		goto av
	}
	w = ah + j
	goto v
w:
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = cl + w
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aj) < uint32(e6) {
		cn = ai
		al = aj
		co = cl
		goto y
	}
	ak = aj
	goto x
z:
	base.MemoryCopy(m, cn+co+16, e, w)
	goto A
Y:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fb)+12)) = u
	A = -1
	goto c
Z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto aw
	}
	ao = g
ax:
	fd = Fn11745(m, l0, ao, 0)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = ao
	ct = cr
	cu = ff
ay:
	if g != 0 {
		goto az
	}
aA:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fg)+12)) = cs
	fh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	k = e + fh
	goto aa
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = cq + g
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(fc) {
		cs = an
		ct = am
		cu = cq
		goto ay
	}
	ao = an
	goto ax
az:
	base.MemoryCopy(m, ct+cu+16, e, g)
	goto aA
ab:
	l = Fn7548(m, 0, k, x, b+16, b+8)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fi != 0 {
		goto aB
	}
	if ca != 0 {
		goto aC
	}
	if uint32(l) < 65536 {
		n = l
		goto j
	}
	cQ = l + 16711680
	cR = int32(uint32(cQ) >> 10)
	cS = cR&10239 | 55296
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ax == 0 {
		goto aD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	ay = cT + 6
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ay) < uint32(fH) {
		aA = ax
		cV = ay
		cW = cT
		goto aE
	}
	az = ay
aF:
	fI = Fn11745(m, l0, az, 0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aA = cU
	cV = az
	cW = fK
aE:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cV
	y = aA + cW
	fL = 30044
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(fL)
	aB = 15
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cR&aB)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+21)) = uint8(fM)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cS)>>12))+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(fN)
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cQ)>>14)&aB)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+20)) = uint8(fO)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cS)>>8)&aB)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+19)) = uint8(fP)
	n = l&1023 | 56320
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == 0 {
		goto aG
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = cX + 6
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aD) < uint32(fQ) {
		aF = aC
		cZ = aD
		c0 = cX
		goto aH
	}
	aE = aD
aI:
	fR = Fn11745(m, l0, aE, 0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	fT = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aF = cY
	cZ = aE
	c0 = fT
aH:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cZ
	z = aF + c0
	fU = 30044
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(fU)
	aG = 15
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(n&aG)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+21)) = uint8(fV)
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>12))+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(fW)
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&aG)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+20)) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>8)&aG)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(z)+19)) = uint8(fY)
d:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	by = x - c1
	ek = k + c1
	goto ar
aB:
	if l3&1048576 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2097152 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if l3&512 != 0 {
		goto aK
	}
aL:
	A = -1
	goto c
aJ:
	if ca != 0 {
		goto aM
	}
	if c == 0 {
		goto aN
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = cC + 6
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ar) < uint32(fq) {
		cE = c
		cF = ar
		cG = cC
		goto aO
	}
	as = ar
aP:
	fr = Fn11745(m, l0, as, 0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ft = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = cD
	cF = as
	cG = ft
aO:
	cH = cE + cG
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(cH)+20)) = uint16(fu)
	fv = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fw)+12)) = cF
	goto d
aM:
	if c == 0 {
		goto aQ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = cw + 3
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(fj) {
		cy = c
		cz = ap
		cA = cw
		goto aR
	}
	aq = ap
aS:
	fk = Fn11745(m, l0, aq, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = aq
	cA = fm
aR:
	cB = cy + cA
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(cB)+18)) = uint8(fn)
	fo = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(cB)+16)) = uint16(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fp)+12)) = cz
	goto d
aQ:
	aq = 3
	goto aS
aN:
	as = 6
	goto aP
aK:
	at = u + 4
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(fx) <= uint32(at) {
		goto aT
	}
	cJ = c
	cK = u
aU:
	*(*int32)(unsafe.Add(a, uint32(cJ+cK)+16)) = 1819047278
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fB)+12)) = at
	goto aL
aT:
	fy = Fn11745(m, l0, at, 0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	fA = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = cI
	cK = fA
	goto aU
aC:
	if base.B2i32(l3&2048 == 0)&base.B2i32(4294967293 < uint32(l-8234)) != 0 {
		n = l
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au != 0 {
		goto aV
	}
	aw = F
aW:
	fD = Fn11745(m, l0, aw, 0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	fF = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	cN = aw
	cO = cM
	cP = fF
aX:
	if F != 0 {
		goto aY
	}
aZ:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(fG)+12)) = cN
	goto d
aV:
	cL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = cL + F
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(av) < uint32(fC) {
		cN = av
		cO = au
		cP = cL
		goto aX
	}
	aw = av
	goto aW
aY:
	base.MemoryCopy(m, cO+cP+16, k, F)
	goto aZ
aD:
	az = 6
	goto aF
aG:
	aE = 6
	goto aI
aj:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&4 != 0 {
		goto a0
	}
	if t == 0 {
		goto a1
	}
	hN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = hN + 1
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bq) < uint32(hO) {
		ee = t
		bs = bq
		goto a2
	}
	br = bq
a3:
	hP = Fn11745(m, l0, br, 0)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ee = hR
	bs = br
a2:
	hS = 39
	*(*uint8)(unsafe.Add(a, uint32(ee+bs+15))) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = bs
	goto b
ai:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&2 != 0 {
		goto a4
	}
	if s == 0 {
		goto a5
	}
	hz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = hz + 1
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bl) < uint32(hA) {
		d7 = s
		bn = bl
		goto a6
	}
	bm = bl
a7:
	hB = Fn11745(m, l0, bm, 0)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = hD
	bn = bm
a6:
	hE = 38
	*(*uint8)(unsafe.Add(a, uint32(d7+bn+15))) = uint8(hE)
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hF)+12)) = bn
	goto b
am:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
		goto a8
	}
	if r == 0 {
		goto a9
	}
	hl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bg = hl + 1
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bg) < uint32(hm) {
		d0 = r
		bi = bg
		goto ba
	}
	bh = bg
bb:
	hn = Fn11745(m, l0, bh, 0)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	d0 = hp
	bi = bh
ba:
	hq = 62
	*(*uint8)(unsafe.Add(a, uint32(d0+bi+15))) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hr)+12)) = bi
	goto b
al:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cb != 0 {
		goto bc
	}
	if q == 0 {
		goto bd
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bb = g7 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bb) < uint32(g8) {
		dT = q
		bd = bb
		goto be
	}
	bc = bb
bf:
	g9 = Fn11745(m, l0, bc, 0)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = hb
	bd = bc
be:
	hc = 60
	*(*uint8)(unsafe.Add(a, uint32(dT+bd+15))) = uint8(hc)
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hd)+12)) = bd
	goto b
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a6 == 0 {
		goto bg
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a7 = dI + 2
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a7) < uint32(gU) {
		dK = a6
		dL = a7
		dM = dI
		goto bh
	}
	a8 = a7
bi:
	gV = Fn11745(m, l0, a8, 0)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	gX = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	dK = dJ
	dL = a8
	dM = gX
bh:
	gY = 29788
	*(*uint16)(unsafe.Add(a, uint32(dK+dM)+16)) = uint16(gY)
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gZ)+12)) = dL
	goto b
ag:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 == 0 {
		goto bj
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = dD + 2
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a4) < uint32(gO) {
		dF = a3
		dG = a4
		dH = dD
		goto bk
	}
	a5 = a4
bl:
	gP = Fn11745(m, l0, a5, 0)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	gR = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dF = dE
	dG = a5
	dH = gR
bk:
	gS = 29276
	*(*uint16)(unsafe.Add(a, uint32(dF+dH)+16)) = uint16(gS)
	gT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gT)+12)) = dG
	goto b
ae:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a0 == 0 {
		goto bm
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = dy + 2
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a1) < uint32(gI) {
		dA = a0
		dB = a1
		dC = dy
		goto bn
	}
	a2 = a1
bo:
	gJ = Fn11745(m, l0, a2, 0)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	gL = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	dA = dz
	dB = a2
	dC = gL
bn:
	gM = 28252
	*(*uint16)(unsafe.Add(a, uint32(dA+dC)+16)) = uint16(gM)
	gN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gN)+12)) = dB
	goto b
af:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aX == 0 {
		goto bp
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = dt + 2
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aY) < uint32(gC) {
		dv = aX
		dw = aY
		dx = dt
		goto bq
	}
	aZ = aY
br:
	gD = Fn11745(m, l0, aZ, 0)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	gF = *(*int32)(unsafe.Add(a, uint32(du)+12))
	dv = du
	dw = aZ
	dx = gF
bq:
	gG = 26204
	*(*uint16)(unsafe.Add(a, uint32(dv+dx)+16)) = uint16(gG)
	gH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gH)+12)) = dw
	goto b
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		goto bs
	}
	do = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aV = do + 2
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(gw) {
		dq = aU
		dr = aV
		ds = do
		goto bt
	}
	aW = aV
bu:
	gx = Fn11745(m, l0, aW, 0)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = dp
	dr = aW
	ds = gz
bt:
	gA = 25180
	*(*uint16)(unsafe.Add(a, uint32(dq+ds)+16)) = uint16(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gB)+12)) = dr
	goto b
ak:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&64 != 0 {
		goto bv
	}
	if p == 0 {
		goto bw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aS = dj + 2
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aS) < uint32(gq) {
		dl = p
		dm = aS
		dn = dj
		goto bx
	}
	aT = aS
by:
	gr = Fn11745(m, l0, aT, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = dk
	dm = aT
	dn = gt
bx:
	gu = 12124
	*(*uint16)(unsafe.Add(a, uint32(dl+dn)+16)) = uint16(gu)
	gv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gv)+12)) = dm
	goto b
an:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto bz
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = dd + 2
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) < uint32(gc) {
		df = aM
		dg = aN
		dh = dd
		goto bA
	}
	aO = aN
bB:
	gd = Fn11745(m, l0, aO, 0)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	gf = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = de
	dg = aO
	dh = gf
bA:
	gg = 23644
	*(*uint16)(unsafe.Add(a, uint32(df+dh)+16)) = uint16(gg)
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = dg
	goto b
ah:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3&8 != 0 {
		goto bC
	}
	if o == 0 {
		goto bD
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = c8 + 2
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aK) < uint32(f6) {
		da = o
		db = aK
		dc = c8
		goto bE
	}
	aL = aK
bF:
	f7 = Fn11745(m, l0, aL, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f9 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = c9
	db = aL
	dc = f9
bE:
	ga = 8796
	*(*uint16)(unsafe.Add(a, uint32(da+dc)+16)) = uint16(ga)
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = db
	goto b
bC:
	if o == 0 {
		goto bG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aI = c2 + 6
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aI) < uint32(fZ) {
		c4 = o
		c5 = aI
		c6 = c2
		goto bH
	}
	aJ = aI
bI:
	f0 = Fn11745(m, l0, aJ, 0)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	c4 = c3
	c5 = aJ
	c6 = f2
bH:
	c7 = c4 + c6
	f3 = int32(*(*uint16)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(c7)+20)) = uint16(f3)
	f4 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c7)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f5)+12)) = c5
	goto b
bG:
	aJ = 6
	goto bI
bD:
	aL = 2
	goto bF
bz:
	aO = 2
	goto bB
bv:
	if p == 0 {
		goto bJ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = gi + 1
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aP) < uint32(gj) {
		di = p
		aR = aP
		goto bK
	}
	aQ = aP
bL:
	gk = Fn11745(m, l0, aQ, 0)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	di = gm
	aR = aQ
bK:
	gn = 47
	*(*uint8)(unsafe.Add(a, uint32(di+aR+15))) = uint8(gn)
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(gp)+12)) = aR
	goto b
bJ:
	aQ = 1
	goto bL
bw:
	aT = 2
	goto by
bs:
	aW = 2
	goto bu
bp:
	aZ = 2
	goto br
bm:
	a2 = 2
	goto bo
bj:
	a5 = 2
	goto bl
bg:
	a8 = 2
	goto bi
bc:
	if q == 0 {
		goto bM
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a9 = dN + 6
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a9) < uint32(g0) {
		dP = q
		dQ = a9
		dR = dN
		goto bN
	}
	ba = a9
bO:
	g1 = Fn11745(m, l0, ba, 0)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	dP = dO
	dQ = ba
	dR = g3
bN:
	dS = dP + dR
	g4 = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(dS)+20)) = uint16(g4)
	g5 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(dS)+16)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g6)+12)) = dQ
	goto b
bM:
	ba = 6
	goto bO
bd:
	bc = 1
	goto bf
a8:
	if r == 0 {
		goto bP
	}
	dU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = dU + 6
	he = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) < uint32(he) {
		dW = r
		dX = be
		dY = dU
		goto bQ
	}
	bf = be
bR:
	hf = Fn11745(m, l0, bf, 0)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	hh = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	dW = dV
	dX = bf
	dY = hh
bQ:
	dZ = dW + dY
	hi = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(dZ)+20)) = uint16(hi)
	hj = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(dZ)+16)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hk)+12)) = dX
	goto b
bP:
	bf = 6
	goto bR
a9:
	bh = 1
	goto bb
a4:
	if s == 0 {
		goto bS
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bj = d1 + 6
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bj) < uint32(hs) {
		d3 = s
		d4 = bj
		d5 = d1
		goto bT
	}
	bk = bj
bU:
	ht = Fn11745(m, l0, bk, 0)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hv = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	d3 = d2
	d4 = bk
	d5 = hv
bT:
	d6 = d3 + d5
	hw = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(d6)+20)) = uint16(hw)
	hx = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hy)+12)) = d4
	goto b
bS:
	bk = 6
	goto bU
a5:
	bm = 1
	goto a7
a0:
	if t == 0 {
		goto bV
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bo = d8 + 6
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bo) < uint32(hG) {
		ea = t
		eb = bo
		ec = d8
		goto bW
	}
	bp = bo
bX:
	hH = Fn11745(m, l0, bp, 0)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hJ = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ea = d9
	eb = bp
	ec = hJ
bW:
	ed = ea + ec
	hK = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(ed)+20)) = uint16(hK)
	hL = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(ed)+16)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(hM)+12)) = eb
	goto b
bV:
	bp = 6
	goto bX
a1:
	br = 1
	goto a3
ao:
	bv = 6
	goto aq
as:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = ek
	i = by
	v = h0
	goto r
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ee = *(*int32)(unsafe.Add(a, _consts[20]))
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
	am = Fn9490(m, al+17)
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
	fd = Fn28022(m, fc)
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
	c3 = Fn9490(m, c2+17)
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
	fB = Fn28022(m, fA)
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
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[21]))))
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
	at = Fn9507(m, ar, bV, bZ, 17)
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
	aw = Fn9507(m, ar, ca, ce, 17)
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
	aM = Fn9507(m, aH, cw, cA, 17)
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
	aK = Fn9507(m, aH, cp, ct, 17)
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
	aT = Fn9507(m, aR, cH, cL, 17)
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
	aU = Fn9507(m, aR, ac, cZ, 17)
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
	a8 = Fn9507(m, dd, de, di, 17)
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
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[21]))))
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
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[21]))))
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
	Fn3669(m, b+8, b+36, l3)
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
	Fn9443(m, f2)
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
	bt = Fn9507(m, dL, dM, dR, 17)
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
	Fn3669(m, b+8, b+36, l3)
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
	bu = Fn9507(m, d1, d2, d6, 17)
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
func Fn3737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, cx, c, K, L, aQ, aR, aS, aT, aU, aV, aW, ah, cy, cz, aX int32
	var aY, N, aZ, ai, aj, ak, al, h, g, O, b, u, k, v, a0, cA int32
	var cB, cC, a1, a2, cD, cE, P, G, am, y, z, cF, cG, cH, cI, a3 int32
	var cJ, cK, cL, a4, a5, cM, cN, an, ao, i, j, ap, H, A, aq, Q int32
	var x, ar, R, as, S, T, at, B, a6, a7, a8, au, a9, ba, cO, cP int32
	var bb, bc, bd, cQ, cR, av, aw, be, cS, I, bf, bg, bh, ax, bi, bj int32
	var bk, cT, cU, bl, bm, bn, bo, bp, cV, U, V, bq, br, bs, bt, bu int32
	var bv, ay, cW, cX, bw, bx, by, bz, bA, az, aA, bB, bC, aB, aC, bD int32
	var bE, bF, aD, aE, W, bG, bH, bI, bJ, bK, bL, aF, cY, cZ, bM, bN int32
	var X, c0, c1, c2, c3, c4, c5, c6, c7, c8, Y, e, l, n, c9, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, C, bW, bX, bY, bZ, aG, da, f, b0 int32
	var b1, b2, db, d, aH, dc, dd, de, Z, aa, b3, b4, b5, b6, b7, b8 int32
	var aI, df, dg, b9, ca, cb, cc, cd, aJ, aK, aL, aM, aN, ab, ce, cf int32
	var cg, ch, ci, cj, aO, dh, di, ck, cl, ac, ad, cm, dj, dk, cn, co int32
	var dl, dm, cp, ae, af, dn, do, cq, o, dp, dq, D, E, dr, ds, dt int32
	var du, cr, ag, dv, cs, J, aP, ct, cu, dw, dx, cv, cw, dy, p, q int32
	var r, s, t, w int32
	F = 0
	cx = m.G0
	c = cx - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	aQ = l2 + 4
	if uint32(L-K) < uint32(l1) {
		goto H
	}
I:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto J
	}
	aZ = N & 65535
	if 16777215 < uint32(N) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	ai = aZ
	aj = F
	ak = F
	al = 1
x:
	h = l0
	g = l1
	O = al
	b = ai
	u = aj
	k = N
	v = ak
o:
	switch O {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	H = int32(uint32(k)>>16) & 255
	A = int32(uint32(k) >> 24)
	aq = u
	Q = k
	x = v
N:
	ar = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	if ar < H {
		goto O
	}
	R = H + x
	as = 1
	S = as - x
	T = H
	at = A*12 + H<<(uint(as)%32) + 22485040
	B = aq
P:
	if S == 1 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if be != cS {
		goto R
	}
	by = B + 4
	bz = 1
	bA = T + bz
	if ar+as != bA {
		S = S + bz
		T = bA
		at = at + 2
		B = by
		goto P
	}
	az = R + (ar ^ -1)
	aA = by
S:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(A*12)+uint32(_consts[23]))))
	bC = 94
	aB = base.I32_div_u_s(bB, bC)
	aC = bB - aB*bC
	bD = 1
	if aB&bD != 0 {
		goto T
	}
	if uint32(aC&65535) < 63 {
		goto U
	}
	bE = 33
V:
	bF = aC + bE + 32
W:
	aD = az + 2
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aE-W) < uint32(aD) {
		goto X
	}
	X = W
Y:
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(bF)
	c0 = int32(uint32(aB)>>(uint(bD)%32)) + 129
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X + 2
	p = aA
	q = az
	r = aA
	s = Q
	t = x
e:
	h = p
	g = q
	O = 0
	u = r
	k = s
	v = t
	goto o
m:
	m.G0 = c + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = w
	goto m
K:
	ai = aZ
	aj = l0
	ak = l1
	al = 2
	goto x
J:
	ai = F
	aj = F
	ak = F
	al = 0
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	w = L
	goto f
H:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aS = 1
	aT = L - aR - 16
	aU = int32(uint32(aT) >> (uint(aS) % 32))
	if uint32(l1) < uint32(aU) {
		goto aa
	}
	aV = l1
ab:
	aW = aV + aT
	ah = Fn9507(m, aR, aS, aW, 17)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	if ah == 0 {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ah
	aX = 16
	aY = ah + aX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY + aW
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K - cz + aY - aX
	goto I
aa:
	aV = aU
	goto ab
c:
	return
y:
	if uint32(J) <= 255 {
		goto ac
	}
	dw = Fn3738(m, l2, c+12, c+8, aP+2)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	if dw != 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cw = 8
	dy = J<<(uint(cw)%32) | int32(uint32(J)>>(uint(cw)%32))
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cv + 2
ad:
	p = ct
	q = aP
	r = u
	s = k
	t = v
	goto e
i:
	D = 22486192
	E = 3
ae:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if dr == b {
		goto af
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	if b == ds {
		goto ag
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(D+4))))
	if dt != b {
		goto ah
	}
	ag = E - 1
p:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[24]))))
	cs = dv
ai:
	J = cs
	aP = g
	ct = h
	goto y
q:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = dq
	goto f
n:
	if g == 0 {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	switch cp - 63610 {
	case 0:
		goto ak
	case 1, 2, 3:
		goto i
	case 4:
		goto al
	case 5:
		goto am
	default:
	}
	if cp != 8413 {
		goto i
	}
	if b == 22823 {
		o = 37
		goto g
	}
	if b == 23567 {
		goto an
	}
	if b != 25511 {
		goto i
	}
	o = 39
g:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[25]))))
	J = dp
	aP = g - 1
	ct = h + 4
	goto y
ao:
	ad = z - 2
	goto n
ap:
	ad = z - 1
	goto n
r:
	aM = g + 2
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aN-ab) < uint32(aM) {
		goto aq
	}
	ac = ab
ar:
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac + 2
	p = h
	q = g
	r = u
	s = k
	t = v
	goto e
a:
	if uint32(d) <= 32895 {
		goto as
	}
at:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dd
	Fn3937(m, b, 2749, l2)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	if uint32(g) <= uint32(aa-Z) {
		p = h
		q = g
		r = u
		s = k
		t = v
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b4 = 1
	b5 = aa - b3 - 16
	b6 = int32(uint32(b5) >> (uint(b4) % 32))
	if uint32(g) < uint32(b6) {
		goto au
	}
	b7 = g
av:
	b8 = b7 + b5
	aI = Fn9507(m, b3, b4, b8, 17)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto c
	}
	if aI != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	w = aa
	goto f
ax:
	d = 92
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	w = aE
	goto f
az:
	db = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = db
	goto q
s:
	if Y != 0 {
		d = Y
		goto a
	}
	switch b - 160 {
	case 0:
		d = b
		goto a
	case 1, 2, 3, 4:
		goto aA
	case 5:
		goto ax
	default:
	}
	if b == 65340 {
		aK = 385
		aL = 95
		goto r
	}
aA:
	if 8544 <= uint32(b) {
		goto aB
	}
	bZ = 0
	aG = b - 8457
	if 24 < uint32(aG) {
		d = bZ
		goto a
	}
	if int32(base.Ui32(int32(16786433))>>(uint(aG)%32))&1 == 0 {
		d = bZ
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[26])))
	f = da
b:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	b1 = 94
	b2 = base.I32_div_u_s(b0, b1)
	d = b2<<8 + (b0-b2*b1+33)&65535 + 8448
	goto a
aC:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[27]))))
	Y = c8
	goto s
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c2
	Fn3937(m, b, 2749, l2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c5
	c6 = Fn3738(m, l2, c+12, c+8, g)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto c
	}
	if c6 == 0 {
		p = h
		q = g
		r = ao
		s = k
		t = an
		goto e
	}
	goto m
d:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		H = 3
		A = j
		aq = ao
		Q = ap
		x = an
		goto N
	}
	O = 2
	u = ao
	k = ap
	v = an
	goto o
aD:
	if i <= 26376 {
		goto aE
	}
	if i == 26377 {
		goto aF
	}
	if i != 36001 {
		goto j
	}
	j = 11
	goto d
aG:
	switch i - 70 {
	case 0:
		j = 5
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto j
	case 18:
		goto aH
	default:
	}
	if i != 120 {
		goto j
	}
	j = 7
	goto d
M:
	if uint32(b) <= 1119 {
		goto aI
	}
	if uint32(b+-8192) <= 4351 {
		goto aJ
	}
	if uint32(b-19968) <= 20991 {
		goto aK
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(b) < uint32(a2) {
		P = a1
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(cD) <= uint32(b) {
		P = a1
		goto z
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32((b-a2)<<1)+uint32(_consts[30]))))
	P = cE
z:
	if 8192 <= uint32(b) {
		am = P
		goto A
	}
	Y = P
	goto s
L:
	if g == 0 {
		goto az
	}
	a0 = 1
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	h = h + 4
	g = g - a0
	O = a0
	b = cA
	goto o
aI:
	if b == 92 {
		d = 128
		goto a
	}
	if b != 169 {
		goto aC
	}
	d = 253
	goto a
A:
	y = 22486192
	z = 3
aL:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cF == b {
		goto aM
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if b == cG {
		goto ao
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(y+4))))
	if b == cH {
		goto ap
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	if b == cI {
		ad = z
		goto n
	}
	a3 = z + 4
	if a3 != 47 {
		y = y + 8
		z = a3
		goto aL
	}
	if 2 < uint32(b-63584) {
		Y = am
		goto s
	}
	if g == 0 {
		goto aN
	}
	an = g - 1
	ao = h + 4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	switch b - 63584 {
	case 0:
		goto aO
	case 1:
		goto aG
	default:
		goto aD
	}
k:
	am = G & 65535
	goto A
aP:
	G = 11293
	goto k
aJ:
	switch b - 8470 {
	case 0:
		goto aP
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto aQ
	case 12:
		G = 254
		goto k
	default:
	}
	if b == 8212 {
		G = 8509
		goto k
	}
aQ:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[31]))))
	G = cB
	goto k
aK:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[32]))))
	G = cC
	goto k
aM:
	ad = z - 3
	goto n
aN:
	if l3 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
	a4 = c + 8
	a5 = c + 12
aS:
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(a4)))
	w = cN
	goto f
aR:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cK
	Fn3937(m, b, 2749, l2)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	a4 = aQ
	a5 = l2
	goto aS
aO:
	if i <= 119 {
		goto aT
	}
	if i == 120 {
		goto aU
	}
	if i != 8595 {
		goto j
	}
	j = 4
	goto d
aU:
	j = 3
	goto d
aV:
	j = 2
	goto d
aW:
	j = 1
	goto d
aT:
	switch i - 84 {
	case 0:
		goto aW
	case 1, 2, 3:
		goto j
	case 4:
		goto aV
	default:
	}
	if i == 48 {
		j = 0
		goto d
	}
	goto j
aH:
	j = 6
	goto d
aE:
	if i == 88 {
		j = 8
		goto d
	}
	if i != 120 {
		goto j
	}
	j = 9
	goto d
aF:
	j = 10
	goto d
O:
	az = x
	aA = aq
	goto S
Q:
	if l3 != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A<<24 | R<<16 | b
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = cQ
	aw = cR
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	w = av
	goto f
aX:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(R) < 2 {
		av = a6
		aw = a7
		goto B
	}
	a8 = a6
	au = A*12 + 22485042
	a9 = R - 1
	ba = a7
aY:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	Fn3937(m, cO, 2749, l2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	bd = a9 - 1
	if bd != 0 {
		a8 = bb
		au = au + 2
		a9 = bd
		ba = bc
		goto aY
	}
	av = bb
	aw = bc
	goto B
R:
	I = 0 - S
	bf = B + 4
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 2 <= uint32(T) {
		goto aZ
	}
	bo = bg
	bp = bh
a0:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l2))) = bp
	Fn3937(m, be, 2749, l2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	if uint32(I) <= uint32(V-U) {
		p = bf
		q = I
		r = B
		s = Q
		t = x
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	br = 1
	bs = V - bq - 16
	bt = int32(uint32(bs) >> (uint(br) % 32))
	if uint32(I) < uint32(bt) {
		goto a1
	}
	bu = I
a2:
	bv = bu + bs
	ay = Fn9507(m, bq, br, bv, 17)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	if ay != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	w = V
	goto f
aZ:
	ax = A*12 + 22485042
	bi = bg
	bj = 1
	bk = bh
a4:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	Fn3937(m, cT, 2749, l2)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = bj + 1
	if T != bn {
		ax = ax + 2
		bi = bl
		bj = bn
		bk = bm
		goto a4
	}
	bo = bl
	bp = bm
	goto a0
a1:
	bu = bt
	goto a2
a3:
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ay
	bw = 16
	bx = ay + bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx + bv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U - cX + bx - bw
	p = bf
	q = I
	r = B
	s = Q
	t = x
	goto e
T:
	bF = aC - 97
	goto W
U:
	bE = 32
	goto V
X:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bH = 1
	bI = aE - bG - 16
	bJ = int32(uint32(bI) >> (uint(bH) % 32))
	if uint32(aD) < uint32(bJ) {
		goto a5
	}
	bK = aD
a6:
	bL = bK + bI
	aF = Fn9507(m, bG, bH, bL, 17)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	if aF == 0 {
		goto ay
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aF
	bM = 16
	bN = aF + bM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + bL
	X = W - cZ + bN - bM
	goto Y
a5:
	bK = bJ
	goto a6
t:
	f = 22486556
	goto b
a7:
	if b != 12436 {
		d = e
		goto a
	}
	goto t
u:
	f = 22486552
	goto b
v:
	f = 22486548
	goto b
C:
	f = 22486544
	goto b
w:
	f = 22486540
	goto b
D:
	f = 22486536
	goto b
E:
	f = 22486532
	goto b
F:
	f = 22486528
	goto b
a8:
	f = 22486524
	goto b
G:
	f = 22486520
	goto b
a9:
	if b != 8895 {
		d = e
		goto a
	}
	f = 22486516
	goto b
ba:
	f = 22486512
	goto b
bb:
	f = 22486508
	goto b
bc:
	f = 22486504
	goto b
bd:
	f = 22486500
	goto b
be:
	f = 22486496
	goto b
bf:
	f = 22486492
	goto b
bg:
	f = 22486488
	goto b
bh:
	f = 22486484
	goto b
bi:
	switch b - 12292 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		d = e
		goto a
	case 25:
		f = 22486544
		goto b
	case 27:
		goto v
	case 28:
		goto u
	default:
	}
	if b == 12436 {
		goto t
	}
	d = e
	goto a
bj:
	switch b - 9742 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		d = e
		goto a
	case 14:
		f = 22486524
		goto b
	case 15:
		goto F
	case 16:
		goto E
	case 17:
		goto D
	default:
	}
	switch b - 12292 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		d = e
		goto a
	case 25:
		goto C
	case 27:
		goto v
	case 28:
		goto u
	default:
	}
	if b == 12436 {
		goto t
	}
	d = e
	goto a
bk:
	if b <= 9741 {
		goto bl
	}
	switch b - 9742 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		d = e
		goto a
	case 14:
		goto a8
	case 15:
		goto F
	case 16:
		goto E
	case 17:
		goto D
	default:
	}
	switch b - 12292 {
	case 0:
		goto w
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		d = e
		goto a
	case 25:
		goto C
	case 27:
		goto v
	case 28:
		goto u
	default:
		goto a7
	}
aB:
	if uint32(b) <= 8555 {
		l = -8544
		n = 22486400
		goto h
	}
	e = 0
	if uint32(b) < 8560 {
		d = e
		goto a
	}
	if uint32(b) < 8572 {
		l = -8560
		n = 22486406
		goto h
	}
	if uint32(b) < 9312 {
		goto bk
	}
	if uint32(b) < 9332 {
		l = -9312
		n = 22486412
		goto h
	}
	if uint32(b) < 9352 {
		l = -9332
		n = 22486418
		goto h
	}
	if uint32(b) < 9361 {
		l = -9352
		n = 22486424
		goto h
	}
	if uint32(b) < 9372 {
		d = e
		goto a
	}
	if uint32(b) < 9398 {
		l = -9372
		n = 22486430
		goto h
	}
	if uint32(b) < 10102 {
		goto bm
	}
	if uint32(b) < 10111 {
		l = -10102
		n = 22486436
		goto h
	}
	if uint32(b) < 12535 {
		goto bi
	}
	if uint32(b) < 12539 {
		l = -12535
		n = 22486442
		goto h
	}
	if uint32(b) < 12964 {
		goto bn
	}
	if 12969 < uint32(b) {
		goto bo
	}
	l = -12964
	n = 22486448
h:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	bO = c9 + (l + b)
	bP = 94
	bQ = base.I32_div_u_s(bO, bP)
	d = bQ<<8 | (bO - bQ*bP) + 8481
	goto a
l:
	bW = 65535
	bX = 94
	bY = base.I32_div_u_s(C&bW, bX)
	d = bY<<8 + (C-bY*bX+33)&bW + 8448
	goto a
bp:
	if uint32(b-65093) < 4294967275 {
		d = e
		goto a
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[33]))))
	if bV == 0 {
		d = e
		goto a
	}
	C = bV
	goto l
bn:
	if uint32(b) < 12842 {
		d = e
		goto a
	}
	if uint32(b) <= 12867 {
		goto bq
	}
	if uint32(b-12959) < 4294967287 {
		d = e
		goto a
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[34]))))
	if bU != 0 {
		C = bU
		goto l
	}
	d = e
	goto a
bm:
	if uint32(b) < 9824 {
		goto bj
	}
	if 9831 < uint32(b) {
		d = e
		goto a
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[35]))))
	if bS == 0 {
		d = e
		goto a
	}
	C = bS
	goto l
bo:
	if uint32(b) < 13056 {
		d = e
		goto a
	}
	if 13268 < uint32(b) {
		goto bp
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[36]))))
	if bR != 0 {
		C = bR
		goto l
	}
	d = e
	goto a
bq:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[37]))))
	if bT != 0 {
		C = bT
		goto l
	}
	d = e
	goto a
bl:
	switch b - 8644 {
	case 0:
		f = 22486480
		goto b
	case 1:
		goto bh
	case 2:
		goto bg
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		d = e
		goto a
	case 34:
		goto bf
	case 35:
		goto be
	case 36:
		goto bd
	case 37:
		goto bc
	default:
	}
	switch b - 8735 {
	case 0:
		goto bb
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		d = e
		goto a
	case 15:
		goto ba
	default:
		goto a9
	}
br:
	if uint32(d) <= 255 {
		goto bs
	}
	if uint32(d) < 24320 {
		goto bt
	}
	cc = 177
bu:
	cd = int32(uint32(int32(uint32(d)>>8)+511)>>1) + cc
	aJ = d & 255
	if d&256 != 0 {
		aK = cd
		aL = aJ - base.B2i32(uint32(aJ) < 96) + 32
		goto r
	}
	aK = cd
	aL = aJ + 126
	goto r
as:
	aH = 0
	if base.B2i32(d == aH)&base.B2i32(b != aH) == aH {
		goto br
	}
	goto at
au:
	b7 = b6
	goto av
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aI
	b9 = 16
	ca = aI + b9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca + b8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z - dg + ca - b9
	p = h
	q = g
	r = u
	s = k
	t = v
	goto e
bs:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cb + 1
	p = h
	q = g
	r = u
	s = k
	t = v
	goto e
bt:
	cc = 113
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	w = aN
	goto f
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cf = 1
	cg = aN - ce - 16
	ch = int32(uint32(cg) >> (uint(cf) % 32))
	if uint32(aM) < uint32(ch) {
		goto bw
	}
	ci = aM
bx:
	cj = ci + cg
	aO = Fn9507(m, ce, cf, cj, 17)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	if aO == 0 {
		goto bv
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aO
	ck = 16
	cl = aO + ck
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl + cj
	ac = ab - di + cl - ck
	goto ar
bw:
	ci = ch
	goto bx
aj:
	if l3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
		dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = dm
		goto q
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[24]))))
	dj = Fn3738(m, l2, c+12, c+8, 2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	if dj != 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = 8
	dl = cm<<(uint(co)%32) | int32(uint32(cm&65280)>>(uint(co)%32))
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(dl)
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn + 2
	goto q
al:
	ae = 22486192
	af = 0
by:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if b == dn {
		o = af
		goto g
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(ae+2))))
	if do != b {
		goto bz
	}
	o = af + 1
	goto g
bA:
	o = 36
	goto g
bB:
	o = 35
	goto g
an:
	o = 38
	goto g
ak:
	if 4 <= uint32(b-8678) {
		goto i
	}
	o = b - 8638
	goto g
am:
	switch b - 65351 {
	case 0:
		goto bB
	case 1, 2, 3, 4, 5:
		goto i
	case 6:
		goto bA
	default:
	}
	if b != 8230 {
		goto i
	}
	o = 34
	goto g
bz:
	cq = af + 2
	if cq == 34 {
		goto i
	}
	ae = ae + 4
	af = cq
	goto by
ag:
	ag = E - 2
	goto p
af:
	ag = E - 3
	goto p
ah:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(D+6))))
	if b == du {
		ag = E
		goto p
	}
	cr = E + 4
	if cr != 47 {
		D = D + 8
		E = cr
		goto ae
	}
	cs = am
	goto ai
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cu + 1
	goto ad
}
func Fn4848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, bb, bc, bd, be, bf, bg, bh, b, bi, bj, bk, bl, v, bm, bn int32
	var bo, bp, bq, br, bs, bt, c, bu, bv, bw, d, bx, by, bz, bA, bB int32
	var w, bC, e, bD, bE, bF, bG, bH, x, y, bI, f, bJ, bK, bL, bM int32
	var bN, z, A, B, bO, g, bP, bQ, bR, bS, bT, C, bU, h, bV, bW int32
	var bX, bY, bZ, D, E, b0, i, b1, b2, b3, b4, b5, F, b6, j, b7 int32
	var b8, b9, ca, cb, G, cc, k, cd, ce, cf, cg, ch, H, I, J, ci int32
	var l, cj, ck, cl, cm, cn, K, L, co, n, cp, cq, cr, cs, ct, N int32
	var cu, o, cv, cw, cx, cy, cz, O, cA, p, cB, cC, cD, cE, cF, P int32
	var cG, q, cH, cI, cJ, cK, cL, Q, R, cM, r, cN, cO, cP, cQ, cR int32
	var S, cS, s, cT, cU, cV, cW, cX, T, U, cY, t, cZ, c0, c1, c2 int32
	var c3, V, c4, W, c5, c6, X, c7, Y, c8, c9, da, db, dc, dd, de int32
	var df, u, dg, dh, di, Z, dj, dk, aa, dl, ab, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, ac, ad, dv, dw, ae, af, dx, dy, ag, ah, dz, dA int32
	var ai, aj, dB, dC, ak, al, dD, dE, am, an, dF, dG, ao, ap, dH, dI int32
	var aq, ar, dJ, dK, as, at, dL, dM, au, av, dN, dO, aw, ax, dP, dQ int32
	var ay, az, dR, dS, aA, aB, dT, dU, aC, aD, dV, dW, aE, aF, dX, dY int32
	var aG, aH, dZ, d0, aI, aJ, d1, d2, aK, aL, d3, d4, aM, aN, d5, d6 int32
	var aO, aP, d7, d8, aQ, aR, d9, ea, aS, aT, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var eo, ep, eq, er, es, et, eu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bd, bf, by, bE, bK, bQ, bW, b2, b8, ce, ck, cq, cw, cC, cI, cO
	_, _, _, _ = cU, c0, c8, dm
	ba = m.G0
	m.G0 = ba - 32
	bb = m.G0
	if bb < 0 {
		goto r
	}
	Fn11412(m, 22785904, l1, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 25639616
	be = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[39])) = be
	*(*int32)(unsafe.Add(a, _consts[38])) = 3685
	bf = 25648908
	bg = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = 3686
	*(*int32)(unsafe.Add(a, _consts[41])) = bg
	bh = m.G0
	b = bh - 880
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, _consts[42]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	bj = *(*int32)(unsafe.Add(a, _consts[43]))
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, 8647920, 13, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bk
	bm = Fn9623(m, b+548, bi, v)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = bm
	bo = *(*int32)(unsafe.Add(a, _consts[45]))
	bp = *(*int32)(unsafe.Add(a, _consts[46]))
	bq = *(*int32)(unsafe.Add(a, _consts[47]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	br = *(*int32)(unsafe.Add(a, _consts[43]))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, 8621601, 4, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 22772832
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bs
	c = Fn9623(m, b+548, bq, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn9624(m, c, 2, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 8192
	bw = *(*int32)(unsafe.Add(a, _consts[43]))
	d = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, 9191459, 3, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aU
	by = Fn9648(m, c, d, b+528, 1, 0, b+136)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bA&64 != 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	w = bB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	Fn28045(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 4096
	bC = *(*int32)(unsafe.Add(a, _consts[43]))
	e = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, 9008179, 2, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aV
	bE = Fn9648(m, c, e, b+504, 1, 0, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bG&64 != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	x = bH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto c
	}
	Fn28045(m, e)
	a = m.M
c:
	y = 4
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[43]))
	f = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, 9110303, y, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aW
	bK = Fn9648(m, c, f, b+480, 1, 0, b+120)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bM&64 != 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bN - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto d
	}
	Fn28045(m, f)
	a = m.M
d:
	A = 4
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = A
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = B
	bO = *(*int32)(unsafe.Add(a, _consts[43]))
	g = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, 9063556, A, B)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aX
	bQ = Fn9648(m, c, g, b+456, 1, 0, b+112)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bS&64 != 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	C = bT - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto e
	}
	Fn28045(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 2
	bU = *(*int32)(unsafe.Add(a, _consts[43]))
	h = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, 9063445, 3, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aY
	bW = Fn9648(m, c, h, b+432, 1, 0, b+104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bY&64 != 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	D = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto f
	}
	Fn28045(m, h)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 4
	E = 3
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = E
	b0 = *(*int32)(unsafe.Add(a, _consts[43]))
	i = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, 9066479, E, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aZ
	b2 = Fn9648(m, c, i, b+408, 1, 0, b+96)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b4&64 != 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	F = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto g
	}
	Fn28045(m, i)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 61440
	b6 = *(*int32)(unsafe.Add(a, _consts[43]))
	j = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, 9124241, 10, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	b8 = Fn9648(m, c, j, b+384, 1, 0, b+88)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ca&64 != 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	G = cb - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto h
	}
	Fn28045(m, j)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	cc = *(*int32)(unsafe.Add(a, _consts[43]))
	k = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, 9067211, 3, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a1
	ce = Fn9648(m, c, k, b+360, 1, 0, b+80)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if cg&64 != 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	H = ch - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto i
	}
	Fn28045(m, k)
	a = m.M
i:
	I = 4
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = I
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = J
	ci = *(*int32)(unsafe.Add(a, _consts[43]))
	l = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, 9042596, I, J)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a2
	ck = Fn9648(m, c, l, b+336, 1, 0, b+72)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cm&64 != 0 {
		goto j
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	K = cn - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto j
	}
	Fn28045(m, l)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 4
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
	co = *(*int32)(unsafe.Add(a, _consts[43]))
	n = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, 9176621, 3, L)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	cq = Fn9648(m, c, n, b+312, 1, 0, b - -64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cs&64 != 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	N = ct - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto k
	}
	Fn28045(m, n)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 16
	cu = *(*int32)(unsafe.Add(a, _consts[43]))
	o = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, 9079971, 7, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a4
	cw = Fn9648(m, c, o, b+288, 1, 0, b+56)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if cy&64 != 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	O = cz - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto l
	}
	Fn28045(m, o)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 17
	cA = *(*int32)(unsafe.Add(a, _consts[43]))
	p = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, 9170258, 14, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a5
	cC = Fn9648(m, c, p, b+264, 1, 0, b+48)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if cE&64 != 0 {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	P = cF - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto m
	}
	Fn28045(m, p)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 18
	cG = *(*int32)(unsafe.Add(a, _consts[43]))
	q = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, 9194436, 14, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	a6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a6
	cI = Fn9648(m, c, q, b+240, 1, 0, b+40)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if cK&64 != 0 {
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = cL - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto n
	}
	Fn28045(m, q)
	a = m.M
n:
	R = 4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 2
	cM = *(*int32)(unsafe.Add(a, _consts[43]))
	r = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, 9203405, R, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a7
	cO = Fn9648(m, c, r, b+216, 1, 0, b+32)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cQ&64 != 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)))
	S = cR - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	if S != 0 {
		goto o
	}
	Fn28045(m, r)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 3
	cS = *(*int32)(unsafe.Add(a, _consts[43]))
	s = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, 9172866, 6, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a8
	cU = Fn9648(m, c, s, b+192, 1, 0, b+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cW&64 != 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	T = cX - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	if T != 0 {
		goto p
	}
	Fn28045(m, s)
	a = m.M
p:
	U = 4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	cY = *(*int32)(unsafe.Add(a, _consts[43]))
	t = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, 9194721, 6, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a9
	c0 = Fn9648(m, c, t, b+168, 1, 0, b+16)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if c2&64 != 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	V = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto q
	}
	Fn28045(m, t)
	a = m.M
q:
	c4 = Fn11258(m, c+44, 8696270, 21)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, _consts[48]))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+328))
	X = 0
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = 2
	c8 = Fn9728(m, W+32, c6, X, base.B2i32(c7 != Y), Y, X)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	da = *(*int32)(unsafe.Add(a, _consts[45]))
	db = *(*int32)(unsafe.Add(a, _consts[46]))
	dc = *(*int32)(unsafe.Add(a, _consts[47]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	dd = *(*int32)(unsafe.Add(a, _consts[43]))
	de = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, 9000070, 8, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 22776432
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = de
	u = Fn9623(m, b+548, dc, 0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	Fn9624(m, u, 2, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn11258(m, u+44, 8696270, 21)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, _consts[48]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+328))
	aa = 0
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = 2
	dm = Fn9728(m, Z+32, dk, aa, base.B2i32(dl != ab), ab, aa)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = u
	do = *(*int32)(unsafe.Add(a, _consts[51]))
	base.MemoryFill(m, b+548, int32(0), int32(332))
	dp = *(*int32)(unsafe.Add(a, _consts[43]))
	dq = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, 8639967, 12, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = 22778544
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dq
	ds = Fn9623(m, b+548, do, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = ds
	m.G0 = b + 880
	*(*int32)(unsafe.Add(a, _consts[53])) = 0
	du = *(*int32)(unsafe.Add(a, _consts[54]))
	ac = Fn11258(m, du, 8685441, 5)
	a = m.M
	if ac != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	dw = *(*int32)(unsafe.Add(a, _consts[54]))
	ae = Fn11258(m, dw, 8502895, 17)
	a = m.M
	if ae != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	dy = *(*int32)(unsafe.Add(a, _consts[54]))
	ag = Fn11258(m, dy, 8831306, 7)
	a = m.M
	if ag != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	dA = *(*int32)(unsafe.Add(a, _consts[54]))
	ai = Fn11258(m, dA, 8722293, 7)
	a = m.M
	if ai != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	dC = *(*int32)(unsafe.Add(a, _consts[54]))
	ak = Fn11258(m, dC, 8594678, 6)
	a = m.M
	if ak != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	dE = *(*int32)(unsafe.Add(a, _consts[54]))
	am = Fn11258(m, dE, 8594523, 7)
	a = m.M
	if am != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	dG = *(*int32)(unsafe.Add(a, _consts[54]))
	ao = Fn11258(m, dG, 8499881, 11)
	a = m.M
	if ao != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	dI = *(*int32)(unsafe.Add(a, _consts[54]))
	aq = Fn11258(m, dI, 8528421, 9)
	a = m.M
	if aq != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	dK = *(*int32)(unsafe.Add(a, _consts[54]))
	as = Fn11258(m, dK, 8851825, 9)
	a = m.M
	if as != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	dM = *(*int32)(unsafe.Add(a, _consts[54]))
	au = Fn11258(m, dM, 8773134, 8)
	a = m.M
	if au != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	dO = *(*int32)(unsafe.Add(a, _consts[54]))
	aw = Fn11258(m, dO, 8603274, 9)
	a = m.M
	if aw != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[54]))
	ay = Fn11258(m, dQ, 8624626, 9)
	a = m.M
	if ay != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	dS = *(*int32)(unsafe.Add(a, _consts[54]))
	aA = Fn11258(m, dS, 8820466, 9)
	a = m.M
	if aA != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	dU = *(*int32)(unsafe.Add(a, _consts[54]))
	aC = Fn11258(m, dU, 8820203, 9)
	a = m.M
	if aC != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	dW = *(*int32)(unsafe.Add(a, _consts[54]))
	aE = Fn11258(m, dW, 8820456, 9)
	a = m.M
	if aE != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[54]))
	aG = Fn11258(m, dY, 8808400, 8)
	a = m.M
	if aG != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[54]))
	aI = Fn11258(m, d0, 8837398, 11)
	a = m.M
	if aI != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[54]))
	aK = Fn11258(m, d2, 8841777, 11)
	a = m.M
	if aK != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[54]))
	aM = Fn11258(m, d4, 8837256, 13)
	a = m.M
	if aM != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[73])) = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[54]))
	aO = Fn11258(m, d6, 8493798, 5)
	a = m.M
	if aO != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[54]))
	aQ = Fn11258(m, d8, 8493849, 4)
	a = m.M
	if aQ != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	ea = *(*int32)(unsafe.Add(a, _consts[54]))
	aS = Fn11258(m, ea, 8831081, 8)
	a = m.M
	if aS != 0 {
		goto ai
	}
aj:
	ec = 0
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(ec)
	ed = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[77])) = ed
	eo = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[78])) = eo
	ep = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[79])) = ep
	eq = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[80])) = eq
	er = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[81])) = er
	es = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, _consts[82])) = es
	et = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[83])) = et
	eu = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, _consts[84])) = eu
	ee = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ee
	ef = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[86])) = ef
	eg = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[87])) = eg
	eh = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[88])) = eh
	ei = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ei
	ej = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ej
	ek = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[91])) = ek
	el = Fn9260(m, 8621488, 22786220)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = m.G0
	m.G0 = en + 32
	return el
r:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
s:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, _consts[53])) = dv
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = 3579
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	dx = *(*int32)(unsafe.Add(a, uint32(af)+56))
	*(*int32)(unsafe.Add(a, _consts[55])) = dx
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = 3580
	goto v
w:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	dz = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	*(*int32)(unsafe.Add(a, _consts[56])) = dz
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = 3581
	goto x
y:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	dB = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, _consts[57])) = dB
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = 3582
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+56))
	*(*int32)(unsafe.Add(a, _consts[58])) = dD
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = 3583
	goto B
C:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	dF = *(*int32)(unsafe.Add(a, uint32(an)+56))
	*(*int32)(unsafe.Add(a, _consts[59])) = dF
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = 3584
	goto D
E:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	*(*int32)(unsafe.Add(a, _consts[60])) = dH
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = 3585
	goto F
G:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	*(*int32)(unsafe.Add(a, _consts[61])) = dJ
	*(*int32)(unsafe.Add(a, uint32(ar)+56)) = 3586
	goto H
I:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	dL = *(*int32)(unsafe.Add(a, uint32(at)+56))
	*(*int32)(unsafe.Add(a, _consts[62])) = dL
	*(*int32)(unsafe.Add(a, uint32(at)+56)) = 3587
	goto J
K:
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	dN = *(*int32)(unsafe.Add(a, uint32(av)+56))
	*(*int32)(unsafe.Add(a, _consts[63])) = dN
	*(*int32)(unsafe.Add(a, uint32(av)+56)) = 3588
	goto L
M:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	dP = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	*(*int32)(unsafe.Add(a, _consts[64])) = dP
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = 3589
	goto N
O:
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+56))
	*(*int32)(unsafe.Add(a, _consts[65])) = dR
	*(*int32)(unsafe.Add(a, uint32(az)+56)) = 3590
	goto P
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	dT = *(*int32)(unsafe.Add(a, uint32(aB)+56))
	*(*int32)(unsafe.Add(a, _consts[66])) = dT
	*(*int32)(unsafe.Add(a, uint32(aB)+56)) = 3591
	goto R
S:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	*(*int32)(unsafe.Add(a, _consts[67])) = dV
	*(*int32)(unsafe.Add(a, uint32(aD)+56)) = 3592
	goto T
U:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	dX = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	*(*int32)(unsafe.Add(a, _consts[68])) = dX
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = 3593
	goto V
W:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	*(*int32)(unsafe.Add(a, _consts[69])) = dZ
	*(*int32)(unsafe.Add(a, uint32(aH)+56)) = 3594
	goto X
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	*(*int32)(unsafe.Add(a, _consts[70])) = d1
	*(*int32)(unsafe.Add(a, uint32(aJ)+56)) = 3595
	goto Z
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	d3 = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	*(*int32)(unsafe.Add(a, _consts[71])) = d3
	*(*int32)(unsafe.Add(a, uint32(aL)+56)) = 3596
	goto ab
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)+56))
	*(*int32)(unsafe.Add(a, _consts[72])) = d5
	*(*int32)(unsafe.Add(a, uint32(aN)+56)) = 3597
	goto ad
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	d7 = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	*(*int32)(unsafe.Add(a, _consts[73])) = d7
	*(*int32)(unsafe.Add(a, uint32(aP)+56)) = 3598
	goto af
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	*(*int32)(unsafe.Add(a, _consts[74])) = d9
	*(*int32)(unsafe.Add(a, uint32(aR)+56)) = 3599
	goto ah
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	eb = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	*(*int32)(unsafe.Add(a, _consts[75])) = eb
	*(*int32)(unsafe.Add(a, uint32(aT)+56)) = 3600
	goto aj
}
func Fn6331(m *base.Module, l0 int32, l1 int32) {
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
	Fn8929(m, bv, 8192, 8913229, bv)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, _consts[92]))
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
	fj = Fn9565(m, fi, 9289468, b+16)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == -1 {
		goto b
	}
	ag = 2
	fl = *(*int32)(unsafe.Add(a, _consts[93]))
	if fl == ag {
		goto z
	}
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if fn == 1 {
		goto A
	}
	Fn7324(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, _consts[95]))
	if fq != 22853736 {
		goto B
	}
C:
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if fD != 0 {
		goto D
	}
E:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+704))
	*(*int32)(unsafe.Add(a, _consts[96])) = bx
	fF = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, _consts[97])) = fF
	ah = *(*int32)(unsafe.Add(a, uint32(b)+696))
	*(*int32)(unsafe.Add(a, _consts[98])) = ah
	if bx&65280 != 0 {
		goto F
	}
G:
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if fH != 0 {
		goto H
	}
I:
	by = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, _consts[99])) = by
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+628))
	*(*int32)(unsafe.Add(a, _consts[100])) = fJ
	ai = *(*int32)(unsafe.Add(a, uint32(b)+624))
	*(*int32)(unsafe.Add(a, _consts[101])) = ai
	if by&65280 != 0 {
		goto J
	}
K:
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if fL != 0 {
		goto L
	}
M:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, _consts[102])) = bz
	fN = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, _consts[103])) = fN
	aj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	*(*int32)(unsafe.Add(a, _consts[104])) = aj
	if bz&65280 != 0 {
		goto N
	}
O:
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if fP != 0 {
		goto P
	}
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, _consts[105])) = bA
	fR = *(*int32)(unsafe.Add(a, uint32(b)+484))
	*(*int32)(unsafe.Add(a, _consts[106])) = fR
	ak = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, _consts[107])) = ak
	if bA&65280 != 0 {
		goto R
	}
S:
	fT = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if fT != 0 {
		goto T
	}
U:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, _consts[108])) = bB
	fV = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, _consts[109])) = fV
	al = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, _consts[110])) = al
	if bB&65280 != 0 {
		goto V
	}
W:
	fX = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if fX != 0 {
		goto X
	}
Y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, _consts[111])) = bC
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, _consts[112])) = fZ
	am = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, _consts[113])) = am
	if bC&65280 != 0 {
		goto Z
	}
aa:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if f1 == 0 {
		goto i
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if f2 != 0 {
		goto ab
	}
ac:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, _consts[114])) = bD
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, _consts[115])) = f4
	an = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, _consts[116])) = an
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
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if f7 != 0 {
		goto ad
	}
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, _consts[117])) = bE
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, _consts[118])) = f9
	ao = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, _consts[119])) = ao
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
	gc = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if gc != 0 {
		goto af
	}
l:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, _consts[120])) = bF
	ge = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, _consts[121])) = ge
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, _consts[122])) = ap
	if bF&65280 == 0 {
		goto k
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf + 1
k:
	gg = 0
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(gg)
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
	bI = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 616
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 544
	bJ = Fn9565(m, as, 8990917, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == -1 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, _consts[93]))
	if bL == 2 {
		goto ag
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if bN != 1 {
		goto ah
	}
	Fn6320(m, 8462390)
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
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if bP != 0 {
		goto aj
	}
ak:
	bR = Fn11261(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 775
	bT = 25551720
	*(*int32)(unsafe.Add(a, _consts[98])) = bR
	at = *(*int32)(unsafe.Add(a, uint32(b)+616))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
	bV = *(*int32)(unsafe.Add(a, _consts[98]))
	bW = Fn11308(m, bV, at)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	r = Fn9464(m)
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
	Fn9596(m, 25551720, r)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if b1 != 0 {
		goto al
	}
am:
	b3 = Fn11261(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 775
	b5 = 25551736
	*(*int32)(unsafe.Add(a, _consts[101])) = b3
	av = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6 + 1
	b7 = *(*int32)(unsafe.Add(a, _consts[101]))
	b8 = Fn11308(m, b7, av)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	i = Fn9464(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+21)) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cc
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(cd)
	Fn9596(m, 25551736, i)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if cf != 0 {
		goto an
	}
ao:
	ch = Fn11261(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = 775
	cj = 25551752
	*(*int32)(unsafe.Add(a, _consts[104])) = ch
	ax = *(*int32)(unsafe.Add(a, uint32(b)+616))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	ck = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ck + 1
	cl = *(*int32)(unsafe.Add(a, _consts[104]))
	cm = Fn11308(m, cl, ax)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	s = Fn9464(m)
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
	Fn9596(m, 25551752, s)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if cr != 0 {
		goto ap
	}
aq:
	ct = Fn11261(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 775
	cv = 25551768
	*(*int32)(unsafe.Add(a, _consts[107])) = ct
	az = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
	cx = *(*int32)(unsafe.Add(a, _consts[107]))
	cy = Fn11308(m, cx, az)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	j = Fn9464(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cC
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(cD)
	Fn9596(m, 25551768, j)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if cF != 0 {
		goto ar
	}
as:
	cH = Fn11261(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = 775
	cJ = 25551784
	*(*int32)(unsafe.Add(a, _consts[110])) = cH
	aB = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cK + 1
	cL = *(*int32)(unsafe.Add(a, _consts[110]))
	cM = Fn11308(m, cL, aB)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	k = Fn9464(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+23)) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cQ
	cR = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(k)+19)) = cR
	Fn9596(m, 25551784, k)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if cT != 0 {
		goto at
	}
au:
	cV = Fn11261(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = 775
	cX = 25551800
	*(*int32)(unsafe.Add(a, _consts[113])) = cV
	aD = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	cY = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = cY + 1
	cZ = *(*int32)(unsafe.Add(a, _consts[113]))
	c0 = Fn11308(m, cZ, aD)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	t = Fn9464(m)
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
	Fn9596(m, 25551800, t)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if c9 != 0 {
		goto av
	}
aw:
	l = c8 + 44
	d = Fn9465(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(dc)
	dd = int32(*(*uint16)(unsafe.Add(a, _consts[131])))
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(dd)
	gh = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gh
	de = *(*int32)(unsafe.Add(a, uint32(b)+616))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	v = *(*int32)(unsafe.Add(a, uint32(df)+16))
	n = *(*int32)(unsafe.Add(a, _consts[133]))
	if v != n {
		goto ax
	}
ay:
	di = Fn11261(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 775
	dk = 25551816
	*(*int32)(unsafe.Add(a, _consts[116])) = di
	aL = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = dl + 1
	dm = *(*int32)(unsafe.Add(a, _consts[116]))
	dn = Fn11308(m, dm, aL)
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
	Fn9596(m, 25551816, d)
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
	Fn9443(m, d)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
o:
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if dM != 0 {
		goto aB
	}
aC:
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if dO != 0 {
		goto aD
	}
aE:
	e = Fn9465(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(dR)
	gi = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gi
	dS = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(dS)
	f = Fn9465(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(dU)
	gj = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(f)+23)) = gj
	gk = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gk
	dV = *(*int32)(unsafe.Add(a, uint32(b)+616))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	A = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	if A != o {
		goto aF
	}
aG:
	dZ = Fn11261(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 775
	d1 = 25551832
	*(*int32)(unsafe.Add(a, _consts[119])) = dZ
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+616))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = d2 + 1
	d3 = *(*int32)(unsafe.Add(a, _consts[119]))
	d4 = Fn11308(m, d3, a3)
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
	Fn9596(m, 25551832, e)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
aJ:
	ew = Fn11261(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 775
	ey = 25551848
	*(*int32)(unsafe.Add(a, _consts[122])) = ew
	bk = *(*int32)(unsafe.Add(a, uint32(b)+616))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ez = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ez + 1
	eA = *(*int32)(unsafe.Add(a, _consts[122]))
	eB = Fn11308(m, eA, bk)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	p = Fn9465(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+31)) = uint8(eE)
	gl = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(p)+23)) = gm
	Fn9596(m, 25551848, p)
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
	Fn9443(m, e)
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
	Fn9443(m, f)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
q:
	bo = 1
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(bo)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	if eM == bo {
		goto aL
	}
	Fn7324(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
aM:
	e2 = *(*int32)(unsafe.Add(a, _consts[93]))
	if e2 == 2 {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[95]))
	if e3 == 22853736 {
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[48]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+140))
	g = Fn9466(m)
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
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(e8)
	gr = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gs
	e9 = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = e9
	fa = Fn11415(m, g, e5)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = 0
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(fc)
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
	Fn9443(m, g)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
ag:
	Fn6322(m, 2, 8777072)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ai
aj:
	Fn11805(m, 25551720)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ak
al:
	Fn11805(m, 25551736)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto am
an:
	Fn11805(m, 25551752)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ao
ap:
	Fn11805(m, 25551768)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aq
ar:
	Fn11805(m, 25551784)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto as
at:
	Fn11805(m, 25551800)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto au
av:
	Fn11805(m, 25551816)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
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
	dx = Fn28009(m, z+16, d+16, aQ)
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
	Fn8929(m, aV, 8192, 8913491, aV)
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
	ds = Fn11774(m, d)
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
	dy = Fn11261(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 775
	dA = 25551816
	*(*int32)(unsafe.Add(a, _consts[116])) = dy
	aT = *(*int32)(unsafe.Add(a, uint32(b)+616))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	dB = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = dB + 1
	dC = *(*int32)(unsafe.Add(a, _consts[116]))
	dD = Fn11308(m, dC, aT)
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
	Fn9596(m, 25551816, d)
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
	Fn11805(m, 25551832)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	goto aC
aD:
	Fn11805(m, 25551848)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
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
	ee = Fn28009(m, E+16, e+16, a8)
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
	Fn8929(m, bd, 8192, 8913610, bd)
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
	ev = Fn28009(m, G+16, f+16, bh)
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
	d9 = Fn11774(m, e)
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
	ef = Fn11261(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 775
	eh = 25551832
	*(*int32)(unsafe.Add(a, _consts[119])) = ef
	bb = *(*int32)(unsafe.Add(a, uint32(b)+616))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ei = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ei + 1
	ej = *(*int32)(unsafe.Add(a, _consts[119]))
	ek = Fn11308(m, ej, bb)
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
	Fn9596(m, 25551832, e)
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
	eq = Fn11774(m, f)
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
	eN = *(*int32)(unsafe.Add(a, _consts[54]))
	bp = Fn11258(m, eN, 8641493, 25)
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
	br = *(*int32)(unsafe.Add(a, _consts[145]))
	if br == 0 {
		goto bn
	}
	af = br
bo:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if eT&128 != 0 {
		goto bp
	}
	eW = Fn9465(m)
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
	eZ = Fn11300(m, af, 8641519, 16, u)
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
	bs = Fn9467(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = bs
	bt = 0
	Fn11260(m, bs, bt, 5667, bt)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, _consts[145]))
	af = eS
	goto bo
bp:
	eU = Fn9441(m, 28)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	q = eU
	goto bq
z:
	Fn6322(m, 2, 8777072)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	aq = ag
	goto m
A:
	Fn6320(m, 8462390)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aq = ag
	goto m
B:
	fr = *(*int32)(unsafe.Add(a, _consts[48]))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+140))
	h = Fn9466(m)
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
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(fv)
	gt = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gu
	fw = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = fw
	fx = Fn11415(m, h, fs)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = 0
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(fz)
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
	Fn9443(m, h)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
x:
	goto C
D:
	Fn11805(m, 25551720)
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
	Fn11805(m, 25551736)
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
	Fn11805(m, 25551752)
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
	Fn11805(m, 25551768)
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
	Fn11805(m, 25551784)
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
	Fn11805(m, 25551800)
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
	Fn11805(m, 25551816)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto ac
ad:
	Fn11805(m, 25551832)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto ae
af:
	Fn11805(m, 25551848)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn10037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cO, b, cP, aF, cQ, cR, cS, cT, ad, cU, aG, R, ae, aH, aI, cV int32
	var cW, cX, cY, aJ, cZ, B, c0, c1, c2, c3, c4, c5, c6, aK, aL, c7 int32
	var c8, o, c, aM, C, c9, da, db, aN, af, d, aO, dc, dd, de, D int32
	var df, aP, dg, dh, di, dj, dk, dl, E, dm, aQ, dn, do, dp, S, dq int32
	var aR, dr, ds, aS, aT, aU, ag, dt, ah, du, dv, s, aV, dw, aW, aX int32
	var F, p, dx, q, ai, aY, j, aZ, aj, a0, dy, ak, a1, dz, a2, a3 int32
	var dA, dB, a4, dC, dD, dE, dF, dG, dH, h, dI, dJ, a5, al, dK, dL int32
	var a6, dM, a7, dN, x, dO, dP, dQ, dR, dS, dT, T, U, dU, a8, dV int32
	var a9, am, g, ba, bb, dW, dX, G, bc, dY, bd, dZ, d0, be, d1, d2 int32
	var bf, d3, d4, d5, bg, bh, d6, bi, bj, y, an, ao, ap, bk, d7, bl int32
	var bm, d8, d9, ea, bn, eb, ec, ed, ee, bo, ef, H, eg, eh, ei, ej int32
	var ek, t, aq, el, bp, em, bq, en, br, eo, ar, bs, ep, I, eq, er int32
	var es, as, bt, J, bu, et, bv, eu, bw, ev, ew, bx, ex, at, ey, ez int32
	var k, by, eA, bz, bA, eB, eC, eD, bB, eE, eF, eG, eH, eI, K, eJ int32
	var bC, eK, eL, eM, au, bD, eN, bE, eO, eP, bF, eQ, eR, eS, eT, eU int32
	var f, eV, av, eW, eX, eY, bG, bH, u, eZ, V, W, z, e0, e1, bI int32
	var e2, e3, bJ, aw, bK, e4, bL, bM, bN, bO, v, bP, bQ, X, bR, bS int32
	var bT, bU, ax, bV, bW, bX, bY, ay, bZ, b0, b1, L, b2, b3, b4, e5 int32
	var Y, b5, b6, az, aA, b7, b8, b9, ca, cb, i, cc, r, cd, ce, aB int32
	var e6, e7, cf, e8, e9, fa, fb, fc, fd, fe, aC, ff, fg, fh, fi, fj int32
	var fk, cg, fl, ch, fm, Z, fn, fo, fp, fq, fr, A, fs, ci, N, cj int32
	var ft, ck, fu, cl, fv, fw, cm, fx, aD, fy, aa, fz, fA, cn, fB, fC int32
	var fD, fE, fF, fG, fH, co, fI, fJ, fK, fL, fM, fN, cp, fO, fP, cq int32
	var fQ, O, fR, cr, fS, fT, fU, fV, cs, fW, fX, fY, ct, fZ, f0, l int32
	var cu, f1, cv, cw, f2, f3, f4, cx, f5, f6, f7, f8, w, f9, ab, ga int32
	var cy, gb, cz, gc, gd, aE, cA, P, cB, ge, cC, gf, cD, gg, gh, cE int32
	var gi, ac, cF, gj, gk, cG, gl, cH, cI, gm, n, cJ, gn, cK, cL, gp int32
	var gq, gr, cM, gs, gt, gu, gv, gw, Q, gx, cN, gy, gz, gA, e int32
	var gB, gC, gD, gE, gF, gG, gH, gI int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ez, eB, eF, eQ, ff, fG, f0, f2, f6, gm, gp, gt
	cO = m.G0
	b = cO - 48
	m.G0 = b
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = 0
	aF = -1
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if cQ != 1 {
		e = aF
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[3]))
	if cR != 0 {
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, _consts[92]))
	if cT != 0 {
		goto J
	}
	if l1 == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != 0 {
		o = l1
		c = aG
		goto L
	}
	R = l1
M:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aH = 8
	aI = l0 + aH
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cW = Fn9632(m, aI, cV, ae, ae, R, b+aH)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto N
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	o = R
	c = c8
L:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM&16 == 0 {
		goto O
	}
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = aM
	af = 33685504
	d = 0
	aO = c9
Q:
	if aN&2048 == 0 {
		goto q
	}
	Fn10082(m, c)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, _consts[92]))
	if dd == 0 {
		goto q
	}
	Fn9628(m, o)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	D = 0
	if d == D {
		e = D
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = df - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dh&-1008 != 0 {
		e = D
		goto b
	}
	Fn11215(m, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	e = D
b:
	m.G0 = b + 48
	return e
I:
	Fn9518(m)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		e = aF
		goto b
	}
a:
	return 0
J:
	ad = 0
	if l1 == ad {
		e = ad
		goto b
	}
	Fn9628(m, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e = ad
	goto b
K:
	R = b + 24
	goto M
N:
	cY = *(*int32)(unsafe.Add(a, _consts[92]))
	if cY != 0 {
		goto S
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = Fn9629(m, aI, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	Fn11878(m, 0, 8579832, b)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if c5&64 != 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto k
	}
	aL = B
T:
	Fn9443(m, aL)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
k:
	e = 0
	goto b
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ != 0 {
		aL = aJ
		goto T
	}
	goto k
U:
	da = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = da + 1
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = db
	af = 33686280
	d = C
	aO = C
	goto Q
O:
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C != 0 {
		goto U
	}
	goto P
q:
	dj = *(*int32)(unsafe.Add(a, _consts[147]))
	if uint32(b) <= uint32(dj) {
		goto V
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = S + dq + 3
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dr != 1 {
		goto W
	}
	aU = aR
X:
	ag = aU << 4
	dt = *(*int32)(unsafe.Add(a, _consts[148]))
	ah = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(dt-ah) < uint32(ag) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = ah + ag
	s = ah
	aV = af
Z:
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dw != 0 {
		goto aa
	}
	T = s
ab:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if U == 0 {
		I = T
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dU + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a8 == 0 {
		I = T
		goto r
	}
	dV = *(*int32)(unsafe.Add(a, uint32(U)+16))
	a9 = 0
	am = a9
	g = dV
	ba = a8
	bb = a9
ac:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if dW&4 != 0 {
		goto ad
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = dX
	bc = g + 24
ae:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dY == 0 {
		ar = am
		goto s
	}
	if G != 0 {
		goto af
	}
	if am&1 != 0 {
		goto ag
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[148]))
	bf = *(*int32)(unsafe.Add(a, _consts[149]))
	if 17 <= uint32(d2-bf) {
		goto ah
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = 1
	bh = Fn10119(m, d4, d5-bg, bg)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	bi = bh
ai:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = bi + bj<<4 + 32
	an = bj
aj:
	ao = an - 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = base.B2i32(uint32(ao) < uint32(ap))
	if bk == 0 {
		goto ak
	}
	bl = ao
al:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+bl*20)+11)))
	if d8&6 == 0 {
		goto t
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if d9 == 10 {
		t = g
		goto c
	}
	if bk == 0 {
		goto am
	}
	bn = ao
an:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bm+bn*20)+11)))
	if eb&4 != 0 {
		t = g
		goto c
	}
ao:
	Fn10093(m, c, an)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, _consts[92]))
	if ed != 0 {
		goto f
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ee != 0 {
		goto ap
	}
aq:
	H = Fn9465(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = 111669149697
	gC = *(*int64)(unsafe.Add(a, uint32(g)))
	eh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = eh
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = gC
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(y))) = H
u:
	if G != 0 {
		ar = 1
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	en = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(bq)+28)) = en + br
	eo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eo + br
	ar = 0
s:
	bs = ba - 1
	if bs != 0 {
		am = ar
		g = bc
		ba = bs
		bb = G
		goto ac
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = ep
r:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+27)))
	if eq&4 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = 0
	er = Fn10125(m, I)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != -1 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(as)+28))
	if bt != 0 {
		goto ar
	}
	at = as
as:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(at)+26)))
	if ey&4 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = at
g:
	Fn9628(m, o)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	K = 0
	if d == K {
		e = K
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC == 0 {
		goto au
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if eL&-1008 != 0 {
		e = K
		goto b
	}
	Fn11215(m, d)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	e = K
	goto b
R:
	Fn11600(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e = D
	goto b
V:
	Fn10096(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn9628(m, o)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	E = 0
	if d == E {
		e = E
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = dm - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ == 0 {
		goto av
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if do&-1008 != 0 {
		e = E
		goto b
	}
	Fn11215(m, d)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	e = E
	goto b
av:
	Fn11600(m, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e = E
	goto b
W:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aS) < uint32(S) {
		goto aw
	}
	aT = S
ax:
	aU = ds + aR - aT
	goto X
aw:
	aT = aS
	goto ax
Y:
	du = Fn10060(m, ag)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	s = du
	aV = af | 262144
	goto Z
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cA = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if cA != 0 {
		goto ay
	}
	ac = aE
az:
	cF = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if cF&134217728 != 0 {
		goto aA
	}
	cH = ac
	cI = cF
aB:
	if cI&262144 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = cH
h:
	Fn9628(m, o)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Q = 0
	if d == Q {
		e = Q
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)))
	cN = gx - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN == 0 {
		goto aD
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gz&-1008 != 0 {
		e = Q
		goto b
	}
	Fn11215(m, d)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	e = Q
	goto b
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = 0
	F = aX
	p = aX
aE:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = dx + F
	ai = p + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = aY + F
	aZ = j + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if aj == 0 {
		goto aF
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = base.B2i32(uint32(p) < uint32(ak))
	if a1 == 0 {
		goto aG
	}
	a2 = p
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a2*20)+11)))
	if dA&6 == 0 {
		goto w
	}
	if aj == 10 {
		h = j
		goto d
	}
	if a1 == 0 {
		goto aI
	}
	a4 = p
aJ:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a4*20)+11)))
	if dC&4 != 0 {
		h = j
		goto d
	}
aK:
	Fn10093(m, c, ai)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, _consts[92]))
	if dE == 0 {
		goto aL
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dF)+28)) = p
	goto f
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = dT
	goto ab
e:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(ai) < uint32(dS) {
		F = F + 16
		p = ai
		goto aE
	}
	goto aM
aF:
	*(*int32)(unsafe.Add(a, uint32(q+56))) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dy = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = dy | 67108864
	goto e
aL:
	a6 = F + aY
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(a6+9))))
	if dM != 0 {
		goto aN
	}
aO:
	x = Fn9465(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 111669149697
	dP = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dQ
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(q+56))) = 778
	*(*int32)(unsafe.Add(a, uint32(q+48))) = x
	goto e
d:
	if aW == 0 {
		goto i
	}
	if 31 < uint32(p) {
		goto i
	}
	if int32(1)<<(uint(p)%32)&aW == 0 {
		goto i
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if dI == 10 {
		goto i
	}
	if h == j {
		goto aP
	}
i:
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(q+48))) = al
	*(*int32)(unsafe.Add(a, uint32(q+56))) = a5
	*(*int32)(unsafe.Add(a, uint32(q+52))) = dJ
	if a5&65280 == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dK + 1
	goto e
w:
	if aj != 10 {
		h = j
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if dG&4 != 0 {
		h = j
		goto d
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	h = dH + 8
	goto d
aG:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dz&64 == 0 {
		goto w
	}
	a2 = ak
	goto aH
aI:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if dB&64 == 0 {
		goto aK
	}
	a4 = ak
	goto aJ
aP:
	gB = *(*int64)(unsafe.Add(a, uint32(h)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(q+48))) = dL
	*(*int64)(unsafe.Add(a, uint32(q+52))) = gB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	goto e
aN:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	dN = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dN + 1
	goto aO
ad:
	G = bb
	bc = g + 16
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bd = Fn10124(m, b+44, G, b+20, b+8)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bd == 0 {
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = bd
	an = d0
	goto aj
ag:
	be = 0
	Fn11878(m, be, 8464366, be)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto f
ah:
	*(*int32)(unsafe.Add(a, _consts[149])) = bf + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bi = d3
	goto ai
c:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	el = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	if bp&65280 == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = em + 1
	goto u
t:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ei != 10 {
		t = g
		goto c
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ej&4 != 0 {
		t = g
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	t = ek + 8
	goto c
ak:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if d7&64 == 0 {
		goto t
	}
	bl = ap
	goto al
am:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ea&64 == 0 {
		goto ao
	}
	bn = ap
	goto an
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	ef = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef + 1
	goto aq
v:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au&4194304 != 0 {
		goto aQ
	}
	bF = au
aR:
	if bF&262144 != 0 {
		goto aS
	}
aT:
	eQ = 25638380
	eR = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, _consts[150])) = 0
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eS == 2 {
		goto aU
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ff = 25638376
	fg = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(aC)+32)) = fg
	*(*int32)(unsafe.Add(a, _consts[151])) = aC
	fh = *(*int32)(unsafe.Add(a, _consts[152]))
	if fh != -1 {
		goto aV
	}
aW:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cg = *(*int32)(unsafe.Add(a, _consts[153]))
	if cg != 0 {
		goto aX
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ch = fl
aY:
	m.T0[ch].(func(*base.Module, int32, int32))(m, fj, fk)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fn = *(*int32)(unsafe.Add(a, _consts[152]))
	if fn == -1 {
		A = Z
		goto x
	}
	fo = *(*int32)(unsafe.Add(a, _consts[154]))
	if Z != fo {
		A = Z
		goto x
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11613(m, Z, fp)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = fr
x:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+32))
	*(*int32)(unsafe.Add(a, _consts[151])) = fs
	ci = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if ci != 0 {
		goto aZ
	}
	aD = A
a0:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+27)))
	if fy&8 == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if fz&64 != 0 {
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aa)))
	cn = fA - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto l
	}
	Fn11322(m, aa)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
l:
	fC = *(*int32)(unsafe.Add(a, _consts[92]))
	if fC == 0 {
		goto y
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11805(m, fD)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fF)+8)) = 0
y:
	fG = 25638414
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	co = 0
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(co)
	if fH&1 == co {
		goto m
	}
	fI = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if fI == 1 {
		goto a1
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if fJ != 0 {
		goto a2
	}
	cp = *(*int32)(unsafe.Add(a, _consts[157]))
	if cp == 0 {
		goto m
	}
	fO = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[cp].(func(*base.Module, int32))(m, fO)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+26)))
	if fQ&32 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	cr = fR - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr == 0 {
		goto a3
	}
	fT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if fT&-1008 != 0 {
		goto n
	}
	Fn11215(m, O)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, _consts[150])) = eR
	if d == 0 {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)))
	cs = fV - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cs
	if cs == 0 {
		goto a4
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if fX&-1008 != 0 {
		goto o
	}
	Fn11215(m, d)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
o:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+26)))
	if fZ&4 != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = ct
j:
	w = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[92]))
	if f9 == w {
		e = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[151]))
	if ab == 0 {
		goto a6
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if cy == 0 {
		e = w
		goto b
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if gb == 1 {
		e = w
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+24)))
	if gc == 149 {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = cz
	*(*int32)(unsafe.Add(a, uint32(ab))) = 25638744
	e = w
	goto b
ar:
	J = as + 48
	bu = bt
a7:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(J+9))))
	if et == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	eu = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = eu - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11804(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
z:
	bx = bu - 1
	if bx != 0 {
		J = J + 16
		bu = bx
		goto a7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at = ex
	goto as
at:
	ez = 25638368
	k = *(*int32)(unsafe.Add(a, _consts[159]))
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, _consts[159])) = by
	gD = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, _consts[149])) = gD
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bz = eA - k
	if bz == 16384 {
		goto a8
	}
	bB = *(*int32)(unsafe.Add(a, _consts[160]))
	if 31 < uint32(bB) {
		goto A
	}
	eE = *(*int32)(unsafe.Add(a, _consts[161]))
	if bz != eE {
		goto A
	}
	eF = 25639492
	eG = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eG
	*(*int32)(unsafe.Add(a, _consts[160])) = bB + 1
	*(*int32)(unsafe.Add(a, _consts[162])) = k
	goto g
a8:
	bA = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(bA) <= 31 {
		goto a9
	}
	Fn9443(m, k)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto g
a9:
	eB = 25639500
	eC = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eC
	*(*int32)(unsafe.Add(a, _consts[163])) = bA + 1
	*(*int32)(unsafe.Add(a, _consts[164])) = k
	goto g
A:
	Fn9443(m, k)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto g
au:
	Fn11600(m, d)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	e = K
	goto b
aQ:
	bD = c - 48
	eN = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = eN + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eO = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	*(*int32)(unsafe.Add(a, uint32(bE)+24)) = eO | au&12582912
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = eP
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto aT
aU:
	eT = *(*int32)(unsafe.Add(a, _consts[165]))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eV = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = eV
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av&1 != 0 {
		goto ba
	}
	if av != 0 {
		goto B
	}
bb:
	Fn10117(m, c)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eU
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eZ) < uint32(u) {
		goto bc
	}
	if bH&256 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + u*28
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(Y) <= uint32(u) {
		goto C
	}
	b5 = f + u<<4 + 48
	b6 = Y - u
	az = b6 & 7
	if az != 0 {
		goto bd
	}
	ca = b5
	cb = b6
be:
	if 4294967288 < uint32(u-Y) {
		goto C
	}
	i = ca
	cc = cb
bf:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(i+120))) = r
	*(*int32)(unsafe.Add(a, uint32(i+104))) = r
	*(*int32)(unsafe.Add(a, uint32(i+88))) = r
	*(*int32)(unsafe.Add(a, uint32(i+72))) = r
	*(*int32)(unsafe.Add(a, uint32(i+56))) = r
	*(*int32)(unsafe.Add(a, uint32(i+40))) = r
	*(*int32)(unsafe.Add(a, uint32(i+24))) = r
	cd = 8
	*(*int32)(unsafe.Add(a, uint32(i+cd))) = r
	ce = cc - cd
	if ce != 0 {
		i = i + 128
		cc = ce
		goto bf
	}
C:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aB&1 != 0 {
		goto bg
	}
	cf = aB
bh:
	*(*int32)(unsafe.Add(a, _consts[151])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = cf
	e8 = *(*int32)(unsafe.Add(a, _consts[152]))
	if e8 != -1 {
		goto bi
	}
bj:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fc = *(*int32)(unsafe.Add(a, _consts[166]))
	m.T0[fc].(func(*base.Module, int32))(m, fb)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = eT
	goto y
ba:
	eW = *(*int32)(unsafe.Add(a, _consts[167]))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+av)))
	if eX == 0 {
		goto bb
	}
	goto B
bc:
	if bH&262144 != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+28))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+5)))
	if e0&1 == 0 {
		goto bk
	}
bl:
	bI = V << 4
	e2 = *(*int32)(unsafe.Add(a, uint32(W)+44))
	e3 = *(*int32)(unsafe.Add(a, uint32(W)+60))
	bJ = e2 + e3
	if z == bJ {
		goto bm
	}
	bM = f + bI
	bN = (bJ - z) << 4
	if z+1 == V {
		goto bn
	}
	bO = V - z
	v = bM
	bP = 0
	bQ = bO & -2
bo:
	X = v + bN
	bR = 40
	bS = v + bR
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(X+bR))) = bT
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU
	ax = 32
	gE = *(*int64)(unsafe.Add(a, uint32(v+ax)))
	*(*int64)(unsafe.Add(a, uint32(X+ax))) = gE
	bV = 24
	bW = v + bV
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(X+bV))) = bX
	bY = 16
	gF = *(*int64)(unsafe.Add(a, uint32(v+bY)))
	*(*int64)(unsafe.Add(a, uint32(X+bY))) = gF
	*(*int32)(unsafe.Add(a, uint32(bW))) = bU
	ay = bX | (bP | bT)
	bZ = v - ax
	b0 = bQ - 2
	if b0 != 0 {
		v = bZ
		bP = ay
		bQ = b0
		goto bo
	}
	if bO&1 == 0 {
		b4 = ay
		goto bp
	}
	b1 = ay
	L = bZ + 32
bq:
	b2 = bN + L
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = b3
	gG = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b2))) = gG
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	b4 = b1 | b3
bp:
	if b4&65280 == 0 {
		goto D
	}
br:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e5 | 524288
D:
	goto p
bk:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e1 + z*28
	goto bl
bm:
	aw = f + bI + 41
	bK = z - V
bs:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if e4 != 0 {
		goto br
	}
	bL = bK + 1
	if bL != 0 {
		aw = aw - 16
		bK = bL
		goto bs
	}
	goto D
bn:
	b1 = 0
	L = bM + 32
	goto bq
bd:
	aA = b5
	b7 = az
bt:
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = 0
	b8 = aA + 16
	b9 = b7 - 1
	if b9 != 0 {
		aA = b8
		b7 = b9
		goto bt
	}
	ca = b8
	cb = Y - u - az
	goto be
bg:
	e6 = *(*int32)(unsafe.Add(a, _consts[167]))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+aB)))
	cf = e7
	goto bh
bi:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11612(m, e9)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto bj
aV:
	Fn11612(m, aC)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto aW
aX:
	ch = cg
	goto aY
aZ:
	N = A + 48
	cj = ci
bu:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(N+9))))
	if ft == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	fu = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fu - 1
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	if cl != 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11804(m, fv)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
E:
	cm = cj - 1
	if cm != 0 {
		N = N + 16
		cj = cm
		goto bu
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aD = fx
	goto a0
a1:
	Fn10038(m)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn9518(m)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn11805(m, fL)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(fN)+8)) = 0
	goto m
a3:
	Fn11600(m, O)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto n
a4:
	Fn11600(m, d)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto o
a5:
	f0 = 25638368
	l = *(*int32)(unsafe.Add(a, _consts[159]))
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, _consts[159])) = cu
	gH = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, _consts[149])) = gH
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = f1 - l
	if cv == 16384 {
		goto bv
	}
	cx = *(*int32)(unsafe.Add(a, _consts[160]))
	if 31 < uint32(cx) {
		goto F
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[161]))
	if cv != f5 {
		goto F
	}
	f6 = 25639492
	f7 = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f7
	*(*int32)(unsafe.Add(a, _consts[160])) = cx + 1
	*(*int32)(unsafe.Add(a, _consts[162])) = l
	goto j
bv:
	cw = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(cw) <= 31 {
		goto bw
	}
	Fn9443(m, l)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto j
bw:
	f2 = 25639500
	f3 = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = f3
	*(*int32)(unsafe.Add(a, _consts[163])) = cw + 1
	*(*int32)(unsafe.Add(a, _consts[164])) = l
	goto j
F:
	Fn9443(m, l)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto j
a6:
	Fn9982(m, 0)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	e = w
	goto b
ay:
	P = aE + 48
	cB = cA
bx:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	if ge == 0 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	gf = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = gf - 1
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	if cD != 0 {
		goto G
	}
	gg = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11804(m, gg)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
G:
	cE = cB - 1
	if cE != 0 {
		P = P + 16
		cB = cE
		goto bx
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = gi
	goto az
aA:
	gj = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	Fn10122(m, gj)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gl = *(*int32)(unsafe.Add(a, uint32(cG)+24))
	cH = cG
	cI = gl
	goto aB
aC:
	gm = 25638368
	n = *(*int32)(unsafe.Add(a, _consts[159]))
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, _consts[159])) = cJ
	gI = *(*int64)(unsafe.Add(a, uint32(cJ)))
	*(*int64)(unsafe.Add(a, _consts[149])) = gI
	gn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = gn - n
	if cK == 16384 {
		goto by
	}
	cM = *(*int32)(unsafe.Add(a, _consts[160]))
	if 31 < uint32(cM) {
		goto H
	}
	gs = *(*int32)(unsafe.Add(a, _consts[161]))
	if cK != gs {
		goto H
	}
	gt = 25639492
	gu = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gu
	*(*int32)(unsafe.Add(a, _consts[160])) = cM + 1
	*(*int32)(unsafe.Add(a, _consts[162])) = n
	goto h
by:
	cL = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(cL) <= 31 {
		goto bz
	}
	Fn9443(m, n)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto h
bz:
	gp = 25639500
	gq = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gq
	*(*int32)(unsafe.Add(a, _consts[163])) = cL + 1
	*(*int32)(unsafe.Add(a, _consts[164])) = n
	goto h
H:
	Fn9443(m, n)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto h
aD:
	Fn11600(m, d)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	e = Q
	goto b
}
func Fn12462(m *base.Module) {
	a := m.M
	var u, L, N, O, P, e, Q, l, R, S, f, T, n, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, g, v int32
	var w, o, x, y, z, A, h, al, p, i, am, B, C, D, E, j int32
	var k, F, q, an, r, G, s, t, ao, H, ap, I, d, J, K int32
	var c, b int64
	_, _, _, _ = O, P, R, S
	u = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if L == u {
		goto b
	}
c:
	return
b:
	Fn12230(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = 25697464
	P = 25697460
	e = *(*int32)(unsafe.Add(a, _consts[169]))
	Q = *(*int32)(unsafe.Add(a, _consts[170]))
	l = e ^ Q
	*(*int32)(unsafe.Add(a, _consts[170])) = base.I32_rotl(l, int32(13))
	*(*int32)(unsafe.Add(a, _consts[169])) = l<<9 ^ base.I32_rotl(e, int32(26)) ^ l
	*(*int32)(unsafe.Add(a, _consts[171])) = (e*-957401248 | int32(uint32(e*-1640531525)>>27)) * 5
	R = 25697464
	S = 25697460
	f = *(*int32)(unsafe.Add(a, _consts[169]))
	T = *(*int32)(unsafe.Add(a, _consts[170]))
	n = f ^ T
	*(*int32)(unsafe.Add(a, _consts[170])) = base.I32_rotl(n, int32(13))
	*(*int32)(unsafe.Add(a, _consts[169])) = n<<9 ^ base.I32_rotl(f, int32(26)) ^ n
	c = 0
	*(*int64)(unsafe.Add(a, _consts[172])) = c
	*(*int32)(unsafe.Add(a, _consts[173])) = (f*-957401248 | int32(uint32(f*-1640531525)>>27)) * 5
	*(*int64)(unsafe.Add(a, _consts[174])) = c
	*(*int64)(unsafe.Add(a, _consts[175])) = c
	*(*int64)(unsafe.Add(a, _consts[176])) = c
	*(*int64)(unsafe.Add(a, _consts[177])) = c
	*(*int64)(unsafe.Add(a, _consts[178])) = c
	*(*int32)(unsafe.Add(a, _consts[179])) = 0
	U = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[181])) = U
	V = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, _consts[183])) = V
	W = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[185])) = W
	X = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int32)(unsafe.Add(a, _consts[187])) = X
	Y = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, _consts[189])) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, _consts[191])) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, _consts[193])) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, _consts[195])) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, _consts[197])) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, _consts[199])) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, _consts[201])) = ae
	af = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[203])) = af
	ag = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, _consts[205])) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[206]))
	*(*int32)(unsafe.Add(a, _consts[207])) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, _consts[209])) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[211])) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[213])) = ak
	*(*int64)(unsafe.Add(a, _consts[214])) = 9218868437227405312
	*(*int64)(unsafe.Add(a, _consts[215])) = 9221120237041090560
	*(*int64)(unsafe.Add(a, _consts[216])) = -4503599627370496
	b = -1
	*(*int64)(unsafe.Add(a, _consts[217])) = b
	*(*int64)(unsafe.Add(a, _consts[218])) = b
	*(*int64)(unsafe.Add(a, _consts[219])) = b
	*(*int64)(unsafe.Add(a, _consts[220])) = b
	*(*int64)(unsafe.Add(a, _consts[221])) = b
	*(*int64)(unsafe.Add(a, _consts[222])) = b
	*(*int64)(unsafe.Add(a, _consts[223])) = b
	*(*int64)(unsafe.Add(a, _consts[224])) = b
	g = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[225])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w != 0 {
		goto f
	}
	h = 5
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[217]))))
	if al == 255 {
		goto h
	}
	p = h
i:
	if p <= 62 {
		goto j
	}
	i = 0
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[217]))))
	if am != 255 {
		p = i
		goto i
	}
	B = i + 25698320
l:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(g)
	C = g + 1
	if C != 27 {
		g = C
		goto e
	}
	D = 8859
	*(*int32)(unsafe.Add(a, _consts[226])) = D
	E = 1
	*(*int32)(unsafe.Add(a, _consts[227])) = E
	*(*int32)(unsafe.Add(a, _consts[228])) = E
	*(*int32)(unsafe.Add(a, _consts[229])) = D
	j = 9095308
	k = 0
	Fn27800(m)
	a = m.M
	F = Fn28014(m, j, 61)
	a = m.M
	if j == F {
		goto m
	}
	q = F - j
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[230]))))
	if an != 0 {
		d = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[231]))
	if r == 0 {
		d = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == 0 {
		d = k
		goto a
	}
	s = G
	t = r + 4
n:
	ao = Fn28025(m, j, s, q)
	a = m.M
	if ao == 0 {
		goto o
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 0 {
		s = I
		t = t + 4
		goto n
	}
	d = k
a:
	J = d
q:
	if J != 0 {
		goto r
	}
s:
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(K)
	*(*uint8)(unsafe.Add(a, _consts[232])) = uint8(K)
	goto c
d:
	return
f:
	o = v + 1
	x = w
	y = 5381
t:
	z = y*33 + x&255
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != 0 {
		o = o + 1
		x = A
		y = z
		goto t
	}
	h = z & 63
	goto g
h:
	B = h + 25698320
	goto l
j:
	i = p + 1
	goto k
m:
	J = 0
	goto q
u:
	d = H + 1
	goto a
o:
	H = s + q
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ap == 61 {
		goto u
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, _consts[233])) = 1
	goto s
}
func Fn14679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f1, b, h, f, f2, f3, f4, cU, f5, bv, f6, f7, L, f8, bw int32
	var f9, ga, cV, gb, cW, gc, gd, ge, cX, cY, bx, by, d, cZ, bz, c0 int32
	var N, c1, aL, c2, V, gf, s, c3, gg, gh, gi, aM, gj, gk, aN, gl int32
	var bA, c4, gm, c5, c6, gn, gp, bB, bC, c7, gq, gr, gs, aO, aP, gt int32
	var gu, gv, bD, gw, c8, gx, c9, da, gy, gz, bE, bF, db, gA, gB, gC int32
	var aQ, aR, gD, gE, gF, gG, gH, gI, gJ, bG, aj, bH, bI, aS, bJ, ak int32
	var gK, dc, n, al, aT, bK, dd, r, O, aU, de, df, dg, gL, dh, gM int32
	var di, aV, gN, aW, bL, dj, bM, bN, bO, bP, u, E, am, P, an, Q int32
	var dk, aX, gO, gP, dl, dm, D, bQ, ao, gQ, dn, bR, do, gR, bS, gS int32
	var dp, dq, gT, dr, gU, bT, gV, ds, gW, bU, gX, dt, gY, gZ, bV, ap int32
	var R, du, dv, dw, dx, dy, bW, bX, bY, g0, bZ, b0, aY, b1, aZ, aq int32
	var z, b2, dz, b3, dA, dB, g1, dC, g2, g3, ar, a0, dD, g4, W, b4 int32
	var as, X, Y, dE, g5, g6, dF, g7, dG, g8, g9, dH, dI, ha, dJ, hb int32
	var hc, hd, dK, he, dL, hf, hg, S, dM, dN, F, dO, dP, dQ, dR, dS int32
	var hh, dT, hi, hj, at, dU, G, dV, hk, dW, a1, dX, dY, H, dZ, d0 int32
	var d1, d2, d3, hl, d4, hm, hn, au, d5, av, ho, hp, b5, Z, a2, C int32
	var d6, hq, b6, b7, hr, b8, b9, d7, d8, t, aw, d9, ea, ca, aa, cb int32
	var ax, eb, cc, ec, ed, a3, a4, ee, ef, hs, eg, eh, ei, cd, ab, ce int32
	var ay, ej, cf, ek, el, a5, a6, em, en, ht, eo, ep, cg, ac, ch, az int32
	var eq, ci, er, es, a7, a8, et, eu, hu, ev, ew, ex, hv, ey, cj, hw int32
	var ck, ez, aA, eA, cl, eB, eC, hx, aB, eD, eE, hy, hz, A, hA, eF int32
	var hB, eG, hC, hD, hE, hF, eH, hG, eI, hH, hI, hJ, eJ, hK, a9, eK int32
	var hL, I, hM, hN, hO, aC, hP, eL, aD, hQ, aE, ba, bb, hR, eM, eN int32
	var eO, hS, eP, eQ, hT, hU, hV, hW, hX, eR, hY, hZ, eS, h0, aF, bc int32
	var eT, cm, h1, cn, eU, co, cp, h2, eV, h3, eW, aG, cq, h4, T, h5 int32
	var eX, eY, h6, eZ, cr, h7, cs, e0, ad, e1, ct, e2, e3, h8, aH, e4 int32
	var e5, h9, ia, ib, ic, B, id, ie, ig, v, w, ih, ii, bd, e6, e7 int32
	var e8, be, cu, cv, ij, e9, ik, il, im, in, bf, fa, ae, fb, io, fc int32
	var fd, af, fe, ff, cw, cx, cy, ip, cz, iq, fg, ag, fh, ir, fi, fj int32
	var bg, fk, fl, fm, bh, cA, cB, is, cC, it, iu, x, iv, iw, ix, iy int32
	var fn, iz, iA, fo, iB, J, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, fp, iN, iO, iP, K, iQ, iR, bi, iS, iT, iU, cD, iV, iW, iX int32
	var bj, iY, iZ, cE, cF, i0, i1, i2, i3, fq, i4, i5, i6, fr, i7, i8 int32
	var i9, fs, ft, ja, fu, cG, jb, cH, fv, y, fw, cI, fx, fy, jc, aI int32
	var fz, fA, jd, je, fB, fC, jf, U, jg, jh, ji, fD, jj, fE, fF, jk int32
	var fG, cJ, fH, fI, jl, aJ, fJ, fK, jm, jn, fL, jo, cK, fM, jp, cL int32
	var fN, aK, jq, jr, js, jt, ju, jv, fO, jw, jx, jy, fP, jz, ah, cM int32
	var bk, bl, jA, jB, jC, jD, fQ, jE, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, jF, jG, fR, jH, j, o, k, e, g, p, i, l, q, jI, jJ int32
	var jK, jL, fS, fT, cN, cO, fU, jM, jN, jO, cP, jP, jQ, fV, jR, jS int32
	var jT, jU, cQ, fW, jV, jW, jX, jY, jZ, j0, fX, j1, ai, fY, fZ, f0 int32
	var j2, j3, j4, j5, j6, j7, j8, cR, j9, ka, kb, kc, kd, cS, cT int32
	_, _, _, _, _, _, _, _, _ = gQ, ik, iq, it, iW, i5, jY, j3, j7
	c = 0
	f1 = m.G0
	b = f1 + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	f = Fn14499(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f == 0 {
		goto as
	}
	bv = Fn15919(m, 8472840, 8985495, 237)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	if bv == 0 {
		j = l0
		o = l1
		k = l2
		e = b
		g = c
		p = f
		i = c
		l = c
		q = h
		goto b
	}
	if l0 == 0 {
		bw = c
		goto v
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f7 == 0 {
		goto at
	}
au:
	bw = 1
v:
	if bw == 0 {
		goto av
	}
	cW = Fn14674(m, l0, bv)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if cW != 0 {
		goto aw
	}
	Fn15026(m)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	Fn15027(m, 8985495, 248, 8635436)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	fQ = 0
	Fn15028(m, 14, 103, fQ, fQ)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	j = l0
	o = l1
	k = l2
	e = b
	g = c
	p = f
	i = c
	l = c
	q = h
b:
	Fn14500(m, p)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn15908(m, jJ, 8985495, 571)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if g == 0 {
		goto ax
	}
	jL = *(*int32)(unsafe.Add(a, uint32(g)))
	fS = jL
ay:
	if 0 < fS {
		goto az
	}
aA:
	Fn16515(m, g)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+40))
	Fn15908(m, jS, 8985495, 584)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if jU != 0 {
		goto aB
	}
aC:
	if k != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	jY = Fn14337(m, e+48, 13, 8890537, e+16)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 9294291
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 48
	Fn15024(m, 2, e)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fX != q {
		goto aF
	}
aG:
	cR = 0
	if i == cR {
		cS = cR
		cT = e
		goto w
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn15908(m, j9, 8985495, 597)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn15908(m, kb, 8985495, 598)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	Fn15908(m, i, 8985495, 599)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	cS = cR
	cT = e
w:
	m.G0 = cT - -64
	return cS
a:
	return 0
as:
	Fn15026(m)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	Fn15027(m, 8985495, 233, 8635436)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cU = 0
	Fn15028(m, 14, 524295, cU, cU)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	j = l0
	o = l1
	k = l2
	e = b
	g = c
	p = f
	i = c
	l = c
	q = h
	goto b
at:
	L = Fn15799(m, 9578, 9579)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if L != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if L == 0 {
		bw = c
		goto v
	}
	goto au
aH:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 9583
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 9582
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 9580
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 9581
	goto aI
av:
	Fn15026(m)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Fn15027(m, 8985495, 242, 8635436)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cV = 0
	Fn15028(m, 14, 524302, cV, cV)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	j = l0
	o = l1
	k = l2
	e = b
	g = c
	p = f
	i = c
	l = c
	q = h
	goto b
e:
	Fn15026(m)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	Fn15027(m, 8985495, 256, 8635436)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	fR = 0
	Fn15028(m, 14, 524295, fR, fR)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	j = bm
	o = bn
	k = bo
	e = bp
	g = bq
	p = br
	i = bs
	l = bt
	q = bu
	goto b
aw:
	gd = Fn14501(m, f, 512)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd == 0 {
		bm = l0
		bn = l1
		bo = l2
		bp = b
		bq = c
		br = f
		bs = c
		bt = c
		bu = h
		goto e
	}
	cX = l0 + 12
	cY = l0 + 16
	bx = l1
	by = 1
	d = c
	cZ = cW
	bz = c
x:
	c0 = 0
	N = bx
	c1 = by
	aL = c0
	c2 = c0
	V = bz
aJ:
	gf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = gf + aL
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(c3)
	if N == c3 {
		goto y
	}
	gg = Fn14313(m, N, s, 511)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if 0 <= gg {
		goto y
	}
	j = l0
	o = N
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = V
	q = h
	goto b
aK:
	bm = l0
	bn = n
	bo = l2
	bp = b
	bq = d
	br = f
	bs = c
	bt = bk
	bu = h
	goto e
y:
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+511)) = uint8(gi)
	aM = Fn28022(m, s)
	a = m.M
	if base.B2i32(2 < aM)&c1 != 0 {
		goto aL
	}
	bA = aM
aM:
	c4 = base.B2i32(bA != 0)
	if (c2|c4)&1 != 0 {
		bG = N
		aj = bA
		bH = c4
		goto z
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gm != 0 {
		goto aN
	}
aO:
	bB = 0
	if d == bB {
		aO = bB
		goto A
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC == 0 {
		aO = bB
		goto A
	}
	c7 = bC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	gq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(gq != 0) | base.B2i32(bC < 3)
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+c7<<2)))
	aO = gs
A:
	if aO == 0 {
		goto B
	}
	aP = aO
aP:
	Fn14299(m, N)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = Fn14313(m, aP, s, 511)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu < 0 {
		goto aQ
	}
	bD = aP
aR:
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+511)) = uint8(gw)
	c8 = Fn28022(m, s)
	a = m.M
	if c8 != 0 {
		goto aS
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gx != 0 {
		goto aT
	}
aU:
	bE = 0
	if d == bE {
		aQ = bE
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF == 0 {
		aQ = bE
		goto C
	}
	db = bF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	gA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(gA != 0) | base.B2i32(bF < 3)
	gB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+db<<2)))
	aQ = gC
C:
	if aQ == 0 {
		goto B
	}
	aR = aQ
aV:
	Fn14299(m, bD)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = Fn14313(m, aR, s, 511)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if 0 <= gE {
		bD = aR
		goto aR
	}
	j = l0
	o = aR
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = V
	q = h
	goto b
m:
	if bK == 0 {
		goto D
	}
	if al != aT {
		goto D
	}
	cM = 1
	bk = V
	bl = aT + aL
E:
	jA = Fn14501(m, f, bl+512)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if jA != 0 {
		N = n
		c1 = 0
		aL = bl
		c2 = cM
		V = bk
		goto aJ
	}
	goto aK
F:
	ak = aS
aW:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(s-1)))))
	switch gK - 10 {
	case 0, 3:
		goto aX
	default:
		n = bI
		al = ak
		aT = aS
		bK = bJ
		goto m
	}
aL:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if gj^48111|(gk^191) != 0 {
		bI = N
		aS = aM
		bJ = 1
		goto F
	}
	aN = aM - 3
	if aN != 0 {
		goto aY
	}
aZ:
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aN))) = uint8(gl)
	bA = aN
	goto aM
aY:
	base.MemoryCopy(m, s, s+3, aN)
	goto aZ
z:
	if aj <= 0 {
		n = bG
		al = aj
		aT = aj
		bK = bH
		goto m
	}
	bI = bG
	aS = aj
	bJ = bH
	goto F
B:
	Fn14500(m, f)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15908(m, gH, 8985495, 561)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	Fn16515(m, d)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cS = 1
	cT = b
	goto w
aN:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c6 = Fn14680(m, c5, b+36)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if c6 != 0 {
		aP = c6
		goto aP
	}
	Fn15908(m, c5, 8985495, 293)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aO
aQ:
	j = l0
	o = aP
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = V
	q = h
	goto b
aS:
	bG = bD
	aj = c8
	bH = 1
	goto z
aT:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	da = Fn14680(m, c9, b+36)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if da != 0 {
		aR = da
		goto aV
	}
	Fn15908(m, c9, 8985495, 293)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aU
a0:
	n = bI
	al = 0
	aT = aS
	bK = bJ
	goto m
aX:
	dc = 1
	if dc < ak {
		ak = ak - dc
		goto aW
	}
	goto a0
D:
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(al+s))) = uint8(dd)
	r = V + 1
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = al + aL
	if aU <= dd {
		goto f
	}
	de = aU + O
	df = int32(*(*int8)(unsafe.Add(a, uint32(de-1))))
	if df < 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(dg+df<<1))))
	if gL&32 == 0 {
		goto f
	}
	if aU == 1 {
		goto G
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(de-2))))
	if dh < 0 {
		goto G
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(dg+dh<<1))))
	if gM&32 != 0 {
		goto f
	}
G:
	di = 1
	cM = di
	bk = r
	bl = aU - di
	goto E
f:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if aV < 0 {
		bO = O
		bP = aV
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = O
	bL = aV
a1:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(gN+bL&255<<1))))
	if dj&2048 != 0 {
		dt = aW
		goto I
	}
	if dj&16 == 0 {
		bO = aW
		bP = bL
		goto H
	}
	bM = aW + 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	if 0 <= bN {
		aW = bM
		bL = bN
		goto a1
	}
	bO = bM
	bP = bN
H:
	u = bO
	E = bP
d:
	if 0 <= base.I32_extend8_s(E) {
		goto a2
	}
a3:
	ds = u + 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	u = ds
	E = gW
	goto d
J:
	if base.I32_extend8_s(bV) < 0 {
		S = O
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = O + 1
	du = bV
a4:
	dv = du & 255
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(ap+dv<<1))))
	if dw&24 != 16 {
		goto a5
	}
	dx = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	dy = R + 1
	if 0 <= dx {
		R = dy
		du = dx
		goto a4
	}
	S = dy - 1
K:
	dM = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if dM < 0 {
		G = S
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = S
	dO = dM
a6:
	dP = dN + dO&255<<1
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	if dQ&32 != 0 {
		goto a7
	}
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	if hi&775 == 0 {
		goto a8
	}
a9:
	at = F + 1
L:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if 0 <= dU {
		F = at
		dO = dU
		goto a6
	}
	G = at
n:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if dV != 58 {
		goto M
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if hk != 58 {
		goto M
	}
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(dW)
	a1 = G + 2
	dX = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	if dX < dW {
		av = a1
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = a1
	dZ = dX
ba:
	d0 = dY + dZ&255<<1
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(d0))))
	if d1&32 != 0 {
		goto bb
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(d0))))
	if hm&775 == 0 {
		goto bc
	}
bd:
	au = H + 1
N:
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if 0 <= d5 {
		H = au
		dZ = d5
		goto ba
	}
	av = au
o:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	b5 = ho
	Z = S
	a2 = av
	C = a1
be:
	d6 = 0
	if d6 <= base.I32_extend8_s(b5) {
		goto bf
	}
	t = a2
	aw = d6
bg:
	d9 = 9002833
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ea == 0 {
		goto bh
	}
	ca = C + 1
	aa = d9
	cb = 6
	ax = ea
bi:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ax != eb {
		a3 = aa
		a4 = ax
		goto p
	}
	if eb == 0 {
		a3 = aa
		a4 = ax
		goto p
	}
	if cb == 0 {
		a3 = aa
		a4 = ax
		goto p
	}
	cc = 1
	ec = aa + cc
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if ed != 0 {
		ca = ca + cc
		aa = ec
		cb = cb - cc
		ax = ed
		goto bi
	}
	a3 = ec
	a4 = 0
p:
	ee = a3
	ef = a4
bj:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if ef-hs == 0 {
		goto bk
	}
	eo = 8851689
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ep == 0 {
		goto bl
	}
	cg = C + 1
	ac = eo
	ch = 7
	az = ep
bm:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if az != eq {
		a7 = ac
		a8 = az
		goto q
	}
	if eq == 0 {
		a7 = ac
		a8 = az
		goto q
	}
	if ch == 0 {
		a7 = ac
		a8 = az
		goto q
	}
	ci = 1
	er = ac + ci
	es = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if es != 0 {
		cg = cg + ci
		ac = er
		ch = ch - ci
		az = es
		goto bm
	}
	a7 = er
	a8 = 0
q:
	et = a7
	eu = a8
bn:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if eu-hu != 0 {
		goto bo
	}
	if (aw^1)&base.B2i32(t == C+8) != 0 {
		goto g
	}
bp:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	bc = 9116407
	Fn27800(m)
	a = m.M
	eT = Fn28014(m, bc, 61)
	a = m.M
	if bc == eT {
		goto bq
	}
	cm = eT - bc
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[234]))))
	if h1 != 0 {
		aG = aF
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, _consts[231]))
	if cn == 0 {
		aG = aF
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if eU == 0 {
		aG = aF
		goto h
	}
	co = eU
	cp = cn + 4
br:
	h2 = Fn28025(m, bc, co, cm)
	a = m.M
	if h2 == 0 {
		goto bs
	}
bt:
	eW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if eW != 0 {
		co = eW
		cp = cp + 4
		goto br
	}
	aG = aF
h:
	cq = aG
bu:
	if cq == 0 {
		goto bv
	}
	T = cq
bw:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if h5 != 61 {
		goto bx
	}
	eX = t + 1
	eY = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	if eY < 0 {
		ad = eX
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = eY
	cr = eX
by:
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(h6+eZ&255<<1))))
	if h7&24 != 16 {
		ad = cr
		goto r
	}
	cs = cr + 1
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	if 0 <= e0 {
		eZ = e0
		cr = cs
		goto by
	}
	ad = cs
r:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = ad - 1
bz:
	e2 = ct + 1
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(e2))))
	if e3 < 0 {
		goto O
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+e3<<1))))
	if h8&8 == 0 {
		goto O
	}
	aH = ct
bA:
	if uint32(aH) < uint32(ad) {
		goto P
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if e4 < 0 {
		goto P
	}
	e5 = 1
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+e4<<(uint(e5)%32)))))
	if h9&16 != 0 {
		aH = aH - e5
		goto bA
	}
P:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+1))) = uint8(ia)
	ib = Fn14681(m, l0, Z, b+48, ad)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if ib != 0 {
		goto bB
	}
	fr = d
bC:
	j = l0
	o = n
	k = l2
	e = b
	g = fr
	p = f
	i = c
	l = r
	q = h
	goto b
I:
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(gY)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bV = gZ
	goto J
Q:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	u = bU
	E = gX
	goto d
a2:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = E & 255
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am+P<<1))))
	if an&128 != 0 {
		dt = u
		goto I
	}
	if an&1024 != 0 {
		goto bD
	}
	if an&64 != 0 {
		goto bE
	}
	if an&32 != 0 {
		goto bF
	}
	if an&8 != 0 {
		bV = aV
		goto J
	}
	goto a3
bD:
	Q = u
R:
	dk = Q + 1
	aX = int32(*(*int8)(unsafe.Add(a, uint32(Q)+1)))
	if 0 <= aX {
		goto bG
	}
bH:
	if aX&255 != P {
		Q = dk
		goto R
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if gP == P {
		Q = Q + 2
		goto R
	}
	dl = E
bI:
	if dl&255 == P {
		goto bJ
	}
	dm = dk
bK:
	bU = dm
	goto Q
bG:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(am+aX<<1))))
	if gO&8 != 0 {
		dl = aX
		goto bI
	}
	goto bH
bJ:
	dm = Q + 2
	goto bK
bE:
	D = u
i:
	bQ = D + 1
	ao = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if ao < 0 {
		D = bQ
		goto i
	}
	gQ = base.B2i32(ao&255 == P)
	if ao&255 == P {
		goto S
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(am+ao<<1))))
	if dn&8 != 0 {
		goto S
	}
	if dn&32 == 0 {
		D = bQ
		goto i
	}
	bR = D + 2
	do = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if do < 0 {
		D = bR
		goto i
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(am+do<<1))))
	if gR&8 != 0 {
		bU = bR
		goto Q
	}
	D = bR
	goto i
bL:
	if ao&255 == P {
		goto bM
	}
	bS = bQ
bN:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	u = bS
	E = gS
	goto d
S:
	goto bL
bM:
	bS = D + 2
	goto bN
bF:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if dp < 0 {
		goto bO
	}
	dr = 1
	gU = int32(*(*uint16)(unsafe.Add(a, uint32(am+dp<<(uint(dr)%32)))))
	if gU&8 != 0 {
		goto bP
	}
	bT = u + 2
bQ:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	u = bT
	E = gV
	goto d
bO:
	dq = u + 2
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	u = dq
	E = gT
	goto d
bP:
	bT = u + dr
	goto bQ
c:
	cM = ah
	bk = r
	bl = 0
	goto E
a5:
	if dw&8 != 0 {
		ah = 0
		goto c
	}
	if dv != 91 {
		goto bR
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if bW < 0 {
		aY = R
		b1 = bW
		goto T
	}
	bX = R
	bY = bW
bS:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+bY&255<<1))))
	if g0&24 != 16 {
		aY = bX
		b1 = bY
		goto T
	}
	bZ = bX + 1
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	if 0 <= b0 {
		bX = bZ
		bY = b0
		goto bS
	}
	aY = bZ
	b1 = b0
T:
	aZ = b1
	aq = aY
bT:
	if base.I32_extend8_s(aZ) < 0 {
		goto bU
	}
	z = aq
	b2 = aZ
bV:
	dz = ap + b2&255<<1
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if b3&32 != 0 {
		goto bW
	}
	if b3&775 == 0 {
		goto bX
	}
bY:
	W = z + 1
U:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 0 <= b4 {
		z = W
		b2 = b4
		goto bV
	}
	as = W
	X = W
	Y = b4
j:
	dE = Y & 255
	if dE != 0 {
		goto bZ
	}
b0:
	Fn15026(m)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	Fn15027(m, 8985495, 366, 8635436)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dF = 0
	Fn15028(m, 14, 100, dF, dF)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
bR:
	S = R - 1
	goto K
b1:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dG)
	g8 = Fn14681(m, l0, dG, b+44, aY)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	if g8 == 0 {
		j = l0
		o = n
		k = l2
		e = b
		g = d
		p = f
		i = c
		l = r
		q = h
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dI = Fn14667(m, l0, dH)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	if dI != 0 {
		dL = dI
		goto V
	}
	dJ = Fn14674(m, l0, dH)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if dJ != 0 {
		dL = dJ
		goto V
	}
	Fn15026(m)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn15027(m, 8985495, 375, 8635436)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dK = 0
	Fn15028(m, 14, 103, dK, dK)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
bU:
	as = aq
	X = aq
	Y = aZ
	goto j
bW:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	if dA < 0 {
		goto b2
	}
	dB = 1
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+dA<<(uint(dB)%32)))))
	if g1&8 != 0 {
		goto b3
	}
	dC = z + 2
b4:
	W = dC
	goto U
b2:
	W = z + 2
	goto U
b3:
	dC = z + dB
	goto b4
W:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if g3&24 != 16 {
		goto b5
	}
	ar = z + 1
b6:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if a0 < 0 {
		as = z
		X = ar
		Y = a0
		goto j
	}
	dD = 1
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+a0<<(uint(dD)%32)))))
	if g4&24 == 16 {
		ar = ar + dD
		goto b6
	}
	as = z
	X = ar
	Y = a0
	goto j
bX:
	if b3&4096 == 0 {
		goto W
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if g2 == 0 {
		goto W
	}
	goto bY
b5:
	as = z
	X = z
	Y = b2
	goto j
bZ:
	if dE == 93 {
		goto b1
	}
	if X != aq {
		aZ = Y
		aq = X
		goto bT
	}
	goto b0
V:
	hf = Fn14501(m, f, 512)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf == 0 {
		bm = l0
		bn = n
		bo = l2
		bp = b
		bq = d
		br = f
		bs = c
		bt = r
		bu = h
		goto e
	}
	bx = n
	by = 0
	cZ = dL
	bz = r
	goto x
M:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b5 = dV
	Z = hp
	a2 = G
	C = S
	goto be
a7:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if dR < 0 {
		at = F + 2
		goto L
	}
	dS = 1
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(dN+dR<<(uint(dS)%32)))))
	if hh&8 != 0 {
		goto b7
	}
	dT = F + 2
b8:
	at = dT
	goto L
b7:
	dT = F + dS
	goto b8
a8:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hj == 0 {
		G = F
		goto n
	}
	if dQ&4096 == 0 {
		G = F
		goto n
	}
	goto a9
bb:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(H)+1)))
	if d2 < 0 {
		au = H + 2
		goto N
	}
	d3 = 1
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(dY+d2<<(uint(d3)%32)))))
	if hl&8 != 0 {
		goto b9
	}
	d4 = H + 2
ca:
	au = d4
	goto N
b9:
	d4 = H + d3
	goto ca
bc:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hn == 0 {
		av = H
		goto o
	}
	if d1&4096 == 0 {
		av = H
		goto o
	}
	goto bd
bf:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = a2
	b7 = b5
cb:
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(hq+b7&255<<1))))
	if hr&24 == 16 {
		goto cc
	}
	d7 = b6
	d8 = b7
cd:
	t = d7
	aw = base.B2i32(d8&255 == 61)
	goto bg
cc:
	b8 = b6 + 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	if 0 <= b9 {
		b6 = b8
		b7 = b9
		goto cb
	}
	d7 = b8
	d8 = b9
	goto cd
k:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cI = y - 1
ce:
	fx = cI + 1
	fy = int32(*(*int8)(unsafe.Add(a, uint32(fx))))
	if fy < 0 {
		goto X
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(fw+fy<<1))))
	if jc&8 == 0 {
		goto X
	}
	aI = cI
cf:
	if uint32(aI) < uint32(y) {
		goto Y
	}
	fz = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	if fz < 0 {
		goto Y
	}
	fA = 1
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(fw+fz<<(uint(fA)%32)))))
	if jd&16 != 0 {
		aI = aI - fA
		goto cf
	}
Y:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+1))) = uint8(je)
	fB = 58
	fC = Fn28014(m, y, fB)
	a = m.M
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if jf == fB {
		goto cg
	}
	U = 0
ch:
	if U == 0 {
		goto Z
	}
	if y == U {
		goto Z
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if jg != 0 {
		goto ci
	}
Z:
	Fn15026(m)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	Fn15027(m, 8985495, 405, 8635436)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	fD = 0
	Fn15028(m, 14, 122, fD, fD)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
aa:
	fs = t + 1
	ft = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	if ft < 0 {
		y = fs
		goto k
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = ft
	cG = fs
cj:
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja+fu&255<<1))))
	if jb&24 != 16 {
		y = cG
		goto k
	}
	cH = cG + 1
	fv = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	if 0 <= fv {
		fu = fv
		cG = cH
		goto cj
	}
	y = cH
	goto k
g:
	Fn15026(m)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	Fn15027(m, 8985495, 524, 8635436)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	Fn15028(m, 14, 101, 8560041, b+32)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
bh:
	ee = d9
	ef = 0
	goto bj
bk:
	eg = C + 7
	if eg == t {
		goto ck
	}
	if aw != 0 {
		goto aa
	}
	y = t
	goto k
cl:
	eh = 8851689
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	if ei == 0 {
		goto cm
	}
	cd = C + 8
	ab = eh
	ce = 7
	ay = ei
cn:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ay != ej {
		a5 = ab
		a6 = ay
		goto s
	}
	if ej == 0 {
		a5 = ab
		a6 = ay
		goto s
	}
	if ce == 0 {
		a5 = ab
		a6 = ay
		goto s
	}
	cf = 1
	ek = ab + cf
	el = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if el != 0 {
		cd = cd + cf
		ab = ek
		ce = ce - cf
		ay = el
		goto cn
	}
	a5 = ek
	a6 = 0
s:
	em = a5
	en = a6
co:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if en-ht != 0 {
		goto g
	}
	if t != C+15 {
		goto bp
	}
	goto g
ck:
	if aw == 0 {
		goto cl
	}
	goto aa
cm:
	em = eh
	en = 0
	goto co
bl:
	et = eo
	eu = 0
	goto bn
bo:
	if aw == 0 {
		goto g
	}
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(ev)
	ew = t + 1
	ex = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	if ex < ev {
		aA = ew
		goto ab
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = ex
	cj = ew
cp:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(hv+ey&255<<1))))
	if hw&24 != 16 {
		aA = cj
		goto ab
	}
	ck = cj + 1
	ez = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	if 0 <= ez {
		ey = ez
		cj = ck
		goto cp
	}
	aA = ck
ab:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = aA - 1
cq:
	eB = cl + 1
	eC = int32(*(*int8)(unsafe.Add(a, uint32(eB))))
	if eC < 0 {
		goto ac
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(eA+eC<<1))))
	if hx&8 == 0 {
		goto ac
	}
	aB = cl
cr:
	if uint32(aB) < uint32(aA) {
		goto ad
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	if eD < 0 {
		goto ad
	}
	eE = 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(eA+eD<<(uint(eE)%32)))))
	if hy&16 != 0 {
		aB = aB - eE
		goto cr
	}
ad:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+1))) = uint8(hz)
	A = Fn15905(m, 12, 8985495, 533)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if A == 0 {
		j = l0
		o = n
		k = l2
		e = b
		g = d
		p = f
		i = c
		l = r
		q = h
		goto b
	}
	eF = Fn15919(m, C, 8985495, 535)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = eF
	if eF == eG {
		goto cs
	}
	hC = Fn14681(m, l0, Z, A+8, aA)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC == 0 {
		goto ct
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hF = Fn28015(m, Z, hE)
	a = m.M
	if hF == 0 {
		a9 = cZ
		goto t
	}
	eH = Fn14667(m, l0, Z)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if eH != 0 {
		a9 = eH
		goto t
	}
	eI = Fn14674(m, l0, Z)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	if eI != 0 {
		a9 = eI
		goto t
	}
	Fn15026(m)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	Fn15027(m, 8985495, 548, 8635436)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	eJ = 0
	Fn15028(m, 14, 103, eJ, eJ)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
ac:
	cl = eB
	goto cq
cs:
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
ct:
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
t:
	eK = 0
	hL = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(A))) = hL
	I = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	hM = Fn16524(m, I, A)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM == 0 {
		eR = eK
		goto cu
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = Fn15803(m, hO, A)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if aC != 0 {
		goto cv
	}
cw:
	eR = 1
cu:
	if eR != 0 {
		ah = eK
		goto c
	}
	Fn15026(m)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	Fn15027(m, 8985495, 554, 8635436)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	eS = 0
	Fn15028(m, 14, 524302, eS, eS)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = A
	l = r
	q = h
	goto b
cv:
	eL = 0
	if I == eL {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if aD <= 0 {
		goto u
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = hQ
	ba = aD<<2 - 4
	bb = eL
cx:
	hR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aC == hR {
		goto cy
	}
	eP = 4
	eQ = bb + 1
	if aD != eQ {
		aE = aE + eP
		ba = ba - eP
		bb = eQ
		goto cx
	}
u:
	hT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	Fn15908(m, hT, 8983477, 59)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	Fn15908(m, hV, 8983477, 60)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	Fn15908(m, aC, 8983477, 61)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto cw
cy:
	if bb != aD-1 {
		goto cz
	}
	eN = aD
	eO = bb
cA:
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	hS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = base.B2i32(hS != 0) | base.B2i32(eN < 3)
	goto u
cz:
	if ba != 0 {
		goto cB
	}
cC:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	eN = eM
	eO = eM - 1
	goto cA
cB:
	base.MemoryCopy(m, aE, aE+4, ba)
	goto cC
bq:
	cq = 0
	goto bu
cD:
	aG = eV + 1
	goto h
bs:
	eV = co + cm
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if h3 == 61 {
		goto cD
	}
	goto bt
bv:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = h4
	goto bw
bx:
	ad = t
	goto r
O:
	ct = e2
	goto bz
bB:
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if T == 0 {
		goto cE
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if id == 47 {
		goto cF
	}
	ie = Fn28022(m, T)
	a = m.M
	ig = Fn28022(m, B)
	a = m.M
	v = ie + ig + 2
	w = Fn15905(m, v, 8985495, 471)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if w == 0 {
		goto cG
	}
	if 2 <= uint32(v) {
		goto cH
	}
	if v == 0 {
		e9 = T
		goto cI
	}
	cu = w
	cv = T
ae:
	ij = 0
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ij)
	e9 = cv
cI:
	ik = Fn28022(m, e9)
	a = m.M
	il = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if il != 0 {
		goto cJ
	}
cK:
	bf = 9216739
	fa = 0
	if v == fa {
		goto cL
	}
	ae = fa
cM:
	fb = w + ae
	io = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if io == 0 {
		goto cN
	}
	fc = ae + 1
	if v != fc {
		ae = fc
		goto cM
	}
	cz = bf
af:
	iq = Fn28022(m, cz)
	a = m.M
cO:
	fg = 0
	if v == fg {
		goto cP
	}
	ag = fg
cQ:
	fh = w + ag
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if ir == 0 {
		goto cR
	}
	fi = ag + 1
	if v != fi {
		ag = fi
		goto cQ
	}
	cC = B
ag:
	it = Fn28022(m, cC)
	a = m.M
	Fn15908(m, B, 8985495, 481)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	x = w
ah:
	iv = *(*int32)(unsafe.Add(a, uint32(cY)))
	if iv == 0 {
		goto ai
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if iw == 47 {
		goto ai
	}
	Fn15026(m)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	Fn15027(m, 8985495, 488, 8635436)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	fn = 0
	Fn15028(m, 14, 125, fn, fn)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	Fn15908(m, x, 8985495, 489)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
cE:
	x = B
	goto ah
cF:
	x = B
	goto ah
cG:
	Fn15908(m, B, 8985495, 473)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
cH:
	bd = 0
cS:
	e6 = w + bd
	e7 = T + bd
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if e8 == 0 {
		goto cT
	}
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(e8)
	be = bd + 1
	if v-1 != be {
		bd = be
		goto cS
	}
	cu = w + be
	cv = T + be
	goto ae
cT:
	cu = e6
	cv = e7
	goto ae
cJ:
	im = Fn28022(m, w)
	a = m.M
	in = int32(*(*uint8)(unsafe.Add(a, uint32(im+w-1))))
	if in == 47 {
		goto cO
	}
	goto cK
cL:
	cz = bf
	goto af
cN:
	if ae == v-1 {
		goto cU
	}
	fd = w + ae
	af = 0
cV:
	fe = af + fd
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[235]))))
	if ff == 0 {
		goto cW
	}
	*(*uint8)(unsafe.Add(a, uint32(fe))) = uint8(ff)
	cw = af + 1
	if ae^-1+v != cw {
		af = cw
		goto cV
	}
	cx = af + 9216740
	cy = cw + fd
aj:
	ip = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(ip)
	cz = cx
	goto af
cU:
	cx = bf
	cy = fb
	goto aj
cW:
	cx = bf + af
	cy = fe
	goto aj
cP:
	cC = B
	goto ag
cR:
	if ag == v-1 {
		goto cX
	}
	fj = w + ag
	bg = 0
cY:
	fk = bg + fj
	fl = B + bg
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if fm == 0 {
		goto cZ
	}
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(fm)
	bh = bg + 1
	if ag^-1+v != bh {
		bg = bh
		goto cY
	}
	cA = B + bh
	cB = bh + fj
ak:
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(is)
	cC = cA
	goto ag
cX:
	cA = B
	cB = fh
	goto ak
cZ:
	cA = fl
	cB = fk
	goto ak
ai:
	fo = b + 36
	iB = m.G0
	J = iB - 176
	m.G0 = J
	iC = Fn12073(m, x, J+32)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if iC < 0 {
		goto c0
	}
	iI = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if iI&61440 == 16384 {
		goto c1
	}
	iO = Fn14348(m, x, 8623239)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	K = iO
l:
	m.G0 = J + 176
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if iQ != x {
		goto c2
	}
c3:
	if K != 0 {
		goto c4
	}
	cE = n
	cF = d
c5:
	i0 = Fn14501(m, f, 512)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if i0 == 0 {
		bm = l0
		bn = cE
		bo = l2
		bp = b
		bq = cF
		br = f
		bs = c
		bt = r
		bu = h
		goto e
	}
	bx = cE
	by = 0
	d = cF
	bz = r
	goto x
c0:
	Fn15026(m)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	Fn15027(m, 8985495, 806, 8851647)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = x
	iG = *(*int32)(unsafe.Add(a, _consts[236]))
	Fn15028(m, 2, iG, 9233551, J)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	K = 0
	goto l
c1:
	iJ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if iJ != 0 {
		goto c6
	}
	fp = Fn14680(m, x, fo)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if fp == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b+40))) = x
	K = fp
	goto l
c6:
	Fn15026(m)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	Fn15027(m, 8985495, 813, 8851647)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = x
	Fn15028(m, 14, 111, 8580673, J+16)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	K = 0
	goto l
c7:
	K = 0
	goto l
c2:
	Fn15908(m, x, 8985495, 498)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto c3
c8:
	Fn15026(m)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	Fn15027(m, 8985495, 515, 8635436)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	fq = 0
	Fn15028(m, 14, 524303, fq, fq)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	i5 = Fn14297(m, K)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	fr = bj
	goto bC
c4:
	if d != 0 {
		bj = d
		goto al
	}
	bi = Fn16511(m)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	if bi != 0 {
		goto c9
	}
da:
	if bi != 0 {
		bj = bi
		goto al
	}
	Fn15026(m)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	Fn15027(m, 8985495, 509, 8635436)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	cD = 0
	Fn15028(m, 14, 524303, cD, cD)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = Fn14297(m, K)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	j = l0
	o = n
	k = l2
	e = b
	g = cD
	p = f
	i = c
	l = r
	q = h
	goto b
al:
	iY = Fn16524(m, bj, n)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if iY == 0 {
		goto c8
	}
	cE = K
	cF = bj
	goto c5
c9:
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = 9588
	goto da
X:
	cI = fx
	goto ce
ci:
	fE = 1
	fF = U + fE
	jk = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(jk)
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = y - fE
db:
	fH = cJ + 1
	fI = int32(*(*int8)(unsafe.Add(a, uint32(fH))))
	if fI < 0 {
		goto am
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(fG+fI<<1))))
	if jl&8 == 0 {
		goto am
	}
	aJ = cJ
dc:
	if uint32(aJ) < uint32(y) {
		goto an
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if fJ < 0 {
		goto an
	}
	fK = 1
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(fG+fJ<<(uint(fK)%32)))))
	if jm&16 != 0 {
		aJ = aJ - fK
		goto dc
	}
an:
	jn = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+1))) = uint8(jn)
	fL = int32(*(*int8)(unsafe.Add(a, uint32(U)+1)))
	if fL < 0 {
		aK = fF
		goto ao
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cK = fF
	fM = fL
dd:
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(jo+fM&255<<1))))
	if jp&24 != 16 {
		aK = cK
		goto ao
	}
	cL = cK + 1
	fN = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	if 0 <= fN {
		cK = cL
		fM = fN
		goto dd
	}
	aK = cL
ao:
	jq = Fn28015(m, y, 8891180)
	a = m.M
	if jq == 0 {
		goto de
	}
	jt = Fn28015(m, y, 8738579)
	a = m.M
	if jt == 0 {
		goto df
	}
	fO = 0
	jw = Fn28015(m, y, 8594603)
	a = m.M
	if jw != 0 {
		ah = fO
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, jx, 8985495, 427)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fP = Fn15919(m, aK, 8985495, 428)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fP
	if fP != 0 {
		ah = fO
		goto c
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
cg:
	U = fC
	goto ch
am:
	cJ = fH
	goto db
de:
	jr = Fn14684(m, aK, cX)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if jr != 0 {
		ah = 0
		goto c
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
df:
	ju = Fn14684(m, aK, cY)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju != 0 {
		ah = 0
		goto c
	}
	j = l0
	o = n
	k = l2
	e = b
	g = d
	p = f
	i = c
	l = r
	q = h
	goto b
ax:
	fS = -1
	goto ay
az:
	fT = o
dg:
	cN = 0
	if g == cN {
		cP = cN
		goto ap
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if cO == 0 {
		cP = cN
		goto ap
	}
	fU = cO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fU
	jM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(jM != 0) | base.B2i32(cO < 3)
	jN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+fU<<2)))
	cP = jO
ap:
	Fn14299(m, fT)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if g == 0 {
		goto dh
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(g)))
	fV = jQ
di:
	if 0 < fV {
		fT = cP
		goto dg
	}
	goto aA
dh:
	fV = -1
	goto di
aB:
	cQ = e + 36
	if cQ == 0 {
		goto aq
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if fW == 0 {
		goto aq
	}
	jV = *(*int32)(unsafe.Add(a, uint32(fW)))
	jW = Fn27764(m, jV)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Fn28045(m, jX)
	a = m.M
	switch jW + 1 {
	case 0:
		goto ar
	case 1:
		goto ar
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[236])) = 28
ar:
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	goto aE
aF:
	j1 = m.G0
	ai = j1 - 32
	m.G0 = ai
	fY = *(*int32)(unsafe.Add(a, _consts[237]))
	if fY == 0 {
		goto dj
	}
	f0 = fY
dk:
	j2 = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	j3 = m.T0[j2].(func(*base.Module, int32) int32)(m, ai+4)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = fX
	j5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+16))
	j7 = m.T0[j6].(func(*base.Module, int32) int32)(m, ai+4)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	m.G0 = ai + 32
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	goto aG
dj:
	fZ = 25510188
	*(*int32)(unsafe.Add(a, _consts[237])) = fZ
	f0 = fZ
	goto dk
}
func Fn17587(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn17750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, kp, b, kq, kr, ks, eD, kt, ku, q, kv, kw, kx, eE, ky, kz int32
	var kA, bq, eF, g, aw, kB, kC, eG, kD, br, kE, c, eH, d, eI, eJ int32
	var j, bs, ax, eK, r, kF, f, kG, bt, s, eL, ay, P, t, bu, Q int32
	var bv, R, eM, eN, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, eO, kW, eP, bw, kX, u, bx, S, T, eQ, eR, az, by int32
	var bz, U, eS, eT, eU, bA, bB, eV, v, bC, bD, eW, eX, bE, eY, bF int32
	var eZ, bG, e0, bH, e1, e2, e3, e4, e5, kY, e6, kZ, e7, bI, k0, w int32
	var bJ, V, W, e8, e9, aA, bK, bL, X, fa, fb, fc, bM, bN, fd, x int32
	var bO, bP, fe, ff, bQ, fg, bR, fh, bS, fi, bT, fj, fk, fl, fm, fn int32
	var k1, fo, k2, fp, bU, k3, y, bV, Y, Z, fq, fr, aB, bW, bX, aa int32
	var fs, ft, fu, bY, bZ, fv, z, b0, b1, fw, fx, b2, fy, b3, fz, b4 int32
	var fA, b5, fB, fC, fD, fE, fF, k4, fG, k5, b6, aC, b7, b8, k6, aD int32
	var b9, k7, k8, A, k9, la, lb, lc, aE, ld, le, lf, n, aF, lg, k int32
	var lh, ca, cb, fH, fI, aG, li, cc, aH, fJ, fK, fL, fM, aI, cd, aJ int32
	var fN, aK, aL, fO, fP, fQ, ce, fR, fS, fT, fU, fV, cf, fW, fX, fY int32
	var cg, fZ, f0, aM, lj, l, lk, aN, ch, f1, f2, aO, ll, ci, aP, f3 int32
	var f4, f5, f6, aQ, cj, aR, f7, aS, aT, f8, f9, ck, ga, gb, gc, gd int32
	var cl, ge, gf, gg, cm, gh, lm, gi, ln, lo, lp, gj, gk, cn, lq, lr int32
	var B, co, ab, ac, gl, gm, aU, cp, cq, ad, gn, gp, gq, cr, cs, gr int32
	var C, ct, cu, gs, gt, cv, gu, cw, gv, cx, gw, cy, gx, gy, gz, gA int32
	var gB, ls, lt, lu, gC, gD, cz, lv, gE, lw, D, cA, E, cB, gF, cC int32
	var cD, lx, ae, gG, gH, gI, gJ, cE, cF, gK, aV, gL, cG, gM, cH, gN int32
	var cI, gO, gP, gQ, cJ, cK, gR, cL, gS, gT, cM, gU, gV, gW, ly, lz int32
	var gX, aW, gY, lA, lB, aX, lC, gZ, g0, g1, g2, g3, g4, lD, lE, o int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, F, cN int32
	var af, ag, g5, g6, aY, cO, cP, ah, g7, g8, g9, cQ, cR, ha, G, cS int32
	var cT, hb, hc, cU, hd, cV, he, cW, hf, cX, hg, hh, hi, hj, hk, aZ int32
	var lT, lU, hl, ai, cY, hm, hn, cZ, ho, hp, hq, lV, hr, hs, c0, lW int32
	var ht, lX, H, c1, I, c2, hu, c3, c4, lY, aj, hv, hw, hx, hy, c5 int32
	var c6, hz, a0, hA, c7, hB, c8, hC, c9, hD, hE, hF, da, db, hG, dc int32
	var hH, hI, dd, hJ, hK, hL, lZ, de, hM, df, ma, hN, ak, dg, hO, hP int32
	var dh, hQ, hR, hS, hT, hU, a1, mb, J, di, K, dj, hV, dk, dl, mc int32
	var al, hW, hX, hY, hZ, dm, dn, h0, a2, h1, do, h2, dp, h3, dq, h4 int32
	var h5, h6, dr, ds, h7, dt, h8, h9, du, ia, ib, ic, md, dv, dw, id int32
	var dx, am, me, mf, dy, ie, ig, dz, ih, ii, dA, ij, ik, mg, mh, dB int32
	var dC, il, dD, an, mi, mj, dE, im, in, dF, io, ip, dG, iq, dH, mk int32
	var ir, is, dI, ml, dJ, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var a3, iE, dK, iF, dL, ao, a4, iG, dM, iH, iI, a5, dN, iJ, dO, iK int32
	var iL, a6, iM, mm, dP, iN, iO, dQ, ap, dR, dS, iP, dT, iQ, a7, dU int32
	var iR, dV, iS, iT, a8, iU, dW, dX, iV, iW, a9, mn, mo, iX, aq, dY int32
	var iY, iZ, dZ, i0, i1, i2, mp, i3, i4, i5, d0, mq, i6, mr, L, d1 int32
	var N, d2, i7, d3, d4, ms, ar, i8, i9, ja, jb, d5, d6, jc, ba, jd int32
	var d7, je, d8, jf, d9, jg, jh, ji, ea, eb, jj, ec, jk, jl, ed, jm int32
	var jn, jo, jp, jq, jr, js, bb, ee, ef, mt, mu, O, mv, mw, bc, mx int32
	var my, bd, jt, eg, eh, ju, jv, ei, ej, jw, ek, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, el, jL, mz, em, be, mA, en int32
	var jM, jN, eo, as, bf, jO, ep, jP, jQ, bg, eq, jR, er, jS, jT, bh int32
	var jU, jV, es, jW, et, bi, mB, mC, mD, jX, mE, eu, jY, jZ, bj, ev int32
	var ew, p, bk, mF, h, mG, mH, mI, mJ, mK, mL, mM, mN, mO, j0, ex int32
	var j1, mP, mQ, mR, j2, mS, mT, ey, j3, ez, mU, mV, mW, j4, eA, j5 int32
	var eB, bl, bm, bn, mX, mY, bo, mZ, m0, j6, m1, bp, j7, m2, j8, m3 int32
	var m4, m5, m6, m7, m8, eC, i, m9, na, nb, nc, at, au, nd, ne, av int32
	var nf, ng, j9, nh, ni, ka, nj, nk, kb, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, kc, kd, ke, nv, nw, kf, nx, ny, kg, kh, ki, nz, nA int64
	var kj, kk, kl, nB, nC, km, kn, ko int64
	_, _ = m3, m5
	e = 0
	kp = m.G0
	b = kp - 336
	m.G0 = b
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if kq == e {
		av = e
		goto c
	}
	if l9 != 0 {
		goto k
	}
l:
	if l8 == 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(eD)+56))
	if uint32(l10) < uint32(kt) {
		av = e
		goto c
	}
	if l1 == 0 {
		goto n
	}
	bq = l2
	eF = l3
	g = eD
	aw = e
o:
	if eF != 64 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eH = c * 5
	d = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eI = d * 3
	eJ = c * d
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j == 95232 {
		goto q
	}
	bs = 128
r:
	ax = bs * c
	eK = (eH+eI+eJ)<<10 + c<<11 + ax + 1024
	r = Fn15905(m, eK, 8981121, 197)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if r == 0 {
		at = e
		au = aw
		goto d
	}
	f = Fn15082(m)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if f == 0 {
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	bt = kE >> 2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	s = r + ax
	eL = s + 1024
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eL
	ay = 10
	P = eL + eJ<<(uint(ay)%32)
	t = P + eH<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = t + d<<11
	bu = t + eI<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	Q = c << (uint(ay) % 32)
	bv = bu + Q
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bv
	R = Q + P
	eM = R + Q
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eM
	eN = Q + eM
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b - -64
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kI = Fn17730(m, f, kH, l0+16, b+220)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if kI == 0 {
		i = e
		goto b
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kL = Fn15085(m, f, kK, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL == 0 {
		i = e
		goto b
	}
	kN = Fn15090(m, f, l0+112, 32)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN == 0 {
		i = e
		goto b
	}
	kP = Fn15090(m, f, l6, 32)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == 0 {
		i = e
		goto b
	}
	kR = Fn15090(m, f, bq, 64)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR == 0 {
		i = e
		goto b
	}
	kT = Fn15095(m, f, b+128, 64)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if kT == 0 {
		i = e
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	eO = kV << 10
	if eO != 0 {
		goto s
	}
t:
	if d != 0 {
		goto u
	}
v:
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	e6 = kY << 10
	if e6 != 0 {
		goto w
	}
x:
	if c != 0 {
		goto y
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	fG = k4 << 10
	if fG == 0 {
		goto h
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	base.MemoryCopy(m, R, k5, fG)
h:
	b6 = d<<10 + t
	aC = eN + Q
	b7 = d << 10
	b8 = e
z:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	nl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ns
	if d != 0 {
		goto A
	}
B:
	Fn15911(m, b+256, 66)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if b7 != 0 {
		goto C
	}
D:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if lp != 0 {
		goto E
	}
F:
	Fn17738(m, b+220, b+232, b+248)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if lu != 0 {
		goto G
	}
H:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if lz != 0 {
		goto I
	}
J:
	Fn17727(m, b+240, j, r, ax)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	o = 0
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lG = Fn15085(m, f, lF, o)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 0 {
		i = o
		goto b
	}
	lI = Fn15090(m, f, bq, 64)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	if lI == 0 {
		i = o
		goto b
	}
	lK = Fn15090(m, f, r, ax)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	if lK == 0 {
		i = o
		goto b
	}
	lM = Fn15095(m, f, b - -64, bt)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if lM == 0 {
		i = o
		goto b
	}
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	lQ = Fn17734(m, s, b - -64, bt, f, lO, lP)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ == 0 {
		i = o
		goto b
	}
	lS = m.G0
	F = lS - 16
	cN = 256
	af = 1
K:
	ag = int32(uint32(cN) >> 1)
	if 0 < af {
		goto L
	}
M:
	hj = af << 1
	if hj < 256 {
		cN = ag
		af = hj
		goto K
	}
	if d != 0 {
		goto N
	}
O:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if lV != 0 {
		goto P
	}
Q:
	if c != 0 {
		goto R
	}
S:
	if d != 0 {
		goto T
	}
U:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ik != 0 {
		goto V
	}
W:
	dH = 0
	mk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if mk != 0 {
		goto X
	}
	a3 = dH
Y:
	if d != 0 {
		goto Z
	}
	a6 = dH
aa:
	if a3 == 0 {
		goto ab
	}
	iM = 0
	mm = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dP = mm
	iN = iM
	iO = iM
ac:
	dQ = 0
	ap = iO
ad:
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+dP)))
	dS = -1
	iP = 31
	dT = (dR ^ dS) >> (uint(iP) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dT
	iQ = dT ^ dS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iQ
	a7 = iQ&(0-dR) | dT&dR
	dU = (ap - a7 ^ a7 | (ap ^ a7) ^ ap) >> (uint(iP) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dU
	iR = dU ^ dS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iR
	dV = iR&ap | dU&a7
	iS = dQ + 4
	if iS != 1024 {
		dQ = iS
		ap = dV
		goto ad
	}
	iT = iN + 1
	if iT != a3 {
		dP = dP + 1024
		iN = iT
		iO = dV
		goto ac
	}
	a8 = dV
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dW = br - iU
	dX = j - iU
	iV = ((a6-dW^dW|(dW^a6)^a6)&(a8-dX^dX|(a8^dX)^a8) ^ -1) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iV
	if iV != 0 {
		goto i
	}
	if c != 0 {
		goto af
	}
	i3 = a3
ag:
	if i3 == 0 {
		goto ah
	}
	i4 = 0
	i5 = i4
	d0 = i4
ai:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	i6 = mq + d0
	mr = m.G0
	L = mr - 16
	d1 = 256
	N = 1
aj:
	d2 = int32(uint32(d1) >> 1)
	if d2 != 0 {
		goto ak
	}
	ea = N << 1
al:
	if ea < 256 {
		d1 = d2
		N = ea
		goto aj
	}
	eb = 0
am:
	jj = i6 + eb
	ko = int64(*(*uint32)(unsafe.Add(a, uint32(jj))))
	ec = base.I32_wrap_i64(int64(uint64(ko*8395782&4294967294*8380417+ko*41978) >> 32))
	jk = ec - 8380417
	jl = -1
	ed = jk & (ec ^ jl) >> 31
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ed
	jm = ed ^ jl
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = jm
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk&jm | ec&ed
	jn = eb + 4
	if jn != 1024 {
		eb = jn
		goto am
	}
	jo = i5 + 1
	jp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(jo) < uint32(jp) {
		i5 = jo
		d0 = d0 + 1024
		goto ai
	}
	jq = jp
an:
	if c != 0 {
		goto ao
	}
	em = jq
ap:
	be = 0
	if em != 0 {
		goto aq
	}
	bh = be
ar:
	if c != 0 {
		goto as
	}
	bj = be
at:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= bh-j^j|(j^bh)^bh {
		goto au
	}
	ew = (ev - bj ^ bj | (bj ^ ev) ^ ev) >> 31
av:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	if ew != 0 {
		goto i
	}
	p = b + 196
	bk = 0
	mF = m.G0
	h = mF - 32
	m.G0 = h
	if l8 == bk {
		eC = bk
		goto j
	}
	mG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(g)+56))
	mI = Fn15941(m, h, l8, mH)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if mI == 0 {
		goto e
	}
	mK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	mM = Fn15951(m, h, mK, mL)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if mM == 0 {
		goto e
	}
	mO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if mO != 0 {
		goto aw
	}
ax:
	mT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ez = ey + j3
	mU = Fn15934(m, h, ez, h+28)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU == 0 {
		goto e
	}
	if ez != 0 {
		goto ay
	}
az:
	if 0 < ey {
		goto aA
	}
aB:
	m3 = Fn15947(m, h)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	eC = 1
j:
	m.G0 = h + 32
	i = eC
b:
	Fn15083(m, f)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	Fn15910(m, r, eK, 8981121, 303)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	Fn15911(m, b+128, 64)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	Fn15911(m, b - -64, 64)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	at = i
	au = aw
d:
	Fn15083(m, au)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	Fn15911(m, b, 64)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	av = at
c:
	m.G0 = b + 336
	return av
k:
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	*(*int32)(unsafe.Add(a, uint32(l9))) = ks
	goto l
m:
	av = base.B2i32(l9 != 0)
	goto c
n:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Fn17748(m, ku, l0+48, l7, 0, l4, l5)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if q == 0 {
		av = e
		goto c
	}
	kw = Fn15090(m, q, l2, l3)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if kw == 0 {
		at = e
		au = q
		goto d
	}
	eE = 64
	ky = Fn15095(m, q, b, eE)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	if ky == 0 {
		at = e
		au = q
		goto d
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = b
	eF = eE
	g = kA
	aw = q
	goto o
a:
	return 0
p:
	Fn15026(m)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	Fn15027(m, 8981121, 186, 8717471)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	eG = 0
	Fn15028(m, 57, 142, eG, eG)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	at = e
	au = aw
	goto d
q:
	bs = 192
	goto r
s:
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	base.MemoryCopy(m, t, kW, eO)
	goto t
u:
	eP = d
	bw = t
aC:
	kX = m.G0
	u = kX - 16
	bx = 256
	S = 1
aD:
	T = int32(uint32(bx) >> 1)
	if 0 < S {
		goto aE
	}
aF:
	e4 = S << 1
	if e4 < 256 {
		bx = T
		S = e4
		goto aD
	}
	e5 = eP - 1
	if e5 != 0 {
		eP = e5
		bw = bw + 1024
		goto aC
	}
	goto v
aE:
	eQ = 2
	eR = 0
	az = eR
	by = bw
	bz = eR
aG:
	if T != 0 {
		goto aH
	}
aI:
	e3 = bz + 1
	if e3 != S {
		az = az + bx&510
		by = by + T<<3
		bz = e3
		goto aG
	}
	goto aF
aH:
	nf = int64(*(*uint32)(unsafe.Add(a, uint32(S<<(uint(eQ)%32)+23643344+bz<<2))))
	U = by
	eS = az
aJ:
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	eU = U + T<<(uint(eQ)%32)
	ng = int64(*(*uint32)(unsafe.Add(a, uint32(eU))))
	j9 = ng * nf
	bA = base.I32_wrap_i64(int64(uint64(j9*4236238847&4294967295*8380417+j9) >> 32))
	bB = 8380417
	eV = bA - bB
	v = -1
	bC = 31
	bD = eV & (bA ^ v) >> (uint(bC) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bD
	eW = bD ^ v
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eW
	eX = eV&eW | bA&bD
	bE = eT + eX
	eY = bE - bB
	bF = eY & (bE ^ v) >> (uint(bC) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bF
	eZ = bF ^ v
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = eZ
	*(*int32)(unsafe.Add(a, uint32(U))) = eZ&eY | bE&bF
	bG = eT - eX
	e0 = bG + bB
	bH = bG & (e0 ^ v) >> (uint(bC) % 32)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bH
	e1 = bH ^ v
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(eU))) = e1&bG | e0&bH
	e2 = eS + 1
	if uint32(e2) < uint32(T+az) {
		U = U + 4
		eS = e2
		goto aJ
	}
	goto aI
w:
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	base.MemoryCopy(m, P, kZ, e6)
	goto x
y:
	e7 = c
	bI = P
aK:
	k0 = m.G0
	w = k0 - 16
	bJ = 256
	V = 1
aL:
	W = int32(uint32(bJ) >> 1)
	if 0 < V {
		goto aM
	}
aN:
	fm = V << 1
	if fm < 256 {
		bJ = W
		V = fm
		goto aL
	}
	fn = e7 - 1
	if fn != 0 {
		e7 = fn
		bI = bI + 1024
		goto aK
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	fo = k1 << 10
	if fo != 0 {
		goto aO
	}
aP:
	fp = c
	bU = R
aQ:
	k3 = m.G0
	y = k3 - 16
	bV = 256
	Y = 1
aR:
	Z = int32(uint32(bV) >> 1)
	if 0 < Y {
		goto aS
	}
aT:
	fE = Y << 1
	if fE < 256 {
		bV = Z
		Y = fE
		goto aR
	}
	fF = fp - 1
	if fF != 0 {
		fp = fF
		bU = bU + 1024
		goto aQ
	}
	goto h
aM:
	e8 = 2
	e9 = 0
	aA = e9
	bK = bI
	bL = e9
aU:
	if W != 0 {
		goto aV
	}
aW:
	fl = bL + 1
	if fl != V {
		aA = aA + bJ&510
		bK = bK + W<<3
		bL = fl
		goto aU
	}
	goto aN
aV:
	nh = int64(*(*uint32)(unsafe.Add(a, uint32(V<<(uint(e8)%32)+23643344+bL<<2))))
	X = bK
	fa = aA
aX:
	fb = *(*int32)(unsafe.Add(a, uint32(X)))
	fc = X + W<<(uint(e8)%32)
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(fc))))
	ka = ni * nh
	bM = base.I32_wrap_i64(int64(uint64(ka*4236238847&4294967295*8380417+ka) >> 32))
	bN = 8380417
	fd = bM - bN
	x = -1
	bO = 31
	bP = fd & (bM ^ x) >> (uint(bO) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bP
	fe = bP ^ x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fe
	ff = fd&fe | bM&bP
	bQ = fb + ff
	fg = bQ - bN
	bR = fg & (bQ ^ x) >> (uint(bO) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bR
	fh = bR ^ x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fh
	*(*int32)(unsafe.Add(a, uint32(X))) = fh&fg | bQ&bR
	bS = fb - ff
	fi = bS + bN
	bT = bS & (fi ^ x) >> (uint(bO) % 32)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bT
	fj = bT ^ x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(fc))) = fj&bS | fi&bT
	fk = fa + 1
	if uint32(fk) < uint32(W+aA) {
		X = X + 4
		fa = fk
		goto aX
	}
	goto aW
aO:
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	base.MemoryCopy(m, R, k2, fo)
	goto aP
aS:
	fq = 2
	fr = 0
	aB = fr
	bW = bU
	bX = fr
aY:
	if Z != 0 {
		goto aZ
	}
a0:
	fD = bX + 1
	if fD != Y {
		aB = aB + bV&510
		bW = bW + Z<<3
		bX = fD
		goto aY
	}
	goto aT
aZ:
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(Y<<(uint(fq)%32)+23643344+bX<<2))))
	aa = bW
	fs = aB
a1:
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	fu = aa + Z<<(uint(fq)%32)
	nk = int64(*(*uint32)(unsafe.Add(a, uint32(fu))))
	kb = nk * nj
	bY = base.I32_wrap_i64(int64(uint64(kb*4236238847&4294967295*8380417+kb) >> 32))
	bZ = 8380417
	fv = bY - bZ
	z = -1
	b0 = 31
	b1 = fv & (bY ^ z) >> (uint(b0) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b1
	fw = b1 ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fw
	fx = fv&fw | bY&b1
	b2 = ft + fx
	fy = b2 - bZ
	b3 = fy & (b2 ^ z) >> (uint(b0) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b3
	fz = b3 ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fz
	*(*int32)(unsafe.Add(a, uint32(aa))) = fz&fy | b2&b3
	b4 = ft - fx
	fA = b4 + bZ
	b5 = b4 & (fA ^ z) >> (uint(b0) % 32)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b5
	fB = b5 ^ z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(fu))) = fB&b4 | fA&b5
	fC = fs + 1
	if uint32(fC) < uint32(Z+aB) {
		aa = aa + 4
		fs = fC
		goto a1
	}
	goto a0
A:
	aD = b6
	b9 = 0
a2:
	k7 = b9 + b8
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(k7)
	k8 = m.G0
	A = k8 - 640
	m.G0 = A
	k9 = Fn15085(m, f, k6, 0)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if k9 != 1 {
		goto f
	}
	lb = Fn15090(m, f, b+256, 66)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	if lb != 1 {
		goto f
	}
	if br == 524288 {
		goto a3
	}
	aE = 576
a4:
	ld = Fn15095(m, f, A, aE)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld != 1 {
		goto f
	}
	lf = m.G0
	n = lf - 16
	m.G0 = n
	if aE < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	if br == 524288 {
		goto a5
	}
	aM = n + 4
	lj = m.G0
	l = lj - 16
	lk = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = 0
	ch = lk
a6:
	if uint32(ch) < 9 {
		goto g
	}
	f1 = 9
	f2 = ch - f1
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = f2
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + f1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = 131072
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	f4 = 262143
	f5 = f3 & f4
	f6 = aP - f5
	aQ = 31
	cj = f6 >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cj
	aR = -1
	f7 = cj ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f7
	aS = aD + aN
	aT = 8511489
	*(*int32)(unsafe.Add(a, uint32(aS))) = f7&f6 | cj&(aT-f5)
	f8 = ci<<14&245760 | int32(uint32(f3)>>18)
	f9 = aP - f8
	ck = f9 >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ck
	ga = ck ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ga
	gb = 4
	*(*int32)(unsafe.Add(a, uint32(aS+gb))) = ga&f9 | ck&(aT-f8)
	gc = int32(uint32(ci)>>(uint(gb)%32)) & f4
	gd = aP - gc
	cl = gd >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cl
	ge = cl ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = ge&gd | cl&(aT-gc)
	gf = ll<<10 | int32(uint32(ci)>>22)
	gg = aP - gf
	cm = gg >> (uint(aQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cm
	gh = cm ^ aR
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gh
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = gh&gg | cm&(aT-gf)
	if uint32(aN) < 1008 {
		aN = aN + 16
		ch = f2
		goto a6
	}
g:
	m.G0 = n + 16
f:
	Fn15911(m, A, 640)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	m.G0 = A + 640
	gi = b9 + 1
	if d != gi {
		aD = aD + 1024
		b9 = gi
		goto a2
	}
	goto B
a3:
	aE = 640
	goto a4
a5:
	aF = n + 4
	lg = m.G0
	k = lg - 16
	lh = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ca = lh
	cb = 0
a7:
	if uint32(ca) < 10 {
		goto a8
	}
	fH = 10
	fI = ca - fH
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fI
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG + fH
	li = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = 524288
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	fK = 1048575
	fL = fJ & fK
	fM = aH - fL
	aI = 31
	cd = fM >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cd
	aJ = -1
	fN = cd ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fN
	aK = aD + cb
	aL = 8904705
	*(*int32)(unsafe.Add(a, uint32(aK))) = fN&fM | cd&(aL-fL)
	fO = 12
	fP = cc<<(uint(fO)%32)&1044480 | int32(uint32(fJ)>>20)
	fQ = aH - fP
	ce = fQ >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ce
	fR = ce ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fR
	fS = 4
	*(*int32)(unsafe.Add(a, uint32(aK+fS))) = fR&fQ | ce&(aL-fP)
	fT = 8
	fU = int32(uint32(cc)>>(uint(fT)%32)) & fK
	fV = aH - fU
	cf = fV >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cf
	fW = cf ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fW
	*(*int32)(unsafe.Add(a, uint32(aK+fT))) = fW&fV | cf&(aL-fU)
	fX = li<<(uint(fS)%32) | int32(uint32(cc)>>28)
	fY = aH - fX
	cg = fY >> (uint(aI) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cg
	fZ = cg ^ aJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fZ
	*(*int32)(unsafe.Add(a, uint32(aK+fO))) = fZ&fY | cg&(aL-fX)
	f0 = cb + 16
	if f0 != 1024 {
		ca = fI
		cb = f0
		goto a7
	}
a8:
	goto g
C:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	base.MemoryCopy(m, lo, b6, b7)
	goto D
E:
	gj = 0
	gk = gj
	cn = gj
a9:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lr = m.G0
	B = lr - 16
	co = 256
	ab = 1
ba:
	ac = int32(uint32(co) >> 1)
	if 0 < ab {
		goto bb
	}
bc:
	gA = ab << 1
	if gA < 256 {
		co = ac
		ab = gA
		goto ba
	}
	gB = gk + 1
	ls = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(gB) < uint32(ls) {
		gk = gB
		cn = cn + 1024
		goto a9
	}
	goto F
bb:
	gl = 2
	gm = 0
	aU = gm
	cp = lq + cn
	cq = gm
bd:
	if ac != 0 {
		goto be
	}
bf:
	gz = cq + 1
	if gz != ab {
		aU = aU + co&510
		cp = cp + ac<<3
		cq = gz
		goto bd
	}
	goto bc
be:
	nt = int64(*(*uint32)(unsafe.Add(a, uint32(ab<<(uint(gl)%32)+23643344+cq<<2))))
	ad = cp
	gn = aU
bg:
	gp = *(*int32)(unsafe.Add(a, uint32(ad)))
	gq = ad + ac<<(uint(gl)%32)
	nu = int64(*(*uint32)(unsafe.Add(a, uint32(gq))))
	kc = nu * nt
	cr = base.I32_wrap_i64(int64(uint64(kc*4236238847&4294967295*8380417+kc) >> 32))
	cs = 8380417
	gr = cr - cs
	C = -1
	ct = 31
	cu = gr & (cr ^ C) >> (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cu
	gs = cu ^ C
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gs
	gt = gr&gs | cr&cu
	cv = gp + gt
	gu = cv - cs
	cw = gu & (cv ^ C) >> (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cw
	gv = cw ^ C
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(ad))) = gv&gu | cv&cw
	cx = gp - gt
	gw = cx + cs
	cy = cx & (gw ^ C) >> (uint(ct) % 32)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cy
	gx = cy ^ C
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(gq))) = gx&cx | gw&cy
	gy = gn + 1
	if uint32(gy) < uint32(ac+aU) {
		ad = ad + 4
		gn = gy
		goto bg
	}
	goto bf
G:
	gC = 0
	gD = gC
	cz = gC
bh:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gE = lv + cz
	lw = m.G0
	D = lw - 16
	cA = 256
	E = 1
bi:
	cB = int32(uint32(cA) >> 1)
	if cB != 0 {
		goto bj
	}
	cJ = E << 1
bk:
	if cJ < 256 {
		cA = cB
		E = cJ
		goto bi
	}
	cK = 0
bl:
	gR = gE + cK
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(gR))))
	cL = base.I32_wrap_i64(int64(uint64(ke*8395782&4294967294*8380417+ke*41978) >> 32))
	gS = cL - 8380417
	gT = -1
	cM = gS & (cL ^ gT) >> 31
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cM
	gU = cM ^ gT
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gU
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS&gU | cL&cM
	gV = cK + 4
	if gV != 1024 {
		cK = gV
		goto bl
	}
	gW = gD + 1
	ly = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(gW) < uint32(ly) {
		gD = gW
		cz = cz + 1024
		goto bh
	}
	goto H
bj:
	gF = 2
	cC = 0
	cD = gE
bm:
	lx = *(*int32)(unsafe.Add(a, uint32(cA&510<<(uint(gF)%32)+23643344+(cC^-1)<<2)))
	ae = cD
	gG = E
bn:
	gH = ae + E<<(uint(gF)%32)
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	cE = gI + gJ
	cF = 8380417
	gK = cE - cF
	aV = -1
	gL = 31
	cG = gK & (cE ^ aV) >> (uint(gL) % 32)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cG
	gM = cG ^ aV
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gM
	*(*int32)(unsafe.Add(a, uint32(ae))) = gM&gK | cE&cG
	kd = base.I64_extend_i32_u(gJ-gI+cF) * base.I64_extend_i32_u(8380417-lx)
	cH = base.I32_wrap_i64(int64(uint64(kd*4236238847&4294967295*8380417+kd) >> 32))
	gN = cH - cF
	cI = gN & (cH ^ aV) >> (uint(gL) % 32)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cI
	gO = cI ^ aV
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gO
	*(*int32)(unsafe.Add(a, uint32(gH))) = gO&gN | cH&cI
	gP = gG - 1
	if gP != 0 {
		ae = ae + 4
		gG = gP
		goto bn
	}
	gQ = cC + 1
	if gQ != cB {
		cC = gQ
		cD = cD + E<<3
		goto bm
	}
	cJ = E << 1
	goto bk
I:
	gX = 0
	aW = gX
	gY = gX
bo:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aX = 0
bp:
	lC = *(*int32)(unsafe.Add(a, uint32(lA+aW+aX)))
	gZ = lC + 127
	g0 = int32(uint32(gZ) >> 7)
	if uint32(gZ) <= 8285311 {
		goto bq
	}
	g1 = 0
br:
	if j == 261888 {
		goto bs
	}
	g2 = g1
bt:
	*(*int32)(unsafe.Add(a, uint32(lB+aW+aX))) = g2
	g3 = aX + 4
	if g3 != 1024 {
		aX = g3
		goto bp
	}
	g4 = gY + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(g4) < uint32(lD) {
		aW = aW + 1024
		gY = g4
		goto bo
	}
	goto J
bq:
	g1 = int32(uint32(g0*11275+8388608) >> 24)
	goto br
bs:
	g2 = int32(uint32(g0*1025+2097152)>>22) & 15
	goto bt
L:
	g5 = 2
	g6 = 0
	aY = g6
	cO = s
	cP = g6
bu:
	if ag != 0 {
		goto bv
	}
bw:
	hi = cP + 1
	if hi != af {
		aY = aY + cN&510
		cO = cO + ag<<3
		cP = hi
		goto bu
	}
	goto M
bv:
	nv = int64(*(*uint32)(unsafe.Add(a, uint32(af<<(uint(g5)%32)+23643344+cP<<2))))
	ah = cO
	g7 = aY
bx:
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	g9 = ah + ag<<(uint(g5)%32)
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(g9))))
	kf = nw * nv
	cQ = base.I32_wrap_i64(int64(uint64(kf*4236238847&4294967295*8380417+kf) >> 32))
	cR = 8380417
	ha = cQ - cR
	G = -1
	cS = 31
	cT = ha & (cQ ^ G) >> (uint(cS) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cT
	hb = cT ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hb
	hc = ha&hb | cQ&cT
	cU = g8 + hc
	hd = cU - cR
	cV = hd & (cU ^ G) >> (uint(cS) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cV
	he = cV ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(ah))) = he&hd | cU&cV
	cW = g8 - hc
	hf = cW + cR
	cX = cW & (hf ^ G) >> (uint(cS) % 32)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cX
	hg = cX ^ G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(g9))) = hg&cW | hf&cX
	hh = g7 + 1
	if uint32(hh) < uint32(ag+aY) {
		ah = ah + 4
		g7 = hh
		goto bx
	}
	goto bw
N:
	hk = d
	aZ = o
by:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	lU = m.G0
	hl = lU - 16
	ai = 0
bz:
	nx = int64(*(*uint32)(unsafe.Add(a, uint32(s+ai))))
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(aZ+t+ai))))
	kg = nx * ny
	cY = base.I32_wrap_i64(int64(uint64(kg*4236238847&4294967295*8380417+kg) >> 32))
	hm = cY - 8380417
	hn = -1
	cZ = hm & (cY ^ hn) >> 31
	*(*int32)(unsafe.Add(a, uint32(hl)+8)) = cZ
	ho = cZ ^ hn
	*(*int32)(unsafe.Add(a, uint32(hl)+12)) = ho
	*(*int32)(unsafe.Add(a, uint32(lT+aZ+ai))) = hm&ho | cY&cZ
	hp = ai + 4
	if hp != 1024 {
		ai = hp
		goto bz
	}
	hq = hk - 1
	if hq != 0 {
		hk = hq
		aZ = aZ + 1024
		goto by
	}
	goto O
P:
	hr = 0
	hs = hr
	c0 = hr
bA:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ht = lW + c0
	lX = m.G0
	H = lX - 16
	c1 = 256
	I = 1
bB:
	c2 = int32(uint32(c1) >> 1)
	if c2 != 0 {
		goto bC
	}
	da = I << 1
bD:
	if da < 256 {
		c1 = c2
		I = da
		goto bB
	}
	db = 0
bE:
	hG = ht + db
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(hG))))
	dc = base.I32_wrap_i64(int64(uint64(ki*8395782&4294967294*8380417+ki*41978) >> 32))
	hH = dc - 8380417
	hI = -1
	dd = hH & (dc ^ hI) >> 31
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dd
	hJ = dd ^ hI
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH&hJ | dc&dd
	hK = db + 4
	if hK != 1024 {
		db = hK
		goto bE
	}
	hL = hs + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(hL) < uint32(lZ) {
		hs = hL
		c0 = c0 + 1024
		goto bA
	}
	goto Q
bC:
	hu = 2
	c3 = 0
	c4 = ht
bF:
	lY = *(*int32)(unsafe.Add(a, uint32(c1&510<<(uint(hu)%32)+23643344+(c3^-1)<<2)))
	aj = c4
	hv = I
bG:
	hw = aj + I<<(uint(hu)%32)
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(aj)))
	c5 = hx + hy
	c6 = 8380417
	hz = c5 - c6
	a0 = -1
	hA = 31
	c7 = hz & (c5 ^ a0) >> (uint(hA) % 32)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c7
	hB = c7 ^ a0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hB
	*(*int32)(unsafe.Add(a, uint32(aj))) = hB&hz | c5&c7
	kh = base.I64_extend_i32_u(hy-hx+c6) * base.I64_extend_i32_u(8380417-lY)
	c8 = base.I32_wrap_i64(int64(uint64(kh*4236238847&4294967295*8380417+kh) >> 32))
	hC = c8 - c6
	c9 = hC & (c8 ^ a0) >> (uint(hA) % 32)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c9
	hD = c9 ^ a0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(hw))) = hD&hC | c8&c9
	hE = hv - 1
	if hE != 0 {
		aj = aj + 4
		hv = hE
		goto bG
	}
	hF = c3 + 1
	if hF != c2 {
		c3 = hF
		c4 = c4 + I<<3
		goto bF
	}
	da = I << 1
	goto bD
R:
	de = aC
	hM = c
	df = P
bH:
	ma = m.G0
	hN = ma - 16
	ak = 0
bI:
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(s+ak))))
	nA = int64(*(*uint32)(unsafe.Add(a, uint32(df+ak))))
	kj = nz * nA
	dg = base.I32_wrap_i64(int64(uint64(kj*4236238847&4294967295*8380417+kj) >> 32))
	hO = dg - 8380417
	hP = -1
	dh = hO & (dg ^ hP) >> 31
	*(*int32)(unsafe.Add(a, uint32(hN)+8)) = dh
	hQ = dh ^ hP
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = hQ
	*(*int32)(unsafe.Add(a, uint32(de+ak))) = hO&hQ | dg&dh
	hR = ak + 4
	if hR != 1024 {
		ak = hR
		goto bI
	}
	hS = 1024
	hT = hM - 1
	if hT != 0 {
		de = de + hS
		hM = hT
		df = df + hS
		goto bH
	}
	hU = c
	a1 = aC
bJ:
	mb = m.G0
	J = mb - 16
	di = 256
	K = 1
bK:
	dj = int32(uint32(di) >> 1)
	if dj != 0 {
		goto bL
	}
	dr = K << 1
bM:
	if dr < 256 {
		di = dj
		K = dr
		goto bK
	}
	ds = 0
bN:
	h7 = a1 + ds
	kl = int64(*(*uint32)(unsafe.Add(a, uint32(h7))))
	dt = base.I32_wrap_i64(int64(uint64(kl*8395782&4294967294*8380417+kl*41978) >> 32))
	h8 = dt - 8380417
	h9 = -1
	du = h8 & (dt ^ h9) >> 31
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = du
	ia = du ^ h9
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ia
	*(*int32)(unsafe.Add(a, uint32(h7))) = h8&ia | dt&du
	ib = ds + 4
	if ib != 1024 {
		ds = ib
		goto bN
	}
	ic = hU - 1
	if ic != 0 {
		hU = ic
		a1 = a1 + 1024
		goto bJ
	}
	goto S
bL:
	hV = 2
	dk = 0
	dl = a1
bO:
	mc = *(*int32)(unsafe.Add(a, uint32(di&510<<(uint(hV)%32)+23643344+(dk^-1)<<2)))
	al = dl
	hW = K
bP:
	hX = al + K<<(uint(hV)%32)
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	dm = hY + hZ
	dn = 8380417
	h0 = dm - dn
	a2 = -1
	h1 = 31
	do = h0 & (dm ^ a2) >> (uint(h1) % 32)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = do
	h2 = do ^ a2
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h2
	*(*int32)(unsafe.Add(a, uint32(al))) = h2&h0 | dm&do
	kk = base.I64_extend_i32_u(hZ-hY+dn) * base.I64_extend_i32_u(8380417-mc)
	dp = base.I32_wrap_i64(int64(uint64(kk*4236238847&4294967295*8380417+kk) >> 32))
	h3 = dp - dn
	dq = h3 & (dp ^ a2) >> (uint(h1) % 32)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = dq
	h4 = dq ^ a2
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h4
	*(*int32)(unsafe.Add(a, uint32(hX))) = h4&h3 | dp&dq
	h5 = hW - 1
	if h5 != 0 {
		al = al + 4
		hW = h5
		goto bP
	}
	h6 = dk + 1
	if h6 != dj {
		dk = h6
		dl = dl + K<<3
		goto bO
	}
	dr = K << 1
	goto bM
T:
	md = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dv = b6
	dw = md
	id = 0
	dx = bv
bQ:
	am = 0
bR:
	me = *(*int32)(unsafe.Add(a, uint32(dw+am)))
	mf = *(*int32)(unsafe.Add(a, uint32(dv+am)))
	dy = me + mf
	ie = dy - 8380417
	ig = -1
	dz = ie & (dy ^ ig) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dz
	ih = dz ^ ig
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ih
	*(*int32)(unsafe.Add(a, uint32(am+dx))) = ih&ie | dz&dy
	ii = am + 4
	if ii != 1024 {
		am = ii
		goto bR
	}
	dA = 1024
	ij = id + 1
	if ij != d {
		dv = dv + dA
		dw = dw + dA
		id = ij
		dx = dx + dA
		goto bQ
	}
	goto U
V:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dB = mh
	dC = mg
	il = 0
	dD = aC
bS:
	an = 0
bT:
	mi = *(*int32)(unsafe.Add(a, uint32(dB+an)))
	mj = *(*int32)(unsafe.Add(a, uint32(an+dD)))
	dE = mi - mj
	im = dE + 8380417
	in = -1
	dF = dE & (im ^ in) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dF
	io = dF ^ in
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = io
	*(*int32)(unsafe.Add(a, uint32(dC+an))) = io&dE | dF&im
	ip = an + 4
	if ip != 1024 {
		an = ip
		goto bT
	}
	dG = 1024
	iq = il + 1
	if iq != ik {
		dB = dB + dG
		dC = dC + dG
		il = iq
		dD = dD + dG
		goto bS
	}
	goto W
X:
	ir = 0
	is = ir
	dI = ir
bU:
	ml = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dJ = 0
bV:
	it = ml + dI + dJ
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = iu + 127
	iw = int32(uint32(iv) >> 7)
	if j == 261888 {
		goto bW
	}
	if uint32(iv) <= 8285311 {
		goto bX
	}
	ix = 0
bY:
	iy = ix
bZ:
	iz = iu - iy*j<<1
	if 4190208 < iz {
		goto b0
	}
	iA = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(it))) = iA + iz
	iB = dJ + 4
	if iB != 1024 {
		dJ = iB
		goto bV
	}
	iC = is + 1
	iD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(iC) < uint32(iD) {
		is = iC
		dI = dI + 1024
		goto bU
	}
	a3 = iD
	goto Y
bW:
	iy = int32(uint32(iw*1025+2097152)>>22) & 15
	goto bZ
bX:
	ix = int32(uint32(iw*11275+8388608) >> 24)
	goto bY
b0:
	iA = -8380417
	goto b1
Z:
	iE = 0
	dK = bv
	iF = dH
b2:
	dL = 0
	ao = iF
b3:
	a4 = *(*int32)(unsafe.Add(a, uint32(dK+dL)))
	iG = 31
	dM = (4190208 - a4 | a4) >> (uint(iG) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dM
	iH = -1
	iI = dM ^ iH
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iI
	a5 = a4&iI | dM&(8380417-a4)
	dN = (ao - a5 ^ a5 | (a5 ^ ao) ^ ao) >> (uint(iG) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
	iJ = dN ^ iH
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iJ
	dO = iJ&ao | dN&a5
	iK = dL + 4
	if iK != 1024 {
		dL = iK
		ao = dO
		goto b3
	}
	iL = iE + 1
	if iL != d {
		iE = iL
		dK = dK + 1024
		iF = dO
		goto b2
	}
	a6 = dO
	goto aa
ab:
	a8 = 0
	goto ae
i:
	b8 = d + b8
	goto z
af:
	iW = c
	a9 = 0
b4:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mo = m.G0
	iX = mo - 16
	aq = 0
b5:
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(s+aq))))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(a9+R+aq))))
	km = nB * nC
	dY = base.I32_wrap_i64(int64(uint64(km*4236238847&4294967295*8380417+km) >> 32))
	iY = dY - 8380417
	iZ = -1
	dZ = iY & (dY ^ iZ) >> 31
	*(*int32)(unsafe.Add(a, uint32(iX)+8)) = dZ
	i0 = dZ ^ iZ
	*(*int32)(unsafe.Add(a, uint32(iX)+12)) = i0
	*(*int32)(unsafe.Add(a, uint32(mn+a9+aq))) = iY&i0 | dY&dZ
	i1 = aq + 4
	if i1 != 1024 {
		aq = i1
		goto b5
	}
	i2 = iW - 1
	if i2 != 0 {
		iW = i2
		a9 = a9 + 1024
		goto b4
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	i3 = mp
	goto ag
ah:
	jq = 0
	goto an
ak:
	i7 = 2
	d3 = 0
	d4 = i6
b6:
	ms = *(*int32)(unsafe.Add(a, uint32(d1&510<<(uint(i7)%32)+23643344+(d3^-1)<<2)))
	ar = d4
	i8 = N
b7:
	i9 = ar + N<<(uint(i7)%32)
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ar)))
	d5 = ja + jb
	d6 = 8380417
	jc = d5 - d6
	ba = -1
	jd = 31
	d7 = jc & (d5 ^ ba) >> (uint(jd) % 32)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d7
	je = d7 ^ ba
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = je
	*(*int32)(unsafe.Add(a, uint32(ar))) = je&jc | d5&d7
	kn = base.I64_extend_i32_u(jb-ja+d6) * base.I64_extend_i32_u(8380417-ms)
	d8 = base.I32_wrap_i64(int64(uint64(kn*4236238847&4294967295*8380417+kn) >> 32))
	jf = d8 - d6
	d9 = jf & (d8 ^ ba) >> (uint(jd) % 32)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d9
	jg = d9 ^ ba
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = jg
	*(*int32)(unsafe.Add(a, uint32(i9))) = jg&jf | d8&d9
	jh = i8 - 1
	if jh != 0 {
		ar = ar + 4
		i8 = jh
		goto b7
	}
	ji = d3 + 1
	if ji != d2 {
		d3 = ji
		d4 = d4 + N<<3
		goto b6
	}
	ea = N << 1
	goto al
ao:
	jr = 0
	js = jr
	bb = jr
	ee = aC
	ef = bu
b8:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	O = 0
b9:
	mv = *(*int32)(unsafe.Add(a, uint32(mt+bb+O)))
	mw = m.G0
	bc = mw - 16
	mx = *(*int32)(unsafe.Add(a, uint32(mu+bb+O)))
	my = *(*int32)(unsafe.Add(a, uint32(ee+O)))
	bd = mx - my
	jt = 31
	eg = bd & (-8380418 - bd) >> (uint(jt) % 32)
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = eg
	eh = -1
	ju = eg ^ eh
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ju
	jv = 8380417
	ei = ju&bd | eg&(bd+jv)
	ej = ei + mv
	jw = ej - jv
	ek = jw & (ej ^ eh) >> (uint(jt) % 32)
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ek
	jx = ek ^ eh
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = jx
	jy = 127
	jz = jx&jw | ej&ek + jy
	jA = 7
	jB = int32(uint32(jz) >> (uint(jA) % 32))
	jC = 1025
	jD = 2097152
	jE = 22
	jF = 15
	if j == 261888 {
		jJ = base.B2i32(int32(uint32(jB*jC+jD)>>(uint(jE)%32))&jF != int32(uint32(int32(uint32(ei+jy)>>(uint(jA)%32))*jC+jD)>>(uint(jE)%32))&jF)
		goto ca
	}
	if uint32(jz) <= 8285311 {
		goto cb
	}
	jG = 0
cc:
	jH = ei + 127
	if uint32(jH) <= 8285311 {
		goto cd
	}
	jI = 0
ce:
	jJ = base.B2i32(jG != jI)
ca:
	*(*int32)(unsafe.Add(a, uint32(ef+O))) = jJ
	jK = O + 4
	if jK != 1024 {
		O = jK
		goto b9
	}
	el = 1024
	jL = js + 1
	if jL != c {
		js = jL
		bb = bb + el
		ee = ee + el
		ef = ef + el
		goto b8
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	em = mz
	goto ap
cb:
	jG = int32(uint32(jB*11275+8388608) >> 24)
	goto cc
cd:
	jI = int32(uint32(int32(uint32(jH)>>7)*11275+8388608) >> 24)
	goto ce
aq:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	en = mA
	jM = 0
	jN = be
cf:
	eo = 0
	as = jN
cg:
	bf = *(*int32)(unsafe.Add(a, uint32(en+eo)))
	jO = 31
	ep = (4190208 - bf | bf) >> (uint(jO) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ep
	jP = -1
	jQ = ep ^ jP
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jQ
	bg = bf&jQ | ep&(8380417-bf)
	eq = (as - bg ^ bg | (bg ^ as) ^ as) >> (uint(jO) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eq
	jR = eq ^ jP
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jR
	er = jR&as | eq&bg
	jS = eo + 4
	if jS != 1024 {
		eo = jS
		as = er
		goto cg
	}
	jT = jM + 1
	if jT != em {
		en = en + 1024
		jM = jT
		jN = er
		goto cf
	}
	bh = er
	goto ar
as:
	jU = be
	jV = 0
	es = r + (c*(bs|b7+5120) + d*3072)
ch:
	jW = jU
	et = 0
ci:
	bi = es + et
	mB = *(*int32)(unsafe.Add(a, uint32(bi+1036)))
	mC = *(*int32)(unsafe.Add(a, uint32(bi+1032)))
	mD = *(*int32)(unsafe.Add(a, uint32(bi+1028)))
	jX = 1024
	mE = *(*int32)(unsafe.Add(a, uint32(bi+jX)))
	eu = mB + (mC + (mD + (mE + jW)))
	jY = et + 16
	if jY != jX {
		jW = eu
		et = jY
		goto ci
	}
	jZ = jV + 1
	if jZ != c {
		jU = eu
		jV = jZ
		es = es + 1024
		goto ch
	}
	bj = eu
	goto at
au:
	ew = -1
	goto av
e:
	m5 = Fn15947(m, h)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(g)+56))
	Fn15911(m, l8, m7)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	eC = bk
	goto j
aw:
	if mG == 524288 {
		goto cj
	}
	j0 = 11395
ck:
	ex = 0
	j1 = bk
cl:
	mP = *(*int32)(unsafe.Add(a, uint32(p)))
	mQ = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, mP+ex, h)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if mQ == 0 {
		goto e
	}
	j2 = j1 + 1
	mS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(j2) < uint32(mS) {
		ex = ex + 1024
		j1 = j2
		goto cl
	}
	goto ax
cj:
	j0 = 11394
	goto ck
ay:
	mW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	base.MemoryFill(m, mW, int32(0), ez)
	goto az
aA:
	j4 = 0
	eA = mT
	j5 = j4
	eB = j4
cm:
	bl = eA
	bm = j5
	bn = 0
cn:
	mX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if mX != 0 {
		goto co
	}
	bo = bm
cp:
	mZ = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if mZ != 0 {
		goto cq
	}
	bp = bo
cr:
	j7 = bn + 2
	if j7 != 256 {
		bl = bl + 8
		bm = bp
		bn = j7
		goto cn
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*uint8)(unsafe.Add(a, uint32(m2+j3+eB))) = uint8(bp)
	j8 = eB + 1
	if j8 != ey {
		eA = eA + 1024
		j5 = bp
		eB = j8
		goto cm
	}
	goto aB
co:
	mY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*uint8)(unsafe.Add(a, uint32(mY+bm))) = uint8(bn)
	bo = bm + 1
	goto cp
cq:
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j6 = 1
	m1 = bn + j6
	*(*uint8)(unsafe.Add(a, uint32(m0+bo))) = uint8(m1)
	bp = bo + j6
	goto cr
}
func Fn20919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, dH, b, dI, c, ae, b3, b4, dJ, dK, dL, dM, f, af, b5, b6 int32
	var dN, dO, dP, dQ, ag, ah, b7, b8, dR, dS, dT, dU, y, z, a7, dV int32
	var dW, b9, ai, dX, dY, dZ, d0, aj, ca, cb, d1, d2, d3, d4, g, A int32
	var a8, d5, d6, cc, ak, d7, d8, d9, ea, B, a9, eb, ec, cd, al, ed int32
	var ee, ef, eg, o, j, ap, ce, aq, cf, ba, eh, ei, bb, ej, ek, bc int32
	var cg, bd, el, em, C, en, ch, eo, l, ep, ci, cj, eq, k, er, ar int32
	var es, ck, et, eu, ev, be, ew, ex, cl, bf, bg, bh, cm, ey, ez, bi int32
	var as, eA, eB, eC, cn, bj, at, eD, au, co, eE, eF, eG, eH, av, cp int32
	var eI, bk, aw, eJ, ax, cq, eK, eL, eM, eN, eO, eP, eQ, cr, bl, bm int32
	var cs, ay, bn, ct, eR, eS, cu, cv, bo, bp, cw, az, bq, cx, eT, eU int32
	var cy, cz, br, eV, bs, cA, n, eW, bt, eX, bu, eY, cB, eZ, e0, e1 int32
	var p, cC, e2, cD, e3, e4, e5, e6, cE, e7, e8, cF, e9, cG, cH, cI int32
	var U, am, fa, fb, fc, cJ, cK, bv, cL, cM, fd, cN, cO, fe, ff, fg int32
	var cP, aA, cQ, aB, cR, cS, bw, D, cT, fh, aC, aD, bx, cU, aE, fi int32
	var by, aF, fj, aG, cV, fk, fl, fm, fn, fo, fp, q, cW, aH, cX, fq int32
	var bz, V, E, aI, aJ, bA, cY, aK, fr, bB, aL, fs, an, cZ, ft, fu int32
	var fv, fw, fx, F, W, c0, aM, c1, fy, bC, G, r, c2, fz, aN, aO int32
	var bD, c3, aP, fA, bE, aQ, fB, ao, c4, fC, fD, fE, fF, fG, s, H int32
	var c5, c6, fH, c7, bF, c8, I, c9, da, db, dc, fI, aR, dd, aS, de int32
	var df, bG, X, aT, aU, bH, dg, aV, fJ, bI, aW, fK, aX, dh, fL, fM int32
	var fN, fO, fP, fQ, J, di, fR, dj, fS, bJ, bK, dk, dl, fT, fU, aY int32
	var Y, bL, dm, dn, do, aZ, bM, bN, bO, fV, a0, fW, bP, a1, fX, Z int32
	var dp, fY, dq, dr, bQ, bR, bS, bT, bU, ds, a2, a3, bV, dt, a4, fZ int32
	var bW, a5, f0, aa, du, f1, dv, f2, f3, f4, f5, dw, bX, dx, bY, dy int32
	var dz, dA, dB, t, K, u, L, N, O, P, f6, f7, v, w, ab, x int32
	var d, a6, f8, f9, ga, gb, gc, gd, ge, gf, dC, bZ, gg, ac, gh, gi int32
	var dD, h, dE, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, Q int32
	var ad, gB, gC, R, gD, gE, e, gF, gG, S, dF, dG, T, gH int64
	var b0, b1, b2 float64
	_, _, _, _, _, _, _, _, _, _ = d0, ea, eg, ew, eO, eZ, e4, e7, gv, gx
	i = 0
	ad = 0
	dH = m.G0
	b = dH - 336
	m.G0 = b
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae == i {
		f = i
		goto t
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+16)))
	b4 = 514
	if b3&b4 != b4 {
		goto F
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+18)))
	if dJ != 1 {
		goto F
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	f = dK
t:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if af == 0 {
		ag = i
		goto u
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(af)+16)))
	b6 = 514
	if b5&b6 != b6 {
		goto G
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(af)+18)))
	if dN != 1 {
		goto G
	}
	dO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = dO
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ah == 0 {
		y = i
		goto v
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+16)))
	b8 = 514
	if b7&b8 != b8 {
		goto H
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+18)))
	if dR != 1 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	y = dS
v:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	if a7&36 != 0 {
		goto O
	}
	if a7&8 != 0 {
		goto P
	}
	if a7&18 == 0 {
		R = ad
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if dV == 0 {
		R = ad
		goto e
	}
	dW = m.G0
	b9 = 16
	ai = dW - b9
	m.G0 = ai
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	d0 = Fn20109(m, dX, ai+8, dY, dZ)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	m.G0 = ai + b9
	R = gC
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if aj == 0 {
		g = i
		goto w
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+16)))
	cb = 514
	if ca&cb != cb {
		goto I
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+18)))
	if d1 != 1 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	g = d2
w:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	if a8&36 != 0 {
		goto Q
	}
	if a8&8 != 0 {
		goto R
	}
	if a8&18 == 0 {
		e = ad
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if d5 == 0 {
		e = ad
		goto f
	}
	d6 = m.G0
	cc = 16
	ak = d6 - cc
	m.G0 = ak
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	ea = Fn20109(m, d7, ak+8, d8, d9)
	a = m.M
	gE = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	m.G0 = ak + cc
	e = gE
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	if a9&36 != 0 {
		goto S
	}
	if a9&8 != 0 {
		goto T
	}
	if a9&18 == 0 {
		S = ad
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eb == 0 {
		S = ad
		goto g
	}
	ec = m.G0
	cd = 16
	al = ec - cd
	m.G0 = al
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	eg = Fn20109(m, ed, al+8, ee, ef)
	a = m.M
	gG = *(*int64)(unsafe.Add(a, uint32(al)+8))
	m.G0 = al + cd
	S = gG
g:
	if f == 0 {
		Q = b
		goto h
	}
	if y == 0 {
		Q = b
		goto h
	}
	if g == 0 {
		Q = b
		goto h
	}
	o = base.I32_wrap_i64(R)
	if o < 0 {
		Q = b
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+364))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ap <= 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap != 1 {
		goto U
	}
	cg = i
V:
	bd = *(*int32)(unsafe.Add(a, uint32(ce+cg<<4)+4))
	if bd == 0 {
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	em = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = em
x:
	C = Fn20122(m, c, y, ag)
	a = m.M
	if C == 0 {
		Q = b
		goto h
	}
	en = int32(*(*int16)(unsafe.Add(a, uint32(C)+34)))
	if en <= o {
		Q = b
		goto h
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = ch
	eo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int32)(unsafe.Add(a, uint32(eo+o*12)))
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dF
	ep = int32(*(*int16)(unsafe.Add(a, uint32(C)+32)))
	if o == ep {
		goto W
	}
	ci = o
X:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ci
	cj = Fn20920(m, b+28, ag, c, f, base.I32_wrap_i64(S))
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14168
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14169
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 312
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	if cj != 0 {
		v = l0
		w = cj
		ab = l2
		x = b
		d = c
		a6 = j
		goto y
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if k != 0 {
		goto Y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cD != 0 {
		goto Z
	}
	cF = Fn20923(m, b+28)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if cF != 0 {
		v = l0
		w = cF
		ab = l2
		x = b
		d = c
		a6 = j
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+28))
	if cH != 0 {
		goto aa
	}
	c7 = l0
	bF = cG
	c8 = l2
	I = b
	c9 = c
	dG = e
	da = f
	db = g
	dc = j
ab:
	fI = *(*int32)(unsafe.Add(a, uint32(I)+152))
	if C == fI {
		goto ac
	}
	dj = bF
ad:
	Fn20924(m, I, dj)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	t = c7
	K = c8
	u = I
	L = c9
	T = dG
	N = da
	O = db
	P = dc
i:
	f6 = Fn20925(m, t, u+312, N, O, base.I32_wrap_i64(T))
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	v = t
	w = f6
	ab = K
	x = u
	d = L
	a6 = P
y:
	switch w {
	case 0:
		goto r
	case 1:
		goto ae
	default:
	}
af:
	ga = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if ga != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = w
	ge = *(*int32)(unsafe.Add(a, uint32(v)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+16)))
	if gf&1 == 0 {
		goto r
	}
	switch w - 100 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	if w == 516 {
		ac = 9088135
		goto l
	}
	dC = 8590136
	bZ = w & 255
	if 28 < uint32(bZ) {
		ac = dC
		goto l
	}
	if int32(1)<<(uint(bZ)%32)&21037060 != 0 {
		ac = dC
		goto l
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[238])))
	ac = gg
l:
	Fn20062(m, v, ac, -1, 1, 0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
r:
	Fn20927(m, x+28)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)+312))
	if dD != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = a6
	Q = x
h:
	m.G0 = Q + 336
	return
F:
	if b3&1 != 0 {
		f = 0
		goto t
	}
	dL = Fn19937(m, ae, 1)
	a = m.M
	dM = m.ExcPending
	if dM == 0 {
		f = dL
		goto t
	}
a:
	return
G:
	if b5&1 != 0 {
		ag = i
		goto u
	}
	dP = Fn19937(m, af, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ag = dP
	goto u
H:
	if b7&1 != 0 {
		y = i
		goto v
	}
	dT = Fn19937(m, ah, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	y = dT
	goto v
O:
	gB = *(*int64)(unsafe.Add(a, uint32(z)))
	R = gB
	goto e
P:
	b0 = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(b0, float64(-9.223372036854775e+18)) != 0 {
		goto al
	}
	if base.F64_gt(b0, float64(9.223372036854775e+18)) != 0 {
		goto am
	}
	R = base.I64_trunc_sat_f64_s(b0)
	goto e
al:
	R = int64(-9223372036854775807 - 1)
	goto e
am:
	R = 9223372036854775807
	goto e
I:
	if ca&1 != 0 {
		g = i
		goto w
	}
	d3 = Fn19937(m, aj, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	g = d3
	goto w
Q:
	gD = *(*int64)(unsafe.Add(a, uint32(A)))
	e = gD
	goto f
R:
	b1 = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(b1, float64(-9.223372036854775e+18)) != 0 {
		goto an
	}
	if base.F64_gt(b1, float64(9.223372036854775e+18)) != 0 {
		goto ao
	}
	e = base.I64_trunc_sat_f64_s(b1)
	goto f
an:
	e = int64(-9223372036854775807 - 1)
	goto f
ao:
	e = 9223372036854775807
	goto f
S:
	gF = *(*int64)(unsafe.Add(a, uint32(B)))
	S = gF
	goto g
T:
	b2 = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(b2, float64(-9.223372036854775e+18)) != 0 {
		goto ap
	}
	if base.F64_gt(b2, float64(9.223372036854775e+18)) != 0 {
		goto aq
	}
	S = base.I64_trunc_sat_f64_s(b2)
	goto g
ap:
	S = int64(-9223372036854775807 - 1)
	goto g
aq:
	S = 9223372036854775807
	goto g
U:
	aq = ce + 20
	cf = i
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(aq-16)))
	if ba != 0 {
		goto as
	}
at:
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bb != 0 {
		goto au
	}
av:
	bc = cf + 2
	if ap&2147483646 != bc {
		aq = aq + 32
		cf = bc
		goto ar
	}
	if ap&1 == 0 {
		goto x
	}
	cg = bc
	goto V
as:
	eh = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = ei
	goto at
au:
	ej = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = ek
	goto av
W:
	ci = -1
	goto X
z:
	dk = *(*int32)(unsafe.Add(a, uint32(bJ)+48))
	if dk == 0 {
		t = l0
		K = l2
		u = b
		L = c
		T = e
		N = f
		O = g
		P = j
		goto i
	}
	dl = b + 308
	fT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+316))
	aY = fT
	Y = dk
	bL = fU
aw:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if 0 < dm {
		goto ax
	}
	dz = aY
	dA = bL
ay:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dB != 0 {
		aY = dz
		Y = dB
		bL = dA
		goto aw
	}
	t = l0
	K = l2
	u = b
	L = c
	T = e
	N = f
	O = g
	P = j
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k
	bJ = k
	bK = i
	goto z
Y:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	switch er {
	case 0:
	default:
		t = l0
		K = l2
		u = b
		L = c
		T = e
		N = f
		O = g
		P = j
		goto i
	case 2:
		goto az
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if cl == 0 {
		goto J
	}
	bf = cl
	bg = y
aA:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if bh == cm {
		goto aB
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[239]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[239]))))
	if eB != eC {
		goto J
	}
aC:
	cn = 1
	bf = bf + cn
	bg = bg + cn
	goto aA
az:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+44))
	es = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = es & -2097153
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	Fn20583(m, b+28, ar, ck)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ev != 0 {
		goto aD
	}
	be = eu
aE:
	if be != 0 {
		v = l0
		w = be
		ab = l2
		x = b
		d = c
		a6 = j
		goto y
	}
	ew = Fn20571(m, b, ar)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	t = l0
	K = l2
	u = b
	L = c
	T = e
	N = f
	O = g
	P = j
	goto i
aD:
	be = 7
	goto aE
m:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if 0 <= eH {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if av == 0 {
		goto A
	}
	cp = k + 32
	eI = *(*int32)(unsafe.Add(a, uint32(av)))
	if cp == eI {
		goto aF
	}
	bk = av
aG:
	aw = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if aw == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if eJ != cp {
		bk = aw
		goto aG
	}
	ax = aw
	cq = bk + 12
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ax
	eM = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eM + 1
A:
	eN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eO = Fn20588(m, b, eN)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	cr = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	if cr != 0 {
		goto aI
	}
aJ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cv != 0 {
		goto aK
	}
aL:
	cz = 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(br)+34)))
	if eV <= 0 {
		bJ = br
		bK = cz
		goto z
	}
	bs = 8
	cA = 0
	n = br
aM:
	eW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(eW+bs))))
	if bt == 0 {
		p = n
		goto n
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+43)))
	if eX != 0 {
		p = n
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if bu == 0 {
		p = n
		goto n
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if eY < bt {
		p = n
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bu+bt<<4-8)))
	if cB == 0 {
		p = n
		goto n
	}
	eZ = Fn20528(m, b, cB)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	p = e1
n:
	cC = cA + 1
	e2 = int32(*(*int16)(unsafe.Add(a, uint32(p)+34)))
	if cC < e2 {
		bs = bs + 12
		cA = cC
		n = p
		goto aM
	}
	bJ = p
	bK = cz
	goto z
K:
	eE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(co))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	eG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eG + 1
	goto m
aN:
	bj = as
aO:
	at = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if at == 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(at)))
	if eD != bi {
		bj = at
		goto aO
	}
	au = at
	co = bj + 12
	goto K
aB:
	if bh != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k
	ey = int32(*(*int16)(unsafe.Add(a, uint32(k)+34)))
	if ey <= o {
		goto m
	}
	ez = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ez+o*12)))
	if bi == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if as == 0 {
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(as)))
	if eA != bi {
		goto aN
	}
	au = as
	co = b + 308
	goto K
aF:
	ax = av
	cq = b + 308
	goto aH
aI:
	bl = cr
aP:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	if bm == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cs <= 0 {
		goto o
	}
	ay = cs
	bn = bm + 8
aQ:
	ct = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ct != 0 {
		goto aR
	}
	if ay < 2 {
		goto o
	}
aS:
	ay = ay - 1
	bn = bn + 16
	goto aQ
o:
	cu = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if cu != 0 {
		bl = cu
		goto aP
	}
	goto aJ
aR:
	eR = Fn20528(m, b, ct)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto o
	}
	if 1 < ay {
		goto aS
	}
	goto o
aK:
	bo = cv
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+40))
	if bp == 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if cw <= 0 {
		goto p
	}
	az = cw
	bq = bp + 8
aU:
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if cx != 0 {
		goto aV
	}
	if az < 2 {
		goto p
	}
aW:
	az = az - 1
	bq = bq + 16
	goto aU
p:
	cy = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if cy != 0 {
		bo = cy
		goto aT
	}
	goto aL
aV:
	eT = Fn20528(m, b, cx)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto p
	}
	if 1 < az {
		goto aW
	}
	goto p
Z:
	e3 = *(*int32)(unsafe.Add(a, uint32(cD)+40))
	e4 = Fn20588(m, b, e3)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cE = *(*int32)(unsafe.Add(a, uint32(e6)+36))
	if cE == 0 {
		t = l0
		K = l2
		u = b
		L = c
		T = e
		N = f
		O = g
		P = j
		goto i
	}
	e7 = Fn20528(m, b, cE)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	t = l0
	K = l2
	u = b
	L = c
	T = e
	N = f
	O = g
	P = j
	goto i
aa:
	cI = b + 308
	U = cH
aX:
	am = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if am == 0 {
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(am)+23)))
	if fb&1 != 0 {
		goto aY
	}
	cO = am + 52
aZ:
	fe = *(*int32)(unsafe.Add(a, uint32(cO)))
	ff = Fn20112(m, b+28, 0, fa, fe)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff != C {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(U)+28))
	if cP != 0 {
		goto a0
	}
a1:
	aH = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if aH == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cX <= 0 {
		goto B
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bz = 0
	V = cX
	E = fq
a2:
	if l == 0 {
		F = V
		W = E
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH+4+bz<<2)))
	if aI == 0 {
		F = V
		W = E
		goto j
	}
	aJ = 0
a3:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+aI))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+l))))
	if bA == cY {
		goto a4
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[239]))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[239]))))
	if fw != fx {
		F = V
		W = E
		goto j
	}
a5:
	aJ = aJ + 1
	goto a3
a6:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+284))
	c7 = l0
	bF = fH
	c8 = l2
	I = b
	c9 = c
	dG = e
	da = f
	db = g
	dc = j
	goto ab
q:
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if c6 != 0 {
		U = c6
		goto aX
	}
	goto a6
aY:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(fc)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(am)+52))
	if cK == 0 {
		goto a7
	}
	bv = cJ + 12
	cL = -1
a8:
	cM = cL + 1
	fd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fd != cK {
		bv = bv + 16
		cL = cM
		goto a8
	}
	cN = cM
a9:
	cO = cJ + cN<<4
	goto aZ
a7:
	cN = -32768
	goto a9
a0:
	aA = b + 312
	cQ = 0
	aB = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	if aB == cQ {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cR <= 0 {
		goto C
	}
	cS = b + 308
	bw = cQ
	D = cR
ba:
	if l == 0 {
		q = D
		goto b
	}
	cT = aB + 8 + bw<<4
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(cT)+9)))
	if fh&3 != 0 {
		q = D
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if aC == 0 {
		q = D
		goto b
	}
	aD = 0
bb:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD+aC))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aD+l))))
	if bx == cU {
		goto bc
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[239]))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[239]))))
	if fo != fp {
		q = D
		goto b
	}
bd:
	aD = aD + 1
	goto bb
C:
	goto a1
b:
	cW = bw + 1
	if cW < q {
		bw = cW
		D = q
		goto ba
	}
	goto C
bc:
	if bx != 0 {
		goto bd
	}
	aE = *(*int32)(unsafe.Add(a, uint32(cS)))
	if aE == 0 {
		q = D
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aC != fi {
		goto be
	}
	aG = aE
	cV = cS
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(cV))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = fl + 1
	fm = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = fm
	*(*int32)(unsafe.Add(a, uint32(aA))) = aG
	fn = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = fn
	goto b
be:
	by = aE
bg:
	aF = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if aF == 0 {
		q = D
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if fj != aC {
		by = aF
		goto bg
	}
	aG = aF
	cV = by + 12
	goto bf
B:
	aM = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aM == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if c1 <= 0 {
		goto q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+312))
	bC = 0
	G = c1
	r = fy
bh:
	if l == 0 {
		s = G
		H = r
		goto c
	}
	c2 = aM + 8 + bC<<4
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c2)+9)))
	if fz&3 != 0 {
		s = G
		H = r
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if aN == 0 {
		s = G
		H = r
		goto c
	}
	aO = 0
bi:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aN))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+l))))
	if bD == c3 {
		goto bj
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[239]))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[239]))))
	if fF != fG {
		s = G
		H = r
		goto c
	}
bk:
	aO = aO + 1
	goto bi
j:
	c0 = bz + 1
	if c0 < F {
		bz = c0
		V = F
		E = W
		goto a2
	}
	goto B
a4:
	if bA != 0 {
		goto a5
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if aK == 0 {
		F = V
		W = E
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aI != fr {
		goto bl
	}
	an = aK
	cZ = cI
bm:
	ft = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = E
	fu = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fu + 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = an
	fv = *(*int32)(unsafe.Add(a, uint32(aH)))
	F = fv
	W = an
	goto j
bl:
	bB = aK
bn:
	aL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if aL == 0 {
		F = V
		W = E
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fs != aI {
		bB = aL
		goto bn
	}
	an = aL
	cZ = bB + 12
	goto bm
c:
	c5 = bC + 1
	if c5 < s {
		bC = c5
		G = s
		r = H
		goto bh
	}
	goto q
bj:
	if bD != 0 {
		goto bk
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if aP == 0 {
		s = G
		H = r
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aN != fA {
		goto bo
	}
	ao = aP
	c4 = cI
bp:
	fC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(c4))) = fC
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = r
	fD = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ao
	fE = *(*int32)(unsafe.Add(a, uint32(aM)))
	s = fE
	H = ao
	goto c
bo:
	bE = aP
bq:
	aQ = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if aQ == 0 {
		s = G
		H = r
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fB != aN {
		bE = aQ
		goto bq
	}
	ao = aQ
	c4 = bE + 12
	goto bp
ac:
	aR = I + 312
	dd = 0
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if aS == dd {
		goto D
	}
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	if de <= 0 {
		goto D
	}
	df = I + 308
	bG = dd
	X = de
br:
	if l == 0 {
		J = X
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4+bG<<2)))
	if aT == 0 {
		J = X
		goto k
	}
	aU = 0
bs:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aT))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aU+l))))
	if bH == dg {
		goto bt
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[239]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[239]))))
	if fP != fQ {
		J = X
		goto k
	}
bu:
	aU = aU + 1
	goto bs
D:
	fR = *(*int32)(unsafe.Add(a, uint32(I)+284))
	dj = fR
	goto ad
k:
	di = bG + 1
	if di < J {
		bG = di
		X = J
		goto br
	}
	goto D
bt:
	if bH != 0 {
		goto bu
	}
	aV = *(*int32)(unsafe.Add(a, uint32(df)))
	if aV == 0 {
		J = X
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aT != fJ {
		goto bv
	}
	aX = aV
	dh = df
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(dh))) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = fM + 1
	fN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(aR))) = aX
	fO = *(*int32)(unsafe.Add(a, uint32(aS)))
	J = fO
	goto k
bv:
	bI = aV
bx:
	aW = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if aW == 0 {
		J = X
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if fK != aT {
		bI = aW
		goto bx
	}
	aX = aW
	dh = bI + 12
	goto bw
ax:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	do = aY
	aZ = 0
	bM = aY
	bN = bL
by:
	if bK == 0 {
		goto s
	}
	bO = Y + 36 + aZ<<3
	fV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if fV != o {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a0 == 0 {
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if bO != fW {
		goto bz
	}
	Z = a0
	dp = dl
bA:
	fY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(dp))) = fY
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = Z
	dq = bN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dq
	dr = Z
	bQ = Z
	bR = dq
bB:
	if dn == 0 {
		goto d
	}
	bS = y
	bT = dn
bC:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if bU == ds {
		goto bD
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[239]))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[239]))))
	if f4 != f5 {
		goto d
	}
bE:
	dw = 1
	bS = bS + dw
	bT = bT + dw
	goto bC
bF:
	dz = bX
	dA = bY
	goto ay
s:
	dr = do
	bQ = bM
	bR = bN
	goto bB
bz:
	bP = a0
bG:
	a1 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if a1 == 0 {
		goto s
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fX != bO {
		bP = a1
		goto bG
	}
	Z = a1
	dp = bP + 12
	goto bA
L:
	dy = aZ + 1
	if dy < dm {
		do = bX
		aZ = dy
		bM = dx
		bN = bY
		goto by
	}
	goto bF
d:
	bX = dr
	dx = bQ
	bY = bR
	goto L
bD:
	if bU != 0 {
		goto bE
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+aZ<<3)+40))
	if a2 == 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	a3 = 0
bH:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a2))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a3+l))))
	if bV == dt {
		goto bI
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[239]))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[239]))))
	if f2 != f3 {
		goto d
	}
bJ:
	a3 = a3 + 1
	goto bH
bI:
	if bV != 0 {
		goto bJ
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if a4 == 0 {
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a2 != fZ {
		goto bK
	}
	aa = a4
	du = dl
bL:
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(du))) = f1
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aa
	dv = bR + 1
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dv
	bX = aa
	dx = aa
	bY = dv
	goto L
bK:
	bW = a4
bM:
	a5 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if a5 == 0 {
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if f0 != a2 {
		bW = a5
		goto bM
	}
	aa = a5
	du = bW + 12
	goto bL
ae:
	gH = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if gH&268435457 != 1 {
		goto af
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn20073(m, v, f8)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	goto r
ag:
	gb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	Fn20926(m, v, 9357320, gb, gc, x+28)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto r
ai:
	ac = 8839872
	goto l
ah:
	ac = 8839561
	goto l
aj:
	h = dD
bN:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == 0 {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(gj) <= uint32(h) {
		goto N
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(gk) <= uint32(h) {
		goto bO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(h) < uint32(gm) {
		goto N
	}
	gn = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = h
E:
	if dE != 0 {
		h = dE
		goto bN
	}
	goto ak
M:
	gr = *(*int32)(unsafe.Add(a, _consts[240]))
	if gr != 0 {
		goto bP
	}
bQ:
	gz = *(*int32)(unsafe.Add(a, _consts[241]))
	m.T0[gz].(func(*base.Module, int32))(m, h)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto E
N:
	gp = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if gp == 0 {
		goto M
	}
	Fn19923(m, d, h)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto E
bO:
	gl = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = gl
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = h
	goto E
bP:
	gs = *(*int32)(unsafe.Add(a, _consts[242]))
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = 25704416
	gw = *(*int32)(unsafe.Add(a, _consts[243]))
	*(*int32)(unsafe.Add(a, _consts[243])) = gw - gt
	gx = 25704452
	gy = *(*int32)(unsafe.Add(a, _consts[244]))
	*(*int32)(unsafe.Add(a, _consts[244])) = gy - 1
	goto bQ
}
func Fn25609(m *base.Module) int32 {
	a := m.M
	var aw, b, ax, ay, az, c, aA, ak, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ab int32
	var be, bf, e, f, G, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ac int32
	var bq, br, d, H, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var ad, bE, bF, g, h, I, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var ae, bQ, bR, i, J, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, af int32
	var b2, b3, j, k, K, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ag int32
	var ce, cf, l, L, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, ah, cq int32
	var cr, n, o, N, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, ai, cC int32
	var cD, p, O, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, al, cO, cP int32
	var q, r, P, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, am, c0, c1 int32
	var s, Q, c2, c3, c4, c5, c6, c7, c8, c9, da, db, an, dc, dd, t int32
	var u, R, de, df, dg, dh, di, dj, dk, dl, dm, dn, ao, do, dp, v int32
	var S, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ap, dA, dB, w, x int32
	var T, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, aq, dM, dN, y, U int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, ar, dY, dZ, z, A, V int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, as, ea, eb, B, W, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, at, em, en, C, D, X, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, au, ey, ez, E, Y, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, aj, eK, eL, F, Z, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, aa, eU, eV, av, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT, aV, aX, aZ, a1, a3, a5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a7, a9, bb, be, bo, bq, bC, bE, bO, bQ, b0, b2, cc, ce, co, cq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cA, cC, cM, cO, cY, c0, da, dc, dm, do, dy, dA, dK, dM, dW, dY
	_, _, _, _, _, _, _, _, _ = d8, ea, ek, em, ew, ey, eI, eK, eU
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, _consts[245]))
	if ax == 2 {
		goto v
	}
	ay = Fn26563(m, 25708336)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto v
	}
	c = Fn25472(m, 688)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = 0
	av = 7
x:
	*(*int32)(unsafe.Add(a, _consts[247])) = av
	Fn26564(m, 25708336)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
v:
	eX = *(*int32)(unsafe.Add(a, _consts[246]))
	m.G0 = b + 48
	return eX
a:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = 19
	ak = c + 4
	aB = Fn25592(m, ak)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn25592(m, c+40)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn25592(m, c+76)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn25592(m, c+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn25592(m, c+148)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn25592(m, c+184)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn25592(m, c+220)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn25592(m, c+256)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn25592(m, c+292)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn25592(m, c+328)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn25592(m, c+364)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn25592(m, c+400)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn25592(m, c+436)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn25592(m, c+472)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn25592(m, c+508)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn25592(m, c+544)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn25592(m, c+580)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn25592(m, c+616)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn25592(m, c+652)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[246])) = ak
	Fn26192(m, 6, 17541)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ab = 0
	be = Fn25594(m, b+12, 9357320, ab, ab, ab)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = b + 16
	f = *(*int32)(unsafe.Add(a, _consts[246]))
	if f == b-636 {
		goto c
	}
	G = f + 652
	Fn25588(m, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bi {
	case 0:
		goto c
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eU = Fn25590(m, b+12)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	av = aj
	goto x
A:
	aa = b + 16
	gK = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = gN
	goto d
c:
	bo = Fn25590(m, b+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 0
	bq = Fn25594(m, b+12, 8688396, ac, ac, ac)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[246]))
	if d == b+12 {
		goto e
	}
	H = d + 4
	Fn25588(m, H)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bu {
	case 0:
		goto e
	case 1:
		goto B
	case 2:
		goto C
	default:
		goto b
	}
y:
	e0 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(G))) = e3
	goto c
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+676)) = bj
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+652)) = uint8(bk)
	eY = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(f)+653)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(f)+661)) = eZ
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(f)+669)) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(f)+671)) = bm
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bn)
	goto c
e:
	bC = Fn25590(m, b+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ad = 0
	bE = Fn25594(m, b+12, 8595764, ad, ad, ad)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = b + 16
	h = *(*int32)(unsafe.Add(a, _consts[246]))
	if h == b-24 {
		goto f
	}
	I = h + 40
	Fn25588(m, I)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bI {
	case 0:
		goto f
	case 1:
		goto D
	case 2:
		goto E
	default:
		goto b
	}
B:
	e5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(H))) = e8
	goto e
C:
	bv = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+25))
	*(*int32)(unsafe.Add(a, uint32(d)+13)) = bx
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(d)+5)) = e4
	by = *(*int32)(unsafe.Add(a, uint32(b)+29))
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = by
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bw
	bA = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = bA
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bB)
	goto e
f:
	bO = Fn25590(m, b+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ae = 0
	bQ = Fn25594(m, b+12, 8869053, ae, ae, ae)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[246]))
	if i == b-60 {
		goto g
	}
	J = i + 76
	Fn25588(m, J)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch bU {
	case 0:
		goto g
	case 1:
		goto F
	case 2:
		goto G
	default:
		goto b
	}
D:
	fb = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(I))) = fe
	goto f
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = bJ
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(bK)
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(h)+41)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(h)+49)) = fa
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(h)+57)) = uint16(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(h)+59)) = bM
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bN)
	goto f
g:
	b0 = Fn25590(m, b+12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	af = 0
	b2 = Fn25594(m, b+12, 8478372, af, af, af)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	j = b + 16
	k = *(*int32)(unsafe.Add(a, _consts[246]))
	if k == b-96 {
		goto h
	}
	K = k + 112
	Fn25588(m, K)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b5)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch b6 {
	case 0:
		goto h
	case 1:
		goto H
	case 2:
		goto I
	default:
		goto b
	}
F:
	fh = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(J))) = fk
	goto g
G:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = bV
	bW = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(bW)
	ff = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(i)+77)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(i)+85)) = fg
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(i)+93)) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(i)+95)) = bY
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bZ)
	goto g
h:
	cc = Fn25590(m, b+12)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ag = 0
	ce = Fn25594(m, b+12, 9004046, ag, ag, ag)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[246]))
	if l == b-132 {
		goto i
	}
	L = l + 148
	Fn25588(m, L)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ci {
	case 0:
		goto i
	case 1:
		goto J
	case 2:
		goto K
	default:
		goto b
	}
H:
	fn = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(K))) = fq
	goto h
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+136)) = b7
	b8 = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+112)) = uint8(b8)
	fl = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(k)+113)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(k)+121)) = fm
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(k)+129)) = uint16(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(k)+131)) = ca
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cb)
	goto h
i:
	co = Fn25590(m, b+12)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ah = 0
	cq = Fn25594(m, b+12, 8634831, ah, ah, ah)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	n = b + 16
	o = *(*int32)(unsafe.Add(a, _consts[246]))
	if o == b-168 {
		goto j
	}
	N = o + 184
	Fn25588(m, N)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ct)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch cu {
	case 0:
		goto j
	case 1:
		goto L
	case 2:
		goto M
	default:
		goto b
	}
J:
	ft = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(L))) = fw
	goto i
K:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+172)) = cj
	ck = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+148)) = uint8(ck)
	fr = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(l)+149)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(l)+157)) = fs
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(l)+165)) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(l)+167)) = cm
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cn)
	goto i
j:
	cA = Fn25590(m, b+12)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ai = 0
	cC = Fn25594(m, b+12, 8734339, ai, ai, ai)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[246]))
	if p == b-204 {
		goto k
	}
	O = p + 220
	Fn25588(m, O)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch cG {
	case 0:
		goto k
	case 1:
		goto N
	case 2:
		goto O
	default:
		goto b
	}
L:
	fz = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(N))) = fC
	goto j
M:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+208)) = cv
	cw = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+184)) = uint8(cw)
	fx = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(o)+185)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(o)+193)) = fy
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(o)+201)) = uint16(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(o)+203)) = cy
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cz)
	goto j
k:
	cM = Fn25590(m, b+12)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	al = 0
	cO = Fn25594(m, b+12, 8595764, 9059060, al, al)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	q = b + 16
	r = *(*int32)(unsafe.Add(a, _consts[246]))
	if r == b-240 {
		goto l
	}
	P = r + 256
	Fn25588(m, P)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cR)
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch cS {
	case 0:
		goto l
	case 1:
		goto P
	case 2:
		goto Q
	default:
		goto b
	}
N:
	fF = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(O))) = fI
	goto k
O:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+244)) = cH
	cI = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+220)) = uint8(cI)
	fD = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(p)+221)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(p)+229)) = fE
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(p)+237)) = uint16(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(p)+239)) = cK
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cL)
	goto k
l:
	cY = Fn25590(m, b+12)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	am = 0
	c0 = Fn25594(m, b+12, 8869053, 9117618, am, am)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[246]))
	if s == b-276 {
		goto m
	}
	Q = s + 292
	Fn25588(m, Q)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch c4 {
	case 0:
		goto m
	case 1:
		goto R
	case 2:
		goto S
	default:
		goto b
	}
P:
	fL = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(P))) = fO
	goto l
Q:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(r)+280)) = cT
	cU = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+256)) = uint8(cU)
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(r)+257)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(r)+265)) = fK
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(r)+273)) = uint16(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(r)+275)) = cW
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cX)
	goto l
m:
	da = Fn25590(m, b+12)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	an = 0
	dc = Fn25594(m, b+12, 8478372, 9028434, an, an)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	t = b + 16
	u = *(*int32)(unsafe.Add(a, _consts[246]))
	if u == b-312 {
		goto n
	}
	R = u + 328
	Fn25588(m, R)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch dg {
	case 0:
		goto n
	case 1:
		goto T
	case 2:
		goto U
	default:
		goto b
	}
R:
	fR = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fU
	goto m
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+316)) = c5
	c6 = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+292)) = uint8(c6)
	fP = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(s)+293)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(s)+301)) = fQ
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(s)+309)) = uint16(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(s)+311)) = c8
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c9)
	goto m
n:
	dm = Fn25590(m, b+12)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	ao = 0
	do = Fn25594(m, b+12, 9004046, 9066047, ao, ao)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[246]))
	if v == b-348 {
		goto o
	}
	S = v + 364
	Fn25588(m, S)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ds {
	case 0:
		goto o
	case 1:
		goto V
	case 2:
		goto W
	default:
		goto b
	}
T:
	fX = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(R))) = f0
	goto n
U:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(u)+352)) = dh
	di = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+328)) = uint8(di)
	fV = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(u)+329)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(u)+337)) = fW
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(u)+345)) = uint16(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(u)+347)) = dk
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dl)
	goto n
o:
	dy = Fn25590(m, b+12)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ap = 0
	dA = Fn25594(m, b+12, 8634831, 9058514, ap, ap)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	w = b + 16
	x = *(*int32)(unsafe.Add(a, _consts[246]))
	if x == b-384 {
		goto p
	}
	T = x + 400
	Fn25588(m, T)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dD)
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch dE {
	case 0:
		goto p
	case 1:
		goto X
	case 2:
		goto Y
	default:
		goto b
	}
V:
	f3 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(S))) = f6
	goto o
W:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+388)) = dt
	du = 2
	*(*uint8)(unsafe.Add(a, uint32(v)+364)) = uint8(du)
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(v)+365)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(v)+373)) = f2
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(v)+381)) = uint16(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(v)+383)) = dw
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dx)
	goto o
p:
	dK = Fn25590(m, b+12)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aq = 0
	dM = Fn25594(m, b+12, 8734339, 9076055, aq, aq)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[246]))
	if y == b-420 {
		goto q
	}
	U = y + 436
	Fn25588(m, U)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch dQ {
	case 0:
		goto q
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		goto b
	}
X:
	f9 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(T))) = gc
	goto p
Y:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+424)) = dF
	dG = 2
	*(*uint8)(unsafe.Add(a, uint32(x)+400)) = uint8(dG)
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(x)+401)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(x)+409)) = f8
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(x)+417)) = uint16(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(x)+419)) = dI
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dJ)
	goto p
q:
	dW = Fn25590(m, b+12)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ar = 0
	dY = Fn25594(m, b+12, 8734339, 9016600, ar, ar)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	z = b + 16
	A = *(*int32)(unsafe.Add(a, _consts[246]))
	if A == b-456 {
		goto r
	}
	V = A + 472
	Fn25588(m, V)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(d1)
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch d2 {
	case 0:
		goto r
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		goto b
	}
Z:
	gf = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(U))) = gi
	goto q
aa:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(y)+460)) = dR
	dS = 2
	*(*uint8)(unsafe.Add(a, uint32(y)+436)) = uint8(dS)
	gd = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(y)+437)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(y)+445)) = ge
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(y)+453)) = uint16(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(y)+455)) = dU
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dV)
	goto q
r:
	d8 = Fn25590(m, b+12)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	as = 0
	ea = Fn25594(m, b+12, 8688396, 9131709, as, as)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[246]))
	if B == b-492 {
		goto s
	}
	W = B + 508
	Fn25588(m, W)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ed)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ee {
	case 0:
		goto s
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		goto b
	}
ab:
	gl = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(V))) = gp
	goto r
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(A)+496)) = d3
	d4 = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+472)) = uint8(d4)
	gj = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(A)+473)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(A)+481)) = gk
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(A)+489)) = uint16(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(A)+491)) = d6
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d7)
	goto r
s:
	ek = Fn25590(m, b+12)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	at = 0
	em = Fn25594(m, b+12, 8688396, 9038737, at, at)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	C = b + 16
	D = *(*int32)(unsafe.Add(a, _consts[246]))
	if D == b-528 {
		goto t
	}
	X = D + 544
	Fn25588(m, X)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ep)
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch eq {
	case 0:
		goto t
	case 1:
		goto af
	case 2:
		goto ag
	default:
		goto b
	}
ad:
	gs = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(W))) = gv
	goto s
ae:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(B)+532)) = ef
	eg = 2
	*(*uint8)(unsafe.Add(a, uint32(B)+508)) = uint8(eg)
	gq = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(B)+509)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(B)+517)) = gr
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(B)+525)) = uint16(eh)
	ei = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(B)+527)) = ei
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ej)
	goto s
t:
	ew = Fn25590(m, b+12)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	au = 0
	ey = Fn25594(m, b+12, 8688396, 9137554, au, au)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[246]))
	if E == b-564 {
		goto u
	}
	Y = E + 580
	Fn25588(m, Y)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch eC {
	case 0:
		goto u
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		goto b
	}
af:
	gy = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(X))) = gB
	goto t
ag:
	er = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(D)+568)) = er
	es = 2
	*(*uint8)(unsafe.Add(a, uint32(D)+544)) = uint8(es)
	gw = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(D)+545)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(D)+553)) = gx
	et = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(D)+561)) = uint16(et)
	eu = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(D)+563)) = eu
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ev)
	goto t
u:
	eI = Fn25590(m, b+12)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aj = 0
	eK = Fn25594(m, b+12, 8595764, 9137554, aj, aj)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[246]))
	if F == b-600 {
		goto d
	}
	Z = F + 616
	Fn25588(m, Z)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(eN)
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch eO {
	case 0:
		goto d
	case 1:
		goto A
	case 2:
		goto aj
	default:
		goto b
	}
ah:
	gE = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = gH
	goto u
ai:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(E)+604)) = eD
	eE = 2
	*(*uint8)(unsafe.Add(a, uint32(E)+580)) = uint8(eE)
	gC = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(E)+581)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(E)+589)) = gD
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(E)+597)) = uint16(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(E)+599)) = eG
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(eH)
	goto u
aj:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(F)+640)) = eP
	eQ = 2
	*(*uint8)(unsafe.Add(a, uint32(F)+616)) = uint8(eQ)
	gI = *(*int64)(unsafe.Add(a, uint32(b)+17))
	*(*int64)(unsafe.Add(a, uint32(F)+617)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+25))
	*(*int64)(unsafe.Add(a, uint32(F)+625)) = gJ
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	*(*uint16)(unsafe.Add(a, uint32(F)+633)) = uint16(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(b)+35))
	*(*int32)(unsafe.Add(a, uint32(F)+635)) = eS
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(eT)
	goto d
}
func Fn26375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eG, f, X, b, p, cD, eH, eI, cE, e, C, eJ, eK, eL, ac, L int32
	var g, n, D, k, E, cF, cG, r, bk, au, av, cH, cI, eM, cJ, ad int32
	var cK, aw, aP, cL, ax, cM, eN, cN, bl, cO, cP, cQ, d, Q, F, V int32
	var cR, eO, eP, eQ, eR, eS, eT, eU, eV, eW, s, cS, cT, bm, ae, eX int32
	var cU, bn, cV, bo, ay, bp, eY, cW, bq, eZ, cX, R, br, aQ, N, cY int32
	var cZ, bs, c0, c1, bt, bu, aR, c2, bv, af, e0, c3, bw, az, bx, c4 int32
	var by, e1, c5, bz, e2, c6, ag, ah, ai, aS, bA, Y, G, j, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, t, fb, c7, c8, bB, aj, fc, c9, bC, da int32
	var bD, aA, bE, fd, db, bF, fe, dc, ff, dd, de, df, dg, dh, di, dj int32
	var dk, dl, H, S, dm, aB, dn, bG, do, bH, ak, fg, dp, bI, dq, bJ int32
	var aC, bK, fh, dr, bL, fi, ds, dt, du, dv, W, u, h, bM, o, l int32
	var c, dw, bN, aT, I, i, dx, dy, dz, fj, dA, dB, fk, fl, fm, fn int32
	var fo, fp, fq, fr, v, dC, dD, bO, al, fs, dE, bP, dF, bQ, aD, bR int32
	var ft, dG, bS, fu, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, J, T int32
	var dR, aE, dS, bT, dT, bU, am, fv, dU, bV, dV, bW, aF, bX, fw, dW int32
	var bY, fx, dX, fy, fz, fA, fB, fC, fD, fE, fF, q, aG, aH, dY, bZ int32
	var an, fG, dZ, b0, aI, b1, d0, b2, fH, d1, b3, fI, d2, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, d3, O, fR, U, b4, aU, P, d4, b5, d5, d6 int32
	var b6, b7, aV, d7, b8, ao, fS, d8, b9, aJ, ca, d9, cb, fT, ea, cc int32
	var fU, eb, fV, fW, ec, ed, ee, ef, eg, w, x, K, y, z, A, B int32
	var eh, cd, ce, cf, cg, ch, ci, ap, aq, aK, ar, as, at, Z, ei, ej int32
	var ek, el, em, aL, aW, cj, aM, aX, aY, aN, en, fX, ck, eo, ep, eq int32
	var cl, er, es, et, fY, cm, eu, ev, ew, cn, ex, ey, ez, eA, fZ, aa int32
	var co, aZ, ab, a0, a1, aO, cp, a2, f0, cq, f1, cr, f2, eB, a3, eC int32
	var f3, cs, f4, ct, cu, cv, cw, cx, cy, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, eD, eE, eF, cz, cA, cB, cC, bf, bg, bh, bi, bj int32
	eG = m.G0
	f = eG - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(X)+8))
	p = b + 32
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	eH = *(*int32)(unsafe.Add(a, uint32(p+cD<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = b + 76
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(X)+56))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	ac = eK
	L = eJ
	g = cD
	n = eH
	D = cE
	k = eL
	E = eI - cE
R:
	cF = 0
	cG = base.B2i32(ac != cF) & base.B2i32(cF < E)
	if k&255 != 0 {
		goto S
	}
	if cG == 0 {
		goto T
	}
	ag = ac
	ah = L
	ai = D
	aS = E
U:
	if uint32(C) <= uint32(ah) {
		eD = ag
		eE = ah
		eF = ai
		goto y
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if bA&64512 != 56320 {
		goto V
	}
	Y = ah + 2
	G = ag<<10 + bA
	j = G - 56613888
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(j-e3) < 128 {
		t = 0
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(j-e4) < 128 {
		t = 1
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(j-e5) < 128 {
		t = 2
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(j-e6) < 128 {
		t = 3
		goto f
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(j-e7) < 128 {
		t = 4
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(j-e8) < 128 {
		t = 5
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(j-e9) < 128 {
		t = 6
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(j-fa) {
		goto z
	}
	t = 7
f:
	if uint32(Y) < uint32(C) {
		goto W
	}
X:
	c7 = *(*int32)(unsafe.Add(a, uint32(p+t<<2)))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bB = c8
Y:
	if bB <= 0 {
		goto Z
	}
	aj = bB - 1
aa:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e+aj))))
	if fc != t {
		bB = aj
		goto Y
	}
	c9 = aj + 1
	if c9 != 8 {
		goto ab
	}
	bC = 0
ac:
	if c8 != bC {
		goto ad
	}
	dc = aj
ae:
	*(*uint8)(unsafe.Add(a, uint32(dc+e))) = uint8(t)
	w = j - c7 | t<<8 | 57472
	x = t
	K = c7
	y = ai
	z = Y
	A = 1
	B = aS
a:
	eh = 2
	if uint32(eh) <= uint32(B) {
		cm = w
		eu = -2
		ev = x
		ew = K
		cn = y
		ex = z
		ey = A
		ez = B
		goto A
	}
	cd = w
	ce = eh
	cf = x
	cg = y
	ch = z
	ci = A
B:
	aa = cd
	co = ce
	aZ = cf
	ab = cg
	a0 = ch
	a1 = ci
	aO = 1
C:
	cp = X + 76
	a2 = co - aO
	switch a2 - 1 {
	case 0:
		eB = cp
		goto D
	case 1:
		cr = cp
		goto E
	case 2:
		cq = cp
		goto F
	case 3:
		goto af
	default:
	}
ag:
	*(*uint8)(unsafe.Add(a, uint32(X)+63)) = uint8(a2)
	if a2 != 4 {
		goto ah
	}
	a3 = 0
ai:
	eC = 15
	switch aO - 1 {
	case 0:
		ct = ab
		goto G
	case 1:
		cs = ab
		goto H
	case 2:
		goto aj
	default:
		a9 = aZ
		ba = ab
		bb = a0
		bc = a1
		bd = aO
		be = eC
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	bf = a9
	bg = ba
	bh = bb
	bi = bc
	bj = bd
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bh
	m.G0 = f + 16
	return
s:
	bf = g
	bg = cB
	bh = cA
	bi = cC
	bj = cz
	goto r
y:
	cz = eD
	cA = eE
	cB = eF
	cC = 0
	goto s
m:
	a9 = g
	ba = a6
	bb = a5
	bc = a7
	bd = a4
	be = a8
	goto q
t:
	a9 = cu
	ba = cy
	bb = cv
	bc = cw
	bd = 0
	be = cx
	goto q
A:
	eA = 8
	fZ = cm<<(uint(eA)%32) | int32(uint32(cm&65280)>>(uint(eA)%32))
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(fZ)
	ac = 0
	L = ex
	g = ev
	n = ew
	D = cn + 2
	k = ey
	E = eu + ez
	goto R
I:
	fY = int32(uint32(ck) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(fY)
	cm = ck
	eu = eo
	ev = ep
	ew = eq
	cn = cl + 1
	ex = er
	ey = es
	ez = et
	goto A
u:
	en = 4
	if uint32(aN) < uint32(en) {
		aa = aL
		co = en
		aZ = aW
		ab = aM
		a0 = aX
		a1 = aY
		aO = aN
		goto C
	}
	fX = int32(uint32(aL) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(fX)
	ck = aL
	eo = -4
	ep = aW
	eq = cj
	cl = aM + 1
	er = aX
	es = aY
	et = aN
	goto I
J:
	aL = ej
	aW = g
	cj = n
	aM = ek
	aX = el
	aY = 0
	aN = em
	goto u
k:
	ei = 3
	if uint32(Z) < uint32(ei) {
		aa = ap
		co = ei
		aZ = aq
		ab = ar
		a0 = as
		a1 = at
		aO = Z
		goto C
	}
	ck = ap
	eo = -3
	ep = aq
	eq = aK
	cl = ar
	er = as
	es = at
	et = Z
	goto I
K:
	a9 = g
	ba = ee
	bb = ef
	bc = eg
	bd = ed
	be = 12
	goto q
L:
	W = ac
	u = L
	h = D
	bM = dv
	o = E
M:
	if bM == 0 {
		goto ak
	}
	if uint32(C) <= uint32(u) {
		cz = W
		cA = u
		cB = h
		cC = k
		goto s
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bN&64512 != 56320 {
		goto al
	}
	aT = u + 2
	I = W<<10 + bN
	i = I - 56613888
	dx = i - n
	if 128 <= uint32(dx) {
		goto am
	}
	dy = aT
	dz = dx
an:
	fj = dz | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fj)
	dA = dy
ao:
	dB = 1
	W = 0
	u = dA
	h = h + dB
	bM = 0
	o = o - dB
	goto M
ap:
	dv = 1
	goto L
S:
	if cG != 0 {
		goto ap
	}
	dv = 0
	goto L
aq:
	du = 2
	cd = ax
	ce = du
	cf = g
	cg = aw + du
	ch = aP + 4
	ci = r
	goto B
ar:
	dt = 2
	cu = g
	cv = L + bl + dt
	cw = r
	cx = bk
	cy = bl + D + dt
	goto t
as:
	ap = d | 15728640
	aq = g
	aK = n
	ar = Q
	as = F
	at = r
	Z = V
	goto k
T:
	if uint32(C) <= uint32(L) {
		eD = ac
		eE = L
		eF = D
		goto y
	}
	r = 0
	bk = 15
	if E <= r {
		a4 = ac
		a5 = L
		a6 = D
		a7 = r
		a8 = bk
		goto m
	}
	au = L + 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	cH = av - 13312
	if uint32(cH) <= 41983 {
		goto at
	}
	d = av
	Q = D
	F = au
	V = E
	cR = cH
au:
	if 48896 <= uint32(cR) {
		goto av
	}
	if 57343 < uint32(d) {
		goto as
	}
	if d&1024 != 0 {
		ed = d
		ee = Q
		ef = F
		eg = r
		goto K
	}
	ag = d
	ah = F
	ai = Q
	aS = V
	goto U
at:
	if E == 1 {
		goto aw
	}
	cI = 8
	eM = av<<(uint(cI)%32) | int32(uint32(av)>>(uint(cI)%32))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(eM)
	cJ = D + 2
	if uint32(C) <= uint32(au) {
		goto ax
	}
	if E < 3 {
		goto ay
	}
	ad = 0
	cK = E + 2
az:
	aw = ad + D
	aP = L + ad
	cL = aP + 4
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aP+2))))
	cM = ax - 13312
	if 41983 < uint32(cM) {
		goto aA
	}
	if ad == E-3 {
		goto aq
	}
	eN = int32(uint32(ax) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aw+2))) = uint8(eN)
	*(*uint8)(unsafe.Add(a, uint32(aw+3))) = uint8(ax)
	if uint32(cL) < uint32(C) {
		goto aB
	}
	cP = 4
	bf = g
	bg = aw + cP
	bh = aP + cP
	bi = r
	bj = 0
	goto r
aw:
	cd = av
	ce = 2
	cf = g
	cg = D
	ch = au
	ci = r
	goto B
ax:
	bf = g
	bg = cJ
	bh = au
	bi = r
	bj = 0
	goto r
ay:
	cu = g
	cv = au
	cw = r
	cx = bk
	cy = cJ
	goto t
aA:
	cQ = 2
	d = ax
	Q = aw + cQ
	F = cL
	V = E - ad - cQ
	cR = cM
	goto au
aB:
	cN = 2
	bl = ad + cN
	cO = cK - cN
	if cO < 5 {
		goto ar
	}
	ad = bl
	cK = cO
	goto az
av:
	if uint32(F) < uint32(C) {
		goto aC
	}
aD:
	if 10 <= uint32((d-48)&65535) {
		goto aE
	}
aF:
	w = g&255<<8 + 57344 | d
	x = g
	K = n
	y = Q
	z = F
	A = 1
	B = V
	goto a
aC:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32((eO-13312)&65535) < 41984 {
		w = d
		x = g
		K = n
		y = Q
		z = F
		A = r
		B = V
		goto a
	}
	goto aD
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(d-eP) < 128 {
		s = 0
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(d-eQ) < 128 {
		s = 1
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(d-eR) < 128 {
		s = 2
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(d-eS) < 128 {
		s = 3
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(d-eT) < 128 {
		s = 4
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(d-eU) < 128 {
		s = 5
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(d-eV) < 128 {
		s = 6
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(d-eW) {
		goto aH
	}
	s = 7
g:
	cS = *(*int32)(unsafe.Add(a, uint32(p+s<<2)))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bm = cT
aI:
	if bm <= 0 {
		goto aJ
	}
	ae = bm - 1
aK:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e+ae))))
	if eX != s {
		bm = ae
		goto aI
	}
	cU = ae + 1
	if cU != 8 {
		goto aL
	}
	bn = 0
aM:
	if cT != bn {
		goto aN
	}
	cX = ae
aO:
	*(*uint8)(unsafe.Add(a, uint32(cX+e))) = uint8(s)
	w = d - cS | s<<8 | 57472
	x = s
	K = cS
	y = Q
	z = F
	A = 1
	B = V
	goto a
aE:
	if 25 < uint32((d&65503-65)&65535) {
		goto aG
	}
	goto aF
aH:
	R = f + 12
	if uint32(d-192) <= 127 {
		goto aP
	}
	if uint32(d-592) < 128 {
		goto aQ
	}
	if uint32(d-880) < 128 {
		goto aR
	}
	if uint32(d-1328) < 128 {
		goto aS
	}
	if uint32(d-12352) < 128 {
		goto aT
	}
	if uint32(d-12448) < 128 {
		goto aU
	}
	if uint32(d-65376) < 128 {
		goto aV
	}
	br = -1
	if uint32(d) < 128 {
		aQ = br
		goto n
	}
	if uint32(d-118784) < 12288 {
		goto N
	}
	if uint32(d) < 13312 {
		goto N
	}
	if d&-16384 != 65536 {
		goto aW
	}
N:
	*(*int32)(unsafe.Add(a, uint32(R))) = d & 130944
	N = int32(uint32(d) >> 7)
b:
	if N < 0 {
		w = d
		x = g
		K = n
		y = Q
		z = F
		A = r
		B = V
		goto a
	}
	cY = 1
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+cZ))))
	c0 = cZ + cY
	if c0&255 != 8 {
		goto aX
	}
	c1 = 0
aY:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(c1)
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(p+bs<<2))) = bt
	bu = base.I32_extend8_s(bs)
	aR = b + 76
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bv = c2
aZ:
	if bv <= 0 {
		goto a0
	}
	af = bv - 1
a1:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+af))))
	if e0 != bu&255 {
		bv = af
		goto aZ
	}
	c3 = af + 1
	if c3 != 8 {
		goto a2
	}
	bw = 0
a3:
	if c2 != bw {
		goto a4
	}
	c6 = af
a5:
	*(*uint8)(unsafe.Add(a, uint32(c6+aR))) = uint8(bu)
	ap = d - bt | (bs<<16 + 15204352 | N<<8) | 128
	aq = bu
	aK = bt
	ar = Q
	as = F
	at = cY
	Z = V
	goto k
aJ:
	ae = 7
	goto aK
aL:
	bn = cU
	goto aM
aN:
	bo = ae
	bp = bn
	cV = bo
	ay = bp
a6:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(e+ay))))
	*(*uint8)(unsafe.Add(a, uint32(cV+e))) = uint8(eY)
	cW = ay + 1
	if cW != 8 {
		goto a7
	}
	bq = 0
a8:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bq != eZ {
		bo = ay
		bp = bq
		cV = bo
		ay = bp
		goto a6
	}
	cX = ay
	goto aO
a7:
	bq = cW
	goto a8
aP:
	*(*int32)(unsafe.Add(a, uint32(R))) = 192
	N = 249
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(R))) = 592
	N = 250
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(R))) = 880
	N = 251
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(R))) = 1328
	N = 252
	goto b
aT:
	*(*int32)(unsafe.Add(a, uint32(R))) = 12352
	N = 253
	goto b
aU:
	*(*int32)(unsafe.Add(a, uint32(R))) = 12448
	N = 254
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(R))) = 65376
	N = 255
	goto b
n:
	N = aQ
	goto b
aW:
	if d == 65279 {
		aQ = br
		goto n
	}
	if 8175 < uint32(d-57344) {
		aQ = br
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d & 65408
	aQ = int32(uint32(d-44032) >> 7)
	goto n
aX:
	c1 = c0
	goto aY
a0:
	af = 7
	goto a1
a2:
	bw = c3
	goto a3
a4:
	bx = bw
	by = af
	az = bx
	c4 = by
a9:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+az))))
	*(*uint8)(unsafe.Add(a, uint32(c4+aR))) = uint8(e1)
	c5 = az + 1
	if c5 != 8 {
		goto ba
	}
	bz = 0
bb:
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bz != e2 {
		bx = bz
		by = az
		az = bx
		c4 = by
		goto a9
	}
	c6 = az
	goto a5
ba:
	bz = c5
	goto bb
V:
	a4 = ag
	a5 = ah
	a6 = ai
	a7 = 0
	a8 = 12
	goto m
z:
	if uint32(C) <= uint32(Y) {
		goto l
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if ff != ag&65535 {
		goto l
	}
	if uint32(G-56614080) <= 127 {
		goto bc
	}
	if uint32(G-56614480) < 128 {
		goto bd
	}
	if uint32(G-56614768) < 128 {
		goto be
	}
	if uint32(G-56615216) < 128 {
		goto bf
	}
	if uint32(G-56626240) < 128 {
		goto bg
	}
	if uint32(G-56626336) < 128 {
		goto bh
	}
	if uint32(G-56679264) < 128 {
		goto bi
	}
	if uint32(j) < 128 {
		goto l
	}
	if uint32(G-56732672) < 12288 {
		goto O
	}
	if uint32(j) < 13312 {
		goto O
	}
	if j&-16384 != 65536 {
		goto bj
	}
O:
	dk = j & 130944
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dk
	H = dk
	S = int32(uint32(j) >> 7)
c:
	dm = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e+dm))))
	*(*int32)(unsafe.Add(a, uint32(p+aB<<2))) = H
	dn = dm + 1
	if dn&255 != 8 {
		goto bk
	}
	bG = 0
bl:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bG)
	do = base.I32_extend8_s(bG)
	bH = do
bm:
	if bH <= 0 {
		goto bn
	}
	ak = bH - 1
bo:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e+ak))))
	if fg != aB {
		bH = ak
		goto bm
	}
	dp = ak + 1
	if dp != 8 {
		goto bp
	}
	bI = 0
bq:
	if do != bI {
		goto br
	}
	ds = ak
bs:
	*(*uint8)(unsafe.Add(a, uint32(ds+e))) = uint8(aB)
	aL = j - H | (S<<8 + 268304384 | aB<<21) | -251658112
	aW = aB
	cj = H
	aM = ai
	aX = Y
	aY = 1
	aN = aS
	goto u
W:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if uint32((fb-13312)&65535) < 41984 {
		goto z
	}
	goto X
Z:
	aj = 7
	goto aa
ab:
	bC = c9
	goto ac
ad:
	bD = aj
	bE = bC
	da = bD
	aA = bE
bt:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e+aA))))
	*(*uint8)(unsafe.Add(a, uint32(da+e))) = uint8(fd)
	db = aA + 1
	if db != 8 {
		goto bu
	}
	bF = 0
bv:
	fe = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bF != fe {
		bD = aA
		bE = bF
		da = bD
		aA = bE
		goto bt
	}
	dc = aA
	goto ae
bu:
	bF = db
	goto bv
l:
	ej = ag<<16 | bA
	ek = ai
	el = Y
	em = aS
	goto J
bc:
	dd = 192
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dd
	H = dd
	S = 249
	goto c
bd:
	de = 592
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = de
	H = de
	S = 250
	goto c
be:
	df = 880
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = df
	H = df
	S = 251
	goto c
bf:
	dg = 1328
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dg
	H = dg
	S = 252
	goto c
bg:
	dh = 12352
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dh
	H = dh
	S = 253
	goto c
bh:
	di = 12448
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = di
	H = di
	S = 254
	goto c
bi:
	dj = 65376
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dj
	H = dj
	S = 255
	goto c
bj:
	if j == 65279 {
		goto l
	}
	if 8175 < uint32(G-56671232) {
		goto l
	}
	dl = j & 65408
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dl
	H = dl
	S = int32(uint32(G-56657920) >> 7)
	goto c
bk:
	bG = dn
	goto bl
bn:
	ak = 7
	goto bo
bp:
	bI = dp
	goto bq
br:
	bJ = ak
	bK = bI
	dq = bJ
	aC = bK
bw:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e+aC))))
	*(*uint8)(unsafe.Add(a, uint32(dq+e))) = uint8(fh)
	dr = aC + 1
	if dr != 8 {
		goto bx
	}
	bL = 0
by:
	fi = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bL != fi {
		bJ = aC
		bK = bL
		dq = bJ
		aC = bK
		goto bw
	}
	ds = aC
	goto bs
bx:
	bL = dr
	goto by
v:
	w = q<<8 + 384 | (c - aG)
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
o:
	ap = c | 917504
	aq = g
	aK = n
	ar = h
	as = l
	at = k
	Z = o
	goto k
w:
	fW = 15
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(fW)
	ec = 1
	ej = W<<16 | bN
	ek = h + ec
	el = aT
	em = o - ec
	goto J
bz:
	if uint32(c) <= 159 {
		goto bA
	}
	if c == 65279 {
		goto o
	}
	if 65520 <= uint32(c) {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(c-fy) < 128 {
		q = 0
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(c-fz) < 128 {
		q = 1
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(c-fA) < 128 {
		q = 2
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(c-fB) < 128 {
		q = 3
		goto h
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(c-fC) < 128 {
		q = 4
		goto h
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(c-fD) < 128 {
		q = 5
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(c-fE) < 128 {
		q = 6
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(c-fF) {
		goto bB
	}
	q = 7
h:
	aG = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	if uint32(C) <= uint32(l) {
		goto x
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(aG+127) < uint32(aH) {
		goto v
	}
	if uint32(aG) <= uint32(aH) {
		goto x
	}
	if 127 < uint32(aH) {
		goto v
	}
	if 31 < uint32(aH) {
		goto x
	}
	if int32(1)<<(uint(aH)%32)&9729 == 0 {
		goto v
	}
x:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bZ = dY
bC:
	if bZ <= 0 {
		goto bD
	}
	an = bZ - 1
bE:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(e+an))))
	if fG != q {
		bZ = an
		goto bC
	}
	dZ = an + 1
	if dZ != 8 {
		goto bF
	}
	b0 = 0
bG:
	if dY != b0 {
		goto bH
	}
	d2 = an
bI:
	*(*uint8)(unsafe.Add(a, uint32(d2+e))) = uint8(q)
	w = c - aG | q<<8 | 4224
	x = q
	K = aG
	y = h
	z = l
	A = k
	B = o
	goto a
am:
	fk = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(i-fk) < 128 {
		v = 0
		goto i
	}
	fl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(i-fl) < 128 {
		v = 1
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(i-fm) < 128 {
		v = 2
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(i-fn) < 128 {
		v = 3
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(i-fo) < 128 {
		v = 4
		goto i
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(i-fp) < 128 {
		v = 5
		goto i
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(i-fq) < 128 {
		v = 6
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 127 < uint32(i-fr) {
		goto bJ
	}
	v = 7
i:
	dC = *(*int32)(unsafe.Add(a, uint32(p+v<<2)))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	bO = dD
bK:
	if bO <= 0 {
		goto bL
	}
	al = bO - 1
bM:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(e+al))))
	if fs != v {
		bO = al
		goto bK
	}
	dE = al + 1
	if dE != 8 {
		goto bN
	}
	bP = 0
bO:
	if dD != bP {
		goto bP
	}
	dH = al
bQ:
	*(*uint8)(unsafe.Add(a, uint32(dH+e))) = uint8(v)
	w = i - dC | v<<8 | 4224
	x = v
	K = dC
	y = h
	z = aT
	A = k
	B = o
	goto a
ak:
	if uint32(C) <= uint32(u) {
		cz = W
		cA = u
		cB = h
		cC = k
		goto s
	}
	if o <= 0 {
		goto bR
	}
	l = u + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if 95 < uint32((c-32)&65535) {
		goto bS
	}
bT:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	dA = l
	goto ao
bR:
	a4 = W
	a5 = u
	a6 = h
	a7 = k
	a8 = 15
	goto m
bU:
	dw = c - n
	if uint32(dw) < 128 {
		dy = l
		dz = dw
		goto an
	}
	if c&63488 != 55296 {
		goto bz
	}
	if c&1024 != 0 {
		ed = c
		ee = h
		ef = l
		eg = k
		goto K
	}
	W = c
	u = l
	bM = 1
	goto M
bV:
	w = c | 256
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
bS:
	if 31 < uint32(c) {
		goto bU
	}
	if int32(1)<<(uint(c)%32)&9729 == 0 {
		goto bV
	}
	goto bT
al:
	a4 = W
	a5 = u
	a6 = h
	a7 = k
	a8 = 12
	goto m
bJ:
	if uint32(I-56614080) <= 127 {
		goto bW
	}
	if uint32(I-56614480) < 128 {
		goto bX
	}
	if uint32(I-56614768) < 128 {
		goto bY
	}
	if uint32(I-56615216) < 128 {
		goto bZ
	}
	if uint32(I-56626240) < 128 {
		goto b0
	}
	if uint32(I-56626336) < 128 {
		goto b1
	}
	if uint32(I-56679264) < 128 {
		goto b2
	}
	if uint32(i) < 128 {
		goto w
	}
	if uint32(I-56732672) < 12288 {
		goto P
	}
	if uint32(i) < 13312 {
		goto P
	}
	if i&-16384 != 65536 {
		goto b3
	}
P:
	dP = i & 130944
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dP
	J = dP
	T = int32(uint32(i) >> 7)
d:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+dR))))
	*(*int32)(unsafe.Add(a, uint32(p+aE<<2))) = J
	dS = dR + 1
	if dS&255 != 8 {
		goto b4
	}
	bT = 0
b5:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(bT)
	dT = base.I32_extend8_s(bT)
	bU = dT
b6:
	if bU <= 0 {
		goto b7
	}
	am = bU - 1
b8:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(e+am))))
	if fv != aE {
		bU = am
		goto b6
	}
	dU = am + 1
	if dU != 8 {
		goto b9
	}
	bV = 0
ca:
	if dT != bV {
		goto cb
	}
	dX = am
cc:
	*(*uint8)(unsafe.Add(a, uint32(dX+e))) = uint8(aE)
	aL = i - J | (T<<8 - 131072 | aE<<21) | 184549504
	aW = aE
	cj = J
	aM = h
	aX = aT
	aY = k
	aN = o
	goto u
bL:
	al = 7
	goto bM
bN:
	bP = dE
	goto bO
bP:
	bQ = al
	bR = bP
	dF = bQ
	aD = bR
cd:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e+aD))))
	*(*uint8)(unsafe.Add(a, uint32(dF+e))) = uint8(ft)
	dG = aD + 1
	if dG != 8 {
		goto ce
	}
	bS = 0
cf:
	fu = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bS != fu {
		bQ = aD
		bR = bS
		dF = bQ
		aD = bR
		goto cd
	}
	dH = aD
	goto bQ
ce:
	bS = dG
	goto cf
bW:
	dI = 192
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dI
	J = dI
	T = 249
	goto d
bX:
	dJ = 592
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dJ
	J = dJ
	T = 250
	goto d
bY:
	dK = 880
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dK
	J = dK
	T = 251
	goto d
bZ:
	dL = 1328
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dL
	J = dL
	T = 252
	goto d
b0:
	dM = 12352
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dM
	J = dM
	T = 253
	goto d
b1:
	dN = 12448
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dN
	J = dN
	T = 254
	goto d
b2:
	dO = 65376
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dO
	J = dO
	T = 255
	goto d
b3:
	if i == 65279 {
		goto w
	}
	if 8175 < uint32(I-56671232) {
		goto w
	}
	dQ = i & 65408
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dQ
	J = dQ
	T = int32(uint32(I-56657920) >> 7)
	goto d
b4:
	bT = dS
	goto b5
b7:
	am = 7
	goto b8
b9:
	bV = dU
	goto ca
cb:
	bW = am
	bX = bV
	dV = bW
	aF = bX
cg:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(e+aF))))
	*(*uint8)(unsafe.Add(a, uint32(dV+e))) = uint8(fw)
	dW = aF + 1
	if dW != 8 {
		goto ch
	}
	bY = 0
ci:
	fx = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if bY != fx {
		bW = aF
		bX = bY
		dV = bW
		aF = bX
		goto cg
	}
	dX = aF
	goto cc
ch:
	bY = dW
	goto ci
bA:
	w = c&127 | 512
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
bB:
	fJ = *(*int32)(unsafe.Add(a, _consts[248]))
	if uint32(c-fJ) < 128 {
		goto cj
	}
	fK = *(*int32)(unsafe.Add(a, _consts[249]))
	if uint32(c-fK) < 128 {
		goto ck
	}
	fL = *(*int32)(unsafe.Add(a, _consts[250]))
	if uint32(c-fL) < 128 {
		goto cl
	}
	fM = *(*int32)(unsafe.Add(a, _consts[251]))
	if uint32(c-fM) < 128 {
		goto cm
	}
	fN = *(*int32)(unsafe.Add(a, _consts[252]))
	if uint32(c-fN) < 128 {
		goto cn
	}
	fO = *(*int32)(unsafe.Add(a, _consts[253]))
	if uint32(c-fO) < 128 {
		goto co
	}
	fP = *(*int32)(unsafe.Add(a, _consts[254]))
	if uint32(c-fP) < 128 {
		goto cp
	}
	fQ = *(*int32)(unsafe.Add(a, _consts[255]))
	if uint32(c-fQ) < 128 {
		goto cq
	}
	d3 = -1
cr:
	O = d3
j:
	if 0 <= O {
		goto cs
	}
	U = f + 12
	if uint32(c-192) <= 127 {
		goto ct
	}
	if uint32(c-592) < 128 {
		goto cu
	}
	if uint32(c-880) < 128 {
		goto cv
	}
	if uint32(c-1328) < 128 {
		goto cw
	}
	if uint32(c-12352) < 128 {
		goto cx
	}
	if uint32(c-12448) < 128 {
		goto cy
	}
	if uint32(c-65376) < 128 {
		goto cz
	}
	b4 = -1
	if uint32(c) < 128 {
		aU = b4
		goto p
	}
	if uint32(c-118784) < 12288 {
		goto Q
	}
	if uint32(c) < 13312 {
		goto Q
	}
	if c&-16384 != 65536 {
		goto cA
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(U))) = c & 130944
	P = int32(uint32(c) >> 7)
e:
	if 0 <= P {
		goto cB
	}
	if 41983 < uint32((c-13312)&65535) {
		goto o
	}
	if uint32(l) < uint32(C) {
		goto cC
	}
cD:
	ap = c | 983040
	aq = g
	aK = n
	ar = h
	as = l
	at = 0
	Z = o
	goto k
bD:
	an = 7
	goto bE
bF:
	b0 = dZ
	goto bG
bH:
	b1 = b0
	b2 = an
	aI = b1
	d0 = b2
cE:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e+aI))))
	*(*uint8)(unsafe.Add(a, uint32(d0+e))) = uint8(fH)
	d1 = aI + 1
	if d1 != 8 {
		goto cF
	}
	b3 = 0
cG:
	fI = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if b3 != fI {
		b1 = b3
		b2 = aI
		aI = b1
		d0 = b2
		goto cE
	}
	d2 = aI
	goto bI
cF:
	b3 = d1
	goto cG
cj:
	O = 0
	goto j
ck:
	O = 1
	goto j
cl:
	O = 2
	goto j
cm:
	O = 3
	goto j
cn:
	O = 4
	goto j
co:
	O = 5
	goto j
cp:
	O = 6
	goto j
cq:
	d3 = 7
	goto cr
cs:
	fR = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[248])))
	w = O<<8 + 256 | (c - fR)
	x = g
	K = n
	y = h
	z = l
	A = k
	B = o
	goto a
ct:
	*(*int32)(unsafe.Add(a, uint32(U))) = 192
	P = 249
	goto e
cu:
	*(*int32)(unsafe.Add(a, uint32(U))) = 592
	P = 250
	goto e
cv:
	*(*int32)(unsafe.Add(a, uint32(U))) = 880
	P = 251
	goto e
cw:
	*(*int32)(unsafe.Add(a, uint32(U))) = 1328
	P = 252
	goto e
cx:
	*(*int32)(unsafe.Add(a, uint32(U))) = 12352
	P = 253
	goto e
cy:
	*(*int32)(unsafe.Add(a, uint32(U))) = 12448
	P = 254
	goto e
cz:
	*(*int32)(unsafe.Add(a, uint32(U))) = 65376
	P = 255
	goto e
p:
	P = aU
	goto e
cA:
	if c == 65279 {
		aU = b4
		goto p
	}
	if 8175 < uint32(c-57344) {
		aU = b4
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c & 65408
	aU = int32(uint32(c-44032) >> 7)
	goto p
cB:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+d4))))
	d5 = d4 + 1
	if d5&255 != 8 {
		goto cH
	}
	d6 = 0
cI:
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(d6)
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(p+b5<<2))) = b6
	b7 = base.I32_extend8_s(b5)
	aV = b + 76
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	b8 = d7
cJ:
	if b8 <= 0 {
		goto cK
	}
	ao = b8 - 1
cL:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aV+ao))))
	if fS != b7&255 {
		b8 = ao
		goto cJ
	}
	d8 = ao + 1
	if d8 != 8 {
		goto cM
	}
	b9 = 0
cN:
	if d7 != b9 {
		goto cO
	}
	eb = ao
cP:
	*(*uint8)(unsafe.Add(a, uint32(eb+aV))) = uint8(b7)
	ap = c - b6 | (b5<<16 + 1572864 | P<<8) | 128
	aq = b7
	aK = b6
	ar = h
	as = l
	at = k
	Z = o
	goto k
cH:
	d6 = d5
	goto cI
cK:
	ao = 7
	goto cL
cM:
	b9 = d8
	goto cN
cO:
	ca = b9
	cb = ao
	aJ = ca
	d9 = cb
cQ:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(aV+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(d9+aV))) = uint8(fT)
	ea = aJ + 1
	if ea != 8 {
		goto cR
	}
	cc = 0
cS:
	fU = int32(*(*int8)(unsafe.Add(a, uint32(b)+75)))
	if cc != fU {
		ca = cc
		cb = aJ
		aJ = ca
		d9 = cb
		goto cQ
	}
	eb = aJ
	goto cP
cR:
	cc = ea
	goto cS
cC:
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if 41983 < uint32((fV-13312)&65535) {
		goto o
	}
	goto cD
D:
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(aa)
	goto ag
E:
	f2 = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(f2)
	eB = cr + 1
	goto D
F:
	f1 = int32(uint32(aa) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(f1)
	cr = cq + 1
	goto E
af:
	f0 = int32(uint32(aa) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(X)+76)) = uint8(f0)
	cq = X + 77
	goto F
ah:
	a3 = int32(uint32(aa) >> (uint(a2<<3) % 32))
	goto ai
G:
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(a3)
	cu = aZ
	cv = a0
	cw = a1
	cx = eC
	cy = ct + 1
	goto t
H:
	f4 = int32(uint32(a3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(f4)
	ct = cs + 1
	goto G
aj:
	f3 = int32(uint32(a3) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(f3)
	cs = ab + 1
	goto H
}
func Fn27895(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var bi, ew, g, bj, l, bk, ap, bl, f, P, ex, b, bm, bn, bo, v int32
	var w, j, x, bp, aq, bq, br, Q, ar, R, bs, ey, ez, S, as, bt int32
	var eA, d, at, bu, y, au, bv, T, U, bw, bx, by, av, aw, bz, bA int32
	var bB, bC, bD, c, bE, bF, V, W, bG, bH, X, bI, bJ, bK, bL, bM int32
	var bN, z, A, ax, eB, bO, bP, bQ, bR, eC, ay, Y, az, bS, Z, B int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, aA, b1, aB, b2, b3, b4, b5, b6 int32
	var aa, b7, b8, eD, aC, b9, ca, cb, cc, cd, C, r, D, ce, cf, cg int32
	var s, ch, ci, cj, eE, aD, eF, eG, eH, aE, ck, cl, cm, cn, aF, co int32
	var cp, eI, cq, cr, cs, aG, ct, cu, cv, cw, eJ, aH, cx, aI, eK, aJ int32
	var aK, cy, ab, eL, cz, ac, ad, cA, cB, cC, aL, aM, cD, k, cE, cF int32
	var cG, cH, E, cI, cJ, aN, cK, e, h, cL, cM, cN, cO, F, eM, ae int32
	var af, ag, cP, eN, cQ, eO, cR, ah, ai, aO, aj, cS, cT, cU, aP, o int32
	var cV, ak, aQ, cW, al, cX, cY, cZ, aR, c0, c1, c2, c3, c4, aS, t int32
	var c5, c6, c7, c8, u, aT, c9, da, aU, db, dc, dd, i int32
	var p int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt float64
	var du, dv, dw, dx, dy, dz, dA, dB, q, am, dC, aV, dD, G, dE, aW float64
	var dF, aX, dG, dH, aY, aZ, a0, dI, dJ, dK, dL, dM, dN, eP, dO, dP float64
	var dQ, dR, dS, eQ, eR, eS, eT, a1, dT, eU, eV, a2, a3, a4, dU, dV float64
	var dW, eW, dX, dY, eX, a5, a6, dZ, eY, H, d0, d1, I, d2, d3, J float64
	var d4, a7, d5, d6, K, n, d7, d8, eZ, e0, e1, e2, a8, d9, e3, e4 float64
	var a9, ea, eb, L, an, ba, ec, ed, N, bb, ee, bc, ef, eg, eh, e5 float64
	var e6, e7, e8, e9, fa, fb, fc, bd, ei, ej, fd, fe, ek, be, el, ff float64
	var em, bf, en, fg, fh, fi, fj, eo, O, ep, fk, bg, eq, fl, fm, fn float64
	var fo, bh, er, es, fp, et, ao, eu, ev, fq, fr float64
	bi = 0
	ew = m.G0
	g = ew - 48
	m.G0 = g
	p = base.I64_reinterpret_f64(l0)
	bj = base.I32_wrap_i64(int64(uint64(p) >> 32))
	l = bj & 2147483647
	if uint32(l) <= 1074752122 {
		goto t
	}
	if uint32(l) <= 1075594811 {
		goto u
	}
	if 1094263290 < uint32(l) {
		goto v
	}
g:
	q = base.F64_add(base.F64_add(base.F64_mul(l0, float64(0.6366197723675814)), float64(6.755399441055744e+15)), float64(-6.755399441055744e+15))
	am = base.F64_add(l0, base.F64_mul(q, float64(-1.5707963267341256)))
	dC = base.F64_mul(q, float64(6.077100506506192e-11))
	aV = base.F64_sub(am, dC)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aV
	bk = int32(uint32(l) >> 20)
	if bk-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aV))>>52))&2047 < 17 {
		aY = aV
		aZ = am
		a0 = dC
		goto i
	}
	dD = base.F64_mul(q, float64(6.077100506303966e-11))
	G = base.F64_sub(am, dD)
	dE = base.F64_sub(base.F64_mul(q, float64(2.0222662487959506e-21)), base.F64_sub(base.F64_sub(am, G), dD))
	aW = base.F64_sub(G, dE)
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	if bk-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047 < 50 {
		goto w
	}
	dF = base.F64_mul(q, float64(2.0222662487111665e-21))
	aX = base.F64_sub(G, dF)
	dG = base.F64_sub(base.F64_mul(q, float64(8.4784276603689e-32)), base.F64_sub(base.F64_sub(G, aX), dF))
	dH = base.F64_sub(aX, dG)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dH
	aY = dH
	aZ = aX
	a0 = dG
i:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_sub(base.F64_sub(aZ, aY), a0)
	i = base.I32_trunc_sat_f64_s(q)
a:
	m.G0 = g + 48
	return i
v:
	if 2146435072 <= uint32(l) {
		goto x
	}
	dJ = base.F64_reinterpret_i64(p&4503599627370495 | 4710765210229538816)
	dK = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dJ))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = dK
	dL = float64(1.6777216e+07)
	dM = base.F64_mul(base.F64_sub(dJ, dK), dL)
	dN = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dM))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = dN
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_mul(base.F64_sub(dM, dN), dL)
	ap = g + 32
	bl = 4
y:
	f = bl - 1
	eP = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.F64_eq(eP, float64(0)) != 0 {
		ap = ap - 8
		bl = f
		goto y
	}
	P = g + 16
	ex = m.G0
	b = ex - 560
	m.G0 = b
	bm = int32(uint32(l)>>20) - 1046
	bn = base.I32_div_s(bm-3, int32(24))
	bo = 0
	if bo < bn {
		goto z
	}
	v = bo
A:
	w = bm + v*-24
	j = *(*int32)(unsafe.Add(a, _consts[256]))
	x = f - 1
	bp = j + x
	if bp < 0 {
		goto j
	}
	aq = v - x
	if bp != 0 {
		goto B
	}
	as = aq
	bt = bi
C:
	if as < 0 {
		goto D
	}
	eA = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[257])))
	dQ = base.F64_convert_i32_s(eA)
E:
	*(*float64)(unsafe.Add(a, uint32(b+320+bt<<3))) = dQ
j:
	d = w - 24
	at = 0
	if at < j {
		goto F
	}
	bu = at
G:
	y = at
	au = f<<3 + b + 304
H:
	if f <= 0 {
		goto I
	}
	bv = 0
	dR = float64(0)
	if x != 0 {
		goto J
	}
	dT = dR
	aw = bv
K:
	bz = 3
	eU = *(*float64)(unsafe.Add(a, uint32(P+aw<<(uint(bz)%32))))
	eV = *(*float64)(unsafe.Add(a, uint32(b+320+(y+x-aw)<<(uint(bz)%32))))
	a2 = base.F64_add(base.F64_mul(eU, eV), dT)
k:
	*(*float64)(unsafe.Add(a, uint32(b+y<<3))) = a2
	if y != bu {
		y = y + 1
		au = au + 8
		goto H
	}
	bA = 1
	bB = 48 - w
	bC = b + 476
	bD = 2
	c = j
L:
	bE = c << 3
	a3 = *(*float64)(unsafe.Add(a, uint32(b+bE)))
	if c <= 0 {
		H = a3
		goto l
	}
	bF = 0
	if c == 1 {
		goto M
	}
	a4 = a3
	V = bE + (b - 16)
	W = b + 480
	bG = bF
N:
	dU = float64(5.960464477539063e-08)
	dV = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a4, dU)))
	dW = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(W))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dV, dW), a4))
	bH = 8
	eW = *(*float64)(unsafe.Add(a, uint32(V+bH)))
	dX = base.F64_add(eW, dV)
	dY = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dX, dU)))
	*(*int32)(unsafe.Add(a, uint32(W+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dY, dW), dX))
	eX = *(*float64)(unsafe.Add(a, uint32(V)))
	a5 = base.F64_add(eX, dY)
	X = bG + 2
	if c&2147483646 != X {
		a4 = a5
		V = V - 16
		W = W + bH
		bG = X
		goto N
	}
	if c&1 == 0 {
		H = a5
		goto l
	}
	a6 = a5
	bI = X
	bJ = c - X
O:
	dZ = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a6, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+480+bI<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ, float64(-1.6777216e+07)), a6))
	eY = *(*float64)(unsafe.Add(a, uint32(b+bJ<<3-8)))
	H = base.F64_add(eY, dZ)
l:
	if 1024 <= d {
		goto P
	}
	if -1023 < d {
		I = H
		z = d
		goto b
	}
	d1 = base.F64_mul(H, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto Q
	}
	bM = -2960
	if uint32(d) <= uint32(bM) {
		goto R
	}
	bN = d
S:
	I = base.F64_mul(d1, float64(2.004168360008973e-292))
	z = bN + 1938
b:
	d2 = base.F64_mul(I, base.F64_reinterpret_i64(base.I64_extend_i32_u(z+1023)<<52))
	d3 = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d2, float64(0.125))), float64(-8)), d2)
	A = base.I32_trunc_sat_f64_s(d3)
	J = base.F64_sub(d3, base.F64_convert_i32_s(A))
	ax = 0
	eB = base.B2i32(d <= ax)
	if eB == ax {
		goto T
	}
	if d != 0 {
		goto U
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c<<2+b+476)))
	ay = A
	Y = eC >> 23
V:
	if Y <= 0 {
		n = J
		r = Y
		D = ay
		goto c
	}
	az = Y
	bS = ay
W:
	if c <= 0 {
		aa = 1
		goto h
	}
	Z = 0
	if c != 1 {
		goto X
	}
	b2 = Z
	b3 = Z
Y:
	b4 = b + 480 + b2<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b3 != 0 {
		goto Z
	}
	if b5 == 0 {
		aa = 1
		goto h
	}
	b6 = 16777216
aa:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - b5
	aa = 0
h:
	if d <= ax {
		goto m
	}
	switch d - bA {
	case 0:
		b7 = 8388607
		goto n
	case 1:
		goto ab
	default:
	}
m:
	aC = bS + 1
	if az != 2 {
		n = J
		r = az
		D = aC
		goto c
	}
	d4 = base.F64_sub(float64(1), J)
	b9 = 2
	if aa != 0 {
		n = d4
		r = b9
		D = aC
		goto c
	}
	a7 = float64(1)
	if 1024 <= d {
		goto ac
	}
	if -1023 < d {
		K = a7
		C = d
		goto d
	}
	d6 = base.F64_mul(a7, float64(2.004168360008973e-292))
	if 4294965304 < uint32(d) {
		goto ad
	}
	cc = -2960
	if uint32(d) <= uint32(cc) {
		goto ae
	}
	cd = d
af:
	K = base.F64_mul(d6, float64(2.004168360008973e-292))
	C = cd + 1938
d:
	n = base.F64_sub(d4, base.F64_mul(K, base.F64_reinterpret_i64(base.I64_extend_i32_u(C+1023)<<52)))
	r = b9
	D = aC
c:
	if base.F64_eq(n, float64(0)) != 0 {
		goto ag
	}
	k = 24 - w
	if 1024 <= k {
		goto ah
	}
	if -1023 < k {
		L = n
		E = k
		goto e
	}
	eb = base.F64_mul(n, float64(2.004168360008973e-292))
	if 4294965304 < uint32(k) {
		goto ai
	}
	cG = -2960
	if uint32(k) <= uint32(cG) {
		goto aj
	}
	cH = k
ak:
	L = base.F64_mul(eb, float64(2.004168360008973e-292))
	E = cH + 1938
e:
	an = base.F64_mul(L, base.F64_reinterpret_i64(base.I64_extend_i32_u(E+1023)<<52))
	if base.F64_ge(an, float64(1.6777216e+07)) != 0 {
		goto al
	}
	cJ = base.I32_trunc_sat_f64_s(an)
	aN = c
	cK = d
am:
	*(*int32)(unsafe.Add(a, uint32(b+480+aN<<2))) = cJ
	e = aN
	h = cK
an:
	if 0 <= e {
		goto ao
	}
ap:
	if e < 0 {
		goto aq
	}
	cZ = (e + 1) & 3
	if cZ == 0 {
		goto ar
	}
	el = float64(0)
	aR = b + 160 + e<<3
	c0 = e
	c1 = cZ
as:
	c2 = 1
	c3 = c0 - c2
	ff = *(*float64)(unsafe.Add(a, uint32(aR)))
	em = base.F64_add(el, ff)
	c4 = c1 - c2
	if c4 != 0 {
		el = em
		aR = aR - 8
		c0 = c3
		c1 = c4
		goto as
	}
	bf = em
	aS = c3
at:
	if uint32(e) < 3 {
		O = bf
		goto o
	}
	en = bf
	t = aS<<3 + b + 136
	c5 = aS + 1
au:
	fg = *(*float64)(unsafe.Add(a, uint32(t+24)))
	fh = *(*float64)(unsafe.Add(a, uint32(t+16)))
	fi = *(*float64)(unsafe.Add(a, uint32(t+8)))
	fj = *(*float64)(unsafe.Add(a, uint32(t)))
	eo = base.F64_add(base.F64_add(base.F64_add(base.F64_add(en, fg), fh), fi), fj)
	c6 = c5 - 4
	if c6 != 0 {
		en = eo
		t = t - 32
		c5 = c6
		goto au
	}
	O = eo
o:
	if r != 0 {
		goto av
	}
	ep = O
aw:
	*(*float64)(unsafe.Add(a, uint32(g))) = ep
	fk = *(*float64)(unsafe.Add(a, uint32(b)+160))
	bg = base.F64_sub(fk, O)
	if e <= 0 {
		ao = bg
		goto p
	}
	c7 = 3
	c8 = e & c7
	if uint32(c7) <= uint32(e-1) {
		goto ax
	}
	er = bg
	da = 1
ay:
	es = er
	aU = b + 160 + da<<3
	db = c8
az:
	fp = *(*float64)(unsafe.Add(a, uint32(aU)))
	et = base.F64_add(es, fp)
	dc = db - 1
	if dc != 0 {
		es = et
		aU = aU + 8
		db = dc
		goto az
	}
	ao = et
p:
	if r != 0 {
		goto aA
	}
	eu = ao
aB:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = eu
	m.G0 = b + 560
	dd = D & 7
	ev = *(*float64)(unsafe.Add(a, uint32(g)))
	if p < 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ev
	fr = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fr
	i = dd
	goto a
t:
	if bj&1048575 == 598523 {
		goto g
	}
	if uint32(l) <= 1073928572 {
		goto aD
	}
	if 0 <= p {
		goto aE
	}
	dn = base.F64_add(l0, float64(3.1415926534682512))
	do = float64(1.2154201013012384e-10)
	dp = base.F64_add(dn, do)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dp
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dn, dp), do)
	i = -2
	goto a
aD:
	if !(0 <= p) {
		dh = base.F64_add(l0, float64(1.5707963267341256))
		di = float64(6.077100506506192e-11)
		dj = base.F64_add(dh, di)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dj
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dh, dj), di)
		i = -1
		goto a
	}
	de = base.F64_add(l0, float64(-1.5707963267341256))
	df = float64(-6.077100506506192e-11)
	dg = base.F64_add(de, df)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dg
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(de, dg), df)
	i = 1
	goto a
aE:
	dk = base.F64_add(l0, float64(-3.1415926534682512))
	dl = float64(-1.2154201013012384e-10)
	dm = base.F64_add(dk, dl)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dm
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dk, dm), dl)
	i = 2
	goto a
u:
	if uint32(l) <= 1075183036 {
		goto aF
	}
	if l == 1075388923 {
		goto g
	}
	if 0 <= p {
		goto aG
	}
	dz = base.F64_add(l0, float64(6.2831853069365025))
	dA = float64(2.430840202602477e-10)
	dB = base.F64_add(dz, dA)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dB
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dz, dB), dA)
	i = -4
	goto a
aF:
	if l == 1074977148 {
		goto g
	}
	if !(0 <= p) {
		dt = base.F64_add(l0, float64(4.712388980202377))
		du = float64(1.8231301519518578e-10)
		dv = base.F64_add(dt, du)
		*(*float64)(unsafe.Add(a, uint32(l1))) = dv
		*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dt, dv), du)
		i = -3
		goto a
	}
	dq = base.F64_add(l0, float64(-4.712388980202377))
	dr = float64(-1.8231301519518578e-10)
	ds = base.F64_add(dq, dr)
	*(*float64)(unsafe.Add(a, uint32(l1))) = ds
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dq, ds), dr)
	i = 3
	goto a
aG:
	dw = base.F64_add(l0, float64(-6.2831853069365025))
	dx = float64(-2.430840202602477e-10)
	dy = base.F64_add(dw, dx)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dy
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_add(base.F64_sub(dw, dy), dx)
	i = 4
	goto a
w:
	aY = aW
	aZ = G
	a0 = dE
	goto i
x:
	dI = base.F64_sub(l0, l0)
	*(*float64)(unsafe.Add(a, uint32(l1))) = dI
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = dI
	i = 0
	goto a
z:
	v = bn
	goto A
B:
	bq = f + j
	br = 2
	Q = b + 320
	ar = bi
	R = v<<(uint(br)%32) - f<<(uint(br)%32) + 24601880
aH:
	bs = aq + ar
	if 0 <= bs {
		goto aI
	}
	dO = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(Q))) = dO
	if -1 <= bs {
		goto aK
	}
	dP = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(Q+8))) = dP
	S = ar + 2
	if bq&-2 != S {
		Q = Q + 16
		ar = S
		R = R + 8
		goto aH
	}
	if bq&1 == 0 {
		goto j
	}
	as = aq + S
	bt = S
	goto C
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(R-4)))
	dO = base.F64_convert_i32_s(ey)
	goto aJ
aK:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	dP = base.F64_convert_i32_s(ez)
	goto aL
D:
	dQ = float64(0)
	goto E
F:
	bu = j
	goto G
I:
	a2 = float64(0)
	goto k
J:
	dS = dR
	T = au
	U = P
	bw = bv
aM:
	bx = 8
	eQ = *(*float64)(unsafe.Add(a, uint32(U+bx)))
	eR = *(*float64)(unsafe.Add(a, uint32(T)))
	eS = *(*float64)(unsafe.Add(a, uint32(U)))
	eT = *(*float64)(unsafe.Add(a, uint32(T+bx)))
	a1 = base.F64_add(base.F64_mul(eQ, eR), base.F64_add(base.F64_mul(eS, eT), dS))
	by = 16
	av = bw + 2
	if f&2147483646 != av {
		dS = a1
		T = T - by
		U = U + by
		bw = av
		goto aM
	}
	if f&1 == 0 {
		a2 = a1
		goto k
	}
	dT = a1
	aw = av
	goto K
M:
	a6 = a3
	bI = bF
	bJ = c
	goto O
P:
	d0 = base.F64_mul(H, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto aN
	}
	bK = 3069
	if uint32(bK) <= uint32(d) {
		goto aO
	}
	bL = d
aP:
	I = base.F64_mul(d0, float64(8.98846567431158e+307))
	z = bL - 2046
	goto b
aN:
	I = d0
	z = d - 1023
	goto b
aO:
	bL = bK
	goto aP
Q:
	I = d1
	z = d + 969
	goto b
R:
	bN = bM
	goto S
U:
	if base.F64_ge(J, float64(0.5)) != 0 {
		az = 2
		bS = A
		goto W
	}
	n = J
	r = 0
	D = A
	goto c
T:
	bO = c<<2 + b + 476
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bB) % 32)
	bR = bP - bQ<<(uint(bB)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	ay = bQ + A
	Y = bR >> (uint(47-w) % 32)
	goto V
X:
	B = b + 480
	bT = Z
	bU = Z
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(B)))
	if bU != 0 {
		goto aR
	}
	if bV == 0 {
		goto aS
	}
	bW = 16777216
aT:
	*(*int32)(unsafe.Add(a, uint32(B))) = bW - bV
	bX = 0
aU:
	bY = B + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bX != 0 {
		goto aV
	}
	b0 = 16777215
aW:
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - bZ
	aA = 1
	b1 = 0
aX:
	aB = bT + 2
	if c&2147483646 != aB {
		B = B + 8
		bT = aB
		bU = aA
		goto aQ
	}
	if c&1 == 0 {
		aa = b1
		goto h
	}
	b2 = aB
	b3 = aA
	goto Y
aS:
	bX = 1
	goto aU
aR:
	bW = 16777215
	goto aT
aY:
	aA = 0
	b1 = 1
	goto aX
aV:
	if bZ == 0 {
		goto aY
	}
	b0 = 16777216
	goto aW
Z:
	b6 = 16777215
	goto aa
n:
	b8 = c<<2 + b + 476
	eD = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = eD & b7
	goto m
ab:
	b7 = 4194303
	goto n
ac:
	d5 = base.F64_mul(a7, float64(8.98846567431158e+307))
	if uint32(d) < 2047 {
		goto aZ
	}
	ca = 3069
	if uint32(ca) <= uint32(d) {
		goto a0
	}
	cb = d
a1:
	K = base.F64_mul(d5, float64(8.98846567431158e+307))
	C = cb - 2046
	goto d
aZ:
	K = d5
	C = d - 1023
	goto d
a0:
	cb = ca
	goto a1
ad:
	K = d6
	C = d + 969
	goto d
ae:
	cd = cc
	goto af
ag:
	if c <= j {
		goto q
	}
	ce = c - j
	cf = ce & 3
	cg = 0
	if uint32(j-c) <= 4294967292 {
		goto a2
	}
	cm = cg
	cn = c
a3:
	aF = bC + cn<<2
	co = cm
	cp = cf
a4:
	eI = *(*int32)(unsafe.Add(a, uint32(aF)))
	cq = eI | co
	cr = cp - 1
	if cr != 0 {
		aF = aF - 4
		co = cq
		cp = cr
		goto a4
	}
	cs = cq
a5:
	if cs == 0 {
		goto q
	}
	aG = c<<2 + b + 476
	ct = c
	cu = d
a6:
	cv = ct - 1
	cw = cu - 24
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eJ == 0 {
		aG = aG - 4
		ct = cv
		cu = cw
		goto a6
	}
	e = cv
	h = cw
	goto an
q:
	aH = bC + j<<(uint(bD)%32)
	cx = c
a7:
	aI = cx + 1
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eK == 0 {
		aH = aH - 4
		cx = aI
		goto a7
	}
	aJ = c
	aK = b + 312 + (c+f)<<3
a8:
	cy = aJ + f
	ab = aJ + 1
	eL = *(*int32)(unsafe.Add(a, uint32(v<<(uint(bD)%32)+24601872+ab<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+320+cy<<3))) = base.F64_convert_i32_s(eL)
	if f <= 0 {
		goto a9
	}
	cz = 0
	d7 = float64(0)
	if x != 0 {
		goto ba
	}
	d9 = d7
	aM = cz
bb:
	cD = 3
	e3 = *(*float64)(unsafe.Add(a, uint32(P+aM<<(uint(cD)%32))))
	e4 = *(*float64)(unsafe.Add(a, uint32(b+320+(cy-aM)<<(uint(cD)%32))))
	a9 = base.F64_add(base.F64_mul(e3, e4), d9)
r:
	*(*float64)(unsafe.Add(a, uint32(b+ab<<3))) = a9
	if ab < aI {
		aJ = ab
		aK = aK + 8
		goto a8
	}
	c = aI
	goto L
a2:
	s = b + 464 + c<<2
	ch = cg
	ci = c
	cj = ce & -4
bc:
	eE = *(*int32)(unsafe.Add(a, uint32(s)))
	aD = 4
	eF = *(*int32)(unsafe.Add(a, uint32(s+aD)))
	eG = *(*int32)(unsafe.Add(a, uint32(s+8)))
	eH = *(*int32)(unsafe.Add(a, uint32(s+12)))
	aE = eE | (eF | (eG | (eH | ch)))
	ck = ci - aD
	cl = cj - aD
	if cl != 0 {
		s = s - 16
		ch = aE
		ci = ck
		cj = cl
		goto bc
	}
	if cf == 0 {
		cs = aE
		goto a5
	}
	cm = aE
	cn = ck
	goto a3
a9:
	a9 = float64(0)
	goto r
ba:
	d8 = d7
	ac = aK
	ad = P
	cA = cz
bd:
	cB = 8
	eZ = *(*float64)(unsafe.Add(a, uint32(ad+cB)))
	e0 = *(*float64)(unsafe.Add(a, uint32(ac)))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e2 = *(*float64)(unsafe.Add(a, uint32(ac+cB)))
	a8 = base.F64_add(base.F64_mul(eZ, e0), base.F64_add(base.F64_mul(e1, e2), d8))
	cC = 16
	aL = cA + 2
	if f&2147483646 != aL {
		d8 = a8
		ac = ac - cC
		ad = ad + cC
		cA = aL
		goto bd
	}
	if f&bA == 0 {
		a9 = a8
		goto r
	}
	d9 = a8
	aM = aL
	goto bb
ah:
	ea = base.F64_mul(n, float64(8.98846567431158e+307))
	if uint32(k) < 2047 {
		goto be
	}
	cE = 3069
	if uint32(cE) <= uint32(k) {
		goto bf
	}
	cF = k
bg:
	L = base.F64_mul(ea, float64(8.98846567431158e+307))
	E = cF - 2046
	goto e
be:
	L = ea
	E = k - 1023
	goto e
bf:
	cF = cE
	goto bg
ai:
	L = eb
	E = k + 969
	goto e
aj:
	cH = cG
	goto ak
al:
	cI = base.I32_trunc_sat_f64_s(base.F64_mul(an, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+480+c<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI), float64(-1.6777216e+07)), an))
	cJ = cI
	aN = c + 1
	cK = w
	goto am
ao:
	ba = float64(1)
	if 1024 <= h {
		goto bh
	}
	if -1023 < h {
		N = ba
		F = h
		goto f
	}
	ed = base.F64_mul(ba, float64(2.004168360008973e-292))
	if 4294965304 < uint32(h) {
		goto bi
	}
	cN = -2960
	if uint32(h) <= uint32(cN) {
		goto bj
	}
	cO = h
bk:
	N = base.F64_mul(ed, float64(2.004168360008973e-292))
	F = cO + 1938
f:
	bb = base.F64_mul(N, base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
	if e&1 != 0 {
		goto bl
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+480+e<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+e<<3))) = base.F64_mul(bb, base.F64_convert_i32_s(eM))
	ee = base.F64_mul(bb, float64(5.960464477539063e-08))
	ae = e - 1
bm:
	if e != 0 {
		goto bn
	}
bo:
	ah = e
	ai = b + e<<3
bp:
	aO = e - ah
	if j < aO {
		goto bq
	}
	aj = aO
br:
	if aj < 0 {
		goto bs
	}
	cS = aj + 1
	cT = 3
	cU = cS & cT
	if uint32(aj) < uint32(cT) {
		goto bt
	}
	aP = 0
	eh = float64(0)
	o = aP
	cV = aP
bu:
	e5 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	ak = o + ai
	e6 = *(*float64)(unsafe.Add(a, uint32(ak+24)))
	e7 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	e8 = *(*float64)(unsafe.Add(a, uint32(ak+16)))
	e9 = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	fa = *(*float64)(unsafe.Add(a, uint32(ak+8)))
	fb = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	fc = *(*float64)(unsafe.Add(a, uint32(ak)))
	bd = base.F64_add(base.F64_mul(e5, e6), base.F64_add(base.F64_mul(e7, e8), base.F64_add(base.F64_mul(e9, fa), base.F64_add(base.F64_mul(fb, fc), eh))))
	aQ = cV - 4
	if aP-cS&-4 != aQ {
		eh = bd
		o = o + 32
		cV = aQ
		goto bu
	}
	if cU == 0 {
		be = bd
		goto s
	}
	ei = bd
	cW = 0 - aQ
bv:
	ej = ei
	al = cW << 3
	cX = cU
bw:
	fd = *(*float64)(unsafe.Add(a, uint32(al)+uint32(_consts[261])))
	fe = *(*float64)(unsafe.Add(a, uint32(al+ai)))
	ek = base.F64_add(base.F64_mul(fd, fe), ej)
	cY = cX - 1
	if cY != 0 {
		ej = ek
		al = al + 8
		cX = cY
		goto bw
	}
	be = ek
s:
	*(*float64)(unsafe.Add(a, uint32(b+160+aO<<3))) = be
	if 0 < ah {
		ah = ah - 1
		ai = ai - 8
		goto bp
	}
	goto ap
bh:
	ec = base.F64_mul(ba, float64(8.98846567431158e+307))
	if uint32(h) < 2047 {
		goto bx
	}
	cL = 3069
	if uint32(cL) <= uint32(h) {
		goto by
	}
	cM = h
bz:
	N = base.F64_mul(ec, float64(8.98846567431158e+307))
	F = cM - 2046
	goto f
bx:
	N = ec
	F = h - 1023
	goto f
by:
	cM = cL
	goto bz
bi:
	N = ed
	F = h + 969
	goto f
bj:
	cO = cN
	goto bk
bl:
	ee = bb
	ae = e
	goto bm
bn:
	bc = ee
	af = ae<<2 + b + 476
	ag = ae<<3 + b - 8
	cP = ae + 1
bA:
	ef = float64(5.960464477539063e-08)
	eg = base.F64_mul(bc, ef)
	eN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_mul(eg, base.F64_convert_i32_s(eN))
	cQ = 8
	eO = *(*int32)(unsafe.Add(a, uint32(af+4)))
	*(*float64)(unsafe.Add(a, uint32(ag+cQ))) = base.F64_mul(bc, base.F64_convert_i32_s(eO))
	cR = cP - 2
	if cR != 0 {
		bc = base.F64_mul(eg, ef)
		af = af - cQ
		ag = ag - 16
		cP = cR
		goto bA
	}
	goto bo
bq:
	aj = j
	goto br
bs:
	be = float64(0)
	goto s
bt:
	ei = float64(0)
	cW = 0
	goto bv
aq:
	O = float64(0)
	goto o
ar:
	bf = float64(0)
	aS = e
	goto at
av:
	ep = base.F64_neg(O)
	goto aw
ax:
	eq = bg
	u = b + 192
	aT = 0
bB:
	fl = *(*float64)(unsafe.Add(a, uint32(u-24)))
	fm = *(*float64)(unsafe.Add(a, uint32(u-16)))
	fn = *(*float64)(unsafe.Add(a, uint32(u-8)))
	fo = *(*float64)(unsafe.Add(a, uint32(u)))
	bh = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eq, fl), fm), fn), fo)
	c9 = aT + 4
	if e&2147483644 != c9 {
		eq = bh
		u = u + 32
		aT = c9
		goto bB
	}
	if c8 == 0 {
		ao = bh
		goto p
	}
	er = bh
	da = aT + 5
	goto ay
aA:
	eu = base.F64_neg(ao)
	goto aB
aC:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ev)
	fq = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fq)
	i = 0 - dd
	goto a
}
