//go:build !arm64 && !amd64

package p51

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p50"
	"math"
	"unsafe"
)

func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c7, b, at, be, c8, c9, au, da, bf, db, dc, dd, bg, de, bh, C int32
	var df, dg, dh, di, dj, dk, bi, dl, av, dm, dn, do, bj, dp, bk, dq int32
	var dr, e, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, bl, bm, dK, dL, bn, dM, dN, bo, aw, dO, bp, bq int32
	var dP, br, dQ, dR, dS, Z, ax, bs, bt, aa, ab, dT, u, dU, dV, dW int32
	var bu, ay, D, K, dX, dY, bv, dZ, az, d0, d1, d2, aA, d3, d4, v int32
	var d5, L, d6, d7, d8, bw, aB, bx, d9, by, bz, aC, bA, bB, g, ea int32
	var eb, aD, bC, w, f, ec, N, aE, ed, aF, E, ee, bD, ef, eg, eh int32
	var ei, O, F, ej, ek, el, bE, aG, bF, em, aH, bG, bH, bI, en, eo int32
	var ep, bJ, bK, aI, eq, er, es, et, eu, ev, ew, ex, ey, ez, bL, eA int32
	var aJ, eB, bM, x, eC, bN, aK, bO, bP, aL, eD, eE, eF, bQ, eG, eH int32
	var eI, eJ, bR, eK, eL, eM, eN, ac, bS, eO, aM, bT, eP, eQ, eR, eS int32
	var bU, eT, bV, ad, eU, aN, eV, eW, aO, eX, eY, eZ, e0, e1, e2, aP int32
	var k, e3, aQ, G, l, aR, bW, bX, e4, aS, e5, e6, e7, e8, ae, bY int32
	var e9, aT, af, aU, bZ, ag, b0, h, fa, b1, fb, P, b2, fc, aV, b3 int32
	var H, b4, b5, aW, Q, b6, d, R, I, ah, aX, b7, b8, aY, n, b9 int32
	var fd, fe, aZ, o, ai, ff, ca, fg, fh, fi, fj, cb, cc, cd, ce, a0 int32
	var fk, cf, p, a1, aj, ak, a2, fl, fm, fn, cg, ch, a3, ci, fo, fp int32
	var fq, cj, ck, a4, fr, cl, J, a5, fs, ft, S, a6, cm, cn, a7, co int32
	var al, cp, a8, fu, fv, fw, T, fx, fy, fz, y, fA, fB, fC, fD, fE int32
	var cq, fF, cr, fG, z, A, fH, cs, fI, j, ct, fJ, fK, fL, fM, fN int32
	var fO, fP, cu, B, fQ, U, cv, cw, am, cx, an, fR, fS, fT, fU, ao int32
	var cy, cz, fV, a9, i, fW, V, fX, fY, W, ba, fZ, bb, ap, f0, f1 int32
	var cA, aq, f2, f3, cB, cC, q, cD, f4, cE, f5, bc, f6, c, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, bd, r, cF, cG, cH, cI, cJ, cK, cL, X int64
	var cM, Y, gf, cN, cO, gg, gh, gi, gj, cP, s, cQ, cR, cS, cT, cU int64
	var cV, cW, ar, gk, gl, gm, gn, cX, t, cY, cZ, c0, c1, c2, c3, c4 int64
	var as, c5, c6 int64
	_, _, _, _, _, _ = c8, dn, dq, dM, dX, f7
	c7 = m.G0
	b = c7 - 272
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if at != 0 {
		goto y
	}
z:
	au = 0
	base.MemoryFill(m, b+112, au, int32(144))
	base.MemoryFill(m, l0+8, au, int32(376))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	if da == 25493472 {
		goto A
	}
	dn = Fn9253(m, l1, 0, 2)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(bj)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dp
	bk = 0
	dq = Fn9253(m, bj, bk, bk)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
k:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = e
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = Fn9499(m, ds)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dt
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = Fn9499(m, dv)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = dw
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	dz = Fn9499(m, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dz
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	dC = Fn9499(m, dB)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = dC
	dE = *(*int32)(unsafe.Add(a, _consts[4]))
	dF = Fn9499(m, dE)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = dF
	dH = *(*int32)(unsafe.Add(a, _consts[5]))
	dI = Fn9499(m, dH)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bm) <= 1 {
		goto B
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = 0
	dM = Fn9253(m, dL, bn, bn)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = Fn9240(m, bo, b+256, 2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if 4294967293 < uint32(aw-1) {
		c = e
		goto b
	}
	if uint32(aw) <= 1 {
		goto C
	}
	br = aw
D:
	if br != 2 {
		c = e
		goto b
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if dQ != 255 {
		goto n
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	if dR != 216 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	if dS != 0 {
		goto d
	}
	Z = 1
	ax = 291
E:
	if Z != 0 {
		goto F
	}
	bs = Z
G:
	if ax == 254 {
		goto H
	}
	bt = Z
I:
	aa = bt
	ab = ax
o:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn9246(m, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if u == -1 {
		goto J
	}
	dW = base.B2i32(u != 255)
	if u != 255 {
		goto K
	}
	bu = 291
L:
	ay = base.B2i32(ab == 254) & base.B2i32(0 < aa)
	if ay != 0 {
		goto M
	}
	D = ab
N:
	K = aa - ay&dW
	if ay != 0 {
		aa = K
		ab = D
		goto o
	}
	if u == 255 {
		aa = K
		ab = D
		goto o
	}
	dX = base.B2i32(D != 254)
	if D != 254 {
		goto p
	}
	if K != 0 {
		goto p
	}
	Fn1691(m, 8695600, l0, 8, 8661736, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)+104))
	az = Fn9246(m, bv)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if az == -1 {
		goto O
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = Fn9246(m, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if aA == -1 {
		goto P
	}
	v = aA | az<<8
	if uint32(v) <= 1 {
		goto Q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if L != d6 {
		goto R
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bw = 1
	if L != 0 {
		goto S
	}
	aB = bw
T:
	bx = Fn9495(m, d8, aB, 12, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = bx
	by = bx
U:
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = L + bz
	aC = 0
	bA = L * 12
	bB = by + bA
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(bB))) = 65535
	g = Fn9493(m, v, bz, aC)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aD = eb + bA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aD))) = u
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = v
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aA)
	bC = 2
	w = g + bC
	f = v - bC
	if f == 0 {
		E = aC
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 0
V:
	aE = Fn9240(m, ec, N+w, f-N)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	switch aE + 1 {
	case 0:
		E = aE
		goto l
	case 1:
		goto W
	default:
	}
	aF = N + aE
	if uint32(aF) < uint32(f) {
		N = aF
		goto V
	}
	E = aF
l:
	if E != f {
		goto X
	}
	switch u - 192 {
	case 0, 1, 2, 3, 5, 6, 7, 9, 10, 11, 13, 14, 15:
		goto Y
	default:
	case 25:
		goto Z
	case 26:
		goto aa
	case 33:
		goto ab
	case 44:
		goto ac
	case 62:
		goto ad
	}
e:
	eJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if eJ == 0 {
		Z = K
		ax = u
		goto E
	}
d:
	bc = 0
	Fn1691(m, bc, l0, 2, 8834321, bc)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	c = bc
b:
	if at != 0 {
		goto ae
	}
r:
	m.G0 = b + 272
	return c
y:
	be = 0
	c8 = Fn9253(m, l1, be, be)
	a = m.M
	c9 = m.ExcPending
	if c9 == 0 {
		goto z
	}
a:
	return 0
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if bf == 0 {
		goto k
	}
	db = Fn12073(m, bf, b+112)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db < 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dd&61440 == 32768 {
		goto af
	}
	av = 0
	Fn1691(m, av, l0, 2, 8834250, av)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = av
	goto b
af:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	de = Fn28022(m, bg)
	a = m.M
	bh = 0
	C = Fn7859(m, bg, de, bh, bh)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dh = Fn9500(m, C+16, dg)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if dj&64 != 0 {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	bi = dk - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto s
	}
	Fn9443(m, C)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
s:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(ga)
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	Fn1691(m, 0, l0, 2, 9229518, b)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	c = e
	goto b
C:
	bp = 1
	bq = Fn9240(m, bo, b+256|bp, bp)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if 4294967293 < uint32(bq-1) {
		c = e
		goto b
	}
	br = bq + 1
	goto D
n:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(eM) < 8 {
		c = e
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 0
ag:
	bS = Fn9240(m, eN, ac+(b+256|2), 6-ac)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if 4294967293 < uint32(bS-1) {
		c = e
		goto b
	}
	aM = ac + bS
	if uint32(aM) < 6 {
		ac = aM
		goto ag
	}
	if aM != 6 {
		c = e
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bT != 704662861 {
		goto ah
	}
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bV
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = eU | ad
	aN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eV = Fn1699(m, l0, int32(uint32((aN^base.I32_rotr(aN, int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(aN, ad), 3)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		c = bV
		goto b
	}
	aO = 0
	Fn1691(m, aO, l0, 2, 8834357, aO)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	c = aO
	goto b
Z:
	bR = 0
	Fn1691(m, bR, l0, 2, 9289439, bR)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if eL&-3 == 0 {
		goto d
	}
	c = 1
	goto b
F:
	bs = 2
	goto G
H:
	bt = bs
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8904503
	Fn1691(m, 0, l0, 2, 8580673, b+16)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto d
K:
	bu = 254
	goto L
M:
	D = bu
	goto N
p:
	if D != 254 {
		goto q
	}
	if K == 0 {
		goto q
	}
	c = 1
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8904503
	Fn1691(m, 0, l0, 2, 8580673, b+32)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8904503
	Fn1691(m, 0, l0, 2, 8580673, b+48)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8904503
	Fn1691(m, 0, l0, 2, 8580673, b - -64)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto d
R:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	by = d7
	goto U
S:
	aB = L << (uint(bw) % 32)
	goto T
W:
	E = N
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	Fn1691(m, 0, l0, 2, 9229392, b+96)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto d
Y:
	if uint32(f) < 6 {
		goto d
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	bQ = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eE | eF<<(uint(bQ)%32)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eG | eH<<(uint(bQ)%32)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if eI == 3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto e
ac:
	bM = Fn28008(m, w, 0, f)
	a = m.M
	if bM != 0 {
		goto aj
	}
	x = f
ak:
	if x == 0 {
		goto e
	}
	Fn1694(m, l0, 11, 8400814, -1, 2, x, w, x)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if uint32(v) <= uint32(x+3) {
		goto e
	}
	bN = -1
	aK = x + w + 1
	bO = f + (x ^ bN)
	bP = Fn28008(m, aK, 0, bO)
	a = m.M
	if bP != 0 {
		goto al
	}
	aL = bO
am:
	Fn1694(m, l0, 11, 8640213, bN, 2, aL, aK, aL)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto e
ab:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+176)))
	if ex&8 != 0 {
		goto e
	}
	if 9 <= uint32(v) {
		goto an
	}
ao:
	bL = 0
	Fn1691(m, bL, l0, 2, 8868385, bL)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto e
ad:
	Fn1694(m, l0, 5, 8466347, -2, 2, f, w, f)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto e
aa:
	bD = 1
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if ef == 0 {
		c = bD
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+104))
	O = eg - ei
	F = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if F != ej {
		goto ap
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bE = 1
	if F != 0 {
		goto aq
	}
	aG = bE
ar:
	bF = Fn9495(m, el, aG, 12, 0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = bF
	aH = bF
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = F + 1
	bG = 0
	bH = F * 12
	bI = aH + bH
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(bI))) = 65535
	if O != 0 {
		goto at
	}
	bJ = bG
	bK = aH
au:
	aI = bK + bH
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aI))) = 291
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = O
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	es = *(*int32)(unsafe.Add(a, uint32(er+F*12)+8))
	et = Fn1697(m, eq, es, O)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == O {
		c = bD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8933772
	Fn1691(m, 0, l0, 2, 8580673, b+80)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto d
ap:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aH = ek
	goto as
aq:
	aG = F << (uint(bE) % 32)
	goto ar
at:
	en = Fn9493(m, O, 1, 0)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bJ = en
	bK = ep
	goto au
av:
	aJ = 8
	Fn1698(m, l0, g+aJ, v-aJ, dZ+aJ)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto e
an:
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	if ey|(ez^1718188101) == 0 {
		goto av
	}
	goto ao
aj:
	x = bM - w
	goto ak
al:
	aL = bP - aK
	goto am
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	goto e
aw:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(eY) < 17 {
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eZ != 1887007846 {
		goto i
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e1 = Fn1697(m, e0, b+256|8, 4)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 != 4 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aP == 828795245 {
		goto t
	}
	if aP == 2020173160 {
		goto t
	}
	if aP != 1667851624 {
		goto i
	}
t:
	k = 0
	e3 = m.G0
	aQ = 16
	G = e3 - aQ
	m.G0 = G
	l = b + 256
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = 8
	bX = int32(uint32((aR^base.I32_rotr(aR, aQ))&-16711936)>>(uint(bW)%32)) ^ base.I32_rotr(aR, bW)
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e4-aQ) <= uint32(bX) {
		j = k
		goto f
	}
	aS = bX
ax:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e6 = Fn9253(m, e5, aS, 0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 < 0 {
		j = k
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = 0
ay:
	bY = Fn9240(m, e8, ae+l, 16-ae)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if 4294967293 < uint32(bY-1) {
		j = k
		goto f
	}
	aT = ae + bY
	if uint32(aT) < 16 {
		ae = aT
		goto ay
	}
	if aT != 16 {
		j = k
		goto f
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(l))))
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bd = gb | (gc<<16 | gd<<24 | ge<<8)
	if bd == 1 {
		goto az
	}
	af = 8
	X = bd
aA:
	cM = base.I64_extend_i32_u(af)
	if uint64(X) < uint64(cM) {
		j = k
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = 8
	if int32(uint32((aU^base.I32_rotr(aU, int32(16)))&-16711936)>>(uint(bZ)%32))^base.I32_rotr(aU, bZ) == 1835365473 {
		goto aB
	}
	c6 = X + base.I64_extend_i32_u(aS)
	if uint64(c6) < uint64(X) {
		j = k
		goto f
	}
	cs = base.I32_wrap_i64(c6)
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(cs) < uint32(fI-16) {
		aS = cs
		goto ax
	}
	j = k
f:
	m.G0 = G + 16
	if j != 0 {
		goto aC
	}
	ct = 0
	Fn1691(m, ct, l0, 2, 8834339, ct)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	c = e
	goto b
ah:
	if bT != 2771273 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = eP | 8
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eR = Fn1699(m, l0, eQ, 3)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto aD
	}
	bU = 0
	Fn1691(m, bU, l0, 2, 8834357, bU)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	c = e
	goto b
aD:
	c = 1
	goto b
i:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(fK) < 16 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fL != 1179011410 {
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)))
	fN = Fn1697(m, fM, b+256|8, 4)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if fN != 4 {
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if fP != 1346520407 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+260))
	B = 0
	fQ = m.G0
	U = fQ - 16
	m.G0 = U
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = 8
	if uint32(cv-cw) < uint32(cu) {
		goto aE
	}
	am = cu + cw
aF:
	if uint32(am) < 20 {
		q = B
		goto g
	}
	cx = 12
	an = 20
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)))
	fS = Fn9253(m, fR, cx, 0)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS < 0 {
		q = B
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = 0
aH:
	cy = 8
	cz = Fn9240(m, fU, U+cy+ao, cy-ao)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if 4294967293 < uint32(cz-1) {
		q = B
		goto g
	}
	a9 = cz + ao
	if uint32(a9) < 8 {
		ao = a9
		goto aH
	}
	if a9 != 8 {
		q = B
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if uint32(am-an) < uint32(i) {
		q = B
		goto g
	}
	fW = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if fW == 1179211845 {
		goto aI
	}
	cB = i + an + i&1
	cC = cB + 8
	if uint32(cC) <= uint32(am) {
		cx = cB
		an = cC
		goto aG
	}
	q = B
g:
	m.G0 = U + 16
	if q != 0 {
		goto aJ
	}
	cD = 0
	Fn1691(m, cD, l0, 2, 8834261, cD)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	c = e
	goto b
az:
	r = *(*int64)(unsafe.Add(a, uint32(l)+8))
	cF = 56
	cG = 65280
	cH = 40
	cI = 16711680
	cJ = 24
	cK = 4278190080
	cL = 8
	af = 16
	X = r<<(uint(cF)%64) | r&cG<<(uint(cH)%64) | (r&cI<<(uint(cJ)%64) | r&cK<<(uint(cL)%64)) | (int64(uint64(r)>>(uint(cL)%64))&cK | int64(uint64(r)>>(uint(cJ)%64))&cI | (int64(uint64(r)>>(uint(cH)%64))&cG | int64(uint64(r)>>(uint(cF)%64))))
	goto aA
aB:
	Y = X - cM
	if uint64(Y) < 36 {
		j = k
		goto f
	}
	gf = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	if uint64(gf) < uint64(Y) {
		j = k
		goto f
	}
	ag = 16 - af
	b0 = base.I32_wrap_i64(Y)
	h = Fn9490(m, b0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if bd == 1 {
		goto u
	}
	if ag == 0 {
		goto u
	}
	base.MemoryCopy(m, h, af+l, ag)
u:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	cN = Y - base.I64_extend_i32_u(ag)
	b1 = base.I32_wrap_i64(cN)
	fb = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = 0
aK:
	b2 = Fn9240(m, fb, P+(ag+h), b1-P)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	switch b2 + 1 {
	case 0:
		goto aL
	case 1:
		b3 = P
		goto aM
	default:
	}
	aV = P + b2
	if uint32(aV) < uint32(b1) {
		P = aV
		goto aK
	}
	b3 = aV
aM:
	cO = base.I64_extend_i32_s(b3)
aN:
	H = 0
	if cN != cO {
		z = h
		A = H
		goto h
	}
	b4 = G + 8
	b5 = h + 4
	aW = h + b0
	Q = aW - 16
	if uint32(Q) <= uint32(b5) {
		goto c
	}
	b6 = aW - 20
	d = b5
	R = -1
aO:
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	gh = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cP = gg | (gh<<16 | gi<<24 | gj<<8)
	if cP == 1 {
		goto aP
	}
	I = 8
	ar = cP
aQ:
	if uint64(ar) < uint64(base.I64_extend_i32_u(I)) {
		goto c
	}
	ah = aW - d
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = 8
	b8 = int32(uint32((aX^base.I32_rotr(aX, int32(16)))&-16711936)>>(uint(b7)%32)) ^ base.I32_rotr(aX, b7)
	if b8 != 1768517222 {
		goto aR
	}
	aZ = I | 4
	if uint32(ah) < uint32(aZ) {
		goto c
	}
	o = d + aZ
	ai = ah - aZ
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(I+d))))
	if uint32(ff) <= 1 {
		goto aS
	}
	if uint32(ai) < 4 {
		goto c
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	cb = 4
	cc = o + 3
	cd = ai - cb
	ce = fh<<16 | fi<<24 | fj<<8
	a0 = o + cb
aT:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	cf = ce | fk
	if cf <= 0 {
		goto m
	}
	if uint32(b6) <= uint32(a0) {
		goto m
	}
	p = a0
	a1 = 1
	aj = cd
aU:
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(p))))
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	cX = gk | (gl<<16 | gm<<24 | gn<<8)
	if cX == 1 {
		goto aV
	}
	ak = 8
	as = cX
aW:
	if uint64(as) < uint64(base.I64_extend_i32_u(ak)) {
		goto c
	}
	if uint32(aj) < uint32(ak+12) {
		goto c
	}
	a2 = p + ak
	fl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if fl == 1718188101 {
		goto aX
	}
	if uint64(base.I64_extend_i32_u(aj)) < uint64(as) {
		goto c
	}
	if cf <= a1 {
		goto m
	}
	cg = base.I32_wrap_i64(as)
	ch = p + cg
	if uint32(ch) < uint32(b6) {
		p = ch
		a1 = a1 + 1
		aj = aj - cg
		goto aU
	}
m:
	if R < 0 {
		goto c
	}
	a3 = R
v:
	if uint64(base.I64_extend_i32_s(Q-d)) <= uint64(ar) {
		goto c
	}
	ci = d + base.I32_wrap_i64(ar)
	if uint32(ci) < uint32(Q) {
		d = ci
		R = a3
		goto aO
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uint32(al) < 2 {
		z = h
		A = H
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(cp) <= uint32(al) {
		z = h
		A = H
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cp-al) < uint32(a8) {
		z = h
		A = H
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)))
	fv = Fn9253(m, fu, a8+2, 0)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv < 0 {
		z = h
		A = H
		goto h
	}
	T = al - 2
	c5 = base.I64_extend_i32_u(T)
	if uint64(Y) < uint64(c5) {
		goto aY
	}
	y = h
aZ:
	fA = *(*int32)(unsafe.Add(a, uint32(l0)))
	fB = Fn1697(m, fA, y, T)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if base.I64_extend_i32_s(fB) != c5 {
		z = y
		A = H
		goto h
	}
	if 9 <= uint32(T) {
		goto a0
	}
a1:
	cq = 0
	Fn1691(m, cq, l0, 2, 8868385, cq)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
a2:
	z = y
	A = 1
h:
	Fn9443(m, z)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	j = A
	goto f
aL:
	cO = -1
	goto aN
w:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	cl = cj | fr
	if cl <= 0 {
		goto c
	}
	if uint32(Q) <= uint32(a4) {
		goto c
	}
	J = a4
	a5 = 1
a3:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if R == fs|ft<<8 {
		goto a4
	}
	if cl <= a5 {
		goto c
	}
	co = J + 16
	if uint32(co) < uint32(Q) {
		J = co
		a5 = a5 + 1
		goto a3
	}
	goto c
a5:
	if uint32(b9) < 4 {
		goto c
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	cj = fo<<16 | fp<<24 | fq<<8
	ck = n + 3
	a4 = n + 4
	goto w
aP:
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cQ = 56
	cR = 65280
	cS = 40
	cT = 16711680
	cU = 24
	cV = 4278190080
	cW = 8
	I = 16
	ar = s<<(uint(cQ)%64) | s&cR<<(uint(cS)%64) | (s&cT<<(uint(cU)%64) | s&cV<<(uint(cW)%64)) | (int64(uint64(s)>>(uint(cW)%64))&cV | int64(uint64(s)>>(uint(cU)%64))&cT | (int64(uint64(s)>>(uint(cS)%64))&cR | int64(uint64(s)>>(uint(cQ)%64))))
	goto aQ
aR:
	if b8 != 1768714083 {
		a3 = R
		goto v
	}
	aY = I | 6
	if uint32(ah) < uint32(aY) {
		goto c
	}
	n = aY + d
	b9 = ah - aY
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(I+d))))
	if 1 < uint32(fd) {
		goto a5
	}
	if uint32(b9) < 2 {
		goto c
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cj = fe << 8
	ck = n + 1
	a4 = n + 2
	goto w
aS:
	if uint32(ai) < 2 {
		goto c
	}
	ca = 2
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cc = o + 1
	cd = ai - ca
	ce = fg << 8
	a0 = o + ca
	goto aT
aV:
	t = *(*int64)(unsafe.Add(a, uint32(p)+8))
	cY = 56
	cZ = 65280
	c0 = 40
	c1 = 16711680
	c2 = 24
	c3 = 4278190080
	c4 = 8
	ak = 16
	as = t<<(uint(cY)%64) | t&cZ<<(uint(c0)%64) | (t&c1<<(uint(c2)%64) | t&c3<<(uint(c4)%64)) | (int64(uint64(t)>>(uint(c4)%64))&c3 | int64(uint64(t)>>(uint(c2)%64))&c1 | (int64(uint64(t)>>(uint(c0)%64))&cZ | int64(uint64(t)>>(uint(cY)%64))))
	goto aW
aX:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+5)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	a3 = fm | fn<<8
	goto v
a4:
	S = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(J+S)))
	cm = 16
	cn = -16711936
	*(*int32)(unsafe.Add(a, uint32(b4))) = int32(uint32((a6^base.I32_rotr(a6, cm))&cn)>>(uint(S)%32)) ^ base.I32_rotr(a6, S)
	a7 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = int32(uint32((a7^base.I32_rotr(a7, cm))&cn)>>(uint(S)%32)) ^ base.I32_rotr(a7, S)
	goto c
aY:
	Fn9443(m, h)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = Fn9490(m, T)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	y = fy
	goto aZ
a6:
	cr = 8
	Fn1698(m, l0, y+cr, T-cr, a8+10)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto a2
a0:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(y+6))))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+2))
	if fD|(fE^1718188101) == 0 {
		goto a6
	}
	goto a1
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 20
	c = 1
	goto b
j:
	cE = 0
	Fn1691(m, cE, l0, 2, 8902567, cE)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	c = e
	goto b
aE:
	am = cv
	goto aF
aI:
	if uint32(i) < 8 {
		q = B
		goto g
	}
	V = Fn9490(m, i)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 0
a7:
	ba = Fn9240(m, fY, W+V, i-W)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	switch ba + 1 {
	case 0:
		goto a8
	case 1:
		ap = W
		goto x
	default:
	}
	bb = W + ba
	if uint32(bb) < uint32(i) {
		W = bb
		goto a7
	}
	ap = bb
x:
	if ap == i {
		goto a9
	}
ba:
	Fn9443(m, V)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	q = base.B2i32(ap == i)
	goto g
a8:
	ap = ba
	goto x
a9:
	if 14 <= uint32(i) {
		goto bb
	}
	aq = 0
bc:
	Fn1698(m, l0, aq+V, i-aq, aq+an)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto ba
bb:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(V+4))))
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f0|(f1^1718188101) != 0 {
		goto bd
	}
	cA = 6
be:
	aq = cA
	goto bc
bd:
	cA = 0
	goto be
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	c = 1
	goto b
ae:
	f7 = Fn9253(m, l1, at, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, bq, c, br, aC, bs, p, bt, q, f, bu, bv, r, bw, aD, bx int32
	var E, F, aE, aF, aG, s, aH, t, aI, by, G, bz, k, aJ, aK, u int32
	var h, bA, aL, bB, H, I, aM, aN, aO, v, aP, w, aQ, bC, bD, aR int32
	var bE, bF, bG, x, J, bH, bI, bJ, bK, aS, bL, bM, bN, bO, bP, bQ int32
	var K, bR, bS, bT, bU, aT, bV, L, bW, bX, aU, bY, bZ, N, O, b0 int32
	var aV, b1, b2, aW, b3, b4, l, aX, b5, y, b6, b7, aY, b8, b9, g int32
	var n, o, ca, aZ, cb, cc, cd, ce, cf, a0, cg, b, d, e, a1, P int32
	var i, Q, R, ch, a2, S, T, U, V, W, X, Y, z, ci, cj, ck int32
	var a3, a4, a5, a6, cl, a7, a8, Z, j, aa, ab, cm, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, cn, co, cp, a9, ba, bb, bc, bd, cq, be int32
	var am, cr, an, bf, bg, A, ao, ap, B, bh, cs, ct, cu, cv, C, bi int32
	var cw, aq, bj, bk, bl, ar, cx, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, cy, cz, cA, bm, bn, bo, bp, cB int32
	D = 0
	bq = m.G0
	c = bq - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	br = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if br != 6 {
		goto o
	}
	q = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bu == 8 {
		goto p
	}
	G = f
q:
	if G != 0 {
		goto r
	}
	Fn9530(m, 9, 1, 0, 18, q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
o:
	aC = 6
	Fn9529(m, aC, aC)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	p = 0
	Fn9530(m, 1, p, p, p, p)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		goto c
	}
a:
	return
j:
	K = l0 + 96
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bR == 4 {
		goto s
	}
	bT = Fn9553(m, K, c+8, 4)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto k
	}
	aT = 0
	Fn9530(m, 9, 4, aT, aT, K)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
t:
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	Fn9530(m, 7, 2, bP+16, 0, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto c
r:
	bM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn9530(m, 3, 1, bM+16, 0, q)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
g:
	k = l0 - -64
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aJ == 8 {
		goto u
	}
	aR = aJ
v:
	if aR&255 == 4 {
		goto w
	}
	bF = Fn9553(m, k, c, 2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto t
	}
x:
	x = 0
l:
	J = l0 + 80
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bH == 4 {
		goto y
	}
	bJ = Fn9553(m, J, c+12, 3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto j
	}
	aS = 0
	Fn9530(m, 9, 3, aS, aS, J)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto c
p:
	if f == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if r == f {
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bw&1 != 0 {
		goto z
	}
	aG = r
A:
	s = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aH = base.B2i32(s == f)
	if s == f {
		t = aH
		goto h
	}
	if s != 0 {
		aG = s
		goto A
	}
	t = aH
h:
	aI = t
B:
	if aI != 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	G = by
	goto q
z:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if aD == 0 {
		goto C
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+288))
	E = bx
	F = aD - 1
D:
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = base.B2i32(aE == f)
	if aE == f {
		t = aF
		goto h
	}
	if F != 0 {
		E = E + 4
		F = F - 1
		goto D
	}
	t = aF
	goto h
C:
	aI = 0
	goto B
u:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	if u == h {
		x = aK
		goto l
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bA&1 != 0 {
		goto E
	}
	aO = u
F:
	v = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	aP = base.B2i32(v == h)
	if v == h {
		w = aP
		goto i
	}
	if v != 0 {
		aO = v
		goto F
	}
	w = aP
i:
	aQ = w
G:
	if aQ != 0 {
		goto H
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	aR = bD
	goto v
E:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if aL == 0 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+288))
	H = bB
	I = aL - 1
J:
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	aN = base.B2i32(aM == h)
	if aM == h {
		w = aN
		goto i
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto J
	}
	w = aN
	goto i
I:
	aQ = 0
	goto G
H:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	x = bC
	goto l
w:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	goto x
y:
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bI
	goto j
k:
	L = l0 + 112
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bW == 6 {
		goto K
	}
	aU = Fn9547(m, L, 5)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aU != 0 {
		N = aU
		goto m
	}
	Fn9530(m, 9, 5, 0, 4, L)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
s:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	goto k
m:
	O = l0 + 128
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if b0 == 4 {
		goto L
	}
	b1 = Fn9553(m, O, c+4, 6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = b4
N:
	aX = N + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	y = *(*int32)(unsafe.Add(a, uint32(b5-8)))
	if uint32(l2) <= 1 {
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aY = Fn9500(m, aX, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn28022(m, aY)
	a = m.M
	g = D
	n = aY
	o = b9
P:
	if x != 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aZ - 1 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	default:
	}
	if aZ <= 0 {
		goto W
	}
	a0 = 24667652
X:
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	b = cg
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l2 - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g < ar {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if cx+ar <= g {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = as + e
	if base.B2i32(e < 0)^base.B2i32(at < as) != 0 {
		goto ab
	}
	au = at
ac:
	if au <= e {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = av + d
	if base.B2i32(d < 0)^base.B2i32(aw < av) != 0 {
		goto ad
	}
	ax = aw
ae:
	if ax <= d {
		goto b
	}
	ay = e
	az = 0
af:
	aA = (g - ar) * (as * av)
	aB = d
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cy+az*cz+aA))))
	if cA != 0 {
		goto ah
	}
ai:
	bm = 1
	bn = aB + bm
	if ax != bn {
		aA = aA + bm
		aB = bn
		goto ag
	}
	bo = 1
	bp = az + bo
	if bp != au-e {
		ay = ay + bo
		az = bp
		goto af
	}
b:
	if n == 0 {
		goto aj
	}
n:
	Fn9443(m, n)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
K:
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bX
	goto m
L:
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	l = aV
	goto N
M:
	aW = 0
	Fn9530(m, 9, 6, aW, aW, O)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto c
O:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	g = b6
	n = D
	o = 0
	goto P
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(x-8)))
	b = ca
	goto d
V:
	cf = *(*int32)(unsafe.Add(a, _consts[9]))
	b = cf
	goto d
U:
	ce = *(*int32)(unsafe.Add(a, _consts[10]))
	b = ce
	goto d
T:
	cd = *(*int32)(unsafe.Add(a, _consts[11]))
	b = cd
	goto d
S:
	cc = *(*int32)(unsafe.Add(a, _consts[12]))
	b = cc
	goto d
R:
	cb = *(*int32)(unsafe.Add(a, _consts[13]))
	b = cb
	goto d
W:
	a0 = 24754052
	goto X
Y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g < am {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if cr+am <= g {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an <= 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bg = an
	A = bf
	ao = 0
	ap = e
ak:
	if 0 < A {
		goto al
	}
	aq = bg
	bj = A
am:
	bk = 1
	bl = ap - bk
	if e-aq < bl {
		bg = aq
		A = bj
		ao = ao + bk
		ap = bl
		goto ak
	}
	goto b
Z:
	if o == 0 {
		goto b
	}
	a8 = o
	Z = n
	j = d
an:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa < ab {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	if cm+ab <= aa {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = ac + e
	if base.B2i32(e < 0)^base.B2i32(ad < ac) != 0 {
		goto ao
	}
	ae = ad
ap:
	if ae <= e {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = af + j
	if base.B2i32(j < 0)^base.B2i32(ag < af) != 0 {
		goto aq
	}
	ah = ag
ar:
	if ah <= j {
		goto e
	}
	ai = e
	aj = 0
as:
	ak = (aa - ab) * (ac * af)
	al = j
at:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(cn+aj*co+ak))))
	if cp != 0 {
		goto au
	}
av:
	a9 = 1
	ba = al + a9
	if ah != ba {
		ak = ak + a9
		al = ba
		goto at
	}
	bb = 1
	bc = aj + bb
	if bc != ae-e {
		ai = ai + bb
		aj = bc
		goto as
	}
e:
	bd = 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = a8 - bd
	if be != 0 {
		a8 = be
		Z = Z + bd
		j = cq + j
		goto an
	}
	goto n
aa:
	if o == 0 {
		goto b
	}
	a1 = o
	P = n
	i = e
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if R < Q {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if ch+Q <= R {
		goto f
	}
	a2 = -2147483648
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i < S|a2 {
		goto ax
	}
	T = i - S
ay:
	if i <= T {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = U + d
	if base.B2i32(d < 0)^base.B2i32(V < U) != 0 {
		goto az
	}
	W = V
aA:
	if W <= d {
		goto f
	}
	X = i
	Y = 0
aB:
	z = 0
aC:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ci+(R-Q)*(S*U)+cj*z+Y))))
	if ck != 0 {
		goto aD
	}
aE:
	a3 = z + 1
	if W-d != a3 {
		z = a3
		goto aC
	}
	a4 = 1
	a5 = X - a4
	if T < a5 {
		X = a5
		Y = Y + a4
		goto aB
	}
f:
	a6 = 1
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = a1 - a6
	if a7 != 0 {
		a1 = a7
		P = P + a6
		i = i - cl
		goto aw
	}
	goto n
ax:
	T = a2
	goto ay
az:
	W = V>>31 ^ -2147483648
	goto aA
aD:
	Fn2120(m, y, d+z, X, l)
	a = m.M
	goto aE
ao:
	ae = ad>>31 ^ -2147483648
	goto ap
aq:
	ah = ag>>31 ^ -2147483648
	goto ar
au:
	Fn2120(m, y, al, ai, l)
	a = m.M
	goto av
al:
	B = 0
	bh = A
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(cs+bf*(g-am)*an+ct*B+ao))))
	if cu != 0 {
		goto aG
	}
	C = bh
aH:
	bi = B + 1
	if d+bi < C+d {
		B = bi
		bh = C
		goto aF
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = cw
	bj = C
	goto am
aG:
	Fn2120(m, y, B+d, ap, l)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = cv
	goto aH
ab:
	au = at>>31 ^ -2147483648
	goto ac
ad:
	ax = aw>>31 ^ -2147483648
	goto ae
ah:
	Fn2120(m, y, aB, ay, l)
	a = m.M
	goto ai
}
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b6, b, b7, d, q, b8, T, W, e, b9, r, ca, cb, cc, cd, ce int32
	var X, cf, Y, cg, ch, ci, Z, cj, aa, ck, cl, h, cm, cn, co, cp int32
	var cq, cr, cs, ab, ct, ac, cu, cv, cw, ad, cx, ae, cy, cz, U, cA int32
	var cB, V, af, cC, cD, J, K, ag, cE, cF, ah, ai, aj, L, cG, ak int32
	var cH, al, cI, cJ, cK, am, cL, an, cM, cN, i, cO, cP, j, cQ, cR int32
	var cS, cT, s, cU, ao, ap, cV, cW, cX, cY, aq, cZ, ar, c0, c1, c2 int32
	var c3, as, c4, at, c5, c6, c7, au, c8, av, c9, da, c, db, aw, N int32
	var dc, dd, de, ax, t, u, df, ay, az, dg, aA, dh, aB, di, dj, dk int32
	var dl, dm, aC, dn, aD, do, dp, dq, dr, aE, v, w, ds, aF, aG, dt int32
	var aH, du, aI, dv, dw, dx, dy, dz, aJ, dA, aK, dB, aL, dC, dD, aM int32
	var dE, aN, dF, dG, dH, aO, dI, aP, dJ, dK, dL, aQ, dM, aR, dN, dO int32
	var dP, dQ, k, dR, dS, dT, dU, x, dV, aS, aT, dW, O, dX, dY, y int32
	var dZ, d0, d1, d2, d3, d4, aU, d5, aV, d6, d7, d8, aW, d9, aX, ea int32
	var eb, ec, aY, ed, aZ, ee, ef, eg, a0, eh, a1, ei, ej, ek, el, a2 int32
	var em, a3, en, eo, P, a4, a5, a6, a7, l, ep, z, eq, a8, a9, er int32
	var ba, es, bb, Q, f, R, bc, bd, et, eu, ev, be, A, bf, bg, ew int32
	var S, B, C, ex, bh, ey, bi, bj, bk, bl, D, ez, eA, eB, eC, eD int32
	var eE, bm, eF, bn, eG, eH, eI, bo, eJ, bp, eK, eL, eM, bq, eN, br int32
	var eO, eP, E, bs, eQ, bt, eR, bu, eS, eT, bv, eU, F, eV, bw, bx int32
	var eW, n, eX, eY, eZ, e0, e1, e2, e3, by, e4, bz, e5, e6, e7, e8 int32
	var bA, e9, bB, fa, fb, fc, bC, fd, bD, fe, ff, o, fg, fh, fi, fj int32
	var fk, fl, fm, bE, fn, bF, fo, fp, fq, bG, fr, bH, fs, ft, fu, fv int32
	var bI, fw, bJ, fx, fy, fz, bK, fA, bL, fB, fC, fD, fE, fF, p, fG int32
	var fH, fI, fJ, G, fK, bM, bN, fL, fM, fN, fO, bO, fP, bP, fQ, fR int32
	var fS, bQ, fT, bR, fU, fV, fW, bS, fX, bT, fY, fZ, H, f0, f1, g int32
	var f2, f3, I, f4, bU, bV, f5, f6, f7, f8, bW, f9, bX, ga, gb, gc int32
	var bY, gd, bZ, ge, gf, gg, b0, gh, b1, gi, gj, gk, b2, gl, b3, gm int32
	var gn, b4, gp, gq, b5, gr int32
	var gs float64
	var gt, gu, gv int64
	_, _, _, _, _, _, _, _, _, _, _ = cc, cq, cW, dk, dx, d2, eB, e1, fk, fM, f6
	b6 = m.G0
	b = b6 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn5633(m, l2, 2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = l1&-8 + 24
	q = Fn9490(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l1
	T = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	W = q + 16
	e = base.B2i32(l1 == T)
	if e == T {
		goto M
	}
N:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+W))) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	r = Fn9464(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1162893652
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	cc = Fn10036(m, l2, b+16, b+144, 1, b+128)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ce == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = cf - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
f:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if ci == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = cj - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11804(m, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	h = Fn9464(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(cn)
	co = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(co)
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	cq = Fn10036(m, l2, b+16, b+144, 1, b+128)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cs == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ct - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, cu)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
h:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if cw == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = cx - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11804(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
i:
	U = 1
	Fn5636(m, l2, b+144, U)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if cB != 7 {
		L = U
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+144))
	af = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if af == 0 {
		L = U
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	J = cD
	K = 0
	ag = af
O:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	switch cE {
	case 0:
		ah = K
		goto j
	default:
		L = 0
	case 4:
		goto P
	}
e:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if cG == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = cH - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto k
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11804(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
k:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if cK == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cL = *(*int32)(unsafe.Add(a, uint32(am)))
	an = cL - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11804(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
l:
	if L == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5633(m, l3, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	switch cO - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	default:
	}
b:
	b5 = 0
	Fn5636(m, l3, b5, b5)
	a = m.M
	gr = m.ExcPending
	if gr == 0 {
		m.G0 = b + 160
		return
	}
a:
	return
M:
	base.MemoryCopy(m, W, l0, l1)
	goto N
V:
	L = ai
	goto e
j:
	ai = 1
	aj = ag - ai
	if aj != 0 {
		J = J + (cC<<1&8 ^ 24)
		K = ah
		ag = aj
		goto O
	}
	goto V
P:
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b+8+K<<2))) = cF
	ah = K + 1
	goto j
c:
	Fn5633(m, l2, 1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	p = Fn9464(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+19)) = uint8(fH)
	fI = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(fI)
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(fJ)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	G = Fn9490(m, d)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l1
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	bN = G + 16
	if e == bM {
		goto W
	}
X:
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+bN))) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	fM = Fn10036(m, l2, b+112, b+96, 1, b+80)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fO == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = fP - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bP != 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, fQ)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
m:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if fS == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = fT - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11804(m, fU)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
n:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if fW == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = fX - 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11804(m, fY)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
o:
	H = Fn9464(m)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+20)) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 1296388691
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	g = Fn9467(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 103079215104
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(f3)
	gt = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gu
	gv = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	I = Fn9490(m, d)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l1
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	bV = I + 16
	if e == bU {
		goto Y
	}
Z:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+bV))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	f6 = Fn10036(m, l2, b+144, b+128, 2, b+16)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if f8 == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = f9 - 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	if bX != 0 {
		goto p
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11804(m, ga)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
p:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if gc == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = gd - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		goto q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, ge)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
q:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if gg == 0 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = gh - 1
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	if b1 != 0 {
		goto r
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, gi)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
r:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if gk == 0 {
		goto s
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gl = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = gl - 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	if b3 != 0 {
		goto s
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11804(m, gm)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
s:
	b4 = 0
	Fn5636(m, l2, b4, b4)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	Fn5635(m, l0, l1, l3)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9042198
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 9126261
	fD = Fn5638(m, l0, l1, l2, l3, 1, b+16, b+144, i)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 0 {
		goto b
	}
	goto c
U:
	F = Fn9490(m, d)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l1
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	bx = F + 16
	if e == bw {
		goto aa
	}
ab:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+bx))) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	n = Fn9464(m)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+23)) = uint8(eY)
	eZ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = eZ
	e0 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(n)+19)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	e1 = Fn10036(m, l2, b+144, b+32, 1, b+16)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if e3 == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e4 = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if bz != 0 {
		goto t
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11804(m, e5)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
t:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if e7 != 7 {
		goto ac
	}
	o = Fn9464(m)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+21)) = uint8(fh)
	fi = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fi
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	fk = Fn10036(m, l3, b+128, b+112, 2, b+16)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if fm == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fn = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = fn - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	if bF != 0 {
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11804(m, fo)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
u:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if fq == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fr = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = fr - 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	if bH != 0 {
		goto v
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, fs)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
v:
	Fn5639(m, l0, l1, l3, i)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if fv == 0 {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = fw - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, fx)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
w:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fz == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = fA - 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	if bL != 0 {
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, fB)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	goto c
T:
	k = Fn9464(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+22)) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dT
	dU = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	x = Fn9490(m, d)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l1
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aT = x + 16
	if e == aS {
		goto ad
	}
ae:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+aT))) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	O = Fn9464(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = 48
	*(*uint16)(unsafe.Add(a, uint32(O)+16)) = uint16(dY)
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(O))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	y = Fn9464(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(d0)
	d1 = 12589
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(d1)
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	d2 = Fn10036(m, l2, b+144, b+112, 4, b+16)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if d4 == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = d5 - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aV != 0 {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11804(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
x:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if d8 == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d9 - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11804(m, ea)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
y:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ec == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = ed - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto z
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
z:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if eg == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = eh - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
A:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ek != 7 {
		goto af
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	a5 = 1
	a6 = a4 << (uint(a5) % 32)
	a7 = a6 | a5
	l = Fn9498(m, a7, 16)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	z = Fn9490(m, d)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l1
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a8
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	a9 = z + 16
	if e == a8 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+a9))) = uint8(er)
	ba = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ba != 0 {
		goto ai
	}
aj:
	D = Fn9464(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(eA)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1145323866
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	eB = Fn10036(m, l3, b+128, b+96, a7, l)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn5639(m, l0, l1, l3, i)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if eE == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = eF - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11804(m, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
B:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if eI == 0 {
		goto C
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = eJ - 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bp != 0 {
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11804(m, eK)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
C:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if eM == 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eN = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = eN - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, eO)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
D:
	if 0 <= a4 {
		goto ak
	}
al:
	Fn9443(m, l)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9092187
	dP = Fn5638(m, l0, l1, l2, l3, 3, 22817392, b+16, i)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto c
	}
	goto b
Q:
	j = Fn9464(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(cR)
	cS = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	s = Fn9490(m, d)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l1
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	ap = s + 16
	if e == ao {
		goto am
	}
an:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+ap))) = uint8(cV)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	cW = Fn10036(m, l2, b+144, b+112, 1, b+16)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if cY == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn11804(m, c0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
E:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if c2 != 6 {
		goto ao
	}
	c = Fn9464(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	N = c + 16
	if aw < i {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	v = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	w = Fn9490(m, v&-8+24)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aF = w + 16
	if v != 0 {
		goto aq
	}
ar:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(v+aF))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dt == aG {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	du = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = du - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
F:
	dx = Fn10036(m, l3, b+128, b+112, 2, b+16)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if dz == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = dA - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aL = dB
as:
	Fn11804(m, aL)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
d:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if dD == 0 {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dE = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dE - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11804(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
G:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if dH == 0 {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = dI - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, dJ)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
H:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dL == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = dM - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, dN)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto c
am:
	base.MemoryCopy(m, ap, l0, l1)
	goto an
ao:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if c3 == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto I
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
I:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if c7 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c8 = *(*int32)(unsafe.Add(a, uint32(au)))
	av = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(N))) = dd
	de = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	t = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	u = Fn9490(m, t&-8+24)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ay = u + 16
	if t != 0 {
		goto at
	}
au:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ay))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if dg == az {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = dh - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto J
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
J:
	dk = Fn10036(m, l3, b+128, b+112, 3, b+16)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if dm == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = dn - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = do
	goto as
at:
	base.MemoryCopy(m, ay, ax+16, t)
	goto au
aq:
	base.MemoryCopy(m, aF, aE+16, v)
	goto ar
ad:
	base.MemoryCopy(m, aT, l0, l1)
	goto ae
af:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if el == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	em = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = em - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn11804(m, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto b
ag:
	base.MemoryCopy(m, a9, l0, l1)
	goto ah
ai:
	es = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bb = 0
	Q = bb
	f = es
	R = 1
	bc = bb
	bd = ba
av:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if et&4 != 0 {
		goto aw
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = ev
	A = eu
	bf = Q
	bg = f + 24
ax:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ew != 0 {
		goto ay
	}
	bk = R
az:
	bl = bd - 1
	if bl != 0 {
		Q = bf
		f = bg
		R = bk
		bc = A
		bd = bl
		goto av
	}
	goto aj
aw:
	be = Q
	A = bc
	bf = Q + 1
	bg = f + 16
	goto ax
ay:
	gs = *(*float64)(unsafe.Add(a, uint32(f)))
	S = l + R<<4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(S))) = gs
	if A != 0 {
		goto aA
	}
	bi = be
	bj = 4
aB:
	*(*int32)(unsafe.Add(a, uint32(S+24))) = bj
	*(*int32)(unsafe.Add(a, uint32(S+16))) = bi
	bk = R + 2
	goto az
aA:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = Fn9490(m, B&-8+24)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	bh = C + 16
	if B != 0 {
		goto aC
	}
aD:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(B+bh))) = uint8(ey)
	bi = C
	bj = 262
	goto aB
aC:
	base.MemoryCopy(m, bh, A+16, B)
	goto aD
ak:
	E = l
	bs = a6 + 1
aE:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+9))))
	if eQ == 0 {
		goto K
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	eR = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = eR - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn11804(m, eS)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
K:
	bv = bs - 1
	if bv != 0 {
		E = E + 16
		bs = bv
		goto aE
	}
	goto al
aa:
	base.MemoryCopy(m, bx, l0, l1)
	goto ab
ac:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if e8 == 0 {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = e9 - 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		goto L
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, fa)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
L:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fc == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = fd - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, fe)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto b
W:
	base.MemoryCopy(m, bN, l0, l1)
	goto X
Y:
	base.MemoryCopy(m, bV, l0, l1)
	goto Z
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9443(m, S)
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
	p = 9076268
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
	p = 9100823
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
	Fn11872(m, 1, 8712858, b)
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
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR)&15)+uint32(_consts[33]))))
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
	ew = Fn11802(m, at, cd, base.I32_extend8_s(cg), ev, cT)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto j
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	ch = 45
	f2 = base.B2i32(ex == ch)
	a9 = ew + f2
	ci = Fn28022(m, a9)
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
	eC = Fn28014(m, a9, eB)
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
	gP = Fn28052(m, gL, gM)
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
	cb = Fn9111(m, base.I32_extend8_s(el), aS, O&1, ej, base.I32_extend8_s(em), b+13, cT, b+2076)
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
	gN = Fn28052(m, gJ, gK)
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
	ef = 9237190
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
	d2 = 23127216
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
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cP)&7)+uint32(_consts[33]))))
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
	dB = Fn11655(m, bP)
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
	Fn11874(m, 16, 9026594, 0)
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
	d2 = 23127248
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
	b7 = Fn28022(m, b6)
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
	aF = 24601556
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
	p = 9100822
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
	cf = 24601556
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
func Fn17569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, a2, a3, bd, n, be, p, b, bf, d, bg, e, bh, f, bi, bj int32
	var j, q, bk, bl, bm, bn, az, bo, r, bp, bq, br, bs, bt, s, bu int32
	var bv, bw, bx, aA, by, t, bz, bA, bB, bC, bD, u, bE, bF, bG, bH int32
	var aB, bI, v, bJ, bK, bL, bM, bN, w, bO, bP, bQ, bR, aC, bS, x int32
	var bT, bU, bV, bW, bX, y, bY, bZ, b0, b1, aD, b2, z, b3, b4, b5 int32
	var b6, b7, A, b8, b9, ca, cb, aE, cc, B, cd, ce, cf, cg, ch, C int32
	var ci, cj, ck, cl, aF, cm, D, cn, co, cp, cq, cr, E, cs, ct, cu int32
	var cv, aG, cw, F, cx, cy, cz, cA, cB, G, cC, cD, cE, cF, aH, cG int32
	var H, cH, cI, cJ, cK, cL, I, cM, cN, cO, cP, aI, cQ, J, cR, cS int32
	var cT, cU, cV, K, cW, cX, cY, cZ, aJ, c0, L, c1, c2, c3, c4, c5 int32
	var N, c6, c7, c8, c9, aK, da, O, db, dc, dd, de, df, P, dg, dh int32
	var di, dj, aL, dk, Q, dl, dm, dn, do, dp, R, dq, dr, ds, dt, aM int32
	var du, S, dv, dw, dx, dy, dz, T, dA, dB, dC, dD, a4, dE, dF, U int32
	var c, dG, g, dH, h, dI, i, dJ, dK, k, V, dL, dM, dN, dO, aN int32
	var dP, W, dQ, dR, dS, dT, dU, X, dV, dW, dX, dY, aO, dZ, Y, d0 int32
	var d1, d2, d3, d4, Z, d5, d6, d7, d8, aP, d9, aa, ea, eb, ec, ed int32
	var ee, ab, ef, eg, eh, ei, aQ, ej, ac, ek, el, em, en, eo, ad, ep int32
	var eq, er, es, aR, et, ae, eu, ev, ew, ex, ey, af, ez, eA, eB, eC int32
	var aS, eD, ag, eE, eF, eG, eH, eI, ah, eJ, eK, eL, eM, aT, eN, ai int32
	var eO, eP, eQ, eR, eS, aj, eT, eU, eV, eW, aU, eX, ak, eY, eZ, e0 int32
	var e1, e2, al, e3, e4, e5, e6, aV, e7, am, e8, e9, fa, fb, fc, an int32
	var fd, fe, ff, fg, aW, fh, ao, fi, fj, fk, fl, fm, ap, fn, fo, fp int32
	var fq, aX, fr, aq, fs, ft, fu, fv, fw, ar, fx, fy, fz, fA, aY, fB int32
	var as, fC, fD, fE, fF, fG, at, fH, fI, fJ, fK, aZ, fL, au, fM, fN int32
	var fO, fP, fQ, av, fR, fS, fT, fU, a0, fV, aw, fW, fX, fY, fZ, f0 int32
	var ax, f1, f2, f3, f4, a5, f5, a6, a1, a7, o, f6, a8, ay, l, f7 int32
	var a9, f8, ba, f9, ga, bb, gb, gc, gd, ge int32
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = 3
	a3 = base.I32_rotl(bc, a2)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = base.I32_rotl(bd, a2)
	if l2 != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = be ^ n
		b = 252
		bf = *(*int32)(unsafe.Add(a, uint32(p&b)+uint32(_consts[34])))
		d = 8
		bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[35])))
		e = 16
		bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(e)%32))&b)+uint32(_consts[36])))
		f = 24
		bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[37])))
		bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = 28
		q = base.I32_rotl(bj^n, j)
		bk = *(*int32)(unsafe.Add(a, uint32(q&b)+uint32(_consts[38])))
		bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[39])))
		bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(e)%32))&b)+uint32(_consts[40])))
		bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[41])))
		az = bf ^ bg ^ bh ^ bi ^ bk ^ bl ^ bm ^ bn ^ a3
		bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		r = az ^ bo
		bp = *(*int32)(unsafe.Add(a, uint32(r&b)+uint32(_consts[34])))
		bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[35])))
		br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(e)%32))&b)+uint32(_consts[36])))
		bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[37])))
		bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		s = base.I32_rotl(az^bt, j)
		bu = *(*int32)(unsafe.Add(a, uint32(s&b)+uint32(_consts[38])))
		bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[39])))
		bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(e)%32))&b)+uint32(_consts[40])))
		bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aA = bp ^ bq ^ br ^ bs ^ bu ^ bv ^ bw ^ bx ^ n
		by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		t = aA ^ by
		bz = *(*int32)(unsafe.Add(a, uint32(t&b)+uint32(_consts[34])))
		bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[35])))
		bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[36])))
		bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[37])))
		bD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		u = base.I32_rotl(aA^bD, j)
		bE = *(*int32)(unsafe.Add(a, uint32(u&b)+uint32(_consts[38])))
		bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[39])))
		bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[40])))
		bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aB = bz ^ bA ^ bB ^ bC ^ bE ^ bF ^ bG ^ bH ^ az
		bI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		v = aB ^ bI
		bJ = *(*int32)(unsafe.Add(a, uint32(v&b)+uint32(_consts[34])))
		bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[35])))
		bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[36])))
		bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[37])))
		bN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		w = base.I32_rotl(aB^bN, j)
		bO = *(*int32)(unsafe.Add(a, uint32(w&b)+uint32(_consts[38])))
		bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[39])))
		bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[40])))
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aC = bJ ^ bK ^ bL ^ bM ^ bO ^ bP ^ bQ ^ bR ^ aA
		bS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		x = aC ^ bS
		bT = *(*int32)(unsafe.Add(a, uint32(x&b)+uint32(_consts[34])))
		bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[35])))
		bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[36])))
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[37])))
		bX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		y = base.I32_rotl(aC^bX, j)
		bY = *(*int32)(unsafe.Add(a, uint32(y&b)+uint32(_consts[38])))
		bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[39])))
		b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[40])))
		b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aD = bT ^ bU ^ bV ^ bW ^ bY ^ bZ ^ b0 ^ b1 ^ aB
		b2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		z = aD ^ b2
		b3 = *(*int32)(unsafe.Add(a, uint32(z&b)+uint32(_consts[34])))
		b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[35])))
		b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[36])))
		b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[37])))
		b7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		A = base.I32_rotl(aD^b7, j)
		b8 = *(*int32)(unsafe.Add(a, uint32(A&b)+uint32(_consts[38])))
		b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[39])))
		ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[40])))
		cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aE = b3 ^ b4 ^ b5 ^ b6 ^ b8 ^ b9 ^ ca ^ cb ^ aC
		cc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		B = aE ^ cc
		cd = *(*int32)(unsafe.Add(a, uint32(B&b)+uint32(_consts[34])))
		ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[35])))
		cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[36])))
		cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[37])))
		ch = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		C = base.I32_rotl(aE^ch, j)
		ci = *(*int32)(unsafe.Add(a, uint32(C&b)+uint32(_consts[38])))
		cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[39])))
		ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[40])))
		cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aF = cd ^ ce ^ cf ^ cg ^ ci ^ cj ^ ck ^ cl ^ aD
		cm = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		D = aF ^ cm
		cn = *(*int32)(unsafe.Add(a, uint32(D&b)+uint32(_consts[34])))
		co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[35])))
		cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[36])))
		cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[37])))
		cr = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		E = base.I32_rotl(aF^cr, j)
		cs = *(*int32)(unsafe.Add(a, uint32(E&b)+uint32(_consts[38])))
		ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(d)%32))&b)+uint32(_consts[39])))
		cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[40])))
		cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aG = cn ^ co ^ cp ^ cq ^ cs ^ ct ^ cu ^ cv ^ aE
		cw = *(*int32)(unsafe.Add(a, uint32(l1)+64))
		F = aG ^ cw
		cx = *(*int32)(unsafe.Add(a, uint32(F&b)+uint32(_consts[34])))
		cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(d)%32))&b)+uint32(_consts[35])))
		cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(e)%32))&b)+uint32(_consts[36])))
		cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[37])))
		cB = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		G = base.I32_rotl(aG^cB, j)
		cC = *(*int32)(unsafe.Add(a, uint32(G&b)+uint32(_consts[38])))
		cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(d)%32))&b)+uint32(_consts[39])))
		cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(e)%32))&b)+uint32(_consts[40])))
		cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aH = cx ^ cy ^ cz ^ cA ^ cC ^ cD ^ cE ^ cF ^ aF
		cG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
		H = aH ^ cG
		cH = *(*int32)(unsafe.Add(a, uint32(H&b)+uint32(_consts[34])))
		cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(d)%32))&b)+uint32(_consts[35])))
		cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(e)%32))&b)+uint32(_consts[36])))
		cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[37])))
		cL = *(*int32)(unsafe.Add(a, uint32(l1)+76))
		I = base.I32_rotl(aH^cL, j)
		cM = *(*int32)(unsafe.Add(a, uint32(I&b)+uint32(_consts[38])))
		cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(d)%32))&b)+uint32(_consts[39])))
		cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(e)%32))&b)+uint32(_consts[40])))
		cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aI = cH ^ cI ^ cJ ^ cK ^ cM ^ cN ^ cO ^ cP ^ aG
		cQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		J = aI ^ cQ
		cR = *(*int32)(unsafe.Add(a, uint32(J&b)+uint32(_consts[34])))
		cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(d)%32))&b)+uint32(_consts[35])))
		cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(e)%32))&b)+uint32(_consts[36])))
		cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[37])))
		cV = *(*int32)(unsafe.Add(a, uint32(l1)+84))
		K = base.I32_rotl(aI^cV, j)
		cW = *(*int32)(unsafe.Add(a, uint32(K&b)+uint32(_consts[38])))
		cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(d)%32))&b)+uint32(_consts[39])))
		cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(e)%32))&b)+uint32(_consts[40])))
		cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aJ = cR ^ cS ^ cT ^ cU ^ cW ^ cX ^ cY ^ cZ ^ aH
		c0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		L = aJ ^ c0
		c1 = *(*int32)(unsafe.Add(a, uint32(L&b)+uint32(_consts[34])))
		c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(d)%32))&b)+uint32(_consts[35])))
		c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(e)%32))&b)+uint32(_consts[36])))
		c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[37])))
		c5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		N = base.I32_rotl(aJ^c5, j)
		c6 = *(*int32)(unsafe.Add(a, uint32(N&b)+uint32(_consts[38])))
		c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(d)%32))&b)+uint32(_consts[39])))
		c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(e)%32))&b)+uint32(_consts[40])))
		c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aK = c1 ^ c2 ^ c3 ^ c4 ^ c6 ^ c7 ^ c8 ^ c9 ^ aI
		da = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		O = aK ^ da
		db = *(*int32)(unsafe.Add(a, uint32(O&b)+uint32(_consts[34])))
		dc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(d)%32))&b)+uint32(_consts[35])))
		dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(e)%32))&b)+uint32(_consts[36])))
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[37])))
		df = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		P = base.I32_rotl(aK^df, j)
		dg = *(*int32)(unsafe.Add(a, uint32(P&b)+uint32(_consts[38])))
		dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(d)%32))&b)+uint32(_consts[39])))
		di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(e)%32))&b)+uint32(_consts[40])))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aL = db ^ dc ^ dd ^ de ^ dg ^ dh ^ di ^ dj ^ aJ
		dk = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		Q = aL ^ dk
		dl = *(*int32)(unsafe.Add(a, uint32(Q&b)+uint32(_consts[34])))
		dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(d)%32))&b)+uint32(_consts[35])))
		dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(e)%32))&b)+uint32(_consts[36])))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[37])))
		dp = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		R = base.I32_rotl(aL^dp, j)
		dq = *(*int32)(unsafe.Add(a, uint32(R&b)+uint32(_consts[38])))
		dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(d)%32))&b)+uint32(_consts[39])))
		ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(e)%32))&b)+uint32(_consts[40])))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[41])))
		aM = dl ^ dm ^ dn ^ do ^ dq ^ dr ^ ds ^ dt ^ aK
		du = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		S = aM ^ du
		dv = *(*int32)(unsafe.Add(a, uint32(S&b)+uint32(_consts[34])))
		dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(d)%32))&b)+uint32(_consts[35])))
		dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(e)%32))&b)+uint32(_consts[36])))
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[37])))
		dz = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		T = base.I32_rotl(aM^dz, j)
		dA = *(*int32)(unsafe.Add(a, uint32(T&b)+uint32(_consts[38])))
		dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(d)%32))&b)+uint32(_consts[39])))
		dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(e)%32))&b)+uint32(_consts[40])))
		dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[41])))
		a4 = dv ^ dw ^ dx ^ dy ^ dA ^ dB ^ dC ^ dD ^ aL
		dE = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		a6 = aM
		a1 = a4
		a7 = 124
		o = a4 ^ dE
	} else {
		dF = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		U = dF ^ n
		c = 252
		dG = *(*int32)(unsafe.Add(a, uint32(U&c)+uint32(_consts[34])))
		g = 8
		dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&c)+uint32(_consts[35])))
		h = 16
		dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&c)+uint32(_consts[36])))
		i = 24
		dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(i)%32))&c)+uint32(_consts[37])))
		dK = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		k = 28
		V = base.I32_rotl(dK^n, k)
		dL = *(*int32)(unsafe.Add(a, uint32(V&c)+uint32(_consts[38])))
		dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&c)+uint32(_consts[39])))
		dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&c)+uint32(_consts[40])))
		dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aN = dG ^ dH ^ dI ^ dJ ^ dL ^ dM ^ dN ^ dO ^ a3
		dP = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		W = aN ^ dP
		dQ = *(*int32)(unsafe.Add(a, uint32(W&c)+uint32(_consts[34])))
		dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&c)+uint32(_consts[35])))
		dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&c)+uint32(_consts[36])))
		dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(i)%32))&c)+uint32(_consts[37])))
		dU = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		X = base.I32_rotl(aN^dU, k)
		dV = *(*int32)(unsafe.Add(a, uint32(X&c)+uint32(_consts[38])))
		dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&c)+uint32(_consts[39])))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&c)+uint32(_consts[40])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aO = dQ ^ dR ^ dS ^ dT ^ dV ^ dW ^ dX ^ dY ^ n
		dZ = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		Y = aO ^ dZ
		d0 = *(*int32)(unsafe.Add(a, uint32(Y&c)+uint32(_consts[34])))
		d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(g)%32))&c)+uint32(_consts[35])))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(h)%32))&c)+uint32(_consts[36])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(i)%32))&c)+uint32(_consts[37])))
		d4 = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		Z = base.I32_rotl(aO^d4, k)
		d5 = *(*int32)(unsafe.Add(a, uint32(Z&c)+uint32(_consts[38])))
		d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(g)%32))&c)+uint32(_consts[39])))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(h)%32))&c)+uint32(_consts[40])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aP = d0 ^ d1 ^ d2 ^ d3 ^ d5 ^ d6 ^ d7 ^ d8 ^ aN
		d9 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		aa = aP ^ d9
		ea = *(*int32)(unsafe.Add(a, uint32(aa&c)+uint32(_consts[34])))
		eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(g)%32))&c)+uint32(_consts[35])))
		ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(h)%32))&c)+uint32(_consts[36])))
		ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(i)%32))&c)+uint32(_consts[37])))
		ee = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		ab = base.I32_rotl(aP^ee, k)
		ef = *(*int32)(unsafe.Add(a, uint32(ab&c)+uint32(_consts[38])))
		eg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(g)%32))&c)+uint32(_consts[39])))
		eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(h)%32))&c)+uint32(_consts[40])))
		ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aQ = ea ^ eb ^ ec ^ ed ^ ef ^ eg ^ eh ^ ei ^ aO
		ej = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		ac = aQ ^ ej
		ek = *(*int32)(unsafe.Add(a, uint32(ac&c)+uint32(_consts[34])))
		el = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(g)%32))&c)+uint32(_consts[35])))
		em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(h)%32))&c)+uint32(_consts[36])))
		en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(i)%32))&c)+uint32(_consts[37])))
		eo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		ad = base.I32_rotl(aQ^eo, k)
		ep = *(*int32)(unsafe.Add(a, uint32(ad&c)+uint32(_consts[38])))
		eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(g)%32))&c)+uint32(_consts[39])))
		er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(h)%32))&c)+uint32(_consts[40])))
		es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aR = ek ^ el ^ em ^ en ^ ep ^ eq ^ er ^ es ^ aP
		et = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		ae = aR ^ et
		eu = *(*int32)(unsafe.Add(a, uint32(ae&c)+uint32(_consts[34])))
		ev = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&c)+uint32(_consts[35])))
		ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(h)%32))&c)+uint32(_consts[36])))
		ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(i)%32))&c)+uint32(_consts[37])))
		ey = *(*int32)(unsafe.Add(a, uint32(l1)+84))
		af = base.I32_rotl(aR^ey, k)
		ez = *(*int32)(unsafe.Add(a, uint32(af&c)+uint32(_consts[38])))
		eA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&c)+uint32(_consts[39])))
		eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&c)+uint32(_consts[40])))
		eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aS = eu ^ ev ^ ew ^ ex ^ ez ^ eA ^ eB ^ eC ^ aQ
		eD = *(*int32)(unsafe.Add(a, uint32(l1)+72))
		ag = aS ^ eD
		eE = *(*int32)(unsafe.Add(a, uint32(ag&c)+uint32(_consts[34])))
		eF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&c)+uint32(_consts[35])))
		eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&c)+uint32(_consts[36])))
		eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&c)+uint32(_consts[37])))
		eI = *(*int32)(unsafe.Add(a, uint32(l1)+76))
		ah = base.I32_rotl(aS^eI, k)
		eJ = *(*int32)(unsafe.Add(a, uint32(ah&c)+uint32(_consts[38])))
		eK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(g)%32))&c)+uint32(_consts[39])))
		eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&c)+uint32(_consts[40])))
		eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aT = eE ^ eF ^ eG ^ eH ^ eJ ^ eK ^ eL ^ eM ^ aR
		eN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
		ai = aT ^ eN
		eO = *(*int32)(unsafe.Add(a, uint32(ai&c)+uint32(_consts[34])))
		eP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&c)+uint32(_consts[35])))
		eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(h)%32))&c)+uint32(_consts[36])))
		eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(i)%32))&c)+uint32(_consts[37])))
		eS = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		aj = base.I32_rotl(aT^eS, k)
		eT = *(*int32)(unsafe.Add(a, uint32(aj&c)+uint32(_consts[38])))
		eU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&c)+uint32(_consts[39])))
		eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&c)+uint32(_consts[40])))
		eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aU = eO ^ eP ^ eQ ^ eR ^ eT ^ eU ^ eV ^ eW ^ aS
		eX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		ak = aU ^ eX
		eY = *(*int32)(unsafe.Add(a, uint32(ak&c)+uint32(_consts[34])))
		eZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&c)+uint32(_consts[35])))
		e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(h)%32))&c)+uint32(_consts[36])))
		e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(i)%32))&c)+uint32(_consts[37])))
		e2 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		al = base.I32_rotl(aU^e2, k)
		e3 = *(*int32)(unsafe.Add(a, uint32(al&c)+uint32(_consts[38])))
		e4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(g)%32))&c)+uint32(_consts[39])))
		e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&c)+uint32(_consts[40])))
		e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aV = eY ^ eZ ^ e0 ^ e1 ^ e3 ^ e4 ^ e5 ^ e6 ^ aT
		e7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		am = aV ^ e7
		e8 = *(*int32)(unsafe.Add(a, uint32(am&c)+uint32(_consts[34])))
		e9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(g)%32))&c)+uint32(_consts[35])))
		fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&c)+uint32(_consts[36])))
		fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&c)+uint32(_consts[37])))
		fc = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		an = base.I32_rotl(aV^fc, k)
		fd = *(*int32)(unsafe.Add(a, uint32(an&c)+uint32(_consts[38])))
		fe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(g)%32))&c)+uint32(_consts[39])))
		ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&c)+uint32(_consts[40])))
		fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aW = e8 ^ e9 ^ fa ^ fb ^ fd ^ fe ^ ff ^ fg ^ aU
		fh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		ao = aW ^ fh
		fi = *(*int32)(unsafe.Add(a, uint32(ao&c)+uint32(_consts[34])))
		fj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(g)%32))&c)+uint32(_consts[35])))
		fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(h)%32))&c)+uint32(_consts[36])))
		fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(i)%32))&c)+uint32(_consts[37])))
		fm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		ap = base.I32_rotl(aW^fm, k)
		fn = *(*int32)(unsafe.Add(a, uint32(ap&c)+uint32(_consts[38])))
		fo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(g)%32))&c)+uint32(_consts[39])))
		fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&c)+uint32(_consts[40])))
		fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aX = fi ^ fj ^ fk ^ fl ^ fn ^ fo ^ fp ^ fq ^ aV
		fr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		aq = aX ^ fr
		fs = *(*int32)(unsafe.Add(a, uint32(aq&c)+uint32(_consts[34])))
		ft = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(g)%32))&c)+uint32(_consts[35])))
		fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(h)%32))&c)+uint32(_consts[36])))
		fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(i)%32))&c)+uint32(_consts[37])))
		fw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		ar = base.I32_rotl(aX^fw, k)
		fx = *(*int32)(unsafe.Add(a, uint32(ar&c)+uint32(_consts[38])))
		fy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[39])))
		fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(h)%32))&c)+uint32(_consts[40])))
		fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aY = fs ^ ft ^ fu ^ fv ^ fx ^ fy ^ fz ^ fA ^ aW
		fB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		as = aY ^ fB
		fC = *(*int32)(unsafe.Add(a, uint32(as&c)+uint32(_consts[34])))
		fD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[35])))
		fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(h)%32))&c)+uint32(_consts[36])))
		fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(i)%32))&c)+uint32(_consts[37])))
		fG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		at = base.I32_rotl(aY^fG, k)
		fH = *(*int32)(unsafe.Add(a, uint32(at&c)+uint32(_consts[38])))
		fI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[39])))
		fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(h)%32))&c)+uint32(_consts[40])))
		fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(i)%32))&c)+uint32(_consts[41])))
		aZ = fC ^ fD ^ fE ^ fF ^ fH ^ fI ^ fJ ^ fK ^ aX
		fL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		au = aZ ^ fL
		fM = *(*int32)(unsafe.Add(a, uint32(au&c)+uint32(_consts[34])))
		fN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[35])))
		fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(h)%32))&c)+uint32(_consts[36])))
		fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(i)%32))&c)+uint32(_consts[37])))
		fQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		av = base.I32_rotl(aZ^fQ, k)
		fR = *(*int32)(unsafe.Add(a, uint32(av&c)+uint32(_consts[38])))
		fS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(g)%32))&c)+uint32(_consts[39])))
		fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(h)%32))&c)+uint32(_consts[40])))
		fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(i)%32))&c)+uint32(_consts[41])))
		a0 = fM ^ fN ^ fO ^ fP ^ fR ^ fS ^ fT ^ fU ^ aY
		fV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		aw = a0 ^ fV
		fW = *(*int32)(unsafe.Add(a, uint32(aw&c)+uint32(_consts[34])))
		fX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(g)%32))&c)+uint32(_consts[35])))
		fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(h)%32))&c)+uint32(_consts[36])))
		fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(i)%32))&c)+uint32(_consts[37])))
		f0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ax = base.I32_rotl(a0^f0, k)
		f1 = *(*int32)(unsafe.Add(a, uint32(ax&c)+uint32(_consts[38])))
		f2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(g)%32))&c)+uint32(_consts[39])))
		f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(h)%32))&c)+uint32(_consts[40])))
		f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(i)%32))&c)+uint32(_consts[41])))
		a5 = fW ^ fX ^ fY ^ fZ ^ f1 ^ f2 ^ f3 ^ f4 ^ aZ
		f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
		a6 = a0
		a1 = a5
		a7 = 4
		o = a5 ^ f5
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l1+a7)))
	a8 = 29
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.I32_rotl(a1, a8)
	ay = base.I32_rotl(f6^a1, int32(28))
	l = 252
	f7 = *(*int32)(unsafe.Add(a, uint32(ay&l)+uint32(_consts[38])))
	a9 = 24
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(a9)%32))&l)+uint32(_consts[37])))
	ba = 16
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(ba)%32))&l)+uint32(_consts[36])))
	ga = *(*int32)(unsafe.Add(a, uint32(o&l)+uint32(_consts[34])))
	bb = 8
	gb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(bb)%32))&l)+uint32(_consts[35])))
	gc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(bb)%32))&l)+uint32(_consts[39])))
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(ba)%32))&l)+uint32(_consts[40])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(a9)%32))&l)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(f7^(f8^(f9^(ga^gb)))^gc^gd^ge^a6, a8)
	return
}
func Fn19972(m *base.Module, l0 int32) int32 {
	a := m.M
	var cT, r, ae, a0, a1, cU, cV, c, b, e, x, n, af, s, a2, ag int32
	var a3, cW, cX, cY, cZ, c0, c1, c2, c3, F, c4, a4, c5, c6, c7, c8 int32
	var c9, da, a5, db, dc, a6, dd, de, ah, df, a7, dg, ai, a8, dh, di int32
	var dj, dk, dl, dm, a9, d, G, g, dn, do, dp, dq, dr, ds, H, dt int32
	var du, dv, dw, ba, dx, bb, dy, bc, bd, I, dz, be, T, aj, U, ak int32
	var dA, bf, bg, bh, bi, bj, V, bk, W, bl, bm, bn, y, bo, bp, dB int32
	var dC, dD, dE, bq, dF, dG, dH, dI, al, am, br, bs, an, bt, bu, dJ int32
	var dK, bv, bw, bx, X, ao, ap, aq, t, ar, as, at, z, au, J, av int32
	var K, aw, k, ax, u, ay, by, az, bz, bA, aA, bB, bC, bD, aB, bE int32
	var aC, A, aD, Y, dL, dM, aE, aF, dN, bF, bG, bH, bI, bJ, dO, dP int32
	var bK, dQ, dR, dS, dT, L, Z, aa, bL, bM, bN, bO, bP, bQ, dU, dV int32
	var bR, h, dW, N, dX, dY, dZ, aG, aH, d0, bS, bT, d1, aI, d2, bU int32
	var bV, bW, d3, bX, d4, bY, bZ, d5, d6, d7, d8, b0, d9, ea, eb, ec int32
	var b1, ed, ee, ef, eg, b2, eh, ei, ej, ek, el, em, en, eo, ep, ab int32
	var ac, eq, er, b3, es, et, eu, b4, b5, aJ, aK, ev, b6, ew, b7, b8 int32
	var b9, ex, ey, ez, eA, eB, ca, eC, eD, eE, aL, cb, ad, eF, eG, eH int32
	var eI, eJ, eK, eL, cc, eM, cd, eN, ce, cf, O, eO, cg, ch, eP, ci int32
	var eQ, eR, eS, eT, eU, cj, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, aM, ck, fr, fs, cl, cm, ft, cn, fu, fv int32
	var co, l, fw, cp, fx, cq, aN, aO, cr, B, v, fy, cs, aP, ct, fz int32
	var fA, aQ, cu, cv, cw, fB, fC, fD, fE, fF, w, q, cx, fG, fH, fI int32
	var o, cy, cz, fJ, fK, fL, cA, fM, cB, f, P, p, i, Q, R, fN int32
	var cC, fO, cD, fP, aR, S, cE, cF, fQ, fR, fS, fT, C, j, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int32
	var aS, gc, aT, aU, gd, aV, cG, ge, aW, gf, cH, gg, aX, gh, gi, gj int32
	var gk, gl, gm, gn, cI, D, E int32
	var gp, aY, gq, gr float64
	var aZ, gs, cJ, gt, gu, gv, cK, cL, cM, cN, cO, cP, cQ, cR, gw, gx int64
	var cS int64
	_, _, _, _, _, _, _, _ = c5, c8, dj, fa, fr, f5, f7, gk
	cT = m.G0
	r = cT - 240
	m.G0 = r
	if l0 != 0 {
		goto E
	}
	a0 = 8467979
F:
	a1 = 21
	Fn19918(m, a1, a0, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 94608
	*(*int32)(unsafe.Add(a, uint32(r))) = 8796958
	Fn19918(m, 21, 9006668, r)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	D = a1
	E = r
d:
	m.G0 = E + 240
	return D
G:
	c = l0
	b = r
	e = ae
	x = ae
	n = l0 + 136
	af = 0
	s = l0 + 104
H:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+151)))
	if a2 == 2 {
		goto k
	}
	ag = a2
p:
	a3 = ag & 255
	if a3 != 3 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	gs = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < gs {
		goto J
	}
K:
	a7 = Fn19982(m, c)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(a8)
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cJ
	dh = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(dh)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	if a7 == ai {
		goto L
	}
M:
	dj = Fn19983(m, ah, a7)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+151)))
	ag = dl
	goto p
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto G
	}
	a0 = 8467934
	goto F
a:
	return 0
N:
	cI = 7
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cI
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	D = cI
	E = p
	goto d
e:
	fN = *(*int32)(unsafe.Add(a, uint32(e)+72))
	cC = fN & P
	if cC != 17 {
		D = cC
		E = p
		goto d
	}
	if af == 50 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cD = Fn19991(m, f)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if cD != 0 {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	gx = *(*int64)(unsafe.Add(a, uint32(f)+136))
	if 0 < gx {
		goto Q
	}
R:
	cH = Fn19982(m, f)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aX
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(gh)
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cS
	gi = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(gi)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = cS
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aX
	if cH == aX {
		goto S
	}
T:
	gk = Fn19983(m, aW, cH)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
U:
	if 0 <= fO {
		goto V
	}
W:
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	c = f
	b = p
	e = gn
	x = i
	n = Q
	af = af + 1
	s = R
	goto H
k:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	a9 = dm & 12
	if a9 != 0 {
		goto X
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ft + 1
	cn = Fn19990(m, c)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+200))
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = fv - 1
	if cn != 100 {
		l = cn
		goto c
	}
Y:
	co = 100
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = co
	D = co
	E = b
	goto d
I:
	if a3 != 1 {
		goto k
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if cW&3 != 0 {
		goto Z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if c0 == 0 {
		goto aa
	}
ab:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+94)))
	if c1&130 == 0 {
		goto i
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+181)))
	if c2 != 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if c3 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if c4 < 2 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if a4 == 0 {
		goto q
	}
	c5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, F, n)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
i:
	da = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = da + 1
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	if a5&64 != 0 {
		goto ac
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+196))
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = db + 1
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	a6 = dc
ad:
	if a6&128 != 0 {
		goto ae
	}
af:
	de = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 17
	cX = int32(*(*int8)(unsafe.Add(a, uint32(c)+150)))
	if 0 <= cX {
		f = c
		P = 1
		p = b
		i = x
		Q = n
		R = s
		goto e
	}
	cY = Fn19980(m, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f = c
	P = cY
	p = b
	i = x
	Q = n
	R = s
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = 0
	goto ab
q:
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+64))
	c8 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, F, b+216)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+216))
	aY = base.F64_mul(gp, float64(8.64e+07))
	if base.F64_lt(aY, float64(-9.223372036854775e+18)) != 0 {
		aZ = int64(-9223372036854775807 - 1)
		goto r
	}
	if base.F64_gt(aY, float64(9.223372036854775e+18)) != 0 {
		aZ = 9223372036854775807
		goto r
	}
	aZ = base.I64_trunc_sat_f64_s(aY)
r:
	*(*int64)(unsafe.Add(a, uint32(n))) = aZ
	goto i
ac:
	a6 = a5
	goto ad
ae:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = dd + 1
	goto af
J:
	Fn19981(m, ah, c)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto K
L:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if di == 0 {
		ag = a8
		goto p
	}
	goto M
c:
	gw = *(*int64)(unsafe.Add(a, uint32(n)))
	if 0 < gw {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	if l == 101 {
		goto ai
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(c)+150)))
	if 0 <= fG {
		o = l
		goto f
	}
	fH = Fn19980(m, c)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	o = fH
f:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = o
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cz == 0 {
		goto aj
	}
ak:
	fK = Fn19983(m, cy, cz)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK != 7 {
		f = c
		P = o
		p = b
		i = x
		Q = n
		R = s
		goto e
	}
	cA = 7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cA
	fM = int32(*(*int8)(unsafe.Add(a, uint32(c)+150)))
	if fM < 0 {
		goto al
	}
	cB = o
am:
	f = c
	P = cB
	p = b
	i = x
	Q = n
	R = s
	goto e
X:
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	G = d + 40
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if a9 != 4 {
		goto an
	}
	Fn19926(m, G, 8)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ds != 7 {
		goto s
	}
ao:
	H = 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if dt != 0 {
		l = H
		goto c
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g)+88)))
	if du != 0 {
		l = H
		goto c
	}
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+87)) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if 0 < dw {
		goto ap
	}
aq:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+308)) = uint16(ba)
	dx = *(*int32)(unsafe.Add(a, uint32(g)+304))
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = dx + 1
	bb = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if bb == ba {
		l = H
		goto c
	}
	Fn19984(m, bb, 8397351, 0)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+268))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+168))
	if bd == 0 {
		l = H
		goto c
	}
	I = bd
ar:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 7
	dz = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = dz + 1
	be = *(*int32)(unsafe.Add(a, uint32(I)+168))
	if be != 0 {
		I = be
		goto ar
	}
	l = H
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = as + 1
	if X <= as {
		goto as
	}
	au = at
	av = X
	aw = as
	ax = ao
	ay = aq
	z = au
	J = av
	K = aw
	k = ax
	u = ay
at:
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if K < by {
		aC = s
		A = K
		goto t
	}
	az = K - by
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if az < bA {
		aC = bz
		A = az
		goto t
	}
	aA = u + 4
	bB = az
	bC = bA
au:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bB - bC
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE <= aB {
		aA = aA + 4
		bB = aB
		bC = bE
		goto au
	}
	aC = bD
	A = aB
t:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ar != 0 {
		L = J
		Z = k
		aa = u
		goto m
	}
	Y = aD + A*20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if dL != 252 {
		L = J
		Z = k
		aa = u
		goto m
	}
	if k <= 0 {
		goto av
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aE = u
	aF = 0
aw:
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dN == dM {
		bG = aF
		goto u
	}
	bF = aF + 1
	if k != bF {
		aE = aE + 4
		aF = bF
		goto aw
	}
ax:
	bH = k + 1
	bI = bH << 2
	bJ = Fn19985(m, t, bI, base.B2i32(k != 0))
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bJ
	if bJ != 0 {
		goto ay
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bI
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(bK+k<<2))) = dP
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	dR = dQ&62016 | 16
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	L = dT + J
	Z = bH
	aa = bK
m:
	if ap&12 != 8 {
		bQ = at
		goto v
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aD+A*20))))
	if bL == 190 {
		goto w
	}
	if base.B2i32(bL == 8)&base.B2i32(0 < K) != 0 {
		goto w
	}
	bM = z + 1
	if z < L {
		au = bM
		av = L
		aw = z
		ax = Z
		ay = aa
		z = au
		J = av
		K = aw
		k = ax
		u = ay
		goto at
	}
	bN = bM
az:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	bO = bN
	bP = 101
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	l = bP
	goto c
aB:
	V = *(*int32)(unsafe.Add(a, uint32(T)+368))
	bk = *(*int32)(unsafe.Add(a, uint32(T)+372))
	W = int32(uint32(bk) >> 2)
	if W == 0 {
		goto aC
	}
	bm = W & 3
	bn = 0
	if 16 <= uint32(bk) {
		goto aD
	}
	br = bn
	bs = U
aE:
	an = V + br<<2
	bt = bm
	bu = bs
aF:
	dJ = *(*int32)(unsafe.Add(a, uint32(an)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	bv = dK + bu
	bw = bt - 1
	if bw != 0 {
		an = an + 4
		bt = bw
		bu = bv
		goto aF
	}
	bx = bv
aG:
	X = bx
	ao = W
	ap = ak
	aq = V
	t = aj
	ar = 0
	goto l
x:
	bj = 0
	X = bf
	ao = bj
	ap = bg
	aq = bj
	t = bh
	ar = bi
	goto l
s:
	T = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aj = T + 360
	U = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+376)))
	if dA&16 != 0 {
		goto aB
	}
	bf = U
	bg = ak
	bh = aj
	bi = 0
	goto x
an:
	gt = *(*int64)(unsafe.Add(a, uint32(g)+32))
	Fn19926(m, G, 8)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if do == 7 {
		goto ao
	}
	if gt&16777216 != 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	bf = dp
	bg = dq
	bh = 0
	bi = 1
	goto x
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = 1
	goto aq
aC:
	bl = 0
	X = U
	ao = bl
	ap = ak
	aq = V
	t = aj
	ar = bl
	goto l
aD:
	y = V
	bo = bn
	bp = U
aH:
	dB = *(*int32)(unsafe.Add(a, uint32(y+12)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(y+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	bq = 4
	dF = *(*int32)(unsafe.Add(a, uint32(y+bq)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	al = dC + (dE + (dG + (dI + bp)))
	am = bo + bq
	if W&1073741820 != am {
		y = y + 16
		bo = am
		bp = al
		goto aH
	}
	if bm == 0 {
		bx = al
		goto aG
	}
	br = am
	bs = al
	goto aE
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	dU = *(*int32)(unsafe.Add(a, uint32(g)+296))
	if dU != 0 {
		goto aI
	}
	bR = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+236)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4294967296000000000
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	h = aD + A*20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch dW - 238 {
	case 0:
		goto aJ
	default:
	case 2:
		goto aK
	case 3:
		goto aL
	case 4:
		goto aM
	case 5:
		goto aN
	case 6:
		goto aO
	case 7:
		goto aP
	case 9:
		goto aQ
	case 10:
		goto aR
	case 12, 13:
		goto aS
	case 14:
		ad = 8700272
		goto y
	case 15:
		goto aT
	case 16:
		goto aU
	}
	aL = h + 16
z:
	cb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cb == 0 {
		goto b
	}
	ad = cb
y:
	eF = Fn28022(m, ad)
	a = m.M
	Fn19934(m, b+216, ad, eF&1073741823)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
b:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if eH&7 == 0 {
		goto g
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eI != 0 {
		goto g
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+88)))
	if eJ != 0 {
		goto g
	}
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+87)) = uint8(eK)
	eL = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if 0 < eL {
		goto aV
	}
aW:
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+308)) = uint16(cc)
	eM = *(*int32)(unsafe.Add(a, uint32(g)+304))
	*(*int32)(unsafe.Add(a, uint32(g)+304)) = eM + 1
	cd = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if cd == cc {
		goto g
	}
	Fn19984(m, cd, 8397351, 0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+268))
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = 7
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+168))
	if cf == 0 {
		goto g
	}
	O = cf
aX:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 7
	eO = *(*int32)(unsafe.Add(a, uint32(O)+40))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = eO + 1
	cg = *(*int32)(unsafe.Add(a, uint32(O)+168))
	if cg != 0 {
		O = cg
		goto aX
	}
g:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ch == 0 {
		goto n
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(ch+eP))) = uint8(ci)
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if eQ == ci {
		goto n
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	if eR&4 != 0 {
		goto n
	}
	eS = Fn19946(m, b+216)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cj = eS
aY:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	if eV&12 == 8 {
		goto aZ
	}
	cN = base.I64_extend_i32_s(A)
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if e5&144 != 0 {
		goto a0
	}
	e7 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(e7)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cN
a1:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8<<2)+uint32(_consts[42])))
	fa = Fn19988(m, d+80, e9, -1, 1, 0)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cO = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+137)))
	if fc&144 != 0 {
		goto a2
	}
	fe = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(fe)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = cO
a3:
	cP = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d)+177)))
	if ff&144 != 0 {
		goto a4
	}
	fh = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(fh)
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = cP
a5:
	cQ = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+217)))
	if fi&144 != 0 {
		goto a6
	}
	fk = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+216)) = uint16(fk)
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = cQ
a7:
	cR = int64(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+297)))
	if fl&144 != 0 {
		goto a8
	}
	fn = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+296)) = uint16(fn)
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = cR
a9:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+337)))
	if fo&144 != 0 {
		goto ba
	}
	fq = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+336)) = uint16(fq)
bb:
	aM = 240
A:
	ck = 1
	fr = Fn19988(m, aM+d, cj, -1, ck, 14052)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = G
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cl != 0 {
		goto bc
	}
	cm = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cm
	if cl != 0 {
		l = ck
		goto c
	}
	goto Y
w:
	bQ = z
	goto v
as:
	bN = at
	goto az
u:
	if bG != k {
		L = J
		Z = k
		aa = u
		goto m
	}
	goto ax
av:
	bG = 0
	goto u
ay:
	bO = z
	bP = 1
	goto aA
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 9
	Fn19986(m, c, 8904555, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	l = 1
	goto c
aJ:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	eD = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eC
	Fn19939(m, b+216, 8562649, b+208)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto b
aS:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = eB
	goto z
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 != 0 {
		goto be
	}
bf:
	Fn19934(m, b+216, 9007719, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
aO:
	es = *(*int32)(unsafe.Add(a, uint32(h)+16))
	et = *(*int32)(unsafe.Add(a, uint32(es)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = et
	Fn19939(m, b+216, 8632029, b+176)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
aP:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+16)))
	if ac&2 != 0 {
		goto bg
	}
	if ac&36 != 0 {
		goto bh
	}
	if ac&8 != 0 {
		goto bi
	}
	if ac&1 != 0 {
		goto bj
	}
	b3 = 9244759
bk:
	ad = b3
	goto y
aN:
	eo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gq = *(*float64)(unsafe.Add(a, uint32(eo)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = gq
	Fn19939(m, b+216, 8768421, b+128)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto b
aT:
	em = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	Fn19939(m, b+216, 8963206, b+112)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto b
aM:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gu = *(*int64)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gu
	Fn19939(m, b+216, 8887330, b+96)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto b
aK:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	ei = int32(*(*int16)(unsafe.Add(a, uint32(b2))))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eh
	Fn19939(m, b+216, 9242199, b+80)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto b
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(b1))))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	Fn19939(m, b+216, 9242199, b - -64)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto b
aU:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d9<<2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	Fn19939(m, b+216, 8562560, b+48)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto b
aQ:
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dX
	Fn19939(m, b+216, 8954163, b+32)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if dZ != 0 {
		goto bl
	}
bm:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bZ = bY + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(d5) <= uint32(bZ) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bZ
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	d8 = 41
	*(*uint8)(unsafe.Add(a, uint32(d7+bY))) = uint8(d8)
	goto b
bl:
	aG = N + 20
	aH = 0
bo:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d0+aH))))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bT != 0 {
		goto bp
	}
	aI = 9357320
bq:
	d2 = Fn28015(m, aI, 23767616)
	a = m.M
	if d2 != 0 {
		goto br
	}
	bU = 9132881
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bU
	if bS&2 != 0 {
		goto bt
	}
	bV = 9357320
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV
	if bS&1 != 0 {
		goto bv
	}
	bW = 9357320
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bW
	Fn19939(m, b+216, 8558856, b+16)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bX = aH + 1
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if uint32(bX) < uint32(d4) {
		aG = aG + 4
		aH = bX
		goto bo
	}
	goto bm
bp:
	d1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = d1
	goto bq
br:
	bU = aI
	goto bs
bt:
	bV = 9225694
	goto bu
bv:
	bW = 9227324
	goto bw
bn:
	Fn19934(m, b+216, 9260179, 1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
bg:
	aL = ab + 8
	goto z
bh:
	gv = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gv
	Fn19939(m, b+216, 8887330, b+160)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto b
bi:
	gr = *(*float64)(unsafe.Add(a, uint32(ab)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = gr
	Fn19939(m, b+216, 8768421, b+144)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto b
bj:
	b3 = 9082591
	goto bk
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b9
	ez = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eA = 93
	*(*uint8)(unsafe.Add(a, uint32(ez+b8))) = uint8(eA)
	goto b
be:
	aJ = b4 + 4
	aK = 1
by:
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ev
	if aK == 1 {
		goto bz
	}
	b6 = 44
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b6
	Fn19939(m, b+216, 8430402, b+192)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	b7 = aK + 1
	if uint32(b7) <= uint32(b5) {
		aJ = aJ + 4
		aK = b7
		goto by
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	b9 = b8 + 1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if uint32(b9) < uint32(ex) {
		goto bx
	}
	goto bf
bz:
	b6 = 91
	goto bA
aV:
	*(*int32)(unsafe.Add(a, uint32(g)+296)) = 1
	goto aW
n:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cj = eU
	goto aY
aZ:
	cK = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+57)))
	if eW&144 != 0 {
		goto bB
	}
	eY = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(eY)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cK
bC:
	cL = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+97)))
	if eZ&144 != 0 {
		goto bD
	}
	e1 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(e1)
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = cL
bE:
	cM = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+137)))
	if e2&144 != 0 {
		goto bF
	}
	e4 = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+136)) = uint16(e4)
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = cM
	aM = 160
	goto A
bB:
	Fn19987(m, G, cK)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto bC
bD:
	Fn19987(m, d+80, cL)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto bE
bF:
	Fn19987(m, d+120, cM)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aM = 160
	goto A
a0:
	Fn19987(m, G, cN)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto a1
a2:
	Fn19987(m, d+120, cO)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto a3
a4:
	Fn19987(m, d+160, cP)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto a5
a6:
	Fn19987(m, d+200, cQ)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto a7
a8:
	Fn19987(m, d+280, cR)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto a9
ba:
	Fn19989(m, d+320)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto bb
bc:
	cm = 7
	goto bd
ag:
	Fn19981(m, e, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto ah
ai:
	cp = 101
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if fx == 0 {
		o = cp
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cq <= 0 {
		goto bG
	}
	aN = 0
	aO = aN
	cr = aN
	B = cq
	v = aN
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cs = fy + aO
	aP = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	if aP == 0 {
		w = B
		q = v
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ct)))
	aQ = *(*int32)(unsafe.Add(a, uint32(fA)+232))
	if aQ == 0 {
		w = B
		q = v
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cv
	if cu <= cv {
		w = B
		q = v
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if cw == 0 {
		w = B
		q = v
		goto h
	}
	if v != 0 {
		w = B
		q = v
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(e)+276))
	fC = *(*int32)(unsafe.Add(a, uint32(cs)))
	fD = m.T0[cw].(func(*base.Module, int32, int32, int32, int32) int32)(m, fB, e, fC, cu)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = fF
	q = fD
h:
	cx = cr + 1
	if cx < w {
		aO = aO + 16
		cr = cx
		B = w
		v = q
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	if q != 0 {
		o = 1
		goto f
	}
	o = 101
	goto f
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	o = cp
	goto f
aj:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+87)))
	if fJ == 0 {
		f = c
		P = o
		p = b
		i = x
		Q = n
		R = s
		goto e
	}
	goto ak
al:
	cB = cA
	goto am
O:
	D = 17
	E = p
	goto d
P:
	aR = 0
	S = *(*int32)(unsafe.Add(a, uint32(i)+292))
	if S == aR {
		C = aR
		goto o
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(S)+16)))
	cF = 514
	if cE&cF != cF {
		goto B
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+18)))
	if fQ != 1 {
		goto B
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	C = fR
o:
	j = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if j == 0 {
		goto j
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(fU) <= uint32(j) {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(fV) <= uint32(j) {
		goto bI
	}
	fX = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(j) < uint32(fX) {
		goto C
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)+336))
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	*(*int32)(unsafe.Add(a, uint32(i)+336)) = j
j:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if gb != 0 {
		goto N
	}
	aS = 0
	if C == aS {
		aV = aS
		goto D
	}
	gc = Fn28022(m, C)
	a = m.M
	aT = gc + 1
	aU = Fn19943(m, i, base.I64_extend_i32_u(aT))
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if aU == 0 {
		aV = aS
		goto D
	}
	if aT != 0 {
		goto bJ
	}
bK:
	aV = aU
D:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = aV
	cG = Fn19983(m, i, cD)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cG
	D = cG
	E = p
	goto d
B:
	if cE&1 != 0 {
		C = aR
		goto o
	}
	fS = Fn19937(m, S, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	C = fS
	goto o
C:
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+528))
	if fZ != 0 {
		goto bL
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if f1 != 0 {
		goto bM
	}
bN:
	f9 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[f9].(func(*base.Module, int32))(m, j)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto j
bI:
	fW = *(*int32)(unsafe.Add(a, uint32(i)+344))
	*(*int32)(unsafe.Add(a, uint32(j))) = fW
	*(*int32)(unsafe.Add(a, uint32(i)+344)) = j
	goto j
bL:
	Fn19923(m, i, j)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto j
bM:
	f2 = *(*int32)(unsafe.Add(a, _consts[46]))
	f3 = m.T0[f2].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = 25704416
	f6 = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = f6 - f3
	f7 = 25704452
	f8 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = f8 - 1
	goto bN
bJ:
	base.MemoryCopy(m, aU, C, aT)
	goto bK
Q:
	Fn19981(m, aW, f)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto R
S:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+87)))
	if gj == 0 {
		goto U
	}
	goto T
V:
	gm = 254
	*(*uint8)(unsafe.Add(a, uint32(f)+149)) = uint8(gm)
	goto W
}
func Fn21056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, dY, as, at, ad, bA, bB, aP, dZ, d0, aQ, au, d1, ae, d2, V int32
	var c, f, bC, aR, W, F, X, bD, aS, bE, G, H, Y, Z, I, af int32
	var d3, bF, r, bG, d4, av, d5, aw, d6, d7, bH, d8, d9, ea, N, eb int32
	var ax, ec, bI, ay, bJ, bK, bL, ed, ee, ef, eg, aT, ag, bM, bN, eh int32
	var ei, ej, ek, u, el, bO, aU, bP, bQ, bR, bS, bT, aV, bU, bV, bW int32
	var em, en, s, eo, ep, bX, bY, bZ, aW, b0, z, J, K, aX, az, b1 int32
	var b2, b3, aA, b4, b5, aY, aB, eq, aC, er, es, et, aZ, a0, b6, b7 int32
	var b8, a1, b9, eu, ca, cb, cc, cd, ev, ce, cf, cg, ch, ew, ci, a2 int32
	var a3, aD, aE, cj, ck, cl, ex, aF, cm, cn, co, ey, a4, cp, cq, a5 int32
	var ez, a6, cr, eA, eB, cs, a7, aG, eC, aH, ct, a8, cu, aI, cv, eD int32
	var cw, cx, cy, eE, eF, eG, eH, cz, a9, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, cA, eT, cB, eU, eV, eW, cC, ba, cD, cE, cF, cG int32
	var cH, eX, eY, cI, aJ, cJ, aa, cK, eZ, e0, e1, cL, cM, bb, cN, cO int32
	var cP, cQ, cR, cS, cT, O, ab, cU, cV, ah, cW, e2, cX, cY, cZ, c0 int32
	var c1, c2, ai, aj, e3, e4, c3, c4, c5, c6, e5, e6, e7, c7, e8, e9 int32
	var fa, fb, P, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, ac, Q, R int32
	var S, T, c8, b, bc, g, q, w, A, U, c9, da, x, y, db, dc int32
	var dd, aK, e, k, fm, fn, bd, fo, fp, de, ak, fq, fr, fs, ft, B int32
	var fu, fv, be, fw, fx, fy, bf, fz, fA, df, al, fB, fC, fD, fE, C int32
	var fF, fG, bg, fH, dg, fI, dh, am, fJ, fK, fL, fM, h, fN, di, fO int32
	var an, dj, dk, fP, dl, fQ, fR, fS, bh, dm, fT, fU, fV, fW, aL, fX int32
	var dn, bi, do, fY, dp, fZ, f0, f1, dq, dr, f2, f3, v, bj, f4, ao int32
	var ds, f5, bk, dt, f6, du, f7, f8, bl, L, f9, ga, dv, dw, dx, dy int32
	var dz, gb, d, gc, gd, bm, ge, dA, gf, dB, gg, gh, gi, gj, gk, ap int32
	var gl, dC, dD, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, aM, bn, dE, gD, dF, dG, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, gQ, aN, gR, gS, gT, gU, gV, dH, gW, bo, dI int32
	var dJ, dK, gX, dL, gY, gZ, g0, g1, g2, g3, g4, dM, g5, g6, g7, l int32
	var i, n, o, p, aq, g8, g9, bp, ha, hb, hc, hd, he, hf, hg, hh int32
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, bq, br, aO, bs int32
	var bt int32
	var ar, dN, dO, dP, dQ, dR, hu, hv, dS, hw, dT, hx, D, bu, hy, dU int64
	var dV, hz, dW, hA, E, bv, hB, dX, hC, j, hD, hE, hF, hG int64
	var bw, bx, by, bz float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ep, eM, eO, fg, fi, ft, fE, fM, gw, gy, gF, gL, gN, gY, he, hg
	_, _ = ho, hq
	t = 0
	dY = m.G0
	as = dY - 80
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	bB = *(*int32)(unsafe.Add(a, uint32(ad)+160))
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = t
	aP = l0 + 24
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dZ != 0 {
		goto G
	}
H:
	aQ = at + 8
	*(*int32)(unsafe.Add(a, uint32(ad)+160)) = aQ
	if 0 < l3 {
		goto I
	}
	b = l0
	bc = l1
	g = as
	q = ad
	w = at
	A = t
	U = t
	c9 = aP
	da = aQ
	x = bA
	y = bB
	db = t
	dc = t
J:
	dd = bc & 128
	aK = int32(uint32(dd) >> 7)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	if A != 0 {
		goto K
	}
	e = db
L:
	if A != 0 {
		goto M
	}
	k = dc
N:
	if dd != 0 {
		goto O
	}
	dV = 9223372036854775807
	if e == 0 {
		E = dV
		goto d
	}
	fx = Fn20107(m, e)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx != 1 {
		E = dV
		goto d
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if bf&36 != 0 {
		goto P
	}
	if bf&8 != 0 {
		goto Q
	}
	dW = 0
	if bf&18 == 0 {
		E = dW
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fz == 0 {
		E = dW
		goto d
	}
	fA = m.G0
	df = 16
	al = fA - df
	m.G0 = al
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	fB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	fE = Fn20109(m, fB, al+8, fC, fD)
	a = m.M
	hA = *(*int64)(unsafe.Add(a, uint32(al)+8))
	m.G0 = al + df
	E = hA
d:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	bv = int64(-9223372036854775807 - 1)
	C = 32
	if k == 0 {
		h = C
		j = bv
		goto b
	}
	fF = Fn20107(m, k)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 1 {
		h = C
		j = bv
		goto b
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if bg&36 != 0 {
		goto R
	}
	if bg&8 != 0 {
		goto S
	}
	dX = 0
	if bg&18 == 0 {
		h = C
		j = dX
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fH == 0 {
		h = C
		j = dX
		goto b
	}
	dg = C
T:
	fI = m.G0
	dh = 16
	am = fI - dh
	m.G0 = am
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	fM = Fn20109(m, fJ, am+8, fK, fL)
	a = m.M
	hC = *(*int64)(unsafe.Add(a, uint32(am)+8))
	m.G0 = am + dh
	h = dg
	j = hC
b:
	*(*int64)(unsafe.Add(a, uint32(b+h))) = j
	fN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	di = Fn21061(m, fN)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if di != 0 {
		l = di
		i = g
		n = q
		o = x
		p = y
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if an != 0 {
		goto U
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fS != 0 {
		goto V
	}
	gT = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if gT == 0 {
		goto W
	}
	if A != 0 {
		goto X
	}
	dH = 5
Y:
	*(*int32)(unsafe.Add(a, uint32(c9))) = dH
	if A == 0 {
		goto Z
	}
	bo = 2
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dJ = b + 48
	dK = Fn21065(m, dI, bo, dJ, da)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if dK != 0 {
		l = dK
		i = g
		n = q
		o = x
		p = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dI+bo<<2)+32)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if A != 0 {
		goto ab
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn20095(m, dL, 1, hF)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Fn20095(m, g1, 2, hG)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
ac:
	g3 = Fn21066(m, b)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	l = g3
	i = g
	n = q
	o = x
	p = y
c:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aq == 0 {
		bq = l
		br = i
		aO = n
		bs = o
		bt = p
		goto p
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	Fn21067(m, g8)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bp != 0 {
		goto ad
	}
ae:
	hk = *(*int32)(unsafe.Add(a, _consts[44]))
	if hk != 0 {
		goto af
	}
ag:
	hs = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[hs].(func(*base.Module, int32))(m, aq)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bq = l
	br = i
	aO = n
	bs = o
	bt = p
p:
	*(*int32)(unsafe.Add(a, uint32(aO)+156)) = bs
	*(*int32)(unsafe.Add(a, uint32(aO)+160)) = bt
	m.G0 = br + 80
	return bq
G:
	Fn21055(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 == 0 {
		base.MemoryFill(m, aP, int32(0), int32(96))
		goto H
	}
a:
	return 0
I:
	au = l0
	d1 = l1
	ae = l2
	d2 = l3
	V = l4
	c = as
	f = ad
	bC = at
	aR = t
	W = t
	F = t
	X = t
	bD = aP
	aS = aQ
	bE = l0 + 52
	G = bA
	H = bB
	Y = t
	Z = t
ah:
	I = aR + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aR))))
	switch af - 60 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	case 11, 16:
		goto ak
	case 17:
		goto al
	case 54:
		goto am
	}
	eW = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = W
	R = X
	S = Y
	T = eW
f:
	c8 = F + 1
	if c8 != d2 {
		aR = ac
		W = Q
		F = c8
		X = R
		Y = S
		Z = T
		goto ah
	}
	b = au
	bc = d1
	g = c
	q = f
	w = bC
	A = Q
	U = R
	c9 = bD
	da = aS
	x = G
	y = H
	db = S
	dc = T
	goto J
q:
	cK = *(*int32)(unsafe.Add(a, uint32(bF)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+17)))
	if eZ&8 == 0 {
		goto r
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+19)))
	if e0 != 73 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+156)) = 1
r:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+I))))
	cL = 0
	cM = e1
	bb = I
an:
	cN = 1
	cO = bb + cN
	cP = 10
	cQ = 48
	cR = base.I32_extend8_s(cM) + cL*cP - cQ
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ae+bb+cN))))
	if uint32((cS-cQ)&255) < uint32(cP) {
		cL = cR
		cM = cS
		bb = cO
		goto an
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cT == 42 {
		goto ao
	}
	c7 = Fn21058(m, f, 0, cR, aa, c+68, aS)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if c7 != 0 {
		P = c7
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fa = Fn21059(m, bE, e9)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	P = fa
g:
	if bG != 0 {
		goto ap
	}
aq:
	if cT == 42 {
		l = P
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	if P != 0 {
		l = P
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	ac = cO
	Q = W
	R = X
	S = Y
	T = Z
	goto f
k:
	if aJ != 0 {
		goto ar
	}
	cJ = 9357320
as:
	aa = cJ
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	eX = Fn21060(m, c+76, 8558284, c+48)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if cI != 0 {
		l = cI
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = cG
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = cH
	aJ = eX
	goto k
t:
	ba = 0
	cD = cC
	cE = ba
	cF = 20
	cG = ba
	cH = ba
	goto s
u:
	aa = 9357320
	goto q
ai:
	eV = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = W
	R = X
	S = eV
	T = Z
	goto f
aj:
	eU = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = eU
	R = X
	S = Y
	T = Z
	goto f
ak:
	aT = 0
	ag = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	if ag == aT {
		u = aT
		goto l
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+16)))
	bN = 514
	if bM&bN != bN {
		goto v
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+18)))
	if eh != 1 {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	u = ei
l:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ae+I))))
	bO = el
	aU = I
	bP = aT
at:
	bQ = 1
	bR = aU + bQ
	bS = 10
	bT = 48
	aV = base.I32_extend8_s(bO) + bP*bS - bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aU+bQ))))
	if uint32((bU-bT)&255) < uint32(bS) {
		bO = bU
		aU = bR
		bP = aV
		goto at
	}
	if u != 0 {
		goto au
	}
av:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cA = Fn21059(m, bE, eS)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cB
	if cA == cB {
		ac = bR
		Q = W
		R = X
		S = Y
		T = Z
		goto f
	}
	bq = cA
	br = c
	aO = f
	bs = G
	bt = H
	goto p
al:
	bF = V + F<<2
	r = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = Fn21057(m, f, r)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if bG != 0 {
		goto aw
	}
	if r == 0 {
		goto u
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	bL = 514
	if bK&bL != bL {
		goto w
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	if ed != 1 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = ee
	goto k
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(V+F<<2)))
	ac = I
	Q = W
	R = d3
	S = Y
	T = Z
	goto f
aw:
	av = Fn20050(m, r)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if aw&2 == 0 {
		goto x
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	if d6 != 1 {
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	N = d7
h:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if eb == 0 {
		ay = 16
		goto y
	}
	if N == 17 {
		cC = 0
		goto t
	}
	ax = 17
ax:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ax+av))))
	if ec == 0 {
		ay = ax
		goto y
	}
	bI = ax + 1
	if N != bI {
		ax = bI
		goto ax
	}
	cC = 0
	goto t
x:
	if aw&16 != 0 {
		goto ay
	}
	if aw&1 != 0 {
		N = 0
		goto h
	}
	d9 = Fn20054(m, r, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	N = d9
	goto h
ay:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aw&1024 == 0 {
		N = bH
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	N = d8 + bH
	goto h
y:
	bJ = 16
	cD = ay + av + 1
	cE = N + (ay ^ -1)
	cF = 0
	cG = ay - bJ
	cH = av + bJ
	goto s
w:
	if bK&1 != 0 {
		goto u
	}
	ef = Fn19937(m, r, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aJ = ef
	goto k
v:
	if bM&1 != 0 {
		u = 0
		goto l
	}
	ej = Fn19937(m, ag, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	u = ej
	goto l
au:
	bV = Fn28022(m, u)
	a = m.M
	bW = 7
	em = Fn19928(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em != 0 {
		l = bW
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	ar = base.I64_extend_i32_u(bV)
	s = Fn19930(m, ar<<2|1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if s == 0 {
		l = bW
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	ep = base.B2i32(af == 71)
	if af == 71 {
		goto az
	}
	bX = 95
aA:
	if af == 71 {
		goto aB
	}
	bY = 37
aC:
	bZ = 0
	if af == 71 {
		goto aD
	}
	aW = bZ
aE:
	b0 = 0
	dN = 0
	z = b0
	J = bZ
	K = b0
aF:
	if dN == ar {
		goto i
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(z+u))))
	if aW == aX {
		goto i
	}
	if aX == bX {
		goto i
	}
	if aX == bY {
		goto i
	}
	a8 = z + 1
	cu = J
	aI = K
aG:
	dR = base.I64_extend_i32_s(a8)
	if dR <= ar {
		dN = dR
		z = a8
		J = cu
		K = aI
		goto aF
	}
	if 0 < aI {
		goto aH
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cz
	a9 = cz
aI:
	eI = *(*int32)(unsafe.Add(a, _consts[44]))
	if eI != 0 {
		goto aJ
	}
aK:
	eQ = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[eQ].(func(*base.Module, int32))(m, s)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if a9 != 0 {
		l = a9
		i = c
		n = f
		o = G
		p = H
		goto c
	}
	goto av
az:
	bX = 42
	goto aA
aB:
	bY = 63
	goto aC
aD:
	aW = 91
	goto aE
i:
	az = z - J
	if az <= 0 {
		a6 = K
		goto z
	}
	b1 = J + u
	b2 = 3
	b3 = az & b2
	aA = 0
	b4 = z + (J ^ -1)
	if uint32(b2) <= uint32(b4) {
		goto aL
	}
	b6 = aA
	b7 = aA
aM:
	b8 = b6
	a1 = u + (b7 + J)
	b9 = b3
aN:
	eu = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	ca = b8 + base.B2i32(-65 < eu)
	cb = 1
	cc = b9 - cb
	if cc != 0 {
		b8 = ca
		a1 = a1 + cb
		b9 = cc
		goto aN
	}
	cd = ca
aO:
	if uint32(cd) < 3 {
		a6 = K
		goto z
	}
	ev = 34
	*(*uint8)(unsafe.Add(a, uint32(s+K))) = uint8(ev)
	ce = 1
	cf = K + ce
	if az&ce != 0 {
		goto aP
	}
	a2 = cf
	a3 = J
aQ:
	if b4 != 0 {
		goto aR
	}
	a5 = a2
aS:
	ez = 8226
	*(*uint16)(unsafe.Add(a, uint32(a5+s))) = uint16(ez)
	a6 = a5 + 2
z:
	cr = z + u
	eA = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	if aW != eA {
		aH = z
		goto m
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(cr+1))))
	if eB == 94 {
		goto aT
	}
	cs = 2
aU:
	a7 = cs + z
	dO = base.I64_extend_i32_s(a7)
	if ar <= dO {
		aH = a7
		goto m
	}
	dP = dO
	aG = a7
aV:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aG+u))))
	if eC == 93 {
		aH = aG
		goto m
	}
	dQ = dP + 1
	if dQ < ar {
		dP = dQ
		aG = aG + 1
		goto aV
	}
	aH = bV
m:
	ct = aH + 1
	a8 = ct
	cu = ct
	aI = a6
	goto aG
aL:
	b5 = aA
	aY = aA
aW:
	aB = aY + b1
	eq = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	aC = -65
	er = int32(*(*int8)(unsafe.Add(a, uint32(aB+1))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(aB+2))))
	et = int32(*(*int8)(unsafe.Add(a, uint32(aB+3))))
	aZ = b5 + base.B2i32(aC < eq) + base.B2i32(aC < er) + base.B2i32(aC < es) + base.B2i32(aC < et)
	a0 = aY + 4
	if az&2147483644 != a0 {
		b5 = aZ
		aY = a0
		goto aW
	}
	if b3 == 0 {
		cd = aZ
		goto aO
	}
	b6 = aZ
	b7 = a0
	goto aM
aP:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(cf+s))) = uint8(cg)
	ch = K + 2
	if cg == 34 {
		goto aX
	}
	ci = ch
aY:
	a2 = ci
	a3 = J + 1
	goto aQ
aX:
	ew = 34
	*(*uint8)(unsafe.Add(a, uint32(ch+s))) = uint8(ew)
	ci = K + 3
	goto aY
aR:
	aD = a2
	aE = a3 + u
	cj = z - a3
aZ:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD+s))) = uint8(ck)
	cl = aD + 1
	if ck == 34 {
		goto a0
	}
	aF = cl
a1:
	cm = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cm))))
	*(*uint8)(unsafe.Add(a, uint32(aF+s))) = uint8(cn)
	co = aF + cm
	if cn == 34 {
		goto a2
	}
	a4 = co
a3:
	cp = 2
	cq = cj - cp
	if cq != 0 {
		aD = a4
		aE = aE + cp
		cj = cq
		goto aZ
	}
	a5 = a4
	goto aS
a0:
	ex = 34
	*(*uint8)(unsafe.Add(a, uint32(cl+s))) = uint8(ex)
	aF = aD + 2
	goto a1
a2:
	ey = 34
	*(*uint8)(unsafe.Add(a, uint32(co+s))) = uint8(ey)
	a4 = aF + 2
	goto a3
aT:
	cs = 3
	goto aU
aH:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+68))
	switch cv {
	case 0:
		cx = cv
		cy = aV
		goto a4
	case 1:
		goto a5
	default:
		cw = aV
	}
a6:
	cx = 1
	cy = cw
a4:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aI))) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(f)+160))
	eG = Fn21058(m, f, cx, cy, s, c+68, eF)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	a9 = eG
	goto aI
a5:
	eD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cw = eD
	goto a6
aJ:
	eJ = *(*int32)(unsafe.Add(a, _consts[46]))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = 25704416
	eN = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = eN - eK
	eO = 25704452
	eP = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eP - 1
	goto aK
ar:
	cJ = aJ
	goto as
ao:
	O = aa
a7:
	ab = O + 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cU == 32 {
		O = ab
		goto a7
	}
	cV = cU
	ah = 1
a8:
	cW = 32
	if (cV|cW)&255 != cW {
		goto a9
	}
	cX = 3
	*(*int32)(unsafe.Add(a, uint32(bD))) = cX
	switch ah - cX {
	case 0:
		goto ba
	default:
	case 3:
		goto bb
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah - 1
	e6 = Fn19948(m, 8558051, c+32)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6
	P = 1
	goto g
a9:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+ah))))
	cV = e2
	ah = ah + 1
	goto a8
ba:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c3&223 != 73 {
		goto bc
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if c4&223 == 68 {
		goto bd
	}
	c5 = c4
	c6 = 100
be:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[49]))))
	if c6 != e5 {
		goto A
	}
bd:
	hv = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(au)+64)) = hv
	P = 0
	goto g
bb:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cY&223 != 82 {
		ai = cY
		aj = 114
		goto j
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	if cZ&223 != 69 {
		ai = cZ
		aj = 101
		goto j
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	if c0&223 != 65 {
		ai = c0
		aj = 97
		goto j
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(O+4))))
	if c1&223 != 68 {
		ai = c1
		aj = 100
		goto j
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+5))))
	if c2&223 == 83 {
		goto bf
	}
	ai = c2
	aj = 115
j:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[49]))))
	if aj != e3 {
		goto A
	}
bf:
	e4 = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	hu = int64(*(*int32)(unsafe.Add(a, uint32(e4)+80)))
	*(*int64)(unsafe.Add(a, uint32(au)+64)) = hu
	P = 0
	goto g
bc:
	c5 = c3
	c6 = 105
	goto be
ap:
	fc = *(*int32)(unsafe.Add(a, _consts[44]))
	if fc != 0 {
		goto bg
	}
bh:
	fk = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fk].(func(*base.Module, int32))(m, aa)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+100)) = 0
	goto aq
bg:
	fd = *(*int32)(unsafe.Add(a, _consts[46]))
	fe = m.T0[fd].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = 25704416
	fh = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = fh - fe
	fi = 25704452
	fj = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fj - 1
	goto bh
K:
	e = A
	goto L
M:
	k = A
	goto N
O:
	dS = 9223372036854775807
	if e == 0 {
		D = dS
		goto e
	}
	fm = Fn20107(m, e)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 1 {
		D = dS
		goto e
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if bd&36 != 0 {
		goto bi
	}
	if bd&8 != 0 {
		goto bj
	}
	dT = 0
	if bd&18 == 0 {
		D = dT
		goto e
	}
	fo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fo == 0 {
		D = dT
		goto e
	}
	fp = m.G0
	de = 16
	ak = fp - de
	m.G0 = ak
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	ft = Fn20109(m, fq, ak+8, fr, fs)
	a = m.M
	hx = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	m.G0 = ak + de
	D = hx
e:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	bu = int64(-9223372036854775807 - 1)
	B = 40
	if k == 0 {
		h = B
		j = bu
		goto b
	}
	fu = Fn20107(m, k)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if fu != 1 {
		h = B
		j = bu
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	if be&36 != 0 {
		goto bk
	}
	if be&8 != 0 {
		goto bl
	}
	dU = 0
	if be&18 == 0 {
		h = B
		j = dU
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 0 {
		dg = B
		goto T
	}
	h = B
	j = dU
	goto b
bi:
	hw = *(*int64)(unsafe.Add(a, uint32(e)))
	D = hw
	goto e
bj:
	bw = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(bw, float64(-9.223372036854775e+18)) != 0 {
		D = int64(-9223372036854775807 - 1)
		goto e
	}
	if base.F64_gt(bw, float64(9.223372036854775e+18)) != 0 {
		D = 9223372036854775807
		goto e
	}
	D = base.I64_trunc_sat_f64_s(bw)
	goto e
bk:
	hy = *(*int64)(unsafe.Add(a, uint32(k)))
	h = B
	j = hy
	goto b
bl:
	bx = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(bx, float64(-9.223372036854775e+18)) != 0 {
		h = B
		j = bu
		goto b
	}
	if base.F64_gt(bx, float64(9.223372036854775e+18)) == 0 {
		h = B
		j = base.I64_trunc_sat_f64_s(bx)
		goto b
	}
	h = B
	j = 9223372036854775807
	goto b
P:
	hz = *(*int64)(unsafe.Add(a, uint32(e)))
	E = hz
	goto d
Q:
	by = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(by, float64(-9.223372036854775e+18)) != 0 {
		E = int64(-9223372036854775807 - 1)
		goto d
	}
	if base.F64_gt(by, float64(9.223372036854775e+18)) != 0 {
		E = 9223372036854775807
		goto d
	}
	E = base.I64_trunc_sat_f64_s(by)
	goto d
R:
	hB = *(*int64)(unsafe.Add(a, uint32(k)))
	h = C
	j = hB
	goto b
S:
	bz = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(bz, float64(-9.223372036854775e+18)) != 0 {
		h = C
		j = bv
		goto b
	}
	if base.F64_gt(bz, float64(9.223372036854775e+18)) == 0 {
		h = C
		j = base.I64_trunc_sat_f64_s(bz)
		goto b
	}
	h = C
	j = 9223372036854775807
	goto b
U:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if dj != 0 {
		goto bm
	}
	dk = 40
bn:
	hD = *(*int64)(unsafe.Add(a, uint32(an+dk)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	fP = *(*int32)(unsafe.Add(a, uint32(an)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	if dj != 0 {
		goto bo
	}
	dl = 32
bp:
	hE = *(*int64)(unsafe.Add(a, uint32(an+dl)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hE
	fQ = Fn21062(m, w, b, aK)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	l = fQ
	i = g
	n = q
	o = x
	p = y
	goto c
bm:
	dk = 32
	goto bn
bo:
	dl = 40
	goto bp
B:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dM
	g5 = Fn19948(m, 8572616, g+16)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g7)+8)) = g5
	l = 1
	i = g
	n = q
	o = x
	p = y
	goto c
V:
	if U != 0 {
		goto bq
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if dp != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9177298
C:
	if bc&32 != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	gR = Fn21062(m, w, b, aK)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	l = gR
	i = g
	n = q
	o = x
	p = y
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f2 | 16
	goto C
bt:
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	dq = f0
	dr = f1
	goto D
bq:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(U)+16)))
	dm = 514
	if bh&dm != dm {
		goto E
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(U)+18)))
	if fT != 1 {
		goto E
	}
	fU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aL = fU
bu:
	if aL != 0 {
		goto bv
	}
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(U)+16)))
	dn = fX
bw:
	bi = 0
	if int64(1)<<(uint(base.I64_extend_i32_u(dn))%64)&-6148914691236517206 == 0 {
		dq = bi
		dr = bi
		goto D
	}
	dM = bi
	goto B
bv:
	do = Fn21063(m, aL, g+76, g+72)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	switch do {
	case 0:
		goto bt
	case 1:
		dM = aL
		goto B
	default:
		l = do
		i = g
		n = q
		o = x
		p = y
		goto c
	}
E:
	if bh&1 != 0 {
		dn = bh
		goto bw
	}
	fV = Fn19937(m, U, 1)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	aL = fV
	goto bu
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fZ
	goto C
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	f3 = m.G0
	v = f3 - 32
	m.G0 = v
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ds != 0 {
		goto bx
	}
	bk = 0
by:
	dt = 2
	f6 = base.I32_div_s(bk+dt, dt)
	du = 7
	f7 = Fn19928(m)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 != 0 {
		aN = du
		goto n
	}
	bl = f6<<3 + 20
	L = Fn19930(m, base.I64_extend_i32_u(bl))
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if L == 0 {
		aN = du
		goto n
	}
	if bl != 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bk
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if aK != 0 {
		goto bB
	}
	dw = 9127513
bC:
	*(*int32)(unsafe.Add(a, uint32(v+24))) = dw
	if bj != 0 {
		goto bD
	}
	dx = 9357320
bE:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = dx
	if bj != 0 {
		goto bF
	}
	dy = 9357320
bG:
	*(*int32)(unsafe.Add(a, uint32(v+16))) = dy
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f4
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(v))) = ga
	dz = 0
	gb = m.G0
	d = gb - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	gc = Fn19928(m)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	if gc != 0 {
		goto bH
	}
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(bm)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 48
	Fn19933(m, d+24, 8580157, v)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dA == 0 {
		goto o
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(dA+gf))) = uint8(dB)
	gg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if gg == dB {
		goto o
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	if gh&4 != 0 {
		goto o
	}
	gi = Fn19946(m, d+24)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ap = gi
bI:
	if ap == 0 {
		goto bJ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ao)))
	dC = 0
	dD = Fn19971(m, gl, ap, -1, 129, dC, d+20, dC)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if dD != 0 {
		goto bK
	}
bL:
	gs = *(*int32)(unsafe.Add(a, _consts[44]))
	if gs != 0 {
		goto bM
	}
bN:
	gA = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[gA].(func(*base.Module, int32))(m, ap)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = dD
	bn = gC
F:
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	m.G0 = d + 128
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if aM == 0 {
		goto bO
	}
	dG = aM
bP:
	gE = *(*int32)(unsafe.Add(a, uint32(L)))
	gF = Fn19978(m, gE)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, _consts[44]))
	if gH != 0 {
		goto bQ
	}
bR:
	gP = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[gP].(func(*base.Module, int32))(m, L)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = dG
n:
	m.G0 = v + 32
	l = aN
	i = g
	n = q
	o = x
	p = y
	goto c
bx:
	f5 = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	bk = f5
	goto by
bz:
	base.MemoryFill(m, L, int32(0), bl)
	goto bA
bB:
	dw = 9127435
	goto bC
bD:
	dx = bj
	goto bE
bF:
	dy = 9299655
	goto bG
bH:
	aM = 7
	bn = dz
	goto F
o:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ap = gk
	goto bI
bJ:
	aM = 7
	bn = 0
	goto F
bK:
	gn = *(*int32)(unsafe.Add(a, uint32(ao)))
	gp = Fn19995(m, gn)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gp
	Fn21098(m, ao, 8580673, d)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto bL
bM:
	gt = *(*int32)(unsafe.Add(a, _consts[46]))
	gu = m.T0[gt].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = 25704416
	gx = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = gx - gu
	gy = 25704452
	gz = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gz - 1
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = b
	dE = Fn21069(m, b)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = dF
	if dE == dF {
		aN = 0
		goto n
	}
	dG = dE
	goto bP
bQ:
	gI = *(*int32)(unsafe.Add(a, _consts[46]))
	gJ = m.T0[gI].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = 25704416
	gM = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = gM - gJ
	gN = 25704452
	gO = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gO - 1
	goto bR
W:
	gU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = gU
	Fn21064(m, w, 8760162, g)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	l = 1
	i = g
	n = q
	o = x
	p = y
	goto c
X:
	dH = 6
	goto Y
Z:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = base.B2i32(gW != 0)
	goto aa
ab:
	gY = Fn20098(m, dL, 1, A)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto ac
ad:
	ha = *(*int32)(unsafe.Add(a, _consts[44]))
	if ha != 0 {
		goto bS
	}
bT:
	hi = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[hi].(func(*base.Module, int32))(m, bp)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto ae
bS:
	hb = *(*int32)(unsafe.Add(a, _consts[46]))
	hc = m.T0[hb].(func(*base.Module, int32) int32)(m, bp)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = 25704416
	hf = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = hf - hc
	hg = 25704452
	hh = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = hh - 1
	goto bT
af:
	hl = *(*int32)(unsafe.Add(a, _consts[46]))
	hm = m.T0[hl].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = 25704416
	hp = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = hp - hm
	hq = 25704452
	hr = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = hr - 1
	goto ag
}
func Fn22075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var F, hS, bN, hT, g, ak, dW, bO, av, bP, dX, bQ, bR, dY, hU, hV int32
	var hW, dZ, d0, d1, d2, hX, bS, hY, aw, bT, d3, bU, bV, d4, hZ, h0 int32
	var h1, d5, d6, d7, d8, h2, bW, d9, h3, h4, h5, h6, al, h7, ea, h8 int32
	var h9, ia, ib, eb, ic, id, ie, ec, ig, ed, bX, ee, ih, ii, ef, bY int32
	var ij, ax, eg, ik, il, im, in, io, am, ay, bZ, eh, b0, b1, ei, ip int32
	var iq, ir, ej, ek, el, em, is, b2, az, b3, en, b4, b5, eo, it, iu int32
	var iv, ep, eq, er, es, iw, b6, ix, iy, b7, aA, b8, b9, ca, cb, et int32
	var iz, iA, iB, eu, cc, cd, aB, ev, ce, cf, cg, iC, iD, iE, aC, iF int32
	var iG, ch, aD, ci, cj, ck, cl, ew, iH, iI, iJ, ex, cm, cn, aE, ey int32
	var co, cp, cq, iK, iL, iM, aF, cr, ez, iN, eA, W, eB, eC, iO, iP int32
	var cs, P, iQ, l, ct, eD, aG, eE, cu, aH, X, Y, an, eF, eG, aI int32
	var eH, cv, cw, cx, cy, aJ, cz, eI, iR, aK, iS, eJ, h, cA, A, n int32
	var eK, eL, t, p, iT, cB, aL, eM, iU, cC, aM, eN, iV, cD, aN, eO int32
	var iW, eP, cE, cF, eQ, aO, ao, iX, cG, aP, iY, cH, aQ, iZ, cI, aR int32
	var i0, eR, cJ, eS, aS, aT, Z, aa, ab, i1, eT, eU, v, w, B, ap int32
	var i2, cK, eV, cL, eW, ac, ad, aU, aV, aW, eX, aX, eY, aY, cM, cN int32
	var aZ, cO, cP, eZ, i3, G, a0, ae, aq, i4, Q, af, cQ, e0, cR, a1 int32
	var a2, a3, e1, e2, i5, a4, e3, i6, e4, i7, e5, i8, cS, cT, cU, e6 int32
	var a5, i9, ja, cV, e7, f, jb, jc, r, jd, e8, a6, e9, je, jf, jg int32
	var jh, fa, cW, ji, jj, ar, fb, jk, fc, jl, jm, e, jn, fd, jo, fe int32
	var ff, cX, jp, jq, fg, jr, cY, js, jt, fh, cZ, fi, ju, jv, jw, jx int32
	var jy, fj, c0, jz, jA, fk, jB, jC, b, jD, jE, jF, jG, jH, fl, fm int32
	var jI, ag, jJ, jK, jL, a7, d, fn, fo, fp, jM, fq, fr, fs, jN, jO int32
	var c1, ft, fu, jP, c2, c3, fv, jQ, fw, c4, ah, jR, jS, fx, c5, fy int32
	var c6, c7, c8, c9, fz, jT, jU, jV, fA, da, db, a8, fB, dc, dd, de int32
	var jW, jX, jY, a9, jZ, j, j0, ba, fC, j1, fD, fE, j2, fF, j3, ai int32
	var df, fG, fH, j4, bb, j5, R, fI, fJ, fK, j6, bc, j7, j8, fL, j9 int32
	var fM, ka, fN, kb, fO, bd, kc, kd, be, ke, kf, bf, kg, fP, bg, kh int32
	var ki, bh, kj, kk, kl, bi, km, kn, ko, bj, kp, kq, bk, kr, ks, bl int32
	var kt, ku, kv, bm, kw, dg, kx, ky, bn, kz, kA, fQ, kB, kC, kD, kE int32
	var bo, kF, kG, kH, bp, kI, fR, kJ, bq, kK, fS, kL, br, kM, kN, kO int32
	var bs, kP, kQ, kR, bt, kS, kT, kU, bu, kV, bv, kW, kX, fT, kY, fU int32
	var kZ, k0, fV, fW, fX, k1, fY, fZ, f0, k2, k3, dh, f1, f2, k4, di int32
	var dj, f3, k5, f4, dk, f5, k6, f6, f7, f8, k7, f9, ga, gb, k8, k9 int32
	var dl, gc, gd, la, dm, dn, ge, lb, gf, do, gg, bw, lc, gh, ld, bx int32
	var le, gi, gj, gk, lf, gl, gm, gn, lg, lh, dp, gp, gq, li, dq, dr int32
	var gr, lj, gs, ds, gt, lk, gu, gv, gw, ll, gx, gy, gz, lm, ln, dt int32
	var gA, gB, lo, du, dv, gC, lp, gD, dw, gE, by, lq, gF, gG, gH, lr int32
	var gI, gJ, gK, ls, lt, dx, gL, gM, lu, dy, dz, gN, lv, gO, dA, gP int32
	var lw, gQ, gR, gS, lx, gT, gU, gV, ly, lz, dB, gW, gX, lA, dC, dD int32
	var gY, lB, gZ, dE, g0, bz, lC, lD, lE, bA, lF, g1, lG, bB, lH, g2 int32
	var lI, bC, lJ, g3, g4, g5, lK, g6, g7, g8, lL, lM, dF, g9, ha, lN int32
	var dG, dH, hb, lO, hc, dI, hd, lP, he, hf, hg, lQ, hh, hi, hj, lR int32
	var lS, dJ, hk, hl, lT, dK, dL, hm, lU, hn, dM, ho, bD, lV, lW, lX int32
	var lY, lZ, as, l9, ma, hp, mb, mc, md, me, mf, mg, mh, mi, mj, mk int32
	var c, ml, mm, mn, mo, mp, mq, bE, mr, ms, mt, mu, mv, S, hq, dN int32
	var hr, mw, hs, mx, my, bF, J, mz, bG, mA, ht, hu, at, dO, dP, hv int32
	var mB, hw, mC, q, mD, hx, hy, mE, hz, mF, mG, hA, mH, dQ, mI, hB int32
	var hC, dR, hD, mJ, mK, bH, hE, bI, mL, hF, mM, mN, hG, bJ, bK, dS int32
	var bL, dT, mO, dU, hH, mP, hI, hJ, mQ, hK, T, U, V, mR, mS, hL int32
	var mT, o, C, K, L, N, x, bM, D, mU, mV, mW, mX, dV, aj, au int32
	var mY, hM, mZ, m0, m1, m2, hN, m3, s, H, u, I, E, k, i, O int32
	var m4, m5, m6, m7, m8, m9, na, nb, hO, hP, nc, nd, y, z int32
	var hQ, ne, nf, ng, nh, hR int64
	_ = lY
	F = l1
	hS = l3
	bN = 0
	hT = m.G0
	g = hT - 80
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l8))) = bN
	*(*int32)(unsafe.Add(a, uint32(l7))) = bN
	if l4 != 0 {
		goto au
	}
	ak = 6
av:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bO = Fn28022(m, dW)
	a = m.M
	if uint32(bO) < 7 {
		goto C
	}
	av = dW + bO - 6
	bP = 8673410
	if av == 0 {
		goto aw
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dX != 0 {
		goto ax
	}
	d2 = bP
ay:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	bS = base.B2i32(hX == 0)
D:
	if bS == 0 {
		goto az
	}
aA:
	d9 = 0
	Fn21514(m, l0, 9248959, d9)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	s = l0
	H = F
	u = l2
	I = 0
	E = l8
	k = ak
	i = g
	O = d9
g:
	if k == 0 {
		goto E
	}
	if k == 81 {
		goto E
	}
	Fn22058(m, s, E)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if uint32(k-5) <= 1 {
		goto aB
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	na = int32(*(*uint16)(unsafe.Add(a, uint32(u)+20)))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = na
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = m9
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	Fn21514(m, s, 8431185, i+16)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	y = k
	z = i
d:
	m.G0 = z + 80
	return y
au:
	ak = 5
	goto av
C:
	h4 = Fn22053(m, l0, F, l2, l8)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if h6 != 0 {
		goto aC
	}
	if h4 != 0 {
		goto aD
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = bX
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = bX
	ee = F & 3
	if ee == bX {
		goto n
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ii = m.G0
	ef = 16
	bY = ii - ef
	m.G0 = bY
	ij = Fn22176(m, 1, ih, bY+12)
	a = m.M
	m.G0 = bY + ef
	if 0 < ij {
		goto aE
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ay = Fn28022(m, am)
	a = m.M
	bZ = 8438768
	if am == 0 {
		goto aF
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eh != 0 {
		goto aG
	}
	em = bZ
aH:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	b2 = base.B2i32(is == 0)
F:
	if b2 != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b3 = 9217352
	if az == 0 {
		goto aI
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if en != 0 {
		goto aJ
	}
	es = b3
aK:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	b6 = base.B2i32(iw == 0)
G:
	if b6 != 0 {
		goto u
	}
	if uint32(ay) < 10 {
		goto n
	}
	ix = 8438767
	iy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b7 = 10
	aA = iy + ay - b7
	if aA == 0 {
		goto aL
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if b8 == 0 {
		goto aM
	}
	b9 = 8438768
	ca = aA
	cb = b7
	et = b8
aN:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[51]))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[51]))))
	if iz != iB {
		goto aO
	}
	eu = 1
	cc = ca + eu
	cd = cb - eu
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if aB == 0 {
		ce = cc
		cf = aB
		cg = cd
		goto H
	}
	ev = 1
	if cb != ev {
		b9 = b9 + ev
		ca = cc
		cb = cd
		et = aB
		goto aN
	}
	ce = cc
	cf = aB
	cg = cd
H:
	if cg == 0 {
		goto aP
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[51]))))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iD)+uint32(_consts[51]))))
	aC = base.B2i32(iC == iE)
v:
	if aC != 0 {
		goto u
	}
	if ay == 10 {
		goto n
	}
	iF = 9217351
	iG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ch = 11
	aD = iG + ay - ch
	if aD == 0 {
		goto aQ
	}
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if ci == 0 {
		goto aR
	}
	cj = 9217352
	ck = aD
	cl = ch
	ew = ci
aS:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[51]))))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+uint32(_consts[51]))))
	if iH != iJ {
		goto aT
	}
	ex = 1
	cm = ck + ex
	cn = cl - ex
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if aE == 0 {
		co = cm
		cp = aE
		cq = cn
		goto I
	}
	ey = 1
	if cl != ey {
		cj = cj + ey
		ck = cm
		cl = cn
		ew = aE
		goto aS
	}
	co = cm
	cp = aE
	cq = cn
I:
	if cq == 0 {
		goto aU
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[51]))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[51]))))
	aF = base.B2i32(iK == iM)
w:
	if aF == 0 {
		goto n
	}
u:
	cr = 0
	ez = Fn22073(m, l0)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if ez != 0 {
		T = ez
		U = cr
		V = cr
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	W = Fn28022(m, eA)
	a = m.M
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	eC = 8
	iO = (eB<<(uint(eC)%32) | int32(uint32(eB)>>(uint(eC)%32))) & 65535
	iP = 9206823
	cs = g + 76
	P = 0
	iQ = m.G0
	l = iQ - 16
	m.G0 = l
	switch P {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
		f = -1
	}
c:
	m.G0 = l + 16
	if f <= 0 {
		goto J
	}
	jb = *(*int32)(unsafe.Add(a, uint32(g)+76))
	jc = *(*int32)(unsafe.Add(a, _consts[53]))
	r = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, 1, W+49)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if r == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = jb
	*(*uint16)(unsafe.Add(a, uint32(r)+34)) = uint16(iO)
	e8 = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+32)) = uint16(e8)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 16
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 25769803782
	*(*int64)(unsafe.Add(a, uint32(r))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = r + 32
	a6 = r + 48
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a6
	e9 = W + e8
	if uint32(W) < uint32(e9) {
		goto aX
	}
	if e9 != 0 {
		goto aY
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = r
	dU = cr
L:
	hH = Fn22054(m, l0, F, g+72, l2)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = hH
	hI = 0
	if hH != 0 {
		goto aZ
	}
	hJ = 27
a0:
	o = l0
	C = F
	K = l2
	L = l8
	N = dU
	x = g
	bM = hI
	D = hJ
M:
	if N != 0 {
		goto a1
	}
	dV = bM
a2:
	if o != 0 {
		aj = dV
		goto N
	}
	s = o
	H = C
	u = K
	I = 1
	E = L
	k = D
	i = x
	O = dV
	goto g
aw:
	bS = base.B2i32(av|bP == 0)
	goto D
ax:
	bQ = av + 1
	bR = bP
	dY = dX
a3:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[51]))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+uint32(_consts[51]))))
	if hU != hW {
		goto a4
	}
	dZ = 1
	d0 = bR + dZ
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if d1 != 0 {
		bQ = bQ + dZ
		bR = d0
		dY = d1
		goto a3
	}
	d2 = d0
	goto ay
a4:
	bS = 0
	goto D
az:
	hY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = hY + bO - 7
	bT = 9219994
	if aw == 0 {
		goto a5
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if d3 != 0 {
		goto a6
	}
	d8 = bT
a7:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	bW = base.B2i32(h2 == 0)
O:
	if bW == 0 {
		goto C
	}
	goto aA
a5:
	bW = base.B2i32(aw|bT == 0)
	goto O
a6:
	bU = aw + 1
	bV = bT
	d4 = d3
a8:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[51]))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+uint32(_consts[51]))))
	if hZ != h1 {
		goto a9
	}
	d5 = 1
	d6 = bV + d5
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if d7 != 0 {
		bU = bU + d5
		bV = d6
		d4 = d7
		goto a8
	}
	d8 = d6
	goto a7
a9:
	bW = 0
	goto O
a:
	return 0
aC:
	al = 0
	if l0 == al {
		y = al
		z = g
		goto d
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if h7&8 == 0 {
		y = al
		z = g
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ea != 0 {
		goto ba
	}
bb:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h9
	Fn21517(m, l0, 8844117, g - -64)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	y = al
	z = g
	goto d
ba:
	h8 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if h8 <= 0 {
		y = al
		z = g
		goto d
	}
	goto bb
aD:
	if l0 == 0 {
		goto x
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ib&8 == 0 {
		goto x
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eb != 0 {
		goto bc
	}
bd:
	Fn21517(m, l0, 8395186, 0)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
x:
	ie = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ie
	if l4 != 0 {
		goto be
	}
	ec = 8439155
bf:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ec
	Fn21514(m, l0, 8571625, g+48)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ed = 0
	s = l0
	H = F
	u = l2
	I = ed
	E = l8
	k = ak
	i = g
	O = ed
	goto g
bc:
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if ic <= 0 {
		goto x
	}
	goto bd
be:
	ec = 8390224
	goto bf
h:
	mR = *(*int32)(unsafe.Add(a, uint32(l8)))
	if mR != 0 {
		goto bg
	}
	hL = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if hL == 0 {
		goto P
	}
	Fn21426(m, hL)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
P:
	o = l0
	C = F
	K = l2
	L = l8
	N = U
	x = g
	bM = V
	D = T
	goto M
bh:
	mQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	if mQ != 0 {
		goto bi
	}
	hK = 81
bj:
	o = l0
	C = F
	K = l2
	L = l8
	N = bL
	x = g
	bM = dT
	D = hK
	goto M
Q:
	if dS != 0 {
		T = dS
		U = bL
		V = dT
		goto h
	}
	mO = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if mO == 0 {
		goto bh
	}
	dU = bL
	goto L
o:
	T = bJ
	U = 0
	V = bK
	goto h
J:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = hG
	bJ = 27
	bK = hG
	goto o
n:
	jg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jh = m.G0
	fa = 16
	cW = jh - fa
	m.G0 = cW
	ji = Fn22176(m, 1, jg, cW+12)
	a = m.M
	m.G0 = cW + fa
	if l6 == 0 {
		goto y
	}
	if 0 < ji {
		goto y
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1034)))
	if jj&128 == 0 {
		goto y
	}
	ar = 0
	fb = Fn22073(m, l0)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if fb != 0 {
		T = fb
		U = ar
		V = ar
		goto h
	}
	fc = 27
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jl == 0 {
		bJ = fc
		bK = ar
		goto o
	}
	jm = *(*int32)(unsafe.Add(a, _consts[53]))
	e = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, 1, 80)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if e == 0 {
		bJ = fc
		bK = ar
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jo = *(*int32)(unsafe.Add(a, uint32(fd)+484))
	fe = 1
	ff = jo + fe
	if ff != 0 {
		goto bk
	}
	cX = fe
bl:
	*(*int32)(unsafe.Add(a, uint32(fd)+484)) = cX
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cX
	Fn21755(m, e+4, l2)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+70)) = uint8(hS)
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(F)
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if l4 != 0 {
		goto bm
	}
	fg = 0
bn:
	jr = jq&251 | fg
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(jr)
	cY = l0 + 1056
	Fn22200(m, cY)
	a = m.M
	ng = *(*int64)(unsafe.Add(a, uint32(cY)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = nh
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l5
	js = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jt = m.G0
	fh = 16
	cZ = jt - fh
	m.G0 = cZ
	fi = Fn22176(m, 1, js, cZ+12)
	a = m.M
	m.G0 = cZ + fh
	ju = base.B2i32(0 < fi)
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	jw = ju | jv&254
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(jw)
	if 0 < fi {
		goto bo
	}
bp:
	jC = m.G0
	b = jC - 448
	m.G0 = b
	jD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if jD != 0 {
		goto bq
	}
br:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if fl == 0 {
		goto bs
	}
	fm = 4
	if fl&fm != 0 {
		S = fm
		goto i
	}
	jI = *(*int32)(unsafe.Add(a, _consts[53]))
	ag = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, 1, 16)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	if ag == 0 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = -1
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if jK&1 == 0 {
		S = 0
		goto i
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(jL)+4))
	d = l0 + 780
	fn = 54
	fo = 0
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(jM)+uint32(_consts[54]))))
	fr = fq & fn
	fs = *(*int32)(unsafe.Add(a, uint32(fp+fr<<2)))
	if fs == fo {
		goto bu
	}
	jN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = fr
	ft = fs
	fu = fo
bv:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c1+jN))))
	if jP == fn {
		c4 = ft
		goto R
	}
	c2 = 0
	c3 = (c1 + 1) & fq
	fv = *(*int32)(unsafe.Add(a, uint32(fp+c3<<2)))
	if fv == c2 {
		c4 = c2
		goto R
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c3+jO))))
	fw = fu + 1
	if uint32(fw&255) <= uint32(jQ) {
		c1 = c3
		ft = fv
		fu = fw
		goto bv
	}
	c4 = c2
R:
	ah = c4
bw:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+64))
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fx
	c5 = 9158727
	fy = 5
	if ah == fx {
		goto bx
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if c6 == 0 {
		goto by
	}
	c7 = ah + 1
	c8 = c5
	c9 = fy
	fz = c6
bz:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[51]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+uint32(_consts[51]))))
	if jT != jV {
		goto bA
	}
	fA = 1
	da = c8 + fA
	db = c9 - fA
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if a8 == 0 {
		dc = da
		dd = a8
		de = db
		goto S
	}
	fB = 1
	if c9 != fB {
		c7 = c7 + fB
		c8 = da
		c9 = db
		fz = a8
		goto bz
	}
	dc = da
	dd = a8
	de = db
S:
	if de == 0 {
		goto bB
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[51]))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(jX)+uint32(_consts[51]))))
	a9 = base.B2i32(jW == jY)
z:
	*(*int32)(unsafe.Add(a, uint32(ag))) = -1
	jZ = *(*int32)(unsafe.Add(a, _consts[53]))
	j = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, 1, 304)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if j == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+296)) = jR
	ba = j + 276
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = 3000
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
	fC = Fn28022(m, a7)
	a = m.M
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+fC-1))))
	if j1 == 46 {
		goto bD
	}
	fD = 18
bE:
	if uint32(fD+fC) <= 272 {
		goto bF
	}
	fL = 13
bG:
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	Fn21514(m, l0, 9007439, b)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
bH:
	c = 27
b:
	Fn21997(m, b+444)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(j)+272))
	Fn21936(m, mm)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	Fn21972(m, ba)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[mp].(func(*base.Module, int32))(m, j)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	bE = c
T:
	mr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if mr == 0 {
		S = bE
		goto i
	}
	Fn22061(m, l0, e)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	mu = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[mu].(func(*base.Module, int32))(m, mt)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	S = bE
i:
	m.G0 = b + 448
	dS = S
	bL = e
	dT = ar
	goto Q
aE:
	ax = 0
	eg = Fn22073(m, l0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if eg != 0 {
		T = eg
		U = ax
		V = ax
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	in = Fn21428(m, il, im, g+72)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dS = in
	bL = ax
	dT = ax
	goto Q
aF:
	b2 = base.B2i32(am|bZ == 0)
	goto F
aG:
	b0 = am + 1
	b1 = bZ
	ei = eh
bI:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[51]))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+uint32(_consts[51]))))
	if ip != ir {
		goto bJ
	}
	ej = 1
	ek = b1 + ej
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if el != 0 {
		b0 = b0 + ej
		b1 = ek
		ei = el
		goto bI
	}
	em = ek
	goto aH
bJ:
	b2 = 0
	goto F
aI:
	b6 = base.B2i32(az|b3 == 0)
	goto G
aJ:
	b4 = az + 1
	b5 = b3
	eo = en
bK:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[51]))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+uint32(_consts[51]))))
	if it != iv {
		goto bL
	}
	ep = 1
	eq = b5 + ep
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if er != 0 {
		b4 = b4 + ep
		b5 = eq
		eo = er
		goto bK
	}
	es = eq
	goto aK
bL:
	b6 = 0
	goto G
aL:
	aC = base.B2i32(ix|aA == 0) & 1
	goto v
aM:
	ce = aA
	cf = b8
	cg = b7
	goto H
aO:
	aC = 0
	goto v
aP:
	aC = 1
	goto v
aQ:
	aF = base.B2i32(iF|aD == 0) & 1
	goto w
aR:
	co = aD
	cp = ci
	cq = ch
	goto I
aT:
	aF = 0
	goto w
aU:
	aF = 1
	goto w
aW:
	hQ = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = hQ
	*(*int64)(unsafe.Add(a, uint32(l))) = hQ
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aK == 0 {
		f = aK
		goto c
	}
	if aK == 58 {
		goto bM
	}
	eJ = iP
bN:
	h = eJ
	cA = aK
	A = P
	n = P
bO:
	eK = 255
	eL = cA & eK
	t = A + l
	if uint32((cA-48)&eK) < 10 {
		goto U
	}
	p = 0
	switch eL - 46 {
	case 0:
		v = p
		w = h
		B = n
		goto e
	default:
		f = p
		goto c
	case 12:
		goto bP
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto U
	}
aV:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ct)
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if eD == ct {
		f = ct
		goto c
	}
	aG = eD
	eE = P
	cu = 9206824
	aH = P
	X = l
	Y = P
bQ:
	if uint32((aG-48)&255) <= 9 {
		goto bR
	}
	cv = 0
	if aG&255 != 46 {
		f = cv
		goto c
	}
	if aH == 0 {
		f = cv
		goto c
	}
	if Y == 4 {
		f = cv
		goto c
	}
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+1)) = uint8(cw)
	cx = cw
	cy = X + 1
	aJ = Y
	cz = cw
V:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if eI != 0 {
		aG = eI
		eE = cx
		cu = cu + 1
		aH = cz
		X = cy
		Y = aJ
		goto bQ
	}
	if aJ < 4 {
		f = 0
		goto c
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = iR
	f = 1
	goto c
bR:
	an = 0
	eF = eE & 255
	if base.B2i32(eF == an)&base.B2i32(aH != an) != 0 {
		f = an
		goto c
	}
	eG = 255
	aI = eF*10 + aG&eG - 48
	if uint32(eG) < uint32(aI) {
		f = an
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aI)
	if aH != 0 {
		cx = aI
		cy = X
		aJ = Y
		cz = 1
		goto V
	}
	if 3 < Y {
		f = an
		goto c
	}
	eH = 1
	cx = aI
	cy = X
	aJ = Y + eH
	cz = eH
	goto V
p:
	ne = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(cs))) = nf
	f = 1
	goto c
j:
	f = 0
	goto c
bM:
	iS = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if iS != 58 {
		goto j
	}
	eJ = 9206824
	goto bN
q:
	if af != 0 {
		goto bS
	}
	if Q == 16 {
		goto p
	}
	goto j
bT:
	Q = A
	af = A + l
	goto q
k:
	if 14 < uint32(A) {
		goto j
	}
	i4 = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(i4)
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(ae)
	Q = A + 2
	af = aq
	goto q
r:
	ae = a0
	aq = t
	goto k
e:
	if 12 < uint32(A) {
		f = v
		goto c
	}
	ap = 0
	i2 = m.G0
	cK = i2 - 16
	*(*uint8)(unsafe.Add(a, uint32(cK)+12)) = uint8(ap)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if eV == ap {
		G = ap
		goto f
	}
	cL = w + 1
	eW = ap
	ac = ap
	ad = cK + 12
	aU = P
	aV = eV
bU:
	if uint32((aV-48)&255) <= 9 {
		goto bV
	}
	aY = 0
	if aU == aY {
		G = aY
		goto f
	}
	if aV != 46 {
		G = aY
		goto f
	}
	if ac == 4 {
		G = aY
		goto f
	}
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+1)) = uint8(cM)
	cN = cM
	aZ = ac
	cO = ad + 1
	cP = cM
W:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if eZ != 0 {
		cL = cL + 1
		eW = cN
		ac = aZ
		ad = cO
		aU = cP
		aV = eZ
		goto bU
	}
	if aZ < 4 {
		G = 0
		goto f
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(t))) = i3
	G = 1
f:
	if G == 0 {
		f = v
		goto c
	}
	Q = A + 4
	af = B
	goto q
bW:
	if eS != 46 {
		f = p
		goto c
	}
	v = p
	w = ao
	B = t
	goto e
l:
	if 14 < uint32(A) {
		goto j
	}
	i1 = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(i1)
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(Z)
	eT = A + 2
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if eU != 0 {
		h = aa
		cA = eU
		A = eT
		n = ab
		goto bO
	}
	Q = eT
	af = ab
	goto q
bP:
	if n != 0 {
		f = p
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aO == 0 {
		goto bT
	}
	ao = h + 1
	if uint32((aO-48)&255) < 10 {
		goto X
	}
	switch aO&255 - 46 {
	case 0:
		v = p
		w = ao
		B = t
		goto e
	default:
		f = p
		goto c
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto X
	}
U:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[58]))))
	cB = iT & 15
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aL == 0 {
		ae = cB
		aq = n
		goto k
	}
	if uint32((aL-48)&255) < 10 {
		goto bX
	}
	eM = 0
	switch aL&255 - 46 {
	case 0:
		v = eM
		w = h
		B = n
		goto e
	default:
		f = eM
		goto c
	case 12:
		Z = cB
		aa = h + 2
		ab = n
		goto l
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
bX:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[58]))))
	cC = iU&15 | cB<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if aM == 0 {
		ae = cC
		aq = n
		goto k
	}
	if uint32((aM-48)&255) < 10 {
		goto bY
	}
	eN = 0
	switch aM&255 - 46 {
	case 0:
		v = eN
		w = h
		B = n
		goto e
	default:
		f = eN
		goto c
	case 12:
		Z = cC
		aa = h + 3
		ab = n
		goto l
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
bY:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[58]))))
	cD = iV&15 | cC<<4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if aN == 0 {
		ae = cD
		aq = n
		goto k
	}
	if uint32((aN-48)&255) < 10 {
		goto bZ
	}
	eO = 0
	switch aN&255 - 46 {
	case 0:
		v = eO
		w = h
		B = n
		goto e
	default:
		f = eO
		goto c
	case 12:
		Z = cD
		aa = h + 4
		ab = n
		goto l
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
bZ:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[58]))))
	eP = iW&15 | cD<<4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if cE == 0 {
		ae = eP
		aq = n
		goto k
	}
	cF = 0
	if uint32((cE-48)&255) < 10 {
		f = cF
		goto c
	}
	eQ = cE & 255
	if eQ == 58 {
		goto b0
	}
	if eQ == 46 {
		v = cF
		w = h
		B = n
		goto e
	}
	f = cF
	goto c
b0:
	Z = eP
	aa = h + 5
	ab = n
	goto l
X:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[58]))))
	cG = iX & 15
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if aP == 0 {
		a0 = cG
		goto r
	}
	if uint32((aP-48)&255) < 10 {
		goto Y
	}
	switch aP&255 - 46 {
	case 0:
		v = p
		w = ao
		B = t
		goto e
	default:
		f = p
		goto c
	case 12:
		goto b1
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto Y
	}
s:
	Z = aS
	aa = aT
	ab = t
	goto l
b1:
	aS = cG
	aT = h + 3
	goto s
Y:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[58]))))
	cH = iY&15 | cG<<4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if aQ == 0 {
		a0 = cH
		goto r
	}
	if uint32((aQ-48)&255) < 10 {
		goto b2
	}
	switch aQ&255 - 46 {
	case 0:
		v = p
		w = ao
		B = t
		goto e
	default:
		f = p
		goto c
	case 12:
		goto b3
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
b2:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58]))))
	cI = iZ&15 | cH<<4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aR == 0 {
		a0 = cI
		goto r
	}
	if uint32((aR-48)&255) < 10 {
		goto Z
	}
	switch aR&255 - 46 {
	case 0:
		v = p
		w = ao
		B = t
		goto e
	default:
		f = p
		goto c
	case 12:
		goto b4
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto Z
	}
b3:
	aS = cH
	aT = h + 4
	goto s
Z:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[58]))))
	eR = i0&15 | cI<<4
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if cJ == 0 {
		a0 = eR
		goto r
	}
	if uint32((cJ-48)&255) < 10 {
		f = p
		goto c
	}
	eS = cJ & 255
	if eS != 58 {
		goto bW
	}
	aS = eR
	aT = h + 6
	goto s
b4:
	aS = cI
	aT = h + 5
	goto s
bV:
	aW = 0
	eX = eW & 255
	if aU&base.B2i32(eX == aW) != 0 {
		G = aW
		goto f
	}
	aX = aV + eX*10 - 48
	if 255 < uint32(aX) {
		G = aW
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aX)
	if aU != 0 {
		cN = aX
		aZ = ac
		cO = ad
		cP = 1
		goto W
	}
	if 3 < ac {
		G = aW
		goto f
	}
	eY = 1
	cN = aX
	aZ = ac + eY
	cO = ad
	cP = eY
	goto W
bS:
	if Q == 16 {
		goto j
	}
	cQ = Q + l - af
	if cQ <= 0 {
		goto p
	}
	e0 = cQ & 3
	cR = Q + l
	if uint32(af-cR) <= 4294967292 {
		goto b5
	}
	cT = 1
b6:
	cU = l - cT + 16
	e6 = e0
	a5 = cR - cT
b7:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(i9)
	ja = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(ja)
	cV = 1
	e7 = e6 - cV
	if e7 != 0 {
		cU = cU - cV
		e6 = e7
		a5 = a5 - cV
		goto b7
	}
	goto p
b5:
	a1 = -1
b8:
	a2 = a1 + l
	a3 = a1 + (cR - 4)
	e1 = 4
	e2 = a3 + e1
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	*(*uint8)(unsafe.Add(a, uint32(a2+16))) = uint8(i5)
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(a4)
	e3 = a3 + 3
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	*(*uint8)(unsafe.Add(a, uint32(a2+15))) = uint8(i6)
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(a4)
	e4 = a3 + 2
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	*(*uint8)(unsafe.Add(a, uint32(a2+14))) = uint8(i7)
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(a4)
	e5 = a3 + 1
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	*(*uint8)(unsafe.Add(a, uint32(a2+13))) = uint8(i8)
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(a4)
	cS = a1 - e1
	if cQ&2147483644+cS != -1 {
		a1 = cS
		goto b8
	}
	if e0 == 0 {
		goto p
	}
	cT = 0 - cS
	goto b6
aX:
	if W != 0 {
		goto b9
	}
ca:
	je = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+W))) = uint8(je)
	goto K
b9:
	base.MemoryCopy(m, a6, eA, W)
	goto ca
aY:
	jf = 0
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(jf)
	goto K
y:
	hq = 0
	if ee == 2 {
		goto cb
	}
	dN = 0
	hr = Fn22073(m, l0)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if hr != 0 {
		T = hr
		U = dN
		V = hq
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	my = m.G0
	bF = my - 16
	m.G0 = bF
	J = Fn12039(m, hs)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if J != 0 {
		goto cc
	}
	bI = 0
cd:
	if l0 == 0 {
		goto t
	}
	if bI != 0 {
		goto t
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mL&8 == 0 {
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hF != 0 {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(bF))) = hs
	Fn21517(m, l0, 8565168, bF)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
t:
	m.G0 = bF + 16
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = bI
	if bI != 0 {
		dU = dN
		goto L
	}
	T = ak
	U = dN
	V = 1
	goto h
bk:
	cX = ff
	goto bl
bm:
	fg = 4
	goto bn
bo:
	jx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jy = m.G0
	fj = 16
	c0 = jy - fj
	m.G0 = c0
	jz = Fn22176(m, 1, jx, c0+12)
	a = m.M
	m.G0 = c0 + fj
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if 0 < jz {
		goto cg
	}
	fk = 0
ch:
	jB = jA&253 | fk
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(jB)
	goto bp
cg:
	fk = 2
	goto ch
bq:
	Fn22061(m, l0, e)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jG = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[jG].(func(*base.Module, int32))(m, jF)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	goto br
bs:
	S = 43
	goto i
bt:
	S = 27
	goto i
bu:
	ah = 0
	goto bw
bx:
	a9 = base.B2i32(ah|c5 == 0) & 1
	goto z
by:
	dc = c5
	dd = c6
	de = fy
	goto S
bA:
	a9 = 0
	goto z
bB:
	a9 = 1
	goto z
bC:
	bE = 27
	goto T
ci:
	fM = Fn21934(m, 0, 8848979)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+272)) = fM
	if fM == 0 {
		goto bH
	}
	fN = Fn21999(m, b+444)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if fN != 0 {
		c = fN
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(fO)+2024)) = 25520832
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ah
	bd = Fn21927(m, fO, 10002, b+432)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	switch bd {
	case 0, 4:
		goto cj
	case 1, 2, 3:
		c = bd
		goto b
	default:
	}
	if bd != 48 {
		c = bd
		goto b
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 8522850
	kd = *(*int32)(unsafe.Add(a, uint32(b)+444))
	be = Fn21927(m, kd, 10238, b+416)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	switch be {
	case 0, 4:
		goto ck
	case 1, 2, 3:
		c = be
		goto b
	default:
	}
	if be != 48 {
		c = be
		goto b
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 14815
	kf = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bf = Fn21927(m, kf, 20011, b+400)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	switch bf {
	case 0, 4:
		goto cl
	case 1, 2, 3:
		c = bf
		goto b
	default:
	}
	if bf != 48 {
		c = bf
		goto b
	}
cl:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fP
	bg = Fn21927(m, fP, 10001, b+384)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	switch bg {
	case 0, 4:
		goto cm
	case 1, 2, 3:
		c = bg
		goto b
	default:
	}
	if bg != 48 {
		c = bg
		goto b
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = j
	ki = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bh = Fn21927(m, ki, 10015, b+368)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	switch bh {
	case 0, 4:
		goto cn
	case 1, 2, 3:
		c = bh
		goto b
	default:
	}
	if bh != 48 {
		c = bh
		goto b
	}
cn:
	kk = *(*int32)(unsafe.Add(a, uint32(j)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bi = Fn21927(m, kl, 60, b+352)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	switch bi {
	case 0, 4:
		goto co
	case 1, 2, 3:
		c = bi
		goto b
	default:
	}
	if bi != 48 {
		c = bi
		goto b
	}
co:
	kn = *(*int32)(unsafe.Add(a, uint32(j)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bj = Fn21927(m, ko, 10023, b+336)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	switch bj {
	case 0, 4:
		goto cp
	case 1, 2, 3:
		c = bj
		goto b
	default:
	}
	if bj != 48 {
		c = bj
		goto b
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 2
	kq = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bk = Fn21927(m, kq, 181, b+320)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	switch bk {
	case 0, 4:
		goto cq
	case 1, 2, 3:
		c = bk
		goto b
	default:
	}
	if bk != 48 {
		c = bk
		goto b
	}
cq:
	*(*uint32)(unsafe.Add(a, uint32(b)+304)) = uint32(hR)
	ks = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bl = Fn21927(m, ks, 155, b+304)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	switch bl {
	case 0, 4:
		goto cr
	case 1, 2, 3:
		c = bl
		goto b
	default:
	}
	if bl != 48 {
		c = bl
		goto b
	}
cr:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bm = Fn21927(m, kv, 10100, b+288)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	switch bm {
	case 0, 4:
		goto cs
	case 1, 2, 3:
		c = bm
		goto b
	default:
	}
	if bm != 48 {
		c = bm
		goto b
	}
cs:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if dg == 0 {
		goto A
	}
	kx = *(*int32)(unsafe.Add(a, _consts[59]))
	if dg == kx {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dg
	ky = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bn = Fn21927(m, ky, 10037, b+272)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	switch bn {
	case 0, 4:
		goto A
	case 1, 2, 3:
		c = bn
		goto b
	default:
	}
	if bn != 48 {
		c = bn
		goto b
	}
A:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kA&8 == 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fQ != 0 {
		goto ct
	}
	kD = *(*int32)(unsafe.Add(a, _consts[60]))
	if kD <= 0 {
		goto m
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 1
	kE = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bo = Fn21927(m, kE, 41, b+256)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	switch bo {
	case 0, 4:
		goto m
	case 1, 2, 3:
		c = bo
		goto b
	default:
	}
	if bo != 48 {
		c = bo
		goto b
	}
m:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kG&64 == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	kH = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bp = Fn21927(m, kH, 99, b+240)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	switch bp {
	case 0, 4:
		goto aa
	case 1, 2, 3:
		c = bp
		goto b
	default:
	}
	if bp != 48 {
		c = bp
		goto b
	}
aa:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if fR == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fR
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bq = Fn21927(m, kJ, 20094, b+224)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	switch bq {
	case 0, 4:
		goto ab
	case 1, 2, 3:
		c = bq
		goto b
	default:
	}
	if bq != 48 {
		c = bq
		goto b
	}
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if fS == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fS
	kL = *(*int32)(unsafe.Add(a, uint32(b)+444))
	br = Fn21927(m, kL, 10095, b+208)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	switch br {
	case 0, 4:
		goto ac
	case 1, 2, 3:
		c = br
		goto b
	default:
	}
	if br != 48 {
		c = br
		goto b
	}
ac:
	if a9 == 0 {
		goto cv
	}
cw:
	as = *(*int32)(unsafe.Add(a, uint32(b)+444))
	l9 = *(*int32)(unsafe.Add(a, uint32(as)+2076))
	*(*int32)(unsafe.Add(a, uint32(as)+2076)) = l9 | 131072
	*(*int32)(unsafe.Add(a, uint32(as)+92)) = 14816
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = ma
	hp = Fn21538(m, as, 8631999, j, 14817)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if hp == 0 {
		goto cx
	}
	Fn21997(m, b+444)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	bE = hp
	goto T
bD:
	fD = 17
	goto bE
bF:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(j)+6)) = fE
	j2 = 256
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(j2)
	*(*int32)(unsafe.Add(a, uint32(j))) = 65536
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(fE)
	fF = j + 12
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if j3 != 0 {
		goto cy
	}
	bc = fF
cz:
	j7 = 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+4)) = uint8(j7)
	*(*int32)(unsafe.Add(a, uint32(bc))) = 65536
	*(*int32)(unsafe.Add(a, uint32(j)+292)) = bc - j + 5
	j8 = Fn21760(m, l0)
	a = m.M
	hR = Fn21448(m, l0, j8)
	a = m.M
	if 0 <= hR {
		goto ci
	}
	c = 28
	goto b
cA:
	*(*int32)(unsafe.Add(a, uint32(j)+292)) = 0
	fL = 1
	goto bG
cy:
	ai = a7
	df = fF
cB:
	fG = 46
	fH = Fn28014(m, ai, fG)
	a = m.M
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if j4 == fG {
		goto cC
	}
	bb = 0
cD:
	if bb != 0 {
		goto cE
	}
	j5 = Fn28022(m, ai)
	a = m.M
	R = j5
cF:
	if 62 < uint32(R-1) {
		goto cA
	}
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(R)
	fI = df + 1
	if R != 0 {
		goto cG
	}
cH:
	fJ = R + fI
	fK = R + ai + base.B2i32(bb != 0)
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	if j6 != 0 {
		ai = fK
		df = fJ
		goto cB
	}
	bc = fJ
	goto cz
cC:
	bb = fH
	goto cD
cE:
	R = bb - ai
	goto cF
cG:
	base.MemoryCopy(m, fI, ai, R)
	goto cH
ct:
	kB = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if kB <= 0 {
		goto m
	}
	kC = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < kC {
		goto cu
	}
	goto m
cv:
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1035)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kN & 2
	kO = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bs = Fn21927(m, kO, 81, b+192)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	switch bs {
	case 0, 4:
		goto cI
	case 1, 2, 3:
		c = bs
		goto b
	default:
	}
	if bs != 48 {
		c = bs
		goto b
	}
cI:
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1035)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kQ & 1
	kR = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bt = Fn21927(m, kR, 64, b+176)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	switch bt {
	case 0, 4:
		goto cJ
	case 1, 2, 3:
		c = bt
		goto b
	default:
	}
	if bt != 48 {
		c = bt
		goto b
	}
cJ:
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(uint32(kT)>>18) & 1
	kU = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bu = Fn21927(m, kU, 232, b+160)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	switch bu {
	case 0, 4:
		goto cK
	case 1, 2, 3:
		c = bu
		goto b
	default:
	}
	if bu != 48 {
		c = bu
		goto b
	}
cK:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+444))
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+612)))
	kX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	fT = kW&-129 | kX&128
	*(*uint16)(unsafe.Add(a, uint32(bv)+612)) = uint16(fT)
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	fU = fT&-257 | kY&256
	*(*uint16)(unsafe.Add(a, uint32(bv)+612)) = uint16(fU)
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+612)))
	k0 = fU&65023 | kZ&512
	*(*uint16)(unsafe.Add(a, uint32(bv)+612)) = uint16(k0)
	fV = 6
	fW = 0
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+uint32(_consts[54]))))
	fZ = fY & fV
	f0 = *(*int32)(unsafe.Add(a, uint32(fX+fZ<<2)))
	if f0 == fW {
		goto cL
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dh = fZ
	f1 = f0
	f2 = fW
cM:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+k2))))
	if k4 == fV {
		dk = f1
		goto ad
	}
	di = 0
	dj = (dh + 1) & fY
	f3 = *(*int32)(unsafe.Add(a, uint32(fX+dj<<2)))
	if f3 == di {
		dk = di
		goto ad
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(dj+k3))))
	f4 = f2 + 1
	if uint32(f4&255) <= uint32(k5) {
		dh = dj
		f1 = f3
		f2 = f4
		goto cM
	}
	dk = di
ad:
	f5 = dk
cN:
	if f5 == 0 {
		goto ae
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	f6 = 6
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+uint32(_consts[54]))))
	ga = f9 & f6
	gb = *(*int32)(unsafe.Add(a, uint32(f8+ga<<2)))
	if gb == f7 {
		goto cO
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = ga
	gc = gb
	gd = f7
cP:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(dl+k8))))
	if la == f6 {
		do = gc
		goto af
	}
	dm = 0
	dn = (dl + 1) & f9
	ge = *(*int32)(unsafe.Add(a, uint32(f8+dn<<2)))
	if ge == dm {
		do = dm
		goto af
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dn+k9))))
	gf = gd + 1
	if uint32(gf&255) <= uint32(lb) {
		dl = dn
		gc = ge
		gd = gf
		goto cP
	}
	do = dm
af:
	gg = do
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gg
	bw = Fn21927(m, k6, 10065, b+144)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	switch bw {
	case 0, 4:
		goto ae
	case 1, 2, 3:
		c = bw
		goto b
	default:
	}
	if bw != 48 {
		c = bw
		goto b
	}
ae:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	if gh == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gh
	ld = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bx = Fn21927(m, ld, 40309, b+128)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	switch bx {
	case 0, 4:
		goto ag
	case 1, 2, 3:
		c = bx
		goto b
	default:
	}
	if bx != 48 {
		c = bx
		goto b
	}
ag:
	gi = 5
	gj = 0
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(lf)+uint32(_consts[54]))))
	gm = gl & gi
	gn = *(*int32)(unsafe.Add(a, uint32(gk+gm<<2)))
	if gn == gj {
		goto cR
	}
	lg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dp = gm
	gp = gn
	gq = gj
cS:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(dp+lg))))
	if li == gi {
		ds = gp
		goto ah
	}
	dq = 0
	dr = (dp + 1) & gl
	gr = *(*int32)(unsafe.Add(a, uint32(gk+dr<<2)))
	if gr == dq {
		ds = dq
		goto ah
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(dr+lh))))
	gs = gq + 1
	if uint32(gs&255) <= uint32(lj) {
		dp = dr
		gp = gr
		gq = gs
		goto cS
	}
	ds = dq
ah:
	gt = ds
cT:
	if gt == 0 {
		goto ai
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+444))
	gu = 5
	gv = 0
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+uint32(_consts[54]))))
	gy = gx & gu
	gz = *(*int32)(unsafe.Add(a, uint32(gw+gy<<2)))
	if gz == gv {
		goto cU
	}
	lm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dt = gy
	gA = gz
	gB = gv
cV:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(dt+lm))))
	if lo == gu {
		dw = gA
		goto aj
	}
	du = 0
	dv = (dt + 1) & gx
	gC = *(*int32)(unsafe.Add(a, uint32(gw+dv<<2)))
	if gC == du {
		dw = du
		goto aj
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(dv+ln))))
	gD = gB + 1
	if uint32(gD&255) <= uint32(lp) {
		dt = dv
		gA = gC
		gB = gD
		goto cV
	}
	dw = du
aj:
	gE = dw
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gE
	by = Fn21927(m, lk, 10097, b+112)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	switch by {
	case 0, 4:
		goto ai
	case 1, 2, 3:
		c = by
		goto b
	default:
	}
	if by != 48 {
		c = by
		goto b
	}
ai:
	gF = 10
	gG = 0
	gH = *(*int32)(unsafe.Add(a, uint32(d)))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(lr)+uint32(_consts[54]))))
	gJ = gI & gF
	gK = *(*int32)(unsafe.Add(a, uint32(gH+gJ<<2)))
	if gK == gG {
		goto cX
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dx = gJ
	gL = gK
	gM = gG
cY:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(dx+ls))))
	if lu == gF {
		dA = gL
		goto ak
	}
	dy = 0
	dz = (dx + 1) & gI
	gN = *(*int32)(unsafe.Add(a, uint32(gH+dz<<2)))
	if gN == dy {
		dA = dy
		goto ak
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(dz+lt))))
	gO = gM + 1
	if uint32(gO&255) <= uint32(lv) {
		dx = dz
		gL = gN
		gM = gO
		goto cY
	}
	dA = dy
ak:
	gP = dA
cZ:
	if gP == 0 {
		goto al
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b)+444))
	gQ = 10
	gR = 0
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(lx)+uint32(_consts[54]))))
	gU = gT & gQ
	gV = *(*int32)(unsafe.Add(a, uint32(gS+gU<<2)))
	if gV == gR {
		goto c0
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dB = gU
	gW = gV
	gX = gR
c1:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(dB+ly))))
	if lA == gQ {
		dE = gW
		goto am
	}
	dC = 0
	dD = (dB + 1) & gT
	gY = *(*int32)(unsafe.Add(a, uint32(gS+dD<<2)))
	if gY == dC {
		dE = dC
		goto am
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(dD+lz))))
	gZ = gX + 1
	if uint32(gZ&255) <= uint32(lB) {
		dB = dD
		gW = gY
		gX = gZ
		goto c1
	}
	dE = dC
am:
	g0 = dE
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g0
	bz = Fn21927(m, lw, 10169, b+96)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	switch bz {
	case 0, 4:
		goto al
	case 1, 2, 3:
		c = bz
		goto b
	default:
	}
	if bz != 48 {
		c = bz
		goto b
	}
al:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+612)))
	if lD&1 == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	lE = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bA = Fn21927(m, lE, 172, b+80)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	switch bA {
	case 0, 4:
		goto an
	case 1, 2, 3:
		c = bA
		goto b
	default:
	}
	if bA != 48 {
		c = bA
		goto b
	}
an:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if g1 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g1
	lG = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bB = Fn21927(m, lG, 20108, b - -64)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	switch bB {
	case 0, 4:
		goto ao
	case 1, 2, 3:
		c = bB
		goto b
	default:
	}
	if bB != 48 {
		c = bB
		goto b
	}
ao:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if g2 == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g2
	lI = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bC = Fn21927(m, lI, 10109, b+48)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	switch bC {
	case 0, 4:
		goto ap
	case 1, 2, 3:
		c = bC
		goto b
	default:
	}
	if bC != 48 {
		c = bC
		goto b
	}
ap:
	g3 = 58
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+uint32(_consts[54]))))
	g7 = g6 & g3
	g8 = *(*int32)(unsafe.Add(a, uint32(g5+g7<<2)))
	if g8 == g4 {
		goto c3
	}
	lL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = g7
	g9 = g8
	ha = g4
c4:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(dF+lL))))
	if lN == g3 {
		dI = g9
		goto aq
	}
	dG = 0
	dH = (dF + 1) & g6
	hb = *(*int32)(unsafe.Add(a, uint32(g5+dH<<2)))
	if hb == dG {
		dI = dG
		goto aq
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(dH+lM))))
	hc = ha + 1
	if uint32(hc&255) <= uint32(lO) {
		dF = dH
		g9 = hb
		ha = hc
		goto c4
	}
	dI = dG
aq:
	hd = dI
c5:
	if hd == 0 {
		goto ar
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b)+444))
	he = 58
	hf = 0
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+62)))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(lQ)+uint32(_consts[54]))))
	hi = hh & he
	hj = *(*int32)(unsafe.Add(a, uint32(hg+hi<<2)))
	if hj == hf {
		goto c6
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dJ = hi
	hk = hj
	hl = hf
c7:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+lR))))
	if lT == he {
		dM = hk
		goto as
	}
	dK = 0
	dL = (dJ + 1) & hh
	hm = *(*int32)(unsafe.Add(a, uint32(hg+dL<<2)))
	if hm == dK {
		dM = dK
		goto as
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(dL+lS))))
	hn = hl + 1
	if uint32(hn&255) <= uint32(lU) {
		dJ = dL
		hk = hm
		hl = hn
		goto c7
	}
	dM = dK
as:
	ho = dM
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ho
	bD = Fn21927(m, lP, 10298, b+32)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	switch bD {
	case 0, 4:
		goto ar
	case 1, 2, 3:
		c = bD
		goto b
	default:
	}
	if bD != 48 {
		c = bD
		goto b
	}
ar:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+596)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lW & 223
	lX = *(*int32)(unsafe.Add(a, uint32(b)+444))
	lY = Fn21927(m, lX, 216, b+16)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto cw
cL:
	f5 = 0
	goto cN
cO:
	gg = 0
	goto cQ
cR:
	gt = 0
	goto cT
cU:
	gE = 0
	goto cW
cX:
	gP = 0
	goto cZ
c0:
	g0 = 0
	goto c2
c3:
	hd = 0
	goto c5
c6:
	ho = 0
	goto c8
cx:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+444))
	md = Fn21698(m, jS, mc)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if md != 0 {
		goto c9
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+444))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = mh
da:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	mj = mi + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+71)) = uint8(mj)
	S = 0
	goto i
c9:
	Fn21997(m, b+444)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto da
cb:
	bJ = ak
	bK = hq
	goto o
cc:
	bG = 0
	if J == bG {
		bH = bG
		goto B
	}
	mA = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(mA)))
	if ht == 0 {
		bH = bG
		goto B
	}
	hu = mx & 65535
	at = bG
	dO = bN
	dP = 4
	hv = ht
db:
	mB = *(*int32)(unsafe.Add(a, uint32(J)))
	hw = Fn28022(m, mB)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, _consts[53]))
	q = m.T0[mC].(func(*base.Module, int32, int32) int32)(m, 1, hw+49)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if q != 0 {
		goto dc
	}
	hC = 0
	if at == hC {
		hE = hC
		goto dd
	}
	dR = at
de:
	hD = *(*int32)(unsafe.Add(a, uint32(dR)+28))
	mJ = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[mJ].(func(*base.Module, int32))(m, dR)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if hD != 0 {
		dR = hD
		goto de
	}
	bH = 0
B:
	hE = bH
dd:
	bI = hE
	goto cd
dc:
	hx = q + 48
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = hx
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = q + 32
	hy = hw + 1
	if hy != 0 {
		goto df
	}
dg:
	if dO != 0 {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 16
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 6
	hz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = hz
	if hz == 1 {
		goto dj
	}
dk:
	if at != 0 {
		goto dl
	}
	dQ = q
dm:
	mI = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(mI+dP)))
	if hB != 0 {
		at = dQ
		dO = q
		dP = dP + 4
		hv = hB
		goto db
	}
	bH = dQ
	goto B
df:
	mE = *(*int32)(unsafe.Add(a, uint32(J)))
	base.MemoryCopy(m, hx, mE, hy)
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(dO)+28)) = q
	goto di
dj:
	mF = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*uint16)(unsafe.Add(a, uint32(q)+32)) = uint16(mG)
	hA = 8
	mH = (hu<<(uint(hA)%32) | int32(uint32(hu)>>(uint(hA)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+34)) = uint16(mH)
	goto dk
dl:
	dQ = at
	goto dm
ce:
	mM = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	if mM <= 0 {
		goto t
	}
	goto cf
aZ:
	hJ = hI
	goto a0
bi:
	hK = 0
	goto bj
bg:
	Fn22058(m, l0, l8)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto P
N:
	au = 1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1032)))
	if mY&8 == 0 {
		s = o
		H = C
		u = K
		I = au
		E = L
		k = D
		i = x
		O = aj
		goto g
	}
	hM = *(*int32)(unsafe.Add(a, uint32(o)+2024))
	if hM != 0 {
		goto dn
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if 0 < m1 {
		goto at
	}
	s = o
	H = C
	u = K
	I = au
	E = L
	k = D
	i = x
	O = aj
	goto g
a1:
	if D == 81 {
		goto do
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+72)))
	Fn22068(m, o, N)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	dV = int32(uint32(mW&32) >> 5)
	goto a2
do:
	mU = *(*int32)(unsafe.Add(a, uint32(N)+64))
	*(*int32)(unsafe.Add(a, uint32(l7))) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(o)+1704))
	*(*int32)(unsafe.Add(a, uint32(o)+1704)) = N
	*(*int32)(unsafe.Add(a, uint32(N))) = mV
	aj = bM
	goto N
at:
	if uint32(C) <= 7 {
		goto dp
	}
	hN = 9139163
dq:
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = hN
	Fn21525(m, o, 8960776, x+32)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	s = o
	H = C
	u = K
	I = au
	E = L
	k = D
	i = x
	O = aj
	goto g
dn:
	mZ = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	if mZ <= 0 {
		s = o
		H = C
		u = K
		I = au
		E = L
		k = D
		i = x
		O = aj
		goto g
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if 0 < m0 {
		goto at
	}
	s = o
	H = C
	u = K
	I = au
	E = L
	k = D
	i = x
	O = aj
	goto g
dp:
	m2 = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[62])))
	hN = m2
	goto dq
E:
	if I == 0 {
		y = k
		z = i
		goto d
	}
	hO = *(*int32)(unsafe.Add(a, uint32(E)))
	if hO == 0 {
		y = k
		z = i
		goto d
	}
	hP = Fn22056(m, s, hO)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if hP == 0 {
		goto dr
	}
	Fn22058(m, s, E)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	y = hP
	z = i
	goto d
aB:
	if I&O == 1 {
		goto ds
	}
dt:
	if H&3 == 0 {
		y = k
		z = i
		goto d
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+20)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = m7
	*(*int32)(unsafe.Add(a, uint32(i))) = m6
	Fn21514(m, s, 8431221, i)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	y = k
	z = i
	goto d
ds:
	Fn22057(m, s, H, u)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto dt
dr:
	y = 0
	z = i
	goto d
}
func Fn22619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c0, c, bu, c1, c2, c3, bv, b, bw, c4, c5, c6, bx, c7, c8, by int32
	var c9, d, r, s, ac, aF, bz, da, db, t, ad, aG, bA, dc, dd, u int32
	var ae, aH, bB, de, df, v, af, aI, bC, dg, dh, w, ag, aJ, bD, di int32
	var dj, x, ah, aK, bE, dk, dl, y, ai, aL, bF, dm, dn, z, aj, aM int32
	var bG, do, dp, A, ak, aN, bH, dq, dr, B, al, aO, bI, ds, dt, C int32
	var am, aP, bJ, du, dv, D, an, aQ, bK, dw, dx, E, ao, aR, bL, dy int32
	var dz, F, ap, aS, bM, dA, dB, G, aq, aT, bN, dC, dD, aU, dE, aV int32
	var aW, ar, aX, H, aY, aZ, a0, bO, bP, bQ, bR, a1, bS, a2, bT, dF int32
	var dG, bU, k, dH, dI, bV, dJ, I, bW, dK, bX, dL, dM, bY, dN, J int32
	var bZ, dO, b0, dP, dQ, b1, dR, K, b2, dS, b3, dT, dU, b4, dV, L int32
	var b5, dW, b6, dX, dY, b7, dZ, N, b8, d0, b9, d1, d2, ca, d3, O int32
	var cb, d4, cc, d5, d6, cd, d7, P, ce, d8, cf, d9, ea, cg, eb, Q int32
	var ch, ec, ci, ed, ee, cj, ef, R, ck, eg, cl, eh, ei, cm, ej, S int32
	var cn, ek, co, el, em, cp, en, T, cq, eo, cr, ep, eq, cs, er, U int32
	var ct, es, cu, et, eu, cv, ev, V, cw, ew, cx, ex, ey, cy, ez, W int32
	var cz, eA, cA, eB, eC, cB, eD, a3, cC, eE, cD, cE, eF, eG, eH, cF int32
	var q, a4, as, cG, l, eI, at, a5, au, eJ, a6, av, eK, aw, eL, eM int32
	var eN, cH, cI, cJ, eO, a7, eP, ax, a8, ay, eQ, a9, az, eR, aA, eS int32
	var eT, eU, cK, cL, cM, eV, X, eW, ba, bb, eX, e, f, eY, g, cN int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, bc int32
	var fu, Y, fv, bd, be, fw, h, i, fx, j, cO, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, bf, fN, Z, fO, bg, bh int32
	var fP, n, o, fQ, p, cP, fR, fS, fT, fU, fV, fW, fX, bi, fY, aa int32
	var fZ, bj, bk, f0, bl, aB, aC, f1, aD, f2, f3, f4, bm, f5, ab, f6 int32
	var bn, bo, f7, cQ, cR, f8, cS, cT, f9, bp, ga, bq, gb, br, bs, gc int32
	var gd, cU, ge, bt, cV, gf, gg, gh, cW, cX, gi, gj, cY, cZ int32
	var aE int64
	c0 = m.G0
	c = c0 - 1312
	m.G0 = c
	if 4 <= uint32(l2) {
		goto s
	}
t:
	if l1 != 0 {
		goto u
	}
	bv = 196
v:
	b = *(*int32)(unsafe.Add(a, uint32(l0+bv+l2<<2)))
	if b == 0 {
		goto w
	}
x:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx == 0 {
		goto y
	}
	d = bx
z:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if r == 0 {
		goto A
	}
	if r == 0 {
		s = r
		goto b
	}
	base.MemoryFill(m, c+1040, int32(1), r)
	s = r
b:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aF = s + ac
	if 257 <= uint32(aF) {
		goto B
	}
C:
	if ac == 0 {
		goto D
	}
	if ac == 0 {
		t = aF
		goto c
	}
	base.MemoryFill(m, c+1040+s, int32(2), ac)
	t = aF
c:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aG = t + ad
	if 257 <= aG {
		goto E
	}
F:
	if ad == 0 {
		goto G
	}
	if ad == 0 {
		u = aG
		goto d
	}
	base.MemoryFill(m, c+1040+t, int32(3), ad)
	u = aG
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aH = u + ae
	if 257 <= aH {
		goto H
	}
I:
	if ae == 0 {
		goto J
	}
	if ae == 0 {
		v = aH
		goto e
	}
	base.MemoryFill(m, c+1040+u, int32(4), ae)
	v = aH
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aI = v + af
	if 257 <= aI {
		goto K
	}
L:
	if af == 0 {
		goto M
	}
	if af == 0 {
		w = aI
		goto f
	}
	base.MemoryFill(m, c+1040+v, int32(5), af)
	w = aI
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aJ = w + ag
	if 257 <= aJ {
		goto N
	}
O:
	if ag == 0 {
		goto P
	}
	if ag == 0 {
		x = aJ
		goto g
	}
	base.MemoryFill(m, c+1040+w, int32(6), ag)
	x = aJ
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aK = x + ah
	if 257 <= aK {
		goto Q
	}
R:
	if ah == 0 {
		goto S
	}
	if ah == 0 {
		y = aK
		goto h
	}
	base.MemoryFill(m, c+1040+x, int32(7), ah)
	y = aK
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aL = y + ai
	if 257 <= aL {
		goto T
	}
U:
	if ai == 0 {
		goto V
	}
	if ai == 0 {
		z = aL
		goto i
	}
	base.MemoryFill(m, c+1040+y, int32(8), ai)
	z = aL
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aM = z + aj
	if 257 <= aM {
		goto W
	}
X:
	if aj == 0 {
		goto Y
	}
	if aj == 0 {
		A = aM
		goto j
	}
	base.MemoryFill(m, c+1040+z, int32(9), aj)
	A = aM
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aN = A + ak
	if 257 <= aN {
		goto Z
	}
aa:
	if ak == 0 {
		goto ab
	}
	if ak == 0 {
		B = aN
		goto k
	}
	base.MemoryFill(m, c+1040+A, int32(10), ak)
	B = aN
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aO = B + al
	if 257 <= aO {
		goto ac
	}
ad:
	if al == 0 {
		goto ae
	}
	if al == 0 {
		C = aO
		goto l
	}
	base.MemoryFill(m, c+1040+B, int32(11), al)
	C = aO
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aP = C + am
	if 257 <= aP {
		goto af
	}
ag:
	if am == 0 {
		goto ah
	}
	if am == 0 {
		D = aP
		goto m
	}
	base.MemoryFill(m, c+1040+C, int32(12), am)
	D = aP
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aQ = D + an
	if 257 <= aQ {
		goto ai
	}
aj:
	if an == 0 {
		goto ak
	}
	if an == 0 {
		E = aQ
		goto n
	}
	base.MemoryFill(m, c+1040+D, int32(13), an)
	E = aQ
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	aR = E + ao
	if 257 <= aR {
		goto al
	}
am:
	if ao == 0 {
		goto an
	}
	if ao == 0 {
		F = aR
		goto o
	}
	base.MemoryFill(m, c+1040+E, int32(14), ao)
	F = aR
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aS = F + ap
	if 257 <= aS {
		goto ao
	}
ap:
	if ap == 0 {
		goto aq
	}
	if ap == 0 {
		G = aS
		goto p
	}
	base.MemoryFill(m, c+1040+F, int32(15), ap)
	G = aS
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aT = G + aq
	if 257 <= aT {
		goto ar
	}
as:
	if aq != 0 {
		goto at
	}
	aU = G
au:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1040+aU))) = uint8(dE)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1040)))
	if aV != 0 {
		goto av
	}
aw:
	k = -1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dH == 0 {
		goto ax
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0 - dI
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(c+bV<<2-4)))
	I = bV
	bW = dJ
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bW
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if dK != 0 {
		goto az
	}
	J = I
	bZ = k
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bZ
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if dO != 0 {
		goto aB
	}
	K = J
	b2 = -1
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dS != 0 {
		goto aD
	}
	L = K
	b5 = k
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b5
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if dW != 0 {
		goto aF
	}
	N = L
	b8 = -1
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b8
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if d0 != 0 {
		goto aH
	}
	O = N
	cb = k
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cb
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if d4 != 0 {
		goto aJ
	}
	P = O
	ce = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ce
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d8 != 0 {
		goto aL
	}
	Q = P
	ch = k
aM:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ch
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ec != 0 {
		goto aN
	}
	R = Q
	ck = -1
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ck
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if eg != 0 {
		goto aP
	}
	S = R
	cn = k
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cn
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if ek != 0 {
		goto aR
	}
	T = S
	cq = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cq
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if eo != 0 {
		goto aT
	}
	U = T
	ct = k
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ct
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if es != 0 {
		goto aV
	}
	V = U
	cw = -1
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cw
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if ew != 0 {
		goto aX
	}
	W = V
	cz = k
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cz
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if eA != 0 {
		goto aZ
	}
	a3 = W
	cC = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cC
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eE != 0 {
		goto a1
	}
	cF = k
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cF
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1048575
	q = d + 148
	a4 = -1024
a3:
	as = a4 + d
	aE = 9895604652288
	*(*int64)(unsafe.Add(a, uint32(as+1196))) = aE
	*(*int64)(unsafe.Add(a, uint32(as+1188))) = aE
	*(*int64)(unsafe.Add(a, uint32(as+1180))) = aE
	*(*int64)(unsafe.Add(a, uint32(as+1172))) = aE
	cG = a4 + 32
	if cG != 0 {
		a4 = cG
		goto a3
	}
	l = b + 17
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if eI == 0 {
		goto a4
	}
	at = 0
	a5 = 1
a5:
	au = at + l
	eJ = *(*int32)(unsafe.Add(a, uint32(c+at<<2)))
	a6 = 0
a6:
	av = a6 + (d + eJ<<9)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	aw = 256
	*(*int32)(unsafe.Add(a, uint32(av+148))) = eK | aw
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(av+152))) = eL | aw
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(av+156))) = eM | aw
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(av+160))) = eN | aw
	cH = a6 + 16
	if cH != 512 {
		a6 = cH
		goto a6
	}
	cI = 1
	cJ = at + cI
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(a5) < uint32(eO) {
		at = cJ
		a5 = a5 + cI
		goto a5
	}
	a7 = cJ
a7:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if eP != 0 {
		goto a8
	}
	X = a7
a9:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if eW != 0 {
		goto ba
	}
	Y = X
bb:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if fv != 0 {
		goto bc
	}
	Z = Y
bd:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if fO != 0 {
		goto be
	}
	aa = Z
bf:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if fZ != 0 {
		goto bg
	}
	ab = aa
bh:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if f6 != 0 {
		goto bi
	}
	bq = ab
bj:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if gb != 0 {
		goto bk
	}
bl:
	if l1 == 0 {
		goto q
	}
	if aU <= 0 {
		goto q
	}
	bt = l
	cV = aT
bm:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	if gh != 0 {
		goto bn
	}
	cW = 15
bo:
	if uint32(cW) < uint32(gf) {
		goto bp
	}
r:
	cY = 1
	cZ = cV - cY
	if cZ != 0 {
		bt = bt + cY
		cV = cZ
		goto bm
	}
q:
	m.G0 = c + 1312
	return
s:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = 50
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.T0[c2].(func(*base.Module, int32))(m, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 == 0 {
		goto t
	}
a:
	return
u:
	bv = 180
	goto v
w:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bw)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(bw)+20)) = 50
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.T0[c5].(func(*base.Module, int32))(m, l0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto x
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	by = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1172)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = by
	d = by
	goto z
A:
	s = 0
	goto b
B:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = 8
	da = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.T0[da].(func(*base.Module, int32))(m, l0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto C
D:
	t = s
	goto c
E:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = 8
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.T0[dc].(func(*base.Module, int32))(m, l0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto F
G:
	u = t
	goto d
H:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bB)+20)) = 8
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.T0[de].(func(*base.Module, int32))(m, l0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto I
J:
	v = u
	goto e
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = 8
	dg = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.T0[dg].(func(*base.Module, int32))(m, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto L
M:
	w = v
	goto f
N:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bD)+20)) = 8
	di = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.T0[di].(func(*base.Module, int32))(m, l0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto O
P:
	x = w
	goto g
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = 8
	dk = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.T0[dk].(func(*base.Module, int32))(m, l0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto R
S:
	y = x
	goto h
T:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bF)+20)) = 8
	dm = *(*int32)(unsafe.Add(a, uint32(bF)))
	m.T0[dm].(func(*base.Module, int32))(m, l0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto U
V:
	z = y
	goto i
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = 8
	do = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.T0[do].(func(*base.Module, int32))(m, l0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto X
Y:
	A = z
	goto j
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+20)) = 8
	dq = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.T0[dq].(func(*base.Module, int32))(m, l0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aa
ab:
	B = A
	goto k
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = 8
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.T0[ds].(func(*base.Module, int32))(m, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ad
ae:
	C = B
	goto l
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = 8
	du = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.T0[du].(func(*base.Module, int32))(m, l0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto ag
ah:
	D = C
	goto m
ai:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bK)+20)) = 8
	dw = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.T0[dw].(func(*base.Module, int32))(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aj
ak:
	E = D
	goto n
al:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = 8
	dy = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.T0[dy].(func(*base.Module, int32))(m, l0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto am
an:
	F = E
	goto o
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bM)+20)) = 8
	dA = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.T0[dA].(func(*base.Module, int32))(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ap
aq:
	G = F
	goto p
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = 8
	dC = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.T0[dC].(func(*base.Module, int32))(m, l0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto as
at:
	if aq != 0 {
		goto bq
	}
br:
	aU = aT
	goto au
bq:
	base.MemoryFill(m, c+1040+G, int32(16), aq)
	goto br
av:
	aW = 0
	ar = 0
	aX = aV
	H = base.I32_extend8_s(aV)
bs:
	if base.I32_extend8_s(aX) == H {
		goto bt
	}
	a1 = aW
	bS = ar
	a2 = aX
bu:
	if int32(1)<<(uint(H)%32) <= a1 {
		goto bv
	}
bw:
	bU = 1
	if a2&255 != 0 {
		aW = a1 << (uint(bU) % 32)
		ar = bS
		aX = a2
		H = H + bU
		goto bs
	}
	goto aw
bt:
	aY = aW
	aZ = c + ar<<2
	a0 = ar
bx:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	bO = 1
	bP = aY + bO
	bQ = a0 + bO
	bR = int32(*(*int8)(unsafe.Add(a, uint32(a0+(c+1040|1)))))
	if H == bR {
		aY = bP
		aZ = aZ + 4
		a0 = bQ
		goto bx
	}
	a1 = bP
	bS = bQ
	a2 = bR
	goto bu
bv:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = 8
	dF = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.T0[dF].(func(*base.Module, int32))(m, l0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bw
ax:
	I = 0
	bW = -1
	goto ay
az:
	bX = 2
	dL = *(*int32)(unsafe.Add(a, uint32(c+I<<(uint(bX)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = I - dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bY = I + dM
	dN = *(*int32)(unsafe.Add(a, uint32(c+bY<<(uint(bX)%32)-4)))
	J = bY
	bZ = dN
	goto aA
aB:
	b0 = 2
	dP = *(*int32)(unsafe.Add(a, uint32(c+J<<(uint(b0)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = J - dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	b1 = J + dQ
	dR = *(*int32)(unsafe.Add(a, uint32(c+b1<<(uint(b0)%32)-4)))
	K = b1
	b2 = dR
	goto aC
aD:
	b3 = 2
	dT = *(*int32)(unsafe.Add(a, uint32(c+K<<(uint(b3)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = K - dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	b4 = K + dU
	dV = *(*int32)(unsafe.Add(a, uint32(c+b4<<(uint(b3)%32)-4)))
	L = b4
	b5 = dV
	goto aE
aF:
	b6 = 2
	dX = *(*int32)(unsafe.Add(a, uint32(c+L<<(uint(b6)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = L - dX
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b7 = L + dY
	dZ = *(*int32)(unsafe.Add(a, uint32(c+b7<<(uint(b6)%32)-4)))
	N = b7
	b8 = dZ
	goto aG
aH:
	b9 = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(c+N<<(uint(b9)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = N - d1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ca = N + d2
	d3 = *(*int32)(unsafe.Add(a, uint32(c+ca<<(uint(b9)%32)-4)))
	O = ca
	cb = d3
	goto aI
aJ:
	cc = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(c+O<<(uint(cc)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = O - d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	cd = O + d6
	d7 = *(*int32)(unsafe.Add(a, uint32(c+cd<<(uint(cc)%32)-4)))
	P = cd
	ce = d7
	goto aK
aL:
	cf = 2
	d9 = *(*int32)(unsafe.Add(a, uint32(c+P<<(uint(cf)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = P - d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cg = P + ea
	eb = *(*int32)(unsafe.Add(a, uint32(c+cg<<(uint(cf)%32)-4)))
	Q = cg
	ch = eb
	goto aM
aN:
	ci = 2
	ed = *(*int32)(unsafe.Add(a, uint32(c+Q<<(uint(ci)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = Q - ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	cj = Q + ee
	ef = *(*int32)(unsafe.Add(a, uint32(c+cj<<(uint(ci)%32)-4)))
	R = cj
	ck = ef
	goto aO
aP:
	cl = 2
	eh = *(*int32)(unsafe.Add(a, uint32(c+R<<(uint(cl)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = R - eh
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	cm = R + ei
	ej = *(*int32)(unsafe.Add(a, uint32(c+cm<<(uint(cl)%32)-4)))
	S = cm
	cn = ej
	goto aQ
aR:
	co = 2
	el = *(*int32)(unsafe.Add(a, uint32(c+S<<(uint(co)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = S - el
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	cp = S + em
	en = *(*int32)(unsafe.Add(a, uint32(c+cp<<(uint(co)%32)-4)))
	T = cp
	cq = en
	goto aS
aT:
	cr = 2
	ep = *(*int32)(unsafe.Add(a, uint32(c+T<<(uint(cr)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = T - ep
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	cs = T + eq
	er = *(*int32)(unsafe.Add(a, uint32(c+cs<<(uint(cr)%32)-4)))
	U = cs
	ct = er
	goto aU
aV:
	cu = 2
	et = *(*int32)(unsafe.Add(a, uint32(c+U<<(uint(cu)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = U - et
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	cv = U + eu
	ev = *(*int32)(unsafe.Add(a, uint32(c+cv<<(uint(cu)%32)-4)))
	V = cv
	cw = ev
	goto aW
aX:
	cx = 2
	ex = *(*int32)(unsafe.Add(a, uint32(c+V<<(uint(cx)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = V - ex
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	cy = V + ey
	ez = *(*int32)(unsafe.Add(a, uint32(c+cy<<(uint(cx)%32)-4)))
	W = cy
	cz = ez
	goto aY
aZ:
	cA = 2
	eB = *(*int32)(unsafe.Add(a, uint32(c+W<<(uint(cA)%32))))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = W - eB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cB = W + eC
	eD = *(*int32)(unsafe.Add(a, uint32(c+cB<<(uint(cA)%32)-4)))
	a3 = cB
	cC = eD
	goto a0
a1:
	cD = 2
	cE = c + a3<<(uint(cD)%32)
	eF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = a3 - eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	eH = *(*int32)(unsafe.Add(a, uint32(cE+eG<<(uint(cD)%32)-4)))
	cF = eH
	goto a2
a4:
	a7 = 0
	goto a7
a8:
	ax = a7
	a8 = 1
by:
	ay = ax + l
	eQ = *(*int32)(unsafe.Add(a, uint32(c+ax<<2)))
	a9 = 0
bz:
	az = a9 + (d + eQ<<8)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = 512
	*(*int32)(unsafe.Add(a, uint32(az+148))) = eR | aA
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(az+152))) = eS | aA
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(az+156))) = eT | aA
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(az+160))) = eU | aA
	cK = a9 + 16
	if cK != 256 {
		a9 = cK
		goto bz
	}
	cL = 1
	cM = ax + cL
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(a8) < uint32(eV) {
		ax = cM
		a8 = a8 + cL
		goto by
	}
	X = cM
	goto a9
ba:
	ba = 0
	bb = c + X<<2
bA:
	eX = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = q + eX<<7
	f = ba + (X + l)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = 768
	*(*int32)(unsafe.Add(a, uint32(e))) = eY | g
	cN = 4
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+cN))) = eZ | g
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = e0 | g
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = e1 | g
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = e2 | g
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = e3 | g
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = e4 | g
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+28))) = e5 | g
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+32))) = e6 | g
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+36))) = e7 | g
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+40))) = e8 | g
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+44))) = e9 | g
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = fa | g
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+52))) = fb | g
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+56))) = fc | g
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+60))) = fd | g
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = fe | g
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+68))) = ff | g
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+72))) = fg | g
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+76))) = fh | g
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+80))) = fi | g
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+84))) = fj | g
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+88))) = fk | g
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+92))) = fl | g
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+96))) = fm | g
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+100))) = fn | g
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+104))) = fo | g
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+108))) = fp | g
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+112))) = fq | g
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+116))) = fr | g
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+120))) = fs | g
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(e+124))) = ft | g
	bc = ba + 1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(bc) < uint32(fu) {
		ba = bc
		bb = bb + cN
		goto bA
	}
	Y = bc + X
	goto bb
bc:
	bd = 0
	be = c + Y<<2
bB:
	fw = *(*int32)(unsafe.Add(a, uint32(be)))
	h = q + fw<<6
	i = bd + (Y + l)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = 1024
	*(*int32)(unsafe.Add(a, uint32(h))) = fx | j
	cO = 4
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+cO))) = fy | j
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = fz | j
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = fA | j
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = fB | j
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = fC | j
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = fD | j
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = fE | j
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+32))) = fF | j
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+36))) = fG | j
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = fH | j
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+44))) = fI | j
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+48))) = fJ | j
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+52))) = fK | j
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+56))) = fL | j
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(h+60))) = fM | j
	bf = bd + 1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32(bf) < uint32(fN) {
		bd = bf
		be = be + cO
		goto bB
	}
	Z = bf + Y
	goto bd
be:
	bg = 0
	bh = c + Z<<2
bC:
	fP = *(*int32)(unsafe.Add(a, uint32(bh)))
	n = q + fP<<5
	o = bg + (Z + l)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = 1280
	*(*int32)(unsafe.Add(a, uint32(n))) = fQ | p
	cP = 4
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+cP))) = fR | p
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = fS | p
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+12))) = fT | p
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+16))) = fU | p
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+20))) = fV | p
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+24))) = fW | p
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int32)(unsafe.Add(a, uint32(n+28))) = fX | p
	bi = bg + 1
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(bi) < uint32(fY) {
		bg = bi
		bh = bh + cP
		goto bC
	}
	aa = bi + Z
	goto bf
bg:
	bj = 0
	bk = c + aa<<2
bD:
	f0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 4
	aB = q + f0<<(uint(bl)%32)
	aC = bj + (aa + l)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = 1536
	*(*int32)(unsafe.Add(a, uint32(aB))) = f1 | aD
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB+bl))) = f2 | aD
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = f3 | aD
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = f4 | aD
	bm = bj + 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if uint32(bm) < uint32(f5) {
		bj = bm
		bk = bk + bl
		goto bD
	}
	ab = bm + aa
	goto bh
bi:
	bn = 0
	bo = c + ab<<2
bE:
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	cQ = q + f7<<3
	cR = bn + (ab + l)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cS = 1792
	*(*int32)(unsafe.Add(a, uint32(cQ))) = f8 | cS
	cT = 4
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*int32)(unsafe.Add(a, uint32(cQ+cT))) = f9 | cS
	bp = bn + 1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if uint32(bp) < uint32(ga) {
		bn = bp
		bo = bo + cT
		goto bE
	}
	bq = bp + ab
	goto bj
bk:
	br = c + bq<<2
	bs = 0
bF:
	gc = *(*int32)(unsafe.Add(a, uint32(br)))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(b+bq+17)))))
	*(*int32)(unsafe.Add(a, uint32(q+gc<<2))) = gd | 2048
	cU = bs + 1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if uint32(cU) < uint32(ge) {
		br = br + 4
		bs = cU
		goto bF
	}
	goto bl
bn:
	cW = 16
	goto bo
bp:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cX)+20)) = 8
	gi = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.T0[gi].(func(*base.Module, int32))(m, l0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn23886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a9, dQ, b, u, ah, f, v, ba, bb, N, dR, dS, bc, dT, bd, be int32
	var bf, dU, bg, dV, dW, O, bh, P, dX, dY, bi, dZ, bj, bk, bl, d0 int32
	var bm, d1, d2, bn, bo, Q, d3, d4, bp, d5, bq, br, bs, d6, bt, d7 int32
	var d8, bu, bv, R, d9, ea, bw, eb, bx, by, bz, ec, bA, ed, ee, bB int32
	var bC, S, ef, eg, bD, eh, bE, bF, bG, ei, bH, ej, ek, bI, bJ, T int32
	var el, em, bK, en, bL, bM, bN, eo, bO, ep, eq, bP, bQ, U, er, es int32
	var bR, et, bS, bT, bU, eu, bV, ev, ew, bW, bX, V, ex, ey, bY, ez int32
	var bZ, b0, b1, eA, b2, eB, eC, b3, b4, W, eD, eE, b5, eF, b6, b7 int32
	var b8, eG, b9, eH, eI, ca, cb, X, eJ, eK, cc, eL, cd, ce, cf, eM int32
	var cg, eN, eO, ch, ci, Y, eP, eQ, cj, eR, ck, cl, cm, eS, cn, eT int32
	var eU, co, cp, cq, ai, eV, aj, cr, cs, eW, ct, eX, eY, ak, E, al int32
	var cu, cv, cw, cx, cy, eZ, cz, cA, e0, cB, e1, e2, cC, cD, cE, cF int32
	var F, G, e3, e4, H, e5, e6, e7, cG, cH, e8, cI, cJ, e9, cK, cL int32
	var fa, fb, fc, fd, fe, cM, ff, fg, am, an, j, cN, cO, cP, x, ao int32
	var w, cQ, fh, cR, k, l, n, o, i, d, e, c, g, cS, fi, fj int32
	var Z, fk, ap, aq, fl, cT, cU, cV, cW, I, ar, fm, fn, fo, as, at int32
	var fp, cX, cY, cZ, au, h, av, fq, aa, c0, ab, fr, y, fs, c1, aw int32
	var ac, c2, c3, ax, c4, c5, c6, ay, c7, az, aA, ft, fu, c8, c9, da int32
	var fv, db, aB, fw, aC, dc, dd, fx, de, fy, fz, df, fA, fB, dg, fC int32
	var dh, di, dj, dk, fD, dl, dm, fE, fF, fG, fH, fI, fJ, fK, dn, fL int32
	var do, dp, fM, fN, fO, fP, fQ, fR, dq, aD, ad, dr, fS, aE, ds, ae int32
	var fT, z, fU, dt, aF, af, du, dv, aG, dw, dx, dy, aH, dz, aI, aJ int32
	var fV, fW, dA, fX, dB, fY, dC, aK, fZ, aL, dD, dE, f0, dF, f1, f2 int32
	var dG, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, dH int32
	var gh, gi, dI, dJ, gj, aM, aN, gk, gl, gm, gn, gp, p, gq, aO, aP int32
	var aQ, gr, dK, aR, dL, gs, gt, gu, gv, gw, gx, ag, q, gy, aS, aT int32
	var aU, gz, dM, aV, gA, gB, gC, gD, gE, gF, r, gG, aW, aX, aY, gH int32
	var dN, aZ, gI, gJ, gK, gL, gM, gN, a0, s, gO, a1, a2, a3, gP, dO int32
	var a4, gQ, gR, gS, t, gT, a5, a6, a7, gU, dP, a8, A, B, C, D int32
	var J, K, L, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dV, d1, d7, ed, ej, ep, ev, eB, eH, eN, eT, eX, e1, fb, fd, fi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fm, ft, fE, fG, fJ, fM, fO, fQ, fV, f4, f6, f9, gb, gd, gf, gh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gl, gn, gt, gw, gB, gE, gJ, gM, gR, gV, gX, gZ, g1, g3, g5, g7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g9, hb, hd, hf, hh, hj, hl, hn, hp, hr, ht, hv, hx, hz, hB, hD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hF, hH, hJ, hL, hN, hP, hR, hT, hV, hX, hZ, h1, h3, h5, h7, h9
	_, _, _ = ib, id, ig
	a9 = 0
	dQ = m.G0
	b = dQ - 2912
	m.G0 = b
	u = 24309316
	ah = -2688
s:
	f = b + 224 + ah
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(f+3076))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+3072))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+3012))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+3008))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2948))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2944))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2884))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2880))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2820))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2816))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2756))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2752))) = u
	*(*uint16)(unsafe.Add(a, uint32(f+2692))) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f+2688))) = u
	ba = ah + 448
	if ba != 0 {
		ah = ba
		goto s
	}
	bb = b + 288
	if l3 != 0 {
		goto t
	}
	N = bb
u:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if dR&1 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914260
	ii = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ii
	if l3 != 0 {
		goto x
	}
	bc = 72
y:
	dT = *(*int32)(unsafe.Add(a, uint32(b+224+bc)))
	if l3 != 0 {
		goto z
	}
	bd = 68
A:
	be = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bd))))
	if be < 0 {
		goto B
	}
	bf = be >> 5
C:
	Fn26752(m, N, bf, b+88)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if l3 != 0 {
		goto D
	}
	bg = b + 224
E:
	dV = Fn26720(m, bg, l2+196)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	O = b + 352
	bh = b + 416
	if l3 != 0 {
		goto F
	}
	P = bh
G:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if dX&1 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914264
	ij = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	if l3 != 0 {
		goto J
	}
	bi = 200
K:
	dZ = *(*int32)(unsafe.Add(a, uint32(b+224+bi)))
	if l3 != 0 {
		goto L
	}
	bj = 196
M:
	bk = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bj))))
	if bk < 0 {
		goto N
	}
	bl = bk >> 5
O:
	Fn26752(m, P, bl, b+80)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if l3 != 0 {
		goto P
	}
	bm = O
Q:
	d1 = Fn26720(m, bm, l2+772)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bn = b + 480
	bo = b + 544
	if l3 != 0 {
		goto R
	}
	Q = bo
S:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if d3&1 != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914268
	ik = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ik
	if l3 != 0 {
		goto V
	}
	bp = 328
W:
	d5 = *(*int32)(unsafe.Add(a, uint32(b+224+bp)))
	if l3 != 0 {
		goto X
	}
	bq = 324
Y:
	br = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bq))))
	if br < 0 {
		goto Z
	}
	bs = br >> 5
aa:
	Fn26752(m, Q, bs, b+72)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if l3 != 0 {
		goto ab
	}
	bt = bn
ac:
	d7 = Fn26720(m, bt, l2+4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bu = b + 608
	bv = b + 672
	if l3 != 0 {
		goto ad
	}
	R = bv
ae:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if d9&1 != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914272
	il = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = il
	if l3 != 0 {
		goto ah
	}
	bw = 456
ai:
	eb = *(*int32)(unsafe.Add(a, uint32(b+224+bw)))
	if l3 != 0 {
		goto aj
	}
	bx = 452
ak:
	by = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bx))))
	if by < 0 {
		goto al
	}
	bz = by >> 5
am:
	Fn26752(m, R, bz, b - -64)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if l3 != 0 {
		goto an
	}
	bA = bu
ao:
	ed = Fn26720(m, bA, l2+68)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bB = b + 736
	bC = b + 800
	if l3 != 0 {
		goto ap
	}
	S = bC
aq:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if ef&1 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914276
	im = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = im
	if l3 != 0 {
		goto at
	}
	bD = 584
au:
	eh = *(*int32)(unsafe.Add(a, uint32(b+224+bD)))
	if l3 != 0 {
		goto av
	}
	bE = 580
aw:
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bE))))
	if bF < 0 {
		goto ax
	}
	bG = bF >> 5
ay:
	Fn26752(m, S, bG, b+56)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if l3 != 0 {
		goto az
	}
	bH = bB
aA:
	ej = Fn26720(m, bH, l2+388)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bI = b + 864
	bJ = b + 928
	if l3 != 0 {
		goto aB
	}
	T = bJ
aC:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if el&1 != 0 {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914280
	in = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = in
	if l3 != 0 {
		goto aF
	}
	bK = 712
aG:
	en = *(*int32)(unsafe.Add(a, uint32(b+224+bK)))
	if l3 != 0 {
		goto aH
	}
	bL = 708
aI:
	bM = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bL))))
	if bM < 0 {
		goto aJ
	}
	bN = bM >> 5
aK:
	Fn26752(m, T, bN, b+48)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if l3 != 0 {
		goto aL
	}
	bO = bI
aM:
	ep = Fn26720(m, bO, l2+452)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bP = b + 992
	bQ = b + 1056
	if l3 != 0 {
		goto aN
	}
	U = bQ
aO:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if er&1 != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914284
	io = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = io
	if l3 != 0 {
		goto aR
	}
	bR = 840
aS:
	et = *(*int32)(unsafe.Add(a, uint32(b+224+bR)))
	if l3 != 0 {
		goto aT
	}
	bS = 836
aU:
	bT = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bS))))
	if bT < 0 {
		goto aV
	}
	bU = bT >> 5
aW:
	Fn26752(m, U, bU, b+40)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if l3 != 0 {
		goto aX
	}
	bV = bP
aY:
	ev = Fn26720(m, bV, l2+132)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bW = b + 1120
	bX = b + 1184
	if l3 != 0 {
		goto aZ
	}
	V = bX
a0:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if ex&1 != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914288
	ip = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ip
	if l3 != 0 {
		goto a3
	}
	bY = 968
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(b+224+bY)))
	if l3 != 0 {
		goto a5
	}
	bZ = 964
a6:
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(b+224+bZ))))
	if b0 < 0 {
		goto a7
	}
	b1 = b0 >> 5
a8:
	Fn26752(m, V, b1, b+32)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if l3 != 0 {
		goto a9
	}
	b2 = bW
ba:
	eB = Fn26720(m, b2, l2+1028)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b3 = b + 1248
	b4 = b + 1312
	if l3 != 0 {
		goto bb
	}
	W = b4
bc:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if eD&1 != 0 {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914292
	iq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iq
	if l3 != 0 {
		goto bf
	}
	b5 = 1096
bg:
	eF = *(*int32)(unsafe.Add(a, uint32(b+224+b5)))
	if l3 != 0 {
		goto bh
	}
	b6 = 1092
bi:
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b+224+b6))))
	if b7 < 0 {
		goto bj
	}
	b8 = b7 >> 5
bk:
	Fn26752(m, W, b8, b+24)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if l3 != 0 {
		goto bl
	}
	b9 = b3
bm:
	eH = Fn26720(m, b9, l2+708)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ca = b + 1376
	cb = b + 1440
	if l3 != 0 {
		goto bn
	}
	X = cb
bo:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if eJ&1 != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914296
	ir = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ir
	if l3 != 0 {
		goto br
	}
	cc = 1224
bs:
	eL = *(*int32)(unsafe.Add(a, uint32(b+224+cc)))
	if l3 != 0 {
		goto bt
	}
	cd = 1220
bu:
	ce = int32(*(*int16)(unsafe.Add(a, uint32(b+224+cd))))
	if ce < 0 {
		goto bv
	}
	cf = ce >> 5
bw:
	Fn26752(m, X, cf, b+16)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if l3 != 0 {
		goto bx
	}
	cg = ca
by:
	eN = Fn26720(m, cg, l2+836)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ch = b + 1504
	ci = b + 1568
	if l3 != 0 {
		goto bz
	}
	Y = ci
bA:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if eP&1 != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 23914300
	is = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = is
	if l3 != 0 {
		goto bD
	}
	cj = 1352
bE:
	eR = *(*int32)(unsafe.Add(a, uint32(b+224+cj)))
	if l3 != 0 {
		goto bF
	}
	ck = 1348
bG:
	cl = int32(*(*int16)(unsafe.Add(a, uint32(b+224+ck))))
	if cl < 0 {
		goto bH
	}
	cm = cl >> 5
bI:
	Fn26752(m, Y, cm, b+8)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if l3 != 0 {
		goto bJ
	}
	cn = ch
bK:
	eT = Fn26720(m, cn, l2+324)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	co = b + 1632
	cp = b + 1696
	if l3 != 0 {
		goto bL
	}
	cq = cp
bM:
	if l3 != 0 {
		goto bN
	}
	ai = 1480
bO:
	eV = *(*int32)(unsafe.Add(a, uint32(ai+(b+224))))
	if l3 != 0 {
		goto bP
	}
	aj = 1476
bQ:
	cr = int32(*(*int16)(unsafe.Add(a, uint32(aj+(b+224)))))
	if cr < 0 {
		goto bR
	}
	cs = cr >> 5
bS:
	Fn26750(m, cq, 0, cs, 48)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if l3 != 0 {
		goto bT
	}
	ct = co
bU:
	eX = Fn26720(m, ct, l2+260)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ak = l2 + 1156
	E = 0
	al = 49
bV:
	cu = b + 224 + E
	cv = cu + 1536
	cw = cu + 1600
	if l3 != 0 {
		goto bW
	}
	cx = cw
bX:
	cy = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(E+(O+ai))))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(E+(O+aj)))))
	if cz < cy {
		goto bY
	}
	cA = cz >> 5
bZ:
	Fn26750(m, cx, cy, cA, al)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if l3 != 0 {
		goto b0
	}
	cB = cv
b1:
	e1 = Fn26720(m, cB, ak)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cC = E + 128
	if cC != 1152 {
		ak = ak - -64
		E = cC
		al = al + 1
		goto bV
	}
	if l3 != 0 {
		goto b2
	}
	cD = 0
b3:
	if l3 != 0 {
		goto b4
	}
	cE = 4
b5:
	if l3 != 0 {
		goto b6
	}
	cF = 8
b7:
	F = 0
b8:
	G = b + 160
	e3 = 39
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(e3)
	e4 = 34
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(e4)
	*(*int32)(unsafe.Add(a, uint32(G))) = 24309316
	H = b + 96
	e5 = 8217
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(e5)
	e6 = 34
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(e6)
	*(*int32)(unsafe.Add(a, uint32(H))) = 24309316
	e7 = *(*int32)(unsafe.Add(a, uint32(F+(b+224+cF))))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(F+(b+224+cE)))))
	if cG < 0 {
		goto b9
	}
	cH = cG >> 5
ca:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(b)+164)))
	if cI < 0 {
		goto cb
	}
	cJ = cI >> 5
cc:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if cK < 0 {
		goto cd
	}
	cL = cK >> 5
ce:
	Fn26745(m, b+224+cD+F, cH, G, cJ, H, cL)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = Fn26714(m, H)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = Fn26714(m, G)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cM = F + 128
	if cM != 2688 {
		F = cM
		goto b8
	}
	ff = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ff)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if am < 0 {
		goto cf
	}
	an = am >> 5
cg:
	if an <= 0 {
		goto e
	}
	j = l1 + 6
	cN = 0
	cO = an
	cP = am
	x = cN
	ao = cN
	w = a9
	cQ = a9
ch:
	if uint32(cO) <= uint32(x) {
		goto ci
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cP&2 != 0 {
		goto cj
	}
	cR = fh
ck:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1+cR))))
	if k != 39 {
		goto cl
	}
	switch ao {
	case 0:
		goto cm
	case 1:
		goto cn
	case 2:
		goto co
	case 3:
		goto cp
	case 4:
		goto cq
	default:
	}
	l = w
	n = k
	o = 3
c:
	i = o
	d = x
	e = ao
	c = l
	g = n
b:
	switch i {
	case 0:
		goto cr
	case 1:
		goto cs
	case 2:
		goto ct
	case 3:
		goto cu
	case 4:
		goto cv
	case 5:
		goto cw
	case 6:
		goto cx
	default:
	}
	p = d + 1
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aO < 0 {
		goto cy
	}
	aP = aO >> 5
cz:
	if aP <= p {
		goto j
	}
	aQ = 3
	if uint32(aP) <= uint32(p) {
		J = d
		K = aQ
		L = p
		goto f
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aO&2 != 0 {
		goto cA
	}
	dK = gr
cB:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1+dK))))
	if aR != 39 {
		A = p
		B = aQ
		C = p
		D = aR
		goto d
	}
	i = 4
	d = p
	e = aQ
	c = p
	g = aR
	goto b
t:
	N = b + 224
	goto u
v:
	dS = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(dS)
	goto w
x:
	bc = 8
	goto y
z:
	bd = 4
	goto A
B:
	bf = dT
	goto C
a:
	return
D:
	bg = bb
	goto E
F:
	P = O
	goto G
H:
	dY = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(dY)
	goto I
J:
	bi = 136
	goto K
L:
	bj = 132
	goto M
N:
	bl = dZ
	goto O
P:
	bm = bh
	goto Q
R:
	Q = bn
	goto S
T:
	d4 = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(d4)
	goto U
V:
	bp = 264
	goto W
X:
	bq = 260
	goto Y
Z:
	bs = d5
	goto aa
ab:
	bt = bo
	goto ac
ad:
	R = bu
	goto ae
af:
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(ea)
	goto ag
ah:
	bw = 392
	goto ai
aj:
	bx = 388
	goto ak
al:
	bz = eb
	goto am
an:
	bA = bv
	goto ao
ap:
	S = bB
	goto aq
ar:
	eg = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(eg)
	goto as
at:
	bD = 520
	goto au
av:
	bE = 516
	goto aw
ax:
	bG = eh
	goto ay
az:
	bH = bC
	goto aA
aB:
	T = bI
	goto aC
aD:
	em = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(em)
	goto aE
aF:
	bK = 648
	goto aG
aH:
	bL = 644
	goto aI
aJ:
	bN = en
	goto aK
aL:
	bO = bJ
	goto aM
aN:
	U = bP
	goto aO
aP:
	es = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(es)
	goto aQ
aR:
	bR = 776
	goto aS
aT:
	bS = 772
	goto aU
aV:
	bU = et
	goto aW
aX:
	bV = bQ
	goto aY
aZ:
	V = bW
	goto a0
a1:
	ey = 2
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(ey)
	goto a2
a3:
	bY = 904
	goto a4
a5:
	bZ = 900
	goto a6
a7:
	b1 = ez
	goto a8
a9:
	b2 = bX
	goto ba
bb:
	W = b3
	goto bc
bd:
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(eE)
	goto be
bf:
	b5 = 1032
	goto bg
bh:
	b6 = 1028
	goto bi
bj:
	b8 = eF
	goto bk
bl:
	b9 = b4
	goto bm
bn:
	X = ca
	goto bo
bp:
	eK = 2
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(eK)
	goto bq
br:
	cc = 1160
	goto bs
bt:
	cd = 1156
	goto bu
bv:
	cf = eL
	goto bw
bx:
	cg = cb
	goto by
bz:
	Y = ch
	goto bA
bB:
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(eQ)
	goto bC
bD:
	cj = 1288
	goto bE
bF:
	ck = 1284
	goto bG
bH:
	cm = eR
	goto bI
bJ:
	cn = ci
	goto bK
bL:
	cq = co
	goto bM
bN:
	ai = 1416
	goto bO
bP:
	aj = 1412
	goto bQ
bR:
	cs = eV
	goto bS
bT:
	ct = cp
	goto bU
bW:
	cx = cv
	goto bX
bY:
	cA = eZ
	goto bZ
b0:
	cB = cw
	goto b1
b2:
	cD = 64
	goto b3
b4:
	cE = 68
	goto b5
b6:
	cF = 72
	goto b7
b9:
	cH = e7
	goto ca
cb:
	cJ = e8
	goto cc
cd:
	cL = e9
	goto ce
e:
	gV = Fn26714(m, b+2848)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = Fn26714(m, b+2784)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = Fn26714(m, b+2720)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = Fn26714(m, b+2656)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = Fn26714(m, b+2592)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = Fn26714(m, b+2528)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = Fn26714(m, b+2464)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = Fn26714(m, b+2400)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = Fn26714(m, b+2336)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn26714(m, b+2272)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = Fn26714(m, b+2208)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = Fn26714(m, b+2144)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = Fn26714(m, b+2080)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = Fn26714(m, b+2016)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = Fn26714(m, b+1952)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = Fn26714(m, b+1888)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = Fn26714(m, b+1824)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = Fn26714(m, b+1760)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = Fn26714(m, b+1696)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = Fn26714(m, b+1632)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = Fn26714(m, b+1568)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	hB = Fn26714(m, b+1504)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = Fn26714(m, b+1440)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	hF = Fn26714(m, b+1376)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = Fn26714(m, b+1312)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = Fn26714(m, b+1248)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = Fn26714(m, b+1184)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	hN = Fn26714(m, b+1120)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = Fn26714(m, b+1056)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = Fn26714(m, b+992)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = Fn26714(m, b+928)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = Fn26714(m, b+864)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = Fn26714(m, b+800)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	hZ = Fn26714(m, b+736)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	h1 = Fn26714(m, b+672)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = Fn26714(m, b+608)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = Fn26714(m, b+544)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = Fn26714(m, b+480)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = Fn26714(m, b+416)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ib = Fn26714(m, b+352)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = Fn26714(m, b+288)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = Fn26714(m, b+224)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	m.G0 = b + 2912
	return
cf:
	an = fg
	goto cg
ci:
	l = x
	n = cQ
	o = 0
	goto c
cq:
	l = w
	n = k
	o = 2
	goto c
cp:
	l = w
	n = k
	o = 4
	goto c
co:
	l = w
	n = k
	o = 7
	goto c
cn:
	l = w
	n = k
	o = 5
	goto c
cm:
	l = w
	n = k
	o = 6
	goto c
cl:
	l = x
	n = k
	o = 1
	goto c
cj:
	cR = j
	goto ck
f:
	i = 0
	d = J
	e = K
	c = L
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65799
	goto e
cC:
	i = 3
	d = t
	e = a7
	c = t
	g = a8
	goto b
d:
	i = 1
	d = A
	e = B
	c = C
	g = D
	goto b
ct:
	t = d + 1
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a5 < 0 {
		goto cD
	}
	a6 = a5 >> 5
cE:
	if a6 <= t {
		goto g
	}
	a7 = 5
	if uint32(a6) <= uint32(t) {
		J = d
		K = a7
		L = t
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a5&2 != 0 {
		goto cF
	}
	dP = gU
cG:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+dP))))
	if a8 == 39 {
		goto cC
	}
	A = t
	B = a7
	C = t
	D = a8
	goto d
j:
	gQ = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gQ)
	gR = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto e
l:
	s = a0 + 1
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if a1 < 0 {
		goto cH
	}
	a2 = a1 >> 5
cI:
	if a2 <= s {
		goto j
	}
	a3 = 4
	if uint32(a2) <= uint32(s) {
		J = a0
		K = a3
		L = s
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a1&2 != 0 {
		goto cJ
	}
	dO = gP
cK:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1+dO))))
	if a4 != 39 {
		A = s
		B = a3
		C = s
		D = a4
		goto d
	}
	i = 2
	d = s
	e = a3
	c = s
	g = a4
	goto b
cu:
	gI = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gI)
	gJ = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gL)
	gM = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	a0 = d
	goto l
m:
	r = d + 1
	gG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aW < 0 {
		goto cL
	}
	aX = aW >> 5
cM:
	if aX <= r {
		goto g
	}
	aY = 1
	if uint32(aX) <= uint32(r) {
		J = d
		K = aY
		L = r
		goto f
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aW&2 != 0 {
		goto cN
	}
	dN = gH
cO:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+dN))))
	if aZ != 39 {
		A = r
		B = aY
		C = r
		D = aZ
		goto d
	}
	i = 5
	d = r
	e = aY
	c = r
	g = aZ
	goto b
cv:
	gA = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gA)
	gB = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gD)
	gE = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto m
k:
	q = ag + 1
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aS < 0 {
		goto cP
	}
	aT = aS >> 5
cQ:
	if aT <= q {
		goto e
	}
	aU = 0
	if uint32(aT) <= uint32(q) {
		J = ag
		K = aU
		L = q
		goto f
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aS&2 != 0 {
		goto cR
	}
	dM = gz
cS:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+dM))))
	if aV != 39 {
		A = q
		B = aU
		C = q
		D = aV
		goto d
	}
	i = 6
	d = q
	e = aU
	c = q
	g = aV
	goto b
cw:
	gv = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gv)
	gw = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	ag = d
	goto k
cx:
	gs = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gs)
	gt = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto m
n:
	i = 7
	d = dL
	goto b
cs:
	if int32(1)<<(uint(e)%32)&25 != 0 {
		goto cT
	}
	cS = 0
cU:
	if cS == 0 {
		goto cV
	}
	au = -2688
cW:
	h = b + 224 + au
	av = h + 2696
	fq = *(*int32)(unsafe.Add(a, uint32(av)))
	aa = h + 2692
	c0 = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
	if c0 < 0 {
		goto cX
	}
	ab = c0 >> 5
cY:
	fr = m.G0
	y = fr - 16
	m.G0 = y
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aw = base.I32_extend16_s(c1)
	if aw < 0 {
		goto cZ
	}
	ac = aw >> 5
c0:
	if c < ac {
		goto c1
	}
	c2 = ac
c2:
	c3 = 0
	if c3 <= c {
		goto c3
	}
	ax = c3
c4:
	if c1&17 == 0 {
		goto c5
	}
c6:
	az = -2
	aA = l1 + 6
o:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA + ax<<1
	ft = Fn26703(m, b+160, 0, y+12, az)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fu
	m.G0 = y + 16
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+164)))
	if c8&1 != 0 {
		goto c7
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if da&1 != 0 {
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	db = base.I32_extend16_s(c8)
	if db < 0 {
		goto c8
	}
	aB = db >> 5
c9:
	fw = *(*int32)(unsafe.Add(a, uint32(av)))
	aC = base.I32_extend16_s(da)
	if aC < 0 {
		goto da
	}
	dc = aC >> 5
db:
	if aB != dc {
		goto h
	}
	dd = b + 160
	fx = *(*int32)(unsafe.Add(a, uint32(h+2704)))
	if aC&2 != 0 {
		goto dc
	}
	de = fx
dd:
	fy = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(dd)+4)))
	if fz&2 != 0 {
		goto de
	}
	df = fy
df:
	fA = Fn28009(m, df, de, aB<<1)
	a = m.M
	if base.B2i32(fA == 0) == 0 {
		goto h
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	dg = fB
dg:
	fC = *(*int32)(unsafe.Add(a, uint32(av)))
	dh = base.I32_extend16_s(dg)
	if dh < 0 {
		goto dh
	}
	di = dh >> 5
di:
	dj = c + di - 1
	if 2 <= uint32(e-3) {
		goto dj
	}
	fI = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(fI)
	fJ = Fn26695(m, l0, b+96, 0, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	dn = 0
	fL = *(*int32)(unsafe.Add(a, uint32(h+2760)))
	do = int32(*(*int16)(unsafe.Add(a, uint32(h+2756))))
	if do < dn {
		goto dk
	}
	dp = do >> 5
dl:
	fM = Fn26753(m, l0, h+2752, dn, dp)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = Fn26714(m, b+160)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ag = dj
	goto k
cr:
	A = d
	B = e
	C = c
	D = 65535
	goto d
cT:
	cS = base.B2i32(uint32(e) <= 4)
	goto cU
cV:
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(g)
	fi = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Z = c + 1
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ap < 0 {
		goto dm
	}
	aq = ap >> 5
dn:
	if aq <= Z {
		goto g
	}
	if uint32(Z) < uint32(aq) {
		goto do
	}
	cV = 65535
dp:
	cW = cV
	I = c + 2
	ar = c<<1 + 4
dq:
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(cW)
	fm = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if as < 0 {
		goto dr
	}
	at = as >> 5
ds:
	if at <= I {
		goto g
	}
	if uint32(I) < uint32(at) {
		goto dt
	}
	cZ = 65535
du:
	cW = cZ
	I = I + 1
	ar = ar + 2
	goto dq
dm:
	aq = fk
	goto dn
do:
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap&2 != 0 {
		goto dv
	}
	cT = fl
dw:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1+cT))))
	if cU == 39 {
		dL = Z
		goto n
	}
	cV = cU
	goto dp
dv:
	cT = j
	goto dw
dr:
	at = fo
	goto ds
dt:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if as&2 != 0 {
		goto dx
	}
	cX = fp
dy:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+ar))))
	if cY == 39 {
		dL = I
		goto n
	}
	cZ = cY
	goto du
dx:
	cX = j
	goto dy
dz:
	gk = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(gk)
	gl = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(g)
	gn = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ag = c
	goto k
p:
	dJ = dI + 1
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aM < 0 {
		goto dA
	}
	aN = aM >> 5
dB:
	if dJ < aN {
		cO = aN
		cP = aM
		x = dJ
		ao = e
		w = c
		cQ = g
		goto ch
	}
	if uint32(e-3) < 2 {
		goto j
	}
	if e == 0 {
		goto e
	}
	goto g
dC:
	aD = 0
dD:
	ad = b + 224 + aD
	dr = ad + 72
	fS = *(*int32)(unsafe.Add(a, uint32(dr)))
	aE = ad + 68
	ds = int32(*(*int16)(unsafe.Add(a, uint32(aE))))
	if ds < 0 {
		goto dE
	}
	ae = ds >> 5
dF:
	fT = m.G0
	z = fT - 16
	m.G0 = z
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aF = base.I32_extend16_s(dt)
	if aF < 0 {
		goto dG
	}
	af = aF >> 5
dH:
	if c < af {
		goto dI
	}
	du = af
dJ:
	dv = 0
	if dv <= c {
		goto dK
	}
	aG = dv
dL:
	if dt&17 == 0 {
		goto dM
	}
dN:
	aI = -2
	aJ = l1 + 6
q:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aJ + aG<<1
	fV = Fn26703(m, b+160, 0, z+12, aI)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fW
	m.G0 = z + 16
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+164)))
	if dA&1 != 0 {
		goto dO
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if dB&1 != 0 {
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dC = base.I32_extend16_s(dA)
	if dC < 0 {
		goto dP
	}
	aK = dC >> 5
dQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	aL = base.I32_extend16_s(dB)
	if aL < 0 {
		goto dR
	}
	dD = aL >> 5
dS:
	if aK != dD {
		goto i
	}
	dE = b + 160
	f0 = *(*int32)(unsafe.Add(a, uint32(ad+80)))
	if aL&2 != 0 {
		goto dT
	}
	dF = f0
dU:
	f1 = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+4)))
	if f2&2 != 0 {
		goto dV
	}
	dG = f1
dW:
	f3 = Fn28009(m, dG, dF, aK<<1)
	a = m.M
	if base.B2i32(f3 == 0) == 0 {
		goto i
	}
dX:
	if e != 0 {
		goto dY
	}
	f8 = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(f8)
	f9 = Fn26695(m, l0, b+96, 0, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(g)
	gb = Fn26695(m, l0, b+96, 0, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = Fn26714(m, b+160)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	a0 = c
	goto l
cX:
	ab = fq
	goto cY
cZ:
	ac = fs
	goto c0
c1:
	c2 = c
	goto c2
c3:
	ax = c2
	goto c4
c5:
	c4 = ac - ax
	if ab < c4 {
		goto dZ
	}
	c5 = c4
d0:
	c6 = 0
	if c6 <= ab {
		goto d1
	}
	ay = c6
d2:
	if aw&2 != 0 {
		goto d3
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c7 != 0 {
		az = ay
		aA = c7
		goto o
	}
	goto c6
dZ:
	c5 = ab
	goto d0
d1:
	ay = c5
	goto d2
d3:
	az = ay
	aA = l1 + 6
	goto o
h:
	fQ = Fn26714(m, b+160)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dq = au + 128
	if dq != 0 {
		au = dq
		goto cW
	}
	goto dC
c7:
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if c9&1 != 0 {
		dg = c9
		goto dg
	}
	goto h
c8:
	aB = fv
	goto c9
da:
	dc = fw
	goto db
dc:
	de = h + 2694
	goto dd
de:
	df = b + 166
	goto df
dh:
	di = fC
	goto di
dj:
	dk = 0
	fD = *(*int32)(unsafe.Add(a, uint32(h+2760)))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(h+2756))))
	if dl < dk {
		goto d4
	}
	dm = dl >> 5
d5:
	fE = Fn26753(m, l0, h+2752, dk, dm)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = Fn26714(m, b+160)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	dI = dj
	goto p
d4:
	dm = fD
	goto d5
dk:
	dp = fL
	goto dl
r:
	dI = c
	goto p
d6:
	if uint32(e-3) < 2 {
		goto dz
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(g)
	gh = Fn26695(m, l0, b+160, 0, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto r
dE:
	ae = fS
	goto dF
dG:
	af = fU
	goto dH
dI:
	du = c
	goto dJ
dK:
	aG = du
	goto dL
dM:
	dw = af - aG
	if ae < dw {
		goto d7
	}
	dx = dw
d8:
	dy = 0
	if dy <= ae {
		goto d9
	}
	aH = dy
ea:
	if aF&2 != 0 {
		goto eb
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dz != 0 {
		aI = aH
		aJ = dz
		goto q
	}
	goto dN
d7:
	dx = ae
	goto d8
d9:
	aH = dx
	goto ea
eb:
	aI = aH
	aJ = l1 + 6
	goto q
i:
	gf = Fn26714(m, b+160)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	dH = aD + 128
	if dH != 2688 {
		aD = dH
		goto dD
	}
	goto d6
dO:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if fX&1 != 0 {
		goto dX
	}
	goto i
dP:
	aK = fY
	goto dQ
dR:
	dD = fZ
	goto dS
dT:
	dF = ad + 70
	goto dU
dV:
	dG = b + 166
	goto dW
dY:
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(g)
	f4 = Fn26695(m, l0, b+96, 0, 1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = Fn26714(m, b+160)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto r
dA:
	aN = gj
	goto dB
cy:
	aP = gq
	goto cz
cA:
	dK = j
	goto cB
cP:
	aT = gy
	goto cQ
cR:
	dM = j
	goto cS
cL:
	aX = gG
	goto cM
cN:
	dN = j
	goto cO
cH:
	a2 = gO
	goto cI
cJ:
	dO = j
	goto cK
cD:
	a6 = gT
	goto cE
cF:
	dP = j
	goto cG
}
func Fn23917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ag, bW, ah, ai int32
	var aj, k, bX, bY, bZ, b0, b1, b2, b3, b4, ak, b5, z, b6, d, b7 int32
	var b8, i, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, al, co, cp, cq, am, cr, cs, an, ct, cu, cv, ao, cw, cx, cy int32
	var cz, o, cA, cB, cC, cD, cE, e, ap, g, cF, E, r, cG, aq, cH int32
	var cI, cJ, cK, cL, cM, ar, cN, as, cO, at, cP, au, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, av, cY, aw, cZ, c0, c1, ax, c2, ay, az, c3, c4 int32
	var c5, c6, s, c7, aA, c8, c9, da, db, dc, dd, F, aB, aC, aD, aE int32
	var aF, de, G, df, H, dg, dh, di, I, aG, aH, aI, aJ, aK, dj, J int32
	var dk, K, dl, dm, dn, do, dp, aL, aM, aN, aO, aP, aQ, dq, L, dr int32
	var aR, A, ds, aS, dt, aT, aU, du, dv, dw, dx, B, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, C, dI, aV, dJ, aW, aX, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, c, dT, dU, dV, dW, dX, dY, aY, N, aZ, dZ int32
	var d0, a0, d1, d2, d3, a1, a2, d4, d5, a3, d6, d7, d8, d9, ea, eb int32
	var p, ec, ed, a4, ee, ef, a5, eg, eh, ei, ej, ek, el, em, en, a6 int32
	var eo, ep, a7, O, a8, eq, er, a9, es, et, eu, ba, bb, ev, ew, bc int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, bd, f, P, eH, eI, Q int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, be, eS, bf, bg, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, R, e4, e5, e6, S, e7, e8, e9 int32
	var fa, bh, fb, h, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, bi, fC int32
	var bj, fD, q, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, T, bk, fO int32
	var fP, fQ, fR, U, fS, l, fT, fU, fV, V, fW, bl, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, W, bm, f6, f7, f8, bn, bo, f9, ga, bp, bq int32
	var br, gb, gc, bs, t, gd, ge, gf, gg, gh, u, X, Y, gi, bt, gj int32
	var gk, gl, gm, gn, D, gp, bu, gq, bv, bw, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, bx, gA, j, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, by, gP, gQ, gR, gS, bz, gT, bA, gU, gV, gW, gX int32
	var gY, Z, gZ, g0, g1, bB, g2, g3, g4, g5, g6, aa, g7, g8, bC, g9 int32
	var ha, bD, bE, hb, n, b, ab, hc, hd, he, hf, ac, hg, hh, hi, hj int32
	var ad, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, bF, hu, bG, bH, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, bI, ae int32
	var v, w, hK, bJ, hL, hM int32
	var hN, x, y, af int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cb, cd, cg, ci, cm, cp, cr, cw, cB, cL, cU, cW, c0, c3, c5, dc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dh, dm, do, du, dw, dy, dB, dF, dK, dM, dP, dU, dZ, d2, d4, ea
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ee, eh, ej, em, eo, eq, et, ev, ez, eC, eE, eQ, eT, eV, eX, e0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e2, e5, e8, fc, fe, fg, fi, fk, fm, fo, fq, fs, fu, fw, fz, fE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fG, fI, fK, fM, fP, fV, f2, f4, f7, f9, gb, ge, gi, gk, gm, gr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gt, gx, gB, gD, gF, gH, gJ, gL, gN, gQ, gV, g0, g3, g9, hr, hv
	_, _, _ = hx, hz, hC
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bK {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bN == 3 {
		goto F
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if bP == 9 {
		goto G
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bR == -3 {
		goto H
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if bT == 1 {
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ag = 1
	if uint32(bV-ag) <= uint32(ag) {
		goto J
	}
K:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if 0 < ah {
		k = ah
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	if 0 < ai {
		k = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if aj <= 0 {
		goto L
	}
	k = aj
e:
	bX = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bX)
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	Fn26696(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	return
E:
	bL = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	Fn26696(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		return
	}
a:
	return
L:
	bZ = *(*int32)(unsafe.Add(a, _consts[63]))
	if bZ == 2 {
		goto m
	}
	b0 = Fn26563(m, 25706480)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto m
	}
	Fn23912(m, l2)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[64])) = b3
	Fn26564(m, 25706480)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
n:
	b5 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	z = 0
	b6 = m.G0
	d = b6 - 80
	m.G0 = d
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z < b7 {
		goto b
	}
	b8 = m.G0
	i = b8 - 32
	m.G0 = i
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch b9 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		o = z
	}
g:
	m.G0 = i + 32
	if o != 0 {
		goto O
	}
P:
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cD {
		goto b
	}
	cE = m.G0
	e = cE - 112
	m.G0 = e
	ap = l1 + 16
	g = Fn23493(m, e+100, ap)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	E = l1 + 28
	r = e + 24
	cG = 17
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(cG)
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+8)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = 23905156
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, E, r)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn23502(m, r)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cJ == 0 {
		goto Q
	}
R:
	av = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if av == -1 {
		goto S
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[65])))
	aw = cY
T:
	cZ = Fn28015(m, 8412208, aw)
	a = m.M
	if cZ == 0 {
		goto U
	}
	s = e + 24
	c7 = 17
	*(*uint8)(unsafe.Add(a, uint32(s)+10)) = uint8(c7)
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(s))) = 23905156
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	da = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, g, s)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn23502(m, s)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if da != 0 {
		B = 0
		goto j
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if F == -1 {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aB != 0 {
		goto W
	}
	aE = -1
	if F < 0 {
		G = aE
		goto o
	}
	aF = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if aF < 0 {
		G = aE
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[66])))
	G = de + aF
o:
	df = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[67])))
	H = df
p:
	dg = Fn28015(m, 8469940, H)
	a = m.M
	if dg == 0 {
		goto X
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if I == -1 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG != 0 {
		goto Z
	}
	aJ = -1
	if I < 0 {
		J = aJ
		goto q
	}
	aK = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if aK < 0 {
		J = aJ
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[66])))
	J = dj + aK
q:
	dk = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[67])))
	K = dk
r:
	dl = Fn28015(m, 8830431, K)
	a = m.M
	if dl == 0 {
		goto aa
	}
	do = Fn26695(m, l0, 23916218, 0, -1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 23916218
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aL != 0 {
		goto ab
	}
	aO = -1
	aP = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if aP < 0 {
		L = aO
		goto s
	}
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if aQ < 0 {
		L = aO
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[66])))
	L = dq + aQ
s:
	dr = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[67])))
	aR = dr
ac:
	A = Fn26773(m, e+24, aR)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aS = 0
	dt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(A)+4)))
	if aT < aS {
		goto ad
	}
	aU = aT >> 5
ae:
	du = Fn26753(m, l0, A, aS, aU)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = Fn26714(m, A)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
t:
	B = 1
j:
	dy = Fn23502(m, g)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.G0 = e + 112
	if B != 0 {
		goto af
	}
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dD {
		goto b
	}
	dE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+152)))
	if 0 < dE {
		goto ah
	}
ai:
	dS = m.G0
	c = dS - 160
	m.G0 = c
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch dT - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4, 5, 6:
		goto an
	case 7:
		goto ao
	default:
		S = 0
	}
u:
	m.G0 = c + 160
	if S != 0 {
		goto ap
	}
aq:
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fa {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if bh != 4 {
		goto ar
	}
as:
	bi = 0
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+76)))
	if fC == 65533 {
		T = bi
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	switch bj - 2 {
	case 0:
		T = bi
		goto k
	default:
	case 3:
		goto at
	}
	fD = m.G0
	q = fD - 32
	m.G0 = q
	switch bj {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = bO
	goto e
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	k = bQ
	goto e
H:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	k = bS
	goto e
I:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	k = bU
	goto e
J:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if bW == 0 {
		k = 7
		goto e
	}
	goto K
m:
	ak = *(*int32)(unsafe.Add(a, _consts[64]))
	if ak <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	goto n
b:
	m.G0 = d + 80
	return
M:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cf == 3 {
		goto az
	}
	ci = Fn26695(m, l0, 23916142, 0, -1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 23916142
aA:
	ck = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	if 2 <= ck {
		goto aB
	}
aC:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if cu == 0 {
		goto aD
	}
	cv = 47
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(cv)
	ao = 1
	cw = Fn26695(m, l0, i+30, 0, ao)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn23910(m, cy, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	o = ao
	goto g
N:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ca {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	o = z
	goto g
aE:
	cd = Fn26695(m, l0, 23916090, 0, -1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 23916090
	o = 1
	goto g
aF:
	cb = Fn26695(m, l0, 23916064, 0, -1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 23916064
	o = 1
	goto g
az:
	cg = Fn26695(m, l0, 23916118, 0, -1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 23916118
	goto aA
aB:
	cl = 47
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(cl)
	cm = Fn26695(m, l0, i+30, 0, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	al = int32(*(*int16)(unsafe.Add(a, uint32(l1)+10)))
	co = 42
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(co)
	cp = Fn26695(m, l0, i+30, 0, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if 0 < al {
		goto aG
	}
aH:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ct {
		o = z
		goto g
	}
	goto aC
aG:
	am = al
aI:
	cr = Fn26725(m, l0, 101)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	an = am - 1
	if an != 0 {
		am = an
		goto aI
	}
	goto aH
aD:
	o = 1
	goto g
O:
	cA = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cA)
	cB = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto P
Q:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(ap)+10)))
	if ar == -1 {
		goto aJ
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[65])))
	as = cN
aK:
	cO = Fn28015(m, 8412208, as)
	a = m.M
	if cO != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	B = 0
	goto j
aN:
	Fn23684(m, e+88, E, l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn23685(m, e+24, g, e+88, l2)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn23496(m, g, e+24)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn23502(m, e+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn23502(m, e+88)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto R
aJ:
	as = 9357320
	goto aK
aL:
	at = int32(*(*int8)(unsafe.Add(a, uint32(E)+10)))
	if at == -1 {
		goto aO
	}
	cP = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[65])))
	au = cP
aP:
	cQ = Fn28015(m, 8412208, au)
	a = m.M
	if cQ != 0 {
		goto aN
	}
	goto aM
aO:
	au = 9357320
	goto aP
S:
	aw = 9357320
	goto T
U:
	c0 = Fn26695(m, l0, 23916164, 0, -1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 23916164
	ax = Fn23034(m, e+24, g, l2)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay <= 0 {
		goto aQ
	}
aR:
	c5 = Fn23502(m, ax)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	B = base.B2i32(ay <= 0)
	goto j
aQ:
	az = ax + 12
	c3 = Fn26695(m, l0, az, 0, -1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	goto aR
V:
	H = 9357320
	goto p
W:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if aC != 0 {
		goto aS
	}
	aD = 9357320
aT:
	H = aD
	goto p
aS:
	aD = aC
	goto aT
X:
	dh = Fn26695(m, l0, 23916184, 0, -1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 23916184
	goto t
Y:
	K = 9357320
	goto r
Z:
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	if aH != 0 {
		goto aU
	}
	aI = 9357320
aV:
	K = aI
	goto r
aU:
	aI = aH
	goto aV
aa:
	dm = Fn26695(m, l0, 23916200, 0, -1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23916200
	goto t
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	if aM != 0 {
		goto aW
	}
	aN = 9357320
aX:
	aR = aN
	goto ac
aW:
	aN = aM
	goto aX
ad:
	aU = dt
	goto ae
af:
	dA = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dA)
	dB = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto ag
ah:
	dF = Fn26695(m, l0, 23916230, 0, -1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23916230
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	C = Fn26705(m, d+16, dH, -1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aV = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if aW < aV {
		goto aY
	}
	aX = aW >> 5
aZ:
	dK = Fn26753(m, l0, C, aV, aX)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = Fn26714(m, C)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(dO)
	dP = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dR {
		goto b
	}
	goto ai
aY:
	aX = dJ
	goto aZ
c:
	R = 1
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if e4 != R {
		S = R
		goto u
	}
	e5 = Fn26695(m, l0, 23916430, 0, -1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23916430
	S = R
	goto u
ao:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if eZ == 0 {
		goto a0
	}
	e2 = Fn26695(m, l0, 23916382, 0, -1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 23916382
	goto c
an:
	eE = Fn26695(m, l0, 23916284, 0, -1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 23916284
	eG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+58)))
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l1)+56)))
	hN = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+48)))
	f = c + 96
	x = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(P)
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = x
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23910404
	Fn23613(m, f, hN)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = m.G0
	Q = eI - 16
	m.G0 = Q
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eJ == 0 {
		goto v
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eL = Fn25788(m, eK, bd, c+104)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	eN = Fn25788(m, eM, bd, c+128)
	a = m.M
	if (eL|eN)&255 != 0 {
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eQ = Fn25788(m, eO, eP, Q+12)
	a = m.M
v:
	m.G0 = Q + 16
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0 - eG
	Fn23641(m, c+32, f)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	be = 0
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(c)+36)))
	if bf < be {
		goto a1
	}
	bg = bf >> 5
a2:
	eT = Fn26753(m, l0, c+32, be, bg)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn26714(m, c+32)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn23597(m, f)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto c
am:
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	Fn23916(m, d6, d7, l0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(d9)
	ea = Fn26695(m, l0, c+96, 0, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if ec == 1 {
		goto a3
	}
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < O {
		goto a4
	}
a5:
	if p == -1 {
		goto a6
	}
	ba = p - O
	if ba <= 0 {
		goto w
	}
	bb = ba
a7:
	ev = Fn26725(m, l0, 35)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bc = bb - 1
	if bc != 0 {
		bb = bc
		goto a7
	}
w:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ex == 0 {
		goto a8
	}
	eB = 115
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(eB)
	eC = Fn26695(m, l0, c+96, 0, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto c
al:
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l1)+54)))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l1)+52)))
	if 0 < N {
		goto a9
	}
ba:
	if aY == -1 {
		goto bb
	}
	a1 = aY - N
	if a1 <= 0 {
		goto c
	}
	a2 = a1
bc:
	d4 = Fn26725(m, l0, 35)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a3 = a2 - 1
	if a3 != 0 {
		a2 = a3
		goto bc
	}
	goto c
ak:
	dW = int32(*(*int16)(unsafe.Add(a, uint32(l1)+48)))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+50)))
	Fn23916(m, dW, dX, l0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto c
aj:
	dU = Fn26695(m, l0, 23916244, 0, -1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23916244
	goto c
a9:
	aZ = N
bd:
	dZ = Fn26725(m, l0, 64)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a0 = aZ - 1
	if a0 != 0 {
		aZ = a0
		goto bd
	}
	goto ba
bb:
	d1 = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(d1)
	d2 = Fn26695(m, l0, c+96, 0, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto c
a3:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ed == 0 {
		goto be
	}
	ej = Fn26725(m, l0, 64)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if p == -1 {
		goto bf
	}
	if p < 2 {
		goto c
	}
	a6 = (p-2)&65535 + 1
bg:
	eo = Fn26725(m, l0, 35)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	a7 = a6 - 1
	if a7 != 0 {
		a6 = a7
		goto bg
	}
	goto c
be:
	if 0 < p {
		goto bh
	}
bi:
	eg = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(eg)
	eh = Fn26695(m, l0, c+96, 0, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto c
bh:
	a4 = p
bj:
	ee = Fn26725(m, l0, 64)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	a5 = a4 - 1
	if a5 != 0 {
		a4 = a5
		goto bj
	}
	goto bi
bf:
	el = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(el)
	em = Fn26695(m, l0, c+96, 0, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto c
a4:
	a8 = O
bk:
	eq = Fn26725(m, l0, 64)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	a9 = a8 - 1
	if a9 != 0 {
		a8 = a9
		goto bk
	}
	goto a5
a6:
	es = 42
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(es)
	et = Fn26695(m, l0, c+96, 0, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto w
a8:
	ey = 114
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(ey)
	ez = Fn26695(m, l0, c+96, 0, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto c
a1:
	bg = eS
	goto a2
a0:
	e0 = Fn26695(m, l0, 23916326, 0, -1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 23916326
	goto c
ap:
	e7 = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(e7)
	e8 = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aq
ar:
	fb = m.G0
	h = fb - 48
	m.G0 = h
	switch bh {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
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
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 48
	fy = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fy)
	fz = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fB {
		goto b
	}
	goto as
bl:
	fw = Fn26695(m, l0, 23914766, 0, -1)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 23914766
	goto d
bs:
	fu = Fn26695(m, l0, 23915212, 0, -1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 23915212
	goto d
br:
	fs = Fn26695(m, l0, 23915168, 0, -1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 23915168
	goto d
bq:
	fq = Fn26695(m, l0, 23915120, 0, -1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 23915120
	goto d
bv:
	fo = Fn26695(m, l0, 23915070, 0, -1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 23915070
	goto d
bu:
	fm = Fn26695(m, l0, 23915016, 0, -1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 23915016
	goto d
bt:
	fk = Fn26695(m, l0, 23914970, 0, -1)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 23914970
	goto d
bp:
	fi = Fn26695(m, l0, 23914922, 0, -1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 23914922
	goto d
bo:
	fg = Fn26695(m, l0, 23914888, 0, -1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 23914888
	goto d
bn:
	fe = Fn26695(m, l0, 23914850, 0, -1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 23914850
	goto d
bm:
	fc = Fn26695(m, l0, 23914810, 0, -1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 23914810
	goto d
x:
	if bk != 0 {
		goto bw
	}
bx:
	fR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < fR {
		goto b
	}
	U = 0
	fS = m.G0
	l = fS - 32
	m.G0 = l
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+108)))
	if fT != 0 {
		t = U
		goto h
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+100)))
	if fU == 65535 {
		t = U
		goto h
	}
	fV = Fn23706(m, l+20, 1, -1, 0)
	a = m.M
	V = l1 + 100
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bl = l + 20
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+2)))
	if base.B2i32(fW == fX)&base.B2i32(fY == fZ) != 0 {
		t = U
		goto h
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if f0 != 0 {
		goto y
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+102)))
	if f1 != 0 {
		goto y
	}
	f2 = Fn26695(m, l0, 23916436, 0, -1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 23916436
	t = 1
h:
	m.G0 = l + 32
	if t != 0 {
		goto by
	}
bz:
	gg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gg {
		goto b
	}
	gh = m.G0
	u = gh - 80
	m.G0 = u
	X = l1 + 112
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	gi = base.B2i32(Y == 2)
	if Y == 2 {
		goto bA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(gv == 1) == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
l:
	m.G0 = u + 80
	if Y == 2 {
		goto bB
	}
bC:
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gz {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	switch bx - 1 {
	case 0, 6:
		by = 0
		goto z
	default:
	}
	gA = m.G0
	j = gA - 32
	m.G0 = j
	switch bx {
	case 0:
		goto bD
	case 1:
		goto bE
	case 2:
		goto bF
	case 3:
		goto bG
	case 4:
		goto bH
	case 5:
		goto bI
	case 6:
		goto bJ
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bk = T
	goto x
at:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	bk = 0
	goto x
i:
	m.G0 = q + 32
	T = 1
	goto k
au:
	fM = Fn26695(m, l0, 23915264, 0, -1)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 23915264
	goto i
ay:
	fK = Fn26695(m, l0, 23915362, 0, -1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 23915362
	goto i
ax:
	fI = Fn26695(m, l0, 23915328, 0, -1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 23915328
	goto i
aw:
	fG = Fn26695(m, l0, 23915306, 0, -1)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 23915306
	goto i
av:
	fE = Fn26695(m, l0, 23915284, 0, -1)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 23915284
	goto i
bw:
	fO = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(fO)
	fP = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto bx
y:
	f4 = Fn26695(m, l0, 23916476, 0, -1)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 23916476
	W = int32(*(*int16)(unsafe.Add(a, uint32(l1)+100)))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(l1)+102)))
	if bm == -1 {
		goto bK
	}
	bn = bm - W
	if bn <= 0 {
		goto A
	}
	bo = bn
bL:
	f9 = Fn26725(m, l0, 35)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	bp = bo - 1
	if bp != 0 {
		bo = bp
		goto bL
	}
A:
	bq = 1
	if W <= 0 {
		t = bq
		goto h
	}
	br = W
bM:
	gb = Fn26725(m, l0, 48)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bs = br - 1
	if bs != 0 {
		br = bs
		goto bM
	}
	t = bq
	goto h
bK:
	f6 = 42
	*(*uint16)(unsafe.Add(a, uint32(l)+20)) = uint16(f6)
	f7 = Fn26695(m, l0, l+20, 0, 1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto A
by:
	gd = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gd)
	ge = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto bz
bA:
	bt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gj = Fn28015(m, bt+73, 8642100)
	a = m.M
	if gj == 0 {
		goto bN
	}
	gm = Fn26695(m, l0, 23916518, 0, -1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 23916518
	D = Fn26705(m, u+16, bt+73, -1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	bu = 0
	gq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(D)+4)))
	if bv < bu {
		goto bO
	}
	bw = bv >> 5
bP:
	gr = Fn26753(m, l0, D, bu, bw)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = Fn26714(m, D)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto l
bN:
	gk = Fn26695(m, l0, 23916506, 0, -1)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 23916506
	goto l
bO:
	bw = gq
	goto bP
bB:
	gw = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gw)
	gx = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto bC
z:
	if by != 0 {
		goto bQ
	}
bR:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gS {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	switch bz {
	case 0, 9:
		bA = 0
		goto bS
	default:
	}
	Fn23910(m, bz, l0)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	bA = 1
bS:
	if bA != 0 {
		goto bT
	}
bU:
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gX {
		goto b
	}
	gY = m.G0
	Z = gY - 16
	m.G0 = Z
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch gZ {
	case 0, 2:
		bB = 0
		goto B
	case 1:
		goto bV
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = j + 32
	by = 1
	goto z
bD:
	gN = Fn26695(m, l0, 23915394, 0, -1)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 23915394
	goto f
bJ:
	gL = Fn26695(m, l0, 23915620, 0, -1)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 23915620
	goto f
bI:
	gJ = Fn26695(m, l0, 23915582, 0, -1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 23915582
	goto f
bH:
	gH = Fn26695(m, l0, 23915546, 0, -1)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 23915546
	goto f
bG:
	gF = Fn26695(m, l0, 23915506, 0, -1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 23915506
	goto f
bF:
	gD = Fn26695(m, l0, 23915464, 0, -1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 23915464
	goto f
bE:
	gB = Fn26695(m, l0, 23915430, 0, -1)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 23915430
	goto f
bQ:
	gP = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gP)
	gQ = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto bR
bT:
	gU = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gU)
	gV = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto bU
B:
	m.G0 = Z + 16
	if bB != 0 {
		goto bW
	}
bX:
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g5 {
		goto b
	}
	g6 = m.G0
	aa = g6 - 16
	m.G0 = aa
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	bC = g7 | g8
	if bC != 0 {
		goto bY
	}
bZ:
	m.G0 = aa + 16
	if bC != 0 {
		goto b0
	}
b1:
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hE {
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hF != -2 {
		goto b2
	}
	hG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+164)))
	if 0 < hG {
		goto b3
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if hH != 0 {
		goto b4
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if hI != 0 {
		goto b5
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if bI < 0 {
		goto b6
	}
	ae = bI >> 5
b7:
	if ae <= 0 {
		goto b
	}
	v = ae - 1
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if v != 0 {
		goto C
	}
	if w&1 == 0 {
		goto C
	}
	Fn26746(m, l0)
	a = m.M
b8:
	goto b
bV:
	g0 = Fn26695(m, l0, 23915994, 0, -1)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 23915994
	bB = 1
	goto B
bW:
	g2 = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(g2)
	g3 = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bX
bY:
	g9 = Fn26695(m, l0, 23916554, 0, -1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 23916554
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	hb = m.G0
	n = hb - 128
	m.G0 = n
	b = n - -64
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ab)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910404
	if bE != 0 {
		goto b9
	}
	Fn23631(m, b, 1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
ca:
	hj = m.G0
	ad = hj - 16
	m.G0 = ad
	hk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if hk == 0 {
		goto D
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hm = Fn25788(m, hl, bD, b+8)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ho = Fn25788(m, hn, bD, b+32)
	a = m.M
	if (hm|ho)&255 != 0 {
		goto D
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hr = Fn25788(m, hp, hq, ad+12)
	a = m.M
D:
	m.G0 = ad + 16
	Fn23638(m, b)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	Fn23641(m, n, b)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bF = 0
	hu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if bG < bF {
		goto cb
	}
	bH = bG >> 5
cc:
	hv = Fn26753(m, l0, n, bF, bH)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = Fn26714(m, n)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
cd:
	hz = Fn23597(m, b)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	m.G0 = n + 128
	goto bZ
b9:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if hc == 1 {
		goto ce
	}
cf:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ac)
	Fn23615(m, b, bE, l2)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hh <= 0 {
		goto ca
	}
	goto cd
ce:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25474(m, hd)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(hf)
	goto cf
cb:
	bH = hu
	goto cc
b0:
	hB = 32
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(hB)
	hC = Fn26695(m, l0, d+16, 0, 1)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b3:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b4:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	goto b
b6:
	ae = hJ
	goto b7
C:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w < 0 {
		goto cg
	}
	bJ = w >> 5
ch:
	if uint32(v) < uint32(bJ) {
		goto ci
	}
cj:
	goto b8
cg:
	bJ = hK
	goto ch
ci:
	if v <= 1023 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	hM = w | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(hM)
cl:
	goto cj
ck:
	hL = w&31 | v<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(hL)
	goto cl
}
func Fn24458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, jg, d, jh, ji, bU, ee, jj, ef, jk, jl, bV, eg, bW, jm, eh int32
	var ei, jn, jo, jp, jq, jr, bX, js, jt, ej, ek, ju, a0, bY, el, jv int32
	var jw, jx, jy, bZ, jz, jA, b0, jB, a1, em, en, a2, eo, jC, ar, ep int32
	var jD, eq, jE, er, jF, es, et, jG, as, jH, eu, ev, ab, b1, ew, I int32
	var at, ex, a3, b2, ey, ez, b3, b4, eA, eB, eC, b5, b6, eD, eE, a4 int32
	var au, jI, a5, b7, av, b8, jJ, eF, eG, b9, eH, ca, cb, eI, cc, cd int32
	var eJ, jK, ac, jL, eK, eL, aw, ce, eM, J, ax, eN, a6, cf, eO, eP int32
	var cg, ch, eQ, eR, eS, ci, cj, eT, eU, a7, ay, jM, a8, ck, a9, eV int32
	var jN, cl, eW, eX, cm, eY, cn, jO, jP, eZ, jQ, jR, v, jS, e0, e1 int32
	var az, co, e2, K, aA, e3, ba, cp, e4, e5, cq, cr, e6, e7, e8, cs int32
	var ct, e9, fa, bb, aB, jT, bc, cu, bd, fb, jU, cv, fc, fd, cw, jV int32
	var fe, jW, jX, jY, ff, fg, fh, jZ, j0, j1, j2, be, ad, fi, l, j3 int32
	var j4, j5, j6, cx, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var cy, fv, fw, j7, j8, j9, ka, cz, cA, fx, bf, fy, fz, fA, kb, fB int32
	var fC, fD, cB, L, n, N, O, kc, fE, kd, fF, fG, ke, kf, kg, w int32
	var kh, aC, ki, fH, bg, bh, kj, cC, q, kk, fI, fJ, bi, cD, fK, P int32
	var aD, fL, bj, cE, fM, fN, cF, cG, fO, fP, fQ, cH, cI, fR, fS, bk int32
	var aE, kl, bl, cJ, bm, km, kn, fT, ko, fU, cK, cL, fV, bn, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cM, f8, f9, ga, gb, gc int32
	var gd, ge, gf, cN, cO, kp, bo, kq, kr, gg, ks, cP, aF, gh, kt, ku int32
	var aG, kv, gi, gj, kw, kx, ae, gk, cQ, aH, cR, ky, gl, gm, aI, r int32
	var x, Q, y, s, kz, kA, gn, kB, kC, kD, kE, kF, kG, gp, kH, gq int32
	var kI, kJ, kK, kL, b, f, R, j, z, bp, kM, kN, af, kO, gr, cS int32
	var kP, gs, S, gt, gu, kQ, kR, e, kS, kT, gv, cT, gw, kU, gx, gy int32
	var ag, cU, gz, T, aJ, gA, bq, cV, gB, gC, cW, cX, gD, gE, gF, cY int32
	var cZ, gG, gH, br, aK, kV, bs, c0, aL, gI, gJ, gK, c1, gL, kW, c2 int32
	var ah, bt, bu, c3, bv, bw, kX, gM, gN, gO, gP, c4, kY, kZ, k0, U int32
	var bx, k1, k2, gQ, c5, gR, c6, t, c7, k3, gS, gT, k4, k5, c8, c9 int32
	var ai, k6, gU, gV, gW, k7, k8, gX, gY, gZ, g0, g1, da, k9, g2, la int32
	var A, aM, B, g3, C, g4, lb, lc, g5, g6, db, g7, V, aN, g8, by int32
	var dc, g9, ha, dd, de, hb, hc, hd, df, dg, he, hf, bz, aO, ld, bA int32
	var dh, bB, hg, hh, di, hi, hj, hk, hl, hm, hn, ho, dj, le, hp, hq int32
	var hr, dk, hs, ht, lf, hu, lg, hv, hw, aj, dl, hx, W, aP, hy, bC int32
	var dm, hz, hA, dn, do, hB, hC, hD, dp, dq, hE, hF, bD, aQ, lh, bE int32
	var dr, bF, hG, hH, hI, hJ, hK, hL, hM, ds, hN, dt, hO, du, dv, hP int32
	var dw, li, hQ, hR, dx, dy, lj, dz, dA, lk, hS, hT, ll, lm, hU, ln int32
	var lo, hV, hW, hX, hY, hZ, dB, lp, h0, lq, D, aR, E, h1, F, h2 int32
	var lr, ls, h3, h4, dC, h5, X, aS, h6, bG, dD, h7, h8, dE, dF, h9 int32
	var ia, ib, dG, dH, ic, id, bH, aT, lt, bI, dI, bJ, ie, ig, dJ, ih int32
	var ii, ij, ik, il, im, in, dK, lu, io, ip, iq, dL, ir, is, lv, it int32
	var lw, iu, iv, ak, dM, iw, Y, aU, ix, bK, dN, iy, iz, dO, dP, iA int32
	var iB, iC, dQ, dR, iD, iE, bL, aV, lx, bM, dS, bN, iF, iG, iH, iI int32
	var iJ, iK, iL, dT, iM, dU, iN, dV, dW, iO, dX, ly, iP, iQ, dY, iR int32
	var lz, lA, al, lB, iS, iT, G, o, lC, lD, h int32
	var k, lE, lF, iU, lG, dZ, iV, iW, lH, lI, lJ, iX, iY, iZ, lK, bO int64
	var i0, p, lL, i1, i2, i, lM, H, lN, i3, d0, lO, d1, am, lP, d2 int64
	var i4, d3, lQ, bP, d4, g, Z, i5, lR, aW, i6, lS, bQ, bR, d5, i7 int64
	var lT, i8, aX, an, i9, lU, bS, lV, ja, aY, ao, jb, u, jc, d6, ap int64
	var jd, d7, d8, d9, lW, aZ, aa, je, ea, aq, jf, eb, ec, ed, bT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jI, jM, jT, kl, kD, kI, kK, kV, kX, ld, lh, lt, lx
	c = 0
	k = 0
	jg = m.G0
	d = jg + -64
	m.G0 = d
	jh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < jh {
		h = d
		goto c
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bU < 0 {
		goto ap
	}
	ee = bU >> 5
aq:
	if ee == 0 {
		goto A
	}
	jj = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bU&2 != 0 {
		goto ar
	}
	ef = jj
as:
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	if jk != 65534 {
		goto A
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bV < 0 {
		goto at
	}
	eg = bV >> 5
au:
	if uint32(eg) < 2 {
		goto av
	}
	bW = 1
	jm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bV&2 != 0 {
		goto aw
	}
	eh = jm
ax:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+2)))
	switch ei - 10240 {
	case 0, 1:
		g = k
		goto b
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto aD
	case 8:
		goto aE
	case 9:
		goto aF
	case 10:
		goto aG
	case 11:
		goto aH
	case 12:
		L = c
		i = -71492444977363712
		n = c
		N = bW
		O = c
		goto e
	case 13:
		goto aI
	default:
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = h - -64
	return
B:
	bp = Fn24459(m, b, f, R, j)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < kN {
		h = z
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+476))
	i5 = 0
	if bp < 0 {
		aW = i5
		goto C
	}
	if af <= bp {
		aW = i5
		goto C
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lR = *(*int64)(unsafe.Add(a, uint32(kO+bp<<3)))
	aW = lR
C:
	gr = base.I32_wrap_i64(aW) & 3
	if f < gr {
		goto aJ
	}
	S = bp
	gt = gr
	bR = aW
aK:
	if bR&8 == 0 {
		goto D
	}
	if f != gt {
		goto D
	}
	G = f
	o = base.I32_wrap_i64(int64(uint64(bR) >> 28))
f:
	lC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < lC {
		goto aL
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b+lD<<3+192))) = base.I64_extend_i32_u(G<<8) + (base.I64_extend_i32_u(o<<24&1056964608) | (base.I64_extend_i32_u(o&1040384)<<43 | base.I64_extend_i32_u(o&8128)<<42)) + 4629700417037541376
	h = z
	goto c
A:
	kA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(kA)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(gn)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	kD = m.T0[kC].(func(*base.Module, int32, int32, int32, int32) int32)(m, gn, l2, d, l4)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if kF <= 0 {
		goto aM
	}
	gq = 8649292
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = gq
	kI = Fn26714(m, d)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	h = d
	goto c
ap:
	ee = ji
	goto aq
ar:
	ef = l2 + 6
	goto as
g:
	*(*int32)(unsafe.Add(a, uint32(r)+448)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+200)) = Z
	if x == 15 {
		h = s
		goto c
	}
	kz = *(*int32)(unsafe.Add(a, uint32(y)))
	if kz <= 0 {
		b = r
		f = x
		R = Q
		j = y
		z = s
		goto B
	}
	h = s
	goto c
b:
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = g
	goto g
e:
	kc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kc {
		g = k
		goto b
	}
	fE = Fn24460(m, l0, base.I32_wrap_i64(int64(uint64(i)>>32)), l4)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if L == 0 {
		w = fE
		goto E
	}
	fF = base.I32_wrap_i64(i)
	fG = Fn24463(m, l0, fE, int32(uint32(fF)>>16), 1, l4)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if O != 0 {
		w = fG
		goto E
	}
	kf = Fn24463(m, l0, fG, fF&16191, 2, l4)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	w = kf
E:
	kh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kh {
		g = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if w < 0 {
		H = k
		goto F
	}
	if aC <= w {
		H = k
		goto F
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lM = *(*int64)(unsafe.Add(a, uint32(ki+w<<3)))
	H = lM
F:
	if ei&1 != 0 {
		goto aO
	}
	if base.B2i32(N == 0)|base.B2i32(H&96 != 0) != 0 {
		goto aP
	}
	bg = int32(uint32(base.I32_wrap_i64(H)) >> 8)
	bh = bg & 1048575
	if bh != 0 {
		goto aQ
	}
	cC = l0 + 24
	q = base.I32_wrap_i64(int64(uint64(i) >> 32))
	kk = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	fI = 1
	fJ = kk - fI
	bi = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if fJ <= cD+fI {
		bm = cD
		goto l
	}
	fK = 4
	P = cD
	aD = fJ
aR:
	fL = 2
	bj = base.I32_div_s(P+aD, fL)
	cE = bj << (uint(fL) % 32)
	fM = *(*int32)(unsafe.Add(a, uint32(bi+cE)))
	if fM&128 == 0 {
		bk = bj
		aE = fM
		goto G
	}
	fN = bj + 1
	if fN == aD {
		goto H
	}
	cF = cE + (bi + fK)
	cG = fN
aS:
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fO&128 != 0 {
		goto aT
	}
	bk = cG
	aE = fO
G:
	kl = base.B2i32(uint32(q) < uint32(aE&-256))
	if uint32(q) < uint32(aE&-256) {
		goto aU
	}
	bl = bk
aV:
	if uint32(q) < uint32(aE&-256) {
		goto aW
	}
	cJ = aD
aX:
	if bl+1 < cJ {
		P = bl
		aD = cJ
		goto aR
	}
	bm = bl
l:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+44))
	fT = int32(*(*int8)(unsafe.Add(a, uint32(kn+base.I32_wrap_i64(int64(uint64(i)>>56))))))
	ko = *(*int32)(unsafe.Add(a, uint32(cC)))
	fU = ko + bm<<2
	cK = *(*int32)(unsafe.Add(a, uint32(fU+4)))
	if cK&128 != 0 {
		goto aY
	}
	bn = cK & 127
	if bn == 0 {
		cN = cK
		goto I
	}
	if q&65535 == 0 {
		goto aZ
	}
	f5 = 255
	f6 = int32(uint32(q)>>16) & f5
	f7 = int32(uint32(q)>>8)&f5 + bn - 2
	cM = base.I32_div_s(f7, int32(254))
	if fT != 0 {
		goto a0
	}
	gb = f6 + cM - 2
	gc = 254
	gd = base.I32_div_s(gb, gc)
	ge = gd
	gf = (gb-gd*gc)<<16 + 131072
a1:
	cN = q&-16777216 + ge<<24 | (gf | ((f7-cM*254)<<8 + 512))
I:
	cO = cN
a2:
	kp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kp {
		g = k
		goto b
	}
	bo = Fn24460(m, l0, cO, l4)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kr {
		g = k
		goto b
	}
	d0 = base.I64_extend_i32_u(cO)<<32 | 83887360
	if bo < 0 {
		g = d0
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if gg <= bo {
		g = d0
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lO = *(*int64)(unsafe.Add(a, uint32(ks+bo<<3)))
	cP = bo
	d1 = d0
	aF = gg
	am = lO
J:
	if am&96 == 0 {
		g = d1
		goto b
	}
	if am&64 != 0 {
		goto a3
	}
	gi = cP
	d2 = am
a4:
	if d2&32 == 0 {
		ae = gi
		goto m
	}
	gj = int32(uint32(base.I32_wrap_i64(d2))>>8) & 1048575
	if aF <= gj {
		ae = 0
		goto m
	}
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	kx = *(*int32)(unsafe.Add(a, uint32(kw+gj<<3)))
	ae = int32(uint32(kx) >> 8)
m:
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = base.I64_extend_i32_u(ae<<24&1056964608) | (base.I64_extend_i32_u(n<<8) | base.I64_extend_i32_u(ae&1040384)<<43 | base.I64_extend_i32_u(ae&8128)<<42) + 4629700417037541376
	goto g
K:
	cB = 1
	L = cB
	i = i2
	n = cB
	N = 0
	O = cB
	goto e
L:
	L = fD
	i = i1
	n = fB
	N = fC
	O = c
	goto e
az:
	fz = 2
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kb = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	lL = int64(*(*uint32)(unsafe.Add(a, uint32(fA+kb<<(uint(fz)%32)-4))))
	i1 = lL & 4294967167
	fB = fz
	fC = 0
	fD = 1
	goto L
at:
	eg = jl
	goto au
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9101230
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = 0
	goto g
aH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8902906
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = 0
	goto g
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if jV <= 0 {
		goto a5
	}
	i0 = 0
a6:
	p = i0
d:
	fy = 0
	i1 = p
	fB = c
	fC = fy
	fD = fy
	goto L
aF:
	cm = 0
	eY = l0 + 24
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jO = *(*int32)(unsafe.Add(a, uint32(cn)+60))
	if 17 < jO {
		goto a7
	}
	v = cm
M:
	if v == 0 {
		goto a8
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	e0 = 1
	e1 = jS - e0
	az = *(*int32)(unsafe.Add(a, uint32(eY)))
	co = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if e1 <= co+e0 {
		bd = co
		goto n
	}
	e2 = 4
	K = co
	aA = e1
a9:
	e3 = 2
	ba = base.I32_div_s(K+aA, e3)
	cp = ba << (uint(e3) % 32)
	e4 = *(*int32)(unsafe.Add(a, uint32(az+cp)))
	if e4&128 == 0 {
		bb = ba
		aB = e4
		goto N
	}
	e5 = ba + 1
	if e5 == aA {
		goto O
	}
	cq = cp + (az + e2)
	cr = e5
ba:
	e6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if e6&128 != 0 {
		goto bb
	}
	bb = cr
	aB = e6
N:
	jT = base.B2i32(uint32(v) < uint32(aB&-256))
	if uint32(v) < uint32(aB&-256) {
		goto bc
	}
	bc = bb
bd:
	if uint32(v) < uint32(aB&-256) {
		goto be
	}
	cu = aA
bf:
	if bc+1 < cu {
		K = bc
		aA = cu
		goto a9
	}
	bd = bc
n:
	fb = az + bd<<2
	jU = *(*int32)(unsafe.Add(a, uint32(fb)))
	if jU&-256 != v {
		goto bg
	}
	fd = v
bh:
	iZ = base.I64_extend_i32_u(fd)<<32 | 83887360
bi:
	L = c
	i = iZ
	n = c
	N = cm
	O = c
	goto e
aE:
	eJ = l0 + 24
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = jK + 1
	if ac == 0 {
		goto bj
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	eK = 1
	eL = jL - eK
	aw = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if eL <= ce+eK {
		a9 = ce
		goto o
	}
	eM = 4
	J = ce
	ax = eL
bk:
	eN = 2
	a6 = base.I32_div_s(J+ax, eN)
	cf = a6 << (uint(eN) % 32)
	eO = *(*int32)(unsafe.Add(a, uint32(aw+cf)))
	if eO&128 == 0 {
		a7 = a6
		ay = eO
		goto P
	}
	eP = a6 + 1
	if eP == ax {
		goto Q
	}
	cg = cf + (aw + eM)
	ch = eP
bl:
	eQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eQ&128 != 0 {
		goto bm
	}
	a7 = ch
	ay = eQ
P:
	jM = base.B2i32(uint32(ac) < uint32(ay&-256))
	if uint32(ac) < uint32(ay&-256) {
		goto bn
	}
	a8 = a7
bo:
	if uint32(ac) < uint32(ay&-256) {
		goto bp
	}
	ck = ax
bq:
	if a8+1 < ck {
		J = a8
		ax = ck
		goto bk
	}
	a9 = a8
o:
	eV = aw + a9<<2
	jN = *(*int32)(unsafe.Add(a, uint32(eV)))
	if jN&-256 != ac {
		goto br
	}
	eX = ac
bs:
	iY = base.I64_extend_i32_u(eX)<<32 | 83887360
bt:
	L = c
	i = iY
	n = c
	N = bW
	O = c
	goto e
aD:
	es = 0
	et = l0 + 24
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = jG + 1
	if as == es {
		iX = 0
		goto bu
	}
	jH = *(*int32)(unsafe.Add(a, uint32(et)+4))
	eu = 1
	ev = jH - eu
	ab = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ev <= b1+eu {
		av = b1
		goto p
	}
	ew = 4
	I = b1
	at = ev
bv:
	ex = 2
	a3 = base.I32_div_s(I+at, ex)
	b2 = a3 << (uint(ex) % 32)
	ey = *(*int32)(unsafe.Add(a, uint32(ab+b2)))
	if ey&128 == 0 {
		a4 = a3
		au = ey
		goto R
	}
	ez = a3 + 1
	if ez == at {
		goto S
	}
	b3 = b2 + (ab + ew)
	b4 = ez
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if eA&128 != 0 {
		goto bx
	}
	a4 = b4
	au = eA
R:
	jI = base.B2i32(uint32(as) < uint32(au&-256))
	if uint32(as) < uint32(au&-256) {
		goto by
	}
	a5 = a4
bz:
	if uint32(as) < uint32(au&-256) {
		goto bA
	}
	b7 = at
bB:
	if a5+1 < b7 {
		I = a5
		at = b7
		goto bv
	}
	av = a5
p:
	b8 = ab + av<<2
	jJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	eF = jJ & -256
	if eF != as {
		goto bC
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b8-4)))
	if ca&128 == 0 {
		goto bD
	}
	cb = av<<2 + ab - 8
bE:
	eI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eI&128 != 0 {
		cb = cb - 4
		goto bE
	}
	cc = ca
	cd = eI & -256
T:
	iX = base.I64_extend_i32_u(cc&-129) | base.I64_extend_i32_u(cd)<<32
bu:
	L = c
	i = iX
	n = c
	N = es
	O = c
	goto e
aC:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jF = *(*int32)(unsafe.Add(a, uint32(er)+8))
	lJ = int64(*(*uint32)(unsafe.Add(a, uint32(er+jF<<2))))
	L = c
	i = lJ<<32 | 83887360
	n = c
	N = bW
	O = c
	goto e
aB:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jE = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	lI = int64(*(*uint32)(unsafe.Add(a, uint32(eq+jE<<2-4))))
	i2 = lI & 4294967167
	goto K
aA:
	jw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jw {
		g = k
		goto b
	}
	jx = Fn24460(m, l0, 0, l4)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	bZ = Fn24463(m, l0, jx, 0, 1, l4)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jA {
		g = k
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	iU = 0
	if bZ < 0 {
		dZ = iU
		goto U
	}
	if b0 <= bZ {
		dZ = iU
		goto U
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lG = *(*int64)(unsafe.Add(a, uint32(jB+bZ<<3)))
	dZ = lG
U:
	iV = dZ
bF:
	a1 = int32(uint32(base.I32_wrap_i64(iV))>>8) & 1048575
	if a1 == 0 {
		goto i
	}
	if b0 <= a1 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	en = 3
	iW = *(*int64)(unsafe.Add(a, uint32(em+a1<<(uint(en)%32))))
	a2 = base.I32_wrap_i64(iW)
	switch a2 & en {
	case 0:
		goto i
	case 1:
		goto bG
	default:
		iV = iW
		goto bF
	}
ay:
	jn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jn {
		g = k
		goto b
	}
	jo = Fn24460(m, l0, 0, l4)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = Fn24463(m, l0, jo, 0, 1, l4)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	bX = Fn24463(m, l0, jq, 0, 2, l4)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jt {
		g = k
		goto b
	}
	if bX < 0 {
		goto h
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if ej <= bX {
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	ju = *(*int32)(unsafe.Add(a, uint32(ek+bX<<3)))
	a0 = int32(uint32(ju) >> 8)
	bY = a0 & 1048575
	if bY == 0 {
		goto h
	}
	if ej <= bY {
		goto h
	}
	lE = *(*int64)(unsafe.Add(a, uint32(ek+bY<<3)))
	if lE&11 != 10 {
		goto h
	}
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = base.I64_extend_i32_u(a0<<24&1056964608) | (base.I64_extend_i32_u(a0&1040384)<<43 | base.I64_extend_i32_u(a0&8128)<<42) + 4629700417037541888
	goto g
aw:
	eh = l2 + 6
	goto ax
a:
	return
h:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jv = *(*int32)(unsafe.Add(a, uint32(el)))
	lF = int64(*(*uint32)(unsafe.Add(a, uint32(el+jv<<2))))
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = lF & 4294967167
	goto g
i:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	jD = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	lH = int64(*(*uint32)(unsafe.Add(a, uint32(ep+jD<<2))))
	i2 = lH & 4294967167
	goto K
bG:
	if a2&8 == 0 {
		goto i
	}
	if a2&32 == 0 {
		ar = a1
		goto V
	}
	eo = int32(uint32(a2)>>8) & 1048575
	if uint32(b0) <= uint32(eo) {
		ar = 0
		goto V
	}
	jC = *(*int32)(unsafe.Add(a, uint32(em+eo<<3)))
	ar = int32(uint32(jC) >> 8)
V:
	r = l0
	x = l1
	Q = l3
	y = l4
	s = d
	Z = base.I64_extend_i32_u(ar<<24&1056964608) | (base.I64_extend_i32_u(ar&1040384)<<43 | base.I64_extend_i32_u(ar&8128)<<42) + 4629700417037541632
	goto g
S:
	eC = a3 - 1
	if eC == I {
		av = I
		goto p
	}
	b5 = eC
	b6 = b2 + (ab - ew)
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if eD&128 == 0 {
		a4 = b5
		au = eD
		goto R
	}
	eE = b5 - 1
	if eE != I {
		b5 = eE
		b6 = b6 - 4
		goto bH
	}
	av = I
	goto p
bx:
	eB = b4 + 1
	if eB != at {
		b3 = b3 + 4
		b4 = eB
		goto bw
	}
	goto S
by:
	a5 = I
	goto bz
bA:
	b7 = a4
	goto bB
bC:
	eG = 83887360
	b9 = b8 + 4
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if eH&128 != 0 {
		eG = eH
		b9 = b9 + 4
		goto bI
	}
	cc = eG
	cd = eF
	goto T
bD:
	cc = 83887360
	cd = ca & -256
	goto T
bj:
	iY = 0
	goto bt
Q:
	eS = a6 - 1
	if eS == J {
		a9 = J
		goto o
	}
	ci = cf + (aw - eM)
	cj = eS
bJ:
	eT = *(*int32)(unsafe.Add(a, uint32(ci)))
	if eT&128 == 0 {
		a7 = cj
		ay = eT
		goto P
	}
	eU = cj - 1
	if eU != J {
		ci = ci - 4
		cj = eU
		goto bJ
	}
	a9 = J
	goto o
bm:
	eR = ch + 1
	if eR != ax {
		cg = cg + 4
		ch = eR
		goto bl
	}
	goto Q
bn:
	a8 = J
	goto bo
bp:
	ck = a7
	goto bq
br:
	cl = eV + 4
bK:
	eW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eW&128 != 0 {
		cl = cl + 4
		goto bK
	}
	eX = eW
	goto bs
bL:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(jP+34))))
	if eZ == 0 {
		v = cm
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(jQ+eZ<<1))))
	v = jR << 16
	goto M
a7:
	jP = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	goto bL
a8:
	iZ = 0
	goto bi
O:
	e8 = ba - 1
	if e8 == K {
		bd = K
		goto n
	}
	cs = cp + (az - e2)
	ct = e8
bM:
	e9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if e9&128 == 0 {
		bb = ct
		aB = e9
		goto N
	}
	fa = ct - 1
	if fa != K {
		cs = cs - 4
		ct = fa
		goto bM
	}
	bd = K
	goto n
bb:
	e7 = cr + 1
	if e7 != aA {
		cq = cq + 4
		cr = e7
		goto ba
	}
	goto O
bc:
	bc = K
	goto bd
be:
	cu = bb
	goto bf
bg:
	cv = fb + 4
bN:
	fc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fc&128 != 0 {
		cv = cv + 4
		goto bN
	}
	fd = fc
	goto bh
a5:
	fe = *(*int32)(unsafe.Add(a, uint32(cw)))
	jW = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(fe)))
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(jX+1248))))
	ff = *(*int32)(unsafe.Add(a, uint32(jW+jY<<4)))
	if ff == 192 {
		goto bO
	}
	be = ff
	ad = cw
bP:
	fi = 192
	if be&fi == fi {
		goto bQ
	}
	bf = be
bR:
	i0 = base.I64_extend_i32_u(bf<<8&65280) | (base.I64_extend_i32_u(bf<<16&-16777216) | base.I64_extend_i32_u(bf&-65536)<<32)
	goto a6
bO:
	fg = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	jZ = *(*int32)(unsafe.Add(a, uint32(fh)))
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(jZ+1248))))
	j1 = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(j0<<4+j1)))
	be = j2
	ad = fg
	goto bP
bQ:
	l = be
bS:
	switch l&15 - 1 {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
	case 3, 6, 7, 8, 11, 12:
		goto bV
	case 4:
		goto bW
	case 5:
		goto bX
	case 9:
		goto bY
	case 10:
		goto bZ
	case 13:
		goto b0
	case 14:
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	p = 0
	goto d
b2:
	bf = cA
	goto bR
q:
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	fx = 192
	if cA&fx == fx {
		l = cA
		goto bS
	}
	goto b2
bY:
	ka = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = ka + int32(uint32(l)>>11)&2097148
	goto q
b1:
	cy = 19969
	fv = 18
	fw = base.I32_div_s(cy, fv)
	j7 = base.I32_rem_s(fw, int32(254))
	j8 = base.I32_div_s(cy, int32(4572))
	j9 = base.I32_rem_s(j8, int32(251))
	p = base.I64_extend_i32_u((cy-fw*fv)*14+2|(j7<<8+512)|(j9<<16+262144)|-33554432)<<32 | 83887360
	goto d
b0:
	j6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(j6+int32(uint32(l)>>10)&4194296)))
	cx = base.I32_wrap_i64(bO)
	fj = 255
	fk = (19968-cx>>8)*(cx&127) + base.I32_wrap_i64(int64(uint64(bO)>>40))&fj - 2
	fl = base.I32_div_s(fk, int32(254))
	fm = fl + base.I32_wrap_i64(int64(uint64(bO)>>48))&fj
	if cx&128 != 0 {
		goto b3
	}
	fq = fm - 2
	fr = 254
	fs = base.I32_div_s(fq, fr)
	ft = fs
	fu = (fq-fs*fr)<<16 + 131072
b4:
	p = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(bO)>>32))&-16777216+ft<<24|(fu|((fk-fl*254)<<8+512)))<<32 | 83887360
	goto d
bZ:
	j5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = j5
	goto q
bX:
	if l&7936 == 256 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	p = 0
	goto d
bW:
	if l&7936 == 256 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	p = 0
	goto d
bU:
	p = base.I64_extend_i32_u(l & -256)
	goto d
bT:
	p = base.I64_extend_i32_u(l&-256)<<32 | 83887360
	goto d
bV:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	p = 0
	goto d
b6:
	j3 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cz = j3 + int32(uint32(l)>>11)&2097148
	goto q
b5:
	j4 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	lK = *(*int64)(unsafe.Add(a, uint32(j4+int32(uint32(l)>>10)&4194296)))
	p = lK
	goto d
b3:
	fn = fm - 4
	fo = 251
	fp = base.I32_div_s(fn, fo)
	ft = fp
	fu = (fn-fp*fo)<<16 + 262144
	goto b4
r:
	if d4&8 == 0 {
		g = i
		goto b
	}
	g = base.I64_extend_i32_u(aI<<24&1056964608) | (base.I64_extend_i32_u(n<<8) | base.I64_extend_i32_u(aI&1040384)<<43 | base.I64_extend_i32_u(aI&8128)<<42) + 4629700417037541376
	goto b
b7:
	cQ = w
	cR = fH
	d3 = H
	gk = cQ
	aH = cR
	i4 = d3
b8:
	if aH < aC {
		goto b9
	}
	bP = 0
ca:
	gl = base.I32_wrap_i64(bP)
	if uint32(gl&3) < uint32(n) {
		aI = gk
		d4 = i4
		goto r
	}
	gm = int32(uint32(gl)>>8) & 1048575
	if gm != 0 {
		cQ = aH
		cR = gm
		d3 = bP
		gk = cQ
		aH = cR
		i4 = d3
		goto b8
	}
	aI = aH
	d4 = bP
	goto r
aO:
	fH = int32(uint32(base.I32_wrap_i64(H))>>8) & 1048575
	if fH == 0 {
		aI = w
		d4 = H
		goto r
	}
	goto b7
aP:
	cP = w
	d1 = i
	aF = aC
	am = H
	goto J
aQ:
	if bh < aC {
		goto cb
	}
	i3 = 0
cc:
	cP = bh
	d1 = base.I64_extend_i32_u(bg<<24&1056964608) | (base.I64_extend_i32_u(n<<8) | base.I64_extend_i32_u(bg&1040384)<<43 | base.I64_extend_i32_u(bg&8128)<<42) + 4629700417037541376
	aF = aC
	am = i3
	goto J
cb:
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lN = *(*int64)(unsafe.Add(a, uint32(kj+bh<<3)))
	i3 = lN
	goto cc
H:
	fQ = bj - 1
	if fQ == P {
		bm = P
		goto l
	}
	cH = cE + (bi - fK)
	cI = fQ
cd:
	fR = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fR&128 == 0 {
		bk = cI
		aE = fR
		goto G
	}
	fS = cI - 1
	if fS != P {
		cH = cH - 4
		cI = fS
		goto cd
	}
	bm = P
	goto l
aT:
	fP = cG + 1
	if fP != aD {
		cF = cF + 4
		cG = fP
		goto aS
	}
	goto H
aU:
	bl = P
	goto aV
aW:
	cJ = bk
	goto aX
aY:
	cL = fU + 8
ce:
	fV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fV&128 != 0 {
		cL = cL + 4
		goto ce
	}
	cN = fV
	goto I
aZ:
	fW = int32(uint32(q)>>16) & 255
	if fT != 0 {
		goto cf
	}
	f0 = fW + bn - 2
	f1 = 254
	f2 = base.I32_div_s(f0, f1)
	f3 = f2
	f4 = (f0-f2*f1)<<16 + 131072
cg:
	cO = f4 | (q&-16777216 + f3<<24)
	goto a2
cf:
	fX = fW + bn - 4
	fY = 251
	fZ = base.I32_div_s(fX, fY)
	f3 = fZ
	f4 = (fX-fZ*fY)<<16 + 262144
	goto cg
a0:
	f8 = f6 + cM - 4
	f9 = 251
	ga = base.I32_div_s(f8, f9)
	ge = ga
	gf = (f8-ga*f9)<<16 + 262144
	goto a1
a3:
	gh = int32(uint32(base.I32_wrap_i64(am))>>8) & 1048575
	if gh < aF {
		goto ch
	}
	aG = 0
ci:
	if aF <= aG {
		ae = aG
		goto m
	}
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lP = *(*int64)(unsafe.Add(a, uint32(kv+aG<<3)))
	gi = aG
	d2 = lP
	goto a4
ch:
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	ku = *(*int32)(unsafe.Add(a, uint32(kt+gh<<3)))
	aG = int32(uint32(ku)>>8) & 1048575
	goto ci
b9:
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	lQ = *(*int64)(unsafe.Add(a, uint32(ky+aH<<3)))
	bP = lQ
	goto ca
cj:
	kK = Fn26714(m, d)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if l1 == 15 {
		h = d
		goto c
	}
	b = l0
	f = l1
	R = l3
	j = l4
	z = d
	goto B
aM:
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gp = Fn24446(m, kG, d, l0+200, 0)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = gp
	if gp < 32 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	gq = 9249619
	goto aN
aJ:
	i6 = aW
ck:
	cS = base.I32_wrap_i64(int64(uint64(i6)>>28)) & 1048575
	if cS < af {
		goto cl
	}
	bQ = 0
cm:
	gs = base.I32_wrap_i64(bQ) & 3
	if f < gs {
		i6 = bQ
		goto ck
	}
	S = cS
	gt = gs
	bR = bQ
	goto aK
cl:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lS = *(*int64)(unsafe.Add(a, uint32(kP+cS<<3)))
	bQ = lS
	goto cm
D:
	if f == 0 {
		goto cn
	}
	if S < 0 {
		t = S
		goto s
	}
	if af <= S {
		t = S
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	i7 = *(*int64)(unsafe.Add(a, uint32(c5+S<<3)))
	if i7&67 != 64 {
		t = S
		goto s
	}
	gR = int32(uint32(base.I32_wrap_i64(i7))>>8) & 1048575
	if gR < af {
		goto co
	}
	i8 = 0
cp:
	aX = i8
j:
	c6 = int32(uint32(base.I32_wrap_i64(aX))>>8) & 1048575
	if af <= c6 {
		aX = 0
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(c5+c6<<3)))
	if an&8 != 0 {
		aX = an
		goto j
	}
	if uint64(an) < 360287970189639680 {
		aX = an
		goto j
	}
	if an&2 != 0 {
		aX = an
		goto j
	}
	t = c6
s:
	if 2 <= f {
		goto cq
	}
	ai = t
cr:
	jb = 0
	if ai < 0 {
		aa = jb
		goto t
	}
	if af <= ai {
		aa = jb
		goto t
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	gU = 3
	u = *(*int64)(unsafe.Add(a, uint32(k6+ai<<(uint(gU)%32))))
	if base.I32_wrap_i64(u)&gU != f {
		aa = u
		goto t
	}
	if uint64(u) <= 281474976710655 {
		goto cs
	}
	gW = base.I32_wrap_i64(u) & 3
	if 2 <= uint32(gW) {
		goto ct
	}
	g0 = gW
	ap = u
cu:
	g1 = 256
	if ap&8 != 0 {
		dx = g1
		goto W
	}
	if g0 != 0 {
		goto cv
	}
	da = 1280
cw:
	if ap&3 != 0 {
		goto cx
	}
	d8 = ap
cy:
	if d8&8 != 0 {
		dx = g1
		goto W
	}
	d9 = d8
	A = da
X:
	aM = b + 24
	B = base.I32_wrap_i64(int64(uint64(d9) >> 32))
	if f == 1 {
		goto cz
	}
	if u&3 != 2 {
		goto cA
	}
	hr = base.I32_wrap_i64(int64(uint64(u) >> 48))
cB:
	if B == 0 {
		goto cC
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hv = 1
	hw = lg - hv
	aj = *(*int32)(unsafe.Add(a, uint32(aM)))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if hw <= dl+hv {
		bF = dl
		goto u
	}
	hx = 4
	W = dl
	aP = hw
cD:
	hy = 2
	bC = base.I32_div_s(W+aP, hy)
	dm = bC << (uint(hy) % 32)
	hz = *(*int32)(unsafe.Add(a, uint32(aj+dm)))
	if hz&128 == 0 {
		bD = bC
		aQ = hz
		goto Y
	}
	hA = bC + 1
	if hA == aP {
		goto Z
	}
	dn = hA
	do = dm + (aj + hx)
cE:
	hB = *(*int32)(unsafe.Add(a, uint32(do)))
	if hB&128 != 0 {
		goto cF
	}
	bD = dn
	aQ = hB
Y:
	lh = base.B2i32(uint32(B) < uint32(aQ&-256))
	if uint32(B) < uint32(aQ&-256) {
		goto cG
	}
	bE = bD
cH:
	if uint32(B) < uint32(aQ&-256) {
		goto cI
	}
	dr = aP
cJ:
	if bE+1 < dr {
		W = bE
		aP = dr
		goto cD
	}
	bF = bE
u:
	hG = 83887360
	hH = bF + 1
	hI = *(*int32)(unsafe.Add(a, uint32(aj+hH<<2)))
	hJ = hI & -129
	if uint32(hG) <= uint32(hJ) {
		goto cK
	}
	hK = hJ
cL:
	if hI&128 != 0 {
		goto cM
	}
	hL = 83887360
cN:
	hM = hH
	ds = hL
	hN = aj
	dt = 256
cO:
	hO = A<<16 | hr
	if uint32(ds) < uint32(hO) {
		goto cP
	}
	hR = dt
cQ:
	dx = hR & 65535
W:
	dy = dx
cR:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+476))
	dz = base.I32_wrap_i64(int64(uint64(u)>>28)) & 1048575
	dA = dz
cS:
	if dA < lj {
		goto cT
	}
	aZ = 0
cU:
	hS = base.I32_wrap_i64(aZ) & 3
	if hS < f {
		goto cV
	}
	if aZ&8 != 0 {
		goto aa
	}
	if f != hS {
		goto aa
	}
	hT = base.I32_wrap_i64(int64(uint64(aZ) >> 48))
cW:
	if hT == dy {
		al = dz
		goto ab
	}
	ll = Fn24462(m, b, dz, ai, base.I64_extend_i32_u(f)|base.I64_extend_i32_u(dy)<<48, j)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	al = ll
ab:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bT = *(*int64)(unsafe.Add(a, uint32(b+lB<<3+192)))
	iS = base.I32_wrap_i64(bT)
	if 3221225472 <= uint32(iS-1174405120) {
		goto cX
	}
	if 72057594037927935 < uint64(bT) {
		goto cY
	}
	if bT&4278190080 != 0 {
		goto cZ
	}
	if bT == 0 {
		goto c0
	}
	iT = 2
c1:
	G = iT
	o = al
	goto f
cn:
	d5 = int64(uint64(bR) >> 32)
	if d5 == 0 {
		goto c2
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kQ = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(gu+kQ<<2)))
	e = base.I32_wrap_i64(d5)
	if uint32(e) <= uint32(kR) {
		goto c3
	}
	if d5 == 4278321664 {
		goto c4
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+44))
	gv = 24
	cT = int32(*(*int8)(unsafe.Add(a, uint32(kT+int32(uint32(e)>>(uint(gv)%32))))))
	gw = b + gv
	kU = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = 1
	gy = kU - gx
	ag = *(*int32)(unsafe.Add(a, uint32(gw)))
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if gy <= cU+gx {
		aL = cU
		goto v
	}
	gz = 4
	T = cU
	aJ = gy
c5:
	gA = 2
	bq = base.I32_div_s(T+aJ, gA)
	cV = bq << (uint(gA) % 32)
	gB = *(*int32)(unsafe.Add(a, uint32(ag+cV)))
	if gB&128 == 0 {
		br = bq
		aK = gB
		goto ac
	}
	gC = bq + 1
	if gC == aJ {
		goto ad
	}
	cW = cV + (ag + gz)
	cX = gC
c6:
	gD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gD&128 != 0 {
		goto c7
	}
	br = cX
	aK = gD
ac:
	kV = base.B2i32(uint32(e) < uint32(aK&-256))
	if uint32(e) < uint32(aK&-256) {
		goto c8
	}
	bs = br
c9:
	if uint32(e) < uint32(aK&-256) {
		goto da
	}
	c0 = aJ
db:
	if bs+1 < c0 {
		T = bs
		aJ = c0
		goto c5
	}
	aL = bs
v:
	gI = ag + aL<<2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	if gJ&-256 == e {
		goto dc
	}
	kW = *(*int32)(unsafe.Add(a, uint32(gI+4)))
	c2 = kW & 127
dd:
	if e&65535 == 0 {
		goto de
	}
	c3 = int32(uint32(e)>>8)&255 - c2
	if 2 <= c3 {
		goto df
	}
	bv = int32(uint32(e)>>16) & 255
	if cT != 0 {
		goto dg
	}
	bw = 3
dh:
	kX = base.B2i32(uint32(bv) < uint32(bw))
	if uint32(bv) < uint32(bw) {
		goto di
	}
	gM = e
dj:
	if cT != 0 {
		goto dk
	}
	gN = 255
dl:
	if uint32(bv) < uint32(bw) {
		goto dm
	}
	gO = bv - 1
dn:
	gP = c3<<8 + 65024 | gM&-16777216 | gO<<16
do:
	c4 = gP
ae:
	kY = Fn24460(m, b, c4, j)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	U = kY
dp:
	bx = 0
	if U < bx {
		G = bx
		o = U
		goto f
	}
	if k0 <= U {
		G = bx
		o = U
		goto f
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+U<<3)))
	gQ = int32(uint32(k2)>>8) & 1048575
	if gQ != 0 {
		U = gQ
		goto dp
	}
	G = bx
	o = U
	goto f
c2:
	*(*int32)(unsafe.Add(a, uint32(R))) = 8836967
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	h = z
	goto c
c3:
	*(*int32)(unsafe.Add(a, uint32(R))) = 8902586
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	h = z
	goto c
c4:
	*(*int32)(unsafe.Add(a, uint32(R))) = 8902945
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	h = z
	goto c
ad:
	gF = bq - 1
	if gF == T {
		aL = T
		goto v
	}
	cY = gF
	cZ = cV + (ag - gz)
dq:
	gG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gG&128 == 0 {
		br = cY
		aK = gG
		goto ac
	}
	gH = cY - 1
	if gH != T {
		cY = gH
		cZ = cZ - 4
		goto dq
	}
	aL = T
	goto v
c7:
	gE = cX + 1
	if gE != aJ {
		cW = cW + 4
		cX = gE
		goto c6
	}
	goto ad
c8:
	bs = T
	goto c9
da:
	c0 = br
	goto db
dc:
	gK = gJ & 127
	if gK != 0 {
		c2 = gK
		goto dd
	}
	c1 = aL<<2 + ag - 4
dr:
	gL = *(*int32)(unsafe.Add(a, uint32(c1)))
	if gL&128 != 0 {
		c1 = c1 - 4
		goto dr
	}
	c4 = gL & -256
	goto ae
de:
	ah = int32(uint32(e)>>16)&255 - c2
	if cT != 0 {
		goto ds
	}
	if 1 < ah {
		bt = e
		bu = ah
		goto w
	}
	bt = e - 16777216
	bu = ah + 254
w:
	c4 = bt&-16777216 | bu<<16
	goto ae
ds:
	if 3 < ah {
		bt = e
		bu = ah
		goto w
	}
	bt = e - 16777216
	bu = ah + 251
	goto w
df:
	gP = e&-65536 | c3<<8
	goto do
dg:
	bw = 5
	goto dh
di:
	gM = e - 16777216
	goto dj
dk:
	gN = 254
	goto dl
dm:
	gO = gN
	goto dn
co:
	lT = *(*int64)(unsafe.Add(a, uint32(c5+gR<<3)))
	i8 = lT
	goto cp
cq:
	i9 = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	if t < 0 {
		bS = i9
		goto af
	}
	if c7 <= t {
		bS = i9
		goto af
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lU = *(*int64)(unsafe.Add(a, uint32(k3+t<<3)))
	bS = lU
af:
	gS = base.I32_wrap_i64(bS)
	if 2 <= uint32(gS&3) {
		c9 = t
		goto ag
	}
	if bS&32 == 0 {
		c9 = t
		goto ag
	}
	gT = int32(uint32(gS)>>8) & 1048575
	if gT < c7 {
		goto dt
	}
	ja = 0
du:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	aY = ja
k:
	c8 = int32(uint32(base.I32_wrap_i64(aY))>>8) & 1048575
	if c7 <= c8 {
		aY = 0
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(k5+c8<<3)))
	if ao&8 != 0 {
		aY = ao
		goto k
	}
	if 2 < uint32(base.I32_wrap_i64(ao)&3) {
		aY = ao
		goto k
	}
	if uint64(ao) < 360287970189639680 {
		aY = ao
		goto k
	}
	c9 = c8
ag:
	ai = c9
	goto cr
dt:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lV = *(*int64)(unsafe.Add(a, uint32(k4+gT<<3)))
	ja = lV
	goto du
t:
	hU = base.I32_wrap_i64(aa) & 3
	if 2 <= uint32(hU) {
		goto dv
	}
	hY = hU
	aq = aa
dw:
	hZ = 256
	if aq&8 != 0 {
		dY = hZ
		goto ah
	}
	if hY != 0 {
		goto dx
	}
	dB = 1280
dy:
	if aq&3 != 0 {
		goto dz
	}
	ec = aq
dA:
	if ec&8 != 0 {
		dY = hZ
		goto ah
	}
	ed = ec
	D = dB
ai:
	aR = b + 24
	E = base.I32_wrap_i64(int64(uint64(ed) >> 32))
	if f == 1 {
		goto dB
	}
	if aa&3 != 2 {
		goto dC
	}
	iq = base.I32_wrap_i64(int64(uint64(aa) >> 48))
dD:
	if E == 0 {
		goto dE
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iu = 1
	iv = lw - iu
	ak = *(*int32)(unsafe.Add(a, uint32(aR)))
	dM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if iv <= dM+iu {
		bN = dM
		goto x
	}
	iw = 4
	Y = dM
	aU = iv
dF:
	ix = 2
	bK = base.I32_div_s(Y+aU, ix)
	dN = bK << (uint(ix) % 32)
	iy = *(*int32)(unsafe.Add(a, uint32(ak+dN)))
	if iy&128 == 0 {
		bL = bK
		aV = iy
		goto aj
	}
	iz = bK + 1
	if iz == aU {
		goto ak
	}
	dO = iz
	dP = dN + (ak + iw)
dG:
	iA = *(*int32)(unsafe.Add(a, uint32(dP)))
	if iA&128 != 0 {
		goto dH
	}
	bL = dO
	aV = iA
aj:
	lx = base.B2i32(uint32(E) < uint32(aV&-256))
	if uint32(E) < uint32(aV&-256) {
		goto dI
	}
	bM = bL
dJ:
	if uint32(E) < uint32(aV&-256) {
		goto dK
	}
	dS = aU
dL:
	if bM+1 < dS {
		Y = bM
		aU = dS
		goto dF
	}
	bN = bM
x:
	iF = 83887360
	iG = bN + 1
	iH = *(*int32)(unsafe.Add(a, uint32(ak+iG<<2)))
	iI = iH & -129
	if uint32(iF) <= uint32(iI) {
		goto dM
	}
	iJ = iI
dN:
	if iH&128 != 0 {
		goto dO
	}
	iK = 83887360
dP:
	iL = iG
	dT = iK
	iM = ak
	dU = 256
dQ:
	iN = D<<16 | iq
	if uint32(dT) < uint32(iN) {
		goto dR
	}
	iQ = dU
dS:
	dY = iQ & 65535
ah:
	iR = dY
dT:
	lz = Fn24463(m, b, ai, iR, f, j)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	al = lz
	goto ab
cs:
	*(*int32)(unsafe.Add(a, uint32(j))) = 16
	if f == 1 {
		goto dU
	}
	gV = 8836911
dV:
	*(*int32)(unsafe.Add(a, uint32(R))) = gV
	h = z
	goto c
dU:
	gV = 8836855
	goto dV
ct:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	jc = u
dW:
	gX = base.I32_wrap_i64(int64(uint64(jc)>>28)) & 1048575
	if k8 <= gX {
		goto dX
	}
	gY = 3
	d6 = *(*int64)(unsafe.Add(a, uint32(k7+gX<<(uint(gY)%32))))
	gZ = base.I32_wrap_i64(d6) & gY
	if 1 < uint32(gZ) {
		jc = d6
		goto dW
	}
	g0 = gZ
	ap = d6
	goto cu
dX:
	d9 = 0
	A = 1280
	goto X
cv:
	da = base.I32_wrap_i64(int64(uint64(ap) >> 48))
	goto cw
cx:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	jd = ap
dY:
	g2 = base.I32_wrap_i64(int64(uint64(jd)>>28)) & 1048575
	if k9 <= g2 {
		goto dZ
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+488))
	d7 = *(*int64)(unsafe.Add(a, uint32(la+g2<<3)))
	if d7&3 != 0 {
		jd = d7
		goto dY
	}
	d8 = d7
	goto cy
dZ:
	d9 = 0
	A = da
	goto X
cz:
	g3 = 0
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if B == g3 {
		goto d0
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	g5 = 1
	g6 = lc - g5
	db = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if g6 <= db+g5 {
		bB = db
		goto y
	}
	g7 = 4
	V = db
	aN = g6
d1:
	g8 = 2
	by = base.I32_div_s(V+aN, g8)
	dc = by << (uint(g8) % 32)
	g9 = *(*int32)(unsafe.Add(a, uint32(C+dc)))
	if g9&128 == 0 {
		bz = by
		aO = g9
		goto al
	}
	ha = by + 1
	if ha == aN {
		goto am
	}
	dd = ha
	de = dc + (C + g7)
d2:
	hb = *(*int32)(unsafe.Add(a, uint32(de)))
	if hb&128 != 0 {
		goto d3
	}
	bz = dd
	aO = hb
al:
	ld = base.B2i32(uint32(B) < uint32(aO&-256))
	if uint32(B) < uint32(aO&-256) {
		goto d4
	}
	bA = bz
d5:
	if uint32(B) < uint32(aO&-256) {
		goto d6
	}
	dh = aN
d7:
	if bA+1 < dh {
		V = bA
		aN = dh
		goto d1
	}
	bB = bA
y:
	hg = 83887360
	hh = bB + 1
	di = *(*int32)(unsafe.Add(a, uint32(C+hh<<2)))
	if uint32(hg) <= uint32(di) {
		goto d8
	}
	hi = di
d9:
	if di&128 != 0 {
		goto ea
	}
	hj = 83887360
eb:
	hk = hh
	hl = 256
	hm = hj
ec:
	hn = int32(uint32(hm) >> 16)
	if uint32(hn) < uint32(A) {
		goto ed
	}
	hq = hl
ee:
	dy = hq
	goto cR
d0:
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(C+g4<<2)))
	hk = g4
	hl = g3
	hm = lb
	goto ec
am:
	hd = by - 1
	if hd == V {
		bB = V
		goto y
	}
	df = hd
	dg = dc + (C - g7)
ef:
	he = *(*int32)(unsafe.Add(a, uint32(dg)))
	if he&128 == 0 {
		bz = df
		aO = he
		goto al
	}
	hf = df - 1
	if hf != V {
		df = hf
		dg = dg - 4
		goto ef
	}
	bB = V
	goto y
d3:
	hc = dd + 1
	if hc != aN {
		dd = hc
		de = de + 4
		goto d2
	}
	goto am
d4:
	bA = V
	goto d5
d6:
	dh = bz
	goto d7
d8:
	hi = hg
	goto d9
ea:
	hj = hi
	goto eb
ed:
	ho = hn
	dj = C + hk<<2
eg:
	le = *(*int32)(unsafe.Add(a, uint32(dj)))
	hp = int32(uint32(le) >> 16)
	if uint32(hp) < uint32(A) {
		ho = hp
		dj = dj + 4
		goto eg
	}
	hq = ho
	goto ee
cA:
	hr = 1280
	goto cB
cC:
	dk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if A != 0 {
		goto eh
	}
	hs = 0
ei:
	ht = *(*int32)(unsafe.Add(a, uint32(dk+hs)))
	lf = *(*int32)(unsafe.Add(a, uint32(dk+ht<<2)))
	if A != 0 {
		goto ej
	}
	hu = 0
ek:
	hM = ht
	ds = lf & -129
	hN = dk
	dt = hu
	goto cO
eh:
	hs = 4
	goto ei
ej:
	hu = 256
	goto ek
Z:
	hD = bC - 1
	if hD == W {
		bF = W
		goto u
	}
	dp = hD
	dq = dm + (aj - hx)
el:
	hE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if hE&128 == 0 {
		bD = dp
		aQ = hE
		goto Y
	}
	hF = dp - 1
	if hF != W {
		dp = hF
		dq = dq - 4
		goto el
	}
	bF = W
	goto u
cF:
	hC = dn + 1
	if hC != aP {
		dn = hC
		do = do + 4
		goto cE
	}
	goto Z
cG:
	bE = W
	goto cH
cI:
	dr = bD
	goto cJ
cK:
	hK = hG
	goto cL
cM:
	hL = hK
	goto cN
cP:
	du = hN + hM<<2
	dv = ds
	hP = dt
em:
	if int32(uint32(dv)>>16) == A {
		goto en
	}
	dw = hP
eo:
	li = *(*int32)(unsafe.Add(a, uint32(du)))
	hQ = li & -129
	if uint32(hQ) < uint32(hO) {
		du = du + 4
		dv = hQ
		hP = dw
		goto em
	}
	hR = dw
	goto cQ
en:
	dw = dv
	goto eo
cT:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lW = *(*int64)(unsafe.Add(a, uint32(lk+dA<<3)))
	aZ = lW
	goto cU
aa:
	dA = base.I32_wrap_i64(int64(uint64(aZ)>>28)) & 1048575
	goto cS
cV:
	hT = 1280
	goto cW
dv:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+476))
	je = aa
ep:
	hV = base.I32_wrap_i64(int64(uint64(je)>>28)) & 1048575
	if lo <= hV {
		goto eq
	}
	hW = 3
	ea = *(*int64)(unsafe.Add(a, uint32(ln+hV<<(uint(hW)%32))))
	hX = base.I32_wrap_i64(ea) & hW
	if 1 < uint32(hX) {
		je = ea
		goto ep
	}
	hY = hX
	aq = ea
	goto dw
eq:
	ed = 0
	D = 1280
	goto ai
dx:
	dB = base.I32_wrap_i64(int64(uint64(aq) >> 48))
	goto dy
dz:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+476))
	jf = aq
er:
	h0 = base.I32_wrap_i64(int64(uint64(jf)>>28)) & 1048575
	if lp <= h0 {
		goto es
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b)+488))
	eb = *(*int64)(unsafe.Add(a, uint32(lq+h0<<3)))
	if eb&3 != 0 {
		jf = eb
		goto er
	}
	ec = eb
	goto dA
es:
	ed = 0
	D = dB
	goto ai
dB:
	h1 = 0
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	if E == h1 {
		goto et
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	h3 = 1
	h4 = ls - h3
	dC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if h4 <= dC+h3 {
		bJ = dC
		goto z
	}
	h5 = 4
	X = dC
	aS = h4
eu:
	h6 = 2
	bG = base.I32_div_s(X+aS, h6)
	dD = bG << (uint(h6) % 32)
	h7 = *(*int32)(unsafe.Add(a, uint32(F+dD)))
	if h7&128 == 0 {
		bH = bG
		aT = h7
		goto an
	}
	h8 = bG + 1
	if h8 == aS {
		goto ao
	}
	dE = h8
	dF = dD + (F + h5)
ev:
	h9 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if h9&128 != 0 {
		goto ew
	}
	bH = dE
	aT = h9
an:
	lt = base.B2i32(uint32(E) < uint32(aT&-256))
	if uint32(E) < uint32(aT&-256) {
		goto ex
	}
	bI = bH
ey:
	if uint32(E) < uint32(aT&-256) {
		goto ez
	}
	dI = aS
eA:
	if bI+1 < dI {
		X = bI
		aS = dI
		goto eu
	}
	bJ = bI
z:
	ie = 83887360
	ig = bJ + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(F+ig<<2)))
	if uint32(ie) <= uint32(dJ) {
		goto eB
	}
	ih = dJ
eC:
	if dJ&128 != 0 {
		goto eD
	}
	ii = 83887360
eE:
	ij = ig
	ik = 256
	il = ii
eF:
	im = int32(uint32(il) >> 16)
	if uint32(im) < uint32(D) {
		goto eG
	}
	ip = ik
eH:
	iR = ip
	goto dT
et:
	h2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(F+h2<<2)))
	ij = h2
	ik = h1
	il = lr
	goto eF
ao:
	ib = bG - 1
	if ib == X {
		bJ = X
		goto z
	}
	dG = ib
	dH = dD + (F - h5)
eI:
	ic = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ic&128 == 0 {
		bH = dG
		aT = ic
		goto an
	}
	id = dG - 1
	if id != X {
		dG = id
		dH = dH - 4
		goto eI
	}
	bJ = X
	goto z
ew:
	ia = dE + 1
	if ia != aS {
		dE = ia
		dF = dF + 4
		goto ev
	}
	goto ao
ex:
	bI = X
	goto ey
ez:
	dI = bH
	goto eA
eB:
	ih = ie
	goto eC
eD:
	ii = ih
	goto eE
eG:
	in = im
	dK = F + ij<<2
eJ:
	lu = *(*int32)(unsafe.Add(a, uint32(dK)))
	io = int32(uint32(lu) >> 16)
	if uint32(io) < uint32(D) {
		in = io
		dK = dK + 4
		goto eJ
	}
	ip = in
	goto eH
dC:
	iq = 1280
	goto dD
dE:
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if D != 0 {
		goto eK
	}
	ir = 0
eL:
	is = *(*int32)(unsafe.Add(a, uint32(dL+ir)))
	lv = *(*int32)(unsafe.Add(a, uint32(dL+is<<2)))
	if D != 0 {
		goto eM
	}
	it = 0
eN:
	iL = is
	dT = lv & -129
	iM = dL
	dU = it
	goto dQ
eK:
	ir = 4
	goto eL
eM:
	it = 256
	goto eN
ak:
	iC = bK - 1
	if iC == Y {
		bN = Y
		goto x
	}
	dQ = iC
	dR = dN + (ak - iw)
eO:
	iD = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iD&128 == 0 {
		bL = dQ
		aV = iD
		goto aj
	}
	iE = dQ - 1
	if iE != Y {
		dQ = iE
		dR = dR - 4
		goto eO
	}
	bN = Y
	goto x
dH:
	iB = dO + 1
	if iB != aU {
		dO = iB
		dP = dP + 4
		goto dG
	}
	goto ak
dI:
	bM = Y
	goto dJ
dK:
	dS = bL
	goto dL
dM:
	iJ = iF
	goto dN
dO:
	iK = iJ
	goto dP
dR:
	dV = iM + iL<<2
	dW = dT
	iO = dU
eP:
	if int32(uint32(dW)>>16) == D {
		goto eQ
	}
	dX = iO
eR:
	ly = *(*int32)(unsafe.Add(a, uint32(dV)))
	iP = ly & -129
	if uint32(iP) < uint32(iN) {
		dV = dV + 4
		dW = iP
		iO = dX
		goto eP
	}
	iQ = dX
	goto dS
eQ:
	dX = dW
	goto eR
cX:
	G = int32(uint32(iS)>>8) & 3
	o = al
	goto f
cY:
	G = 0
	o = al
	goto f
cZ:
	G = 1
	o = al
	goto f
c0:
	iT = 15
	goto c1
aL:
	*(*int32)(unsafe.Add(a, uint32(R))) = 9007093
	h = z
	goto c
}
func Fn24474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cD, gF, g, gG, gH, cE, gI, gJ, aT, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, b, gT, gU, cF, cG, cH, gV, p, gW, cI, aU, cJ, B, P int32
	var cK, cL, aV, Q, cM, cN, aW, gX, cO, gY, cP, v, aX, gZ, aY, cQ int32
	var C, aZ, g0, a0, l, a1, a2, cR, cS, g1, cT, a3, cU, cV, D, cW int32
	var a4, g2, cX, a5, g3, cY, R, cZ, c0, a6, c1, g4, a7, c2, c3, c4 int32
	var a8, c5, S, g5, c6, c7, T, U, c8, a9, c9, ba, g6, g7, da, g8 int32
	var g9, db, ha, bb, bc, dc, bd, dd, hb, hc, hd, he, hf, de, V, W int32
	var be, df, X, hg, hh, bf, hi, Y, dg, dh, bg, di, dj, dk, dl, dm int32
	var dn, i, do, hj, dp, dq, Z, dr, bh, hk, ds, hl, dt, du, dv, dw int32
	var aa, dx, dy, E, bi, ab, hm, bj, hn, ac, dz, dA, bk, dB, dC, dD int32
	var dE, dF, dG, bl, ho, dH, dI, bm, bn, dJ, hp, dK, dL, bo, dM, ad int32
	var hq, bp, dN, hr, dO, hs, w, bq, ht, br, dP, n, hu, hv, hw, hx int32
	var dQ, hy, dR, dS, hz, hA, dT, dU, dV, bs, hB, hC, dW, hD, dX, ae int32
	var af, bt, ag, hE, bu, hF, ah, dY, dZ, bv, d0, d1, d2, d3, d4, d5 int32
	var bw, bx, hG, ai, hH, d6, d7, d8, by, d9, ea, eb, F, ec, bz, aj int32
	var hI, bA, hJ, ak, ed, ee, bB, ef, eg, eh, ei, ej, ek, bC, el, bD int32
	var hK, q, em, en, eo, bE, hL, al, ep, am, eq, hM, er, es, et, f int32
	var r, s, eu, an, ev, bF, ew, bG, ex, G, ey, bH, ao, hN, bI, hO int32
	var ap, ez, eA, bJ, eB, eC, eD, eE, eF, eG, bK, bL, bM, bN, bO, aq int32
	var bP, hP, H, hQ, hR, eH, hS, eI, eJ, I, hT, hU, eK, hV, hW, hX int32
	var hY, hZ, h0, h1, bQ, eL, eM, h2, eN, bR, eO, eP, J, eQ, bS, ar int32
	var h3, bT, h4, as, eR, eS, bU, eT, eU, eV, eW, eX, eY, bV, K, bW int32
	var h5, h6, eZ, e0, h7, e1, h8, h9, ia, ib, ic, id, ie, ig, ih, bX int32
	var bY, bZ, e2, ii, j, ij, o, e3, at, c, ik, h, au, il, e4, im int32
	var in, io, ip, L, iq, b0, e5, e6, ir, is, it, e7, iu, iv, x, iw int32
	var e8, b1, e9, fa, N, b2, ix, fb, b3, iy, fc, av, fd, fe, b4, ff int32
	var iz, b5, fg, fh, fi, b6, fj, aw, iA, fk, fl, ax, b7, iB, fm, fn int32
	var b8, iC, iD, ay, iE, fo, fp, iF, iG, fq, fr, iH, O, fs, iI, e int32
	var iJ, d, iK, iL, iM, iN, iO, iP, iQ, iR, ft, b9, iS, fu, az, iT int32
	var fv, ca, iU, fw, aA, cb, fx, iV, cc, fy, fz, fA, cd, fB, aB, iW int32
	var fC, fD, aC, u, fE, ce, iX, fF, aD, iY, fG, cf, iZ, fH, aE, cg int32
	var fI, i0, ch, fJ, fK, fL, ci, fM, aF, i1, fN, fO, aG, t, fP, fQ int32
	var i2, i3, i4, aH, i5, fR, i6, fS, aI, i7, fT, cj, i8, fU, aJ, ck int32
	var fV, i9, cl, fW, fX, fY, cm, fZ, aK, ja, f0, f1, aL, y, f2, f3 int32
	var f4, cn, f5, f6, f7, jb, jc, jd, je, jf, jg, jh, ji, jj, z, f8 int32
	var jk, jl, jm, jn, jo, jp, jq, f9, jr, ga, co, js, jt, ju, jv, jw int32
	var jx, gb, jy, jz, gc, jA, gd, cp, jB, jC, jD, jE, aM, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, jO, cq, aN, jP, jQ, jR, jS, ge, aO, jT int32
	var jU, jV, cr, jW, jX, jY, jZ, j0, j1, j2, gf, gg, cs, j3, gh, j4 int32
	var j5, j6, gi, j7, j8, j9, gj, ka, kb, kc, kd, ke, aP, kf, kg, kh int32
	var ki, k, kj, ct, kk, aQ, gk, gl, kl, km, cu, gm, A, cv, gn, kn int32
	var gp, ko, gq, cw, kp, cx, gr, gs, kq, gt, kr, ks, gu, kt, gv, ku int32
	var kv, kw, kx, ky, gw, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int32
	var gx, gy, cy, cz, gz, gA, gB, gC, gD, cA, cB, kJ, aR, kK, kL, kM int64
	var aS, cC, gE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g6, g8, hb, hd, hz, hB, hT, iF, iQ, jh, jn, jp, js, jy, jB, jH
	_, _, _, _, _, _, _, _ = jM, jZ, j7, ku, kx, kD, kF, kH
	cD = 0
	gF = m.G0
	g = gF - 144
	m.G0 = g
	base.MemoryFill(m, l3, cD, int32(72))
	gG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cD < gG {
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if gH != 0 {
		goto e
	}
	cE = Fn25472(m, 2436)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if cE == 0 {
		goto J
	}
	aT = Fn23094(m, cE, l0+128, l4)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gL <= 0 {
		goto K
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aT)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	m.T0[gN].(func(*base.Module, int32))(m, aT)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
e:
	Fn24475(m, l0, l4)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	Fn24476(m, l0, l4)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gR {
		goto m
	}
	if l2 != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l2
	b = Fn26707(m, g+80, l1)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cF < 0 {
		goto N
	}
	cG = cF >> 5
O:
	if cG == 0 {
		goto P
	}
	cH = 0
	gV = m.G0
	p = gV + -64
	m.G0 = p
	gW = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(gW)
	*(*int32)(unsafe.Add(a, uint32(p))) = 24309316
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aU < cH {
		goto Q
	}
	cJ = aU >> 5
R:
	if cJ <= 0 {
		goto n
	}
	B = cH
	P = aU
	cK = cI
S:
	cL = base.I32_extend16_s(P)
	if cL < 0 {
		goto T
	}
	aV = cL >> 5
U:
	if aV <= B {
		l = B
		a1 = P
		goto o
	}
	Q = B
	cM = P
	cN = aV
	aW = B << 1
V:
	if uint32(Q) < uint32(cN) {
		goto W
	}
	cP = 65535
X:
	v = cP & 65535
	aX = 0
	if v < aX {
		aY = aX
		goto p
	}
	if uint32(v) <= 255 {
		goto Y
	}
	if 27 < uint32(v-8206) {
		aY = aX
		goto p
	}
	aY = base.B2i32(uint32(v-8232) < 4294967272)
p:
	cQ = aY
Z:
	C = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if base.B2i32(cQ == 0)&base.B2i32(v != 59) != 0 {
		l = Q
		a1 = C
		goto o
	}
	aZ = Q + 1
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C < 0 {
		goto aa
	}
	a0 = C >> 5
ab:
	if aZ < a0 {
		Q = aZ
		cM = C
		cN = a0
		aW = aW + 2
		goto V
	}
	l = aZ
	a1 = C
o:
	a2 = base.I32_extend16_s(a1)
	cR = a2 >> 5
	cS = 59
	if l < 0 {
		goto ac
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 < 0 {
		goto ad
	}
	a3 = cR
ae:
	if l < a3 {
		goto af
	}
	cU = a3
ag:
	cV = cT
	D = cU
ah:
	if a2 < 0 {
		goto ai
	}
	cW = cR
aj:
	a4 = cW - D
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cX&2 != 0 {
		goto ak
	}
	a5 = g2
al:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cY = base.I32_extend16_s(cX)
	if cY < 0 {
		goto am
	}
	R = cY >> 5
an:
	if D < R {
		goto ao
	}
	cZ = R
ap:
	c0 = 0
	if c0 <= D {
		goto aq
	}
	a6 = c0
ar:
	c1 = 0
	g4 = m.G0
	a7 = g4 - 16
	m.G0 = a7
	*(*uint16)(unsafe.Add(a, uint32(a7)+14)) = uint16(cS)
	c2 = R - a6
	if a4 < c2 {
		goto as
	}
	c3 = c2
at:
	c4 = 0
	if c4 <= a4 {
		goto au
	}
	a8 = c4
av:
	if a8 <= 0 {
		T = c1
		goto q
	}
	c5 = a8 << 1
	S = a5 + a6<<1
aw:
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if cS == g5 {
		goto ax
	}
	c6 = 2
	c7 = c5 - c6
	if c7 != 0 {
		c5 = c7
		S = S + c6
		goto aw
	}
	T = c1
q:
	m.G0 = a7 + 16
	if T != 0 {
		goto ay
	}
	U = -1
az:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	c9 = a9 >> 5
	if a9 < 0 {
		goto aA
	}
	ba = c9
aB:
	if U == -1 {
		goto aC
	}
	if U < ba {
		goto aD
	}
	bb = l
	bc = a9
	dc = c9
	bd = c8
aE:
	if bc < 0 {
		goto aF
	}
	dd = dc
aG:
	if bb < dd {
		B = bb
		P = bc
		cK = bd
		goto S
	}
n:
	hb = Fn26708(m, b, p, 0)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = Fn26714(m, p)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	m.G0 = p - -64
	hf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if de < 0 {
		goto aH
	}
	V = de >> 5
aI:
	W = V & (V >> 31)
	be = V - W
	df = -1
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if X&1 != 0 {
		i = df
		goto r
	}
	hg = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	if hg == 0 {
		i = df
		goto r
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X&2 != 0 {
		goto aJ
	}
	bf = hh
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X < 0 {
		goto aL
	}
	Y = X >> 5
aM:
	if W < Y {
		goto aN
	}
	dg = Y
aO:
	dh = 0
	if dh <= W {
		goto aP
	}
	bg = dh
aQ:
	di = Y - bg
	if be < di {
		goto aR
	}
	dj = di
aS:
	dk = 0
	if dk <= be {
		goto aT
	}
	dl = dk
aU:
	dm = Fn26957(m, bf+bg<<1, dl, 23935328, -1)
	a = m.M
	if dm != 0 {
		goto aV
	}
	dn = -1
aW:
	i = dn
r:
	switch i + 1 {
	case 0:
		goto c
	case 1:
		goto aX
	default:
	}
	dp = i - 1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	dr = Z >> 5
	if Z < 0 {
		goto aY
	}
	bh = dr
aZ:
	if uint32(bh) <= uint32(dp) {
		goto c
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z&2 != 0 {
		goto a0
	}
	ds = hk
a1:
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(dp<<1+ds))))
	if hl != 59 {
		goto c
	}
	dt = 0
	if i < dt {
		dy = bh
		E = dt
		goto a2
	}
	du = dr
	dv = Z
	dw = dq
a3:
	if dv < 0 {
		goto a4
	}
	aa = du
a5:
	if i < aa {
		goto a6
	}
	dx = aa
a7:
	dy = aa
	E = dx
a2:
	bi = dy - E
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ab&1 != 0 {
		bl = -1
		goto a8
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab&2 != 0 {
		goto a9
	}
	bj = hm
ba:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab < 0 {
		goto bb
	}
	ac = ab >> 5
bc:
	if E < ac {
		goto bd
	}
	dz = ac
be:
	dA = 0
	if dA <= E {
		goto bf
	}
	bk = dA
bg:
	dB = ac - bk
	if bi < dB {
		goto bh
	}
	dC = dB
bi:
	dD = 0
	if dD <= bi {
		goto bj
	}
	dE = dD
bk:
	dF = Fn26957(m, bj+bk<<1, dE, 23935362, 2)
	a = m.M
	if dF != 0 {
		goto bl
	}
	dG = -1
bm:
	bl = dG
a8:
	if bl == -1 {
		goto bn
	}
	bm = bl
bo:
	bn = 0
bp:
	dJ = bn + 2
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[68]))))
	if hp != 0 {
		bn = dJ
		goto bp
	}
	dK = (dJ-2)>>1 + i
	dL = 1
	bo = dK << (uint(dL) % 32)
	dM = dK - dL
bq:
	ad = dM + 1
	hq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bp < 0 {
		goto br
	}
	dN = bp >> 5
bs:
	if uint32(ad) < uint32(dN) {
		goto bt
	}
	w = 65535
bu:
	bq = 0
	if w < bq {
		br = bq
		goto s
	}
	if uint32(w) <= 255 {
		goto bv
	}
	if 27 < uint32(w-8206) {
		br = bq
		goto s
	}
	br = base.B2i32(uint32(w-8232) < 4294967272)
s:
	dP = br
bw:
	if dP != 0 {
		bo = bo + 2
		dM = ad
		goto bq
	}
	n = Fn25472(m, 64)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if n != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
b:
	kH = Fn26714(m, b)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
m:
	m.G0 = g + 144
	return
a:
	return
J:
	gJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < gJ {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aT
	goto e
L:
	gS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = gS + 1
	goto M
N:
	cG = gU
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
Q:
	cJ = cI
	goto R
T:
	aV = cK
	goto U
W:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cM&2 != 0 {
		goto by
	}
	cO = gX
bz:
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(cO+aW))))
	cP = gY
	goto X
by:
	cO = b + 6
	goto bz
Y:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[69]))))
	cQ = int32(uint32(gZ)>>2) & 1
	goto Z
aa:
	a0 = g0
	goto ab
ac:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cV = g1
	D = 0
	goto ah
ad:
	a3 = cT
	goto ae
af:
	cU = l
	goto ag
ai:
	cW = cV
	goto aj
ak:
	a5 = b + 6
	goto al
am:
	R = g3
	goto an
ao:
	cZ = D
	goto ap
aq:
	a6 = cZ
	goto ar
as:
	c3 = a4
	goto at
au:
	a8 = c3
	goto av
ax:
	T = S
	goto q
ay:
	U = (T - a5) >> 1
	goto az
aA:
	ba = c8
	goto aB
aC:
	g6 = Fn26753(m, p, b, l, ba-l)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto n
aD:
	da = U + 1
	g8 = Fn26753(m, p, b, l, da-l)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	db = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = da
	bc = db
	dc = db >> 5
	bd = ha
	goto aE
aF:
	dd = bd
	goto aG
c:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = dW
	hD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dX < dW {
		goto bA
	}
	ae = dX >> 5
bB:
	af = ae & (ae >> 31)
	bt = ae - af
	ag = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ag&1 != 0 {
		bw = -1
		goto bC
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag&2 != 0 {
		goto bD
	}
	bu = hE
bE:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ag < 0 {
		goto bF
	}
	ah = ag >> 5
bG:
	if af < ah {
		goto bH
	}
	dY = ah
bI:
	dZ = 0
	if dZ <= af {
		goto bJ
	}
	bv = dZ
bK:
	d0 = ah - bv
	if bt < d0 {
		goto bL
	}
	d1 = d0
bM:
	d2 = 0
	if d2 <= bt {
		goto bN
	}
	d3 = d2
bO:
	d4 = Fn26957(m, bu+bv<<1, d3, 23935362, 2)
	a = m.M
	if d4 != 0 {
		goto bP
	}
	d5 = -1
bQ:
	bw = d5
bC:
	if bw != -1 {
		goto bR
	}
bS:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = el + 1
	bD = Fn25472(m, el<<2+8)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bD
	if bD != 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
aX:
	do = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	du = do >> 5
	dv = do
	dw = hj
	goto a3
aH:
	V = hf
	goto aI
aJ:
	bf = b + 6
	goto aK
aL:
	Y = hi
	goto aM
aN:
	dg = W
	goto aO
aP:
	bg = dg
	goto aQ
aR:
	dj = be
	goto aS
aT:
	dl = dj
	goto aU
aV:
	dn = (dm - bf) >> 1
	goto aW
aY:
	bh = dq
	goto aZ
a0:
	ds = b + 6
	goto a1
a4:
	aa = dw
	goto a5
a6:
	dx = i
	goto a7
a9:
	bj = b + 6
	goto ba
bb:
	ac = hn
	goto bc
bd:
	dz = E
	goto be
bf:
	bk = dz
	goto bg
bh:
	dC = bi
	goto bi
bj:
	dE = dC
	goto bk
bl:
	dG = (dF - bj) >> 1
	goto bm
bn:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dH = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if dH < 0 {
		goto bU
	}
	dI = dH >> 5
bV:
	bm = dI - 1
	goto bo
bU:
	dI = ho
	goto bV
br:
	dN = hq
	goto bs
bt:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bp&2 != 0 {
		goto bW
	}
	dO = hr
bX:
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(dO+bo))))
	w = hs
	goto bu
bW:
	dO = b + 6
	goto bX
bv:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[69]))))
	dP = int32(uint32(ht)>>2) & 1
	goto bw
t:
	bs = 0
	hB = Fn26711(m, b, i, dT, bs, bs, bs)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	goto c
bx:
	hv = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hv)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = n
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if hw&1 != 0 {
		goto bY
	}
bZ:
	dQ = 0
	hy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(n)+4)))
	if dR < dQ {
		goto b0
	}
	dS = dR >> 5
b1:
	hz = Fn26751(m, n, dQ, dS, b, ad, bm-ad)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	dT = bm - i + 1
	if 0 < i {
		goto t
	}
	if dT != 2147483647 {
		goto t
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if dU&1 != 0 {
		goto b2
	}
	dV = dU & 30
b3:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(dV)
	goto c
bY:
	hx = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hx)
	goto bZ
b0:
	dS = hy
	goto b1
b2:
	dV = 2
	goto b3
bA:
	ae = hD
	goto bB
bD:
	bu = b + 6
	goto bE
bF:
	ah = hF
	goto bG
bH:
	dY = af
	goto bI
bJ:
	bv = dY
	goto bK
bL:
	d1 = bt
	goto bM
bN:
	d3 = d1
	goto bO
bP:
	d5 = (d4 - bu) >> 1
	goto bQ
bR:
	bx = bw
b4:
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = hG + 1
	ai = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bx <= -2 {
		goto b5
	}
	d6 = bx + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d8 = ai >> 5
	if ai < 0 {
		goto b6
	}
	by = d8
b7:
	if d6 < by {
		goto b8
	}
	d9 = by
b9:
	ea = d7
	eb = d8
	F = d9
ca:
	if ai < 0 {
		goto cb
	}
	ec = eb
cc:
	bz = ec - F
	aj = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aj&1 != 0 {
		bC = -1
		goto cd
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aj&2 != 0 {
		goto ce
	}
	bA = hI
cf:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj < 0 {
		goto cg
	}
	ak = aj >> 5
ch:
	if F < ak {
		goto ci
	}
	ed = ak
cj:
	ee = 0
	if ee <= F {
		goto ck
	}
	bB = ee
cl:
	ef = ak - bB
	if bz < ef {
		goto cm
	}
	eg = ef
cn:
	eh = 0
	if eh <= bz {
		goto co
	}
	ei = eh
cp:
	ej = Fn26957(m, bA+bB<<1, ei, 23935362, 2)
	a = m.M
	if ej != 0 {
		goto cq
	}
	ek = -1
cr:
	bC = ek
cd:
	if bC != -1 {
		bx = bC
		goto b4
	}
	goto bS
b5:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ea = hH
	eb = ai >> 5
	F = 0
	goto ca
b6:
	by = d7
	goto b7
b8:
	d9 = d6
	goto b9
cb:
	ec = ea
	goto cc
ce:
	bA = b + 6
	goto cf
cg:
	ak = hJ
	goto ch
ci:
	ed = F
	goto cj
ck:
	bB = ed
	goto cl
cm:
	eg = bz
	goto cn
co:
	ei = eg
	goto cp
cq:
	ek = (ej - bA) >> 1
	goto cr
u:
	en = q << 6
	if 67108863 < uint32(q) {
		goto cs
	}
	eo = en | 4
ct:
	bE = Fn25472(m, eo)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if bE != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto b
bT:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if q < 0 {
		goto u
	}
	em = q<<2 + 4
	if em != 0 {
		goto cv
	}
cw:
	if q != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
cv:
	base.MemoryFill(m, bD, int32(0), em)
	goto cw
cs:
	eo = -1
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(bE))) = q
	al = bE + 4
	ep = q & 7
	if ep != 0 {
		goto cx
	}
	et = al
cy:
	if 7 <= uint32((q-1)&67108863) {
		goto cz
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = al
	an = 0
	ev = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	ew = bF >> 5
	if bF < an {
		goto cB
	}
	bG = ew
cC:
	ex = 0
	if bG <= ex {
		goto cD
	}
	G = ex
cE:
	if bF < 0 {
		goto cF
	}
	ey = ew
cG:
	bH = ey - G
	ao = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ao&1 != 0 {
		bK = -1
		goto cH
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao&2 != 0 {
		goto cI
	}
	bI = hN
cJ:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ao < 0 {
		goto cK
	}
	ap = ao >> 5
cL:
	if G < ap {
		goto cM
	}
	ez = ap
cN:
	eA = 0
	if eA <= G {
		goto cO
	}
	bJ = eA
cP:
	eB = ap - bJ
	if bH < eB {
		goto cQ
	}
	eC = eB
cR:
	eD = 0
	if eD <= bH {
		goto cS
	}
	eE = eD
cT:
	eF = Fn26957(m, bI+bJ<<1, eE, 23935362, 2)
	a = m.M
	if eF != 0 {
		goto cU
	}
	eG = -1
cV:
	bK = eG
cH:
	if bK != -1 {
		goto cW
	}
	K = an
	bW = an
cX:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if eZ < 0 {
		goto cY
	}
	e0 = eZ >> 5
cZ:
	Fn24000(m, h5+K<<6, b, bW, e0-bW)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	e1 = Fn25472(m, 124)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if e1 == 0 {
		goto c0
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ib = Fn24167(m, e1, l0, ia, K, l4)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(id+K<<2))) = ib
	ie = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ie {
		goto b
	}
	Fn24477(m, l0)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < ih {
		goto c1
	}
c2:
	if l2 == 0 {
		goto i
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l2)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	kd = m.T0[kc].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd <= 0 {
		goto i
	}
	aP = 0
c3:
	kf = *(*int32)(unsafe.Add(a, uint32(l2)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+16))
	kh = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, l2, aP)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = kh
	k = g + 16
	kj = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(kj)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24309316
	ct = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ct == 0 {
		goto c4
	}
	aQ = Fn26959(m, ct)
	a = m.M
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if aQ <= 1023 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aQ
	gl = gk | -32
c6:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ct
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(gl)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aQ + 1
c7:
	kl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < km {
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cu == 0 {
		goto v
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cu)))
	if gm != 0 {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
v:
	ku = Fn26714(m, k)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
i:
	kD = Fn26720(m, l0+196, l1)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto b
cx:
	am = al
	eq = ep
da:
	hM = 2
	*(*uint16)(unsafe.Add(a, uint32(am+4))) = uint16(hM)
	*(*int32)(unsafe.Add(a, uint32(am))) = 24309316
	er = am - -64
	es = eq - 1
	if es != 0 {
		am = er
		eq = es
		goto da
	}
	et = er
	goto cy
cz:
	f = et
db:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(f+452))) = uint16(r)
	s = 24309316
	*(*int32)(unsafe.Add(a, uint32(f+448))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+388))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+384))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+324))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+320))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+260))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+256))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+196))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+192))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+132))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f+128))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+68))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = s
	*(*uint16)(unsafe.Add(a, uint32(f+4))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	eu = f + 512
	if eu != al+en {
		f = eu
		goto db
	}
	goto cA
cB:
	bG = ev
	goto cC
cD:
	G = bG
	goto cE
cF:
	ey = ev
	goto cG
cI:
	bI = b + 6
	goto cJ
cK:
	ap = hO
	goto cL
cM:
	ez = G
	goto cN
cO:
	bJ = ez
	goto cP
cQ:
	eC = bH
	goto cR
cS:
	eE = eC
	goto cT
cU:
	eG = (eF - bI) >> 1
	goto cV
cW:
	bL = 0
	bM = bL
	bN = an
	bO = bL
	aq = bL
	bP = bK
dc:
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	H = hP + bO
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if hQ&1 != 0 {
		goto dd
	}
de:
	eH = 0
	hS = *(*int32)(unsafe.Add(a, uint32(H+8)))
	eI = int32(*(*int16)(unsafe.Add(a, uint32(H+4))))
	if eI < eH {
		goto df
	}
	eJ = eI >> 5
dg:
	I = bP + 1
	hT = Fn26751(m, H, eH, eJ, b, bM, I-bM)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	eK = Fn25472(m, 124)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if eK == 0 {
		goto dh
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	hY = Fn24167(m, eK, l0, hX, bN, l4)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(h0+aq))) = hY
	h1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < h1 {
		goto b
	}
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	eL = bQ >> 5
	eM = bN + 1
	if bP <= -2 {
		goto di
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bQ < 0 {
		goto dj
	}
	bR = eL
dk:
	if I < bR {
		goto dl
	}
	eO = bR
dm:
	eP = eN
	J = eO
dn:
	if bQ < 0 {
		goto do
	}
	eQ = eL
dp:
	bS = eQ - J
	ar = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ar&1 != 0 {
		bV = -1
		goto dq
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar&2 != 0 {
		goto dr
	}
	bT = h3
ds:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar < 0 {
		goto dt
	}
	as = ar >> 5
du:
	if J < as {
		goto dv
	}
	eR = as
dw:
	eS = 0
	if eS <= J {
		goto dx
	}
	bU = eS
dy:
	eT = as - bU
	if bS < eT {
		goto dz
	}
	eU = eT
dA:
	eV = 0
	if eV <= bS {
		goto dB
	}
	eW = eV
dC:
	eX = Fn26957(m, bT+bU<<1, eW, 23935362, 2)
	a = m.M
	if eX != 0 {
		goto dD
	}
	eY = -1
dE:
	bV = eY
dq:
	if bV != -1 {
		bM = I
		bN = eM
		bO = bO - -64
		aq = aq + 4
		bP = bV
		goto dc
	}
	K = eM
	bW = I
	goto cX
dd:
	hR = 2
	*(*uint16)(unsafe.Add(a, uint32(H)+4)) = uint16(hR)
	goto de
df:
	eJ = hS
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(hW+aq))) = 0
	goto b
di:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eP = h2
	J = 0
	goto dn
dj:
	bR = eN
	goto dk
dl:
	eO = I
	goto dm
do:
	eQ = eP
	goto dp
dr:
	bT = b + 6
	goto ds
dt:
	as = h4
	goto du
dv:
	eR = J
	goto dw
dx:
	bU = eR
	goto dy
dz:
	eU = bS
	goto dA
dB:
	eW = eU
	goto dC
dD:
	eY = (eX - bT) >> 1
	goto dE
cY:
	e0 = h6
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(h9+K<<2))) = 0
	goto b
c1:
	bX = 0
	bY = bX
	bZ = bX
	e2 = bX
dF:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(ii+bY)))
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = ij + bZ
	e3 = 0
	at = m.G0
	c = at + -64
	m.G0 = c
	ik = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ik <= e3 {
		goto dG
	}
dH:
	m.G0 = c - -64
	j9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j9 {
		goto b
	}
	gj = e2 + 1
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if gj < ka {
		bY = bY + 4
		bZ = bZ - -64
		e2 = gj
		goto dF
	}
	goto c2
dG:
	h = j + 68
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < au {
		goto dI
	}
dJ:
	iv = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(iv)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	x = e3
dK:
	iw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e8 = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if e8 < 0 {
		goto dL
	}
	b1 = e8 >> 5
dM:
	if x < b1 {
		goto dN
	}
	gf = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if gf <= 0 {
		goto f
	}
	gg = gf
	cs = 0
	aS = 0
dO:
	j3 = *(*int32)(unsafe.Add(a, uint32(h)))
	gh = *(*int32)(unsafe.Add(a, uint32(j3+cs)))
	cC = *(*int64)(unsafe.Add(a, uint32(gh)))
	if cC == 0 {
		goto dP
	}
	if aS <= cC {
		gE = cC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
f:
	j7 = Fn26714(m, c)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto dH
dI:
	il = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if il == au {
		goto dQ
	}
	ip = *(*int32)(unsafe.Add(a, uint32(h)))
	L = ip
dR:
	if L != 0 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	b0 = L
	e5 = au
dU:
	e6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if e6 != 0 {
		goto dV
	}
dW:
	e7 = e5 - 1
	if e7 != 0 {
		b0 = b0 + 4
		e5 = e7
		goto dU
	}
	Fn25474(m, L)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto dJ
dQ:
	e4 = au + 10
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e4
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	in = Fn25473(m, im, e4<<2)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	L = in
	goto dR
dS:
	iq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(L+iq<<2))) = 0
	goto dT
dV:
	ir = Fn24274(m, e6)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	Fn24939(m, ir)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto dW
dL:
	b1 = iw
	goto dM
dN:
	e9 = 59
	fa = 0
	if fa < x {
		goto dX
	}
	N = fa
dY:
	b2 = b1 - N
	ix = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if fb&2 != 0 {
		goto dZ
	}
	b3 = ix
d0:
	iy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fc = base.I32_extend16_s(fb)
	if fc < 0 {
		goto d1
	}
	av = fc >> 5
d2:
	if N < av {
		goto d3
	}
	fd = av
d4:
	fe = 0
	if fe <= N {
		goto d5
	}
	b4 = fe
d6:
	ff = 0
	iz = m.G0
	b5 = iz - 16
	m.G0 = b5
	*(*uint16)(unsafe.Add(a, uint32(b5)+14)) = uint16(e9)
	fg = av - b4
	if b2 < fg {
		goto d7
	}
	fh = fg
d8:
	fi = 0
	if fi <= b2 {
		goto d9
	}
	b6 = fi
ea:
	if b6 <= 0 {
		ax = ff
		goto x
	}
	fj = b6 << 1
	aw = b3 + b4<<1
eb:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if e9 == iA {
		goto ec
	}
	fk = 2
	fl = fj - fk
	if fl != 0 {
		fj = fl
		aw = aw + fk
		goto eb
	}
	ax = ff
x:
	m.G0 = b5 + 16
	if ax != 0 {
		goto ed
	}
	b7 = -1
ee:
	if b7 == -1 {
		goto ef
	}
	b8 = b7
eg:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if iC&1 != 0 {
		goto eh
	}
ei:
	ay = 0
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fo = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fo < ay {
		goto ej
	}
	fp = fo >> 5
ek:
	iF = Fn26751(m, c, ay, fp, o, x, b8-x)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if fq == 0 {
		O = ay
		goto y
	}
	fr = *(*int32)(unsafe.Add(a, uint32(h)))
	if fr == 0 {
		O = ay
		goto y
	}
	iH = *(*int32)(unsafe.Add(a, uint32(fr+fq<<2-4)))
	O = iH
y:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+104))
	iI = m.G0
	e = iI - 144
	m.G0 = e
	iJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iJ {
		goto d
	}
	d = Fn25472(m, 96)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if d != 0 {
		goto el
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
d:
	m.G0 = e + 144
	j2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j2 <= 0 {
		x = b8 + 1
		goto dK
	}
	goto f
dX:
	N = x
	goto dY
dZ:
	b3 = o + 6
	goto d0
d1:
	av = iy
	goto d2
d3:
	fd = N
	goto d4
d5:
	b4 = fd
	goto d6
d7:
	fh = b2
	goto d8
d9:
	b6 = fh
	goto ea
ec:
	ax = aw
	goto x
ed:
	b7 = (ax - b3) >> 1
	goto ee
ef:
	iB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fm = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if fm < 0 {
		goto em
	}
	fn = fm >> 5
en:
	b8 = fn
	goto eg
em:
	fn = iB
	goto en
eh:
	iD = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(iD)
	goto ei
ej:
	fp = iE
	goto ek
j:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if cq != aN {
		goto eo
	}
	aO = cq
ep:
	if aO != 0 {
		goto eq
	}
er:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if cr != 0 {
		goto es
	}
et:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	jZ = Fn26714(m, d+16)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	Fn24939(m, d)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto d
g:
	jM = Fn26714(m, e+76)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	Fn24278(m, e+140)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto j
z:
	kM = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 <= kM {
		goto eu
	}
	Fn24168(m, j, d)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto d
A:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aH
	i5 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+80)) = uint16(i5)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 24309316
	fR = 124
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fS < aH {
		goto ev
	}
	aI = fS >> 5
ew:
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fT&2 != 0 {
		goto ex
	}
	cj = i7
ey:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fU = base.I32_extend16_s(fT)
	if fU < 0 {
		goto ez
	}
	aJ = fU >> 5
eA:
	if aH < aJ {
		goto eB
	}
	ck = aJ
eC:
	fV = 0
	i9 = m.G0
	cl = i9 - 16
	m.G0 = cl
	*(*uint16)(unsafe.Add(a, uint32(cl)+14)) = uint16(fR)
	fW = aJ - ck
	if aI < fW {
		goto eD
	}
	fX = fW
eE:
	fY = 0
	if fY <= aI {
		goto eF
	}
	cm = fY
eG:
	if cm <= 0 {
		aL = fV
		goto B
	}
	fZ = cm << 1
	aK = cj + ck<<1
eH:
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if fR == ja {
		goto eI
	}
	f0 = 2
	f1 = fZ - f0
	if f1 != 0 {
		fZ = f1
		aK = aK + f0
		goto eH
	}
	aL = fV
B:
	m.G0 = cl + 16
	if aL != 0 {
		goto eJ
	}
	y = -1
eK:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if f2 == 0 {
		goto eL
	}
	gy = base.I64_extend_i32_u(f2)
	if f3&1 != 0 {
		goto eM
	}
	cy = 1
eN:
	f4 = int32(uint32(f3) >> 1)
	if f4 != 0 {
		goto eO
	}
	gD = cy
eP:
	cA = gD
eQ:
	cB = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < cB {
		goto eR
	}
	switch base.I32_wrap_i64(cB) + 4 {
	case 0, 2:
		goto C
	default:
	}
k:
	Fn24000(m, e+76, c, 0, u)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if y < 0 {
		goto eS
	}
	gb = y
eT:
	jy = Fn26753(m, e+76, c, u+1, u^-1+gb)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	gc = t + 1
	jA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gd = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if gd < 0 {
		goto eU
	}
	cp = gd >> 5
eV:
	if gc < cp {
		goto eW
	}
eX:
	Fn24275(m, d, j, e+76, O, l4)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jE {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if aM == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 0
	kL = *(*int64)(unsafe.Add(a, uint32(aM)))
	if 0 <= kL {
		goto eY
	}
	Fn24168(m, j, aM)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
D:
	jH = Fn26714(m, e+76)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	Fn24278(m, e+140)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto z
el:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	iL = Fn26707(m, d+16, c)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = fs
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 0
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if 32 <= uint32(iN) {
		goto eZ
	}
e0:
	iP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < iP {
		goto j
	}
	iQ = Fn26720(m, c, d+16)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	ft = 91
	b9 = 0
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fu < b9 {
		goto e1
	}
	az = fu >> 5
e2:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fv&2 != 0 {
		goto e3
	}
	ca = iT
e4:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fw = base.I32_extend16_s(fv)
	if fw < 0 {
		goto e5
	}
	aA = fw >> 5
e6:
	if b9 < aA {
		goto e7
	}
	cb = aA
e8:
	fx = 0
	iV = m.G0
	cc = iV - 16
	m.G0 = cc
	*(*uint16)(unsafe.Add(a, uint32(cc)+14)) = uint16(ft)
	fy = aA - cb
	if az < fy {
		goto e9
	}
	fz = fy
fa:
	fA = 0
	if fA <= az {
		goto fb
	}
	cd = fA
fc:
	if cd <= 0 {
		aC = fx
		goto E
	}
	fB = cd << 1
	aB = ca + cb<<1
fd:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if ft == iW {
		goto fe
	}
	fC = 2
	fD = fB - fC
	if fD != 0 {
		fB = fD
		aB = aB + fC
		goto fd
	}
	aC = fx
E:
	m.G0 = cc + 16
	if aC != 0 {
		goto ff
	}
	u = -1
fg:
	if u < 0 {
		goto F
	}
	fE = 93
	ce = 0
	iX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fF = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if fF < ce {
		goto fh
	}
	aD = fF >> 5
fi:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if fG&2 != 0 {
		goto fj
	}
	cf = iY
fk:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fH = base.I32_extend16_s(fG)
	if fH < 0 {
		goto fl
	}
	aE = fH >> 5
fm:
	if ce < aE {
		goto fn
	}
	cg = aE
fo:
	fI = 0
	i0 = m.G0
	ch = i0 - 16
	m.G0 = ch
	*(*uint16)(unsafe.Add(a, uint32(ch)+14)) = uint16(fE)
	fJ = aE - cg
	if aD < fJ {
		goto fp
	}
	fK = fJ
fq:
	fL = 0
	if fL <= aD {
		goto fr
	}
	ci = fL
fs:
	if ci <= 0 {
		aG = fI
		goto G
	}
	fM = ci << 1
	aF = cf + cg<<1
ft:
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if fE == i1 {
		goto fu
	}
	fN = 2
	fO = fM - fN
	if fO != 0 {
		fM = fO
		aF = aF + fN
		goto ft
	}
	aG = fI
G:
	m.G0 = ch + 16
	if aG != 0 {
		goto fv
	}
	t = -1
fw:
	if t < u {
		goto F
	}
	gx = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < gx {
		goto fx
	}
	fP = base.I32_wrap_i64(gx)
fy:
	fQ = fP + 6
	if 5 < uint32(fQ) {
		goto A
	}
	if int32(1)<<(uint(fQ)%32)&43 == 0 {
		goto A
	}
F:
	Fn24275(m, d, j, c, O, l4)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i3 {
		goto j
	}
	goto z
eZ:
	Fn24271(m, d, iL, l4)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto e0
e1:
	az = iS
	goto e2
e3:
	ca = at + -58
	goto e4
e5:
	aA = iU
	goto e6
e7:
	cb = b9
	goto e8
e9:
	fz = az
	goto fa
fb:
	cd = fz
	goto fc
fe:
	aC = aB
	goto E
ff:
	u = (aC - ca) >> 1
	goto fg
fh:
	aD = iX
	goto fi
fj:
	cf = at + -58
	goto fk
fl:
	aE = iZ
	goto fm
fn:
	cg = ce
	goto fo
fp:
	fK = aD
	goto fq
fr:
	ci = fK
	goto fs
fu:
	aG = aF
	goto G
fv:
	t = (aG - cf) >> 1
	goto fw
fx:
	fP = -7
	goto fy
ev:
	aI = i6
	goto ew
ex:
	cj = at + -58
	goto ey
ez:
	aJ = i8
	goto eA
eB:
	ck = aH
	goto eC
eD:
	fX = aI
	goto eE
eF:
	cm = fX
	goto eG
eI:
	aL = aK
	goto B
eJ:
	y = (aL - cj) >> 1
	goto eK
eL:
	cA = 0
	goto eQ
eM:
	cy = gy
	goto eN
eO:
	cn = f4
	cz = gy
	gz = cy
fz:
	gA = cz * cz
	if cn&1 != 0 {
		goto fA
	}
	gB = 1
fB:
	gC = gB * gz
	f5 = int32(uint32(cn)>>1) & 32767
	if f5 != 0 {
		cn = f5
		cz = gA
		gz = gC
		goto fz
	}
	gD = gC
	goto eP
fA:
	gB = gA
	goto fB
fC:
	aR = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 <= aR {
		goto fD
	}
	switch base.I32_wrap_i64(aR) + 4 {
	case 0:
		goto fE
	default:
	case 2:
		goto fF
	}
h:
	jl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = jl
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(z)+12)) = uint16(jm)
	jn = Fn26753(m, e+76, c, 0, u)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if 0 <= y {
		goto fG
	}
fH:
	f9 = t + 1
	jr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ga = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ga < 0 {
		goto fI
	}
	co = ga >> 5
fJ:
	if f9 < co {
		goto fK
	}
fL:
	ju = *(*int32)(unsafe.Add(a, uint32(e)+140))
	Fn24275(m, ju, j, e+76, O, l4)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jw {
		goto g
	}
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f8
	goto g
C:
	f7 = Fn25472(m, 96)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if f7 == 0 {
		goto fM
	}
	jd = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(jd)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 24309316
	je = Fn24270(m, f7, fs, e+12, l4)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	Fn24276(m, e+140, je)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = Fn26714(m, e+12)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
fN:
	jj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < jj {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if z != 0 {
		goto fC
	}
	f8 = 7
	goto H
eR:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cA != 0 {
		goto fO
	}
	if f6 != 0 {
		f8 = 65810
		goto H
	}
fO:
	if f6 == 0 {
		goto k
	}
	kJ = base.I64_rem_u_s(cB, cA)
	if kJ != 0 {
		goto k
	}
	goto C
fM:
	Fn24276(m, e+140, 0)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto fN
fD:
	*(*int64)(unsafe.Add(a, uint32(z))) = aR
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+120)))
	if jk != 0 {
		goto h
	}
	kK = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = kK + 1
	goto h
fE:
	*(*int64)(unsafe.Add(a, uint32(z))) = aR
	*(*int64)(unsafe.Add(a, uint32(d))) = -2
	goto h
fF:
	*(*int64)(unsafe.Add(a, uint32(z))) = -3
	goto h
fG:
	jp = Fn26753(m, e+76, c, y+1, t+(y^-1))
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto fH
fI:
	co = jr
	goto fJ
fK:
	js = Fn26753(m, e+76, c, f9, co+(t^-1))
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto fL
eS:
	gb = t
	goto eT
eU:
	cp = jA
	goto eV
eW:
	jB = Fn26753(m, e+76, c, gc, cp+(t^-1))
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	goto eX
eY:
	Fn24277(m, h, aM)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto D
eu:
	Fn24277(m, h, d)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto d
eo:
	if aN != 0 {
		goto fP
	}
	ge = cq
fQ:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
	aO = ge
	goto ep
fP:
	jP = *(*int32)(unsafe.Add(a, uint32(aN)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	m.T0[jQ].(func(*base.Module, int32))(m, aN)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ge = jS
	goto fQ
eq:
	jT = *(*int32)(unsafe.Add(a, uint32(aO)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	m.T0[jU].(func(*base.Module, int32))(m, aO)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	goto er
es:
	jW = *(*int32)(unsafe.Add(a, uint32(cr)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	m.T0[jX].(func(*base.Module, int32))(m, cr)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto et
w:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+120)))
	gi = gg - 1
	if gi != 0 {
		gg = gi
		cs = cs + 4
		aS = gE + base.I64_extend_i32_u(base.B2i32(j6 == 0))
		goto dO
	}
	goto f
dP:
	Fn24272(m, gh, aS, l4)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j5 {
		goto f
	}
	gE = aS
	goto w
fR:
	kF = Fn26714(m, k)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b
c4:
	kk = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(kk)
	goto c7
c5:
	gl = gk&31 | aQ<<5
	goto c6
I:
	kw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < kw {
		goto fR
	}
	if aP == 0 {
		goto fS
	}
fT:
	kx = Fn26714(m, k)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	gw = aP + 1
	kz = *(*int32)(unsafe.Add(a, uint32(l2)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	kB = m.T0[kA].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if gw < kB {
		aP = gw
		goto c3
	}
	goto i
c8:
	A = gm
	cv = cu + 4
fU:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(A)+8)))
	if gn&1 != 0 {
		goto fV
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+20)))
	if gp&1 != 0 {
		goto l
	}
	ko = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gq = base.I32_extend16_s(gn)
	if gq < 0 {
		goto fW
	}
	cw = gq >> 5
fX:
	kp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cx = base.I32_extend16_s(gp)
	if cx < 0 {
		goto fY
	}
	gr = cx >> 5
fZ:
	if cw != gr {
		goto l
	}
	gs = A + 4
	kq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cx&2 != 0 {
		goto f0
	}
	gt = kq
f1:
	kr = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(gs)+4)))
	if ks&2 != 0 {
		goto f2
	}
	gu = kr
f3:
	kt = Fn28009(m, gu, gt, cw<<1)
	a = m.M
	if kt == 0 {
		goto I
	}
l:
	gv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if gv != 0 {
		A = gv
		cv = cv + 4
		goto fU
	}
	goto c9
fV:
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+20)))
	if kn&1 == 0 {
		goto l
	}
	goto I
fW:
	cw = ko
	goto fX
fY:
	gr = kp
	goto fZ
f0:
	gt = g + 22
	goto f1
f2:
	gu = A + 10
	goto f3
fS:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = A
	goto fT
}
func Fn24505(m *base.Module, l0 int32) int32 {
	a := m.M
	var am, ig, h, ih, bT, ii, o, ij, ik, d5, il, im, n, in, bU, d6 int32
	var io, d7, d8, ip, iq, k, ir, e, bV, is, it, bW, iu, i, iv, iw int32
	var ix, iy, iz, iA, iB, d9, iC, iD, iE, bX, iF, l, iG, iH, iI, iJ int32
	var iK, iL, ea, bY, iM, iN, iO, eb, iP, C, ec, iQ, iR, iS, iT, iU int32
	var iV, iW, ed, iX, iY, iZ, ee, p, aO, i0, A, i1, i2, i3, bZ, i4 int32
	var i5, i6, D, i7, i8, i9, s, ja, jb, jc, jd, ef, je, jf, jg, jh int32
	var an, ji, jj, eg, jk, jl, jm, jn, jo, jp, Q, jq, F, G, H, jr int32
	var js, aP, R, ao, aQ, t, aR, u, aS, q, aT, aU, aV, I, v, aW int32
	var aX, aY, aZ, a0, b0, a1, jt, ju, a2, eh, jv, jw, ei, ej, a3, b1 int32
	var ek, S, ap, el, a4, b2, em, en, b3, b4, eo, ep, eq, b5, b6, er int32
	var es, a5, aq, jx, a6, b7, a7, J, et, eu, b8, b9, ca, ev, x, V int32
	var cb, W, y, T, ew, ex, ey, K, ez, ar, eA, eB, eC, cc, eD, cd int32
	var eE, ce, jy, jz, jA, as, jB, eF, eG, eH, jC, eI, cf, eJ, eK, eL int32
	var eM, jD, eN, cg, eO, ch, eP, ci, cj, eQ, eR, ck, eS, jE, jF, eT int32
	var cl, cm, jG, jH, cn, jI, eU, eV, jJ, eW, co, at, a8, cp, cq, eX int32
	var eY, jK, a9, ba, cr, cs, eZ, e0, jL, e1, e2, e3, jM, ct, cu, e4 int32
	var cv, e5, e6, e7, e8, e9, fa, fb, fc, au, fd, fe, cw, ff, cx, fg int32
	var cy, jN, jO, jP, av, fh, jQ, jR, fi, cz, fj, fk, fl, fm, fn, fo int32
	var cA, fp, fq, fr, fs, jS, jT, bb, bc, jU, jV, cB, cC, jW, jX, ft int32
	var bd, fu, fv, cD, fw, fx, fy, jY, jZ, be, j0, fz, cE, cF, fA, bf int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, cG, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, cH, fV, fW, fX, fY, j1, j2, cI, j3, fZ, f0 int32
	var j4, f1, cJ, aw, bg, cK, cL, f2, f3, j5, bh, bi, cM, cN, f4, f5 int32
	var j6, f6, f7, f8, j7, cO, cP, f9, cQ, ga, gb, gc, gd, ge, gf, gg int32
	var gh, cR, j8, gi, gj, j9, gk, cS, ax, bj, cT, cU, gl, gm, ka, bk int32
	var bl, cV, cW, gn, gp, kb, gq, gr, gs, kc, cX, cY, gt, cZ, gu, gv int32
	var gw, gx, gy, gz, gA, gB, c0, gC, gD, gE, gF, gG, ay, az, aA, bm int32
	var bn, aB, bo, c1, bp, c2, c3, gH, c4, gI, c5, gJ, c6, c7, c8, gK int32
	var gL, c9, da, db, dc, dd, de, gM, kd, bq, X, f, g, Y, E, Z int32
	var aa, ab, ac, br, bs, bt, bu, ad, ae, ke, kf, j, B, kg, df, kh int32
	var bv, gN, gO, aC, ki, kj, kk, kl, km, kn, gP, gQ, c, gR, ko, kp int32
	var kq, gS, kr, ks, gT, kt, ku, kv, gU, bw, kw, gV, kx, gW, dg, ky int32
	var kz, kA, kB, dh, di, kC, kD, kE, kF, dj, gX, dk, gY, kG, kH, kI int32
	var kJ, kK, kL, gZ, kM, g0, kN, kO, bx, kP, kQ, kR, g1, dl, dm, g2 int32
	var g3, g4, kS, kT, kU, kV, kW, kX, by, kY, g5, kZ, g6, dn, k0, k1 int32
	var k2, k3, do, dp, k4, k5, k6, k7, dq, g7, k8, k9, la, lb, lc, ld int32
	var le, lf, lg, aD, lh, g8, li, lj, lk, L, ll, lm, ln, lo, lp, dr int32
	var lq, N, lr, g9, ls, lt, lu, lv, lw, lx, ly, lz, lA, ds, lB, lC int32
	var lD, lE, lF, lG, lH, O, lI, lJ, lK, lL, lM, aE, lN, b, lO, lP int32
	var ha, lQ, dt, hb, lR, lS, lT, hc, lU, lV, hd, lW, lX, lY, he, bz int32
	var lZ, hf, l1, hg, du, l2, l3, l4, l5, dv, dw, l6, l7, l8, l9, dx int32
	var hh, d, w, ma, aF, mb, hi, mc, md, me, mf, mg, mh, aG, mi, hj int32
	var mj, mk, ml, hk, mm, mn, mo, hl, mp, mq, aH, mr, ms, af, mt, mu int32
	var mv, mw, mx, my, hm, dy, mz, mA, aI, dz, ag, mB, mC, mD, mE, hn int32
	var mF, mG, mH, ho, mI, mJ, aJ, bA, hp, mK, mL, mM, mN, hq, dA, mO int32
	var mP, mQ, mR, bB, mS, hr, mT, hs, dB, mU, mV, mW, mX, dC, dD, mY int32
	var mZ, m0, m1, dE, ht, m2, m3, m4, m5, m6, m7, dF, m8, m9, na, nb int32
	var nc, nd, ne, hu, nf, ng, hv, hw, hx, P, hy, hz, hA, hB, aK, bC int32
	var hC, hD, hE, nh, ni, hF, nj, nk, nl, nm, nn, hG, no, np, hH, nq int32
	var nr, ns, hI, hJ, hK, nt, bD, bE, bF, bG, bH, bI, bJ, bK, bL, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, dG, bM, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, nu, nv, nw, bN, ah, r, z, bO, bP, aL, bQ, bR, nx int32
	var ny, nz, nA, nB, nC, nD, U, nE, nF, hV, nG, nH, nI, nJ, dP, nK int32
	var hW, nL, nM, nN, nO, nP, dQ, dR, bS, dS, hX, hY, nQ, nR, nS, dT int32
	var dU, dV, hZ, nT, dW, dX, dY, nU, nV, nW, nX, nY, h0, dZ, h1, nZ int32
	var h2, h3, h4, h5, n0, n1, d0, d1, n2, aM, aN int32
	var h6, n3, d2, d3, ai, aj, ak, h7, d4, al, h8, h9, ia, ib, ic, id int64
	var n4, n5, ie int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ip, is, iN, iQ, iU, jx, kj, kJ, k8, la, lc, le, lI, lK, m3, m5
	_, _, _, _, _, _ = nj, nl, nG, nO, nQ, nU
	am = 0
	ig = m.G0
	h = ig - 80
	m.G0 = h
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ih == am {
		aM = am
		aN = h
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if bT != 0 {
		aM = bT
		aN = h
		goto c
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if ii == 0 {
		aM = bT
		aN = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 0
	o = Fn24377(m, l0+128, h+76)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if 0 < ik {
		goto S
	}
	if o == 0 {
		d0 = l0
		d1 = h
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d5 != 23936248 {
		goto T
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if il == 0 {
		goto U
	}
	im = *(*int32)(unsafe.Add(a, uint32(o)+12))
	n = Fn26707(m, h+12, im+24)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d6 = 0
	io = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(bU)+4)))
	if d7 < d6 {
		goto V
	}
	d8 = d7 >> 5
W:
	ip = Fn26753(m, n, bU, d6, d8)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	k = Fn25472(m, 64)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if k == 0 {
		goto X
	}
	e = h + 76
	*(*int32)(unsafe.Add(a, uint32(k))) = 23933168
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = h6
	*(*int32)(unsafe.Add(a, uint32(k))) = 23936248
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = h6
	bV = 0
	is = Fn25594(m, k+20, 9357320, bV, bV, bV)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bW
	iu = m.G0
	i = iu - 576
	m.G0 = i
	iv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bW < iv {
		goto m
	}
	iw = *(*int32)(unsafe.Add(a, _consts[70]))
	if iw == 2 {
		goto s
	}
	ix = Fn26563(m, 25706588)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		goto s
	}
	Fn24373(m, e)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[71])) = iA
	Fn26564(m, 25706588)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
Y:
	iC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < iC {
		goto m
	}
	iD = *(*int32)(unsafe.Add(a, _consts[72]))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+52))
	bX = iE
Z:
	iF = *(*int32)(unsafe.Add(a, uint32(e)))
	if iF <= 0 {
		goto aa
	}
	dQ = l0
	dR = k
	bS = h
	dS = o
	hX = i
	hY = n
ab:
	m.G0 = hX + 576
	nQ = Fn26714(m, hY)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bS)+76))
	if 0 < nS {
		goto ac
	}
	dT = dQ
	dU = dR
	dV = bS
	hZ = dS
ad:
	Fn24580(m, dU, 4, 17, dV+76)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dT)+164)) = dU
	dW = dT
	dX = hZ
	dY = dV
ae:
	if dX == 0 {
		d0 = dW
		d1 = dY
		goto r
	}
	h0 = dW
	dZ = dX
	h1 = dY
af:
	nZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	h2 = h0
	h3 = dZ
	h4 = nZ
	h5 = h1
ag:
	n0 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	m.T0[n0].(func(*base.Module, int32))(m, h3)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	d0 = h2
	d1 = h5
r:
	n2 = *(*int32)(unsafe.Add(a, uint32(d0)+164))
	aM = n2
	aN = d1
c:
	m.G0 = aN + 80
	return aM
a:
	return 0
ac:
	nW = Fn24569(m, dR)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	Fn24939(m, nW)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	h0 = dQ
	dZ = dS
	h1 = bS
	goto af
X:
	nU = Fn26714(m, n)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	aM = 0
	aN = h
	goto c
S:
	dW = l0
	dX = o
	dY = h
	goto ae
T:
	h2 = l0
	h3 = o
	h4 = d5
	h5 = h
	goto ag
U:
	dT = l0
	dU = o
	dV = h
	hZ = 0
	goto ad
V:
	d8 = io
	goto W
m:
	bX = 0
	goto Z
s:
	d9 = *(*int32)(unsafe.Add(a, _consts[71]))
	if d9 <= 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	goto m
aa:
	l = i + 80
	*(*int32)(unsafe.Add(a, uint32(l))) = 23934772
	iG = Fn25690(m, e)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = iG
	iI = Fn25691(m, e)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iI
	iK = Fn25692(m, e)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iK
	ea = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ea
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	n3 = *(*int64)(unsafe.Add(a, uint32(ea)+76))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = n3
	bY = Fn25472(m, 620)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if bY != 0 {
		goto ah
	}
ai:
	eb = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+41)) = uint8(eb)
	iP = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+40)) = uint8(iP)
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = bY
	C = i + 124
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = d2
	*(*uint8)(unsafe.Add(a, uint32(C)+20)) = uint8(eb)
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = d2
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = d2
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = i + 176
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(C))) = 24309032
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(l)+448)) = ec
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = ec
	iQ = Fn27087(m, i+532, e)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	Fn27097(m, i+552, e)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iU = Fn25751(m, iT, e)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < iW {
		goto aj
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if ed == 0 {
		goto ak
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn24432(m, ed, iX, e)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < iZ {
		goto al
	}
n:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = ee
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 23934940
	p = i + 80
	aO = i + 76
	i0 = m.G0
	A = i0 - 48
	m.G0 = A
	i1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ee < i1 {
		bN = l0
		ah = e
		r = am
		z = k
		bO = h
		bP = o
		aL = i
		bQ = n
		bR = A
		goto o
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+76))
	if i3 == 0 {
		goto am
	}
	bZ = Fn25472(m, 164)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if bZ != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	dG = l0
	bM = bZ
	dH = e
	dI = 0
	dJ = k
	dK = h
	dL = o
	dM = i
	dN = n
	dO = A
ap:
	if bM == 0 {
		bN = dG
		ah = dH
		r = dI
		z = dJ
		bO = dK
		bP = dL
		aL = dM
		bQ = dN
		bR = dO
		goto o
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bM)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	m.T0[nv].(func(*base.Module, int32))(m, bM)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	bN = dG
	ah = dH
	r = dI
	z = dJ
	bO = dK
	bP = dL
	aL = dM
	bQ = dN
	bR = dO
o:
	m.G0 = bR + 48
	nx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 0 < nx {
		goto aq
	}
	Fn25602(m, r+88)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 0 < nC {
		goto ar
	}
	U = Fn25472(m, 56)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if U == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = 23930576
	hV = r + 88
	nG = Fn25595(m, U+16, hV)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U)+52)) = r
	nI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = nI + 1
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	nJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = nJ
	dP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dP
	nK = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	*(*int32)(unsafe.Add(a, uint32(dP)+8)) = nK + 1
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = r
	hW = *(*int32)(unsafe.Add(a, uint32(z)+16))
	nL = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	*(*int32)(unsafe.Add(a, uint32(hW)+8)) = nL + 1
	Fn25597(m, z+20, hV)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+60)) = uint8(nN)
b:
	nO = Fn24456(m, aL+80)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	dQ = bN
	dR = z
	bS = bO
	dS = bP
	hX = aL
	hY = bQ
	goto ab
ah:
	iN = Fn24429(m, bY, 0, e)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 8925534
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 8925580
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 8902181
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	bN = l0
	ah = e
	r = am
	z = k
	bO = h
	bP = o
	aL = i
	bQ = n
	bR = A
	goto o
at:
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	s = A + 8
	ja = Fn25690(m, e)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ja
	jc = Fn25689(m, e)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = d3
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i9
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = jc
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = d3
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = d3
	je = *(*int32)(unsafe.Add(a, uint32(e)))
	if ef < je {
		bD = l0
		bE = e
		bF = D
		bG = k
		bH = h
		bI = o
		bJ = i
		bK = n
		bL = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = i + 72
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = p
	jf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = jh
	an = Fn24372(m, D+20)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e)))
	if jj <= 0 {
		goto au
	}
av:
	jl = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < jm {
		bD = l0
		bE = e
		bF = D
		bG = k
		bH = h
		bI = o
		bJ = i
		bK = n
		bL = A
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(p)+36))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn)+608)))
	if jo != 0 {
		goto aw
	}
	ng = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ng
	hv = l0
	hw = p
	hx = e
	P = D
	hy = k
	hz = h
	hA = o
	hB = i
	aK = aO
	bC = an
	hC = n
	hD = n
	hE = A
ax:
	nh = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ni = Fn24366(m, nh, bC, bC+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+52)) = ni
	hF = P + 24
	nj = Fn26720(m, hF, hC)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = Fn26747(m, hF)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	nn = *(*int32)(unsafe.Add(a, uint32(hw)+16))
	hG = nn + 124
	no = 9
	*(*uint8)(unsafe.Add(a, uint32(P)+124)) = uint8(no)
	np = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+1)))
	*(*uint8)(unsafe.Add(a, uint32(P)+125)) = uint8(np)
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+2)))
	nr = (int32(uint32(hH)>>6)+hH)&63 | nq&192
	*(*uint8)(unsafe.Add(a, uint32(P)+126)) = uint8(nr)
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+1)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+3)))
	hK = 4
	nt = ns + (hI<<3 | int32(uint32(hI)>>5)) + hJ<<(uint(hK)%32) + int32(uint32(hJ)>>(uint(hK)%32))
	*(*uint8)(unsafe.Add(a, uint32(P)+127)) = uint8(nt)
	hL = hv
	hM = 0
	hN = hx
	hO = P
	hP = hy
	hQ = hz
	hR = hA
	hS = hB
	hT = hD
	hU = hE
ay:
	dG = hL
	bM = hM
	dH = hN
	dI = hO
	dJ = hP
	dK = hQ
	dL = hR
	dM = hS
	dN = hT
	dO = hU
	goto ap
an:
	i5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+20))
	D = Fn24359(m, bZ, i6)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if i8 != 0 {
		goto at
	}
	goto ao
d:
	hL = bD
	hM = bF
	hN = bE
	hO = 0
	hP = bG
	hQ = bH
	hR = bI
	hS = bJ
	hT = bK
	hU = bL
	goto ay
au:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = eg
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = eg
	Fn24399(m, s, n, e)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto av
aw:
	jp = m.G0
	Q = jp - 496
	m.G0 = Q
	jq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < jq {
		X = l0
		f = p
		g = e
		Y = e
		E = D
		Z = k
		aa = h
		ab = o
		ac = i
		br = aO
		bs = an
		bt = n
		bu = Q
		ad = n
		ae = A
		goto p
	}
	F = Q + 332
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = ai
	*(*int64)(unsafe.Add(a, uint32(F)+156)) = ai
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = 0
	G = Q + 168
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = aj
	*(*int64)(unsafe.Add(a, uint32(G)+156)) = aj
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 0
	H = Q + 4
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = ak
	*(*int64)(unsafe.Add(a, uint32(H)+156)) = ak
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(p)+456))
	if jr <= 0 {
		X = l0
		f = p
		g = e
		Y = e
		E = D
		Z = k
		aa = h
		ab = o
		ac = i
		br = aO
		bs = an
		bt = n
		bu = Q
		ad = n
		ae = A
		goto p
	}
	js = *(*int32)(unsafe.Add(a, uint32(p)+488))
	aP = l0
	R = p
	ao = e
	aQ = e
	t = i + 104
	aR = D
	u = H
	aS = k
	q = F
	aT = h
	aU = o
	aV = i
	I = js
	v = G
	aW = aO
	aX = an
	aY = n
	aZ = Q
	a0 = n
	b0 = am
	a1 = A
az:
	jt = *(*int32)(unsafe.Add(a, uint32(R)+468))
	ju = *(*int32)(unsafe.Add(a, uint32(jt+b0<<2)))
	h7 = *(*int64)(unsafe.Add(a, uint32(I+ju<<3)))
	d4 = int64(uint64(h7) >> 32)
	a2 = base.I32_wrap_i64(d4)
	eh = 0
	jv = base.B2i32(d4 == 0)
	if jv == eh {
		goto aA
	}
	J = eh
aB:
	et = int32(uint32(base.I32_wrap_i64(h7))>>8) & 1048575
	if et != 0 {
		goto aC
	}
	c1 = aP
	bp = R
	c2 = ao
	c3 = aQ
	gH = t
	c4 = aR
	gI = u
	c5 = aS
	gJ = q
	c6 = aT
	c7 = aU
	c8 = aV
	gK = I
	gL = v
	c9 = aW
	da = aX
	db = aY
	dc = aZ
	dd = a0
	de = a1
aD:
	gM = b0 + 1
	kd = *(*int32)(unsafe.Add(a, uint32(bp)+456))
	if gM < kd {
		aP = c1
		R = bp
		ao = c2
		aQ = c3
		t = gH
		aR = c4
		u = gI
		aS = c5
		q = gJ
		aT = c6
		aU = c7
		aV = c8
		I = gK
		v = gL
		aW = c9
		aX = da
		aY = db
		aZ = dc
		a0 = dd
		b0 = gM
		a1 = de
		goto az
	}
	X = c1
	f = bp
	g = c2
	Y = c3
	E = c4
	Z = c5
	aa = c6
	ab = c7
	ac = c8
	br = c9
	bs = da
	bt = db
	bu = dc
	ad = dd
	ae = de
p:
	m.G0 = bu + 496
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if ke == 0 {
		goto aE
	}
aF:
	lg = m.G0
	aD = lg - 16
	m.G0 = aD
	lh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < lh {
		goto e
	}
	g8 = Fn25472(m, 620)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if g8 == 0 {
		goto aG
	}
	lk = int32(*(*int8)(unsafe.Add(a, uint32(f)+41)))
	L = Fn24429(m, g8, lk, g)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(g)))
	if lm <= 0 {
		goto aH
	}
aI:
	lE = *(*int32)(unsafe.Add(a, uint32(L)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	m.T0[lF].(func(*base.Module, int32))(m, L)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
e:
	m.G0 = aD + 16
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if lH == 0 {
		goto aJ
	}
aK:
	m5 = Fn24362(m, E, g)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < m7 {
		bD = X
		bE = Y
		bF = E
		bG = Z
		bH = aa
		bI = ab
		bJ = ac
		bK = ad
		bL = ae
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if m8 != 0 {
		goto aL
	}
aM:
	na = *(*int32)(unsafe.Add(a, uint32(E)+128))
	nb = *(*int32)(unsafe.Add(a, uint32(dF)))
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+20))
	m.T0[nc].(func(*base.Module, int32, int32, int32))(m, dF, na, g)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(E)+132)) = ne
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = hu
	nf = *(*int32)(unsafe.Add(a, uint32(g)))
	if hu < nf {
		bD = X
		bE = Y
		bF = E
		bG = Z
		bH = aa
		bI = ab
		bJ = ac
		bK = ad
		bL = ae
		goto d
	}
	hv = X
	hw = f
	hx = Y
	P = E
	hy = Z
	hz = aa
	hA = ab
	hB = ac
	aK = br
	bC = bs
	hC = bt
	hD = ad
	hE = ae
	goto ax
aN:
	*(*int32)(unsafe.Add(a, uint32(R)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(ao))) = 15
	X = aP
	f = R
	g = ao
	Y = aQ
	E = aR
	Z = aS
	aa = aT
	ab = aU
	ac = aV
	br = aW
	bs = aX
	bt = aY
	bu = aZ
	ad = a0
	ae = a1
	goto p
aA:
	jw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ei = 1
	ej = jw - ei
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if ej <= b1+ei {
		a7 = b1
		goto q
	}
	ek = 4
	S = b1
	ap = ej
aO:
	el = 2
	a4 = base.I32_div_s(S+ap, el)
	b2 = a4 << (uint(el) % 32)
	em = *(*int32)(unsafe.Add(a, uint32(a3+b2)))
	if em&128 == 0 {
		a5 = a4
		aq = em
		goto t
	}
	en = a4 + 1
	if en == ap {
		goto u
	}
	b3 = b2 + (a3 + ek)
	b4 = en
aP:
	eo = *(*int32)(unsafe.Add(a, uint32(b3)))
	if eo&128 != 0 {
		goto aQ
	}
	a5 = b4
	aq = eo
t:
	jx = base.B2i32(uint32(a2) < uint32(aq&-256))
	if uint32(a2) < uint32(aq&-256) {
		goto aR
	}
	a6 = a5
aS:
	if uint32(a2) < uint32(aq&-256) {
		goto aT
	}
	b7 = ap
aU:
	if a6+1 < b7 {
		S = a6
		ap = b7
		goto aO
	}
	a7 = a6
q:
	J = a7
	goto aB
u:
	eq = a4 - 1
	if eq == S {
		a7 = S
		goto q
	}
	b5 = b2 + (a3 - ek)
	b6 = eq
aV:
	er = *(*int32)(unsafe.Add(a, uint32(b5)))
	if er&128 == 0 {
		a5 = b6
		aq = er
		goto t
	}
	es = b6 - 1
	if es != S {
		b5 = b5 - 4
		b6 = es
		goto aV
	}
	a7 = S
	goto q
aQ:
	ep = b4 + 1
	if ep != ap {
		b3 = b3 + 4
		b4 = ep
		goto aP
	}
	goto u
aR:
	a6 = S
	goto aS
aT:
	b7 = a5
	goto aU
f:
	goto aN
aC:
	eu = 0
	if d4 == 0 {
		goto aW
	}
	b8 = 1280
aX:
	b9 = 0
	ca = eu
	ev = et
	x = b8
	V = b8
	cb = b9
	W = b9
	y = a2
	T = b9
aY:
	ew = 3
	ex = I + ev<<(uint(ew)%32)
	al = *(*int64)(unsafe.Add(a, uint32(ex)))
	ey = base.I32_wrap_i64(al)
	K = int32(uint32(ey)>>8) & 1048575
	switch ey&ew - 1 {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	default:
	}
	if T != 0 {
		goto v
	}
	if K != 0 {
		goto a2
	}
	fy = 1
a3:
	jY = *(*int32)(unsafe.Add(a, uint32(R)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
	be = int32(*(*int8)(unsafe.Add(a, uint32(jZ+int32(uint32(y)>>24)))))
	j0 = *(*int32)(unsafe.Add(a, uint32(t)))
	fz = j0 + J<<2
	cE = *(*int32)(unsafe.Add(a, uint32(fz+4)))
	if cE&128 != 0 {
		goto a4
	}
	bf = cE & 127
	if bf == 0 {
		cH = cE
		goto w
	}
	if y&65535 == 0 {
		goto a5
	}
	fK = 255
	fL = int32(uint32(y)>>16) & fK
	fM = int32(uint32(y)>>8)&fK + bf - 2
	cG = base.I32_div_s(fM, int32(254))
	if be != 0 {
		goto a6
	}
	fQ = fL + cG - 2
	fR = 254
	fS = base.I32_div_s(fQ, fR)
	fT = fS
	fU = (fQ-fS*fR)<<16 + 131072
a7:
	cH = y&-16777216 + fT<<24 | (fU | ((fM-cG*254)<<8 + 512))
w:
	fV = cH
a8:
	fW = 255
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = fW
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = 1095216660735
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 8589934594
	if be != 0 {
		goto a9
	}
	fX = fW
ba:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = fX
	if be != 0 {
		goto bb
	}
	fY = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fY
	j1 = Fn24451(m, q, y, fV, fy)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 != 0 {
		goto v
	}
	bq = 8712199
	goto f
aW:
	b8 = eu
	goto aX
bd:
	c1 = aP
	bp = R
	c2 = ao
	c3 = aQ
	gH = t
	c4 = aR
	gI = u
	c5 = aS
	gJ = q
	c6 = aT
	c7 = aU
	c8 = aV
	gK = I
	gL = v
	c9 = aW
	da = aX
	db = aY
	dc = aZ
	dd = a0
	de = a1
	goto aD
g:
	if al&8 != 0 {
		goto be
	}
bf:
	if K != 0 {
		ca = ay
		ev = K
		x = az
		V = aA
		cb = bm
		W = bn
		y = aB
		T = bo
		goto aY
	}
	goto bd
x:
	ay = gG
	az = gD
	aA = gE
	bm = 0
	bn = gF
	aB = y
	bo = T
	goto g
y:
	if c0 != 0 {
		goto bg
	}
	gC = 0
bh:
	gD = c0
	gE = gC
	gF = gB
	gG = 0
	goto x
z:
	cR = *(*int32)(unsafe.Add(a, uint32(v)+156))
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+160))
	if cR < j8 {
		goto bi
	}
	gz = -1
bj:
	gA = gz
bk:
	gB = 1
	c0 = gA
	goto y
aZ:
	if al&8 != 0 {
		goto bl
	}
	gB = 0
	c0 = base.I32_wrap_i64(int64(uint64(al) >> 48))
	goto y
a0:
	if al&8 != 0 {
		goto bm
	}
	gD = x
	gE = base.I32_wrap_i64(int64(uint64(al) >> 48))
	gF = W
	gG = 0
	goto x
a1:
	if ca != 3 {
		ay = ca + 1
		az = x
		aA = V
		bm = cb
		bn = W
		aB = y
		bo = T
		goto g
	}
	bq = 8712164
	goto f
bm:
	if cb&255 != 0 {
		goto bn
	}
	if K != 0 {
		goto bo
	}
	eE = 1
bp:
	if V == 0 {
		goto bq
	}
	if W|T == 0 {
		goto br
	}
	eS = 256
	if V == eS {
		cl = eS
		cm = 1280
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(t)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+16))
	eT = jF << 8 & 65280
bs:
	cl = V
	cm = eT
A:
	*(*int32)(unsafe.Add(a, uint32(u))) = 3
	h9 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = h9
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = h9
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = 270582939711
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 8589934594
	jG = Fn24451(m, u, cl, cm, eE)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		bq = 8712231
		goto f
	}
bn:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+156))
	jI = *(*int32)(unsafe.Add(a, uint32(u)+160))
	if cn < jI {
		goto bt
	}
	fa = -1
bu:
	fb = fa
bv:
	ay = 0
	az = x
	aA = fb
	bm = 1
	bn = W
	aB = y
	bo = T
	goto g
bo:
	ez = K
	ar = 0
bw:
	eA = 3
	h8 = *(*int64)(unsafe.Add(a, uint32(I+ez<<(uint(eA)%32))))
	eB = base.I32_wrap_i64(h8)
	eC = eB & eA
	if uint32(eC) < 2 {
		cd = ar
		goto B
	}
	if eC == 2 {
		goto bx
	}
	cc = ar
by:
	eD = int32(uint32(eB)>>8) & 1048575
	if eD != 0 {
		ez = eD
		ar = cc
		goto bw
	}
	cd = cc
B:
	eE = cd + 1
	goto bp
bx:
	if h8&8 == 0 {
		cd = ar
		goto B
	}
	cc = ar + 1
	goto by
bq:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	jy = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(ce)))
	jA = *(*int32)(unsafe.Add(a, uint32(ce+jz<<2)))
	cl = jy<<8&65280 - 256
	cm = jA & 16191
	goto A
br:
	if J == 0 {
		goto bz
	}
	eI = 83887360
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cf+J<<2+4)))
	eK = eJ & -129
	if uint32(eI) <= uint32(eK) {
		goto bA
	}
	eL = eK
bB:
	if eJ&128 != 0 {
		goto bC
	}
	eM = 83887360
bD:
	jD = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	eN = J
	cg = eM
	eO = cf
	ch = jD << 8 & 65280
bE:
	eP = x<<16 | V
	if uint32(cg) <= uint32(eP) {
		goto bF
	}
	eR = cg
bG:
	ck = eR & 65535
C:
	eT = ck
	goto bs
bz:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if x == 0 {
		goto bH
	}
	jB = *(*int32)(unsafe.Add(a, uint32(as)+16))
	eF = jB << 8 & 65280
	eG = as + 4
bI:
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	jC = *(*int32)(unsafe.Add(a, uint32(as+eH<<2)))
	eN = eH
	cg = jC & -129
	eO = as
	ch = eF
	goto bE
bH:
	eF = 16384
	eG = as
	goto bI
bA:
	eL = eI
	goto bB
bC:
	eM = eL
	goto bD
bF:
	ci = eN<<2 + eO + 4
bJ:
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj&128 == 0 {
		ck = ch
		goto C
	}
	if uint32(x) < uint32(int32(uint32(cj)>>16)) {
		ck = ch
		goto C
	}
	eQ = cj & -129
	if uint32(eQ) <= uint32(eP) {
		ci = ci + 4
		goto bJ
	}
	eR = eQ
	goto bG
bt:
	eU = u + cn<<4
	eV = eU + 56
	jJ = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = jJ - 1
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	co = eU + 44
	at = *(*int32)(unsafe.Add(a, uint32(co)))
	if eW == 0 {
		goto bK
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cp = a8 << 3
	cq = 32 - cp
	eX = int32(uint32(at)>>(uint(cq)%32)) & 255
	eY = u + a8<<2
	jK = *(*int32)(unsafe.Add(a, uint32(eY+24)))
	if uint32(eX) < uint32(jK) {
		goto bL
	}
	a9 = eY + 20
	ba = cq
	cr = cp
	cs = a8
	eZ = at
bM:
	e0 = 4
	jL = *(*int32)(unsafe.Add(a, uint32(a9)))
	e1 = cr - 8
	e2 = cs - 1
	if cs < e0 {
		goto bN
	}
	e3 = 0
bO:
	jM = *(*int32)(unsafe.Add(a, uint32(a9-16)))
	ct = int32(int64(int32(int64(int32(-256)<<(uint(ba)%32))|int64(e3))&eZ) | int64(jM<<(uint(ba)%32)))
	cu = ba + 8
	e4 = int32(uint32(ct)>>(uint(cu)%32)) & 255
	if uint32(jL) <= uint32(e4) {
		a9 = a9 - e0
		ba = cu
		cr = e1
		cs = e2
		eZ = ct
		goto bM
	}
	cv = cu
	e5 = e1
	e6 = e2
	e7 = e4
	e8 = ct
bP:
	if e6 < 4 {
		goto bQ
	}
	e9 = 0
bR:
	*(*int32)(unsafe.Add(a, uint32(co))) = int32(int64(int32(int64(int32(-256)<<(uint(cv)%32))|int64(e9))&e8) | int64((e7+1)<<(uint(cv)%32)))
	fa = at
	goto bu
bK:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = cn + 1
	fb = at
	goto bv
bL:
	cv = cq
	e5 = cp
	e6 = a8
	e7 = eX
	e8 = at
	goto bP
bN:
	e3 = int32(base.Ui32(int32(-1)) >> (uint(cr) % 32))
	goto bO
bQ:
	e9 = int32(base.Ui32(int32(-1)) >> (uint(e5) % 32))
	goto bR
bl:
	if W != 0 {
		goto z
	}
	if K != 0 {
		goto bS
	}
	fg = 1
bT:
	if x == 0 {
		goto bU
	}
	if T == 0 {
		goto bV
	}
	fs = 256
	if x == fs {
		cB = 1280
		cC = fs
		goto D
	}
	jS = *(*int32)(unsafe.Add(a, uint32(t)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+18)))
	bb = x
	bc = jT << 8
E:
	if bb != 1280 {
		cB = bc
		cC = bb
		goto D
	}
	jU = *(*int32)(unsafe.Add(a, uint32(t)))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+19)))
	cB = bc
	cC = jV << 8
D:
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	ib = 0
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = ib
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ib
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = 1095216660735
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 8589934594
	jW = Fn24451(m, v, cC, cB, fg)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 0 {
		goto z
	}
	bq = 8712264
	goto f
bS:
	fc = K
	au = 0
bW:
	fd = 3
	ia = *(*int64)(unsafe.Add(a, uint32(I+fc<<(uint(fd)%32))))
	fe = base.I32_wrap_i64(ia)
	switch fe & fd {
	case 0:
		cx = au
		goto F
	case 1:
		goto bX
	default:
		cw = au
	}
bY:
	ff = int32(uint32(fe)>>8) & 1048575
	if ff != 0 {
		fc = ff
		au = cw
		goto bW
	}
	cx = cw
F:
	fg = cx + 1
	goto bT
bX:
	if ia&8 == 0 {
		cx = au
		goto F
	}
	cw = au + 1
	goto bY
bU:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+18)))
	jO = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(cy+jO<<2)+2)))
	bb = jN<<8 - 256
	bc = jP
	goto E
bV:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if J == 0 {
		goto bZ
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	fi = 83887360
	cz = *(*int32)(unsafe.Add(a, uint32(av+J<<2+4)))
	if uint32(fi) <= uint32(cz) {
		goto b0
	}
	fj = cz
b1:
	if cz&128 != 0 {
		goto b2
	}
	fk = 83887360
b3:
	fl = jR << 8
	fm = J
	fn = fk
b4:
	fo = fn
	cA = fm<<2 + av + 4
b5:
	fp = int32(uint32(fo) >> 16)
	if uint32(x) < uint32(fp) {
		fr = fp
		goto b6
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cA)))
	if fq&128 != 0 {
		fo = fq
		cA = cA + 4
		goto b5
	}
	fr = fl
b6:
	bb = x
	bc = fr
	goto E
bZ:
	fh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(av+fh<<2)))
	fl = 65536
	fm = fh
	fn = jQ
	goto b4
b0:
	fj = fi
	goto b1
b2:
	fk = fj
	goto b3
v:
	cI = *(*int32)(unsafe.Add(a, uint32(q)+156))
	j3 = *(*int32)(unsafe.Add(a, uint32(q)+160))
	if cI < j3 {
		goto b7
	}
	gf = -1
b8:
	gg = gf
b9:
	gh = 0
	ay = 0
	az = 1280
	aA = 1280
	bm = gh
	bn = gh
	aB = gg
	bo = 1
	goto g
a2:
	ft = K
	bd = 0
ca:
	fu = 3
	ic = *(*int64)(unsafe.Add(a, uint32(I+ft<<(uint(fu)%32))))
	fv = base.I32_wrap_i64(ic)
	if fv&fu == 0 {
		goto cb
	}
	cD = bd
cc:
	fw = int32(uint32(fv)>>8) & 1048575
	if fw != 0 {
		ft = fw
		bd = cD
		goto ca
	}
	fx = cD
cd:
	fy = fx + 1
	goto a3
cb:
	if ic&8 == 0 {
		fx = bd
		goto cd
	}
	cD = bd + 1
	goto cc
a4:
	cF = fz + 8
ce:
	fA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if fA&128 != 0 {
		cF = cF + 4
		goto ce
	}
	cH = fA
	goto w
a5:
	fB = int32(uint32(y)>>16) & 255
	if be != 0 {
		goto cf
	}
	fF = fB + bf - 2
	fG = 254
	fH = base.I32_div_s(fF, fG)
	fI = fH
	fJ = (fF-fH*fG)<<16 + 131072
cg:
	fV = fJ | (y&-16777216 + fI<<24)
	goto a8
cf:
	fC = fB + bf - 4
	fD = 251
	fE = base.I32_div_s(fC, fD)
	fI = fE
	fJ = (fC-fE*fD)<<16 + 262144
	goto cg
a6:
	fN = fL + cG - 4
	fO = 251
	fP = base.I32_div_s(fN, fO)
	fT = fP
	fU = (fN-fP*fO)<<16 + 262144
	goto a7
a9:
	fX = 254
	goto ba
bb:
	fY = 4
	goto bc
b7:
	fZ = q + cI<<4
	f0 = fZ + 56
	j4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = j4 - 1
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1
	cJ = fZ + 44
	aw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if f1 == 0 {
		goto ch
	}
	bg = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	cK = bg << 3
	cL = 32 - cK
	f2 = int32(uint32(aw)>>(uint(cL)%32)) & 255
	f3 = q + bg<<2
	j5 = *(*int32)(unsafe.Add(a, uint32(f3+24)))
	if uint32(f2) < uint32(j5) {
		goto ci
	}
	bh = f3 + 20
	bi = cL
	cM = cK
	cN = bg
	f4 = aw
cj:
	f5 = 4
	j6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	f6 = cM - 8
	f7 = cN - 1
	if cN < f5 {
		goto ck
	}
	f8 = 0
cl:
	j7 = *(*int32)(unsafe.Add(a, uint32(bh-16)))
	cO = int32(int64(int32(int64(int32(-256)<<(uint(bi)%32))|int64(f8))&f4) | int64(j7<<(uint(bi)%32)))
	cP = bi + 8
	f9 = int32(uint32(cO)>>(uint(cP)%32)) & 255
	if uint32(j6) <= uint32(f9) {
		bh = bh - f5
		bi = cP
		cM = f6
		cN = f7
		f4 = cO
		goto cj
	}
	cQ = cP
	ga = f6
	gb = f7
	gc = f9
	gd = cO
cm:
	if gb < 4 {
		goto cn
	}
	ge = 0
co:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = int32(int64(int32(int64(int32(-256)<<(uint(cQ)%32))|int64(ge))&gd) | int64((gc+1)<<(uint(cQ)%32)))
	gf = aw
	goto b8
ch:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = cI + 1
	gg = aw
	goto b9
ci:
	cQ = cL
	ga = cK
	gb = bg
	gc = f2
	gd = aw
	goto cm
ck:
	f8 = int32(base.Ui32(int32(-1)) >> (uint(cM) % 32))
	goto cl
cn:
	ge = int32(base.Ui32(int32(-1)) >> (uint(ga) % 32))
	goto co
bi:
	gi = v + cR<<4
	gj = gi + 56
	j9 = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = j9 - 1
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	cS = gi + 44
	ax = *(*int32)(unsafe.Add(a, uint32(cS)))
	if gk == 0 {
		goto cp
	}
	bj = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	cT = bj << 3
	cU = 32 - cT
	gl = int32(uint32(ax)>>(uint(cU)%32)) & 255
	gm = v + bj<<2
	ka = *(*int32)(unsafe.Add(a, uint32(gm+24)))
	if uint32(gl) < uint32(ka) {
		goto cq
	}
	bk = gm + 20
	bl = cU
	cV = cT
	cW = bj
	gn = ax
cr:
	gp = 4
	kb = *(*int32)(unsafe.Add(a, uint32(bk)))
	gq = cV - 8
	gr = cW - 1
	if cW < gp {
		goto cs
	}
	gs = 0
ct:
	kc = *(*int32)(unsafe.Add(a, uint32(bk-16)))
	cX = int32(int64(int32(int64(int32(-256)<<(uint(bl)%32))|int64(gs))&gn) | int64(kc<<(uint(bl)%32)))
	cY = bl + 8
	gt = int32(uint32(cX)>>(uint(cY)%32)) & 255
	if uint32(kb) <= uint32(gt) {
		bk = bk - gp
		bl = cY
		cV = gq
		cW = gr
		gn = cX
		goto cr
	}
	cZ = cY
	gu = gq
	gv = gr
	gw = gt
	gx = cX
cu:
	if gv < 4 {
		goto cv
	}
	gy = 0
cw:
	*(*int32)(unsafe.Add(a, uint32(cS))) = int32(int64(int32(int64(int32(-256)<<(uint(cZ)%32))|int64(gy))&gx) | int64((gw+1)<<(uint(cZ)%32)))
	gz = ax
	goto bj
cp:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = cR + 1
	gA = ax
	goto bk
cq:
	cZ = cU
	gu = cT
	gv = bj
	gw = gl
	gx = ax
	goto cu
cs:
	gs = int32(base.Ui32(int32(-1)) >> (uint(cV) % 32))
	goto ct
cv:
	gy = int32(base.Ui32(int32(-1)) >> (uint(gu) % 32))
	goto cw
bg:
	gC = 1280
	goto bh
be:
	*(*int64)(unsafe.Add(a, uint32(ex))) = base.I64_extend_i32_u(aA|ay<<6) | (base.I64_extend_i32_u(az<<16) | base.I64_extend_i32_u(aB)<<32)
	goto bf
aE:
	kf = m.G0
	j = kf - 592
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = 23934800
	B = j + 336
	kg = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(kg)
	*(*int32)(unsafe.Add(a, uint32(B))) = 24309316
	df = *(*int32)(unsafe.Add(a, uint32(j+180)))
	if df == 0 {
		goto cx
	}
	bv = Fn26959(m, df)
	a = m.M
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if bv <= 1023 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bv
	gO = gN | -32
cz:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = df
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(gO)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bv + 1
cA:
	aC = Fn26674(m, j+184, B, g)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = Fn26714(m, B)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(j)+180))
	*(*int32)(unsafe.Add(a, uint32(j))) = kl
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	if km <= 0 {
		goto cB
	}
cC:
	le = Fn26607(m, aC)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	m.G0 = j + 592
	goto aF
cx:
	kh = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(kh)
	goto cA
cy:
	gO = gN&31 | bv<<5
	goto cz
cB:
	Fn26639(m, aC, 44032, 55203)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	gP = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+120)) = uint16(gP)
	gQ = 24309316
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = gQ
	*(*uint16)(unsafe.Add(a, uint32(j)+56)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = gQ
	c = j + 4
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = 24328680
	if aC == gR {
		goto cD
	}
	ko = Fn26614(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ko - 1
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kq = Fn26594(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kq
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4294967296
	kr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if kr < gS {
		goto G
	}
	ks = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gT = 0
	kt = Fn26616(m, ks, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kv = Fn26615(m, ku, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kv
G:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gU
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gU
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bw <= kw {
		goto cE
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gV < kx {
		goto cF
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if kC <= di {
		gX = 0
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = di + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+44))
	kF = Fn27076(m, kE, di)
	a = m.M
	dj = kF
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dj
	gX = 1
cG:
	if gX != 0 {
		goto cH
	}
cI:
	k8 = Fn26917(m, c)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	la = Fn26714(m, j+52)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = Fn26714(m, j+116)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	id = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = id
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = id
	goto G
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bw + 1
	dj = 0
	goto H
cF:
	gW = 1
	dg = gV + gW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dg
	ky = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kz = Fn26616(m, ky, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kB = Fn26615(m, kA, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kB
	dh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dh + gW
	dj = 0
	goto H
cH:
	dk = f + 200
cJ:
	gY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(gY)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+28))
	kJ = m.T0[kI].(func(*base.Module, int32, int32, int32) int32)(m, gY, kG, j+52)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	gZ = Fn24446(m, kL, j+52, dk, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = gZ
	if 31 < gZ {
		goto h
	}
	g0 = Fn26920(m, c)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < kO {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+448))
	kP = *(*int32)(unsafe.Add(a, uint32(f)+36))
	kQ = Fn24448(m, kP, j+116, g0, j+336)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if bx != kQ {
		goto I
	}
	if bx <= 0 {
		goto h
	}
	g1 = bx
	dl = dk
	dm = j + 336
cK:
	n4 = *(*int64)(unsafe.Add(a, uint32(dl)))
	n5 = *(*int64)(unsafe.Add(a, uint32(dm)))
	if n4 != n5 {
		goto I
	}
	g2 = 8
	g3 = g1 - 1
	if g3 != 0 {
		g1 = g3
		dl = dl + g2
		dm = dm + g2
		goto cK
	}
h:
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if by <= kY {
		goto cL
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g5 < kZ {
		goto cM
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if k4 <= dp {
		g7 = 0
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dp + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+44))
	k7 = Fn27076(m, k6, dp)
	a = m.M
	dq = k7
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dq
	g7 = 1
cN:
	if g7 != 0 {
		goto cJ
	}
	goto cI
I:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	kS = *(*int32)(unsafe.Add(a, uint32(g4)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+16))
	kU = m.T0[kT].(func(*base.Module, int32, int32, int32, int32) int32)(m, g4, dk, bx, g)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Fn24435(m, kW, j+116, g0, kU, g)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto h
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = by + 1
	dq = 0
	goto J
cM:
	g6 = 1
	dn = g5 + g6
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dn
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k1 = Fn26616(m, k0, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k3 = Fn26615(m, k2, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k3
	do = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = do + g6
	dq = 0
	goto J
aG:
	lj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < lj {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto e
aH:
	ln = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn24432(m, L, ln, g)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 23934876
	lp = *(*int32)(unsafe.Add(a, uint32(f)+488))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = lp
	dr = *(*int32)(unsafe.Add(a, uint32(f)+36))
	lq = m.G0
	N = lq - 272
	m.G0 = N
	lr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < lr {
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if g9 != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(g))) = 27
K:
	m.G0 = N + 272
	lA = *(*int32)(unsafe.Add(a, uint32(g)))
	if lA <= 0 {
		goto cQ
	}
	goto aI
cR:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aD + 8
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L
	lt = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(N)+264)) = lt
	*(*int32)(unsafe.Add(a, uint32(N))) = dr
	lu = *(*int32)(unsafe.Add(a, uint32(dr)+16))
	Fn27041(m, lu, 0, 16700, N)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(N)+264))
	*(*int32)(unsafe.Add(a, uint32(g))) = lw
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(L)+608)))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+608)))
	lz = lx | ly
	*(*uint8)(unsafe.Add(a, uint32(L)+608)) = uint8(lz)
	goto K
cO:
	ls = *(*int32)(unsafe.Add(a, uint32(g9)+52))
	if base.B2i32(ls == 0) == 0 {
		goto cR
	}
	goto cP
cQ:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ds != 0 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = L
	goto e
cS:
	lB = *(*int32)(unsafe.Add(a, uint32(ds)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	m.T0[lC].(func(*base.Module, int32))(m, ds)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto cT
aJ:
	O = f + 44
	lI = Fn26597(m, O, 0, 127)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = Fn26597(m, O, 192, 255)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	Fn26639(m, O, 44032, 55203)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+36))
	lN = m.G0
	b = lN - 48
	m.G0 = b
	lO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < lO {
		goto L
	}
	lP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if lP != 1 {
		dt = 0
		goto M
	}
	ha = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if ha == 0 {
		dt = 1
		goto M
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	dt = base.B2i32(lQ == 0)
M:
	if dt != 0 {
		goto L
	}
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328680
	if O == hb {
		goto cU
	}
	lR = Fn26614(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lR - 1
	lS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lT = Fn26594(m, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lT
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	lU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if lU < hc {
		goto N
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hd = 0
	lW = Fn26616(m, lV, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lY = Fn26615(m, lX, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lY
N:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = he
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bz <= lZ {
		goto cV
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hf < l1 {
		goto cW
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l6 <= dw {
		hh = 0
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+44))
	l9 = Fn27076(m, l8, dw)
	a = m.M
	dx = l9
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dx
	hh = 1
cX:
	if hh == 0 {
		goto P
	}
cY:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d < 0 {
		goto P
	}
	w = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ma != 0 {
		goto cZ
	}
	hj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if hj != 0 {
		goto c0
	}
	if 1114112 <= uint32(d) {
		goto c1
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+52))
	mt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[73])))
	if mt <= d {
		goto c2
	}
	mx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	if d&2096128 == 55296 {
		goto c3
	}
	my = *(*int32)(unsafe.Add(a, uint32(af+int32(uint32(d)>>9)&8388604)))
	hm = my + int32(uint32(d)>>5)&63
c4:
	dy = 2
	mz = *(*int32)(unsafe.Add(a, uint32(af+hm<<(uint(dy)%32)+2176)))
	mA = *(*int32)(unsafe.Add(a, uint32(mx+mz<<(uint(dy)%32)+d&31<<(uint(dy)%32))))
	aI = mA
i:
	if aI == 192 {
		goto c5
	}
c6:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bB <= mS {
		goto c7
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hr < mT {
		goto c8
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if mY <= dD {
		ht = 0
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dD + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
	m1 = Fn27076(m, m0, dD)
	a = m.M
	dE = m1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dE
	ht = 1
c9:
	if ht != 0 {
		goto cY
	}
P:
	m2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+608)) = uint8(m2)
	m3 = Fn26917(m, b)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
L:
	m.G0 = b + 48
	goto aK
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ie = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ie
	goto N
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 1
	dx = 0
	goto O
cW:
	hg = 1
	du = hf + hg
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l3 = Fn26616(m, l2, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l5 = Fn26615(m, l4, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	dv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv + hg
	dx = 0
	goto O
cZ:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(d) <= 55295 {
		goto da
	}
	if uint32(d) <= 65535 {
		goto db
	}
	if 1114112 <= uint32(d) {
		goto dc
	}
	me = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if me <= d {
		goto dd
	}
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>10)&4194302)+uint32(_consts[75]))))
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>4)&126+mg<<1))))
	aG = d&31 + mh<<2
j:
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aG<<1))))
	aI = mi
	goto i
da:
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>4)&268435454))))
	aG = d&31 + mb<<2
	goto j
db:
	if uint32(d) < 56320 {
		goto de
	}
	hi = 0
df:
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(aF+hi+int32(uint32(d)>>4)&268435454))))
	aG = d&31 + mc<<2
	goto j
de:
	hi = 640
	goto df
dc:
	md = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aG = md + 128
	goto j
dd:
	mf = *(*int32)(unsafe.Add(a, uint32(w)+36))
	aG = mf
	goto j
c0:
	if uint32(d) <= 55295 {
		goto dg
	}
	if uint32(d) <= 65535 {
		goto dh
	}
	if 1114111 < uint32(d) {
		aH = 128
		goto k
	}
	mn = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if mn <= d {
		goto di
	}
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(hl+int32(uint32(d)>>10)&4194302)+uint32(_consts[75]))))
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(hl+int32(uint32(d)>>4)&126+mp<<1))))
	aH = d&31 + mq<<2
k:
	mr = *(*int32)(unsafe.Add(a, uint32(hj+aH<<2)))
	aI = mr
	goto i
dg:
	mj = *(*int32)(unsafe.Add(a, uint32(w)))
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(mj+int32(uint32(d)>>4)&268435454))))
	aH = d&31 + mk<<2
	goto k
dh:
	ml = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(d) < 56320 {
		goto dj
	}
	hk = 0
dk:
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(ml+hk+int32(uint32(d)>>4)&268435454))))
	aH = d&31 + mm<<2
	goto k
dj:
	hk = 640
	goto dk
di:
	mo = *(*int32)(unsafe.Add(a, uint32(w)+36))
	aH = mo
	goto k
c1:
	ms = *(*int32)(unsafe.Add(a, uint32(w)+28))
	aI = ms
	goto i
c2:
	mu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	mv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[76])))
	mw = *(*int32)(unsafe.Add(a, uint32(mu+mv<<2-16)))
	aI = mw
	goto i
c3:
	hm = int32(uint32(d)>>5) + 320
	goto c4
c5:
	dz = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(dz)))
	mB = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(d) <= 55295 {
		goto dl
	}
	if uint32(d) <= 65535 {
		goto dm
	}
	if 1114111 < uint32(d) {
		aJ = 128
		goto l
	}
	mG = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if mG <= d {
		goto dn
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ag)))
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(ho+int32(uint32(d)>>10)&4194302)+uint32(_consts[75]))))
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(ho+int32(uint32(d)>>4)&126+mI<<1))))
	aJ = d&31 + mJ<<2
l:
	bA = *(*int32)(unsafe.Add(a, uint32(mB+aJ<<2)))
	hp = 192
	if bA&hp != hp {
		goto do
	}
	switch bA&15 - 10 {
	case 0:
		goto dp
	case 1:
		goto dq
	default:
	case 3:
		hq = -1
		goto dr
	}
do:
	hq = bA
dr:
	dA = hq
R:
	mO = Fn24436(m, aE, d, dA, 1, g)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	Fn27044(m, mQ, d, mO, g)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto c6
dl:
	mC = *(*int32)(unsafe.Add(a, uint32(ag)))
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(mC+int32(uint32(d)>>4)&268435454))))
	aJ = d&31 + mD<<2
	goto l
dm:
	mE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(d) < 56320 {
		goto ds
	}
	hn = 0
dt:
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(mE+hn+int32(uint32(d)>>4)&268435454))))
	aJ = d&31 + mF<<2
	goto l
ds:
	hn = 640
	goto dt
dn:
	mH = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	aJ = mH
	goto l
dq:
	mM = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	dA = mN
	goto R
dp:
	mK = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(mK+int32(uint32(bA)>>11)&2097148)))
	dA = mL
	goto R
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB + 1
	dE = 0
	goto Q
c8:
	hs = 1
	dB = hr + hs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dB
	mU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mV = Fn26616(m, mU, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mX = Fn26615(m, mW, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mX
	dC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dC + hs
	dE = 0
	goto Q
aL:
	m9 = 1
	*(*uint8)(unsafe.Add(a, uint32(dF)+610)) = uint8(m9)
	goto aM
aq:
	if r == 0 {
		goto b
	}
	ny = *(*int32)(unsafe.Add(a, uint32(r)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	m.T0[nz].(func(*base.Module, int32))(m, r)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto b
ar:
	Fn26019(m, r)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 7
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	Fn26019(m, r)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27293(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, ds, e, dt, du, aI, ab, dv, dw, dx, A, bi, bj, bk, aJ, dy int32
	var bl, dz, dA, dB, dC, n, dD, bm, dE, dF, g, ac, bn, dG, an, aK int32
	var aL, dH, bo, bp, aM, dI, ao, aN, dJ, aO, dK, dL, dM, dN, bq, dO int32
	var dP, br, bs, dQ, ad, bt, aP, bu, bv, bw, bx, by, bz, aQ, bA, bB int32
	var aR, aS, bC, bD, bE, bF, aT, aU, dR, dS, bG, v, ae, af, dT, B int32
	var bH, bI, ap, aq, ar, dU, dV, dW, dX, dY, bJ, dZ, d0, aV, bK, d1 int32
	var I, d2, as, at, au, bL, d3, bM, av, d4, d5, d6, d7, bN, d8, d9 int32
	var aW, aX, bO, bP, aY, aw, aZ, ag, bQ, ea, eb, bR, ec, ed, bS, ee int32
	var ah, ax, ef, eg, eh, ei, ej, ek, a0, el, bT, em, en, eo, bU, bV int32
	var ep, eq, er, l, ay, a1, J, bW, w, o, bX, bY, bZ, es, b0, b1 int32
	var b2, et, eu, ev, ew, az, aA, b3, ai, ex, a2, ey, ez, eA, x, b4 int32
	var b5, b6, a3, eB, b7, b8, a4, b, b9, r, s, u, ca, d, a5, c int32
	var K, cb, a6, cc, cd, aj, eC, L, aB, eD, eE, eF, eG, ce, eH, eI int32
	var eJ, cf, cg, eK, eL, eM, ch, ci, eN, cj, j, eO, ck, eP, N, cl int32
	var aC, eQ, eR, eS, eT, cm, eU, eV, aD, aE, cn, ak, co, a7, cp, a8 int32
	var cq, a9, cr, cs, ct, al, cu, ba, cv, cw, cx, am, cy, bb, cz, cA int32
	var cB, C, h, eW, cC, eX, cD, cE, eY, cF, eZ, cG, cH, e0, cI, e1 int32
	var cJ, cK, e2, cL, e3, cM, cN, e4, cO, k, cP, q, e5, e6, cQ, cR int32
	var e7, e8, e9, bc, bd, fa, fb, fc, fd, cS, be, cT, D, O, fe, ff int32
	var fg, fh, cU, fi, fj, P, fk, fl, fm, fn, cV, fo, fp, cW, cX, fq int32
	var cY, cZ, fr, fs, c0, c1, ft, c2, Q, fu, fv, fw, fx, c3, fy, fz int32
	var R, fA, fB, fC, fD, fE, c4, fF, fG, S, fH, fI, fJ, fK, fL, c5 int32
	var fM, fN, T, fO, fP, fQ, fR, fS, c6, fT, fU, U, fV, fW, fX, fY int32
	var fZ, c7, f0, f1, V, f2, f3, f4, f5, f6, c8, f7, f8, f9, c9, da int32
	var ga, db, gb, gc, dc, dd, gd, de, W, ge, df, dg, gf, dh, y, E int32
	var bf, gg, di, gh, X, dj, aF, gi, gj, gk, gl, dk, gm, gn, dl, gp int32
	var dm, gq, Y, dn, aG, gr, gs, gt, gu, do, gv, gw, f, dp, dq, gx int32
	var gy, gz, Z, aH, gA, gB, gC, gD, dr, gE, gF, bg, gG, gH, gI, gJ int32
	var aa, F, i int32
	var G, p, z, bh, H int64
	t = 0
	ds = m.G0
	e = ds - 80
	m.G0 = e
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = 16
	if l0 == 25711388 {
		i = aI
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ab == 25711456 {
		i = aI
		goto c
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dv == 0 {
		goto L
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if dx == 1 {
		goto M
	}
	n = ab
N:
	dD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dD == 0 {
		i = aI
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dE != 1 {
		l = bm
		ay = n
		a1 = t
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dF == 0 {
		goto O
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = G
	g = n + 4
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch bn - 34 {
	case 0:
		goto P
	default:
	case 11:
		goto Q
	}
	if 9 < uint32((bn-48)&255) {
		I = 0
		goto g
	}
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ad == 0 {
		aT = t
		aU = t
		goto w
	}
	bt = 0
	if ad != 1 {
		goto R
	}
	bC = bt
	bD = t
	bE = t
S:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bC+ac))))
	aT = base.B2i32(bF&223 == 69) | bD
	aU = base.B2i32(bF == 46) | bE
w:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dR == 0 {
		goto T
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ad-1))))
	bG = dS
	v = 0
	ae = aT
	af = aU
U:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(dT+v))))
	if uint32(B-48) < 10 {
		goto V
	}
	switch B - 43 {
	case 0, 2:
		goto W
	case 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		I = v
		goto g
	case 3:
		goto X
	case 26:
		goto Y
	default:
	}
	if B != 101 {
		I = v
		goto g
	}
Y:
	bH = 1
	if ae&bH != 0 {
		I = v
		goto g
	}
	ap = B
	aq = bH
	ar = af
p:
	dU = base.I32_extend8_s(ap)
	dV = Fn27257(m, g, 1)
	a = m.M
	if dV != 0 {
		goto Z
	}
aa:
	aV = v + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aV) < uint32(bK) {
		bG = B
		v = aV
		ae = aq
		af = ar
		goto U
	}
	as = aV
	at = bK
ab:
	if uint32(as) < uint32(at) {
		goto ac
	}
	bO = as
	bP = at
ad:
	aY = bO
	aw = bP
	aZ = 0
ae:
	if aY != aw {
		goto af
	}
	ag = aw
	bQ = aZ
ag:
	if bQ != 0 {
		goto ah
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+1)))
	if eb&1 != 0 {
		ah = ag
		ax = ag
		goto j
	}
	i = 1
c:
	m.G0 = e + 80
	return i
k:
	i = 0
	goto c
o:
	J = dt + du
	if uint32(l) < uint32(J) {
		goto ai
	}
	b1 = l
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if et != b2 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+1)))
	if ev == 1 {
		goto k
	}
	i = b2
	goto c
L:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = dw
	ay = ab
	a1 = t
	goto o
M:
	A = ab + 4
	if A != 0 {
		goto ak
	}
x:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(dA)+2)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = dC
	goto N
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if bi != 24332176 {
		goto al
	}
	bk = 256
	aJ = Fn28044(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ == 0 {
		goto am
	}
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dy)
	bl = bk
an:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bl
	goto x
al:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bj
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bj)
	goto x
am:
	*(*int32)(unsafe.Add(a, uint32(A))) = 24332176
	bl = 0
	goto an
O:
	l = bm
	ay = n
	a1 = 1
	goto o
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax - ah
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef + ah
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ei
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = ek
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a0
	el = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = el
	bT = Fn27293(m, e+12)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = eo
	bU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bV
	if bT != 0 {
		i = bT
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ep != bV-bU {
		goto ao
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(eq)+2)) = uint8(er)
	goto k
q:
	bR = 1
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+1)))
	if ed != bR {
		i = bR
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS
	ee = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bS + ee
	i = 15
	goto c
af:
	if aZ != 0 {
		ah = aY
		ax = aw
		goto j
	}
	goto q
g:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = I
	at = d2
	goto ab
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = ao + 1
	ax = d1
	goto j
P:
	dG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = dG - 1
	if an <= 0 {
		goto aq
	}
	aK = an + ac
	aL = 0
ar:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dH != 92 {
		aM = aL
		goto y
	}
	bo = 1
	bp = aL + bo
	if an != bp {
		aK = aK - bo
		aL = bp
		goto ar
	}
	aM = an
y:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dI == 0 {
		goto q
	}
	ao = 0
	aN = aM
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(dJ+ao))))
	dK = Fn27257(m, g, 1)
	a = m.M
	if dK != 0 {
		goto at
	}
au:
	if base.B2i32(aN&1 == 0)&base.B2i32(aO == 34) != 0 {
		goto ap
	}
	if aO == 92 {
		goto av
	}
	br = 0
aw:
	bs = ao + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bs) < uint32(dQ) {
		ao = bs
		aN = br
		goto as
	}
	goto q
aq:
	aM = 0
	goto y
at:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(dL+dM))) = uint8(aO)
	dN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = dN + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bq
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(dO+bq))) = uint8(dP)
	goto au
av:
	br = aN + 1
	goto aw
R:
	aP = bt
	bu = t
	bv = t
ax:
	bw = aP + ac
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+1))))
	by = 46
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	aQ = base.B2i32(bx == by) | base.B2i32(bz == by) | bv
	bA = 223
	bB = 69
	aR = base.B2i32(bx&bA == bB) | base.B2i32(bz&bA == bB) | bu
	aS = aP + 2
	if ad&-2 != aS {
		aP = aS
		bu = aR
		bv = aQ
		goto ax
	}
	if ad&1 == 0 {
		aT = aR
		aU = aQ
		goto w
	}
	bC = aS
	bD = aR
	bE = aQ
	goto S
T:
	ag = 0
	bQ = t
	goto ag
V:
	ap = B
	aq = ae
	ar = af
	goto p
X:
	bI = 1
	if (ae|af)&bI != 0 {
		I = v
		goto g
	}
	ap = 46
	aq = 0
	ar = bI
	goto p
W:
	if bG&223 == 69 {
		ap = B
		aq = ae
		ar = af
		goto p
	}
	I = v
	goto g
Z:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(dW+dX))) = uint8(dU)
	dY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bJ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bJ
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+bJ))) = uint8(d0)
	goto aa
ac:
	au = as
	bL = at
ay:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d3+au))))
	av = base.I32_extend8_s(bM)
	if uint32((bM&223-65)&255) < 26 {
		goto l
	}
	if av < 0 {
		goto l
	}
	if av == 95 {
		goto l
	}
	if 246 <= uint32((av-58)&255) {
		goto l
	}
	aY = au
	aw = bL
	aZ = 1
	goto ae
az:
	bO = aW
	bP = aX
	goto ad
l:
	d4 = Fn27257(m, g, 1)
	a = m.M
	if d4 != 0 {
		goto aA
	}
aB:
	aW = au + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aW) < uint32(aX) {
		au = aW
		bL = aX
		goto ay
	}
	goto az
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*uint8)(unsafe.Add(a, uint32(d5+d6))) = uint8(av)
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bN
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d8+bN))) = uint8(d9)
	goto aB
ah:
	ah = ag
	ax = ag
	goto j
d:
	return 0
ao:
	i = 15
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch ew - 34 {
	case 0:
		goto aC
	default:
	case 10:
		goto aD
	case 11:
		goto aE
	case 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto aF
	case 24:
		goto aG
	case 57:
		goto aH
	case 59:
		goto aI
	case 89:
		aa = 3
		goto h
	case 91:
		goto aJ
	}
	if uint32(o) < uint32(J) {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + l + 1
	i = 15
	goto c
ai:
	bW = J - l
	w = 0
aM:
	o = w + l
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bY = bX - 9
	if 23 < uint32(bY) {
		goto z
	}
	if int32(1)<<(uint(bY)%32)&8388627 == 0 {
		goto z
	}
	if bX == 10 {
		goto aN
	}
aO:
	b0 = w + 1
	if bW != b0 {
		w = b0
		goto aM
	}
	b1 = J
	goto aj
aN:
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + bZ
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = es + bZ
	goto aO
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + l + 1
	F = aa
	goto e
aJ:
	aa = 4
	goto h
aP:
	if a1 == 0 {
		goto r
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if gx != 0 {
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai != gy+gz {
		goto r
	}
	Z = ay + 4
	aH = bW - w
	gA = Fn27257(m, Z, aH)
	a = m.M
	if gA != 0 {
		goto aQ
	}
aR:
	i = 1
	goto c
aF:
	dq = Fn27291(m, l0, o)
	a = m.M
	if dq != 0 {
		i = dq
		goto c
	}
	F = 2
	goto e
aE:
	dp = Fn27291(m, l0, w+l+1)
	a = m.M
	if dp != 0 {
		i = dp
		goto c
	}
	F = 2
	goto e
aC:
	ex = m.G0
	a2 = ex - 16
	m.G0 = a2
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eA == 1 {
		goto aS
	}
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = b8 + 1
	b = ey + ez
	if uint32(b) <= uint32(a4) {
		dl = a4
		goto A
	}
	b9 = b - 8
	r = b8
	s = -1
	u = a4
aU:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ca != 92 {
		goto aV
	}
	j = r + 2
	if uint32(b) <= uint32(j) {
		goto aW
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aD == 117 {
		goto aX
	}
	cZ = base.I32_extend8_s(aD)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fr == 1 {
		goto aY
	}
	gb = Fn28008(m, 8448910, cZ, 9)
	a = m.M
	if gb != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = b - j
	dd = Fn27355(m, gc, j, dc)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto d
	}
	if dc < dd {
		goto a0
	}
	de = j + dd
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = de
	f = 4
b:
	m.G0 = a2 + 16
	if f != 0 {
		i = f
		goto c
	}
	F = 1
	goto e
aG:
	aa = 8
	goto h
aD:
	aa = 7
	goto h
aI:
	aa = 6
	goto h
aH:
	aa = 5
	goto h
aK:
	az = o
a2:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if uint32((aA-48)&255) < 10 {
		goto s
	}
	if uint32((aA&-33-65)&255) < 26 {
		goto s
	}
	if aA == 95 {
		goto s
	}
	if 0 <= aA {
		ai = az
		goto a3
	}
s:
	b3 = az + 1
	if uint32(b3) < uint32(J) {
		az = b3
		goto a2
	}
	ai = J
a3:
	if o != ai {
		goto aP
	}
	goto aL
aS:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x == 0 {
		goto a4
	}
	if x != 0 {
		goto a5
	}
B:
	goto aT
a4:
	f = 16
	goto b
a5:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if b4 != 24332176 {
		goto a6
	}
	b6 = 256
	a3 = Fn28044(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 == 0 {
		goto a7
	}
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(eB)
	b7 = b6
a8:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b7
	goto B
a6:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b5
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(b5)
	goto B
a7:
	*(*int32)(unsafe.Add(a, uint32(x))) = 24332176
	b7 = 0
	goto a8
A:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gp != 1 {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if gq != 0 {
		goto C
	}
	Y = dm + 4
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = b - dn
	gr = Fn27257(m, Y, aG)
	a = m.M
	if gr != 0 {
		goto a9
	}
ba:
	f = 1
	goto b
bb:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if gg != 1 {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	if gh != 0 {
		goto D
	}
	X = di + 4
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = b - dj
	gi = Fn27257(m, X, aF)
	a = m.M
	if gi != 0 {
		goto bc
	}
bd:
	f = 1
	goto b
m:
	goto bb
f:
	bf = y + 1
	if uint32(bf) < uint32(b) {
		r = y
		s = E
		u = bf
		goto aU
	}
	dl = bf
	goto A
aV:
	if ca != 34 {
		goto be
	}
	if s != -1 {
		goto bf
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eJ == 1 {
		goto bg
	}
bh:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 2
	f = 0
	goto b
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ch = b - u
	ci = Fn27355(m, eM, u, ch)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto d
	}
	if ch < ci {
		goto bj
	}
	cj = u + ci
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cj
	f = 22
	goto b
be:
	if s != -1 {
		goto bi
	}
	if uint32(b9) <= uint32(u) {
		c = u
		goto a
	}
	d = u
bl:
	p = *(*int64)(unsafe.Add(a, uint32(d)))
	z = p ^ 6655295901103053916
	if 0 <= p {
		goto bm
	}
	if z&71776119061217280 == 0 {
		c = d
		goto a
	}
	if z&280375465082880 == 0 {
		c = d
		goto a
	}
	if z&1095216660480 == 0 {
		c = d
		goto a
	}
	if z&4278190080 == 0 {
		c = d
		goto a
	}
	if z&16711680 == 0 {
		c = d
		goto a
	}
	if z&255 == 0 {
		c = d
		goto a
	}
	if z&65280 == 0 {
		c = d
		goto a
	}
	H = p ^ 2459565876494606882
	if H&71776119061217280 == 0 {
		c = d
		goto a
	}
	if H&280375465082880 == 0 {
		c = d
		goto a
	}
	if H&1095216660480 == 0 {
		c = d
		goto a
	}
	if H&4278190080 == 0 {
		c = d
		goto a
	}
	if H&16711680 == 0 {
		c = d
		goto a
	}
	if H&255 == 0 {
		c = d
		goto a
	}
	if H&65280 == 0 {
		c = d
		goto a
	}
	if p&63050394783186944 == 0 {
		c = d
		goto a
	}
	if p&246290604621824 == 0 {
		c = d
		goto a
	}
	if p&962072674304 == 0 {
		c = d
		goto a
	}
	if p&3758096384 == 0 {
		c = d
		goto a
	}
	if p&14680064 == 0 {
		c = d
		goto a
	}
	if p&224 == 0 {
		c = d
		goto a
	}
	if p&57344 == 0 {
		c = d
		goto a
	}
bn:
	a5 = d + 8
	if uint32(a5) < uint32(b9) {
		d = a5
		goto bl
	}
	c = a5
a:
	if uint32(b) <= uint32(c) {
		aj = c
		goto t
	}
	K = c
	cb = b - c
bo:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a6 == 34 {
		aj = K
		goto t
	}
	if a6 == 92 {
		aj = K
		goto t
	}
	if uint32(a6) <= 31 {
		goto bp
	}
	cc = 1
	cd = cb - cc
	if cd != 0 {
		K = K + cc
		cb = cd
		goto bo
	}
	aj = b
t:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eC == 1 {
		goto bq
	}
br:
	y = aj - 1
	E = -1
	goto f
bm:
	bh = p&36170086419038336 ^ -9187201950435737472
	if bh&(z-72340172838076673) != 0 {
		c = d
		goto a
	}
	if bh&(p^2459565876494606882-72340172838076673) != 0 {
		c = d
		goto a
	}
	if bh&(p-2314885530818453536) == 0 {
		goto bn
	}
	c = d
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	f = 5
	goto b
bq:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aB = aj - u
	eD = Fn27257(m, L, aB)
	a = m.M
	if eD != 0 {
		goto bs
	}
bt:
	goto br
bs:
	if aB != 0 {
		goto bu
	}
bv:
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ce = eG + aB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ce
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(eH+ce))) = uint8(eI)
	goto bt
bu:
	eE = *(*int32)(unsafe.Add(a, uint32(L)))
	eF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	base.MemoryCopy(m, eE+eF, u, aB)
	goto bv
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 2
	f = 22
	goto b
bg:
	cf = 16
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if cg == 0 {
		f = cf
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if eK == 0 {
		f = cf
		goto b
	}
	goto bh
bj:
	cj = b
	goto bk
aW:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if eO != 1 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+1)))
	if eP != 0 {
		goto E
	}
	N = ck + 4
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = b - cl
	eQ = Fn27257(m, N, aC)
	a = m.M
	if eQ != 0 {
		goto bw
	}
bx:
	f = 1
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	f = 15
	goto b
bw:
	if aC != 0 {
		goto by
	}
bz:
	eT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cm = eT + aC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cm
	eU = *(*int32)(unsafe.Add(a, uint32(N)))
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(eU+cm))) = uint8(eV)
	goto bx
by:
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	base.MemoryCopy(m, eR+eS, cl, aC)
	goto bz
i:
	y = j
	E = -1
	goto f
n:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	df = b - W
	dg = Fn27355(m, ge, W, df)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto d
	}
	if df < dg {
		goto bA
	}
	dh = W + dg
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dh
	f = 18
	goto b
aX:
	aE = b - 2 - r
	if aE == 1 {
		goto m
	}
	cn = r + 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	co = ak - 48
	if uint32(co&255) < 10 {
		a7 = co
		goto F
	}
	if uint32((ak-97)&255) <= 5 {
		goto bC
	}
	if 5 < uint32((ak-65)&255) {
		W = cn
		goto n
	}
	a7 = ak - 55
F:
	if aE == 2 {
		goto m
	}
	cp = 255
	a8 = a7 & cp
	cq = r + 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cr = (a9 - 48) & cp
	if 10 <= uint32(cr) {
		goto bD
	}
	al = a8<<4 | cr
G:
	if aE == 3 {
		goto m
	}
	cu = r + 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = (ba - 48) & 255
	if 10 <= uint32(cv) {
		goto bE
	}
	am = al<<4 | cv
H:
	if aE == 4 {
		goto m
	}
	cy = r + 6
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	cz = (bb - 48) & 255
	if 10 <= uint32(cz) {
		goto bF
	}
	C = am<<4 | cz
I:
	h = r + 6
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eW != 1 {
		y = h
		E = s
		goto f
	}
	cC = C & 67107840
	if cC != 56320 {
		goto bG
	}
	if s != -1 {
		goto bH
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cG = b - h
	cH = Fn27355(m, eZ, h, cG)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto d
	}
	if cG < cH {
		goto bI
	}
	cI = h + cH
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cI
	f = 22
	goto b
bC:
	a7 = ak - 87
	goto F
bD:
	cs = (a9 - 97) & 255
	if !(6 <= uint32(cs)) {
		al = cs + a8<<4 + 10
		goto G
	}
	ct = (a9 - 65) & 255
	if 5 < uint32(ct) {
		W = cq
		goto n
	}
	al = ct + a8<<4 + 10
	goto G
bE:
	cw = (ba - 97) & 255
	if !(6 <= uint32(cw)) {
		am = cw + al<<4 + 10
		goto H
	}
	cx = (ba - 65) & 255
	if 5 < uint32(cx) {
		W = cu
		goto n
	}
	am = cx + al<<4 + 10
	goto H
bF:
	cA = (bb - 97) & 255
	if !(6 <= uint32(cA)) {
		C = cA + am<<4 + 10
		goto I
	}
	cB = (bb - 65) & 255
	if 5 < uint32(cB) {
		W = cy
		goto n
	}
	C = cB + am<<4 + 10
	goto I
J:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cP == 6 {
		goto bK
	}
	if uint32(k) <= 127 {
		goto bL
	}
	cW = b - h
	cX = Fn27355(m, cP, h, cW)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto d
	}
	if cW < cX {
		goto bM
	}
	cY = h + cX
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	f = 19
	goto b
bH:
	k = s<<10&1047552 | C&1023 + 65536
	goto J
bO:
	if s != -1 {
		goto bP
	}
	if C != 0 {
		k = C
		goto J
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cM = b - h
	cN = Fn27355(m, e3, h, cM)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto d
	}
	if cM < cN {
		goto bQ
	}
	cO = h + cN
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cO
	f = 17
	goto b
bG:
	if cC != 55296 {
		goto bO
	}
	if s == -1 {
		goto bS
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = b - h
	cE = Fn27355(m, eX, h, cD)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto d
	}
	if cD < cE {
		goto bT
	}
	cF = h + cE
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cF
	f = 21
	goto b
bS:
	y = h
	E = C
	goto f
bT:
	cF = b
	goto bU
bI:
	cI = b
	goto bJ
bP:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = b - h
	cK = Fn27355(m, e1, h, cJ)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto d
	}
	if cJ < cK {
		goto bV
	}
	cL = h + cK
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cL
	f = 22
	goto b
bV:
	cL = b
	goto bW
bQ:
	cO = b
	goto bR
bK:
	q = a2 + 11
	if uint32(k) <= 127 {
		goto bX
	}
	if uint32(k) <= 2047 {
		goto bY
	}
	if uint32(k) <= 65535 {
		goto bZ
	}
	bc = 63
	bd = 128
	fa = k&bc | bd
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(fa)
	fb = int32(uint32(k)>>6)&bc | bd
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(fb)
	fc = int32(uint32(k)>>12)&bc | bd
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(fc)
	fd = int32(uint32(k)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(fd)
u:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 0 <= cS {
		goto b0
	}
	be = cS & 255
	if be&224 == 192 {
		goto b1
	}
	if be&240 == 224 {
		goto b2
	}
	if be&248 == 240 {
		goto b3
	}
	cT = 1
b4:
	D = cT
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fe = Fn27257(m, O, D)
	a = m.M
	if fe != 0 {
		goto b5
	}
b6:
	y = h
	E = -1
	goto f
bX:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(k)
	goto u
bY:
	e5 = k&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(e5)
	e6 = int32(uint32(k)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(e6)
	goto u
bZ:
	cQ = 63
	cR = 128
	e7 = k&cQ | cR
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(e7)
	e8 = int32(uint32(k)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(e8)
	e9 = int32(uint32(k)>>6)&cQ | cR
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(e9)
	goto u
b0:
	D = 1
	goto v
b1:
	D = 2
	goto v
b2:
	D = 3
	goto v
b3:
	cT = 4
	goto b4
b5:
	if D != 0 {
		goto b7
	}
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cU = fh + D
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cU
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(fi+cU))) = uint8(fj)
	goto b6
b7:
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	fg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	base.MemoryCopy(m, ff+fg, q, D)
	goto b8
bL:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fk = Fn27257(m, P, 1)
	a = m.M
	if fk != 0 {
		goto b9
	}
ca:
	y = h
	E = -1
	goto f
b9:
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*uint8)(unsafe.Add(a, uint32(fl+fm))) = uint8(k)
	fn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cV = fn + 1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cV
	fo = *(*int32)(unsafe.Add(a, uint32(P)))
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(fo+cV))) = uint8(fp)
	goto ca
bM:
	cY = b
	goto bN
aY:
	if s != -1 {
		goto cb
	}
	switch aD - 47 {
	case 0, 45:
		goto cc
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 52, 53, 54, 56, 57, 58, 59, 60, 61, 62, 64, 65, 66, 68:
		goto K
	case 51:
		goto cd
	case 55:
		goto ce
	case 63:
		goto cf
	case 67:
		goto cg
	case 69:
		goto ch
	default:
	}
	if aD != 34 {
		goto K
	}
cc:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fu = Fn27257(m, Q, 1)
	a = m.M
	if fu != 0 {
		goto ci
	}
cj:
	goto i
cb:
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = b - j
	c1 = Fn27355(m, fs, j, c0)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto d
	}
	if c0 < c1 {
		goto ck
	}
	c2 = j + c1
cl:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c2
	f = 22
	goto b
ck:
	c2 = b
	goto cl
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c9 = b - j
	da = Fn27355(m, f9, j, c9)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto d
	}
	if c9 < da {
		goto cm
	}
	db = j + da
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = db
	f = 4
	goto b
ch:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f2 = 9
	f3 = Fn27257(m, V, 1)
	a = m.M
	if f3 != 0 {
		goto co
	}
cp:
	goto i
cg:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fV = 13
	fW = Fn27257(m, U, 1)
	a = m.M
	if fW != 0 {
		goto cq
	}
cr:
	goto i
cf:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fO = 10
	fP = Fn27257(m, T, 1)
	a = m.M
	if fP != 0 {
		goto cs
	}
ct:
	goto i
ce:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fH = 12
	fI = Fn27257(m, S, 1)
	a = m.M
	if fI != 0 {
		goto cu
	}
cv:
	goto i
cd:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fA = 8
	fB = Fn27257(m, R, 1)
	a = m.M
	if fB != 0 {
		goto cw
	}
cx:
	goto i
ci:
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*uint8)(unsafe.Add(a, uint32(fv+fw))) = uint8(cZ)
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c3 = fx + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c3
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(fy+c3))) = uint8(fz)
	goto cj
cw:
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	fD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*uint8)(unsafe.Add(a, uint32(fC+fD))) = uint8(fA)
	fE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c4 = fE + 1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c4
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(fF+c4))) = uint8(fG)
	goto cx
cu:
	fJ = *(*int32)(unsafe.Add(a, uint32(S)))
	fK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*uint8)(unsafe.Add(a, uint32(fJ+fK))) = uint8(fH)
	fL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c5 = fL + 1
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c5
	fM = *(*int32)(unsafe.Add(a, uint32(S)))
	fN = 0
	*(*uint8)(unsafe.Add(a, uint32(fM+c5))) = uint8(fN)
	goto cv
cs:
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	fR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*uint8)(unsafe.Add(a, uint32(fQ+fR))) = uint8(fO)
	fS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c6 = fS + 1
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c6
	fT = *(*int32)(unsafe.Add(a, uint32(T)))
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(fT+c6))) = uint8(fU)
	goto ct
cq:
	fX = *(*int32)(unsafe.Add(a, uint32(U)))
	fY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*uint8)(unsafe.Add(a, uint32(fX+fY))) = uint8(fV)
	fZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c7 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c7
	f0 = *(*int32)(unsafe.Add(a, uint32(U)))
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f0+c7))) = uint8(f1)
	goto cr
co:
	f4 = *(*int32)(unsafe.Add(a, uint32(V)))
	f5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*uint8)(unsafe.Add(a, uint32(f4+f5))) = uint8(f2)
	f6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c8 = f6 + 1
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c8
	f7 = *(*int32)(unsafe.Add(a, uint32(V)))
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(f7+c8))) = uint8(f8)
	goto cp
cm:
	db = b
	goto cn
aZ:
	y = j
	E = s
	goto f
a0:
	de = b
	goto a1
bA:
	dh = b
	goto bB
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	f = 15
	goto b
bc:
	if aF != 0 {
		goto cy
	}
cz:
	gl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dk = gl + aF
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dk
	gm = *(*int32)(unsafe.Add(a, uint32(X)))
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(gm+dk))) = uint8(gn)
	goto bd
cy:
	gj = *(*int32)(unsafe.Add(a, uint32(X)))
	gk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	base.MemoryCopy(m, gj+gk, dj, aF)
	goto cz
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dl
	f = 15
	goto b
a9:
	if aG != 0 {
		goto cA
	}
cB:
	gu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	do = gu + aG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = do
	gv = *(*int32)(unsafe.Add(a, uint32(Y)))
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(gv+do))) = uint8(gw)
	goto ba
cA:
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	gt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryCopy(m, gs+gt, dn, aG)
	goto cB
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	bg = 15
	switch ai - l - w - 4 {
	case 0:
		goto cC
	case 1:
		goto cD
	default:
		i = bg
		goto c
	}
aQ:
	if aH != 0 {
		goto cE
	}
cF:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dr = gD + aH
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dr
	gE = *(*int32)(unsafe.Add(a, uint32(Z)))
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(gE+dr))) = uint8(gF)
	goto aR
cE:
	gB = *(*int32)(unsafe.Add(a, uint32(Z)))
	gC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	base.MemoryCopy(m, gB+gC, o, aH)
	goto cF
cD:
	gI = *(*int32)(unsafe.Add(a, uint32(o)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if gI^1936482662|(gJ^101) != 0 {
		i = bg
		goto c
	}
	F = 10
	goto e
cC:
	gG = *(*int32)(unsafe.Add(a, uint32(o)))
	if gG == 1702195828 {
		goto cG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)))
	if gH != 1819047278 {
		i = bg
		goto c
	}
	F = 11
	goto e
cG:
	F = 9
	goto e
}
