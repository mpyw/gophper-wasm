//go:build !arm64 && !amd64

package p50

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p49"
	"unsafe"
)

func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if da == 25491440 {
		goto A
	}
	dn = Fn9248(m, l1, 0, 2)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(bj)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dp
	bk = 0
	dq = Fn9248(m, bj, bk, bk)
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
	dt = Fn9494(m, ds)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dt
	dv = *(*int32)(unsafe.Add(a, _consts[1]))
	dw = Fn9494(m, dv)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = dw
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	dz = Fn9494(m, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dz
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	dC = Fn9494(m, dB)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = dC
	dE = *(*int32)(unsafe.Add(a, _consts[4]))
	dF = Fn9494(m, dE)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = dF
	dH = *(*int32)(unsafe.Add(a, _consts[5]))
	dI = Fn9494(m, dH)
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
	dM = Fn9248(m, dL, bn, bn)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = Fn9235(m, bo, b+256, 2)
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
	u = Fn9241(m, dT)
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
	Fn1686(m, 8694742, l0, 8, 8660981, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)+104))
	az = Fn9241(m, bv)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if az == -1 {
		goto O
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = Fn9241(m, d2)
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
	bx = Fn9490(m, d8, aB, 12, 0)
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
	g = Fn9488(m, v, bz, aC)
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
	aE = Fn9235(m, ec, N+w, f-N)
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
	Fn1686(m, bc, l0, 2, 8833191, bc)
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
	c8 = Fn9248(m, l1, be, be)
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
	db = Fn12064(m, bf, b+112)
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
	Fn1686(m, av, l0, 2, 8833120, av)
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
	de = Fn27955(m, bg)
	a = m.M
	bh = 0
	C = Fn7854(m, bg, de, bh, bh)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dh = Fn9495(m, C+16, dg)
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
	Fn9438(m, C)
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
	Fn1686(m, 0, l0, 2, 9227966, b)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	c = e
	goto b
C:
	bp = 1
	bq = Fn9235(m, bo, b+256|bp, bp)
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
	bS = Fn9235(m, eN, ac+(b+256|2), 6-ac)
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
	eV = Fn1694(m, l0, int32(uint32((aN^base.I32_rotr(aN, int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(aN, ad), 3)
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
	Fn1686(m, aO, l0, 2, 8833227, aO)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	c = aO
	goto b
Z:
	bR = 0
	Fn1686(m, bR, l0, 2, 9287821, bR)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8903269
	Fn1686(m, 0, l0, 2, 8580213, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8903269
	Fn1686(m, 0, l0, 2, 8580213, b+32)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8903269
	Fn1686(m, 0, l0, 2, 8580213, b+48)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8903269
	Fn1686(m, 0, l0, 2, 8580213, b - -64)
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
	Fn1686(m, 0, l0, 2, 9227840, b+96)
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
	bM = Fn27941(m, w, 0, f)
	a = m.M
	if bM != 0 {
		goto aj
	}
	x = f
ak:
	if x == 0 {
		goto e
	}
	Fn1689(m, l0, 11, 8400804, -1, 2, x, w, x)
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
	bP = Fn27941(m, aK, 0, bO)
	a = m.M
	if bP != 0 {
		goto al
	}
	aL = bO
am:
	Fn1689(m, l0, 11, 8639577, bN, 2, aL, aK, aL)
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
	Fn1686(m, bL, l0, 2, 8867219, bL)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto e
ad:
	Fn1689(m, l0, 5, 8466189, -2, 2, f, w, f)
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
	bF = Fn9490(m, el, aG, 12, 0)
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
	et = Fn1692(m, eq, es, O)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == O {
		c = bD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8932287
	Fn1686(m, 0, l0, 2, 8580213, b+80)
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
	en = Fn9488(m, O, 1, 0)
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
	Fn1693(m, l0, g+aJ, v-aJ, dZ+aJ)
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
	e1 = Fn1692(m, e0, b+256|8, 4)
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
	e6 = Fn9248(m, e5, aS, 0)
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
	bY = Fn9235(m, e8, ae+l, 16-ae)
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
	Fn1686(m, ct, l0, 2, 8833209, ct)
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
	eR = Fn1694(m, l0, eQ, 3)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		goto aD
	}
	bU = 0
	Fn1686(m, bU, l0, 2, 8833227, bU)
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
	fN = Fn1692(m, fM, b+256|8, 4)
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
	fS = Fn9248(m, fR, cx, 0)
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
	cz = Fn9235(m, fU, U+cy+ao, cy-ao)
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
	Fn1686(m, cD, l0, 2, 8833131, cD)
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
	h = Fn9485(m, b0)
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
	b2 = Fn9235(m, fb, P+(ag+h), b1-P)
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
	fv = Fn9248(m, fu, a8+2, 0)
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
	fB = Fn1692(m, fA, y, T)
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
	Fn1686(m, cq, l0, 2, 8867219, cq)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
a2:
	z = y
	A = 1
h:
	Fn9438(m, z)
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
	Fn9438(m, h)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = Fn9485(m, T)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	y = fy
	goto aZ
a6:
	cr = 8
	Fn1693(m, l0, y+cr, T-cr, a8+10)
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
	Fn1686(m, cE, l0, 2, 8901333, cE)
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
	V = Fn9485(m, i)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 0
a7:
	ba = Fn9235(m, fY, W+V, i-W)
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
	Fn9438(m, V)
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
	Fn1693(m, l0, aq+V, i-aq, aq+an)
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
	f7 = Fn9248(m, l1, at, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn1772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var ao, cK, b, bg, E, f, O, cL, P, cM, cN, bh, x, cO, cP, Q int32
	var cQ, t, F, cR, cS, bi, cT, ap, aq, u, cU, ar, cV, as, cW, cX int32
	var cY, bj, bk, bl, bm, at, v, cZ, c0, bn, g, i, au, bo, bp, c1 int32
	var c2, av, bq, br, y, c3, l, R, S, G, bs, bt, T, aw, U, bu int32
	var c4, bv, c5, bw, c6, c7, ax, c8, ay, c9, da, db, az, aA, V, W int32
	var aB, bx, by, aC, X, aD, bz, bA, bB, n, o, bC, dc, dd, aE, bD int32
	var bE, bF, aF, de, df, dg, dh, bG, H, di, dj, bH, bI, dk, dl, bJ int32
	var dm, dn, bK, do, dp, dq, dr, bL, ds, bM, I, d, aG, bN, h, aH int32
	var dt, z, du, dv, e, dw, dx, dy, bO, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aI, bP, bQ, J, aJ int32
	var aK, aL, A, bR, K, bS, bT, dR, dS, dT, dU, dV, dW, dX, Y, bU int32
	var Z, w, bV, bW, dY, aa, dZ, d0, bX, ab, d1, d2, aM, d3, d4, d5 int32
	var d6, d7, ac, L, d8, ad, d9, p, bY, ea, aN, eb, ec, bZ, ed, ee int32
	var b0, b1, ef, aO, eg, eh, ei, ej, c, b2, ek, aP, b3, el, em, en int32
	var eo, ep, eq, b4, aQ, aR, er, es, aS, aT, et, b5, eu, b6, aU, ev int32
	var b7, ew, ex, b8, b9, ca, ey, ez, eA, eB, cb, cc, eC, eD, aV, eE int32
	var eF, cd, ce, B, aW, ae, cf, aX, cg, af, aY, aZ, C, eG, a0, ch int32
	var eH, D, ag, j, a1, q, ci, a2, cj, ck, a3, eI, cl, ah, N, cm int32
	var cn, co, ai, cp, aj, ak, eJ, eK, eL, eM, a4, cq, cr, a5, a6, cs int32
	var eN, ct, cu, eO, cv, cw, cx, a7, eP, a8, al, a9, eQ, ba, am, bb int32
	var bc, bd, an, be, cy, cz, bf, eR, eS, eT, cA, eU, eV, cB, cC, eW int32
	var eX, eY, cD, eZ, e0, e1, e2, e3, r, k int32
	var e4, e5, e6, e7, e8, cE, e9, fa, s, fb, fc, cF, fd, fe, ff, fg int64
	var cG, cH, fh, fi, cI, cJ int64
	var fj float32
	var fk float64
	_, _, _, _ = du, dx, d3, ed
	ao = 0
	cK = m.G0
	b = cK - 1408
	m.G0 = b
	bg = -1
	E = b + 276
	f = b + 272
	O = b + 268
	cL = m.G0
	P = cL - 16
	m.G0 = P
	cM = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	bh = cM * cN
	if uint32(bh) <= 27 {
		goto A
	}
	if uint32(bh) <= 47 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l7)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cP
	e4 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = e5
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Q
	t = P + 12
	F = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if 1073741824 <= uint32(F) {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	bi = cR * cS
	if uint32(bi) < uint32(F+8) {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l7)))
	ap = cT + F
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 67108864 <= uint32(aq) {
		goto E
	}
	if uint32(bi) < uint32(F+aq) {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if 4194303 < uint32(u) {
		goto d
	}
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = cU + u
	if uint32(ar) <= 4194303 {
		goto G
	}
H:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
d:
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = aE
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	bD = -1
I:
	bE = bD
J:
	if bE == -1 {
		goto K
	}
	bF = Q
L:
	aF = bF
q:
	m.G0 = P + 16
	if aF == -1 {
		r = bg
		goto f
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if de&1040 != 0 {
		goto k
	}
	df = Fn1745(m, l0, 8465311, 0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == -1 {
		r = bg
		goto f
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+276)))
	if dh == 65534 {
		goto M
	}
	bG = 8765981
N:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	H = -2
	di = Fn1745(m, l0, 8688677, b+256)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == -1 {
		r = H
		goto f
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+282)))
	switch bH - 1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bH
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+280)))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bK & 255
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = int32(uint32(bK) >> 8)
	do = Fn1745(m, l0, 8952449, b+208)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == -1 {
		r = H
		goto f
	}
r:
	if l8 == 0 {
		goto k
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l8)+80))
	if e7 != 790660 {
		goto k
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l8)+88))
	if e8 != 5044031582654955712 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 8603442
	dq = Fn1745(m, l0, 8579692, b+192)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == -1 {
		r = H
		goto f
	}
k:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+272))
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cE
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l8 == 0 {
		I = ao
		goto m
	}
	if bM&1040 == 0 {
		I = ao
		goto m
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l8)+80))
	if e9 == 790660 {
		goto Q
	}
R:
	I = 0
m:
	if bL != 0 {
		goto S
	}
	aP = I
	b3 = bM
T:
	if b3&16 != 0 {
		goto U
	}
V:
	en = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn9438(m, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
j:
	k = 1
g:
	m.G0 = b + 1408
	return k
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	aF = -1
	goto q
B:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	aF = -1
	goto q
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	goto d
D:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	goto d
E:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	goto d
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + u
	bl = *(*int32)(unsafe.Add(a, uint32(l7)))
	bm = bl + F
	at = bm + 8
	v = aq + ap
	if uint32(v) <= uint32(at) {
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if uint32(v-bl) <= uint32(cZ*c0) {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	goto d
G:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	as = Fn9502(m, cV, 1, ar<<4, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if as != 0 {
		goto W
	}
	goto H
a:
	return 0
X:
	bn = 0
	if u == bn {
		bE = bn
		goto J
	}
	g = 0
	i = as + bk<<4
Y:
	au = at + g<<3
	bo = au + 8
	bp = *(*int32)(unsafe.Add(a, uint32(l7)))
	if uint32(bp) <= uint32(bo) {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[7])) = 28
	goto d
ab:
	bD = 0
	goto I
ac:
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(av) < 8 {
		goto d
	}
	if uint32(v-at) < uint32(av-8) {
		goto d
	}
	bq = 4
	br = g << (uint(bq) % 32)
	y = i + br
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	l = av + bm
	R = v - l
	if uint32(R) < uint32(bq) {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = S
	G = S & 4096
	if G == 0 {
		goto ad
	}
	if uint32(R) < 8 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(bt-100001) < 4294867296 {
		goto d
	}
	T = bt
	aw = 2
ae:
	if S&57344 != 0 {
		goto h
	}
	U = aw << 2
	switch S & 4095 {
	case 0, 1:
		n = g
		o = i
		goto i
	case 2:
		goto af
	case 3, 4, 11, 19:
		goto ag
	case 5, 20, 21, 64:
		goto ah
	default:
	case 30, 31:
		goto ai
	case 71:
		goto aj
	}
h:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 0
	n = g
	o = i
i:
	bC = n + 1
	if uint32(bC) < uint32(u) {
		g = bC
		i = o
		goto Y
	}
	goto ab
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if uint32(bo-bp) <= uint32(c1*c2) {
		goto ac
	}
	goto aa
ad:
	bs = 1
	T = bs
	aw = bs
	goto ae
aj:
	if G == 0 {
		n = g
		o = i
		goto i
	}
	goto h
ai:
	if 2 <= uint32(T) {
		goto ak
	}
	V = i
al:
	if uint32(u) <= uint32(g) {
		goto am
	}
	W = V + br + 12
	aB = aw
	bx = 0
	by = U
an:
	aC = by + 4
	if uint32(R) < uint32(aC) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l+aB<<2)))
	if uint32(R) < uint32(X+aC) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = l + aC
	*(*int32)(unsafe.Add(a, uint32(W-4))) = X
	aD = bx + 1
	bz = aD + g
	if uint32(aD) < uint32(T) {
		goto ao
	}
ap:
	n = bz - 1
	o = V
	goto i
ah:
	if G != 0 {
		goto h
	}
	bw = l + U
	if uint32(v-bw) < 8 {
		goto h
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = e6
	n = g
	o = i
	goto i
ag:
	if G != 0 {
		goto h
	}
	bv = l + U
	if uint32(v-bv) < 4 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c5
	n = g
	o = i
	goto i
af:
	if G != 0 {
		goto h
	}
	bu = l + U
	if uint32(v-bu) < 2 {
		goto h
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(c4)
	n = g
	o = i
	goto i
ak:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = c7 + T
	if 4194303 < uint32(ax) {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = Fn9502(m, c8, 1, ax<<4, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if ay == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	aA = ay
aq:
	if aA == 0 {
		goto d
	}
	V = aA + (i - c6)
	goto al
s:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	aA = az
	goto aq
am:
	n = g - 1
	o = V
	goto i
ao:
	bA = 1
	bB = int32(uint32(X&bA+X)>>(uint(bA)%32)) + aB
	if uint32(bz) < uint32(u) {
		W = W + 16
		aB = bB
		bx = aD
		by = bB << 2
		goto an
	}
	goto ap
K:
	bF = -1
	goto L
f:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 8635533
	k = r
	goto g
M:
	bG = 8828800
	goto N
O:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+280)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = int32(uint32(bJ) >> 8)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bJ & 255
	dm = Fn1745(m, l0, 8952422, b+240)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != -1 {
		goto r
	}
	r = H
	goto f
P:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+280)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bI & 255
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = int32(uint32(bI) >> 8)
	dk = Fn1745(m, l0, 8952393, b+224)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != -1 {
		goto r
	}
	r = H
	goto f
Q:
	fa = *(*int64)(unsafe.Add(a, uint32(l8)+88))
	if fa == 5044031582654955712 {
		I = 8726417
		goto m
	}
	goto R
e:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn9438(m, e2)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	r = -2
	goto f
ar:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn9438(m, ep)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b4 = 0
	aQ = b4
	aR = b4
as:
	er = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	if uint32(er) <= uint32(aQ) {
		goto at
	}
	es = *(*int32)(unsafe.Add(a, uint32(l6)))
	aS = 0
	aT = es + aR
au:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(b+1328+aS))) = uint8(et)
	b5 = aS + 1
	if b5 != 32 {
		aS = b5
		aT = aT + 2
		goto au
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eu&1040 != 0 {
		goto av
	}
	b6 = 20734688
aw:
	aU = Fn1773(m, b+1328, b6)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if aU == 0 {
		aQ = aQ + 1
		aR = aR + 136
		goto as
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b7&1040 != 0 {
		b9 = b7
		ca = aU
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	ew = Fn1745(m, l0, 8580213, b)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew != -1 {
		goto j
	}
	k = -1
	goto g
S:
	d = I
	aG = ao
ax:
	bN = b + 1328
	h = ds + aG<<4
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	dt = m.G0
	z = dt - 32
	m.G0 = z
	switch aH - 1 {
	case 0:
		e = 20732688
		goto c
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11:
		goto aI
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto aM
	case 16:
		goto aN
	case 17:
		goto aO
	case 18:
		goto aP
	default:
	}
	if aH == -2147483648 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	du = Fn9111(m, bN, 64, 8422328, z)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
aR:
	m.G0 = z + 32
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch bO - 1 {
	case 0, 70:
		c = d
		goto b
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	case 4:
		goto aV
	default:
		goto e
	case 18:
		goto aW
	case 29, 30:
		goto aX
	case 63:
		goto aY
	}
aZ:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = c
	b3 = ek
	goto T
c:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = dw
	dx = Fn9111(m, bN, 64, 8580213, z+16)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aR
aQ:
	e = 20732840
	goto c
aP:
	e = 20732832
	goto c
aO:
	e = 20732824
	goto c
aN:
	e = 20732816
	goto c
aM:
	e = 20732808
	goto c
aL:
	e = 20732800
	goto c
aK:
	e = 20732792
	goto c
aJ:
	e = 20732784
	goto c
aI:
	e = 20732776
	goto c
aH:
	e = 20732768
	goto c
aG:
	e = 20732760
	goto c
aF:
	e = 20732752
	goto c
aE:
	e = 20732744
	goto c
aD:
	e = 20732736
	goto c
aC:
	e = 20732728
	goto c
aB:
	e = 20732720
	goto c
aA:
	e = 20732712
	goto c
az:
	e = 20732704
	goto c
ay:
	e = 20732696
	goto c
b:
	b2 = aG + 1
	if b2 != bL {
		d = c
		aG = b2
		goto ax
	}
	goto aZ
aY:
	s = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if s == 0 {
		c = d
		goto b
	}
	if s <= 999999999999999 {
		goto a0
	}
	ac = b + 1392
	Fn1734(m, ac, s)
	a = m.M
	L = b + 304
	d8 = m.G0
	ad = d8 - 16
	m.G0 = ad
	cG = *(*int64)(unsafe.Add(a, uint32(ac)))
	if cG <= 253402318799 {
		goto a1
	}
	cI = cG
a2:
	*(*int64)(unsafe.Add(a, uint32(ad))) = cI
	ed = Fn9111(m, L, 26, 9302105, ad)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
a3:
	m.G0 = ad + 16
	if L == 0 {
		goto u
	}
	b0 = 10
	b1 = Fn27947(m, L, b0)
	a = m.M
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if ef == b0 {
		goto a4
	}
	aO = 0
a5:
	if aO == 0 {
		goto u
	}
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(eg)
u:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if eh&1040 != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 1328
	ei = Fn1745(m, l0, 8571254, b+176)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == -1 {
		goto e
	}
	c = d
	goto b
aX:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aI < 2 {
		c = d
		goto b
	}
	if bO == 31 {
		goto a6
	}
	bP = 1
a7:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	J = 0
	aJ = bQ
	aK = aI - 1
a8:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if aL == 0 {
		K = J
		goto n
	}
	if uint32((aL-32)&255) <= 94 {
		goto a9
	}
	A = J
ba:
	bR = aJ + bP
	if uint32(bQ+aI) <= uint32(bR) {
		K = A
		goto n
	}
	if 1023 < uint32(A) {
		K = A
		goto n
	}
	if aK != 0 {
		J = A
		aJ = bR
		aK = aK - 1
		goto a8
	}
	K = A
n:
	if K == 1024 {
		goto bb
	}
	bS = K
bc:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(b+304+bS))) = uint8(bT)
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dR&1040 == bT {
		goto bd
	}
	if d != 0 {
		c = d
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if dV != 18 {
		c = 0
		goto b
	}
	dW = Fn1773(m, b+304, 20734784)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	c = dW
	goto b
aV:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dO&1040 != 0 {
		c = d
		goto b
	}
	fk = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 1328
	dP = Fn1745(m, l0, 8767581, b+128)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == -1 {
		goto e
	}
	c = d
	goto b
aU:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dL&1040 != 0 {
		c = d
		goto b
	}
	fj = *(*float32)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = base.F64_promote_f32(fj)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 1328
	dM = Fn1745(m, l0, 8767581, b+112)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == -1 {
		goto e
	}
	c = d
	goto b
aW:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dH&1040 != 0 {
		c = d
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 1328
	dJ = Fn1745(m, l0, 8433061, b+96)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == -1 {
		goto e
	}
	c = d
	goto b
aT:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dD&1040 != 0 {
		c = d
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 1328
	dF = Fn1745(m, l0, 8960439, b+80)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == -1 {
		goto e
	}
	c = d
	goto b
aS:
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if dz&1040 != 0 {
		c = d
		goto b
	}
	dA = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 1328
	dB = Fn1745(m, l0, 8893305, b - -64)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == -1 {
		goto e
	}
	c = d
	goto b
a6:
	bP = 2
	goto a7
a9:
	*(*uint8)(unsafe.Add(a, uint32(b+304+J))) = uint8(aL)
	A = J + 1
	goto ba
bb:
	bS = 1023
	goto bc
bd:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if dS == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 304
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 1328
	dT = Fn1745(m, l0, 8571254, b+144)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != -1 {
		c = d
		goto b
	}
	goto e
a0:
	Y = b + 304
	bU = 0
	Z = m.G0
	w = Z + -64
	m.G0 = w
	fb = base.I64_div_s(s, int64(36000000000))
	bV = base.I32_rem_s(base.I32_wrap_i64(fb), int32(24))
	fc = base.I64_div_s(s, int64(600000000))
	cF = 60
	fd = base.I64_rem_s(fc, cF)
	fe = base.I64_div_s(s, int64(10000000))
	ff = base.I64_rem_s(fe, cF)
	if uint64(s-864000000000) <= 18446742345709551616 {
		goto be
	}
	if bV == 0 {
		ab = bU
		goto bf
	}
	aa = bU
bg:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = bV
	dZ = Fn9111(m, aa+Y, 64-aa, 9157849, Z+-32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bX = dZ + aa
	if 64 <= uint32(bX) {
		goto o
	}
	ab = bX
bf:
	*(*uint32)(unsafe.Add(a, uint32(w)+16)) = uint32(fd)
	d1 = Fn9111(m, ab+Y, 64-ab, 9157849, Z+-48)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aM = d1 + ab
	if 64 <= uint32(aM) {
		goto o
	}
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(ff)
	d3 = Fn9111(m, aM+Y, 64-aM, 8949382, w)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
o:
	m.G0 = w - -64
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if d5&1040 != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 304
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 1328
	d6 = Fn1745(m, l0, 8571254, b+160)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == -1 {
		goto e
	}
	c = d
	goto b
be:
	fg = base.I64_div_s(s, int64(864000000000))
	*(*uint32)(unsafe.Add(a, uint32(w)+48)) = uint32(fg)
	bW = Fn9111(m, Y, 64, 9225980, Z+-16)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if uint32(bW) < 64 {
		aa = bW
		goto bg
	}
	goto o
a1:
	d9 = m.G0
	p = d9 - 48
	m.G0 = p
	cH = *(*int64)(unsafe.Add(a, uint32(ac)))
	if 18310926899920143615 <= uint64(cH-67908586878892801) {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, _consts[7])) = 61
	aN = 0
bj:
	if aN != 0 {
		goto bk
	}
	bZ = 0
bl:
	m.G0 = p + 48
	if bZ != 0 {
		goto a3
	}
	fi = *(*int64)(unsafe.Add(a, uint32(ac)))
	cI = fi
	goto a2
bh:
	bY = 0
	Fn27785(m, p+32, p+36, bY, p+40)
	a = m.M
	fh = int64(*(*int32)(unsafe.Add(a, uint32(p)+36)))
	ea = Fn27782(m, cH+fh, p)
	a = m.M
	if bY <= ea {
		aN = p
		goto bj
	}
	goto bi
bk:
	eb = Fn27781(m, aN, L)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bZ = eb
	goto bl
a4:
	aO = b1
	goto a5
U:
	if aP == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	el = Fn1745(m, l0, 8561877, b+48)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el == -1 {
		goto e
	}
	goto V
v:
	eA = Fn1739(m, l1, l2, l3, l4, l5, l6, 8745706, l7)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == -1 {
		k = -1
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cb&1040 == 0 {
		goto bm
	}
	if cb&16 == 0 {
		goto j
	}
	e0 = Fn1745(m, l0, 9190031, 0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 == -1 {
		k = -1
		goto g
	}
	goto j
t:
	if b9&16 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca
	ey = Fn1745(m, l0, 8561877, b+32)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != -1 {
		goto j
	}
	k = -1
	goto g
at:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b8&1040 == 0 {
		goto v
	}
	b9 = b8
	ca = 8873220
	goto t
av:
	b6 = 20734736
	goto aw
bm:
	cc = -1
	eC = Fn1745(m, l0, 9006284, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == -1 {
		k = cc
		goto g
	}
	aV = -1
	eE = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	cd = eE * eF
	if uint32(cd) < 2 {
		al = aV
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l7)))
	B = ce + cd
	aW = ce
	ae = 0
bn:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if cf == 0 {
		af = ae
		goto w
	}
	aX = aW + cf
	if uint32(B) < uint32(aX) {
		af = ae
		goto w
	}
	cg = ae + 1
	if uint32(aX+2) <= uint32(B) {
		aW = aX
		ae = cg
		goto bn
	}
	af = cg
w:
	if af == 0 {
		al = aV
		goto p
	}
	aY = af - 1
	aZ = aY * 528
	C = Fn9497(m, aZ+536)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+276))) = C
	if C == 0 {
		al = aV
		goto p
	}
	a0 = C + 8
	ch = 0
	if aZ != 0 {
		goto bo
	}
bp:
	if aY == 0 {
		a8 = ch
		goto x
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l7)))
	D = 0
	ag = ch
	j = eH
bq:
	a1 = ag * 528
	q = a0 + a1
	if uint32(B) < uint32(j+2) {
		goto l
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(ci)
	a2 = a0 + D*528
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(ci)
	cj = j + 8
	if uint32(B) < uint32(cj) {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ck & 65535
	if uint32(B) < uint32(j+16) {
		goto l
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = cJ
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(a3) <= 13 {
		goto br
	}
	cl = 255
	ah = (a3 - 14) & 65535
	if uint32(cl) <= uint32(ah) {
		goto bs
	}
	N = ah
bt:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(N)
	cm = N << 1
	if uint32(B) < uint32(j+cm+16) {
		goto l
	}
	if ah == 0 {
		goto y
	}
	cn = N & 3
	co = 0
	if 4 <= uint32(ah) {
		goto bu
	}
	cq = co
bv:
	cr = cq << 1
	a5 = C + 24 + (a1 + cr)
	a6 = cr + j + 16
	cs = cn
bw:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(eN)
	ct = 2
	cu = cs - 1
	if cu != 0 {
		a5 = a5 + ct
		a6 = a6 + ct
		cs = cu
		goto bw
	}
y:
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(q+cm)+16)) = uint16(eO)
	cv = D + 1
	cw = cv
	cx = cv
	a7 = D
bx:
	if uint32(cx) < uint32(aY) {
		D = cw
		ag = a7
		j = j + a3
		goto bq
	}
	a8 = a7
x:
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	al = 0
p:
	if al == -1 {
		k = cc
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(eQ) < 2 {
		cD = a9
		goto by
	}
	ba = 1
	am = a9 + 552
bz:
	bb = b + 304
	bc = 0
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(am-16))))
	if bd == bc {
		bf = bc
		goto z
	}
	an = bc
	be = am
bA:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if cy == 0 {
		bf = an
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(an+bb))) = uint8(cy)
	cz = an + 1
	if bd != cz {
		an = cz
		be = be + 2
		goto bA
	}
	bf = bd
z:
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(bf+bb))) = uint8(eR)
	eS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	if ba == eT-1 {
		goto bB
	}
	cA = 9298037
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	eU = Fn1745(m, l0, 8559507, b+16)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == -1 {
		goto bD
	}
	cB = ba + 1
	cC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(cB) < uint32(eW) {
		ba = cB
		am = am + 528
		goto bz
	}
	cD = cC
by:
	Fn9438(m, cD)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto j
bo:
	base.MemoryFill(m, a0, int32(0), aZ)
	goto bp
bE:
	eP = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eP)
	a8 = ag
	goto x
l:
	goto bE
br:
	eI = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(eI)
	cw = D
	cx = D
	a7 = ag
	goto bx
bs:
	N = cl
	goto bt
bu:
	ai = 0
	cp = co
bF:
	aj = ai + (C + a1)
	ak = ai + j
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ak+16))))
	*(*uint16)(unsafe.Add(a, uint32(aj+24))) = uint16(eJ)
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ak+18))))
	*(*uint16)(unsafe.Add(a, uint32(aj+26))) = uint16(eK)
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ak+20))))
	*(*uint16)(unsafe.Add(a, uint32(aj+28))) = uint16(eL)
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(ak+22))))
	*(*uint16)(unsafe.Add(a, uint32(aj+30))) = uint16(eM)
	a4 = cp + 4
	if N&252 != a4 {
		ai = ai + 8
		cp = a4
		goto bF
	}
	if cn == 0 {
		goto y
	}
	cq = a4
	goto bv
bD:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn9438(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	k = -1
	goto g
bB:
	cA = 9006167
	goto bC
}
func Fn7358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, ge, s, bI, gf, bJ, c9, da, db, gg, gh, X, dc, dd, de, df int32
	var gi, bK, bL, bM, bN, gj, Y, P, gk, gl, dg, gm, gn, gp, Q, gq int32
	var gr, gs, gt, gu, gv, dh, di, gw, gx, dj, k, gy, dk, dl, gz, gA int32
	var bO, bP, gB, dm, bQ, dn, aV, aW, gC, do, gD, gE, dp, bR, dq, bS int32
	var aX, gF, dr, ds, dt, du, t, e, g, u, i, v, w, x, gG, gH int32
	var f, gI, bT, gJ, gK, gL, gM, gN, bU, bV, dv, gO, gP, gQ, bW, dw int32
	var dx, dy, E, bX, gR, gS, gT, dz, aq, gU, gV, dA, h, dB, aY, dC int32
	var Z, dD, bY, bZ, gW, gX, dE, dF, gY, dG, ar, gZ, y, aZ, dH, c int32
	var g0, as, dI, g1, R, g2, g3, dJ, b0, dK, b1, g4, dL, g5, b2, at int32
	var g6, b3, b4, b5, dM, dN, dO, b6, dP, b7, dQ, b8, g7, F, dR, I int32
	var b9, J, dS, dT, dU, aa, ca, a0, g8, ab, dV, g9, ha, dW, hb, dX int32
	var cb, cc, cd, ce, dY, hc, cf, dZ, cg, S, au, hd, he, d0, d1, hf int32
	var hg, d2, ac, ch, hh, d3, d4, d5, d6, ad, d7, ci, cj, ck, d8, d9 int32
	var ea, cl, eb, cm, ec, K, l, ed, av, ee, L, a1, a2, cn, co, cp int32
	var a3, hi, cq, N, ef, a4, eg, hj, eh, ei, hk, ej, ek, el, aw, a5 int32
	var em, cr, en, cs, eo, ct, ep, a6, a7, hl, eq, cu, cv, a8, er, cw int32
	var a9, es, et, ba, eu, ev, ew, cx, cy, ae, bb, ex, ey, ax, ez, ay int32
	var eA, az, eB, bc, eC, eD, bd, hm, aA, aB, aC, aD, aE, aF, aG, be int32
	var aH, aI, eE, eF, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, hn int32
	var bf, af, ag, bg, aJ, ah, bh, ai, aj, bi, eG, bj, bk, aK, bl, bm int32
	var eH, cK, ak, cL, cM, eI, ho, eJ, hp, hq, hr, eK, hs, eL, ht, eM int32
	var eN, cN, cO, eO, eP, j, aL, n, b, bn, eQ, hu, hv, eR, hw, cP int32
	var hx, hy, hz, eS, z, hA, aM, al, eT, eU, bo, cQ, bp, eV, aN, eW int32
	var aO, eX, aP, eY, aQ, cR, eZ, e0, e1, bq, cS, e2, br, e3, e4, e5 int32
	var e6, T, hB, hC, A, e7, d, e8, cT, e9, cU, hD, hE, fa, hF, hG int32
	var hH, hI, hJ, B, G, cV, fb, fc, cW, fd, hK, hL, hM, fe, o, hN int32
	var hO, hP, hQ, hR, hS, hT, ff, hU, bs, hV, hW, fg, p, hX, hY, hZ int32
	var h0, h1, h2, h3, fh, h4, aR, h5, h6, fi, h7, h8, h9, ia, cX, ib int32
	var cY, fj, ic, fk, bt, id, ie, fl, ig, ih, ii, fm, ij, q, ik, bu int32
	var aS, il, fn, cZ, im, in, io, fo, am, ip, iq, U, ir, is, fp, it int32
	var V, fq, bv, iu, bw, bx, iv, fr, iw, fs, ft, ix, iy, aT, by, fu int32
	var iz, bz, iA, fv, iB, iC, iD, iE, r, iF, iG, aU, iH, iI, iJ, iK int32
	var iL, iM, fw, fx, bA, iN, fy, iO, iP, fz, c0, bB, fA, iQ, an, ao int32
	var fB, iR, c1, fC, fD, iS, fE, iT, fF, fG, fH, bC, fI, bD, fJ, fK int32
	var fL, fM, fN, fO, C, D, fP, fQ, fR, fS, fT, fU, fV, fW, iU, iV int32
	var fX, iW, iX, iY, iZ, fY, fZ, i0, O, f0, f1, f2, i1, i2, c2, c3 int32
	var i3, f3, c4, f4, bE, bF, i4, f5, i5, i6, f6, c5, f7, c6, bG, ap int32
	var c7, i7, c8, f8, i8, f9, bH, i9, ja, ga, jb, jc, jd, gb, je, gc int32
	var gd, W int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int64
	var jv int64
	_, _, _, _, _, _, _ = gz, hQ, h0, h9, ih, i1, jc
	H = 0
	ge = m.G0
	s = ge - 48
	m.G0 = s
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(bI) {
		goto ac
	}
	if bI == 0 {
		Y = H
		P = H
		goto f
	}
	bJ = l0 + 48
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if c9 != 6 {
		goto ad
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	X = gh
r:
	if bI != 2 {
		Y = X
		P = H
		goto f
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dc == 3 {
		goto ae
	}
	dd = 2
	if dc == dd {
		Y = X
		P = H
		goto f
	}
	de = l0 - -64
	df = Fn9545(m, de, 2)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if df != 2 {
		goto af
	}
	bK = de
	bL = dd
	bM = 2
	bN = 9
s:
	Fn9525(m, bN, bM, 0, bL, bK)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	W = s
c:
	m.G0 = W + 48
	return
f:
	gk = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if gk != 0 {
		goto ag
	}
	gp = *(*int32)(unsafe.Add(a, _consts[9]))
	if gp == 0 {
		goto ah
	}
	Q = 25557072
t:
	if Y != 0 {
		goto ai
	}
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if gq != 7 {
		goto aj
	}
ak:
	gv = *(*int32)(unsafe.Add(a, _consts[11]))
	dh = Fn11250(m, gv, 9024432, 15)
	a = m.M
	if dh != 0 {
		goto al
	}
am:
	di = 0
	Fn8924(m, di, 2, 8825240, di)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	W = s
	goto c
af:
	Y = X
	P = base.B2i32(df != 0)
	goto f
ac:
	Fn9524(m, 0, 2)
	a = m.M
	gf = m.ExcPending
	if gf == 0 {
		bK = H
		bL = H
		bM = H
		bN = 1
		goto s
	}
a:
	return
ad:
	da = 1
	if c9 == da {
		X = H
		goto r
	}
	db = Fn9542(m, bJ, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if db != 0 {
		X = db
		goto r
	}
	bK = bJ
	bL = 5
	bM = da
	bN = 9
	goto s
ae:
	Y = X
	P = 1
	goto f
u:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if hu&64 != 0 {
		goto v
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aL)))
	eR = hv - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eR
	if eR != 0 {
		goto v
	}
	Fn9438(m, aL)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
v:
	cP = 2
	hx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if hz != 0 {
		goto an
	}
	eS = cP
ao:
	z = Fn11256(m, hx-hy+eS)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if al != 0 {
		goto ap
	}
	e6 = 24
aq:
	T = Fn9485(m, e6)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = 24190
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(hC)
	*(*int64)(unsafe.Add(a, uint32(T))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	A = T + 16
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if e7 != 0 {
		goto ar
	}
	cW = cP
as:
	fd = cW + 2
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(A+fd))) = uint8(hK)
	hL = 32292
	*(*uint16)(unsafe.Add(a, uint32(cW+A))) = uint16(hL)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	hM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if hM&64 != 0 {
		goto at
	}
	fe = 262
au:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fe
	o = Fn9461(m)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	hO = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+34)) = uint8(hO)
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 79689343683
	jf = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jf
	jg = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jg
	hP = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(o)+32)) = uint16(hP)
	hQ = Fn11284(m, z, o, b+16)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if hS&64 != 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	ff = hT - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ff
	if ff != 0 {
		goto w
	}
	Fn9438(m, o)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
w:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if hV&64 != 0 {
		goto av
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = hW + 1
	fg = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fg
	p = Fn9461(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	hY = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+36)) = uint8(hY)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 89351830022
	jh = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jh
	ji = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ji
	hZ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = hZ
	h0 = Fn11284(m, z, p, b+16)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if h2&64 != 0 {
		goto x
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(p)))
	fh = h3 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto x
	}
	Fn9438(m, p)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
x:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aR != 0 {
		goto ax
	}
ay:
	cX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(cX) < uint32(ib) {
		goto az
	}
aA:
	if eQ != 0 {
		goto aB
	}
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	ik = m.G0
	bu = ik - 16
	m.G0 = bu
	aS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aS&268435539 != 0 {
		goto aC
	}
	if aS&4096 != 0 {
		goto y
	}
	in = Fn9565(m, q)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
d:
	m.G0 = bu + 16
	fX = *(*int32)(unsafe.Add(a, uint32(j)))
	iW = *(*int32)(unsafe.Add(a, uint32(fX)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+56))
	iY = m.T0[iX].(func(*base.Module, int32) int32)(m, fX)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	fY = iY
aD:
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if fZ == 0 {
		W = b
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = fZ
	f0 = i0
aE:
	f1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	f2 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if f2 == 0 {
		goto aF
	}
	c2 = f2
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(c3+(i3|c2)<<2)))
	if f3 == -1 {
		goto aH
	}
	c4 = f3 + c3
	f4 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if f4 == O {
		c6 = c4
		goto z
	}
	bE = c4
	bF = f4
aI:
	i4 = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if i4 != c2 {
		goto j
	}
	if bF == 0 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f5 != i5 {
		goto j
	}
	i6 = Fn27942(m, bF+16, O+16, f5)
	a = m.M
	if i6 == 0 {
		c6 = bE
		goto z
	}
j:
	f6 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if f6 == -1 {
		goto aJ
	}
	c5 = f6 + c3
	f7 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if f7 != O {
		bE = c5
		bF = f7
		goto aI
	}
	c6 = c5
z:
	bG = c6
A:
	if bG != 0 {
		goto aK
	}
	gd = f0
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gd
	W = b
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cN
	j = eM
	aL = eN
	n = cN
	b = cO
	bn = eO
	eQ = eP
	goto u
ah:
	eL = 0
	Fn8924(m, eL, 2, 8481869, eL)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	W = s
	goto c
ag:
	gl = *(*int32)(unsafe.Add(a, _consts[19]))
	if gl != 0 {
		goto aM
	}
	dg = 25552960
	gm = Fn7354(m, 25552976, dg, 0)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != -1 {
		Q = dg
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	W = s
	goto c
aM:
	Q = 25552960
	goto t
ai:
	dj = Y
aN:
	k = Fn11703(m, dj, 0)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dl == 0 {
		goto aO
	}
	bO = dl
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(dk)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bP+(gB|bO)<<2)))
	if dm == -1 {
		goto aQ
	}
	bQ = dm + bP
	dn = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if dn == k {
		bS = bQ
		goto C
	}
	aV = bQ
	aW = dn
aR:
	gC = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if gC != bO {
		goto k
	}
	if aW == 0 {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if do != gD {
		goto k
	}
	gE = Fn27942(m, aW+16, k+16, do)
	a = m.M
	if gE == 0 {
		bS = aV
		goto C
	}
k:
	dp = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if dp == -1 {
		goto aS
	}
	bR = dp + bP
	dq = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if dq != k {
		aV = bR
		aW = dq
		goto aR
	}
	bS = bR
C:
	aX = bS
D:
	if aX != 0 {
		goto aT
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	if dt != 0 {
		goto aU
	}
	cK = l1
	ak = k
	cL = s
	cM = Q
	eI = P
aV:
	ho = *(*int32)(unsafe.Add(a, uint32(cM)))
	eJ = Fn11250(m, ho, 8535768, 35)
	a = m.M
	if eJ != 0 {
		goto aW
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if hq&64 != 0 {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ak)))
	eK = hr - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eK
	if eK != 0 {
		goto E
	}
	Fn9438(m, ak)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = 2
	W = cL
	goto c
al:
	gx = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = gx
	goto aN
aj:
	gr = *(*int32)(unsafe.Add(a, _consts[20]))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+292))
	gt = Fn9854(m, gs)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto am
	}
	goto ak
aO:
	gz = Fn11765(m, k)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bO = gA
	goto aP
aQ:
	aX = 0
	goto D
aS:
	aX = 0
	goto D
aT:
	gF = *(*int32)(unsafe.Add(a, uint32(aX)))
	eM = l1
	eN = k
	cN = gF
	cO = s
	eO = Q
	eP = P
	goto B
aU:
	du = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	t = l1
	e = k
	g = du
	u = du + dt*24
	i = s
	v = k + 16
	w = Q
	x = P
F:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if gG == 0 {
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	if uint32(gH) < uint32(gI+bT+gJ+gK+gL+gM) {
		goto l
	}
	if bT == 0 {
		goto aX
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = gN + 16
	bV = v
	dv = bT
aY:
	gO = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[21]))))
	if gO != gQ {
		goto l
	}
	bW = 1
	dw = dv - bW
	if dw != 0 {
		bU = bU + bW
		bV = bV + bW
		dv = dw
		goto aY
	}
aX:
	dy = i + 32
	E = m.G0
	bX = i + 12
	gR = *(*int32)(unsafe.Add(a, uint32(bX)))
	gS = *(*int32)(unsafe.Add(a, uint32(f)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	dz = gT & -8
	aq = dz + 24
	if 32769 <= uint32(aq) {
		goto aZ
	}
	dA = E - (dz+39)&-16
	m.G0 = dA
	h = dA
a0:
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aY
	dC = 16
	Z = h + dC
	dD = dB + dC
	if aY != 0 {
		goto a1
	}
a2:
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+aY))) = uint8(gY)
	dG = 16
	ar = e + dG
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	y = ar + gZ
	aZ = 0
a3:
	dH = aZ + (f + 26)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if c != 0 {
		goto a4
	}
	d5 = y
a5:
	d6 = aZ + 1
	if d6 != 5 {
		y = d5
		aZ = d6
		goto a3
	}
	if e != h {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(bX))) = f
	ec = 1
	if 32768 < uint32(aq) {
		cz = ec
		cA = t
		cB = e
		cC = g
		cD = u
		cE = i
		cF = v
		cG = w
		cH = h
		cI = x
		cJ = E
		goto m
	}
	bf = ec
	af = t
	ag = e
	bg = g
	aJ = u
	ah = i
	bh = v
	ai = w
	aj = x
	bi = E
n:
	m.G0 = bi
	if bf != 0 {
		bj = af
		bk = ag
		aK = ah
		bl = ai
		bm = aj
		goto G
	}
	eG = bg + 24
	if eG != aJ {
		t = af
		e = ag
		g = eG
		u = aJ
		i = ah
		v = bh
		w = ai
		x = aj
		goto F
	}
	bj = af
	bk = ag
	aK = ah
	bl = ai
	bm = aj
G:
	eH = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if eH != 0 {
		j = bj
		aL = bk
		n = eH
		b = aK
		bn = bl
		eQ = bm
		goto u
	}
	cK = bj
	ak = bk
	cL = aK
	cM = bl
	eI = bm
	goto aV
l:
	dx = g + 24
	if dx != u {
		g = dx
		goto F
	}
	bj = t
	bk = e
	aK = i
	bl = w
	bm = x
	goto G
aZ:
	gU = Fn9485(m, aq)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	h = gU
	goto a0
a1:
	bY = dD
	bZ = Z
a8:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(gX)
	dE = 1
	dF = bY + dE
	if uint32(dF) < uint32(dD+aY) {
		bY = dF
		bZ = bZ + dE
		goto a8
	}
	goto a2
m:
	Fn9438(m, cH)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	bf = cz
	af = cA
	ag = cB
	bg = cC
	aJ = cD
	ah = cE
	bh = cF
	ai = cG
	aj = cI
	bi = cJ
	goto n
g:
	eF = 0
	if uint32(aq) <= 32768 {
		bf = eF
		af = t
		ag = e
		bg = g
		aJ = u
		ah = i
		bh = v
		ai = w
		aj = x
		bi = E
		goto n
	}
	cz = eF
	cA = t
	cB = e
	cC = g
	cD = u
	cE = i
	cF = v
	cG = w
	cH = h
	cI = x
	cJ = E
	goto m
a4:
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = ar + g0
	dI = 1
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(f+dG+aZ<<(uint(dI)%32)))))
	R = Z + g1
	if c == dI {
		goto a9
	}
	dJ = as - y
	if uint32(dJ) < uint32(c) {
		goto g
	}
	if base.B2i32(1023 < uint32(dJ))&base.B2i32(9 <= uint32(c)) == 0 {
		goto ba
	}
	b8 = 0
	g7 = m.G0
	F = g7 - 1024
	m.G0 = F
	dR = c - 1
	if uint32(as-y) <= uint32(dR) {
		goto bb
	}
	I = c + 1
	b9 = -1024
bc:
	J = F + b9
	*(*int32)(unsafe.Add(a, uint32(J+1052))) = I
	*(*int32)(unsafe.Add(a, uint32(J+1048))) = I
	*(*int32)(unsafe.Add(a, uint32(J+1044))) = I
	*(*int32)(unsafe.Add(a, uint32(J+1040))) = I
	*(*int32)(unsafe.Add(a, uint32(J+1036))) = I
	*(*int32)(unsafe.Add(a, uint32(J+1032))) = I
	*(*int32)(unsafe.Add(a, uint32(J+1028))) = I
	*(*int32)(unsafe.Add(a, uint32(J+1024))) = I
	dS = b9 + 32
	if dS != 0 {
		b9 = dS
		goto bc
	}
	dT = 3
	dU = c & dT
	if uint32(dT) <= uint32(dR) {
		goto bd
	}
	cc = b8
be:
	cd = c - cc
	ce = R + cc
	dY = dU
bf:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	*(*int32)(unsafe.Add(a, uint32(F+hc<<2))) = cd
	cf = 1
	dZ = dY - cf
	if dZ != 0 {
		cd = cd - cf
		ce = ce + cf
		dY = dZ
		goto bf
	}
bg:
	cg = as - c
	if uint32(cg) < uint32(y) {
		goto bh
	}
	S = y
bi:
	au = 0
bj:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(R+au))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(S+au))))
	if hd != he {
		goto bk
	}
	d0 = au + 1
	if c != d0 {
		au = d0
		goto bj
	}
	ac = S
h:
	m.G0 = F + 1024
	ch = ac
bl:
	if ch == 0 {
		goto g
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	d3 = ch
	d4 = hh
bm:
	d5 = d3 + d4
	goto a5
a9:
	g2 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	g3 = Fn27941(m, y, g2, as-y)
	a = m.M
	ch = g3
	goto bl
ba:
	b0 = as - c
	if uint32(b0) < uint32(y) {
		goto g
	}
	dK = c - 2
	b1 = 1
	g4 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	dL = c - b1
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(R+dL))))
	b2 = y
bn:
	at = Fn27941(m, b2, g4, b0+b1-b2)
	a = m.M
	if at == 0 {
		goto g
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+dL))))
	if g6 == g5 {
		goto bo
	}
bp:
	dQ = at + 1
	if uint32(dQ) <= uint32(b0) {
		b2 = dQ
		goto bn
	}
	goto g
bo:
	b3 = 0
	if dK == b3 {
		b7 = b3
		goto H
	}
	b4 = R + b1
	b5 = at + 1
	dM = dK
bq:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if dN == dO {
		goto br
	}
	b7 = dN - dO
H:
	if b7 == 0 {
		d3 = at
		d4 = c
		goto bm
	}
	goto bp
br:
	b6 = 1
	dP = dM - b6
	if dP != 0 {
		b4 = b4 + b6
		b5 = b5 + b6
		dM = dP
		goto bq
	}
	b7 = b3
	goto H
bb:
	ac = b8
	goto h
bd:
	aa = c
	ca = b8
bs:
	a0 = R + ca
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	ab = 2
	*(*int32)(unsafe.Add(a, uint32(F+g8<<(uint(ab)%32)))) = aa
	dV = 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+dV))))
	*(*int32)(unsafe.Add(a, uint32(F+g9<<(uint(ab)%32)))) = aa - dV
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(a0+ab))))
	*(*int32)(unsafe.Add(a, uint32(F+ha<<(uint(ab)%32)))) = aa - ab
	dW = 3
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(a0+dW))))
	*(*int32)(unsafe.Add(a, uint32(F+hb<<(uint(ab)%32)))) = aa - dW
	dX = 4
	cb = ca + dX
	if c&-4 != cb {
		aa = aa - dX
		ca = cb
		goto bs
	}
	if dU == 0 {
		goto bg
	}
	cc = cb
	goto be
bh:
	ac = 0
	goto h
bt:
	ac = d1
	goto h
bk:
	if c == au {
		goto bu
	}
	d1 = 0
	if S == cg {
		ac = d1
		goto h
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(S+c))))
	hg = *(*int32)(unsafe.Add(a, uint32(F+hf<<2)))
	d2 = S + hg
	if uint32(d2) <= uint32(cg) {
		S = d2
		goto bi
	}
	goto bt
bu:
	ac = S
	goto h
I:
	K = d7 + Z
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	ed = Z + l
	if uint32(l) < uint32(ad) {
		goto bv
	}
	a6 = ed
bw:
	if uint32(K) <= uint32(a6) {
		cu = a6
		goto J
	}
	a7 = a6
bx:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if hl != 42 {
		cu = a7
		goto J
	}
	eq = a7 + 1
	if eq != K {
		a7 = eq
		goto bx
	}
	cu = K
J:
	if cu != K {
		aA = t
		aB = e
		aC = g
		aD = u
		aE = i
		aF = v
		aG = w
		be = h
		aH = x
		aI = E
		goto o
	}
K:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if uint32(a8) <= uint32(l) {
		goto by
	}
	er = (a8 - l) & 3
	if er == 0 {
		goto bz
	}
	cw = l
	a9 = l
	es = er
bA:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(cw+(cv+16)))))
	if et == 42 {
		ba = a9
		goto L
	}
	if et == 63 {
		ba = a9
		goto L
	}
	ba = a9 + 1
L:
	eu = 1
	ev = cw + eu
	ew = es - eu
	if ew != 0 {
		cw = ev
		a9 = ba
		es = ew
		goto bA
	}
	cx = ev
	cy = ba
bB:
	if 4294967292 < uint32(l-a8) {
		bd = cy
		goto M
	}
	ae = cx + cv + 19
	bb = cy
	ex = a8 - cx
bC:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ae-3))))
	if ey == 42 {
		ax = bb
		goto N
	}
	if ey == 63 {
		ax = bb
		goto N
	}
	ax = bb + 1
N:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ae-2))))
	if ez == 42 {
		ay = ax
		goto O
	}
	if ez == 63 {
		ay = ax
		goto O
	}
	ay = ax + 1
O:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ae-1))))
	if eA == 42 {
		az = ay
		goto P
	}
	if eA == 63 {
		az = ay
		goto P
	}
	az = ay + 1
P:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if eB == 42 {
		bc = az
		goto Q
	}
	if eB == 63 {
		bc = az
		goto Q
	}
	bc = az + 1
Q:
	eC = 4
	eD = ex - eC
	if eD != 0 {
		ae = ae + eC
		bb = bc
		ex = eD
		goto bC
	}
	bd = bc
M:
	if gR != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(dy))) = bd
	*(*int32)(unsafe.Add(a, uint32(bX))) = f
	aA = t
	aB = e
	aC = g
	aD = u
	aE = i
	aF = v
	aG = w
	be = h
	aH = x
	aI = E
o:
	eE = 0
	if uint32(aq) < 32769 {
		bf = eE
		af = aA
		ag = aB
		bg = aC
		aJ = aD
		ah = aE
		bh = aF
		ai = aG
		aj = aH
		bi = aI
		goto n
	}
	cz = eE
	cA = aA
	cB = aB
	cC = aC
	cD = aD
	cE = aE
	cF = aF
	cG = aG
	cH = be
	cI = aH
	cJ = aI
	goto m
a6:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ad != d7 {
		goto I
	}
	ci = 0
	if ad == ci {
		cm = ci
		goto R
	}
	cj = ar
	ck = Z
	d8 = ad
bF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if d9 == ea {
		goto bG
	}
	cm = d9 - ea
R:
	if cm != 0 {
		goto I
	}
	goto a7
bG:
	cl = 1
	eb = d8 - cl
	if eb != 0 {
		cj = cj + cl
		ck = ck + cl
		d8 = eb
		goto bF
	}
	cm = ci
	goto R
bv:
	av = ad + ar
	ee = 0
	L = l + ar
	a1 = ee
	a2 = ed
	cn = ee
bH:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if co == 42 {
		goto bI
	}
	if co != 63 {
		goto bJ
	}
bK:
	ej = 1
	ek = L + ej
	el = a2 + ej
	if el != K {
		cs = ek
		eo = a1
		ct = el
		ep = cn
		goto bL
	}
	if ek == av {
		goto K
	}
bM:
	if a1 == 0 {
		aA = t
		aB = e
		aC = g
		aD = u
		aE = i
		aF = v
		aG = w
		be = h
		aH = x
		aI = E
		goto o
	}
	aw = cn + 1
	a5 = a1
p:
	em = aw
	cr = a5
	en = aw
bN:
	cs = em
	eo = cr
	ct = cr
	ep = en
bL:
	if uint32(cs) < uint32(av) {
		L = cs
		a1 = eo
		a2 = ct
		cn = ep
		goto bH
	}
	a6 = ct
	goto bw
bI:
	cp = a2 + 1
	if uint32(K) <= uint32(cp) {
		N = cp
		goto S
	}
	a3 = cp
bO:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if hi != 42 {
		N = a3
		goto S
	}
	cq = a3 + 1
	if uint32(cq) < uint32(K) {
		a3 = cq
		goto bO
	}
	N = cq
S:
	if N == K {
		goto K
	}
	if uint32(av) <= uint32(L) {
		aw = L
		a5 = N
		goto p
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ef == 63 {
		aw = L
		a5 = N
		goto p
	}
	a4 = L
	eg = ad + e + 16 - L
bP:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if hj == ef {
		aw = a4
		a5 = N
		goto p
	}
	eh = 1
	ei = eg - eh
	if ei != 0 {
		a4 = a4 + eh
		eg = ei
		goto bP
	}
	em = av
	cr = N
	en = av
	goto bN
bJ:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if co != hk {
		goto bM
	}
	goto bK
by:
	bd = l
	goto M
bz:
	cx = l
	cy = l
	goto bB
bD:
	hm = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(bd) <= uint32(hm) {
		aA = t
		aB = e
		aC = g
		aD = u
		aE = i
		aF = v
		aG = w
		be = h
		aH = x
		aI = E
		goto o
	}
	goto bE
aW:
	hp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eM = cK
	eN = ak
	cN = hp
	cO = cL
	eO = cM
	eP = eI
	goto B
an:
	eS = 3
	goto ao
ap:
	eT = al & 3
	eU = 0
	if 4 <= uint32(al) {
		goto bQ
	}
	eZ = al
	e0 = eU
bR:
	e1 = eT
	bq = eZ
	cS = e0 + aM + 16
bS:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	switch e2 - 40 {
	case 0, 1, 2, 3, 6, 52:
		goto bT
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		br = bq
		goto T
	default:
	}
	if e2 != 126 {
		br = bq
		goto T
	}
bT:
	br = bq + 1
T:
	e3 = 1
	e4 = e1 - e3
	if e4 != 0 {
		e1 = e4
		bq = br
		cS = cS + e3
		goto bS
	}
	e5 = br
bU:
	e6 = (e5+4)&-8 + 24
	goto aq
bQ:
	bo = al
	cQ = eU
bV:
	bp = cQ + aM
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bp+16))))
	switch eV - 40 {
	case 0, 1, 2, 3, 6, 52:
		goto bW
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		aN = bo
		goto U
	default:
	}
	if eV != 126 {
		aN = bo
		goto U
	}
bW:
	aN = bo + 1
U:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bp+17))))
	switch eW - 40 {
	case 0, 1, 2, 3, 6, 52:
		goto bX
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		aO = aN
		goto V
	default:
	}
	if eW != 126 {
		aO = aN
		goto V
	}
bX:
	aO = aN + 1
V:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bp+18))))
	switch eX - 40 {
	case 0, 1, 2, 3, 6, 52:
		goto bY
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		aP = aO
		goto W
	default:
	}
	if eX != 126 {
		aP = aO
		goto W
	}
bY:
	aP = aO + 1
W:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bp+19))))
	switch eY - 40 {
	case 0, 1, 2, 3, 6, 52:
		goto bZ
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		aQ = aP
		goto X
	default:
	}
	if eY != 126 {
		aQ = aP
		goto X
	}
bZ:
	aQ = aP + 1
X:
	cR = cQ + 4
	if al&-4 != cR {
		bo = aQ
		cQ = cR
		goto bV
	}
	if eT == 0 {
		e5 = aQ
		goto bU
	}
	eZ = aQ
	e0 = cR
	goto bR
ar:
	d = cP
	e8 = e7
	cT = aM + 16
b0:
	e9 = 46
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	switch cU - 40 {
	case 0:
		goto b1
	case 1:
		goto b2
	case 2:
		goto b3
	case 3:
		goto b4
	case 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		goto b5
	case 6:
		goto b6
	case 23:
		B = d
		G = e9
		goto b
	case 52:
		goto b7
	default:
	}
	if cU == 126 {
		goto b8
	}
b5:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[21]))))
	B = d
	G = hI
b:
	*(*uint8)(unsafe.Add(a, uint32(B+A))) = uint8(G)
	cV = 1
	fb = B + cV
	fc = e8 - cV
	if fc != 0 {
		d = fb
		e8 = fc
		cT = cT + cV
		goto b0
	}
	cW = fb
	goto as
b8:
	hJ = 92
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(hJ)
	B = d + 1
	G = 126
	goto b
b4:
	hH = 92
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(hH)
	B = d + 1
	G = 43
	goto b
b2:
	hG = 92
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(hG)
	B = d + 1
	G = 41
	goto b
b1:
	hF = 92
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(hF)
	B = d + 1
	G = 40
	goto b
b7:
	fa = 92
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(fa)
	B = d + 1
	G = fa
	goto b
b6:
	hE = 92
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(hE)
	B = d + 1
	G = e9
	goto b
b3:
	hD = 46
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(hD)
	B = d + 1
	G = 42
	goto b
at:
	fe = 6
	goto au
av:
	fg = 6
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if h5&64 != 0 {
		goto b9
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = h6 + 1
	fi = 262
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fi
	h7 = *(*int32)(unsafe.Add(a, _consts[20]))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+264))
	h9 = Fn11284(m, z, h8, b+16)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto ay
b9:
	fi = 6
	goto ca
az:
	cY = cX << 3
	fj = cX
cb:
	ic = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	fk = ic + cY
	bt = *(*int32)(unsafe.Add(a, uint32(fk+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	id = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+4)))
	if id&64 != 0 {
		goto cc
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ie + 1
	fl = 262
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fl
	ig = *(*int32)(unsafe.Add(a, uint32(fk)))
	ih = Fn11283(m, z, ig, b+32)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	fm = fj + 1
	ij = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(fm) < uint32(ij) {
		cY = cY + 8
		fj = fm
		goto cb
	}
	goto aA
cc:
	fl = 6
	goto cd
aB:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	fY = z
	goto aD
aC:
	il = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(bu))) = il
	if aS&1 != 0 {
		cZ = 9036245
		goto Y
	}
	if aS&2 != 0 {
		cZ = 9032539
		goto Y
	}
	if aS&268435456 != 0 {
		goto ce
	}
	fn = 9032753
cf:
	cZ = fn
Y:
	Fn11869(m, 0, cZ, bu)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	goto d
ce:
	fn = 9034357
	goto cf
y:
	fo = *(*int32)(unsafe.Add(a, uint32(q)+252))
	if fo == 0 {
		goto cg
	}
	iU = m.T0[fo].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = iU
ch:
	goto d
cg:
	am = Fn11597(m, q)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if z != 0 {
		goto ci
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if bA == 0 {
		goto d
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+19)))
	if iN&2 == 0 {
		goto Z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(q)+176))
	if fy == 0 {
		goto Z
	}
	iO = *(*int32)(unsafe.Add(a, _consts[22]))
	iP = *(*int32)(unsafe.Add(a, uint32(iO+fy)))
	fz = iP
cj:
	c0 = am + 32
	bB = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = bB + bA<<4
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if iQ != 1 {
		goto ck
	}
	fH = bA & 3
	if fH != 0 {
		goto cl
	}
	fN = c0
	fO = bB
cm:
	if uint32((bA-1)&268435455) < 3 {
		goto d
	}
	C = fN
	D = fO
cn:
	jo = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(C))) = jp
	fP = 24
	jq = *(*int64)(unsafe.Add(a, uint32(D+fP)))
	*(*int64)(unsafe.Add(a, uint32(C+fP))) = jq
	fQ = 16
	jr = *(*int64)(unsafe.Add(a, uint32(D+fQ)))
	*(*int64)(unsafe.Add(a, uint32(C+fQ))) = jr
	fR = 40
	js = *(*int64)(unsafe.Add(a, uint32(D+fR)))
	*(*int64)(unsafe.Add(a, uint32(C+fR))) = js
	fS = 32
	jt = *(*int64)(unsafe.Add(a, uint32(D+fS)))
	*(*int64)(unsafe.Add(a, uint32(C+fS))) = jt
	fT = 48
	ju = *(*int64)(unsafe.Add(a, uint32(D+fT)))
	*(*int64)(unsafe.Add(a, uint32(C+fT))) = ju
	fU = 56
	jv = *(*int64)(unsafe.Add(a, uint32(D+fU)))
	*(*int64)(unsafe.Add(a, uint32(C+fU))) = jv
	fV = -64
	fW = D - fV
	if fW != fA {
		C = C - fV
		D = fW
		goto cn
	}
	goto d
ci:
	iq = m.G0
	U = iq - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = z
	ir = *(*int32)(unsafe.Add(a, uint32(am)+16))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+24))
	if is == 0 {
		goto aa
	}
	fp = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if fp == 0 {
		goto aa
	}
	it = *(*int32)(unsafe.Add(a, uint32(z)+16))
	V = it
	fq = fp * 24
co:
	bv = V + 8
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if iu == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(am)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(V+20)))
	iv = m.G0
	fr = iv - 16
	m.G0 = fr
	iw = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if iw != 0 {
		goto cp
	}
cq:
	ft = 0
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+16)))
	if ix != 0 {
		r = ft
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if iy == 0 {
		r = ft
		goto e
	}
	r = -1
e:
	m.G0 = fr + 16
	if 4294967293 < uint32(r-1) {
		goto i
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if iF&16 != 0 {
		goto i
	}
	iG = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = am + iG
	iH = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if iH&33554431 != 0 {
		goto cr
	}
	jl = *(*int64)(unsafe.Add(a, uint32(V)))
	iM = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = iM
	*(*int64)(unsafe.Add(a, uint32(aU))) = jl
cs:
	*(*int32)(unsafe.Add(a, uint32(V))) = aU
	*(*int32)(unsafe.Add(a, uint32(bv))) = 12
i:
	fw = 24
	fx = fq - fw
	if fx != 0 {
		V = V + fw
		fq = fx
		goto co
	}
aa:
	m.G0 = U + 16
	goto ch
ct:
	aT = *(*int32)(unsafe.Add(a, uint32(fs)))
	by = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if by&14 == 0 {
		goto q
	}
	fu = *(*int32)(unsafe.Add(a, _consts[23]))
	if fu == 0 {
		goto cu
	}
	bz = fu
cv:
	iA = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if iA == bz {
		goto q
	}
	if by&8 != 0 {
		goto cw
	}
cx:
	if by&4 != 0 {
		goto cy
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	iE = Fn11543(m, iD, bz)
	a = m.M
	if iE == 0 {
		goto ab
	}
q:
	r = aT
	goto e
cp:
	fs = Fn11323(m, bw+88, bx)
	a = m.M
	if fs != 0 {
		goto ct
	}
	goto cq
ab:
	r = -1
	goto e
cu:
	iz = Fn10026(m)
	a = m.M
	bz = iz
	goto cv
cw:
	fv = Fn11542(m, bz, bw, bx)
	a = m.M
	if fv != 0 {
		goto cz
	}
	if by&1 != 0 {
		goto q
	}
	goto cx
cz:
	r = fv
	goto e
cy:
	iB = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if iB != bw {
		r = 0
		goto e
	}
	goto ab
cr:
	jj = *(*int64)(unsafe.Add(a, uint32(V)))
	iI = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = iI
	*(*int64)(unsafe.Add(a, uint32(U))) = jj
	iJ = Fn10065(m, r, U, 0)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if iJ == 0 {
		goto i
	}
	iL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = iL
	jk = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = jk
	goto cs
Z:
	fz = q + 32
	goto cj
ck:
	an = c0
	ao = bB
cA:
	fB = 4
	iR = *(*int32)(unsafe.Add(a, uint32(ao+fB)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	fC = 8
	fD = *(*int32)(unsafe.Add(a, uint32(ao+fC)))
	*(*int32)(unsafe.Add(a, uint32(an+fC))) = fD
	*(*int32)(unsafe.Add(a, uint32(an+fB))) = iR
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if fD&65280 != 0 {
		goto cB
	}
cC:
	fE = 12
	iT = *(*int32)(unsafe.Add(a, uint32(ao+fE)))
	*(*int32)(unsafe.Add(a, uint32(an+fE))) = iT
	fF = 16
	fG = ao + fF
	if fG != fA {
		an = an + fF
		ao = fG
		goto cA
	}
	goto d
cB:
	iS = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = iS + 1
	goto cC
cl:
	bC = c0
	fI = fH
	bD = bB
cD:
	jm = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = jn
	fJ = 16
	fK = bC + fJ
	fL = bD + fJ
	fM = fI - 1
	if fM != 0 {
		bC = fK
		fI = fM
		bD = fL
		goto cD
	}
	fN = fK
	fO = fL
	goto cm
aF:
	i1 = Fn11765(m, O)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c2 = i2
	goto aG
aH:
	bG = 0
	goto A
aJ:
	bG = 0
	goto A
aK:
	ap = *(*int32)(unsafe.Add(a, uint32(bG)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if uint32(c7) < uint32(i7) {
		goto cE
	}
cF:
	gc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if gc != 0 {
		O = gc
		f0 = ap
		goto aE
	}
	gd = ap
	goto aL
cE:
	c8 = c7 << 3
	f8 = c7
cG:
	i8 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	f9 = i8 + c8
	bH = *(*int32)(unsafe.Add(a, uint32(f9+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if i9&64 != 0 {
		goto cH
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ja + 1
	ga = 262
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ga
	jb = *(*int32)(unsafe.Add(a, uint32(f9)))
	jc = Fn11283(m, fY, jb, b+32)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	gb = f8 + 1
	je = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if uint32(gb) < uint32(je) {
		c8 = c8 + 8
		f8 = gb
		goto cG
	}
	goto cF
cH:
	ga = 6
	goto cI
}
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, hE, q, G, cU, hF, aL, hG, hH, cV, cW, hI, Q, aM, hJ, hK int32
	var cX, cY, hL, R, cZ, c0, af, c1, hM, c2, hN, hO, hP, S, aN, hQ int32
	var hR, c3, c4, hS, H, aO, hT, hU, c5, c6, hV, K, c7, c8, c9, da int32
	var db, hW, L, dc, dd, de, df, dg, hX, dh, di, dj, x, y, z, A int32
	var hY, aP, aQ, aR, dk, dl, hZ, h0, h1, dm, h2, aS, dn, do, dp, dq int32
	var h3, aT, dr, h4, ds, dt, h5, du, dv, dw, g, d, e, f, r, s int32
	var t, h6, h7, i, dx, h8, aU, aV, aW, dy, dz, h9, ia, ib, dA, ic int32
	var aX, dB, dC, dD, dE, id, aY, dF, ie, dG, dH, dI, aZ, a0, dJ, ig int32
	var dK, ih, dL, a1, dM, a2, ii, ij, ik, a3, dN, dO, a4, a5, dP, il int32
	var dQ, im, dR, a6, dS, a7, in, a8, ag, dT, a9, ba, dU, io, dV, ip int32
	var dW, bb, dX, bc, dY, iq, dZ, d0, ir, d1, is, it, T, iu, iv, iw int32
	var ix, iy, iz, U, iA, iB, iC, iD, d2, d3, bd, be, d4, iE, d5, iF int32
	var d6, bf, d7, bg, iG, iH, iI, ah, ai, d8, bh, bi, d9, iJ, ea, iK int32
	var eb, bj, ec, bk, iL, iM, ed, ee, bl, bm, ef, iN, eg, iO, eh, bn int32
	var ei, bo, iP, bp, ej, ek, bq, br, el, iQ, em, iR, en, bs, eo, bt int32
	var iS, iT, ep, iU, eq, iV, iW, V, iX, iY, iZ, i0, bu, bv, bw, er int32
	var es, i1, i2, i3, et, i4, bx, eu, ev, ew, ex, i5, by, ey, i6, i7 int32
	var i8, j, k, l, n, o, p, ez, u, v, w, B, aj, ak, al, am int32
	var an, eA, eB, eC, i9, b, eD, ja, jb, ao, jc, eE, jd, eF, je, eG int32
	var jf, eH, jg, eI, jh, eJ, ji, eK, jj, eL, bz, bA, bB, eM, eN, jk int32
	var jl, jm, eO, jn, bC, eP, eQ, eR, eS, jo, bD, eT, jp, eU, jq, eV int32
	var jr, eW, bE, bF, bG, eX, eY, js, jt, ju, eZ, jv, bH, e0, e1, e2 int32
	var e3, jw, bI, e4, jx, bJ, bK, bL, e5, e6, jy, jz, jA, e7, jB, bM int32
	var e8, e9, fa, fb, jC, bN, fc, jD, fd, fe, ff, bO, bP, fg, jE, fh int32
	var jF, fi, bQ, fj, bR, jG, bS, fk, fl, bT, bU, fm, jH, fn, jI, fo int32
	var bV, fp, bW, jJ, fq, fr, fs, bX, bY, ft, jK, fu, jL, fv, bZ, fw int32
	var b0, b1, b2, b3, fx, fy, jM, jN, jO, fz, jP, b4, fA, fB, fC, fD int32
	var jQ, b5, fE, jR, jS, fF, jT, jU, ap, jV, fG, fH, jW, jX, aq, ar int32
	var jY, jZ, fI, j0, fJ, fK, fL, b6, j1, j2, j3, fM, j4, b7, fN, C int32
	var j5, fO, j6, j7, as, j8, fP, fQ, j9, ka, at, b8, kb, kc, fR, kd int32
	var fS, fT, fU, N, ke, kf, kg, kh, fV, ki, fW, fX, au, O, kj, av int32
	var b9, fY, ca, kk, aw, fZ, kl, km, f0, kn, f1, f2, f3, f4, ko, cb int32
	var kp, kq, f5, kr, ax, W, ks, kt, f6, ku, ay, kv, az, kw, kx, I int32
	var ky, f7, f8, kz, cc, kA, kB, f9, kC, ga, cd, kD, ce, kE, kF, gb int32
	var kG, cf, gc, gd, ge, kH, X, kI, aA, cg, gf, ch, kJ, ci, kK, kL int32
	var gg, kM, gh, gi, gj, gk, kN, gl, kO, kP, gm, P, kQ, Y, kR, kS int32
	var cj, gn, ck, kT, cl, kU, kV, gp, kW, gq, gr, Z, gs, kX, gt, cm int32
	var gu, aB, cn, gv, gw, kY, co, kZ, k0, aC, gx, cp, gy, gz, k1, cq int32
	var cr, gA, cs, k2, k3, k4, gB, k5, gC, gD, k6, k7, ct, gE, cu, k8 int32
	var cv, k9, la, gF, lb, aD, gG, gH, gI, lc, ld, gJ, cw, cx, le, lf int32
	var lg, gK, lh, gL, gM, gN, li, lj, cy, gO, cz, gP, cA, lk, ll, gQ int32
	var lm, ln, aE, aF, gR, gS, gT, lo, cB, cC, lp, lq, gU, lr, gV, gW int32
	var gX, ls, cD, gY, cE, lt, cF, lu, lv, gZ, lw, g0, g1, g2, lx, cG int32
	var g3, cH, ly, cI, lz, lA, g4, lB, cJ, g5, g6, g7, lC, lD, aG, lE int32
	var g8, cK, g9, cL, lF, lG, ha, lH, lI, aH, aI, hb, hc, hd, lJ, cM int32
	var cN, lK, lL, he, lM, hf, hg, hh, hi, J, lN, hj, cO, lO, cP, lP int32
	var lQ, hk, lR, aJ, cQ, hl, hm, hn, ho, aK, lS, aa, hp, lT, hq, lU int32
	var h, hr, D, E, F, hs, lV, ht, lW, hu, lX, hv, lY, hw, lZ, hx int32
	var l3, cR, cS, ab, ac, ad, ae, l4 int32
	var cT, hy, l5, l6, l7, l8, l9, ma, mb, mc, md, me, hz, hA, hB, mf int64
	var mg, mh, mi, mj, mk, ml int64
	var hC, hD float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jT, jY, j2, j6, kb, kf, kE, kK, kR, kU, k3, k9, lf, lk, lp, lu
	_, _, _, _ = lz, lF, lK, lP
	c = 0
	hE = m.G0
	q = hE - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-8) <= 4294967288 {
		goto af
	}
	aL = l0 + 48
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if hG == 6 {
		goto ag
	}
	cV = 1
	cW = Fn9542(m, aL, cV)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if cW == 0 {
		cR = aL
		cS = cV
		goto m
	}
	Q = cW
ah:
	if G == 1 {
		goto ai
	}
	aM = l0 - -64
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if hJ == 6 {
		goto aj
	}
	cX = 2
	cY = Fn9542(m, aM, cX)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if cY == 0 {
		cR = aM
		cS = cX
		goto m
	}
	R = cY
ak:
	if 3 <= uint32(G) {
		goto al
	}
	cZ = R
	c0 = 1
am:
	u = c
	v = c
	w = c
	B = cZ
	aj = c
	ak = c
	al = c
	am = c0
n:
	cT = int64(*(*int32)(unsafe.Add(a, uint32(q)+44)))
	an = 1
	eA = al & an
	eB = aj & an
	eC = l2 ^ an
	i9 = m.G0
	b = i9 - 112
	m.G0 = b
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eD
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hy
	ja = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ja == eD {
		goto an
	}
	ao = Q + 16
	jc = Fn27950(m, ao, 9298533)
	a = m.M
	eE = jc + ao
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if jd != 0 {
		goto ao
	}
	eF = 0
ap:
	if eF != 0 {
		goto aq
	}
	if B == 0 {
		goto o
	}
	if eC != 0 {
		goto o
	}
	eG = B + 16
	jf = Fn27950(m, eG, 9298534)
	a = m.M
	eH = jf + eG
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if jg != 0 {
		goto ar
	}
	eI = 0
as:
	if eI == 0 {
		goto o
	}
	Fn9533(m, 2, 9284340, 0)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	h = -1
b:
	m.G0 = b + 112
	if h != 0 {
		goto at
	}
	hr = 3
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = hr
	if am != 0 {
		goto d
	}
	D = u
	E = v
	F = w
q:
	if F == 0 {
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hs&64 != 0 {
		goto h
	}
	lV = *(*int32)(unsafe.Add(a, uint32(F)))
	ht = lV - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ht
	if ht != 0 {
		goto h
	}
	if hs&128 != 0 {
		goto av
	}
	Fn9438(m, F)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
h:
	if E == 0 {
		goto i
	}
	hu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if hu&64 != 0 {
		goto i
	}
	lX = *(*int32)(unsafe.Add(a, uint32(E)))
	hv = lX - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = hv
	if hv != 0 {
		goto i
	}
	if hu&128 != 0 {
		goto aw
	}
	Fn9438(m, E)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
i:
	if D == 0 {
		goto d
	}
	hw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if hw&64 != 0 {
		goto d
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(D)))
	hx = lZ - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = hx
	if hx != 0 {
		goto d
	}
	if hw&128 != 0 {
		goto ax
	}
	Fn9438(m, D)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
d:
	m.G0 = q + 48
	return
f:
	Fn9525(m, ab, ae, 0, ad, ac)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto d
af:
	cU = 1
	Fn9524(m, cU, 7)
	a = m.M
	hF = m.ExcPending
	if hF == 0 {
		ab = cU
		ac = c
		ad = c
		ae = c
		goto f
	}
a:
	return
m:
	ab = 9
	ac = cR
	ad = 4
	ae = cS
	goto f
ag:
	hH = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = hH
	goto ah
al:
	af = l0 + 80
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if c1 != 7 {
		goto ay
	}
	hP = *(*int32)(unsafe.Add(a, uint32(af)))
	S = hP
az:
	if G == 3 {
		x = c
		y = c
		z = c
		A = c
		goto e
	}
	aN = l0 + 96
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if hQ == 6 {
		goto aA
	}
	c3 = 4
	c4 = Fn9542(m, aN, c3)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	if c4 != 0 {
		H = c4
		goto r
	}
	ab = 9
	ac = aN
	ad = c3
	ae = 4
	goto f
ai:
	cZ = c
	c0 = 1
	goto am
aj:
	hK = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = hK
	goto ak
s:
	S = 0
	goto az
ay:
	if c1 == 4 {
		goto aB
	}
	c2 = 3
	hN = Fn9548(m, af, q+44, c2)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if hN != 0 {
		goto s
	}
	ab = 9
	ac = af
	ad = 8
	ae = c2
	goto f
aB:
	hM = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = hM
	goto s
e:
	if S == 0 {
		goto aC
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(hY) {
		goto aD
	}
	ds = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if ds == 0 {
		goto aE
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	du = 0
	dv = du
	dw = ds
	g = h5
	d = c
	e = x
	f = y
	r = du
	s = z
	t = A
aF:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if h6&4 != 0 {
		goto aG
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	i = h7
	dx = g + 24
aH:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if h8 == 0 {
		j = d
		k = e
		l = f
		n = r
		o = s
		p = t
		goto c
	}
	if i == 0 {
		goto aI
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dG == 7 {
		goto aJ
	}
	a3 = dG
aK:
	if a3 == 4 {
		goto aL
	}
	a8 = a3
aM:
	if a8 != 6 {
		ah = a8
		goto p
	}
	ag = i + 16
	dT = 8675213
	if ag == dT {
		goto aN
	}
	a9 = ag
	ba = dT
	dU = 6
aO:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(io)+uint32(_consts[21]))))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+uint32(_consts[21]))))
	if dV == dW {
		goto aP
	}
	bc = dV - dW
t:
	if bc != 0 {
		goto aQ
	}
	if e == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dY&64 != 0 {
		goto j
	}
	iq = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = iq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto j
	}
	if dY&128 == 0 {
		goto aR
	}
	Fn27978(m, e)
	a = m.M
j:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if iz == 6 {
		goto aS
	}
	iC = Fn11646(m, g)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	j = d
	k = iC
	l = f
	n = r
	o = s
	p = t
c:
	ez = dw - 1
	if ez != 0 {
		dv = i
		dw = ez
		g = dx
		d = j
		e = k
		f = l
		r = n
		s = o
		t = p
		goto aF
	}
	u = j
	v = k
	w = l
	B = R
	aj = n
	ak = o
	al = p
	am = 0
	goto n
r:
	if uint32(G) < 5 {
		x = c
		y = H
		z = c
		A = c
		goto e
	}
	aO = l0 + 112
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if hT == 6 {
		goto aT
	}
	c5 = 5
	c6 = Fn9542(m, aO, c5)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if c6 == 0 {
		cR = aO
		cS = c5
		goto m
	}
	K = c6
aU:
	if G == 5 {
		x = K
		y = H
		z = c
		A = c
		goto e
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if c7 == 3 {
		L = 1
		goto u
	}
	c8 = 2
	if c7 != c8 {
		goto aV
	}
	L = 0
u:
	if G != 7 {
		x = K
		y = H
		z = c
		A = L
		goto e
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if dc == 3 {
		goto aW
	}
	dd = 2
	if dc == dd {
		x = K
		y = H
		z = c
		A = L
		goto e
	}
	de = 7
	df = l0 + 144
	dg = Fn9545(m, df, de)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if dg != 2 {
		goto aX
	}
	dh = df
	di = dd
	dj = de
aY:
	ab = 9
	ac = dh
	ad = di
	ae = dj
	goto f
aA:
	hR = *(*int32)(unsafe.Add(a, uint32(aN)))
	H = hR
	goto r
aT:
	hU = *(*int32)(unsafe.Add(a, uint32(aO)))
	K = hU
	goto aU
aX:
	x = K
	y = H
	z = base.B2i32(dg != 0)
	A = L
	goto e
aV:
	c9 = 6
	da = l0 + 128
	db = Fn9545(m, da, c9)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if db == 2 {
		dh = da
		di = c8
		dj = c9
		goto aY
	}
	L = base.B2i32(db != 0)
	goto u
aW:
	x = K
	y = H
	z = 1
	A = L
	goto e
aC:
	u = c
	v = x
	w = y
	B = R
	aj = 0
	ak = z
	al = A
	am = 1
	goto n
aD:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	if aQ == aP {
		aT = aP
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if dk == 1 {
		dq = aR
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+24)))
	if hZ&252 == 204 {
		goto aZ
	}
	aS = aR
	dn = dk
a0:
	switch dn - 1 {
	case 0:
		dq = aS
		goto w
	case 1:
		goto a1
	default:
		aT = aP
	}
v:
	dr = aT
a2:
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	Fn11872(m, 8413916, q)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto d
w:
	h3 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	aT = h3 + 16
	goto v
a1:
	do = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if do != 0 {
		goto a3
	}
	dp = 8675452
a4:
	dr = dp
	goto a2
aZ:
	h0 = *(*int32)(unsafe.Add(a, _consts[25]))
	h1 = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(h0+h1<<2)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	aS = dm
	dn = h2
	goto a0
a3:
	dp = do + 16
	goto a4
aE:
	dt = 0
	u = c
	v = x
	w = y
	B = R
	aj = dt
	ak = z
	al = A
	am = dt
	goto n
aG:
	i = dv
	dx = g + 16
	goto aH
aI:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[24]))
	if aV == aU {
		aY = aU
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dy == 1 {
		dE = aW
		goto y
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aV)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+24)))
	if h9&252 == 204 {
		goto a5
	}
	aX = aW
	dB = dy
a6:
	switch dB - 1 {
	case 0:
		dE = aX
		goto y
	case 1:
		goto a7
	default:
		aY = aU
	}
x:
	dF = aY
a8:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dF
	Fn11873(m, 8496733, q+16)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	D = d
	E = e
	F = f
	goto q
y:
	id = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	aY = id + 16
	goto x
a7:
	dC = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if dC != 0 {
		goto a9
	}
	dD = 8675452
ba:
	dF = dD
	goto a8
a5:
	ia = *(*int32)(unsafe.Add(a, _consts[25]))
	ib = *(*int32)(unsafe.Add(a, uint32(dz)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(ia+ib<<2)))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	aX = dA
	dB = ic
	goto a6
a9:
	dD = dC + 16
	goto ba
bb:
	i7 = Fn11633(m, g, 0)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = i7
	j = d
	k = e
	l = f
	n = r
	o = s
	p = t
	goto c
aJ:
	dH = i + 16
	dI = 8544516
	if dH == dI {
		goto bc
	}
	aZ = dH
	a0 = dI
	dJ = 7
bd:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ig)+uint32(_consts[21]))))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ih)+uint32(_consts[21]))))
	if dK == dL {
		goto be
	}
	a2 = dK - dL
z:
	if a2 == 0 {
		goto bf
	}
	ik = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = ik
	goto aK
bc:
	a2 = 0
	goto z
bg:
	a2 = 0
	goto z
be:
	a1 = 1
	dM = dJ - a1
	if dM != 0 {
		aZ = aZ + a1
		a0 = a0 + a1
		dJ = dM
		goto bd
	}
	goto bg
bf:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ii != 4 {
		goto bb
	}
	ij = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = ij
	j = d
	k = e
	l = f
	n = r
	o = s
	p = t
	goto c
p:
	if ah != 8 {
		bp = ah
		goto A
	}
	ai = i + 16
	d8 = 8401484
	if ai == d8 {
		goto bh
	}
	bh = ai
	bi = d8
	d9 = 8
bi:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[21]))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(iK)+uint32(_consts[21]))))
	if ea == eb {
		goto bj
	}
	bk = ea - eb
B:
	if bk == 0 {
		goto bk
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ed != 8 {
		bp = ed
		goto A
	}
	ee = 8786856
	if ai == ee {
		goto bl
	}
	bl = ai
	bm = ee
	ef = 8
bm:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[21]))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+uint32(_consts[21]))))
	if eg == eh {
		goto bn
	}
	bo = eg - eh
C:
	if bo == 0 {
		goto bo
	}
	iP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = iP
A:
	if bp != 11 {
		goto D
	}
	ej = i + 16
	ek = 8920470
	if ej == ek {
		goto bp
	}
	bq = ej
	br = ek
	el = 11
bq:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[21]))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[21]))))
	if em == en {
		goto br
	}
	bt = em - en
E:
	if bt != 0 {
		goto D
	}
	iS = Fn11659(m, g)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	j = d
	k = e
	l = f
	n = iS
	o = s
	p = t
	goto c
aQ:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d2 != 6 {
		ah = d2
		goto p
	}
	d3 = 8805228
	if ag == d3 {
		goto bs
	}
	bd = ag
	be = d3
	d4 = 6
bt:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+uint32(_consts[21]))))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+uint32(_consts[21]))))
	if d5 == d6 {
		goto bu
	}
	bg = d5 - d6
F:
	if bg == 0 {
		goto bv
	}
	iI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = iI
	goto p
aR:
	Fn9438(m, e)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto j
bw:
	if f == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d0&64 != 0 {
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(f)))
	d1 = ir - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		goto k
	}
	if d0&128 != 0 {
		goto bx
	}
	Fn9438(m, f)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
k:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if it == 6 {
		goto by
	}
	iw = Fn11646(m, g)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	j = d
	k = e
	l = iw
	n = r
	o = s
	p = t
	goto c
aL:
	dN = i + 16
	dO = 8738387
	if dN == dO {
		goto bz
	}
	a4 = dN
	a5 = dO
	dP = 4
bA:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[21]))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(im)+uint32(_consts[21]))))
	if dQ == dR {
		goto bB
	}
	a7 = dQ - dR
G:
	if a7 == 0 {
		goto bw
	}
	in = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = in
	goto aM
bz:
	a7 = 0
	goto G
bC:
	a7 = 0
	goto G
bB:
	a6 = 1
	dS = dP - a6
	if dS != 0 {
		a4 = a4 + a6
		a5 = a5 + a6
		dP = dS
		goto bA
	}
	goto bC
aN:
	bc = 0
	goto t
bD:
	bc = 0
	goto t
aP:
	bb = 1
	dX = dU - bb
	if dX != 0 {
		a9 = a9 + bb
		ba = ba + bb
		dU = dX
		goto aO
	}
	goto bD
bx:
	Fn27978(m, f)
	a = m.M
	goto k
by:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if iu&64 != 0 {
		j = d
		k = e
		l = T
		n = r
		o = s
		p = t
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = iv + 1
	j = d
	k = e
	l = T
	n = r
	o = s
	p = t
	goto c
aS:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if iA&64 != 0 {
		j = d
		k = U
		l = f
		n = r
		o = s
		p = t
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = iB + 1
	j = d
	k = U
	l = f
	n = r
	o = s
	p = t
	goto c
bs:
	bg = 0
	goto F
bE:
	bg = 0
	goto F
bu:
	bf = 1
	d7 = d4 - bf
	if d7 != 0 {
		bd = bd + bf
		be = be + bf
		d4 = d7
		goto bt
	}
	goto bE
bv:
	iG = Fn11659(m, g)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	j = d
	k = e
	l = f
	n = r
	o = s
	p = iG
	goto c
D:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[24]))
	if bv == bu {
		by = bu
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if er == 1 {
		ex = bw
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(bv)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(es)+24)))
	if i1&252 == 204 {
		goto bF
	}
	bx = bw
	eu = er
bG:
	switch eu - 1 {
	case 0:
		ex = bx
		goto I
	case 1:
		goto bH
	default:
		by = bu
	}
H:
	ey = by
bI:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = ey
	Fn11873(m, 8890954, q+32)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	D = d
	E = e
	F = f
	goto q
bo:
	if d == 0 {
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ep&64 != 0 {
		goto l
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = iU - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eq
	if eq != 0 {
		goto l
	}
	if ep&128 != 0 {
		goto bJ
	}
	Fn9438(m, d)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
l:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if iW == 6 {
		goto bK
	}
	iZ = Fn11646(m, g)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	j = iZ
	k = e
	l = f
	n = r
	o = s
	p = t
	goto c
bh:
	bk = 0
	goto B
bL:
	bk = 0
	goto B
bj:
	bj = 1
	ec = d9 - bj
	if ec != 0 {
		bh = bh + bj
		bi = bi + bj
		d9 = ec
		goto bi
	}
	goto bL
bk:
	iL = Fn11659(m, g)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	j = d
	k = e
	l = f
	n = r
	o = iL
	p = t
	goto c
bl:
	bo = 0
	goto C
bM:
	bo = 0
	goto C
bn:
	bn = 1
	ei = ef - bn
	if ei != 0 {
		bl = bl + bn
		bm = bm + bn
		ef = ei
		goto bm
	}
	goto bM
bp:
	bt = 0
	goto E
bN:
	bt = 0
	goto E
br:
	bs = 1
	eo = el - bs
	if eo != 0 {
		bq = bq + bs
		br = br + bs
		el = eo
		goto bq
	}
	goto bN
bJ:
	Fn27978(m, d)
	a = m.M
	goto l
bK:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if iX&64 != 0 {
		j = V
		k = e
		l = f
		n = r
		o = s
		p = t
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = iY + 1
	j = V
	k = e
	l = f
	n = r
	o = s
	p = t
	goto c
I:
	i5 = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	by = i5 + 16
	goto H
bH:
	ev = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if ev != 0 {
		goto bO
	}
	ew = 8675452
bP:
	ey = ew
	goto bI
bF:
	i2 = *(*int32)(unsafe.Add(a, _consts[25]))
	i3 = *(*int32)(unsafe.Add(a, uint32(es)+16))
	et = *(*int32)(unsafe.Add(a, uint32(i2+i3<<2)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	bx = et
	eu = i4
	goto bG
bO:
	ew = ev + 16
	goto bP
an:
	Fn9538(m, 1)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	h = -1
	goto b
ao:
	eF = eE
	goto ap
aq:
	Fn9533(m, 1, 9284406, 0)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	h = -1
	goto b
o:
	if w == 0 {
		goto J
	}
	eJ = w + 16
	ji = Fn27950(m, eJ, 9298534)
	a = m.M
	eK = ji + eJ
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if jj != 0 {
		goto bQ
	}
	eL = 0
bR:
	if eL == 0 {
		goto J
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[24]))
	if bA == bz {
		bD = bz
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eM == 1 {
		eS = bB
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bA)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+24)))
	if jk&252 == 204 {
		goto bS
	}
	bC = bB
	eP = eM
bT:
	switch eP - 1 {
	case 0:
		eS = bC
		goto L
	case 1:
		goto bU
	default:
		bD = bz
	}
K:
	eT = bD
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eT
	Fn11873(m, 9284320, b+48)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	h = -1
	goto b
ar:
	eI = eH
	goto as
J:
	if v == 0 {
		goto M
	}
	eU = v + 16
	jq = Fn27950(m, eU, 9298534)
	a = m.M
	eV = jq + eU
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if jr != 0 {
		goto bW
	}
	eW = 0
bX:
	if eW == 0 {
		goto M
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[24]))
	if bF == bE {
		bI = bE
		goto N
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if eX == 1 {
		e3 = bG
		goto O
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bF)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+24)))
	if js&252 == 204 {
		goto bY
	}
	bH = bG
	e0 = eX
bZ:
	switch e0 - 1 {
	case 0:
		e3 = bH
		goto O
	case 1:
		goto b0
	default:
		bI = bE
	}
N:
	e4 = bI
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e4
	Fn11873(m, 9284232, b+32)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	h = -1
	goto b
bQ:
	eL = eK
	goto bR
L:
	jo = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	bD = jo + 16
	goto K
bU:
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if eQ != 0 {
		goto b2
	}
	eR = 8675452
b3:
	eT = eR
	goto bV
bS:
	jl = *(*int32)(unsafe.Add(a, _consts[25]))
	jm = *(*int32)(unsafe.Add(a, uint32(eN)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(jl+jm<<2)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bC = eO
	eP = jn
	goto bT
b2:
	eR = eQ + 16
	goto b3
M:
	if eA != 0 {
		goto P
	}
	if eB == 0 {
		goto P
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[24]))
	if bK == bJ {
		bN = bJ
		goto Q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if e5 == 1 {
		fb = bL
		goto R
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+24)))
	if jy&252 == 204 {
		goto b4
	}
	bM = bL
	e8 = e5
b5:
	switch e8 - 1 {
	case 0:
		fb = bM
		goto R
	case 1:
		goto b6
	default:
		bN = bJ
	}
Q:
	fc = bN
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fc
	Fn11873(m, 8646252, b+16)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	h = -1
	goto b
bW:
	eW = eV
	goto bX
O:
	jw = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	bI = jw + 16
	goto N
b0:
	e1 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if e1 != 0 {
		goto b8
	}
	e2 = 8675452
b9:
	e4 = e2
	goto b1
bY:
	jt = *(*int32)(unsafe.Add(a, _consts[25]))
	ju = *(*int32)(unsafe.Add(a, uint32(eY)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(jt+ju<<2)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	bH = eZ
	e0 = jv
	goto bZ
b8:
	e2 = e1 + 16
	goto b9
P:
	if u == 0 {
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	switch fd {
	case 0:
		goto g
	default:
		bS = fd
	case 6:
		goto ca
	}
cb:
	if bS == 3 {
		goto cc
	}
	fq = bS
cd:
	if fq == 4 {
		goto ce
	}
cf:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b2 == b1 {
		b5 = b1
		goto S
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if fx == 1 {
		fD = b3
		goto T
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b2)))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+24)))
	if jM&252 == 204 {
		goto cg
	}
	b4 = b3
	fA = fx
ch:
	switch fA - 1 {
	case 0:
		fD = b4
		goto T
	case 1:
		goto ci
	default:
		b5 = b1
	}
S:
	fE = b5
cj:
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	Fn11873(m, 9285946, b)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	h = -1
	goto b
R:
	jC = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	bN = jC + 16
	goto Q
b6:
	e9 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if e9 != 0 {
		goto ck
	}
	fa = 8675452
cl:
	fc = fa
	goto b7
b4:
	jz = *(*int32)(unsafe.Add(a, _consts[25]))
	jA = *(*int32)(unsafe.Add(a, uint32(e6)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(jz+jA<<2)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	bM = e7
	e8 = jB
	goto b5
ck:
	fa = e9 + 16
	goto cl
g:
	if B != 0 {
		goto cm
	}
cn:
	fF = 12
	jT = Fn11736(m, b+56, fF, 0)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	fG = 12
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = fG
	fH = ap + jV
	jW = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(fH)+24)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l5 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(fH)+16)) = l5
	aq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ar = aq + fG
	if uint32(jX) <= uint32(ar) {
		goto co
	}
	fJ = ap
	fK = fF
cp:
	if aq != 0 {
		goto cq
	}
cr:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = ar
	b6 = aq + 70
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(j1) <= uint32(b6) {
		goto cs
	}
	b7 = fL
	fN = ar
ct:
	*(*int32)(unsafe.Add(a, uint32(b7)+12)) = b6
	C = b7 + fN
	j5 = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(C)+72)) = uint16(j5)
	l6 = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(C)+64)) = l6
	l7 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(C)+56)) = l7
	l8 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = l8
	l9 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = l9
	ma = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = ma
	mb = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = mb
	mc = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = mc
U:
	if w == 0 {
		goto V
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if k7 == 0 {
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ct == 0 {
		goto cu
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	cu = gE + 7
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cu) < uint32(k8) {
		aD = cu
		gG = ct
		gH = gE
		goto cv
	}
	cv = cu
cw:
	k9 = Fn11736(m, b+56, cv, 0)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lb = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	aD = cv
	gG = gF
	gH = lb
cv:
	gI = gG + gH
	lc = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(gI)+19)) = lc
	ld = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(gI)+16)) = ld
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = aD
	cw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cx = cw + aD
	le = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(le) <= uint32(cx) {
		goto cx
	}
	gL = aD
	gM = gJ
cy:
	if cw != 0 {
		goto cz
	}
cA:
	li = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(li)+12)) = cx
V:
	if v == 0 {
		goto W
	}
	lj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if lj == 0 {
		goto W
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cy == 0 {
		goto cB
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	cz = gO + 9
	gP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cz) < uint32(gP) {
		aE = cy
		aF = cz
		gR = gO
		gS = gP
		goto cC
	}
	cA = cz
cD:
	lk = Fn11736(m, b+56, cA, 0)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lm = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aE = gQ
	aF = cA
	gR = lm
	gS = ln
cC:
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aF
	gT = aE + gR
	lo = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*uint8)(unsafe.Add(a, uint32(gT)+24)) = uint8(lo)
	mh = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(gT)+16)) = mh
	cB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cC = cB + aF
	if uint32(gS) <= uint32(cC) {
		goto cE
	}
	gV = aE
	gW = aF
cF:
	if cB != 0 {
		goto cG
	}
cH:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ls)+12)) = cC
W:
	if eA != 0 {
		goto cI
	}
cJ:
	if ak&an != 0 {
		goto cK
	}
cL:
	if u == 0 {
		goto cM
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if lE == 0 {
		J = aG
		goto X
	}
	if aG == 0 {
		goto cN
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	cK = g8 + 11
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cK) < uint32(g9) {
		aH = aG
		aI = cK
		hb = g8
		hc = g9
		goto cO
	}
	cL = cK
cP:
	lF = Fn11736(m, b+56, cL, 0)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lH = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aH = ha
	aI = cL
	hb = lH
	hc = lI
cO:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aI
	hd = aH + hb
	lJ = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(hd)+23)) = lJ
	mj = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(hd)+16)) = mj
	cM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cN = cM + aI
	if uint32(hc) <= uint32(cN) {
		goto cQ
	}
	hf = aH
	hg = aI
cR:
	if cM != 0 {
		goto cS
	}
cT:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(hi)+12)) = cN
	J = hi
X:
	if eB == 0 {
		goto cU
	}
	if J == 0 {
		goto cV
	}
	hj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cO = hj + 13
	lO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cO) < uint32(lO) {
		aJ = J
		cQ = cO
		hl = hj
		goto cW
	}
	cP = cO
cX:
	lP = Fn11736(m, b+56, cP, 0)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lR = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	aJ = hk
	cQ = cP
	hl = lR
cW:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cQ
	hm = aJ + hl
	mk = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(hm)+21)) = mk
	ml = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(hm)+16)) = ml
	hn = aJ
	ho = cQ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hn + 16
	aK = Fn9096(m, 1, b - -64)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hp = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if hp&64 != 0 {
		h = aK
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aa)))
	hq = lT - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hq
	if hq != 0 {
		h = aK
		goto b
	}
	if hp&128 != 0 {
		goto cZ
	}
	Fn9438(m, aa)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	h = aK
	goto b
ca:
	fe = u + 16
	ff = 8488191
	if fe == ff {
		goto c0
	}
	bO = fe
	bP = ff
	fg = 6
c1:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+uint32(_consts[21]))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[21]))))
	if fh == fi {
		goto c2
	}
	bR = fh - fi
Y:
	if bR == 0 {
		goto g
	}
	jG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bS = jG
	goto cb
c0:
	bR = 0
	goto Y
c3:
	bR = 0
	goto Y
c2:
	bQ = 1
	fj = fg - bQ
	if fj != 0 {
		bO = bO + bQ
		bP = bP + bQ
		fg = fj
		goto c1
	}
	goto c3
cc:
	fk = u + 16
	fl = 8421341
	if fk == fl {
		goto c4
	}
	bT = fk
	bU = fl
	fm = 3
c5:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[21]))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[21]))))
	if fn == fo {
		goto c6
	}
	bW = fn - fo
Z:
	if bW == 0 {
		goto g
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fq = jJ
	goto cd
c4:
	bW = 0
	goto Z
c7:
	bW = 0
	goto Z
c6:
	bV = 1
	fp = fm - bV
	if fp != 0 {
		bT = bT + bV
		bU = bU + bV
		fm = fp
		goto c5
	}
	goto c7
ce:
	fr = u + 16
	fs = 8817694
	if fr == fs {
		goto c8
	}
	bX = fr
	bY = fs
	ft = 4
c9:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+uint32(_consts[21]))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[21]))))
	if fu == fv {
		goto da
	}
	b0 = fu - fv
aa:
	if b0 == 0 {
		goto g
	}
	goto cf
c8:
	b0 = 0
	goto aa
db:
	b0 = 0
	goto aa
da:
	bZ = 1
	fw = ft - bZ
	if fw != 0 {
		bX = bX + bZ
		bY = bY + bZ
		ft = fw
		goto c9
	}
	goto db
T:
	jQ = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	b5 = jQ + 16
	goto S
ci:
	fB = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if fB != 0 {
		goto dc
	}
	fC = 8675452
dd:
	fE = fC
	goto cj
cg:
	jN = *(*int32)(unsafe.Add(a, _consts[25]))
	jO = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(jN+jO<<2)))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	b4 = fz
	fA = jP
	goto ch
dc:
	fC = fB + 16
	goto dd
de:
	fO = 12
	j6 = Fn11736(m, b+56, fO, 0)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j8 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	fP = 12
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = fP
	fQ = as + j8
	j9 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(fQ)+24)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(b)+60))
	md = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(fQ)+16)) = md
	at = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b8 = at + fP
	if uint32(ka) <= uint32(b8) {
		goto df
	}
	fS = as
	fT = fO
dg:
	if at != 0 {
		goto dh
	}
di:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = b8
	N = at + 13
	ke = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(ke) <= uint32(N) {
		goto dj
	}
	fV = fU
dk:
	ki = 61
	*(*uint8)(unsafe.Add(a, uint32(N+fV+15))) = uint8(ki)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(fW)+12)) = N
	fX = B + 16
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if eC != 0 {
		goto dl
	}
	ay = N + au
	kv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(kv) <= uint32(ay) {
		goto dm
	}
	f7 = N
	f8 = fW
dn:
	if au != 0 {
		goto do
	}
dp:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(kz)+12)) = ay
dq:
	if cT <= 0 {
		goto U
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cc != 0 {
		goto dr
	}
	ce = 10
ds:
	kE = Fn11736(m, b+56, ce, 0)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kG = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cf = gb
	gc = ce
	gd = kG
dt:
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = gc
	ge = cf + gd
	kH = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(ge)+24)) = uint16(kH)
	me = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(ge)+16)) = me
	X = Fn121(m, 9017835, 21, cT, 0)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cg != 0 {
		goto du
	}
	ci = aA
dv:
	kK = Fn11736(m, b+56, ci, 0)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kM = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	gh = ci
	gi = gg
	gj = kM
dw:
	if aA != 0 {
		goto dx
	}
dy:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(kN)+12)) = gh
	gl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if gl&64 != 0 {
		goto ab
	}
	if gl&128 != 0 {
		goto dz
	}
	Fn9438(m, X)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
ab:
	kP = m.G0
	gm = 16
	P = kP - gm
	m.G0 = P
	kQ = m.G0
	Y = kQ - gm
	m.G0 = Y
	if P != 0 {
		goto dA
	}
dB:
	m.G0 = Y + 16
	mf = *(*int64)(unsafe.Add(a, uint32(P)))
	m.G0 = P + 16
	hC = base.F64_convert_i64_s(cT - mf)
	if base.F64_lt(hC, float64(0)) != 0 {
		goto dC
	}
	hD = hC
dD:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cj == 0 {
		goto dE
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = gn + 10
	kT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(ck) < uint32(kT) {
		gq = ck
		gr = gn
		Z = cj
		goto dF
	}
	cl = ck
dG:
	kU = Fn11736(m, b+56, cl, 0)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kW = *(*int32)(unsafe.Add(a, uint32(gp)+12))
	gq = cl
	gr = kW
	Z = gp
dF:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = gq
	gs = gr + Z
	kX = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(gs)+24)) = uint16(kX)
	mg = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(gs)+16)) = mg
	gt = b + 111
	cm = base.I32_trunc_sat_f64_s(hD)
	if cm < 0 {
		goto dH
	}
	k0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(k0)
	aC = cm
	gx = gt
dI:
	cp = gx - 1
	gy = 10
	gz = base.I32_div_u_s(aC, gy)
	k1 = aC - gz*gy | 48
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(k1)
	if 9 < uint32(aC) {
		aC = gz
		gx = cp
		goto dI
	}
	cq = cp
dJ:
	cr = gt - cq
	gA = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	cs = cr + gA
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(k2) <= uint32(cs) {
		goto dK
	}
	gC = gA
	gD = Z
dL:
	if cr != 0 {
		goto dM
	}
dN:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(k6)+12)) = cs
	goto U
cm:
	jS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if jS != 0 {
		goto de
	}
	goto cn
co:
	jY = Fn11736(m, b+56, ar, 0)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j0 = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = fI
	fK = j0
	goto cp
cq:
	base.MemoryCopy(m, fJ+fK+16, ao, aq)
	goto cr
cs:
	j2 = Fn11736(m, b+56, b6, 0)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j4 = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	b7 = fM
	fN = j4
	goto ct
df:
	kb = Fn11736(m, b+56, b8, 0)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kd = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	fS = fR
	fT = kd
	goto dg
dh:
	base.MemoryCopy(m, fS+fT+16, ao, at)
	goto di
dj:
	kf = Fn11736(m, b+56, N, 0)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fV = kh
	goto dk
dr:
	ga = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = ga + 10
	kD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cd) < uint32(kD) {
		cf = cc
		gc = cd
		gd = ga
		goto dt
	}
	ce = cd
	goto ds
ac:
	if I == 0 {
		h = az
		goto b
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if kA&64 != 0 {
		h = az
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(I)))
	f9 = kB - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = f9
	if f9 != 0 {
		h = az
		goto b
	}
	Fn9438(m, I)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	h = az
	goto b
dl:
	O = Fn7988(m, fX, au)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(O)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b9 != 0 {
		goto dO
	}
	aw = av
dP:
	fZ = 0
	kl = Fn11736(m, b+56, aw, 1)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if aw == -1 {
		cb = fZ
		goto ad
	}
	if kl == 0 {
		cb = fZ
		goto ad
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kn = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	f1 = aw
	f2 = f0
	f3 = kn
dQ:
	if av != 0 {
		goto dR
	}
dS:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ko)+12)) = f1
	cb = 1
ad:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if kp&64 != 0 {
		goto ae
	}
	kq = *(*int32)(unsafe.Add(a, uint32(O)))
	f5 = kq - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = f5
	if f5 != 0 {
		goto ae
	}
	Fn9438(m, O)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
ae:
	if cb != 0 {
		goto dq
	}
	ax = -1
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		h = ax
		goto b
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if ks&64 != 0 {
		h = ax
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(W)))
	f6 = kt - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = f6
	if f6 != 0 {
		h = ax
		goto b
	}
	Fn9438(m, W)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	h = ax
	goto b
dO:
	fY = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ca = fY + av
	kk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(ca) < uint32(kk) {
		f1 = ca
		f2 = b9
		f3 = fY
		goto dQ
	}
	aw = ca
	goto dP
dR:
	f4 = 16
	base.MemoryCopy(m, f2+f3+f4, O+f4, av)
	goto dS
dm:
	az = -1
	kw = Fn11736(m, b+56, ay, 1)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay == -1 {
		goto ac
	}
	if kw == 0 {
		goto ac
	}
	ky = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f7 = ky
	f8 = I
	goto dn
do:
	base.MemoryCopy(m, f7+f8+16, fX, au)
	goto dp
du:
	gf = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = gf + aA
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(ch) < uint32(kJ) {
		gh = ch
		gi = cg
		gj = gf
		goto dw
	}
	ci = ch
	goto dv
dx:
	gk = 16
	base.MemoryCopy(m, gi+gj+gk, X+gk, aA)
	goto dy
dz:
	Fn27978(m, X)
	a = m.M
	goto ab
dA:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	kR = Fn27713(m, 0, 1000, Y+8)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	hA = 1000000000
	hB = base.I64_div_u_s(hz, hA)
	*(*int64)(unsafe.Add(a, uint32(P))) = hB
	kS = base.I32_div_u_s(base.I32_wrap_i64(hz-hB*hA), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = base.I64_extend_i32_u(kS)
	goto dB
dC:
	hD = float64(0)
	goto dD
dE:
	cl = 10
	goto dG
dH:
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(gu)
	aB = gu - cm
	cn = b + 110
dT:
	gv = 10
	gw = base.I32_div_u_s(aB, gv)
	kY = aB - gw*gv | 48
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(kY)
	co = cn - 1
	if 9 < uint32(aB) {
		aB = gw
		cn = co
		goto dT
	}
	kZ = 45
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(kZ)
	cq = co
	goto dJ
dK:
	k3 = Fn11736(m, b+56, cs, 0)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k5 = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	gC = k5
	gD = gB
	goto dL
dM:
	base.MemoryCopy(m, gC+gD+16, cq, cr)
	goto dN
cu:
	cv = 7
	goto cw
cx:
	lf = Fn11736(m, b+56, cx, 0)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lh = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	gL = lh
	gM = gK
	goto cy
cz:
	gN = 16
	base.MemoryCopy(m, gL+gM+gN, w+gN, cw)
	goto cA
cB:
	cA = 9
	goto cD
cE:
	lp = Fn11736(m, b+56, cC, 0)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lr = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	gV = gU
	gW = lr
	goto cF
cG:
	gX = 16
	base.MemoryCopy(m, gV+gW+gX, v+gX, cB)
	goto cH
cI:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cD == 0 {
		goto dU
	}
	gY = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = gY + 8
	lt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cE) < uint32(lt) {
		g0 = cD
		g1 = cE
		g2 = gY
		goto dV
	}
	cF = cE
dW:
	lu = Fn11736(m, b+56, cF, 0)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lw = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	g0 = gZ
	g1 = cF
	g2 = lw
dV:
	*(*int64)(unsafe.Add(a, uint32(g0+g2)+16)) = 7310034214939992123
	lx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(lx)+12)) = g1
	goto cJ
dU:
	cF = 8
	goto dW
cK:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cG == 0 {
		goto dX
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = g3 + 10
	ly = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cH) < uint32(ly) {
		cJ = cG
		g5 = cH
		g6 = g3
		goto dY
	}
	cI = cH
dZ:
	lz = Fn11736(m, b+56, cI, 0)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lB = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	cJ = g4
	g5 = cI
	g6 = lB
dY:
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = g5
	g7 = cJ + g6
	lC = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(g7)+24)) = uint16(lC)
	mi = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(g7)+16)) = mi
	goto cL
dX:
	cI = 10
	goto dZ
cM:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = lD
	goto X
cN:
	cL = 11
	goto cP
cQ:
	lK = Fn11736(m, b+56, cN, 0)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lM = *(*int32)(unsafe.Add(a, uint32(he)+12))
	hf = he
	hg = lM
	goto cR
cS:
	hh = 16
	base.MemoryCopy(m, hf+hg+hh, u+hh, cM)
	goto cT
cU:
	lN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hn = J
	ho = lN
	goto cY
cV:
	cP = 13
	goto cX
cZ:
	Fn27978(m, aa)
	a = m.M
	h = aK
	goto b
at:
	hr = 2
	goto au
av:
	Fn27978(m, F)
	a = m.M
	goto h
aw:
	Fn27978(m, E)
	a = m.M
	goto i
ax:
	Fn27978(m, D)
	a = m.M
	goto d
}
func Fn7578(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, el, b, aB, bp, em, aC, en, eo, bq, br, ep, bs, bt, bu, bv int32
	var eq, r, er, es, et, bw, aD, bx, eu, ev, N, ew, x, ex, ey, ez int32
	var O, by, eA, eB, eC, eD, e, f, j, eE, aE, eF, eG, eH, eI, y int32
	var eJ, eK, eL, bz, bA, eM, eN, bB, eO, eP, aF, eQ, eR, eS, eT, P int32
	var eU, eV, aG, bC, bD, Q, aH, aI, eW, eX, eY, eZ, z, e0, e1, h int32
	var bE, bF, bG, aJ, o, A, R, bH, bI, bJ, bK, e2, bL, bM, S, bN int32
	var e3, aK, aL, bO, bP, T, bQ, e4, bR, aM, bS, B, U, bT, bU, bV int32
	var bW, e5, bX, bY, aN, bZ, e6, aO, b0, b1, b2, V, e7, b3, e8, b4 int32
	var b5, C, W, b6, b7, b8, b9, e9, ca, cb, X, cc, fa, aP, aQ, cd int32
	var ce, Y, cf, fb, cg, ch, D, Z, ci, cj, ck, cl, fc, cm, cn, aa int32
	var co, fd, aR, aS, cp, cq, ab, cr, fe, cs, ff, ct, s, fg, fh, fi int32
	var fj, cu, fk, g, fl, fm, fn, fo, fp, k, fq, cv, t, cw, ac, cx int32
	var E, fr, fs, aT, ft, fu, fv, cy, fw, fx, fy, fz, aU, fA, F, ad int32
	var fB, fC, cz, fD, cA, fE, ae, fF, fG, i, cB, cC, cD, aV, p, G int32
	var af, cE, cF, cG, fH, cH, cI, ag, cJ, fI, aW, aX, cK, cL, ah, cM int32
	var fJ, cN, aY, cO, H, ai, cP, cQ, cR, fK, cS, cT, aZ, cU, fL, a0 int32
	var cV, cW, cX, aj, fM, cY, fN, cZ, c0, I, ak, c1, c2, c3, fO, c4 int32
	var c5, al, c6, fP, a1, a2, c7, c8, am, c9, fQ, da, db, J, an, dc int32
	var dd, de, fR, df, dg, ao, dh, fS, a3, a4, di, dj, ap, dk, fT, dl int32
	var fU, dm, aq, fV, a5, fW, fX, fY, fZ, a6, f0, a7, dn, do, ar, a8 int32
	var u, f1, f2, dp, f3, f4, as, at, f5, f6, f7, f8, au, f9, ga, dq int32
	var dr, gb, ds, gc, gd, ge, gf, gg, gh, gi, gj, a9, gk, gl, dt, ba int32
	var du, gm, gn, gp, gq, gr, gs, l, gt, gu, gv, gw, gx, gy, gz, dv int32
	var dw, gA, gB, bb, bc, bd, dx, gC, gD, dy, dz, dA, dB, dC, dD, dE int32
	var K, gE, gF, gG, gH, gI, be, gJ, bf, gK, gL, gM, gN, gO, gP, av int32
	var gQ, gR, dF, dG, dH, dI, n, gS, dJ, dK, gT, gU, dL, gV, gW, gX int32
	var dM, dN, dO, dP, dQ, dR, L, gY, gZ, g0, g1, bg, dS, v, g2, g3 int32
	var g4, dT, dU, g5, g6, g7, dV, dW, g8, g9, ha, hb, dX, dY, hc, hd int32
	var bh, he, hf, bi, hg, dZ, d0, hh, hi, hj, q, hk, hl, bj, hm, d1 int32
	var hn, d2, ho, hp, hq, d3, hr, d4, hs, d5, d6, aw, ht, hu, d7, bk int32
	var ax, d8, hv, hw, hx, hy, hz, hA, d9, hB, bl, hC, ea, c, d, hD int32
	var hE, hF, hG, hH, hI, hJ, bm, hK, hL, bn, hM, hN, hO, hP, hQ, eb int32
	var hR, ec, hS, hT, ed, hU, hV, hW, ee, hX, ef, hY, eg, eh, ay, hZ int32
	var h0, ei, bo, az, h1, h2, h3, aA, h4, ej, h5, h6, ek, h7, h8, h9 int32
	var ia, ib, ic int32
	var id, ie, ig, ih, ii int64
	_, _, _, _, _, _ = gN, hn, hz, hO, hT, ib
	w = 0
	el = m.G0
	b = el - 128
	m.G0 = b
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aB-3) <= 4294967293 {
		goto B
	}
	aC = l0 + 48
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if en == 6 {
		goto C
	}
	bq = 1
	br = Fn9542(m, aC, bq)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if br != 0 {
		r = br
		goto m
	}
	bs = 9
	bt = aC
	bu = bq
	bv = 4
D:
	Fn9525(m, bs, bu, 0, bv, bt)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	return
m:
	if l2 == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)+12))
	es = Fn27955(m, r+16)
	a = m.M
	if er == es {
		goto n
	}
	Fn9533(m, 1, 8540414, 0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto d
B:
	bp = 1
	Fn9524(m, bp, 2)
	a = m.M
	em = m.ExcPending
	if em == 0 {
		bs = bp
		bt = w
		bu = w
		bv = 0
		goto D
	}
a:
	return
C:
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = eo
	goto m
n:
	bw = l0 - -64
	if aB != 1 {
		goto E
	}
	aD = 0
F:
	if aB != 2 {
		O = aD
		goto o
	}
	bx = Fn11253(m)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ev == 10 {
		goto G
	}
	x = aD
H:
	Fn11797(m, x)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	O = x
o:
	if l2 != 0 {
		goto I
	}
	eC = Fn9170(m, r)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	e = eC
J:
	if e == 0 {
		goto K
	}
	f = 0
	j = Fn7574(m, e, r+16)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	switch j {
	case 0:
		goto e
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto Q
	case 7:
		goto R
	case 8:
		goto S
	case 9:
		goto T
	case 10:
		goto p
	default:
	case 13:
		goto U
	case 14:
		goto V
	case 15:
		goto W
	case 16:
		goto X
	case 17:
		goto Y
	case 18:
		goto Z
	case 19:
		goto aa
	case 20:
		goto ab
	}
	hn = 25561480
	d2 = 0
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ho&4 != 0 {
		goto ac
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[51]))
	hs = *(*int32)(unsafe.Add(a, _consts[52]))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+(hs|j)<<2)))
	if d5 == -1 {
		bk = d2
		goto g
	}
	d6 = d5
ad:
	aw = d6 + d4
	ht = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ht != j {
		goto q
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if hu != 0 {
		goto q
	}
	ax = aw
r:
	if ax == 0 {
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	hv = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	hw = m.T0[hv].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(d8)))
	c = hw
	d = hy
b:
	if c == 0 {
		goto e
	}
	hD = Fn11253(m)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = hD
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9580(m, l1, 0, hF)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn9580(m, l1, 1, hH)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	Fn9580(m, l1, 2, j)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bm != 0 {
		goto ae
	}
af:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bn != 0 {
		goto ag
	}
ah:
	ii = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ii
	hO = Fn9111(m, b+16, 41, 9282460, b)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	Fn9584(m, l1, 3, b+16)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
f:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eb != 0 {
		goto ai
	}
aj:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ec != 0 {
		goto ak
	}
al:
	if d != 0 {
		aA = d
		goto h
	}
	if int32(base.Ui32(int32(2091007))>>(uint(j)%32))&1&base.B2i32(uint32(j) <= 20) == 0 {
		goto am
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[53])))
	aA = h3
h:
	Fn9577(m, l1, 8820839, 4, aA)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ej != 0 {
		goto an
	}
	Fn9577(m, l1, 8473368, 10, 8416195)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
ao:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ek != 0 {
		goto ap
	}
	Fn9577(m, l1, 8473356, 11, 8416195)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
i:
	ib = Fn9230(m, e, 3)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto d
E:
	aD = bw
	goto F
aq:
	ey = Fn9640(m, N, bx)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == -1 {
		goto d
	}
	O = N + 8
	goto o
G:
	N = *(*int32)(unsafe.Add(a, uint32(bw)))
	ew = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if ew != 0 {
		goto aq
	}
	x = N + 8
	goto H
I:
	by = 0
	eA = Fn9264(m, r+16, 8990680, 24, by, by)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	e = eA
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
s:
	c = ea
	d = 0
	goto b
c:
	bl = 0
	Fn8924(m, bl, 2, 8713503, bl)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	ea = bl
	goto s
t:
	hz = Fn9248(m, e, 3, 1)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	d9 = Fn7581(m, e)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if d9 != 0 {
		ea = d9
		goto s
	}
	goto c
ab:
	d0 = 0
	hh = Fn9248(m, e, d0, d0)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if hh != 0 {
		goto e
	}
	hj = m.G0
	q = hj - 112
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	hk = Fn7661(m, q+4, q+72)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		goto ar
	}
	d1 = f
as:
	m.G0 = q + 112
	c = d1
	d = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	he = Fn7661(m, b+16, b+88)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he == 0 {
		goto at
	}
	dZ = f
au:
	c = dZ
	d = 0
	goto b
Z:
	L = 0
	gY = Fn9235(m, e, b+16, 18)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY != 18 {
		c = f
		d = L
		goto b
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if g0^20566|(g1^56) != 0 {
		c = f
		d = L
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	dS = bg - 76
	switch dS {
	case 0, 12:
		goto av
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		c = f
		d = L
		goto b
	default:
	}
	if bg != 32 {
		c = f
		d = L
		goto b
	}
av:
	v = Fn9493(m, 1, 24)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	switch dS {
	case 0:
		goto aw
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto u
	case 12:
		goto ax
	default:
	}
	if bg != 32 {
		goto u
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	dT = 63
	dU = 8
	*(*int32)(unsafe.Add(a, uint32(v))) = g3 | g4&dT<<(uint(dU)%32)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	bh = g5 | g6&dT<<(uint(dU)%32)
v:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bh
u:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 8
	c = v
	d = L
	goto b
Y:
	av = 0
	gQ = Fn9235(m, e, b+16, 2)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ != 2 {
		c = f
		d = av
		goto b
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dF != 0 {
		c = f
		d = av
		goto b
	}
	dG = dF << 8
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dG|dH == 0 {
		c = f
		d = av
		goto b
	}
	dI = 1
	n = Fn9493(m, dI, 24)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dJ = dG + dH + dI
ay:
	dK = 16
	gT = Fn9235(m, e, b+dK, dK)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if gT == 16 {
		goto az
	}
aA:
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if dO != 0 {
		goto aB
	}
	dP = 256
aC:
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dQ != 0 {
		goto aD
	}
	dR = 256
aE:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dR
	c = n
	d = av
	goto b
X:
	gN = Fn7576(m, e, b+16)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = gP
	d = 0
	goto b
W:
	be = Fn9493(m, 1, 24)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	bf = 0
	gK = Fn7575(m, e, b+16, bf)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK != 0 {
		c = be
		d = bf
		goto b
	}
	Fn9438(m, be)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	c = 0
	d = bf
	goto b
V:
	l = 0
	gt = Fn9235(m, e, b+16, 8)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt != 8 {
		c = f
		d = l
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gv != 1296190537 {
		goto aF
	}
aG:
	gx = Fn9235(m, e, b+16, 8)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx != 8 {
		c = f
		d = l
		goto b
	}
aH:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	dv = gz << 24
	if dv < 0 {
		c = f
		d = l
		goto b
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	bb = dw | (gA<<16 | gB<<8 | dv)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dw&1 != 0 {
		goto aI
	}
	bd = bb
aJ:
	dx = 8
	if int32(uint32((bc^base.I32_rotr(bc, int32(16)))&-16711936)>>(uint(dx)%32))^base.I32_rotr(bc, dx) == 1112361028 {
		goto aK
	}
	gF = Fn9248(m, e, bd, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	if gF != 0 {
		c = f
		d = l
		goto b
	}
j:
	gH = Fn9235(m, e, b+16, 8)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == 8 {
		goto aH
	}
	c = f
	d = l
	goto b
p:
	gi = Fn9235(m, e, b+16, 4)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == 4 {
		goto aL
	}
	gm = Fn9235(m, e, b+88, 4)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if gm != 4 {
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if gp != 1664249962 {
		goto c
	}
	goto t
T:
	gg = Fn7581(m, e)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	c = gg
	d = 0
	goto b
S:
	ge = Fn7580(m, e, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	c = ge
	d = 0
	goto b
R:
	ds = 0
	gc = Fn7580(m, e, ds)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	c = gc
	d = ds
	goto b
Q:
	u = 0
	f1 = Fn9248(m, e, 11, 1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 != 0 {
		c = f
		d = u
		goto b
	}
	dp = 16
	f3 = Fn9235(m, e, b+dp, dp)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 != 16 {
		c = f
		d = u
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as == 12 {
		goto aM
	}
	if as < 13 {
		c = f
		d = u
		goto b
	}
	if base.B2i32(as&2147483631 != 108)&base.B2i32(65 <= uint32(as)) != 0 {
		c = f
		d = u
		goto b
	}
	au = Fn9493(m, 1, 24)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(au))) = ga
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dr = dq >> 31
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = dq ^ dr - dr
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = gb
	c = au
	d = u
	goto b
P:
	a5 = 0
	fW = Fn9248(m, e, 11, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW != 0 {
		c = f
		d = a5
		goto b
	}
	fY = Fn9235(m, e, b+16, 8)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != 8 {
		c = f
		d = a5
		goto b
	}
	a6 = Fn9493(m, 1, 24)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dn = 16
	do = -16711936
	ar = 8
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = int32(uint32((a7^base.I32_rotr(a7, dn))&do)>>(uint(ar)%32)) ^ base.I32_rotr(a7, ar)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(a6))) = int32(uint32((a8^base.I32_rotr(a8, dn))&do)>>(uint(ar)%32)) ^ base.I32_rotr(a8, ar)
	c = a6
	d = a5
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 64
	s = 0
	fg = Fn9248(m, e, 5, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != 0 {
		c = f
		d = s
		goto b
	}
	fi = Fn9235(m, e, b+16, 64)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 64 {
		c = f
		d = s
		goto b
	}
	cu = 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = Fn9493(m, cu, fk+cu)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = Fn13305(m, g, b+88, b+16, 64)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm != 0 {
		goto aN
	}
aO:
	ae = Fn9493(m, 1, 24)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	i = int32(uint32(fG) >> 3)
	if i == 0 {
		goto aP
	}
	cC = i + 5
	cD = 1
	aV = i << (uint(cD) % 32)
	p = i - cD
	if p == 0 {
		goto aQ
	}
	G = cC
	af = p
	cE = 0
	cF = i & 30
aR:
	cG = 3
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(G)>>(uint(cG)%32))))))
	cH = -1
	cI = 7
	ag = 1
	cJ = G + ag
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(cJ)>>(uint(cG)%32))))))
	aW = int32(int64(int32(int64(int32(uint32(fH)>>(uint((G^cH)&cI)%32))&ag<<(uint(af)%32))+int64(cE))) + int64(int32(uint32(fI)>>(uint((cJ^cH)&cI)%32))&ag<<(uint(af-ag)%32)))
	aX = 2
	cK = G + aX
	cL = cF - aX
	if cL != 0 {
		G = cK
		af = af - aX
		cE = aW
		cF = cL
		goto aR
	}
	if i&1 == 0 {
		cN = aW
		goto aS
	}
	ah = cK
	cM = aW
aT:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ah)>>3)))))
	cN = int32(int64(int32(uint32(fJ)>>(uint((ah^-1)&7)%32))&1<<(uint(aV+4-ah)%32)) + int64(cM))
aS:
	aY = i + 4
	if p == 0 {
		goto aU
	}
	cO = 0
	H = cO
	ai = i - 2
	cP = cO
aV:
	cQ = H + 6
	cR = 3
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(cQ)>>(uint(cR)%32))))))
	cS = -1
	cT = 7
	aZ = 1
	cU = H + 5
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(cU)>>(uint(cR)%32))))))
	a0 = int32(int64(int32(uint32(fK)>>(uint((cQ^cS)&cT)%32))&aZ<<(uint(ai)%32)) + int64(int32(int64(int32(uint32(fL)>>(uint((cU^cS)&cT)%32))&aZ<<(uint(ai+aZ)%32))+int64(cP))))
	cV = 2
	cW = H + cV
	if i&30 != cW {
		H = cW
		ai = ai - cV
		cP = a0
		goto aV
	}
	if i&1 == 0 {
		cY = a0
		goto aW
	}
	cX = a0
	aj = H + 7
aX:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aj)>>3)))))
	cY = int32(int64(int32(uint32(fM)>>(uint((aj^-1)&7)%32))&1<<(uint(aY-aj)%32)) + int64(cX))
aW:
	fN = base.I32_div_u_s(cN-cY, int32(20))
	*(*int32)(unsafe.Add(a, uint32(ae))) = fN
	cZ = i * 3
	c0 = cZ + 5
	if p == 0 {
		goto aY
	}
	I = c0
	ak = p
	c1 = 0
	c2 = i & 30
aZ:
	c3 = 3
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(I)>>(uint(c3)%32))))))
	c4 = -1
	c5 = 7
	al = 1
	c6 = I + al
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(c6)>>(uint(c3)%32))))))
	a1 = int32(int64(int32(int64(int32(uint32(fO)>>(uint((I^c4)&c5)%32))&al<<(uint(ak)%32))+int64(c1))) + int64(int32(uint32(fP)>>(uint((c6^c4)&c5)%32))&al<<(uint(ak-al)%32)))
	a2 = 2
	c7 = I + a2
	c8 = c2 - a2
	if c8 != 0 {
		I = c7
		ak = ak - a2
		c1 = a1
		c2 = c8
		goto aZ
	}
	if i&1 == 0 {
		da = a1
		goto a0
	}
	am = c7
	c9 = a1
a1:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(am)>>3)))))
	da = int32(int64(int32(uint32(fQ)>>(uint((am^-1)&7)%32))&1<<(uint(cZ+aY-am)%32)) + int64(c9))
a0:
	db = aV + 5
	if p == 0 {
		goto a2
	}
	J = db
	an = p
	dc = 0
	dd = i & 30
a3:
	de = 3
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(J)>>(uint(de)%32))))))
	df = -1
	dg = 7
	ao = 1
	dh = J + ao
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dh)>>(uint(de)%32))))))
	a3 = int32(int64(int32(int64(int32(uint32(fR)>>(uint((J^df)&dg)%32))&ao<<(uint(an)%32))+int64(dc))) + int64(int32(uint32(fS)>>(uint((dh^df)&dg)%32))&ao<<(uint(an-ao)%32)))
	a4 = 2
	di = J + a4
	dj = dd - a4
	if dj != 0 {
		J = di
		an = an - a4
		dc = a3
		dd = dj
		goto a3
	}
	if i&1 == 0 {
		dl = a3
		goto a4
	}
	ap = di
	dk = a3
a5:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ap)>>3)))))
	dl = int32(int64(int32(uint32(fT)>>(uint((ap^-1)&7)%32))&1<<(uint(aV+aY-ap)%32)) + int64(dk))
a4:
	fU = base.I32_div_u_s(da-dl, int32(20))
	dm = fU
a6:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = dm
	aq = ae
k:
	Fn9438(m, g)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	c = aq
	d = s
	goto b
O:
	aI = 0
	eW = Fn9248(m, e, 5, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW != 0 {
		c = f
		d = aI
		goto b
	}
	eY = Fn9235(m, e, b+16, 32)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY != 32 {
		c = f
		d = aI
		goto b
	}
	z = Fn9493(m, 1, 24)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	h = int32(uint32(e1) >> 3)
	if h == 0 {
		goto a7
	}
	bF = h + 5
	bG = 1
	aJ = h << (uint(bG) % 32)
	o = h - bG
	if o != 0 {
		goto a8
	}
	T = bF
	bQ = w
a9:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+int32(uint32(T)>>3)))))
	bR = int32(int64(int32(uint32(e4)>>(uint((T^-1)&7)%32))&1<<(uint(aJ+4-T)%32)) + int64(bQ))
ba:
	aM = h + 4
	if o == 0 {
		goto bb
	}
	bS = 0
	B = bS
	U = h - 2
	bT = bS
bc:
	bU = b + 16
	bV = B + 6
	bW = 3
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(bV)>>(uint(bW)%32))))))
	bX = -1
	bY = 7
	aN = 1
	bZ = B + 5
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bU+int32(uint32(bZ)>>(uint(bW)%32))))))
	aO = int32(int64(int32(uint32(e5)>>(uint((bV^bX)&bY)%32))&aN<<(uint(U)%32)) + int64(int32(int64(int32(uint32(e6)>>(uint((bZ^bX)&bY)%32))&aN<<(uint(U+aN)%32))+int64(bT))))
	b0 = 2
	b1 = B + b0
	if h&30 != b1 {
		B = b1
		U = U - b0
		bT = aO
		goto bc
	}
	if h&1 == 0 {
		b3 = aO
		goto bd
	}
	b2 = aO
	V = B + 7
be:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+int32(uint32(V)>>3)))))
	b3 = int32(int64(int32(uint32(e7)>>(uint((V^-1)&7)%32))&1<<(uint(aM-V)%32)) + int64(b2))
bd:
	e8 = base.I32_div_u_s(bR-b3, int32(20))
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	b4 = h * 3
	b5 = b4 + 5
	if o == 0 {
		goto bf
	}
	C = b5
	W = o
	b6 = 0
	b7 = h & 30
bg:
	b8 = b + 16
	b9 = 3
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(C)>>(uint(b9)%32))))))
	ca = -1
	cb = 7
	X = 1
	cc = C + X
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(b8+int32(uint32(cc)>>(uint(b9)%32))))))
	aP = int32(int64(int32(int64(int32(uint32(e9)>>(uint((C^ca)&cb)%32))&X<<(uint(W)%32))+int64(b6))) + int64(int32(uint32(fa)>>(uint((cc^ca)&cb)%32))&X<<(uint(W-X)%32)))
	aQ = 2
	cd = C + aQ
	ce = b7 - aQ
	if ce != 0 {
		C = cd
		W = W - aQ
		b6 = aP
		b7 = ce
		goto bg
	}
	if h&1 == 0 {
		cg = aP
		goto bh
	}
	Y = cd
	cf = aP
bi:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+int32(uint32(Y)>>3)))))
	cg = int32(int64(int32(uint32(fb)>>(uint((Y^-1)&7)%32))&1<<(uint(b4+aM-Y)%32)) + int64(cf))
bh:
	ch = aJ + 5
	if o == 0 {
		goto bj
	}
	D = ch
	Z = o
	ci = 0
	cj = h & 30
bk:
	ck = b + 16
	cl = 3
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(D)>>(uint(cl)%32))))))
	cm = -1
	cn = 7
	aa = 1
	co = D + aa
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(ck+int32(uint32(co)>>(uint(cl)%32))))))
	aR = int32(int64(int32(int64(int32(uint32(fc)>>(uint((D^cm)&cn)%32))&aa<<(uint(Z)%32))+int64(ci))) + int64(int32(uint32(fd)>>(uint((co^cm)&cn)%32))&aa<<(uint(Z-aa)%32)))
	aS = 2
	cp = D + aS
	cq = cj - aS
	if cq != 0 {
		D = cp
		Z = Z - aS
		ci = aR
		cj = cq
		goto bk
	}
	if h&1 == 0 {
		cs = aR
		goto bl
	}
	ab = cp
	cr = aR
bm:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+int32(uint32(ab)>>3)))))
	cs = int32(int64(int32(uint32(fe)>>(uint((ab^-1)&7)%32))&1<<(uint(aJ+aM-ab)%32)) + int64(cr))
bl:
	ff = base.I32_div_u_s(cg-cs, int32(20))
	ct = ff
bn:
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ct
	c = z
	d = aI
	goto b
N:
	aF = 0
	eQ = Fn9248(m, e, 8, 1)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ != 0 {
		c = f
		d = aF
		goto b
	}
	eS = Fn9235(m, e, b+16, 9)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if uint32(eS) < 9 {
		c = f
		d = aF
		goto b
	}
	P = Fn9493(m, 1, 24)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = eV
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = 16
	bD = -16711936
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(P))) = int32(uint32((aG^base.I32_rotr(aG, bC))&bD)>>(uint(Q)%32)) ^ base.I32_rotr(aG, Q)
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = int32(uint32((aH^base.I32_rotr(aH, bC))&bD)>>(uint(Q)%32)) ^ base.I32_rotr(aH, Q)
	c = P
	d = aF
	goto b
M:
	if O != 0 {
		goto bo
	}
	bB = 0
	eO = Fn7579(m, e, bB)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	c = eO
	d = bB
	goto b
L:
	aE = 0
	eF = Fn9248(m, e, 3, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		c = f
		d = aE
		goto b
	}
	eH = Fn9235(m, e, b+16, 5)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 5 {
		c = f
		d = aE
		goto b
	}
	y = Fn9493(m, 1, 24)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = 3
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = eL
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	bA = 7
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = int32(uint32(base.I32_extend8_s(bz))>>(uint(bA)%32)) & (bz&bA + 1)
	c = y
	d = aE
	goto b
bo:
	eM = Fn7579(m, e, O)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	c = eM
	d = 0
	goto b
a7:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = bE
	ct = bE
	goto bn
a8:
	A = bF
	R = o
	bH = w
	bI = h & 30
bp:
	bJ = b + 16
	bK = 3
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(A)>>(uint(bK)%32))))))
	bL = -1
	bM = 7
	S = 1
	bN = A + S
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+int32(uint32(bN)>>(uint(bK)%32))))))
	aK = int32(int64(int32(int64(int32(uint32(e2)>>(uint((A^bL)&bM)%32))&S<<(uint(R)%32))+int64(bH))) + int64(int32(uint32(e3)>>(uint((bN^bL)&bM)%32))&S<<(uint(R-S)%32)))
	aL = 2
	bO = A + aL
	bP = bI - aL
	if bP != 0 {
		A = bO
		R = R - aL
		bH = aK
		bI = bP
		goto bp
	}
	if h&1 == 0 {
		bR = aK
		goto ba
	}
	T = bO
	bQ = aK
	goto a9
bb:
	b2 = 0
	V = 5
	goto be
bf:
	Y = b5
	cf = 0
	goto bi
bj:
	ab = ch
	cr = 0
	goto bm
aN:
	fo = Fn9248(m, e, 8, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo != 0 {
		aq = f
		goto k
	}
	k = Fn9252(m, e, -1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if k == 0 {
		aq = f
		goto k
	}
	cv = 1
	t = w
bq:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = cv << 1
	if uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(ac))%32))) < uint32(cw) {
		goto br
	}
	cx = ac * cw
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	E = Fn9502(m, t, 1, cx, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if E == 0 {
		goto bs
	}
	fz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = Fn13305(m, E, b+12, k+16, fz)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if 32767 < ac {
		F = E
		ad = aU
		goto w
	}
	if aU == -5 {
		cv = ac
		t = E
		goto bq
	}
	F = E
	ad = aU
w:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if fB&64 != 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k)))
	cz = fC - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		goto x
	}
	Fn9438(m, k)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
x:
	if ad != 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cA == 0 {
		goto y
	}
	base.MemoryCopy(m, g, F, cA)
y:
	if F != 0 {
		goto bt
	}
bu:
	if ad != 0 {
		aq = 0
		goto k
	}
	goto aO
br:
	F = t
	ad = -4
	goto w
bs:
	Fn9438(m, g)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	aT = 0
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ft&64 != 0 {
		goto bv
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	cy = fv - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto bw
	}
	Fn9438(m, k)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	Fn9438(m, t)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c = aT
	d = s
	goto b
bv:
	Fn9438(m, t)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	c = aT
	d = s
	goto b
bw:
	Fn9438(m, t)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	c = aT
	d = s
	goto b
bt:
	Fn9438(m, F)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto bu
aP:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	dm = cB
	goto a6
aQ:
	ah = cC
	cM = 0
	goto aT
aU:
	cX = 0
	aj = 5
	goto aX
aY:
	am = c0
	c9 = 0
	goto a1
a2:
	ap = db
	dk = 0
	goto a5
aM:
	at = Fn9493(m, 1, 24)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f6
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = f7
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = f8
	c = at
	d = u
	goto b
bx:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if gq == 1664249962 {
		goto t
	}
	if ba <= 0 {
		goto c
	}
	gr = Fn9248(m, e, ba-8, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr == 0 {
		goto p
	}
	goto c
aL:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gk = Fn9235(m, e, b+88, 4)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk != 4 {
		goto c
	}
	dt = 8
	ba = int32(uint32((a9^base.I32_rotr(a9, int32(16)))&-16711936)>>(uint(dt)%32)) ^ base.I32_rotr(a9, dt)
	if ba != 1 {
		goto bx
	}
	du = 0
	c = du
	d = du
	goto b
aF:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gw != 541934160 {
		c = f
		d = l
		goto b
	}
	goto aG
aI:
	if bb == 2147483647 {
		c = f
		d = l
		goto b
	}
	bd = bb + 1
	goto aJ
aK:
	if uint32(bd) < 9 {
		c = f
		d = l
		goto b
	}
	gC = Fn9235(m, e, b+16, 9)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC != 9 {
		c = f
		d = l
		goto b
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	dz = 8
	dA = base.I32_extend16_s(dy<<(uint(dz)%32) | int32(uint32(dy)>>(uint(dz)%32)))
	if dA <= 0 {
		goto j
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	dC = 8
	dD = base.I32_extend16_s(dB<<(uint(dC)%32) | int32(uint32(dB)>>(uint(dC)%32)))
	if dD <= 0 {
		goto j
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if 31 < uint32((dE-1)&255) {
		goto j
	}
	K = Fn9493(m, 1, 24)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = dE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(K))) = dA
	c = K
	d = l
	goto b
az:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	gV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(gV) <= uint32(dL) {
		goto by
	}
bz:
	dM = 1
	dN = dJ - dM
	if dM < dN {
		dJ = dN
		goto ay
	}
	goto aA
by:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*int32)(unsafe.Add(a, uint32(n))) = gW
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dL
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gX
	goto bz
aB:
	dP = dO
	goto aC
aD:
	dR = dQ
	goto aE
ax:
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	dX = 16
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ha | hb<<(uint(dX)%32) + dY
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+31)))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	bh = hc | hd<<(uint(dX)%32) + dY
	goto v
aw:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = g7 | dV&63<<8 + dW
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	bh = g8<<2 | int32(uint32(dV)>>6) | g9&15<<10 + dW
	goto v
at:
	bi = Fn9493(m, 1, 24)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(bi))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = ie
	dZ = bi
	goto au
ar:
	bj = Fn9493(m, 1, 24)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(q)+72))
	*(*int64)(unsafe.Add(a, uint32(bj))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(q)+80))
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = ih
	d1 = bj
	goto as
g:
	ax = bk
	goto r
ac:
	hp = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(j) < uint32(hp) {
		goto bA
	}
bB:
	ax = 0
	goto r
bA:
	hq = *(*int32)(unsafe.Add(a, _consts[51]))
	d3 = hq + j<<4
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+8)))
	if hr != 0 {
		bk = d3
		goto g
	}
	goto bB
bC:
	bk = d2
	goto g
q:
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if d7 != -1 {
		d6 = d7
		goto ad
	}
	goto bC
ae:
	hK = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if hK != 2 {
		goto f
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+16)))
	if hL != 30832 {
		goto f
	}
	goto af
ag:
	hM = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if hM != 2 {
		goto f
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+16)))
	if hN != 30832 {
		goto f
	}
	goto ah
ai:
	Fn9572(m, l1, 8507795, 4, eb)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto aj
ak:
	Fn9572(m, l1, 8532599, 8, ec)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto al
am:
	hT = 25561480
	ed = 0
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if hU&4 != 0 {
		goto bD
	}
	ef = *(*int32)(unsafe.Add(a, _consts[51]))
	hY = *(*int32)(unsafe.Add(a, _consts[52]))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+(hY|j)<<2)))
	if eg == -1 {
		bo = ed
		goto l
	}
	eh = eg
bE:
	ay = eh + ef
	hZ = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if hZ != j {
		goto z
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if h0 != 0 {
		goto z
	}
	az = ay
A:
	if az == 0 {
		goto bF
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	aA = h2
	goto h
l:
	az = bo
	goto A
bD:
	hV = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(j) < uint32(hV) {
		goto bG
	}
bH:
	az = 0
	goto A
bG:
	hW = *(*int32)(unsafe.Add(a, _consts[51]))
	ee = hW + j<<4
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+8)))
	if hX != 0 {
		bo = ee
		goto l
	}
	goto bH
bI:
	bo = ed
	goto l
z:
	ei = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if ei != -1 {
		eh = ei
		goto bE
	}
	goto bI
bF:
	aA = 8700277
	goto h
an:
	Fn9576(m, l1, 8473368, 10, ej)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto ao
ap:
	Fn9576(m, l1, 8473356, 11, ek)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn11528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[55]))
	c = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn17501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, n, bp, bO, p, b, bP, d, bQ, e, bR, f int32
	var bS, bT, j, q, bU, bV, bW, bX, aC, bY, r, bZ, b0, b1, b2, b3 int32
	var s, b4, b5, b6, b7, aD, b8, t, b9, ca, cb, cc, cd, u, ce, cf int32
	var cg, ch, aE, ci, v, cj, ck, cl, cm, cn, w, co, cp, cq, cr, aF int32
	var cs, x, ct, cu, cv, cw, cx, y, cy, cz, cA, cB, aG, cC, z, cD int32
	var cE, cF, cG, cH, A, cI, cJ, cK, cL, aH, cM, B, cN, cO, cP, cQ int32
	var cR, C, cS, cT, cU, cV, aI, cW, D, cX, cY, cZ, c0, c1, E, c2 int32
	var c3, c4, c5, aJ, c6, F, c7, c8, c9, da, db, G, dc, dd, de, df int32
	var aK, dg, H, dh, di, dj, dk, dl, I, dm, dn, do, dp, aL, dq, J int32
	var dr, ds, dt, du, dv, K, dw, dx, dy, dz, aM, dA, L, dB, dC, dD int32
	var dE, dF, N, dG, dH, dI, dJ, aN, dK, O, dL, dM, dN, dO, dP, P int32
	var dQ, dR, dS, dT, aO, dU, Q, dV, dW, dX, dY, dZ, R, d0, d1, d2 int32
	var d3, aP, d4, S, d5, d6, d7, d8, d9, T, ea, eb, ec, ed, bq, ee int32
	var ef, U, c, eg, g, eh, h, ei, i, ej, ek, k, V, el, em, en int32
	var eo, aQ, ep, W, eq, er, es, et, eu, X, ev, ew, ex, ey, aR, ez int32
	var Y, eA, eB, eC, eD, eE, Z, eF, eG, eH, eI, aS, eJ, aa, eK, eL int32
	var eM, eN, eO, ab, eP, eQ, eR, eS, aT, eT, ac, eU, eV, eW, eX, eY int32
	var ad, eZ, e0, e1, e2, aU, e3, ae, e4, e5, e6, e7, e8, af, e9, fa int32
	var fb, fc, aV, fd, ag, fe, ff, fg, fh, fi, ah, fj, fk, fl, fm, aW int32
	var fn, ai, fo, fp, fq, fr, fs, aj, ft, fu, fv, fw, aX, fx, ak, fy int32
	var fz, fA, fB, fC, al, fD, fE, fF, fG, aY, fH, am, fI, fJ, fK, fL int32
	var fM, an, fN, fO, fP, fQ, aZ, fR, ao, fS, fT, fU, fV, fW, ap, fX int32
	var fY, fZ, f0, a0, f1, aq, f2, f3, f4, f5, f6, ar, f7, f8, f9, ga int32
	var a1, gb, as, gc, gd, ge, gf, gg, at, gh, gi, gj, gk, a2, gl, au int32
	var gm, gn, gp, gq, gr, av, gs, gt, gu, gv, a3, gw, aw, gx, gy, gz int32
	var gA, gB, ax, gC, gD, gE, gF, br, gG, bs, a4, bt, o, gH, ay, l int32
	var gI, bu, gJ, az, gK, gL, aA, gM, gN, gO, gP, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	aB = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = (a5 ^ int32(uint32(a6)>>(uint(aB)%32))) & 252645135
	a8 = a7<<(uint(aB)%32) ^ a6
	a9 = a5 ^ a7
	ba = 16
	bb = a8&65535 ^ int32(uint32(a9)>>(uint(ba)%32))
	bc = bb ^ a8
	bd = 2
	be = bb<<(uint(ba)%32) ^ a9
	bf = (int32(uint32(bc)>>(uint(bd)%32)) ^ be) & 858993459
	bg = bf ^ be
	bh = 8
	bi = bf<<(uint(bd)%32) ^ bc
	bj = (int32(uint32(bg)>>(uint(bh)%32)) ^ bi) & 16711935
	bk = bj ^ bi
	bl = 1
	bm = bj<<(uint(bh)%32) ^ bg
	bn = (int32(uint32(bk)>>(uint(bl)%32)) ^ bm) & 1431655765
	bo = 3
	n = base.I32_rotl(bn^bm, bo)
	bp = base.I32_rotl(bn<<(uint(bl)%32)^bk, bo)
	if l2 != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = bO ^ n
		b = 252
		bP = *(*int32)(unsafe.Add(a, uint32(p&b)+uint32(_consts[56])))
		d = 8
		bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[57])))
		e = 16
		bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(e)%32))&b)+uint32(_consts[58])))
		f = 24
		bS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(f)%32))&b)+uint32(_consts[59])))
		bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = 28
		q = base.I32_rotl(bT^n, j)
		bU = *(*int32)(unsafe.Add(a, uint32(q&b)+uint32(_consts[60])))
		bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[61])))
		bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(e)%32))&b)+uint32(_consts[62])))
		bX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aC = bP ^ bQ ^ bR ^ bS ^ bU ^ bV ^ bW ^ bX ^ bp
		bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		r = aC ^ bY
		bZ = *(*int32)(unsafe.Add(a, uint32(r&b)+uint32(_consts[56])))
		b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[57])))
		b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(e)%32))&b)+uint32(_consts[58])))
		b2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(f)%32))&b)+uint32(_consts[59])))
		b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		s = base.I32_rotl(aC^b3, j)
		b4 = *(*int32)(unsafe.Add(a, uint32(s&b)+uint32(_consts[60])))
		b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[61])))
		b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(e)%32))&b)+uint32(_consts[62])))
		b7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aD = bZ ^ b0 ^ b1 ^ b2 ^ b4 ^ b5 ^ b6 ^ b7 ^ n
		b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		t = aD ^ b8
		b9 = *(*int32)(unsafe.Add(a, uint32(t&b)+uint32(_consts[56])))
		ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[57])))
		cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(e)%32))&b)+uint32(_consts[58])))
		cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(f)%32))&b)+uint32(_consts[59])))
		cd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		u = base.I32_rotl(aD^cd, j)
		ce = *(*int32)(unsafe.Add(a, uint32(u&b)+uint32(_consts[60])))
		cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[61])))
		cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(e)%32))&b)+uint32(_consts[62])))
		ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aE = b9 ^ ca ^ cb ^ cc ^ ce ^ cf ^ cg ^ ch ^ aC
		ci = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		v = aE ^ ci
		cj = *(*int32)(unsafe.Add(a, uint32(v&b)+uint32(_consts[56])))
		ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[57])))
		cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(e)%32))&b)+uint32(_consts[58])))
		cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(f)%32))&b)+uint32(_consts[59])))
		cn = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		w = base.I32_rotl(aE^cn, j)
		co = *(*int32)(unsafe.Add(a, uint32(w&b)+uint32(_consts[60])))
		cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[61])))
		cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[62])))
		cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aF = cj ^ ck ^ cl ^ cm ^ co ^ cp ^ cq ^ cr ^ aD
		cs = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		x = aF ^ cs
		ct = *(*int32)(unsafe.Add(a, uint32(x&b)+uint32(_consts[56])))
		cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[57])))
		cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(e)%32))&b)+uint32(_consts[58])))
		cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(f)%32))&b)+uint32(_consts[59])))
		cx = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		y = base.I32_rotl(aF^cx, j)
		cy = *(*int32)(unsafe.Add(a, uint32(y&b)+uint32(_consts[60])))
		cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[61])))
		cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(e)%32))&b)+uint32(_consts[62])))
		cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aG = ct ^ cu ^ cv ^ cw ^ cy ^ cz ^ cA ^ cB ^ aE
		cC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		z = aG ^ cC
		cD = *(*int32)(unsafe.Add(a, uint32(z&b)+uint32(_consts[56])))
		cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[57])))
		cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[58])))
		cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(f)%32))&b)+uint32(_consts[59])))
		cH = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		A = base.I32_rotl(aG^cH, j)
		cI = *(*int32)(unsafe.Add(a, uint32(A&b)+uint32(_consts[60])))
		cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[61])))
		cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(e)%32))&b)+uint32(_consts[62])))
		cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aH = cD ^ cE ^ cF ^ cG ^ cI ^ cJ ^ cK ^ cL ^ aF
		cM = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		B = aH ^ cM
		cN = *(*int32)(unsafe.Add(a, uint32(B&b)+uint32(_consts[56])))
		cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[57])))
		cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[58])))
		cQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(f)%32))&b)+uint32(_consts[59])))
		cR = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		C = base.I32_rotl(aH^cR, j)
		cS = *(*int32)(unsafe.Add(a, uint32(C&b)+uint32(_consts[60])))
		cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[61])))
		cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[62])))
		cV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aI = cN ^ cO ^ cP ^ cQ ^ cS ^ cT ^ cU ^ cV ^ aG
		cW = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		D = aI ^ cW
		cX = *(*int32)(unsafe.Add(a, uint32(D&b)+uint32(_consts[56])))
		cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(d)%32))&b)+uint32(_consts[57])))
		cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(e)%32))&b)+uint32(_consts[58])))
		c0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32))&b)+uint32(_consts[59])))
		c1 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		E = base.I32_rotl(aI^c1, j)
		c2 = *(*int32)(unsafe.Add(a, uint32(E&b)+uint32(_consts[60])))
		c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(d)%32))&b)+uint32(_consts[61])))
		c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(e)%32))&b)+uint32(_consts[62])))
		c5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aJ = cX ^ cY ^ cZ ^ c0 ^ c2 ^ c3 ^ c4 ^ c5 ^ aH
		c6 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
		F = aJ ^ c6
		c7 = *(*int32)(unsafe.Add(a, uint32(F&b)+uint32(_consts[56])))
		c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(d)%32))&b)+uint32(_consts[57])))
		c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(e)%32))&b)+uint32(_consts[58])))
		da = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(f)%32))&b)+uint32(_consts[59])))
		db = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		G = base.I32_rotl(aJ^db, j)
		dc = *(*int32)(unsafe.Add(a, uint32(G&b)+uint32(_consts[60])))
		dd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(d)%32))&b)+uint32(_consts[61])))
		de = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(e)%32))&b)+uint32(_consts[62])))
		df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aK = c7 ^ c8 ^ c9 ^ da ^ dc ^ dd ^ de ^ df ^ aI
		dg = *(*int32)(unsafe.Add(a, uint32(l1)+72))
		H = aK ^ dg
		dh = *(*int32)(unsafe.Add(a, uint32(H&b)+uint32(_consts[56])))
		di = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(d)%32))&b)+uint32(_consts[57])))
		dj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(e)%32))&b)+uint32(_consts[58])))
		dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(f)%32))&b)+uint32(_consts[59])))
		dl = *(*int32)(unsafe.Add(a, uint32(l1)+76))
		I = base.I32_rotl(aK^dl, j)
		dm = *(*int32)(unsafe.Add(a, uint32(I&b)+uint32(_consts[60])))
		dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(d)%32))&b)+uint32(_consts[61])))
		do = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(e)%32))&b)+uint32(_consts[62])))
		dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aL = dh ^ di ^ dj ^ dk ^ dm ^ dn ^ do ^ dp ^ aJ
		dq = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		J = aL ^ dq
		dr = *(*int32)(unsafe.Add(a, uint32(J&b)+uint32(_consts[56])))
		ds = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(d)%32))&b)+uint32(_consts[57])))
		dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(e)%32))&b)+uint32(_consts[58])))
		du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(f)%32))&b)+uint32(_consts[59])))
		dv = *(*int32)(unsafe.Add(a, uint32(l1)+84))
		K = base.I32_rotl(aL^dv, j)
		dw = *(*int32)(unsafe.Add(a, uint32(K&b)+uint32(_consts[60])))
		dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(d)%32))&b)+uint32(_consts[61])))
		dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(e)%32))&b)+uint32(_consts[62])))
		dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aM = dr ^ ds ^ dt ^ du ^ dw ^ dx ^ dy ^ dz ^ aK
		dA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		L = aM ^ dA
		dB = *(*int32)(unsafe.Add(a, uint32(L&b)+uint32(_consts[56])))
		dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(d)%32))&b)+uint32(_consts[57])))
		dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(e)%32))&b)+uint32(_consts[58])))
		dE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&b)+uint32(_consts[59])))
		dF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		N = base.I32_rotl(aM^dF, j)
		dG = *(*int32)(unsafe.Add(a, uint32(N&b)+uint32(_consts[60])))
		dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(d)%32))&b)+uint32(_consts[61])))
		dI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(e)%32))&b)+uint32(_consts[62])))
		dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aN = dB ^ dC ^ dD ^ dE ^ dG ^ dH ^ dI ^ dJ ^ aL
		dK = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		O = aN ^ dK
		dL = *(*int32)(unsafe.Add(a, uint32(O&b)+uint32(_consts[56])))
		dM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(d)%32))&b)+uint32(_consts[57])))
		dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(e)%32))&b)+uint32(_consts[58])))
		dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&b)+uint32(_consts[59])))
		dP = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		P = base.I32_rotl(aN^dP, j)
		dQ = *(*int32)(unsafe.Add(a, uint32(P&b)+uint32(_consts[60])))
		dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(d)%32))&b)+uint32(_consts[61])))
		dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(e)%32))&b)+uint32(_consts[62])))
		dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aO = dL ^ dM ^ dN ^ dO ^ dQ ^ dR ^ dS ^ dT ^ aM
		dU = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		Q = aO ^ dU
		dV = *(*int32)(unsafe.Add(a, uint32(Q&b)+uint32(_consts[56])))
		dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(d)%32))&b)+uint32(_consts[57])))
		dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(e)%32))&b)+uint32(_consts[58])))
		dY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(f)%32))&b)+uint32(_consts[59])))
		dZ = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		R = base.I32_rotl(aO^dZ, j)
		d0 = *(*int32)(unsafe.Add(a, uint32(R&b)+uint32(_consts[60])))
		d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(d)%32))&b)+uint32(_consts[61])))
		d2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(e)%32))&b)+uint32(_consts[62])))
		d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(f)%32))&b)+uint32(_consts[63])))
		aP = dV ^ dW ^ dX ^ dY ^ d0 ^ d1 ^ d2 ^ d3 ^ aN
		d4 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		S = aP ^ d4
		d5 = *(*int32)(unsafe.Add(a, uint32(S&b)+uint32(_consts[56])))
		d6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(d)%32))&b)+uint32(_consts[57])))
		d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(e)%32))&b)+uint32(_consts[58])))
		d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>(uint(f)%32))&b)+uint32(_consts[59])))
		d9 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		T = base.I32_rotl(aP^d9, j)
		ea = *(*int32)(unsafe.Add(a, uint32(T&b)+uint32(_consts[60])))
		eb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(d)%32))&b)+uint32(_consts[61])))
		ec = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(e)%32))&b)+uint32(_consts[62])))
		ed = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>(uint(f)%32))&b)+uint32(_consts[63])))
		bq = d5 ^ d6 ^ d7 ^ d8 ^ ea ^ eb ^ ec ^ ed ^ aO
		ee = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		bs = aP
		a4 = bq
		bt = 124
		o = bq ^ ee
	} else {
		ef = *(*int32)(unsafe.Add(a, uint32(l1)+120))
		U = ef ^ n
		c = 252
		eg = *(*int32)(unsafe.Add(a, uint32(U&c)+uint32(_consts[56])))
		g = 8
		eh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(g)%32))&c)+uint32(_consts[57])))
		h = 16
		ei = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(h)%32))&c)+uint32(_consts[58])))
		i = 24
		ej = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(i)%32))&c)+uint32(_consts[59])))
		ek = *(*int32)(unsafe.Add(a, uint32(l1)+124))
		k = 28
		V = base.I32_rotl(ek^n, k)
		el = *(*int32)(unsafe.Add(a, uint32(V&c)+uint32(_consts[60])))
		em = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(g)%32))&c)+uint32(_consts[61])))
		en = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(h)%32))&c)+uint32(_consts[62])))
		eo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aQ = eg ^ eh ^ ei ^ ej ^ el ^ em ^ en ^ eo ^ bp
		ep = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		W = aQ ^ ep
		eq = *(*int32)(unsafe.Add(a, uint32(W&c)+uint32(_consts[56])))
		er = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(g)%32))&c)+uint32(_consts[57])))
		es = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(h)%32))&c)+uint32(_consts[58])))
		et = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>(uint(i)%32))&c)+uint32(_consts[59])))
		eu = *(*int32)(unsafe.Add(a, uint32(l1)+116))
		X = base.I32_rotl(aQ^eu, k)
		ev = *(*int32)(unsafe.Add(a, uint32(X&c)+uint32(_consts[60])))
		ew = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(g)%32))&c)+uint32(_consts[61])))
		ex = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(h)%32))&c)+uint32(_consts[62])))
		ey = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aR = eq ^ er ^ es ^ et ^ ev ^ ew ^ ex ^ ey ^ n
		ez = *(*int32)(unsafe.Add(a, uint32(l1)+104))
		Y = aR ^ ez
		eA = *(*int32)(unsafe.Add(a, uint32(Y&c)+uint32(_consts[56])))
		eB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(g)%32))&c)+uint32(_consts[57])))
		eC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(h)%32))&c)+uint32(_consts[58])))
		eD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(i)%32))&c)+uint32(_consts[59])))
		eE = *(*int32)(unsafe.Add(a, uint32(l1)+108))
		Z = base.I32_rotl(aR^eE, k)
		eF = *(*int32)(unsafe.Add(a, uint32(Z&c)+uint32(_consts[60])))
		eG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(g)%32))&c)+uint32(_consts[61])))
		eH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(h)%32))&c)+uint32(_consts[62])))
		eI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aS = eA ^ eB ^ eC ^ eD ^ eF ^ eG ^ eH ^ eI ^ aQ
		eJ = *(*int32)(unsafe.Add(a, uint32(l1)+96))
		aa = aS ^ eJ
		eK = *(*int32)(unsafe.Add(a, uint32(aa&c)+uint32(_consts[56])))
		eL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(g)%32))&c)+uint32(_consts[57])))
		eM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(h)%32))&c)+uint32(_consts[58])))
		eN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(i)%32))&c)+uint32(_consts[59])))
		eO = *(*int32)(unsafe.Add(a, uint32(l1)+100))
		ab = base.I32_rotl(aS^eO, k)
		eP = *(*int32)(unsafe.Add(a, uint32(ab&c)+uint32(_consts[60])))
		eQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(g)%32))&c)+uint32(_consts[61])))
		eR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(h)%32))&c)+uint32(_consts[62])))
		eS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aT = eK ^ eL ^ eM ^ eN ^ eP ^ eQ ^ eR ^ eS ^ aR
		eT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		ac = aT ^ eT
		eU = *(*int32)(unsafe.Add(a, uint32(ac&c)+uint32(_consts[56])))
		eV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(g)%32))&c)+uint32(_consts[57])))
		eW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(h)%32))&c)+uint32(_consts[58])))
		eX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(i)%32))&c)+uint32(_consts[59])))
		eY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		ad = base.I32_rotl(aT^eY, k)
		eZ = *(*int32)(unsafe.Add(a, uint32(ad&c)+uint32(_consts[60])))
		e0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(g)%32))&c)+uint32(_consts[61])))
		e1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(h)%32))&c)+uint32(_consts[62])))
		e2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aU = eU ^ eV ^ eW ^ eX ^ eZ ^ e0 ^ e1 ^ e2 ^ aS
		e3 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
		ae = aU ^ e3
		e4 = *(*int32)(unsafe.Add(a, uint32(ae&c)+uint32(_consts[56])))
		e5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(g)%32))&c)+uint32(_consts[57])))
		e6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(h)%32))&c)+uint32(_consts[58])))
		e7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>(uint(i)%32))&c)+uint32(_consts[59])))
		e8 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
		af = base.I32_rotl(aU^e8, k)
		e9 = *(*int32)(unsafe.Add(a, uint32(af&c)+uint32(_consts[60])))
		fa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(g)%32))&c)+uint32(_consts[61])))
		fb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(h)%32))&c)+uint32(_consts[62])))
		fc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(af)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aV = e4 ^ e5 ^ e6 ^ e7 ^ e9 ^ fa ^ fb ^ fc ^ aT
		fd = *(*int32)(unsafe.Add(a, uint32(l1)+72))
		ag = aV ^ fd
		fe = *(*int32)(unsafe.Add(a, uint32(ag&c)+uint32(_consts[56])))
		ff = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(g)%32))&c)+uint32(_consts[57])))
		fg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(h)%32))&c)+uint32(_consts[58])))
		fh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ag)>>(uint(i)%32))&c)+uint32(_consts[59])))
		fi = *(*int32)(unsafe.Add(a, uint32(l1)+76))
		ah = base.I32_rotl(aV^fi, k)
		fj = *(*int32)(unsafe.Add(a, uint32(ah&c)+uint32(_consts[60])))
		fk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(g)%32))&c)+uint32(_consts[61])))
		fl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(h)%32))&c)+uint32(_consts[62])))
		fm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aW = fe ^ ff ^ fg ^ fh ^ fj ^ fk ^ fl ^ fm ^ aU
		fn = *(*int32)(unsafe.Add(a, uint32(l1)+64))
		ai = aW ^ fn
		fo = *(*int32)(unsafe.Add(a, uint32(ai&c)+uint32(_consts[56])))
		fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(g)%32))&c)+uint32(_consts[57])))
		fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(h)%32))&c)+uint32(_consts[58])))
		fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ai)>>(uint(i)%32))&c)+uint32(_consts[59])))
		fs = *(*int32)(unsafe.Add(a, uint32(l1)+68))
		aj = base.I32_rotl(aW^fs, k)
		ft = *(*int32)(unsafe.Add(a, uint32(aj&c)+uint32(_consts[60])))
		fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(g)%32))&c)+uint32(_consts[61])))
		fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(h)%32))&c)+uint32(_consts[62])))
		fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aX = fo ^ fp ^ fq ^ fr ^ ft ^ fu ^ fv ^ fw ^ aV
		fx = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		ak = aX ^ fx
		fy = *(*int32)(unsafe.Add(a, uint32(ak&c)+uint32(_consts[56])))
		fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(g)%32))&c)+uint32(_consts[57])))
		fA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(h)%32))&c)+uint32(_consts[58])))
		fB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ak)>>(uint(i)%32))&c)+uint32(_consts[59])))
		fC = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		al = base.I32_rotl(aX^fC, k)
		fD = *(*int32)(unsafe.Add(a, uint32(al&c)+uint32(_consts[60])))
		fE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(g)%32))&c)+uint32(_consts[61])))
		fF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(h)%32))&c)+uint32(_consts[62])))
		fG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aY = fy ^ fz ^ fA ^ fB ^ fD ^ fE ^ fF ^ fG ^ aW
		fH = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		am = aY ^ fH
		fI = *(*int32)(unsafe.Add(a, uint32(am&c)+uint32(_consts[56])))
		fJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(g)%32))&c)+uint32(_consts[57])))
		fK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(h)%32))&c)+uint32(_consts[58])))
		fL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(am)>>(uint(i)%32))&c)+uint32(_consts[59])))
		fM = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		an = base.I32_rotl(aY^fM, k)
		fN = *(*int32)(unsafe.Add(a, uint32(an&c)+uint32(_consts[60])))
		fO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(g)%32))&c)+uint32(_consts[61])))
		fP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(h)%32))&c)+uint32(_consts[62])))
		fQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(i)%32))&c)+uint32(_consts[63])))
		aZ = fI ^ fJ ^ fK ^ fL ^ fN ^ fO ^ fP ^ fQ ^ aX
		fR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
		ao = aZ ^ fR
		fS = *(*int32)(unsafe.Add(a, uint32(ao&c)+uint32(_consts[56])))
		fT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(g)%32))&c)+uint32(_consts[57])))
		fU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(h)%32))&c)+uint32(_consts[58])))
		fV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ao)>>(uint(i)%32))&c)+uint32(_consts[59])))
		fW = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		ap = base.I32_rotl(aZ^fW, k)
		fX = *(*int32)(unsafe.Add(a, uint32(ap&c)+uint32(_consts[60])))
		fY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(g)%32))&c)+uint32(_consts[61])))
		fZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(h)%32))&c)+uint32(_consts[62])))
		f0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ap)>>(uint(i)%32))&c)+uint32(_consts[63])))
		a0 = fS ^ fT ^ fU ^ fV ^ fX ^ fY ^ fZ ^ f0 ^ aY
		f1 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
		aq = a0 ^ f1
		f2 = *(*int32)(unsafe.Add(a, uint32(aq&c)+uint32(_consts[56])))
		f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(g)%32))&c)+uint32(_consts[57])))
		f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(h)%32))&c)+uint32(_consts[58])))
		f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aq)>>(uint(i)%32))&c)+uint32(_consts[59])))
		f6 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		ar = base.I32_rotl(a0^f6, k)
		f7 = *(*int32)(unsafe.Add(a, uint32(ar&c)+uint32(_consts[60])))
		f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(g)%32))&c)+uint32(_consts[61])))
		f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(h)%32))&c)+uint32(_consts[62])))
		ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ar)>>(uint(i)%32))&c)+uint32(_consts[63])))
		a1 = f2 ^ f3 ^ f4 ^ f5 ^ f7 ^ f8 ^ f9 ^ ga ^ aZ
		gb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		as = a1 ^ gb
		gc = *(*int32)(unsafe.Add(a, uint32(as&c)+uint32(_consts[56])))
		gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(g)%32))&c)+uint32(_consts[57])))
		ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(h)%32))&c)+uint32(_consts[58])))
		gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(as)>>(uint(i)%32))&c)+uint32(_consts[59])))
		gg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		at = base.I32_rotl(a1^gg, k)
		gh = *(*int32)(unsafe.Add(a, uint32(at&c)+uint32(_consts[60])))
		gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(g)%32))&c)+uint32(_consts[61])))
		gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(h)%32))&c)+uint32(_consts[62])))
		gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(i)%32))&c)+uint32(_consts[63])))
		a2 = gc ^ gd ^ ge ^ gf ^ gh ^ gi ^ gj ^ gk ^ a0
		gl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		au = a2 ^ gl
		gm = *(*int32)(unsafe.Add(a, uint32(au&c)+uint32(_consts[56])))
		gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(g)%32))&c)+uint32(_consts[57])))
		gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(h)%32))&c)+uint32(_consts[58])))
		gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(i)%32))&c)+uint32(_consts[59])))
		gr = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		av = base.I32_rotl(a2^gr, k)
		gs = *(*int32)(unsafe.Add(a, uint32(av&c)+uint32(_consts[60])))
		gt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(g)%32))&c)+uint32(_consts[61])))
		gu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(h)%32))&c)+uint32(_consts[62])))
		gv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(i)%32))&c)+uint32(_consts[63])))
		a3 = gm ^ gn ^ gp ^ gq ^ gs ^ gt ^ gu ^ gv ^ a1
		gw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		aw = a3 ^ gw
		gx = *(*int32)(unsafe.Add(a, uint32(aw&c)+uint32(_consts[56])))
		gy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(g)%32))&c)+uint32(_consts[57])))
		gz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(h)%32))&c)+uint32(_consts[58])))
		gA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(i)%32))&c)+uint32(_consts[59])))
		gB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		ax = base.I32_rotl(a3^gB, k)
		gC = *(*int32)(unsafe.Add(a, uint32(ax&c)+uint32(_consts[60])))
		gD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(g)%32))&c)+uint32(_consts[61])))
		gE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(h)%32))&c)+uint32(_consts[62])))
		gF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(i)%32))&c)+uint32(_consts[63])))
		br = gx ^ gy ^ gz ^ gA ^ gC ^ gD ^ gE ^ gF ^ a2
		gG = *(*int32)(unsafe.Add(a, uint32(l1)))
		bs = a3
		a4 = br
		bt = aB
		o = br ^ gG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l1+bt)))
	ay = base.I32_rotl(a4^gH, int32(28))
	l = 252
	gI = *(*int32)(unsafe.Add(a, uint32(ay&l)+uint32(_consts[60])))
	bu = 24
	gJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(bu)%32))&l)+uint32(_consts[59])))
	az = 16
	gK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(az)%32))&l)+uint32(_consts[58])))
	gL = *(*int32)(unsafe.Add(a, uint32(o&l)+uint32(_consts[56])))
	aA = 8
	gM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(aA)%32))&l)+uint32(_consts[57])))
	gN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(aA)%32))&l)+uint32(_consts[61])))
	gO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(az)%32))&l)+uint32(_consts[62])))
	gP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>(uint(bu)%32))&l)+uint32(_consts[63])))
	bv = 29
	bw = base.I32_rotl(gI^(gJ^(gK^(gL^gM)))^gN^gO^gP^bs, bv)
	bx = 1
	by = base.I32_rotl(a4, bv)
	bz = (int32(uint32(bw)>>(uint(bx)%32)) ^ by) & 1431655765
	bA = bz ^ by
	bB = bz<<(uint(bx)%32) ^ bw
	bC = (int32(uint32(bA)>>(uint(aA)%32)) ^ bB) & 16711935
	bD = bC ^ bB
	bE = 2
	bF = bC<<(uint(aA)%32) ^ bA
	bG = (int32(uint32(bD)>>(uint(bE)%32)) ^ bF) & 858993459
	bH = bG<<(uint(bE)%32) ^ bD
	bI = bG ^ bF
	bJ = bH&65535 ^ int32(uint32(bI)>>(uint(az)%32))
	bK = bJ ^ bH
	bL = 4
	bM = bJ<<(uint(az)%32) ^ bI
	bN = (int32(uint32(bK)>>(uint(bL)%32)) ^ bM) & 252645135
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN ^ bM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bN<<(uint(bL)%32) ^ bK
	return
}
func Fn20626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, cr, f, a5, cs, ct, cu, cv, cw, cx, b, cy, q, cz, a6, a7 int32
	var av, a8, a9, cA, j, aw, ba, cB, cC, cD, cE, cF, ax, cG, bb, bc int32
	var cH, cI, T, cJ, cK, cL, cM, cN, cO, r, bd, be, bf, cP, cQ, U int32
	var cR, bg, cS, cT, cU, V, bh, ay, cV, cW, cX, cY, bi, cZ, s, W int32
	var c, bj, bk, bl, i, az, aA, d, e, aB, bm, bn, c0, c1, bo, bp int32
	var aC, c2, X, aD, Y, c3, Z, c4, bq, c5, c6, c7, aa, br, aE, k int32
	var c8, c9, da, db, bs, dc, bt, dd, bu, aF, de, df, dg, dh, t, di int32
	var bv, aG, dj, dk, dl, dm, u, bw, aH, dn, do, dp, dq, v, bx, by int32
	var aI, dr, ds, dt, du, w, bz, dv, bA, aJ, dw, dx, dy, dz, x, bB int32
	var dA, ab, dB, bC, dC, dD, dE, ac, aK, aL, dF, bD, dG, dH, dI, ad int32
	var bE, ae, dJ, bF, y, g, dK, aM, dL, aN, dM, dN, dO, af, dP, l int32
	var dQ, dR, dS, dT, dU, dV, z, bG, bH, o, ag, aO, bI, dW, bJ, bK int32
	var A, dX, dY, dZ, d0, aP, aQ, d1, d2, d3, d4, B, bL, aR, d5, d6 int32
	var d7, d8, C, d9, ea, D, eb, ec, bM, ed, ee, ef, eg, E, bN, aS int32
	var eh, bO, ei, ej, ek, ah, bP, el, em, en, eo, bQ, bR, bS, bT, F int32
	var aT, ai, ep, eq, er, es, bU, bV, et, eu, ev, ew, G, bW, bX, bY int32
	var aj, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, n, eT, bZ, p, eU, b0, eV, eW, eX int32
	var ak, b1, al, eY, b2, eZ, e0, e1, am, b3, an, e2, e3, e4, b4, e5 int32
	var H, b5, ao, e6, e7, e8, b6, e9, fa, fb, fc, I, b7, ap, fd, fe int32
	var ff, b8, b9, fg, fh, fi, J, ca, fj, fk, fl, fm, cb, fn, aU, cc int32
	var fo, aq, fp, fq, fr, fs, K, aV, ft, fu, fv, fw, cd, fx, aW, fy int32
	var fz, fA, fB, L, ce, aX, fC, fD, fE, fF, N, aY, fG, fH, fI, fJ int32
	var fK, cf, O, cg, ch, aZ, fL, fM, fN, fO, P, ci, ar, fP, cj, fQ int32
	var fR, fS, as, ck, a0, fT, cl, fU, fV, fW, at, cm, au, fX, fY, fZ int32
	var f0, Q, a1, f1, f2, f3, f4, cn, f5, a2, f6, f7, f8, f9, R, co int32
	var a3, ga, gb, gc, gd, S, a4, ge, gf, gg, gh, gi, cp int32
	var cq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = df, dk, do, ds, dx, dG, dM, dT, d2, d6, ee, ei, eu, eN, eP, fa
	_, _, _, _, _, _, _, _ = ff, fg, fz, fD, fM, fU, f7, gb
	h = l4 + 9
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cr < h {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5 == 0 {
		goto p
	}
	b = a5
q:
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if cy != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 0 {
		goto r
	}
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if a7 == 0 {
		goto t
	}
	av = a6 + 12
	a8 = -1
u:
	a9 = a8 + 1
	cA = *(*int32)(unsafe.Add(a, uint32(av)))
	if cA != a7 {
		av = av + 16
		a8 = a9
		goto u
	}
	j = a9
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)+364))
	if ba == 0 {
		T = q
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+181)))
	if cB != 0 {
		T = q
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if cC != 0 {
		T = q
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)+368))
	cE = *(*int32)(unsafe.Add(a, uint32(a6+j<<4)))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ax = m.T0[ba].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, cD, 28, q, 0, cE, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if ax == 1 {
		goto w
	}
	if ax&-3 == 0 {
		goto x
	}
	bb = 1
	bc = 8651362
y:
	Fn19917(m, l0, bc, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	goto o
p:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cs != 0 {
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if ct&8 != 0 {
		goto h
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	cv = cu | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(cv)
h:
	cw = Fn20048(m, l0)
	a = m.M
	cx = m.ExcPending
	if cx == 0 {
		b = cw
		goto q
	}
a:
	return
b:
	return
r:
	cz = Fn20077(m, 9272116, q, 23762500, 92)
	a = m.M
	if cz == 0 {
		goto b
	}
	goto s
t:
	j = -32768
	goto v
c:
	if j == 1 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+j<<4)+4))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+9)))
	if cM == 0 {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn20637(m, l0, j, cN, 0, T)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
i:
	r = l4 + 6
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	be = l5 + 2
	if be < bd {
		goto z
	}
	bf = be
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bf
	Fn20478(m, l0, l5, j, l1, 114)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cR <= U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U + 1
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = cU + U*20
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(V))) = 118
	ay = U
C:
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+87)))
	if cW == 0 {
		goto D
	}
E:
	s = l4 + 8
	W = l4 + 7
	c = l4 + 4
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj != 0 {
		goto F
	}
	ch = 1
G:
	if l2 != 0 {
		goto b
	}
	if ch == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fL <= aZ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 1
	fO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = fO + aZ*20
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(P))) = 100
I:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fP <= ar {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar + 1
	fS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = fS + ar*20
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(as))) = 17
	ck = ar
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fT <= a0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0 + 1
	fW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = fW + a0*20
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(at))) = 77
M:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fX <= au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = f0 + au*20
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(Q))) = 99
	a1 = au
O:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+87)))
	if f2 == 0 {
		goto P
	}
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f6 <= a2 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2 + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = f9 + a2*20
	co = 0
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(R))) = 129
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ga <= a3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3 + 1
	gd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = gd + a3*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(S))) = 130
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < a4 {
		goto V
	}
W:
	gg = *(*int32)(unsafe.Add(a, uint32(b)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+87)))
	if gh != 0 {
		goto X
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cp = gi + ck*20
Y:
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = a4
	goto b
x:
	if ax != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = cI
	goto c
w:
	bb = 23
	bc = 8893576
	goto y
z:
	bf = bd
	goto A
B:
	bg = 0
	cS = Fn20060(m, b, 118, bg, r, bg)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ay = cS
	goto C
D:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay < 0 {
		goto Z
	}
	bi = ay
aa:
	Fn20051(m, b, cX+bi*20, cQ, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto E
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bi = cY - 1
	goto aa
F:
	bk = l4 + 5
	bl = l4 + 3
	i = l4 + 2
	az = 1
	aA = l4 + az
	d = l5 + az
	e = bj
	aB = az
ab:
	if l2 != e {
		goto ac
	}
	bm = 0
ad:
	if bm != 0 {
		O = aB
		goto f
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if c0&128 == 0 {
		goto j
	}
	if bn&3 != 2 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	X = bo
	aD = c1
	Y = bo
k:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c4 <= Z {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aa = c7 + Z*20
	br = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(aa))) = 118
	aE = Z
af:
	k = Y - 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+87)))
	if c9 == 0 {
		goto ag
	}
ah:
	bt = k + h
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dd < bt {
		goto ai
	}
aj:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	de = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if de <= aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF + 1
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = dh + aF*20
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t))) = 114
al:
	Fn20577(m, l0, e)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)+496))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dj <= aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = dm + aG*20
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(u))) = 73
an:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dn <= aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH + 1
	dq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = dq + aH*20
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v))) = 73
ap:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dr <= aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 1
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = du + aI*20
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(w))) = 73
ar:
	dv = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bA = int32(uint32(dv)>>11) & 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dw <= aJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ + 1
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = dz + aJ*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = 100
at:
	bB = 0
	Fn20650(m, l0, bB, i, aA, 4, 23785056, bB)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dB <= ab {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab + 1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = dE + ab*20
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(ac))) = 36
	aK = ab
av:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dF <= aL {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL + 1
	dI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ad = dI + aL*20
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(ad))) = 73
ax:
	if c3 != 0 {
		goto ay
	}
	ae = 0
az:
	if uint32(Y) < 2 {
		goto aA
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = bF - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	g = Fn19876(m, f, base.I64_extend_i32_u(k<<2))
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if g == 0 {
		O = ae
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dL <= aM {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM + 1
	dO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	af = dO + aM*20
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(af)+1)) = cq
	dP = 9
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(af)+9)) = cq
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 0
aC:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if k != 1 {
		goto d
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	if dQ != 1 {
		goto d
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if dR == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dS <= l {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l + 1
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = dV + l*20
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z))) = 52
d:
	bH = 0
	o = bH
	ag = bH
aE:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+84)))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(dW+ag)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+181)))
	A = Fn20113(m, aO, bI, bJ, bK)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bK != 0 {
		aP = A
		goto l
	}
	if A != 0 {
		goto aF
	}
aG:
	dZ = Fn20413(m, l0, bI, A, bJ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aP = dZ
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d1 <= aQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = d4 + aQ*20
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(B))) = 73
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d5 <= aR {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = d8 + aR*20
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(C))) = 96
aK:
	d9 = Fn20477(m, b, 53, c, 0, o+h, aP, -2)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag+g))) = d9
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < D {
		goto aL
	}
aM:
	bM = o + 1
	if k != bM {
		o = bM
		ag = ag + 4
		goto aE
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ed <= D {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = eg + D*20
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bN
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(E))) = 73
aO:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eh <= aS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS + 1
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = ek + aS*20
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(ah))) = 9
aQ:
	el = *(*int32)(unsafe.Add(a, uint32(b)+108))
	em = *(*int32)(unsafe.Add(a, uint32(b)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+87)))
	if en != 0 {
		goto aR
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bQ = 20
	bR = eo + l*bQ - bQ
aS:
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = el
	bS = 1
	if k <= bS {
		goto aT
	}
	bT = k
aU:
	F = 0
	aT = g
aV:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ep = *(*int32)(unsafe.Add(a, uint32(b)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+87)))
	if eq != 0 {
		goto aW
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+104))
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	bU = er + es*20
aX:
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = ai
	bV = F + h
	et = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if et <= ai {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai + 1
	ew = *(*int32)(unsafe.Add(a, uint32(b)+104))
	G = ew + ai*20
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G))) = 96
aZ:
	bW = F + 1
	if bT != bW {
		F = bW
		aT = aT + 4
		goto aV
	}
	bX = 0
	bY = bX - bF
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	ey = *(*int32)(unsafe.Add(a, uint32(aj)+68))
	if ex+ey < bX {
		goto a0
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eA+bY<<2))) = eB
a1:
	eC = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(eC) <= uint32(g) {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)+348))
	if uint32(eD) <= uint32(g) {
		goto a2
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+352))
	if uint32(g) < uint32(eF) {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = eG
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = g
	n = l
e:
	Fn20650(m, l0, 1, aA, c, 2, 23785096, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eU = *(*int32)(unsafe.Add(a, uint32(f)+496))
	if eU != 0 {
		goto a3
	}
	if bZ <= p {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	fi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = fi + p*20
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ca
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(J))) = 40
g:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if fj != 0 {
		goto a5
	}
	aU = aK
a6:
	cc = 0
	Fn20650(m, l0, cc, aA, s, 1, 23785136, cc)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fp <= aq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = fs + aq*20
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(K))) = 99
	aV = aq
a8:
	ft = *(*int32)(unsafe.Add(a, uint32(b)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+87)))
	if fu == 0 {
		goto a9
	}
ba:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fy <= aW {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = fB + aW*20
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(L))) = 129
bc:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fC <= aX {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = fF + aX*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(N))) = 130
be:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < aY {
		goto bf
	}
bg:
	if aU == 0 {
		O = ae
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+87)))
	if fJ != 0 {
		goto bh
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cf = fK + aU*20
bi:
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = aY
	O = ae
f:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cg != 0 {
		e = cg
		aB = O
		goto ab
	}
	ch = base.B2i32(O&255 != 0)
	goto G
ac:
	bm = l2
	goto ad
j:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+52)))
	if bn&8 == 0 {
		X = aC
		aD = bp
		Y = aC
		goto k
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	X = aC
	aD = bp
	Y = c2
	goto k
ae:
	bq = 0
	c5 = Fn20060(m, b, 118, bq, W, bq)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aE = c5
	goto af
ag:
	da = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE < 0 {
		goto bj
	}
	bs = aE
bk:
	Fn20051(m, b, da+bs*20, aD, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ah
bj:
	db = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = db - 1
	goto bk
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bt
	goto aj
ak:
	df = Fn20060(m, b, 114, d, bu, j)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto al
am:
	dk = Fn20060(m, b, 73, bv, bk, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto an
ao:
	do = Fn20060(m, b, 73, X, i, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto ap
aq:
	ds = Fn20060(m, b, 73, by, bl, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ar
as:
	dx = Fn20060(m, b, 100, d, c, bA)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto at
au:
	bC = 0
	dC = Fn20060(m, b, 36, d, bC, bC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aK = dC
	goto av
aw:
	bD = 0
	dG = Fn20060(m, b, 73, bD, i, bD)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto ax
ay:
	ae = aB
	goto az
aA:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = dJ
	goto e
aB:
	aN = 0
	dM = Fn20060(m, b, 9, aN, aN, aN)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aC
aD:
	dT = Fn20060(m, b, 52, h, y, 0)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto d
aF:
	dY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dY != 0 {
		aP = A
		goto l
	}
	goto aG
aH:
	d2 = Fn20060(m, b, 73, o, i, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aI
aJ:
	d6 = Fn20060(m, b, 96, d, o, c)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto aK
aL:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ec = 128
	*(*uint16)(unsafe.Add(a, uint32(eb+D*20-18))) = uint16(ec)
	goto aM
aN:
	ee = Fn20060(m, b, 73, k, i, 0)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aO
aP:
	bO = 0
	ei = Fn20060(m, b, 9, bO, y, bO)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto aQ
aR:
	bR = 25702520
	goto aS
aT:
	bT = bS
	goto aU
aW:
	bU = 25702520
	goto aX
aY:
	eu = Fn20060(m, b, 96, d, F, bV)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aZ
a0:
	Fn20617(m, aj, b, bY)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto a1
m:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if eH != 0 {
		goto bl
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[64]))
	if eJ != 0 {
		goto bm
	}
bn:
	eR = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[eR].(func(*base.Module, int32))(m, g)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	n = l
	goto e
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = eE
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = g
	n = l
	goto e
bl:
	Fn19856(m, f, g)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	n = l
	goto e
bm:
	eK = *(*int32)(unsafe.Add(a, _consts[66]))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 25702016
	eO = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = eO - eL
	eP = 25702052
	eQ = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = eQ - 1
	goto bn
a3:
	if bZ <= p {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	eX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = eX + p*20
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ak))) = 51
	b1 = p
bp:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eY <= al {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	am = e1 + al*20
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(am))) = 16
	b3 = al
br:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e2 <= an {
		goto bs
	}
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an + b4
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = e5 + an*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = 64792
	b5 = an
bt:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+87)))
	if e7 != 0 {
		goto bu
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b6 = e8 + b1*20
bv:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = ao
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e9 <= ao {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao + 1
	fc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = fc + ao*20
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I))) = 40
bx:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fd = *(*int32)(unsafe.Add(a, uint32(b)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+87)))
	if fe != 0 {
		goto by
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = 20
	*(*int32)(unsafe.Add(a, uint32(b8+b3*b9)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b8+b5*b9)+8)) = ap
	goto g
bo:
	b0 = 0
	eV = Fn20060(m, b, 51, c, b0, b0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	b1 = eV
	goto bp
bq:
	b2 = 0
	eZ = Fn20060(m, b, 16, c, b2, b2)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b3 = eZ
	goto br
bs:
	e3 = Fn20049(m, b, 24, d, 0, h, 1)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b5 = e3
	goto bt
bu:
	b6 = 25702520
	goto bv
bw:
	fa = Fn20060(m, b, 40, d, n, 0)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto bx
by:
	ff = 25702528
	*(*int32)(unsafe.Add(a, _consts[69])) = ap
	*(*int32)(unsafe.Add(a, _consts[69])) = ap
	goto g
a4:
	fg = Fn20060(m, b, 40, d, n, 0)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto g
a5:
	fk = *(*int32)(unsafe.Add(a, uint32(b)))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+87)))
	if fl != 0 {
		goto bz
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cb = fm + aK*20
bA:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = fn
	aU = 0
	goto a6
bz:
	cb = 25702520
	goto bA
a7:
	fq = Fn20060(m, b, 99, r, 3, c)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	aV = fq
	goto a8
a9:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV < 0 {
		goto bB
	}
	cd = aV
bC:
	Fn20051(m, b, fv+cd*20, 9130995, 0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto ba
bB:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cd = fw - 1
	goto bC
bb:
	fz = Fn20060(m, b, 129, l3, l4, 0)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto bc
bd:
	fD = Fn20060(m, b, 130, l3, c, l4)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto be
bf:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fH = 8
	*(*uint16)(unsafe.Add(a, uint32(fG+aY*20-18))) = uint16(fH)
	goto bg
bh:
	cf = 25702520
	goto bi
H:
	fM = Fn20060(m, b, 100, l5, s, 0)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto I
J:
	cj = 0
	fQ = Fn20060(m, b, 17, s, cj, cj)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ck = fQ
	goto K
L:
	cl = 0
	fU = Fn20060(m, b, 77, cl, W, cl)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto M
N:
	fY = Fn20060(m, b, 99, r, 3, c)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	a1 = fY
	goto O
P:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 < 0 {
		goto bD
	}
	cn = a1
bE:
	Fn20051(m, b, f3+cn*20, 9130995, 0)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto Q
bD:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cn = f4 - 1
	goto bE
R:
	f7 = Fn20060(m, b, 129, l3, l4, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	goto S
T:
	gb = Fn20060(m, b, 130, l3, c, l4)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto U
V:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gf = 8
	*(*uint16)(unsafe.Add(a, uint32(ge+a4*20-18))) = uint16(gf)
	goto W
X:
	cp = 25702520
	goto Y
}
func Fn20720(m *base.Module, l0 int32) {
	a := m.M
	var U, c, b, h, cE, a8, cF, e, p, am, v, an, cG, a9, ba, bb int32
	var bc, bd, cH, be, bf, ao, cI, V, j, l, cJ, bg, ap, bh, bi, bj int32
	var bk, bl, bm, cK, bn, bo, bp, cL, bq, aq, ar, br, bs, n, k, bt int32
	var as, cM, cN, cO, cP, w, bu, s, cQ, cR, at, bv, au, cS, bw, cT int32
	var cU, cV, W, bx, by, bz, av, cW, cX, cY, cZ, x, t, c0, c1, c2 int32
	var c3, y, bA, bB, aw, c4, c5, c6, c7, z, bC, ax, c8, c9, da, db int32
	var A, ay, dc, az, X, dd, Y, aA, aB, de, bD, df, dg, dh, bE, di int32
	var dj, bF, dk, g, bG, Z, dl, dm, dn, do, B, bH, aa, dp, aC, dq int32
	var dr, ds, dt, C, bI, du, dv, dw, bJ, o, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, bK, dQ, aD int32
	var D, dR, dS, dT, dU, E, aE, dV, bL, dW, dX, dY, ab, bM, dZ, d0 int32
	var d1, d2, bN, d3, d4, bO, bP, ac, d5, d6, d7, d8, d9, bQ, ad, ea int32
	var eb, ec, ed, F, bR, aF, ee, ef, eg, bS, bT, bU, aG, eh, aH, ei int32
	var aI, ej, aJ, ek, el, em, G, d, aK, ae, bV, aL, af, bW, en, bX int32
	var bY, eo, f, bZ, aM, ep, b0, eq, er, es, ag, b1, et, eu, b2, b3 int32
	var aN, ev, ew, ex, ey, ez, H, eA, aO, eB, eC, eD, eE, ah, b4, b5 int32
	var aP, eF, eG, eH, eI, I, eJ, b6, aQ, eK, eL, eM, eN, J, aR, eO int32
	var eP, eQ, eR, K, b7, b8, b9, aS, eS, eT, eU, eV, L, ca, cb, ai int32
	var eW, eX, eY, eZ, e0, cc, e1, e2, cd, ce, aT, aj, cf, e3, cg, ch int32
	var e4, i, u, ci, aU, e5, cj, e6, e7, e8, ak, ck, e9, cl, cm, aV int32
	var fa, fb, fc, fd, N, aW, fe, ff, fg, fh, O, cn, co, aX, aY, fi int32
	var fj, fk, fl, P, cp, cq, fm, cr, cs, fn, q, fo, ct, aZ, fp, fq int32
	var fr, fs, Q, a0, a1, ft, fu, fv, fw, r, a2, a3, fx, a4, fy, fz int32
	var fA, fB, R, cu, cv, a5, fC, fD, fE, fF, S, cw, cx, al, fG, fH int32
	var fI, fJ, fK, cy, a6, cz, fL, cA, cB, cC, a7, fM, fN, fO, fP, T int32
	var cD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cN, cT, cX, c1, c5, c9, dr, dI, dK, dS, dW, eb, eq, ew, eC, eG
	_, _, _, _, _, _, _, _, _, _, _, _ = eL, eP, eT, e6, fb, ff, fj, fq, fu, fz, fD, fN
	U = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if cE != 0 {
		goto q
	}
	G = c + 136
	d = h
r:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	if base.B2i32(ae != 23784352)&base.B2i32(ae != 23784362) == 0 {
		goto s
	}
	if base.B2i32(ae != 23784129)&base.B2i32(ae != 23784134) != 0 {
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(e2)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aT = ce - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aT
	aj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if cf == 0 {
		goto t
	}
	ch = cf - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ch)
	e4 = *(*int32)(unsafe.Add(a, uint32(G+ch&255<<2)))
	i = e4
u:
	u = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cd <= 2 {
		goto v
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cl = e9 + 2
	cm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fa <= aV {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV + 1
	fd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = fd + aV*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(N))) = 96
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fe <= aW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW + 1
	fh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	O = fh + aW*20
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(O))) = 137
y:
	co = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	if cd <= 1 {
		goto z
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if cq == 0 {
		goto A
	}
	cs = cq - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(cs)
	fn = *(*int32)(unsafe.Add(a, uint32(G+cs&255<<2)))
	q = fn
B:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ct = fo + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fp <= aZ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ + 1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = fs + aZ*20
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(Q))) = 96
D:
	if co == 23784129 {
		goto E
	}
	a0 = 108
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ft <= a1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1 + 1
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = fw + a1*20
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(a2)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(a2)
H:
	if q == 0 {
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(a3) {
		goto e
	}
	fx = a3 + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(G+a3<<2))) = q
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fy <= a4 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4 + 1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = fB + a4*20
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(R))) = 30
J:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+80))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fC <= a5 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5 + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	S = fF + a5*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(S))) = 96
L:
	cw = 0
	cx = cw - ce
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(al)+64))
	fH = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if fG+fH < cw {
		goto M
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+72))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(fJ+cx<<2))) = fK
N:
	if i == 0 {
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(cy) {
		goto c
	}
	a6 = cy
	cz = i
O:
	fL = a6 + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(G+a6<<2))) = cz
c:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cA != 0 {
		d = cA
		goto r
	}
P:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fM <= a7 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = fP + a7*20
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cD
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(T))) = 10
	return
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a8 != 0 {
		goto R
	}
	e = 0
S:
	p = *(*int32)(unsafe.Add(a, uint32(h)+60))
	am = *(*int32)(unsafe.Add(a, uint32(c)+64))
	v = am - 2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if an == 0 {
		goto T
	}
	ba = an - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ba)
	bb = ba & 255
	bc = *(*int32)(unsafe.Add(a, uint32(c+bb<<2)+136))
	if bb != 0 {
		goto U
	}
	bd = bc
V:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	be = cH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = be
	V = 0
	j = be
	l = bd
W:
	if e == 0 {
		goto X
	}
	if e == 1 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ap < e {
		goto Z
	}
	bh = ap - e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bi + e
	aq = bh
	ar = bi
aa:
	if e <= aq {
		goto ab
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bs + e
	n = ar
	k = bs + 1
f:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+48))
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cM <= as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 1
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = cP + as*20
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(w))) = 137
ad:
	s = am - 1
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	Fn20766(m, l0, cQ, n)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	at = h
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(at)+52))
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cS <= au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au + 1
	cV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	W = cV + au*20
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(W))) = 77
ag:
	by = *(*int32)(unsafe.Add(a, uint32(at)+36))
	if by != 0 {
		at = by
		goto ae
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)+88))
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cW <= av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = cZ + av*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x))) = 23
ai:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c0 <= t {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = c3 + t*20
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bA
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(y))) = 137
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c4 <= aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	z = c7 + aw*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(z))) = 55
am:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	switch bC - 67 {
	case 0:
		goto g
	default:
	case 19:
		goto an
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ay != 0 {
		goto ao
	}
	g = U
	bG = bC
ap:
	if bG&255 != 95 {
		aa = U
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dl <= Z {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z + 1
	do = *(*int32)(unsafe.Add(a, uint32(b)+104))
	B = do + Z*20
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B))) = 54
	aa = Z
k:
	if g != 0 {
		goto ar
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dV <= aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE + 1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = dY + aE*20
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(ab))) = 9
i:
	if aa == 0 {
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+87)))
	if d1 != 0 {
		goto at
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bN = d2 + aa*20
au:
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dZ
g:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20767(m, l0, h, p, 0, d3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bO = 0
	bP = bO - am
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+68))
	if d5+d6 < bO {
		goto av
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(d9+bP<<2))) = bQ
	ad = bQ
aw:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ea <= ad {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = ed + ad*20
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(F))) = 40
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ee = *(*int32)(unsafe.Add(a, uint32(b)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+87)))
	if ef != 0 {
		goto az
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bS = 20
	bT = eg + t*bS
	*(*int32)(unsafe.Add(a, uint32(bT-12))) = aF
	bU = bT + bS
aA:
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = aF
	if j == 0 {
		goto l
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(aG) {
		goto l
	}
	eh = aG + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(c+aG<<2)+136)) = j
l:
	if l == 0 {
		goto m
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(aH) {
		goto m
	}
	ei = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ei)
	*(*int32)(unsafe.Add(a, uint32(c+aH<<2)+136)) = l
m:
	if e == 0 {
		goto d
	}
	if e == 1 {
		goto aB
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if e <= el {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
d:
	Fn20719(m, l0, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto P
R:
	cF = *(*int32)(unsafe.Add(a, uint32(a8)))
	e = cF
	goto S
U:
	bf = 2
	ao = an - bf
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ao)
	cI = *(*int32)(unsafe.Add(a, uint32(c+ao&255<<(uint(bf)%32))+136))
	V = ao
	j = cI
	l = bc
	goto W
T:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a9 = cG + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a9
	bd = a9
	goto V
X:
	n = U
	k = U
	goto f
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bq + e
	aq = ap
	ar = bq + 1
	goto aa
aC:
	bo = 2
	bp = V - bo
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bp)
	cL = *(*int32)(unsafe.Add(a, uint32(c+bp&255<<(uint(bo)%32))+136))
	n = bl
	k = cL
	goto f
n:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = cK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bn
	n = bm
	k = bn
	goto f
aD:
	bj = V - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bj)
	bk = bj & 255
	bl = *(*int32)(unsafe.Add(a, uint32(c+bk<<2)+136))
	if bk != 0 {
		goto aC
	}
	bm = bl
	goto n
Y:
	if V&255 != 0 {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bg = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	bm = bg
	goto n
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq - e
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = br + e
	n = ar
	k = br
	goto f
ac:
	cN = Fn20060(m, b, 137, bt, l, 0)
	a = m.M
	cO = m.ExcPending
	if cO == 0 {
		goto ad
	}
a:
	return
af:
	bw = 0
	cT = Fn20060(m, b, 77, bw, bv, bw)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ag
ah:
	cX = Fn20060(m, b, 23, p, v, bz)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto ai
aj:
	c1 = Fn20060(m, b, 137, p, j, 0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto ak
al:
	c5 = Fn20060(m, b, 55, bB, v, j)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto am
an:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(c8 <= ax) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax + 1
		db = *(*int32)(unsafe.Add(a, uint32(b)+104))
		A = db + ax*20
		*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
		*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
		*(*int32)(unsafe.Add(a, uint32(A))) = 54
		goto g
	}
	c9 = Fn20060(m, b, 54, l, s, j)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto g
ao:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	X = Fn20567(m, dc, az, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if az <= 0 {
		goto o
	}
	if X == 0 {
		goto o
	}
	Y = ay + 8
	aA = 0
	aB = X + 20
aE:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	bD = Fn20086(m, c, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if bD != 0 {
		goto aF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	bE = dh
aG:
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE
	di = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	*(*uint8)(unsafe.Add(a, uint32(di+aA))) = uint8(dj)
	bF = aA + 1
	if az != bF {
		Y = Y + 16
		aA = bF
		aB = aB + 4
		goto aE
	}
o:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	g = X
	bG = dk
	goto ap
aF:
	bE = bD
	goto aG
aq:
	dm = Fn20060(m, b, 54, l, 0, j)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aa = dm
	goto k
ar:
	Fn20766(m, l0, p, k)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dq <= aC {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC + 1
	dt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = dt + aC*20
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C))) = 92
aI:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+87)))
	if du != 0 {
		goto aJ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bK = dO + dP*20
	*(*int32)(unsafe.Add(a, uint32(bK-4))) = g
	dQ = 247
	*(*uint8)(unsafe.Add(a, uint32(bK-19))) = uint8(dQ)
b:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	D = aD + 1
	dR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dR <= aD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	E = dU + aD*20
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = 14
	goto i
aH:
	dr = Fn20060(m, b, 92, k, n, e)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto aI
aJ:
	dv = *(*int32)(unsafe.Add(a, uint32(bI)+528))
	if dv != 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = dw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(o)+356))
	if uint32(dx) <= uint32(g) {
		goto aL
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)+348))
	if uint32(dy) <= uint32(g) {
		goto aM
	}
	dA = *(*int32)(unsafe.Add(a, uint32(o)+352))
	if !(uint32(g) < uint32(dA)) {
		dB = *(*int32)(unsafe.Add(a, uint32(o)+336))
		*(*int32)(unsafe.Add(a, uint32(g))) = dB
		*(*int32)(unsafe.Add(a, uint32(o)+336)) = g
		goto b
	}
aL:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+528))
	if dC != 0 {
		goto aN
	}
	dE = *(*int32)(unsafe.Add(a, _consts[64]))
	if dE != 0 {
		goto aO
	}
aP:
	dM = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[dM].(func(*base.Module, int32))(m, g)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto b
aM:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	*(*int32)(unsafe.Add(a, uint32(o)+344)) = g
	goto b
aN:
	Fn19856(m, o, g)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
aO:
	dF = *(*int32)(unsafe.Add(a, _consts[66]))
	dG = m.T0[dF].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = 25702016
	dJ = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = dJ - dG
	dK = 25702052
	dL = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = dL - 1
	goto aP
aK:
	dS = Fn20060(m, b, 14, D, s, D)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto i
as:
	bL = 0
	dW = Fn20060(m, b, 9, bL, s, bL)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto i
at:
	bN = 25702520
	goto au
av:
	Fn20617(m, ac, b, bP)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = d8
	goto aw
ax:
	eb = Fn20060(m, b, 40, p, t, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, _consts[69])) = aF
	bU = 25702520
	goto aA
aB:
	if k == 0 {
		goto p
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(aI) {
		goto p
	}
	ej = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(c+aI<<2)+136)) = k
p:
	if n == 0 {
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(aJ) {
		goto d
	}
	ek = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(c+aJ<<2)+136)) = n
	goto d
s:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aL = bV - 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	af = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bW == 0 {
		goto aQ
	}
	bY = bW - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bY)
	eo = *(*int32)(unsafe.Add(a, uint32(G+bY&255<<2)))
	f = eo
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ep <= aM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM + 1
	es = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ag = es + aM*20
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(ag))) = 77
aT:
	et = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	if et == 23784352 {
		goto aU
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eB <= aO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO + 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = eE + aO*20
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967369
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF <= aP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP + 1
	eI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	I = eI + aP*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(I))) = 107
aX:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b6 = eJ + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eK <= aQ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 1
	eN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	J = eN + aQ*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(J))) = 55
aZ:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eO <= aR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR + 1
	eR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = eR + aR*20
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K))) = 30
a1:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eS <= aS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS + 1
	eV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = eV + aS*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(L))) = 96
a3:
	ca = 0
	cb = ca - bV
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(ai)+64))
	eX = *(*int32)(unsafe.Add(a, uint32(ai)+68))
	if eW+eX < ca {
		goto a4
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eZ+cb<<2))) = e0
a5:
	if f == 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if uint32(cc) < 8 {
		a6 = cc
		cz = f
		goto O
	}
	goto c
aQ:
	en = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = en + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bX
	f = bX
	goto aR
aS:
	b0 = 0
	eq = Fn20060(m, b, 77, b0, bZ, b0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aT
aU:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+80))
	b2 = eu + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ev <= aN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN + 1
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = ez + aN*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(H))) = 96
	Fn20718(m, c, f, 2)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto j
a6:
	ew = Fn20060(m, b, 96, b3, b2, f)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn20718(m, c, f, 2)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto j
aV:
	eC = Fn20060(m, b, 73, 1, f, 0)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto j
aW:
	eG = Fn20060(m, b, 107, f, b5, f)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto aX
aY:
	eL = Fn20060(m, b, 55, b6, aL, f)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aZ
a0:
	eP = Fn20060(m, b, 30, af, 0, f)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto a1
a2:
	eT = Fn20060(m, b, 96, af, b9, b8)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto a3
a4:
	Fn20617(m, ai, b, cb)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto a5
t:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cg = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cg
	i = cg
	goto u
v:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(e5 <= aU) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU + 1
		e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
		ak = e8 + aU*20
		ck = 0
		*(*int32)(unsafe.Add(a, uint32(ak)+16)) = ck
		*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ck
		*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ci
		*(*int64)(unsafe.Add(a, uint32(ak))) = 77
		goto h
	}
	cj = 0
	e6 = Fn20060(m, b, 77, cj, ci, cj)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto h
w:
	fb = Fn20060(m, b, 96, u, cl, cm)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto h
x:
	ff = Fn20060(m, b, 137, u, i, 0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto y
z:
	if co == 23784129 {
		goto a7
	}
	aX = -1
a8:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fi <= aY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY + 1
	fl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = fl + aY*20
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(P))) = 88
	goto e
a7:
	aX = 1
	goto a8
a9:
	fj = Fn20060(m, b, 88, i, aX, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto e
A:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = fm + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cr
	q = cr
	goto B
C:
	fq = Fn20060(m, b, 96, u, ct, q)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto D
E:
	a0 = 107
	goto F
G:
	fu = Fn20060(m, b, a0, q, i, i)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto H
I:
	fz = Fn20060(m, b, 30, aj, aT, i)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto J
K:
	fD = Fn20060(m, b, 96, aj, cv, cu)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto L
M:
	Fn20617(m, al, b, cx)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto N
Q:
	fN = Fn20060(m, b, 10, cC, cB, 0)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	return
}
func Fn21099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cJ, gZ, b, cK, cL, g0, ah, g1, g2, g3, g4, cM, cN, g5, cO, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, c, hh, hi, hj, aF, hk int32
	var hl, hm, cP, hn, ho, cQ, cR, aG, hp, br, hq, hr, hs, ht, hu, hv int32
	var hw, cS, hx, cT, aH, cU, bs, hy, cV, hz, bt, hA, hB, hC, hD, hE int32
	var bu, cW, hF, hG, bv, cX, hH, Z, U, Q, cY, cZ, d, aI, c0, c1 int32
	var c2, r, bw, c3, c4, c5, bx, c6, ai, c7, aJ, c8, by, c9, da, bz int32
	var aK, db, dc, dd, de, df, dg, hI, dh, s, hJ, aL, aa, bA, di, V int32
	var W, R, e, n, f, dj, bB, dk, dl, dm, t, bC, dn, do, dp, bD int32
	var dq, aj, dr, aM, ds, bE, dt, du, bF, aN, dv, dw, dx, dy, dz, dA int32
	var hK, dB, u, hL, bG, bH, v, ab, hM, hN, hO, dC, hP, hQ, dD, dE int32
	var aO, ak, hR, hS, dF, ac, aP, hT, hU, ad, g, dG, bI, dH, dI, dJ int32
	var w, bJ, dK, dL, dM, bK, dN, al, dO, aQ, dP, bL, dQ, dR, bM, aR int32
	var dS, dT, dU, dV, dW, dX, hV, dY, x, hW, aS, aT, o, hX, hY, hZ int32
	var dZ, h0, h1, aU, h, d0, bN, d1, d2, d3, y, bO, d4, d5, d6, bP int32
	var d7, am, d8, aV, d9, bQ, ea, eb, bR, aW, ec, ed, ee, ef, eg, eh int32
	var h2, ei, z, h3, h4, aX, aY, ej, bS, i, ek, bT, el, em, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, en, A, bU, eo, ep, eq, bV, er int32
	var an, es, aZ, et, bW, eu, ev, bX, a0, ew, ex, ey, ez, eA, eB, ig int32
	var eC, B, ih, a1, S, ii, ij, ik, eD, il, im, a2, in, a3, j, eE int32
	var bY, eF, eG, eH, C, bZ, eI, eJ, eK, b0, eL, ao, eM, a4, eN, b1 int32
	var eO, eP, b2, a5, eQ, eR, eS, eT, eU, eV, io, eW, D, ip, a6, iq int32
	var a7, E, p, ap, X, ae, aq, ir, is, it, eX, iu, iv, b3, eY, iw int32
	var b4, ix, eZ, iy, iz, iA, b5, iB, iC, e0, e1, iD, e2, iE, iF, iG int32
	var e3, iH, iI, iJ, a8, e4, b6, iK, e5, iL, iM, iN, b7, iO, iP, e6 int32
	var e7, iQ, e8, iR, k, e9, b8, fa, fb, fc, F, b9, fd, fe, ff, ca int32
	var fg, ar, fh, a9, fi, cb, fj, fk, cc, ba, fl, fm, fn, fo, fp, fq int32
	var iS, fr, G, iT, bb, bc, iU, cd, fs, iV, ce, iW, ft, iX, H, I int32
	var cf, fu, fv, fw, cg, fx, as, fy, bd, fz, ch, fA, fB, ci, be, fC int32
	var fD, fE, fF, fG, fH, iY, fI, J, iZ, i0, i1, i2, fJ, i3, i4, i5 int32
	var bf, i6, K, i7, i8, i9, fK, fL, fM, cj, fN, ja, fO, ck, jb, jc int32
	var jd, bg, fP, cl, fQ, fR, fS, je, jf, cm, cn, co, fT, fU, jg, at int32
	var jh, fV, fW, fX, fY, fZ, f0, ji, jj, f1, jk, jl, jm, jn, jo, f2 int32
	var jp, jq, f3, jr, T, js, f4, jt, f5, ju, jv, f6, cp, f7, jw, jx int32
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, f8, f9, jI, jJ, cq, jK int32
	var bh, ga, jL, jM, jN, jO, gb, gc, af, au, cr, q, jP, bi, jQ, gd int32
	var jR, jS, ge, av, gf, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, j5, gg, j6, j7, cs, aw, ax, bj, j8, j9, ka, kb, kc, kd, ke int32
	var kf, kg, kh, bk, bl, ki, ag, ay, Y, ct, cu, kj, kk, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, cv, ku, kv, cw, kw, kx, ky, gh, kz, kA int32
	var L, N, cx, gi, gj, gk, cy, gl, az, gm, bm, gn, cz, gp, gq, cA int32
	var bn, gr, gs, gt, gu, gv, gw, kB, gx, O, gy, gz, kC, l, gA, cB int32
	var gB, gC, gD, P, cC, gE, gF, gG, cD, gH, aA, gI, bo, gJ, cE, gK int32
	var gL, cF, bp, gM, gN, gO, gP, gQ, kD, gR, kE, bq, kF, kG, kH, kI int32
	var kJ, cG, kK, kL, kM, aB, kN, gS int32
	var kO, gT, kP, gU, aC, aD, gV, kQ, cH, kR, gW, cI, aE, kS, kT, gX int64
	var gY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ha, hc, ht, hF, h9, ib, jC, jE, jZ, j1, kc, ke, kn, kp
	cJ = 0
	gZ = m.G0
	b = gZ - 176
	m.G0 = b
	base.MemoryFill(m, l5, cJ, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if cK == cJ {
		goto U
	}
	c = cK
V:
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if hh != 0 {
		goto n
	}
	gT = int64(*(*int32)(unsafe.Add(a, uint32(l4))))
	hi = Fn20025(m, c, 0)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi != 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+17)))
	if hk&144 != 0 {
		goto W
	}
	hm = 4
	*(*uint16)(unsafe.Add(a, uint32(aF)+16)) = uint16(hm)
	*(*int64)(unsafe.Add(a, uint32(aF))) = gT
D:
	cP = 1
	hn = Fn20025(m, c, cP)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if l1 == 0 {
		goto s
	}
	if hn != 0 {
		goto s
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cR = 0
	aG = Fn19921(m, cQ+40, l1, base.I64_extend_i32_s(l2), cR, cR)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(br)+84)))
	*(*uint8)(unsafe.Add(a, uint32(cQ)+58)) = uint8(hq)
	if aG == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(br)+64)) = aG
	Fn19925(m, br, aG)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	ht = Fn19916(m, hs, aG)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
s:
	hv = Fn19905(m, c)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if hv == 100 {
		goto X
	}
	aH = 1
	cU = cP
Y:
	if c == 0 {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	kP = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < kP {
		goto aa
	}
ab:
	cV = Fn19915(m, c)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(hA)
	gU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = gU
	hB = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(hB)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bt
	if cV == bt {
		goto ac
	}
ad:
	hD = Fn19916(m, bs, cV)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	bu = hD
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bu
	cW = 1
	hF = Fn20025(m, c, cW)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if bv < aH {
		goto ae
	}
	cX = bv
af:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = cX - 1
	Fn21084(m, l0, l5)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if Z == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(Z)))
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d = Q + cZ
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cY <= base.I32_extend8_s(aI) {
		aL = cW
		aa = aI
		goto t
	}
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	c1 = c0 & 255
	if 0 <= c0 {
		goto ag
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= c2 {
		goto ah
	}
	r = b + 168
	bw = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= bw {
		goto ai
	}
	c3 = 255
	c4 = bw & c3
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	bx = c5 & c3
	if 0 <= c5 {
		goto aj
	}
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	ai = (c6&127 | c4<<14) & 2080895
	if 0 <= c6 {
		goto ak
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aJ = (bx<<14 | c7&127) & 2080895
	if 0 <= c7 {
		goto al
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	by = c8 | ai<<14
	c9 = base.I32_extend8_s(c8)
	if 0 <= c9 {
		goto am
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	bz = da&255 | aJ<<14
	aK = aJ | ai<<7
	if 0 <= da {
		goto an
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	dc = db&255 | by<<14
	if 0 <= db {
		goto ao
	}
	de = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	df = de&255 | bz<<14
	dg = dc & 2080895
	if 0 <= de {
		goto ap
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	dh = 15
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(df<<8&532709120|(hI|dg<<(uint(dh)%32))) | base.I64_extend_i32_u(int32(uint32(c9)>>3)&dh|aK<<4)<<32
	s = 9
c:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aL = s
	aa = hJ & 2147483647
t:
	if uint32(aa) <= uint32(U) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	iE = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(l5)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iH = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	Fn21031(m, e3, 9280791, b+48)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
b:
	if l3&264 == 8 {
		goto o
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if jh != 0 {
		goto o
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	fW = fV | 1
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if fX == 0 {
		goto o
	}
	fY = l3 & 2
	if fY != 0 {
		goto ar
	}
	f0 = fW
as:
	if cU|base.B2i32(aH < bv) != 0 {
		goto F
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l5)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	f1 = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if f1 == jk {
		goto at
	}
au:
	jn = Fn21104(m, l0, f0&2, jj, f1)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+68)) = jn
F:
	if fY == 0 {
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l5)+68))
	if f2 == 0 {
		goto G
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	if jq != 4 {
		goto G
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+24))
	jr = *(*int32)(unsafe.Add(a, uint32(l5)))
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(jr))))
	gW = base.I64_extend_i32_s(f3) + kR<<37
	T = Fn21093(m, l0, gW)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if T == 0 {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if f4 <= 3 {
		goto av
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(T)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+2)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+3)))
	f6 = ju<<8 | jv
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = f6
	cp = f6
aw:
	if base.B2i32(4 <= cp)&base.B2i32(cp <= f4) != 0 {
		Y = T
		ct = f3
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	jw = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gW
	Fn21031(m, f7, 9280605, b+32)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, _consts[64]))
	if jy != 0 {
		goto ax
	}
ay:
	jG = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[jG].(func(*base.Module, int32))(m, T)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
m:
	Fn21094(m, l0, l5)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
o:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if kG&2 != 0 {
		goto az
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+68))
	if kI == 1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = 14172
I:
	if 255 < uint32(l3) {
		goto n
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l5)))
	cG = *(*int32)(unsafe.Add(a, uint32(kJ)+32))
	if cG <= 0 {
		goto n
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if kK != 0 {
		goto n
	}
	kL = Fn19861(m)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
n:
	m.G0 = b + 176
	return
U:
	cL = l0 + 72
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	kO = *(*int64)(unsafe.Add(a, uint32(g0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kO
	ah = Fn19881(m, 9205944, b+144)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g2 == 0 {
		goto aD
	}
	if ah == 0 {
		goto J
	}
aE:
	g6 = *(*int32)(unsafe.Add(a, _consts[64]))
	if g6 != 0 {
		goto aF
	}
aG:
	he = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[he].(func(*base.Module, int32))(m, ah)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
J:
	hg = *(*int32)(unsafe.Add(a, uint32(cL)))
	c = hg
	goto V
a:
	return
aD:
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
		goto J
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cM = 0
	cN = Fn19904(m, g4, ah, -1, 133, cM, cL, cM)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if cN == 1 {
		goto aH
	}
	cO = cN
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cO
	goto aE
aH:
	cO = 11
	goto aI
aF:
	g7 = *(*int32)(unsafe.Add(a, _consts[66]))
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = 25702016
	hb = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = hb - g8
	hc = 25702052
	hd = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = hd - 1
	goto aG
W:
	Fn19920(m, aF, gT)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto D
X:
	cS = Fn19909(m, c, 0)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	cT = 1
	aH = cS >> (uint(cT) % 32)
	cU = base.B2i32(cS&cT == 0)
	goto Y
Z:
	bu = 0
	goto E
aa:
	Fn19914(m, bs, c)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto ab
ac:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+87)))
	if hC == 0 {
		bu = 0
		goto E
	}
	goto ad
ae:
	cX = aH
	goto af
ag:
	aL = 2
	aa = aI<<7&16256 | c1
	goto t
ah:
	aL = 3
	aa = c1<<7&16256 | aI<<14&2080768 | c2
	goto t
ai:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(bw) & 255
	s = 1
	goto c
aj:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(c4<<7&16256 | bx)
	s = 2
	goto c
ak:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ai | bx<<7&16256)
	s = 3
	goto c
al:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aJ | ai<<7)
	s = 4
	goto c
am:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(by|aJ<<7) | base.I64_extend_i32_u(int32(uint32(ai)>>18))<<32
	s = 5
	goto c
an:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(bz|by<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aK)>>18))<<32
	s = 6
	goto c
ao:
	dd = 7
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(dc&-266354561|bz<<(uint(dd)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aK)>>11))<<32
	s = dd
	goto c
ap:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(df&-266354561|dg<<7) | base.I64_extend_i32_u(int32(uint32(aK)>>4))<<32
	s = 8
	goto c
u:
	e4 = a8 + p
	b6 = *(*int32)(unsafe.Add(a, uint32(l5)+80))
	if uint32(e4) <= uint32(b6) {
		goto aJ
	}
	if b6 != 0 {
		goto aK
	}
	e5 = 64
aL:
	aD = base.I64_extend_i32_s(e5)
aM:
	if uint64(aD) < uint64(base.I64_extend_i32_u(e4)) {
		aD = aD << 1
		goto aM
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	iM = Fn19861(m)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM != 0 {
		goto K
	}
	b7 = Fn19865(m, iL, aD)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if b7 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+72)) = b7
	*(*uint32)(unsafe.Add(a, uint32(l5)+80)) = uint32(aD)
	iP = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	e6 = b7
	e7 = iP
aN:
	if p != 0 {
		goto aO
	}
aP:
	iQ = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	*(*int32)(unsafe.Add(a, uint32(l5)+76)) = iQ + p
aQ:
	if uint32(aq) <= uint32(X) {
		goto aR
	}
	k = ap + X
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	b8 = e9 & 255
	if 0 <= e9 {
		bb = 1
		bc = b8
		goto v
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	fb = fa & 255
	if 0 <= fa {
		goto aS
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	if 0 <= fc {
		goto aT
	}
	F = b + 168
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= b9 {
		goto aU
	}
	fd = 255
	fe = b9 & fd
	ff = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	ca = ff & fd
	if 0 <= ff {
		goto aV
	}
	fg = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	ar = (fg&127 | fe<<14) & 2080895
	if 0 <= fg {
		goto aW
	}
	fh = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	a9 = (ca<<14 | fh&127) & 2080895
	if 0 <= fh {
		goto aX
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	cb = fi | ar<<14
	fj = base.I32_extend8_s(fi)
	if 0 <= fj {
		goto aY
	}
	fk = int32(*(*int8)(unsafe.Add(a, uint32(k)+5)))
	cc = fk&255 | a9<<14
	ba = a9 | ar<<7
	if 0 <= fk {
		goto aZ
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(k)+6)))
	fm = fl&255 | cb<<14
	if 0 <= fl {
		goto a0
	}
	fo = int32(*(*int8)(unsafe.Add(a, uint32(k)+7)))
	fp = fo&255 | cc<<14
	fq = fm & 2080895
	if 0 <= fo {
		goto a1
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	fr = 15
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(fp<<8&532709120|(iS|fq<<(uint(fr)%32))) | base.I64_extend_i32_u(int32(uint32(fj)>>3)&fr|ba<<4)<<32
	G = 9
d:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bb = G
	bc = iT & 2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = bc + a7
	iU = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	cd = iU
	fs = bb + X
a2:
	*(*int32)(unsafe.Add(a, uint32(l5)+48)) = fs
	gV = *(*int64)(unsafe.Add(a, uint32(l5)+24))
	kQ = int64(*(*int32)(unsafe.Add(a, uint32(cd)+8)))
	if kQ <= gV {
		goto L
	}
	ft = cd
	cH = gV
a3:
	iX = *(*int32)(unsafe.Add(a, uint32(ft)))
	H = iX + base.I32_wrap_i64(cH)
	I = l5 + 88
	cf = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if 0 <= cf {
		goto a4
	}
	fu = 255
	fv = cf & fu
	fw = int32(*(*int8)(unsafe.Add(a, uint32(H)+1)))
	cg = fw & fu
	if 0 <= fw {
		goto a5
	}
	fx = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	as = (fx&127 | fv<<14) & 2080895
	if 0 <= fx {
		goto a6
	}
	fy = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	bd = (cg<<14 | fy&127) & 2080895
	if 0 <= fy {
		goto a7
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	ch = fz | as<<14
	fA = base.I32_extend8_s(fz)
	if 0 <= fA {
		goto a8
	}
	fB = int32(*(*int8)(unsafe.Add(a, uint32(H)+5)))
	ci = fB&255 | bd<<14
	be = bd | as<<7
	if 0 <= fB {
		goto a9
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(H)+6)))
	fD = fC&255 | ch<<14
	if 0 <= fC {
		goto ba
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(H)+7)))
	fG = fF&255 | ci<<14
	fH = fD & 2080895
	if 0 <= fF {
		goto bb
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	fI = 15
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(fG<<8&532709120|(iY|fH<<(uint(fI)%32))) | base.I64_extend_i32_u(int32(uint32(fA)>>3)&fI|be<<4)<<32
	J = 9
e:
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = cH + base.I64_extend_i32_u(J)
M:
	i5 = m.G0
	bf = i5 - 16
	m.G0 = bf
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i6 == 0 {
		goto bc
	}
bd:
	m.G0 = bf + 16
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	iJ = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	a8 = iJ
	goto u
aq:
	bA = l3 & 8
	di = 0
	V = aa
	W = di
	R = aa
	e = di
	n = cZ + aL
p:
	f = V + Q
	dj = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	bB = dj & 255
	if 0 <= dj {
		goto be
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	dl = dk & 255
	if 0 <= dk {
		goto bf
	}
	dm = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= dm {
		goto bg
	}
	t = b + 168
	bC = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= bC {
		goto bh
	}
	dn = 255
	do = bC & dn
	dp = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	bD = dp & dn
	if 0 <= dp {
		goto bi
	}
	dq = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	aj = (dq&127 | do<<14) & 2080895
	if 0 <= dq {
		goto bj
	}
	dr = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aM = (bD<<14 | dr&127) & 2080895
	if 0 <= dr {
		goto bk
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bE = ds | aj<<14
	dt = base.I32_extend8_s(ds)
	if 0 <= dt {
		goto bl
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	bF = du&255 | aM<<14
	aN = aM | aj<<7
	if 0 <= du {
		goto bm
	}
	dv = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	dw = dv&255 | bE<<14
	if 0 <= dv {
		goto bn
	}
	dy = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	dz = dy&255 | bF<<14
	dA = dw & 2080895
	if 0 <= dy {
		goto bo
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	dB = 15
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dz<<8&532709120|(hK|dA<<(uint(dB)%32))) | base.I64_extend_i32_u(int32(uint32(dt)>>3)&dB|aN<<4)<<32
	u = 9
f:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bG = u
	bH = hL & 2147483647
O:
	v = bH
	ab = bG + V
bp:
	if uint32(e) < uint32(W) {
		goto P
	}
	if uint32(U) < uint32(v+ab) {
		goto bq
	}
	if W != e {
		ad = W
		goto Q
	}
	dD = Q + ab
	dE = l2 - e
	if uint32(v) < uint32(dE) {
		goto br
	}
	aO = dE
bs:
	if aO == 0 {
		goto bt
	}
	ak = 0
bu:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dD+ak))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ak+(l1+e)))))
	if hR != hS {
		ac = ak
		goto R
	}
	dF = ak + 1
	if aO != dF {
		ak = dF
		goto bu
	}
	ac = aO
R:
	aP = ac + e
	if aP == l2 {
		goto bv
	}
	if uint32(v) <= uint32(ac) {
		ad = aP
		goto Q
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dD+ac))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aP))))
	if uint32(hU) < uint32(hT) {
		goto P
	}
	ad = aP
Q:
	if uint32(n) < uint32(U) {
		goto bw
	}
	if bA == 0 {
		goto w
	}
bx:
	Fn21084(m, l0, l5)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if aX == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if ej <= aY {
		goto bx
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aX)))
	i = bS + aY
	ek = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bT = ek & 255
	if 0 <= ek {
		a1 = 1
		S = bT
		goto x
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	em = el & 255
	if el < 0 {
		goto by
	}
	a1 = 2
	S = bT<<7&16256 | em
x:
	if base.B2i32(S < aY)&base.B2i32(4 <= uint32(S)) == 0 {
		goto bz
	}
	a2 = b + 164
	in = m.G0
	a3 = in - 16
	m.G0 = a3
	j = S + bS
	eE = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	bY = eE & 255
	if 0 <= eE {
		goto bA
	}
	eF = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	eG = eF & 255
	if 0 <= eF {
		goto bB
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if 0 <= eH {
		goto bC
	}
	C = a3 + 8
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bZ {
		goto bD
	}
	eI = 255
	eJ = bZ & eI
	eK = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	b0 = eK & eI
	if 0 <= eK {
		goto bE
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	ao = (eL&127 | eJ<<14) & 2080895
	if 0 <= eL {
		goto bF
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	a4 = (b0<<14 | eM&127) & 2080895
	if 0 <= eM {
		goto bG
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	b1 = eN | ao<<14
	eO = base.I32_extend8_s(eN)
	if 0 <= eO {
		goto bH
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	b2 = eP&255 | a4<<14
	a5 = a4 | ao<<7
	if 0 <= eP {
		goto bI
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	eR = eQ&255 | b1<<14
	if 0 <= eQ {
		goto bJ
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	eU = eT&255 | b2<<14
	eV = eR & 2080895
	if 0 <= eT {
		goto bK
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	eW = 15
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eU<<8&532709120|(io|eV<<(uint(eW)%32))) | base.I64_extend_i32_u(int32(uint32(eO)>>3)&eW|a5<<4)<<32
	D = 9
g:
	ip = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ip & 2147483647
	a6 = D
y:
	m.G0 = a3 + 16
	iq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a7 = S
	E = 0
	p = iq
	ap = bS
	X = aY + a1
	ae = a6 + S
	aq = ej
z:
	if p != 0 {
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	ir = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	is = *(*int32)(unsafe.Add(a, uint32(l5)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)))
	iu = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ir
	Fn21031(m, eX, 9280791, b - -64)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
by:
	en = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if 0 <= en {
		goto bN
	}
	A = b + 168
	bU = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= bU {
		goto bO
	}
	eo = 255
	ep = bU & eo
	eq = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bV = eq & eo
	if 0 <= eq {
		goto bP
	}
	er = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	an = (er&127 | ep<<14) & 2080895
	if 0 <= er {
		goto bQ
	}
	es = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	aZ = (bV<<14 | es&127) & 2080895
	if 0 <= es {
		goto bR
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bW = et | an<<14
	eu = base.I32_extend8_s(et)
	if 0 <= eu {
		goto bS
	}
	ev = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	bX = ev&255 | aZ<<14
	a0 = aZ | an<<7
	if 0 <= ev {
		goto bT
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	ex = ew&255 | bW<<14
	if 0 <= ew {
		goto bU
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	eA = ez&255 | bX<<14
	eB = ex & 2080895
	if 0 <= ez {
		goto bV
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	eC = 15
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(eA<<8&532709120|(ig|eB<<(uint(eC)%32))) | base.I64_extend_i32_u(int32(uint32(eu)>>3)&eC|a0<<4)<<32
	B = 9
h:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = B
	S = ih & 2147483647
	goto x
w:
	h5 = *(*int32)(unsafe.Add(a, _consts[64]))
	if h5 != 0 {
		goto bW
	}
bX:
	id = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[id].(func(*base.Module, int32))(m, Z)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = 0
	goto b
P:
	if bA != 0 {
		a7 = R
		E = e
		p = v
		ap = Q
		X = n
		ae = ab
		aq = U
		goto z
	}
	goto w
be:
	v = bB
	ab = V + 1
	goto bp
bf:
	bG = 2
	bH = bB<<7&16256 | dl
	goto O
bg:
	bG = 3
	bH = dl<<7&16256 | bB<<14&2080768 | dm
	goto O
bh:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bC) & 255
	u = 1
	goto f
bi:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(do<<7&16256 | bD)
	u = 2
	goto f
bj:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aj | bD<<7&16256)
	u = 3
	goto f
bk:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(aM | aj<<7)
	u = 4
	goto f
bl:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bE|aM<<7) | base.I64_extend_i32_u(int32(uint32(aj)>>18))<<32
	u = 5
	goto f
bm:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(bF|bE<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aN)>>18))<<32
	u = 6
	goto f
bn:
	dx = 7
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dw&-266354561|bF<<(uint(dx)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aN)>>11))<<32
	u = dx
	goto f
bo:
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(dz&-266354561|dA<<7) | base.I64_extend_i32_u(int32(uint32(aN)>>4))<<32
	u = 8
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	hM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(l5)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	hP = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hM
	Fn21031(m, dC, 9280791, b+96)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	goto b
br:
	aO = v
	goto bs
bt:
	ac = 0
	goto R
bv:
	if bA != 0 {
		a7 = R
		E = e
		p = v
		ap = Q
		X = n
		ae = ab
		aq = U
		goto z
	}
	if ac != v {
		goto w
	}
	a7 = R
	E = e
	p = v
	ap = Q
	X = n
	ae = ab
	aq = U
	goto z
bw:
	g = Q + n
	dG = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bI = dG & 255
	if 0 <= dG {
		aS = 1
		aT = bI
		goto A
	}
	dH = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	dI = dH & 255
	if 0 <= dH {
		goto bY
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= dJ {
		goto bZ
	}
	w = b + 168
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= bJ {
		goto b0
	}
	dK = 255
	dL = bJ & dK
	dM = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	bK = dM & dK
	if 0 <= dM {
		goto b1
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	al = (dN&127 | dL<<14) & 2080895
	if 0 <= dN {
		goto b2
	}
	dO = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	aQ = (bK<<14 | dO&127) & 2080895
	if 0 <= dO {
		goto b3
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bL = dP | al<<14
	dQ = base.I32_extend8_s(dP)
	if 0 <= dQ {
		goto b4
	}
	dR = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	bM = dR&255 | aQ<<14
	aR = aQ | al<<7
	if 0 <= dR {
		goto b5
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	dT = dS&255 | bL<<14
	if 0 <= dS {
		goto b6
	}
	dV = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	dW = dV&255 | bM<<14
	dX = dT & 2080895
	if 0 <= dV {
		goto b7
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	dY = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dW<<8&532709120|(hV|dX<<(uint(dY)%32))) | base.I64_extend_i32_u(int32(uint32(dQ)>>3)&dY|aR<<4)<<32
	x = 9
i:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aS = x
	aT = hW & 2147483647
A:
	o = aT + R
	if uint32(U) <= uint32(o) {
		goto b8
	}
	aU = aS + n
	h = o + Q
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bN = d0 & 255
	if 0 <= d0 {
		V = o + 1
		W = ad
		R = o
		e = bN
		n = aU
		goto p
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	d2 = d1 & 255
	if 0 <= d1 {
		goto b9
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= d3 {
		goto ca
	}
	y = b + 168
	bO = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= bO {
		goto cb
	}
	d4 = 255
	d5 = bO & d4
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	bP = d6 & d4
	if 0 <= d6 {
		goto cc
	}
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	am = (d7&127 | d5<<14) & 2080895
	if 0 <= d7 {
		goto cd
	}
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	aV = (bP<<14 | d8&127) & 2080895
	if 0 <= d8 {
		goto ce
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	bQ = d9 | am<<14
	ea = base.I32_extend8_s(d9)
	if 0 <= ea {
		goto cf
	}
	eb = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	bR = eb&255 | aV<<14
	aW = aV | am<<7
	if 0 <= eb {
		goto cg
	}
	ec = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	ed = ec&255 | bQ<<14
	if 0 <= ec {
		goto ch
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	eg = ef&255 | bR<<14
	eh = ed & 2080895
	if 0 <= ef {
		goto ci
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	ei = 15
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(eg<<8&532709120|(h2|eh<<(uint(ei)%32))) | base.I64_extend_i32_u(int32(uint32(ea)>>3)&ei|aW<<4)<<32
	z = 9
j:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	V = z + o
	W = ad
	R = o
	e = h3 & 2147483647
	n = aU
	goto p
bY:
	aS = 2
	aT = bI<<7&16256 | dI
	goto A
bZ:
	aS = 3
	aT = dI<<7&16256 | bI<<14&2080768 | dJ
	goto A
b0:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bJ) & 255
	x = 1
	goto i
b1:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dL<<7&16256 | bK)
	x = 2
	goto i
b2:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(al | bK<<7&16256)
	x = 3
	goto i
b3:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(aQ | al<<7)
	x = 4
	goto i
b4:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bL|aQ<<7) | base.I64_extend_i32_u(int32(uint32(al)>>18))<<32
	x = 5
	goto i
b5:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bM|bL<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aR)>>18))<<32
	x = 6
	goto i
b6:
	dU = 7
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dT&-266354561|bM<<(uint(dU)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aR)>>11))<<32
	x = dU
	goto i
b7:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dW&-266354561|dX<<7) | base.I64_extend_i32_u(int32(uint32(aR)>>4))<<32
	x = 8
	goto i
b8:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	hX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(l5)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	h0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hX
	Fn21031(m, dZ, 9280791, b+112)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto b
b9:
	V = o + 2
	W = ad
	R = o
	e = bN<<7&16256 | d2
	n = aU
	goto p
ca:
	V = o + 3
	W = ad
	R = o
	e = d2<<7&16256 | bN<<14&2080768 | d3
	n = aU
	goto p
cb:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(bO) & 255
	z = 1
	goto j
cc:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(d5<<7&16256 | bP)
	z = 2
	goto j
cd:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(am | bP<<7&16256)
	z = 3
	goto j
ce:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(aV | am<<7)
	z = 4
	goto j
cf:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(bQ|aV<<7) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	z = 5
	goto j
cg:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(bR|bQ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aW)>>18))<<32
	z = 6
	goto j
ch:
	ee = 7
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(ed&-266354561|bR<<(uint(ee)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aW)>>11))<<32
	z = ee
	goto j
ci:
	*(*int64)(unsafe.Add(a, uint32(y))) = base.I64_extend_i32_u(eg&-266354561|eh<<7) | base.I64_extend_i32_u(int32(uint32(aW)>>4))<<32
	z = 8
	goto j
bW:
	h6 = *(*int32)(unsafe.Add(a, _consts[66]))
	h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = 25702016
	ia = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ia - h7
	ib = 25702052
	ic = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = ic - 1
	goto bX
bN:
	a1 = 3
	S = em<<7&16256 | bT<<14&2080768 | en
	goto x
bO:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(bU) & 255
	B = 1
	goto h
bP:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(ep<<7&16256 | bV)
	B = 2
	goto h
bQ:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(an | bV<<7&16256)
	B = 3
	goto h
bR:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(aZ | an<<7)
	B = 4
	goto h
bS:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(bW|aZ<<7) | base.I64_extend_i32_u(int32(uint32(an)>>18))<<32
	B = 5
	goto h
bT:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(bX|bW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a0)>>18))<<32
	B = 6
	goto h
bU:
	ey = 7
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(ex&-266354561|bX<<(uint(ey)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a0)>>11))<<32
	B = ey
	goto h
bV:
	*(*int64)(unsafe.Add(a, uint32(A))) = base.I64_extend_i32_u(eA&-266354561|eB<<7) | base.I64_extend_i32_u(int32(uint32(a0)>>4))<<32
	B = 8
	goto h
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	ii = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(l5)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	il = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ii
	Fn21031(m, eD, 9280791, b+128)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto b
bA:
	*(*int32)(unsafe.Add(a, uint32(a2))) = bY
	a6 = 1
	goto y
bB:
	*(*int32)(unsafe.Add(a, uint32(a2))) = bY<<7&16256 | eG
	a6 = 2
	goto y
bC:
	*(*int32)(unsafe.Add(a, uint32(a2))) = eG<<7&16256 | bY<<14&2080768 | eH
	a6 = 3
	goto y
bD:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(bZ) & 255
	D = 1
	goto g
bE:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eJ<<7&16256 | b0)
	D = 2
	goto g
bF:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(ao | b0<<7&16256)
	D = 3
	goto g
bG:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(a4 | ao<<7)
	D = 4
	goto g
bH:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(b1|a4<<7) | base.I64_extend_i32_u(int32(uint32(ao)>>18))<<32
	D = 5
	goto g
bI:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(b2|b1<<7&266354560) | base.I64_extend_i32_u(int32(uint32(a5)>>18))<<32
	D = 6
	goto g
bJ:
	eS = 7
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eR&-266354561|b2<<(uint(eS)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(a5)>>11))<<32
	D = eS
	goto g
bK:
	*(*int64)(unsafe.Add(a, uint32(C))) = base.I64_extend_i32_u(eU&-266354561|eV<<7) | base.I64_extend_i32_u(int32(uint32(a5)>>4))<<32
	D = 8
	goto g
cj:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+76)) = b3
	eY = p + ae
	*(*int32)(unsafe.Add(a, uint32(l5)+44)) = eY
	iw = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = iw
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = base.I64_extend_i32_u(eY)
	if E == b3 {
		a8 = b3
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l5)+80))
	if uint32(E) <= uint32(b4) {
		goto ck
	}
	if b4 != 0 {
		goto cl
	}
	eZ = 64
cm:
	aC = base.I64_extend_i32_u(eZ)
cn:
	if uint64(aC) < uint64(base.I64_extend_i32_u(E)) {
		aC = aC << 1
		goto cn
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	iz = Fn19861(m)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz != 0 {
		goto N
	}
	b5 = Fn19865(m, iy, aC)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if b5 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+72)) = b5
	*(*uint32)(unsafe.Add(a, uint32(l5)+80)) = uint32(aC)
	iC = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	e0 = b5
	e1 = iC
co:
	if E != 0 {
		goto cp
	}
cq:
	iD = *(*int32)(unsafe.Add(a, uint32(l5)+76))
	e2 = iD + E
	*(*int32)(unsafe.Add(a, uint32(l5)+76)) = e2
	a8 = e2
	goto u
bL:
	if uint64(base.I64_extend_i32_u(ae)+base.I64_extend_i32_u(p)) <= uint64(base.I64_extend_i32_u(aq)) {
		goto cj
	}
	goto bM
ck:
	ix = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	e0 = ix
	e1 = 0
	goto co
cl:
	eZ = b4
	goto cm
cp:
	base.MemoryCopy(m, e1+e0, l1, E)
	goto cq
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto aQ
aJ:
	iK = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	e6 = iK
	e7 = a8
	goto aN
aK:
	e5 = b6
	goto aL
aO:
	base.MemoryCopy(m, e6+e7, ap+ae, p)
	goto aP
aR:
	e8 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = iR + 1
	cd = e8
	fs = X
	goto a2
aS:
	bb = 2
	bc = b8<<7&16256 | fb
	goto v
aT:
	bb = 3
	bc = fb<<7&16256 | b8<<14&2080768 | fc
	goto v
aU:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(b9) & 255
	G = 1
	goto d
aV:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(fe<<7&16256 | ca)
	G = 2
	goto d
aW:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(ar | ca<<7&16256)
	G = 3
	goto d
aX:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(a9 | ar<<7)
	G = 4
	goto d
aY:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(cb|a9<<7) | base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
	G = 5
	goto d
aZ:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(cc|cb<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ba)>>18))<<32
	G = 6
	goto d
a0:
	fn = 7
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(fm&-266354561|cc<<(uint(fn)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ba)>>11))<<32
	G = fn
	goto d
a1:
	*(*int64)(unsafe.Add(a, uint32(F))) = base.I64_extend_i32_u(fp&-266354561|fq<<7) | base.I64_extend_i32_u(int32(uint32(ba)>>4))<<32
	G = 8
	goto d
cr:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if iZ != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	i0 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(l5)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	i3 = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i0
	Fn21031(m, fJ, 9280791, b+80)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto M
L:
	Fn21084(m, l0, l5)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if ce == 0 {
		goto cr
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if iW <= 4 {
		goto L
	}
	ft = ce
	cH = 4
	goto a3
a4:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(cf) & 255
	J = 1
	goto e
a5:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(fv<<7&16256 | cg)
	J = 2
	goto e
a6:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(as | cg<<7&16256)
	J = 3
	goto e
a7:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(bd | as<<7)
	J = 4
	goto e
a8:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ch|bd<<7) | base.I64_extend_i32_u(int32(uint32(as)>>18))<<32
	J = 5
	goto e
a9:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ci|ch<<7&266354560) | base.I64_extend_i32_u(int32(uint32(be)>>18))<<32
	J = 6
	goto e
ba:
	fE = 7
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(fD&-266354561|ci<<(uint(fE)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(be)>>11))<<32
	J = fE
	goto e
bb:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(fG&-266354561|fH<<7) | base.I64_extend_i32_u(int32(uint32(be)>>4))<<32
	J = 8
	goto e
bc:
	K = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+68))
	if i8 == 1 {
		goto cs
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	bg = jd + K
	fP = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	cl = fP & 255
	if 0 <= fP {
		goto ct
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(bg)+1)))
	fR = fQ & 255
	if 0 <= fQ {
		goto cu
	}
	fS = int32(*(*int8)(unsafe.Add(a, uint32(bg)+2)))
	if 0 <= fS {
		goto cv
	}
	je = Fn21085(m, bg, bf+8)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	cm = je
	cn = jf & 2147483647
S:
	co = cn
	fT = cm + K
cw:
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l5)+96)) = int32(uint32(co) >> (uint(fU) % 32))
	jg = co & fU
	*(*uint8)(unsafe.Add(a, uint32(l5)+100)) = uint8(jg)
	at = fT
q:
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = base.I64_extend_i32_s(at)
	goto bd
cs:
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+100)) = uint8(i9)
	*(*int32)(unsafe.Add(a, uint32(l5)+96)) = 1
	fK = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	fL = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	if fK < fM {
		goto cx
	}
	cj = fM
cy:
	if cj <= K {
		goto cz
	}
	fN = *(*int32)(unsafe.Add(a, uint32(fL)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(fN+K))))
	if ja != 0 {
		goto cA
	}
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+100)) = uint8(fO)
	ck = K + fO
	if cj <= ck {
		goto T
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ck+fN))))
	if jb != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+96)) = 1
	at = K + 2
	goto q
cx:
	cj = fK
	goto cy
cz:
	at = K
	goto q
cA:
	at = K
	goto q
T:
	*(*int32)(unsafe.Add(a, uint32(l5)+96)) = 0
	at = ck
	goto q
ct:
	co = cl
	fT = K + 1
	goto cw
cu:
	cm = 2
	cn = cl<<7&16256 | fR
	goto S
cv:
	cm = 3
	cn = fR<<7&16256 | cl<<14&2080768 | fS
	goto S
ar:
	fZ = fV | 3
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fZ
	f0 = fZ
	goto as
at:
	jl = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	jm = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if jl < jm {
		goto F
	}
	goto au
H:
	cu = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if cu != 0 {
		goto cB
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = Y
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if kt != 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+1)))
	cw = ku<<8 | kv
	kw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if kw < cw {
		goto cD
	}
	L = cw + cv
	N = l5 + 88
	cx = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if 0 <= cx {
		goto cE
	}
	gi = 255
	gj = cx & gi
	gk = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	cy = gk & gi
	if 0 <= gk {
		goto cF
	}
	gl = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	az = (gl&127 | gj<<14) & 2080895
	if 0 <= gl {
		goto cG
	}
	gm = int32(*(*int8)(unsafe.Add(a, uint32(L)+3)))
	bm = (cy<<14 | gm&127) & 2080895
	if 0 <= gm {
		goto cH
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	cz = gn | az<<14
	gp = base.I32_extend8_s(gn)
	if 0 <= gp {
		goto cI
	}
	gq = int32(*(*int8)(unsafe.Add(a, uint32(L)+5)))
	cA = gq&255 | bm<<14
	bn = bm | az<<7
	if 0 <= gq {
		goto cJ
	}
	gr = int32(*(*int8)(unsafe.Add(a, uint32(L)+6)))
	gs = gr&255 | cz<<14
	if 0 <= gr {
		goto cK
	}
	gu = int32(*(*int8)(unsafe.Add(a, uint32(L)+7)))
	gv = gu&255 | cA<<14
	gw = gs & 2080895
	if 0 <= gu {
		goto cL
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	gx = 15
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(gv<<8&532709120|(kB|gw<<(uint(gx)%32))) | base.I64_extend_i32_u(int32(uint32(gp)>>3)&gx|bn<<4)<<32
	O = 9
k:
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = base.I64_extend_i32_u(O + cw)
	gy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if gz <= gy {
		goto cM
	}
	kC = *(*int32)(unsafe.Add(a, uint32(Y)))
	l = kC + gy
	gA = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	cB = gA & 255
	if 0 <= gA {
		bq = cB
		goto B
	}
	gB = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	gC = gB & 255
	if 0 <= gB {
		goto cN
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if 0 <= gD {
		goto cO
	}
	P = b + 168
	cC = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= cC {
		goto cP
	}
	gE = 255
	gF = cC & gE
	gG = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	cD = gG & gE
	if 0 <= gG {
		goto cQ
	}
	gH = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	aA = (gH&127 | gF<<14) & 2080895
	if 0 <= gH {
		goto cR
	}
	gI = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	bo = (cD<<14 | gI&127) & 2080895
	if 0 <= gI {
		goto cS
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cE = gJ | aA<<14
	gK = base.I32_extend8_s(gJ)
	if 0 <= gK {
		goto cT
	}
	gL = int32(*(*int8)(unsafe.Add(a, uint32(l)+5)))
	cF = gL&255 | bo<<14
	bp = bo | aA<<7
	if 0 <= gL {
		goto cU
	}
	gM = int32(*(*int8)(unsafe.Add(a, uint32(l)+6)))
	gN = gM&255 | cE<<14
	if 0 <= gM {
		goto cV
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(l)+7)))
	gP = gO&255 | cF<<14
	gQ = gN & 2080895
	if 0 <= gO {
		goto cW
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	gR = 15
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gP<<8&532709120|(kD|gQ<<(uint(gR)%32))) | base.I64_extend_i32_u(int32(uint32(gK)>>3)&gR|bp<<4)<<32
l:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bq = kE & 2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = bq
	goto m
G:
	f8 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(l5)+40))
	if f9 == jI {
		goto cX
	}
	cq = 4
cY:
	jK = *(*int32)(unsafe.Add(a, uint32(f8)))
	bh = cq
cZ:
	ga = bh + 1
	jL = int32(*(*int8)(unsafe.Add(a, uint32(bh+jK))))
	if 0 <= jL {
		goto c0
	}
	if bh < cq+8 {
		bh = ga
		goto cZ
	}
c0:
	*(*int64)(unsafe.Add(a, uint32(l5)+24)) = base.I64_extend_i32_s(ga)
	jM = *(*int32)(unsafe.Add(a, uint32(l5)+52))
	jN = *(*int32)(unsafe.Add(a, uint32(f8)+8))
	if jM < jN {
		goto m
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if jO != 0 {
		goto m
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l5)))
	gc = 0
	af = gc
	au = gc
	cI = base.I64_extend_i32_s(f9)
c1:
	cr = base.I32_wrap_i64(cI) + 1
	aE = cI + 1
c2:
	kS = int64(*(*int32)(unsafe.Add(a, uint32(gb)+8)))
	if kS <= aE-1 {
		goto c3
	}
	kT = int64(*(*uint32)(unsafe.Add(a, uint32(gb))))
	gX = aE + kT<<37
	q = Fn21093(m, l0, gX)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	if q == 0 {
		goto c4
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bi <= 3 {
		goto c5
	}
	gd = *(*int32)(unsafe.Add(a, uint32(q)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+2)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+3)))
	ge = jR<<8 | jS
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ge
	av = ge
c6:
	if base.B2i32(av <= bi)&base.B2i32(4 <= av) != 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	jT = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gX
	Fn21031(m, gf, 9280605, b+16)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, _consts[64]))
	if jV != 0 {
		goto c8
	}
c9:
	j3 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[j3].(func(*base.Module, int32))(m, q)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j5 == 0 {
		cr = cr + 1
		aE = aE + 1
		goto c2
	}
	ag = af
	ay = au
r:
	if ag == 0 {
		goto m
	}
	Y = ag
	ct = ay
	goto H
av:
	jt = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cp = jt
	goto aw
ax:
	jz = *(*int32)(unsafe.Add(a, _consts[66]))
	jA = m.T0[jz].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	jC = 25702016
	jD = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = jD - jA
	jE = 25702052
	jF = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = jF - 1
	goto ay
cX:
	jJ = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	cq = jJ
	goto cY
C:
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ki == 0 {
		af = bk
		au = bl
		cI = aE
		goto c1
	}
	ag = bk
	ay = bl
	goto r
c7:
	gg = *(*int32)(unsafe.Add(a, uint32(q)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+1)))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	cs = j6 | j7
	if cs != 0 {
		goto da
	}
	aw = af
db:
	if cs != 0 {
		goto dc
	}
	ax = au
dd:
	if cs != 0 {
		goto de
	}
	bj = q
df:
	if bj != 0 {
		goto dg
	}
	if av < bi {
		ag = aw
		ay = ax
		goto r
	}
	bk = aw
	bl = ax
	goto C
c3:
	ag = af
	ay = au
	goto r
c4:
	bk = af
	bl = au
	goto C
c5:
	jQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	av = jQ
	goto c6
c8:
	jW = *(*int32)(unsafe.Add(a, _consts[66]))
	jX = m.T0[jW].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = 25702016
	j0 = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = j0 - jX
	j1 = 25702052
	j2 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = j2 - 1
	goto c9
da:
	aw = q
	goto db
dc:
	ax = cr
	goto dd
de:
	bj = af
	goto df
dg:
	j8 = *(*int32)(unsafe.Add(a, _consts[64]))
	if j8 != 0 {
		goto dh
	}
di:
	kg = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[kg].(func(*base.Module, int32))(m, bj)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	if bi <= av {
		bk = aw
		bl = ax
		goto C
	}
	ag = aw
	ay = ax
	goto r
dh:
	j9 = *(*int32)(unsafe.Add(a, _consts[66]))
	ka = m.T0[j9].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	kc = 25702016
	kd = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = kd - ka
	ke = 25702052
	kf = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = kf - 1
	goto di
cB:
	kj = *(*int32)(unsafe.Add(a, _consts[64]))
	if kj != 0 {
		goto dj
	}
dk:
	kr = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[kr].(func(*base.Module, int32))(m, cu)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto cC
dj:
	kk = *(*int32)(unsafe.Add(a, _consts[66]))
	kl = m.T0[kk].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = 25702016
	ko = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = ko - kl
	kp = 25702052
	kq = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = kq - 1
	goto dk
cD:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	kx = *(*int32)(unsafe.Add(a, uint32(l5)))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	kz = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ky
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	Fn21031(m, gh, 9280791, b)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto o
cE:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(cx) & 255
	O = 1
	goto k
cF:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(gj<<7&16256 | cy)
	O = 2
	goto k
cG:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(az | cy<<7&16256)
	O = 3
	goto k
cH:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(bm | az<<7)
	O = 4
	goto k
cI:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(cz|bm<<7) | base.I64_extend_i32_u(int32(uint32(az)>>18))<<32
	O = 5
	goto k
cJ:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(cA|cz<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bn)>>18))<<32
	O = 6
	goto k
cK:
	gt = 7
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(gs&-266354561|cA<<(uint(gt)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(bn)>>11))<<32
	O = gt
	goto k
cL:
	*(*int64)(unsafe.Add(a, uint32(N))) = base.I64_extend_i32_u(gv&-266354561|gw<<7) | base.I64_extend_i32_u(int32(uint32(bn)>>4))<<32
	O = 8
	goto k
cM:
	*(*int32)(unsafe.Add(a, uint32(l5)+52)) = gz + 1
	goto m
cN:
	bq = cB<<7&16256 | gC
	goto B
cO:
	bq = gC<<7&16256 | cB<<14&2080768 | gD
	goto B
cP:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(cC) & 255
	goto l
cQ:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gF<<7&16256 | cD)
	goto l
cR:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(aA | cD<<7&16256)
	goto l
cS:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(bo | aA<<7)
	goto l
cT:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(cE|bo<<7) | base.I64_extend_i32_u(int32(uint32(aA)>>18))<<32
	goto l
cU:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(cF|cE<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bp)>>18))<<32
	goto l
cV:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gN&-266354561|cF<<7&266354560) | base.I64_extend_i32_u(int32(uint32(bp)>>11))<<32
	goto l
cW:
	*(*int64)(unsafe.Add(a, uint32(P))) = base.I64_extend_i32_u(gP&-266354561|gQ<<7) | base.I64_extend_i32_u(int32(uint32(bp)>>4))<<32
	goto l
az:
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = 14170
	goto I
aA:
	*(*int32)(unsafe.Add(a, uint32(l5)+36)) = 14171
	goto I
dl:
	gS = base.I32_wrap_i64(gY)
	if gS != 0 {
		goto dm
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = aB
	goto n
aB:
	gY = base.I64_extend_i32_u(cG+1)<<2 + 8
	aB = Fn19863(m, gY)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	if aB != 0 {
		goto dl
	}
	goto aC
dm:
	base.MemoryFill(m, aB, int32(0), gS)
	goto dn
}
func Fn21614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, ek, b, ap, be, B, bf, H, p, d, n, aq, bg, f, el, bh int32
	var ar, bi, as, bj, bk, bl, bm, bn, bo, bp, T, bq, br, at, bs, bt int32
	var bu, bv, em, bw, bx, by, bz, au, av, bA, U, i, l, en, eo, ep int32
	var eq, bB, bC, bD, bE, bF, bG, aw, o, bH, bI, bJ, ax, v, er, ay int32
	var es, bK, et, V, az, bL, bM, eu, ev, aA, bN, bO, bP, C, bQ, I int32
	var bR, aB, bS, bT, bU, aC, e, q, r, ew, bV, ex, s, ey, D, ez int32
	var eA, E, J, u, bW, eB, eC, eD, bX, aD, W, bY, bZ, aE, b0, eE int32
	var eF, b1, b2, K, b3, X, aF, b4, b5, eG, eH, aG, b6, b7, b8, aH int32
	var b9, eI, eJ, aI, ca, eK, eL, eM, cb, eN, eO, aJ, cc, cd, ce, aK int32
	var cf, eP, eQ, cg, ch, L, eR, eS, N, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, aL, aM, ci, e1, e2, aN, cj, e3, e4, Y, e5, Z, e6, aa, aO int32
	var e7, O, ck, cl, aP, cm, e8, ab, ac, cn, ad, ae, co, P, aQ, cp int32
	var aR, F, cq, cr, cs, e9, fa, af, fb, aS, fc, ct, cu, cv, cw, aT int32
	var fd, fe, cx, cy, aU, cz, aV, ff, fg, cA, cB, cC, cD, fh, fi, fj int32
	var cE, fk, fl, fm, fn, fo, fp, cF, fq, cG, aW, ag, ah, Q, cH, g int32
	var c, w, x, ai, fr, fs, ft, fu, fv, aX, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, aj, cQ, cR, aY, cS, cT, cU, cV, fw, cW, fx, cX, cY, cZ int32
	var c0, c1, c2, ak, c3, c4, aZ, c5, c6, c7, al, a0, c8, fy, fz, fA int32
	var fB, fC, fD, fE, c9, da, db, dc, dd, de, am, df, dg, a1, dh, fF int32
	var fG, di, dj, dk, dl, dm, dn, do, an, dp, dq, a2, dr, ds, dt, du int32
	var fH, dv, fI, dw, a3, a4, a5, fJ, fK, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, h, j, k, fL, y, dN, fM int32
	var dO, fN, fO, dP, dQ, ao, R, fP, z, dR, fQ, dS, fR, fS, dT, dU int32
	var a6, a7, A, fT, dV, fU, fV, G, dW, t int32
	var dX, dY, a8, dZ, fW, d0, d1, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, f8, f9, d2, ga, d3, a9, d4, gb, d5, d6, d7, ba, d8, gc int64
	var d9, ea, bb, eb, gd, ec, ed, bc, ee, ge, ef, eg int64
	var gf, gg, bd, eh, ei, ej float64
	_ = fd
	S = 0
	dX = 0
	ek = m.G0
	b = ek - 5552
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dX
	ap = l2
	be = S
	B = -1
	bf = S
	H = S
A:
	p = ap
	d = ap
	n = be
	aq = bf
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bg != 37 {
		goto B
	}
	f = p + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if el == 37 {
		goto C
	}
	as = 1
	bj = -1
	if aq == as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	bk = b + 36
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = dY
	bl = 8
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if uint32((bn-58)&255) < 246 {
		at = bl
		goto m
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[72]))))
	if bo == 0 {
		at = bl
		goto m
	}
	bp = bo
	T = bm + 1
	a8 = dY
E:
	dZ = base.I64_extend_i32_u(bp) & 15
	fW = base.I64_div_s(128-dZ, int64(10))
	if fW < a8 {
		goto F
	}
	d0 = a8*10 + dZ
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((bq-58)&255) < 246 {
		goto G
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[72]))))
	if br != 0 {
		bp = br
		T = T + 1
		a8 = d0
		goto E
	}
G:
	*(*int32)(unsafe.Add(a, uint32(bk))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d0
	at = 0
m:
	bs = at
H:
	if bs != 0 {
		goto n
	}
	bt = 36
	bu = b + bt
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if em == bt {
		goto I
	}
	bw = 5
J:
	if bw != 0 {
		goto n
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if d1 != 0 {
		goto K
	}
n:
	cG = f
L:
	if aq == 2 {
		goto a
	}
	aW = cG
	ag = as
	ah = 0
	Q = bj
o:
	cH = 0
	g = aW
	c = 0
	w = cH
	x = cH
e:
	ai = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ai
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fr - 32 {
	case 0:
		goto M
	default:
	case 3:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 13:
		goto Q
	case 14:
		goto R
	case 16:
		goto S
	case 17, 18, 19, 20, 21, 22, 23, 24, 25:
		c9 = c
		goto p
	case 44:
		goto T
	case 47:
		goto U
	case 72:
		goto V
	case 76:
		goto W
	case 81:
		goto X
	case 90:
		goto Y
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch fK - 69 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		p = g
		aq = ag
		goto j
	case 14:
		goto ac
	case 19:
		goto ad
	case 30:
		goto ae
	case 31, 36:
		goto af
	case 32:
		goto ag
	case 33:
		goto ah
	case 34:
		goto ai
	case 41:
		goto aj
	case 42:
		goto ak
	case 43:
		goto al
	case 46:
		goto am
	case 48:
		goto an
	case 51:
		goto ao
	}
f:
	m.G0 = b + 5552
	return t
ap:
	t = 0
	goto f
a:
	goto ap
c:
	if h&16384 != 0 {
		goto aq
	}
	dQ = w
	ao = B
	R = H
ar:
	if h&65536 != 0 {
		goto as
	}
	dU = x
	a6 = ao
	a7 = R
at:
	if Q < 0 {
		goto au
	}
	A = Q
av:
	if 127 < A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+384+A<<4))) = j
	fT = base.I32_div_s(A, int32(8))
	dV = b + 48 + fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	fV = int32(int64(fU) | int64(int32(1)<<(uint(A&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(fV)
	if 127 < n {
		goto a
	}
	G = b + 2432 + n*24
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if a6 < A {
		goto aw
	}
	dW = a6
ax:
	ap = ai
	be = n + 1
	B = dW
	bf = ag
	H = a7 + int32(uint32(Q)>>31)
	goto A
al:
	h = c
	j = 1
	k = d ^ -1 + f
	goto c
aj:
	h = c
	j = 2
	k = d ^ -1 + f
	goto c
am:
	h = c
	j = 0
	k = d ^ -1 + f
	goto c
ab:
	if c&128 != 0 {
		goto ay
	}
	dM = 9
az:
	h = c | 528384
	j = dM
	k = d ^ -1 + f
	goto c
ai:
	if c&128 != 0 {
		goto aA
	}
	dL = 9
aB:
	h = c | 524288
	j = dL
	k = d ^ -1 + f
	goto c
Z:
	if c&128 != 0 {
		goto aC
	}
	dK = 9
aD:
	h = c | 266240
	j = dK
	k = d ^ -1 + f
	goto c
ag:
	if c&128 != 0 {
		goto aE
	}
	dJ = 9
aF:
	h = c | 262144
	j = dJ
	k = d ^ -1 + f
	goto c
aa:
	if c&128 != 0 {
		goto aG
	}
	dI = 9
aH:
	h = c | 4096
	j = dI
	k = d ^ -1 + f
	goto c
ah:
	if c&128 != 0 {
		goto aI
	}
	dH = 9
aJ:
	h = c
	j = dH
	k = d ^ -1 + f
	goto c
ae:
	h = c | 131072
	j = 3
	k = d ^ -1 + f
	goto c
ad:
	if c&32 != 0 {
		goto aK
	}
	dF = 6
aL:
	if c&64 != 0 {
		goto aM
	}
	dG = dF
aN:
	h = c | 6656
	j = dG
	k = d ^ -1 + f
	goto c
ao:
	if c&32 != 0 {
		goto aO
	}
	dD = 6
aP:
	if c&64 != 0 {
		goto aQ
	}
	dE = dD
aR:
	h = c | 2560
	j = dE
	k = d ^ -1 + f
	goto c
ak:
	if c&32 != 0 {
		goto aS
	}
	dB = 6
aT:
	if c&64 != 0 {
		goto aU
	}
	dC = dB
aV:
	h = c | 1536
	j = dC
	k = d ^ -1 + f
	goto c
an:
	if c&32 != 0 {
		goto aW
	}
	dz = 6
aX:
	if c&64 != 0 {
		goto aY
	}
	dA = dz
aZ:
	h = c | 512
	j = dA
	k = d ^ -1 + f
	goto c
af:
	dx = d ^ -1 + f
	if c&64 != 0 {
		h = c
		j = 5
		k = dx
		goto c
	}
	if c&32 != 0 {
		goto a0
	}
	dy = 3
a1:
	h = c
	j = dy
	k = dx
	goto c
ac:
	h = c | 8
	j = 0
	k = d ^ -1 + f
	goto c
a2:
	if p != d {
		goto a3
	}
	av = n
a4:
	bA = 0
	if bA <= B {
		goto a5
	}
a6:
	if av <= 0 {
		goto a7
	}
	bI = 1
	bJ = b + 5520
	ax = 0
a8:
	v = b + 2432 + ax*24
	er = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if ay == 0 {
		goto a9
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	et = *(*int32)(unsafe.Add(a, uint32(v)+16))
	V = bK
	az = et
	bL = ay
ba:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bM == 0 {
		bO = V
		goto bb
	}
	eu = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, bM, l0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto b
	}
	if eu != 0 {
		t = V
		goto f
	}
	aA = 1
	bN = bL - aA
	if bN != 0 {
		V = V + aA
		az = az + aA
		bL = bN
		goto ba
	}
	bO = ay + bK
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bP&1048576 != 0 {
		goto d
	}
	C = bP
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if C&16384 != 0 {
		goto bd
	}
	bU = C
	aC = bQ
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	e = bU
	q = aC
bf:
	r = b + 384 + er<<4
	if e&65536 != 0 {
		goto bg
	}
	if e&32768 == 0 {
		s = -1
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)+4))
	s = ex
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	switch ey {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3, 4, 5:
		goto bk
	case 6, 7, 8:
		goto bl
	case 9, 10:
		goto bm
	default:
	}
d:
	cF = ax + 1
	if cF != av {
		ax = cF
		goto a8
	}
g:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	t = fq
	goto f
B:
	if bg == 0 {
		goto a2
	}
	p = p + 1
	goto j
C:
	bh = d ^ -1 + f
	if bh != 0 {
		goto bn
	}
	bi = n
bo:
	p = p + 2
	d = f
	n = bi
	goto j
bn:
	if 127 < n {
		goto a
	}
	ar = b + 2432 + n*24
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 1048576
	bi = n + 1
	goto bo
D:
	aW = f
	ag = as
	ah = 0
	Q = bj
	goto o
K:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	by = base.I32_wrap_i64(d1)
	if by <= 0 {
		cG = bx
		goto L
	}
	bz = 1
	aW = bx
	ag = 2
	ah = bz
	Q = by - bz
	goto o
F:
	bs = 7
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv + 1
	bw = 0
	goto J
a3:
	if 127 < n {
		goto a
	}
	au = b + 2432 + n*24
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = p - d
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 1048576
	av = n + 1
	goto a4
a5:
	U = bA
	i = l3
	l = b + 384
bp:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+int32(uint32(U)>>3)))))
	if int32(uint32(en)>>(uint(U&7)%32))&1 == 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	switch eo {
	case 0:
		goto bq
	case 1, 2:
		goto br
	case 3, 11, 12:
		goto bs
	case 4:
		goto bt
	case 5:
		goto bu
	case 6:
		goto bv
	case 7:
		goto bw
	case 8:
		goto bx
	case 9:
		goto by
	case 10:
		goto bz
	default:
		o = i
	}
h:
	bH = U + 1
	if B+1 != bH {
		U = bH
		i = o
		l = l + 16
		goto bp
	}
	goto a6
bz:
	aw = (i + 15) & -16
	f3 = *(*int64)(unsafe.Add(a, uint32(aw)))
	f4 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	gg = Fn27985(m, f3, f4)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = gg
	o = aw + 16
	goto h
by:
	bF = 8
	bG = (i + 7) & -8
	gf = *(*float64)(unsafe.Add(a, uint32(bG)))
	*(*float64)(unsafe.Add(a, uint32(l+bF))) = gf
	o = bG + bF
	goto h
bs:
	f2 = int64(*(*int32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = f2
	o = i + 4
	goto h
bv:
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = f1
	o = i + 4
	goto h
bt:
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = f0
	o = i + 4
	goto h
bw:
	fZ = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = fZ
	o = i + 4
	goto h
bu:
	bD = 8
	bE = (i + 7) & -8
	fY = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(l+bD))) = fY
	o = bE + bD
	goto h
bx:
	bB = 8
	bC = (i + 7) & -8
	fX = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(l+bB))) = fX
	o = bC + bB
	goto h
br:
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = eq
	o = i + 4
	goto h
bq:
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = ep
	o = i + 4
	goto h
a7:
	t = 0
	goto f
a9:
	es = *(*int32)(unsafe.Add(a, uint32(v)+8))
	C = es
	goto bc
b:
	return 0
bd:
	I = *(*int32)(unsafe.Add(a, uint32(b+384+bQ<<4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if 0 <= I {
		e = C
		q = I
		goto bf
	}
	bR = C&-261 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	aB = 0
	bS = aB - I
	if base.B2i32(bS < aB)^base.B2i32(aB < I) != 0 {
		goto bA
	}
	bT = bS
bB:
	bU = bR
	aC = bT
	goto be
bA:
	bT = 2147483647
	goto bB
bg:
	ew = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(b+384+ew<<4)+8))
	s = bV | bV>>31
	goto q
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e | 512
	ga = *(*int64)(unsafe.Add(a, uint32(r)+8))
	fo = Fn21615(m, l0, l1, b+36, ga, 0, b+48, b+5512)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	if fo != 0 {
		goto g
	}
	goto d
bk:
	d2 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	fm = Fn21615(m, l0, l1, b+36, d2, d2, b+48, b+5512)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	if fm == 0 {
		goto d
	}
	goto g
bj:
	if e&64 != 0 {
		goto bC
	}
	if e&32 != 0 {
		goto bD
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if e&16 == 0 {
		goto bE
	}
	fl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*uint16)(unsafe.Add(a, uint32(fl))) = uint16(cE)
	goto d
bm:
	bd = *(*float64)(unsafe.Add(a, uint32(r)+8))
	f5 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = f5
	f6 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = f6
	f7 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = f7
	f8 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = f8
	e3 = Fn27955(m, b+5520)
	a = m.M
	if e&4 != 0 {
		goto bF
	}
	Y = bJ | bI
bG:
	if e&2 != 0 {
		goto bH
	}
	Z = Y
bI:
	if e&1 != 0 {
		goto bJ
	}
	aa = Z
bK:
	aO = 32 - e3
	if e&8 != 0 {
		goto bL
	}
	O = aa
bM:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ck)
	if ck <= q {
		goto bN
	}
	ab = q
	ac = O
	cn = aO
bO:
	if 0 <= s {
		goto bP
	}
	af = ac
bQ:
	if e&32 != 0 {
		goto bR
	}
	aS = af
bS:
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(aS)+1)) = uint8(fc)
	if e&4096 != 0 {
		goto bT
	}
	ct = 101
bU:
	if e&262144 != 0 {
		aT = ct
		goto r
	}
	cu = e & 4096
	if cu != 0 {
		goto bV
	}
	cv = 103
bW:
	if e&524288 != 0 {
		aT = cv
		goto r
	}
	if cu != 0 {
		goto bX
	}
	cw = 102
bY:
	aT = cw
r:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	*(*float64)(unsafe.Add(a, uint32(b))) = bd
	fd = Fn27917(m, b+48, 326, b+5520, b)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if cy != 0 {
		goto bZ
	}
	cD = cx
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cD
	goto d
bi:
	cb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cb != 0 {
		goto b1
	}
	aJ = q - 5
	cc = e & 4
	if cc == 0 {
		L = aJ
		goto s
	}
	cd = 6
	if q < cd {
		L = q - cd
		goto s
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aK = ce
	cf = aJ
b2:
	eP = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto b
	}
	if eP != 0 {
		t = aK
		goto f
	}
	cg = 1
	ch = cf - cg
	if 0 < ch {
		aK = aK + cg
		cf = ch
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aJ + ce
	L = -1
s:
	eR = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 40, l0)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if eR != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = N + 1
	eT = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 110, l0)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto b
	}
	if eT != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = N + 2
	eV = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 105, l0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto b
	}
	if eV != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = N + 3
	eX = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 108, l0)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto b
	}
	if eX != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = N + 4
	eZ = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 41, l0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto b
	}
	if eZ != 0 {
		goto g
	}
	aL = N + 5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aL
	if cc != 0 {
		goto d
	}
	if L <= 0 {
		goto d
	}
	aM = aL
	ci = L + 1
b3:
	e1 = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	if e1 != 0 {
		t = aM
		goto f
	}
	aN = 1
	cj = ci - aN
	if aN < cj {
		aM = aM + aN
		ci = cj
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aL + L
	goto d
bh:
	D = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if D == 0 {
		goto b4
	}
	if s != -1 {
		E = e
		J = D
		u = s
		goto i
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ez == 0 {
		goto b5
	}
	eA = Fn27955(m, D)
	a = m.M
	E = e
	J = D
	u = eA
i:
	bW = E & 8
	if bW != 0 {
		goto b6
	}
b7:
	bX = 2147483647
	if uint32(bX) <= uint32(u) {
		goto b8
	}
	aD = u
b9:
	W = q - aD
	bY = E & 4
	if bY != 0 {
		K = W
		goto t
	}
	if W <= 0 {
		K = W - 1
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aE = bZ
	b0 = W
ca:
	eE = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	if eE != 0 {
		t = aE
		goto f
	}
	b1 = 1
	b2 = b0 - b1
	if 0 < b2 {
		aE = aE + b1
		b0 = b2
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = q + bZ - aD
	K = -1
t:
	if u != 0 {
		goto cb
	}
cc:
	if bY == 0 {
		goto u
	}
	if K <= 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	aH = b8
	b9 = K + 1
cd:
	eI = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 32, l0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto b
	}
	if eI != 0 {
		t = aH
		goto f
	}
	aI = 1
	ca = b9 - aI
	if aI < ca {
		aH = aH + aI
		b9 = ca
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = K + b8
u:
	if bW == 0 {
		goto d
	}
	eK = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 34, l0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
	if eK != 0 {
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = eM + 1
	goto d
b4:
	if s == -1 {
		goto ce
	}
	if !(5 <= s) {
		E = e
		J = 9355702
		u = 0
		goto i
	}
ce:
	E = e & -9
	J = 9235749
	u = 5
	goto i
b5:
	E = e
	J = D
	u = 0
	goto i
b6:
	eB = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, 34, l0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto b
	}
	if eB != 0 {
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = eD + 1
	goto b7
b8:
	aD = bX
	goto b9
cb:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	X = b3
	aF = J
	b4 = u
cf:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if b5 == 0 {
		b7 = X
		goto cg
	}
	eG = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b5, l0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
	if eG != 0 {
		t = X
		goto f
	}
	aG = 1
	b6 = b4 - aG
	if b6 != 0 {
		X = X + aG
		aF = aF + aG
		b4 = b6
		goto cf
	}
	b7 = u + b3
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = b7
	goto cc
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e | 2056
	eN = Fn21615(m, l0, l1, b+36, base.I64_extend_i32_u(cb), 0, b+48, b+5512)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto b
	}
	if eN == 0 {
		goto d
	}
	goto g
bF:
	e4 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = uint8(e4)
	Y = bJ | 2
	goto bG
bH:
	e5 = 43
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(e5)
	Z = Y + 1
	goto bI
bJ:
	e6 = 32
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(e6)
	aa = Z + 1
	goto bK
bL:
	e7 = 35
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(e7)
	O = aa + 1
	goto bM
bN:
	cl = 325
	if uint32(cl) <= uint32(q) {
		goto ch
	}
	aP = q
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	cm = Fn21616(m, O, aO, 8961680, b+32)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto b
	}
	ab = aP
	ac = O + cm
	cn = aO - cm
	goto bO
ch:
	aP = cl
	goto ci
bP:
	ad = 325
	if uint32(ad) < uint32(s) {
		goto cj
	}
	ae = s
ck:
	if ab < ae {
		goto cl
	}
	co = ad - ab
cm:
	if ab <= 0 {
		goto cn
	}
	P = co
co:
	if P == 0 {
		goto cp
	}
	if base.F64_ge(bd, float64(10)) == 0 {
		goto cq
	}
	aQ = P
	eh = bd
cr:
	cp = 1
	aR = aQ - cp
	if aQ == cp {
		F = aR
		goto k
	}
	ei = float64(10)
	ej = base.F64_div(eh, ei)
	if base.F64_ge(ej, ei) != 0 {
		aQ = aR
		eh = ej
		goto cr
	}
	F = aR
k:
	cq = 1
	if F <= cq {
		goto cs
	}
	cr = F
ct:
	if F < ae {
		goto cu
	}
	cs = ae
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs
	e9 = Fn21616(m, ac, cn, 8952594, b+16)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto b
	}
	af = e9 + ac
	goto bQ
cj:
	ae = 324
	goto ck
cl:
	co = ad
	goto cm
cn:
	P = ad
	goto co
cp:
	F = P
	goto k
cq:
	F = P
	goto k
cs:
	cr = cq
	goto ct
cu:
	cs = cr - 1
	goto cv
bR:
	fb = 108
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(fb)
	aS = af + 1
	goto bS
bT:
	ct = 69
	goto bU
bV:
	cv = 71
	goto bW
bX:
	cw = 70
	goto bY
bZ:
	aU = cx
	cz = cy
	aV = b + 48 | bI
cw:
	ff = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, cz&255, l0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto b
	}
	if ff != 0 {
		t = aU
		goto f
	}
	cA = 1
	cB = aU + cA
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cC != 0 {
		aU = cB
		cz = cC
		aV = aV + cA
		goto cw
	}
	cD = cB
	goto b0
bC:
	fh = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f9 = int64(*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(fh))) = f9
	goto d
bD:
	fi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	goto d
bE:
	fk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cE
	goto d
l:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fJ
	c = a3
	w = a4
	x = a5
	goto e
O:
	di = c | 16384
	if ah == 0 {
		a3 = di
		a4 = -1
		a5 = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	dj = b + 36
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ed
	dk = 8
	dl = *(*int32)(unsafe.Add(a, uint32(dj)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if uint32((dm-58)&255) < 246 {
		a2 = dk
		goto v
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[72]))))
	if dn == 0 {
		a2 = dk
		goto v
	}
	do = dn
	an = dl + 1
	bc = ed
cx:
	ee = base.I64_extend_i32_u(do) & 15
	ge = base.I64_div_s(128-ee, int64(10))
	if ge < bc {
		goto cy
	}
	ef = bc*10 + ee
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if uint32((dp-58)&255) < 246 {
		goto cz
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[72]))))
	if dq != 0 {
		do = dq
		an = an + 1
		bc = ef
		goto cx
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(dj))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ef
	a2 = 0
v:
	dr = a2
cA:
	if dr != 0 {
		goto a
	}
	ds = 36
	dt = b + ds
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if fH == ds {
		goto cB
	}
	dv = 5
cC:
	if dv != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if eg == 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = fI
	dw = base.I32_wrap_i64(eg)
	if dw <= 0 {
		goto a
	}
	a3 = di
	a4 = dw - 1
	a5 = x
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ea
	da = 8
	db = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if uint32((dc-58)&255) < 246 {
		a1 = da
		goto w
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+uint32(_consts[72]))))
	if dd == 0 {
		a1 = da
		goto w
	}
	de = dd
	am = db + 1
	bb = ea
cD:
	eb = base.I64_extend_i32_u(de) & 15
	gd = base.I64_div_s(2147483647-eb, int64(10))
	if gd < bb {
		goto cE
	}
	ec = bb*10 + eb
	df = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32((df-58)&255) < 246 {
		goto cF
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[72]))))
	if dg != 0 {
		de = dg
		am = am + 1
		bb = ec
		goto cD
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ec
	a1 = 0
w:
	dh = a1
cG:
	if dh != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fG
	c = c9 | 8192
	w = fF
	goto e
S:
	c9 = (c^-1)<<6&256 | c
	goto p
U:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fE
	c = c | 64
	goto e
Y:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fD
	c = c | 32
	goto e
X:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fC
	c = c | 64
	goto e
T:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fB
	c = c | 128
	goto e
W:
	if c&32 != 0 {
		goto cH
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fA
	c = c | 32
	goto e
V:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fy
	c = c | 16
	goto e
R:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aX == 42 {
		goto cI
	}
	if aX == 45 {
		goto cJ
	}
cK:
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d7
	cY = 8
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if uint32((c0-58)&255) < 246 {
		aZ = cY
		goto x
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[72]))))
	if c1 == 0 {
		aZ = cY
		goto x
	}
	c2 = c1
	ak = cZ + 1
	ba = d7
cL:
	d8 = base.I64_extend_i32_u(c2) & 15
	gc = base.I64_div_s(2147483647-d8, int64(10))
	if gc < ba {
		goto cM
	}
	d9 = ba*10 + d8
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32((c3-58)&255) < 246 {
		goto cN
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[72]))))
	if c4 != 0 {
		c2 = c4
		ak = ak + 1
		ba = d9
		goto cL
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d9
	aZ = 0
x:
	c5 = aZ
cO:
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if aX == 45 {
		goto cP
	}
	c7 = c6
cQ:
	al = c | 32768
	a0 = c7
y:
	c8 = 98304
	if al&c8 == c8 {
		goto a
	}
	a3 = al
	a4 = w
	a5 = a0
	goto l
N:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fv
	c = c | 8
	goto e
Q:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fu
	c = c&-261 | 4
	goto e
P:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = ft
	c = c | 2
	goto e
M:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fs
	c = c | 1
	goto e
cI:
	cI = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cI
	cJ = c | 65536
	if ah == 0 {
		al = cJ
		a0 = -1
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cI
	cK = b + 36
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d3
	cL = 8
	cM = *(*int32)(unsafe.Add(a, uint32(cK)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if uint32((cN-58)&255) < 246 {
		aY = cL
		goto z
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[72]))))
	if cO == 0 {
		aY = cL
		goto z
	}
	cP = cO
	aj = cM + 1
	a9 = d3
cR:
	d4 = base.I64_extend_i32_u(cP) & 15
	gb = base.I64_div_s(128-d4, int64(10))
	if gb < a9 {
		goto cS
	}
	d5 = a9*10 + d4
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if uint32((cQ-58)&255) < 246 {
		goto cT
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[72]))))
	if cR != 0 {
		cP = cR
		aj = aj + 1
		a9 = d5
		goto cR
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(cK))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = d5
	aY = 0
z:
	cS = aY
cU:
	if cS != 0 {
		goto a
	}
	cT = 36
	cU = b + cT
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if fw == cT {
		goto cV
	}
	cW = 5
cW:
	if cW != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if d6 == 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = fx
	cX = base.I32_wrap_i64(d6)
	if cX <= 0 {
		goto a
	}
	al = cJ
	a0 = cX - 1
	goto y
cS:
	cS = 7
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV + 1
	cW = 0
	goto cW
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = g + 2
	goto cK
cM:
	c5 = 7
	goto cO
cP:
	c7 = 0 - c6
	goto cQ
cH:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	g = fz
	c = c | 64
	goto e
cE:
	dh = 7
	goto cG
cy:
	dr = 7
	goto cA
cB:
	*(*int32)(unsafe.Add(a, uint32(dt))) = du + 1
	dv = 0
	goto cC
a0:
	dy = 4
	goto a1
aW:
	dz = 7
	goto aX
aY:
	dA = 8
	goto aZ
aS:
	dB = 7
	goto aT
aU:
	dC = 8
	goto aV
aO:
	dD = 7
	goto aP
aQ:
	dE = 8
	goto aR
aK:
	dF = 7
	goto aL
aM:
	dG = 8
	goto aN
aI:
	dH = 10
	goto aJ
aG:
	dI = 10
	goto aH
aE:
	dJ = 10
	goto aF
aC:
	dK = 10
	goto aD
aA:
	dL = 10
	goto aB
ay:
	dM = 10
	goto az
aq:
	if w < 0 {
		goto cX
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+int32(uint32(w)>>3)))))
	if int32(uint32(fL)>>(uint(w&7)%32))&1 != 0 {
		goto a
	}
	y = w
	dN = H
cY:
	if 127 < y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+384+y<<4))) = 11
	fM = base.I32_div_s(y, int32(8))
	dO = b + 48 + fM
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	fO = int32(int64(fN) | int64(int32(1)<<(uint(y&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(fO)
	if B < y {
		goto cZ
	}
	dP = B
c0:
	dQ = y
	ao = dP
	R = dN
	goto ar
cX:
	y = H
	dN = H + 1
	goto cY
cZ:
	dP = y
	goto c0
as:
	if x < 0 {
		goto c1
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+int32(uint32(x)>>3)))))
	if int32(uint32(fP)>>(uint(x&7)%32))&1 != 0 {
		goto a
	}
	z = x
	dR = R
c2:
	if 127 < z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+384+z<<4))) = 12
	fQ = base.I32_div_s(z, int32(8))
	dS = b + 48 + fQ
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	fS = int32(int64(fR) | int64(int32(1)<<(uint(z&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(fS)
	if ao < z {
		goto c3
	}
	dT = ao
c4:
	dU = z
	a6 = dT
	a7 = dR
	goto at
c1:
	z = R
	dR = R + 1
	goto c2
c3:
	dT = z
	goto c4
au:
	A = a7
	goto av
aw:
	dW = A
	goto ax
}
func Fn21616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, a, c, i, e, f, j, g, k, l, d int32
	h = m.G0
	a = h - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a))) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = Fn21614(m, a+4, 14683, l2, l3)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if e == 0 {
		d = c
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(a)+4))
		j = *(*int32)(unsafe.Add(b, uint32(a)+8))
		if j == e {
			g = 1
			k = 0
			*(*uint8)(unsafe.Add(b, uint32(f-g))) = uint8(k)
			d = c - g
		} else {
			l = 0
			*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(l)
			d = c
		}
	}
	m.G0 = a + 16
	return d
}
func Fn24438(m *base.Module, l0 int32) int32 {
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
	o = Fn24310(m, l0+128, h+76)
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
	if d5 != 23934216 {
		goto T
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if il == 0 {
		goto U
	}
	im = *(*int32)(unsafe.Add(a, uint32(o)+12))
	n = Fn26640(m, h+12, im+24)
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
	ip = Fn26686(m, n, bU, d6, d8)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	k = Fn25405(m, 64)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if k == 0 {
		goto X
	}
	e = h + 76
	*(*int32)(unsafe.Add(a, uint32(k))) = 23931136
	h6 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = h6
	*(*int32)(unsafe.Add(a, uint32(k))) = 23934216
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = h6
	bV = 0
	is = Fn25527(m, k+20, 9355702, bV, bV, bV)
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
	iw = *(*int32)(unsafe.Add(a, _consts[82]))
	if iw == 2 {
		goto s
	}
	ix = Fn26496(m, 25704188)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		goto s
	}
	Fn24306(m, e)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[83])) = iA
	Fn26497(m, 25704188)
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
	iD = *(*int32)(unsafe.Add(a, _consts[84]))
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
	nQ = Fn26647(m, hY)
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
	Fn24513(m, dU, 4, 17, dV+76)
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
	nW = Fn24502(m, dR)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	Fn24872(m, nW)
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
	nU = Fn26647(m, n)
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
	d9 = *(*int32)(unsafe.Add(a, _consts[83]))
	if d9 <= 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	goto m
aa:
	l = i + 80
	*(*int32)(unsafe.Add(a, uint32(l))) = 23932740
	iG = Fn25623(m, e)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = iG
	iI = Fn25624(m, e)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = iI
	iK = Fn25625(m, e)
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
	bY = Fn25405(m, 620)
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
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(C))) = 24307000
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(l)+448)) = ec
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = ec
	iQ = Fn27020(m, i+532, e)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	Fn27030(m, i+552, e)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	iU = Fn25684(m, iT, e)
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
	Fn24365(m, ed, iX, e)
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
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 23932908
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
	bZ = Fn25405(m, 164)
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
	Fn25535(m, r+88)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 0 < nC {
		goto ar
	}
	U = Fn25405(m, 56)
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
	*(*int32)(unsafe.Add(a, uint32(U))) = 23928544
	hV = r + 88
	nG = Fn25528(m, U+16, hV)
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
	Fn25530(m, z+20, hV)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+60)) = uint8(nN)
b:
	nO = Fn24389(m, aL+80)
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
	iN = Fn24362(m, bY, 0, e)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 8924049
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 8924095
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 8900947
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
	ja = Fn25623(m, e)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ja
	jc = Fn25622(m, e)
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
	an = Fn24305(m, D+20)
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
	ni = Fn24299(m, nh, bC, bC+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+52)) = ni
	hF = P + 24
	nj = Fn26653(m, hF, hC)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	nl = Fn26680(m, hF)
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
	D = Fn24292(m, bZ, i6)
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
	Fn24332(m, s, n, e)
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
	g8 = Fn25405(m, 620)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if g8 == 0 {
		goto aG
	}
	lk = int32(*(*int8)(unsafe.Add(a, uint32(f)+41)))
	L = Fn24362(m, g8, lk, g)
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
	m5 = Fn24295(m, E, g)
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
	j1 = Fn24384(m, q, y, fV, fy)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if j1 != 0 {
		goto v
	}
	bq = 8711278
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
	bq = 8711243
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
	jG = Fn24384(m, u, cl, cm, eE)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if jG == 0 {
		bq = 8711310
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
	jW = Fn24384(m, v, cC, cB, fg)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if jW != 0 {
		goto z
	}
	bq = 8711343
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
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = 23932768
	B = j + 336
	kg = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(kg)
	*(*int32)(unsafe.Add(a, uint32(B))) = 24307284
	df = *(*int32)(unsafe.Add(a, uint32(j+180)))
	if df == 0 {
		goto cx
	}
	bv = Fn26892(m, df)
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
	aC = Fn26607(m, j+184, B, g)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	kj = Fn26647(m, B)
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
	le = Fn26540(m, aC)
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
	Fn26572(m, aC, 44032, 55203)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	gP = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+120)) = uint16(gP)
	gQ = 24307284
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = gQ
	*(*uint16)(unsafe.Add(a, uint32(j)+56)) = uint16(gP)
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = gQ
	c = j + 4
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = 24326648
	if aC == gR {
		goto cD
	}
	ko = Fn26547(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ko - 1
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kq = Fn26527(m, kp)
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
	kt = Fn26549(m, ks, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kv = Fn26548(m, ku, gT)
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
	kF = Fn27009(m, kE, di)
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
	k8 = Fn26850(m, c)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	la = Fn26647(m, j+52)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = Fn26647(m, j+116)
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
	kz = Fn26549(m, ky, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kB = Fn26548(m, kA, dg)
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
	gZ = Fn24379(m, kL, j+52, dk, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = gZ
	if 31 < gZ {
		goto h
	}
	g0 = Fn26853(m, c)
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
	kQ = Fn24381(m, kP, j+116, g0, j+336)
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
	k7 = Fn27009(m, k6, dp)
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
	Fn24368(m, kW, j+116, g0, kU, g)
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
	k1 = Fn26549(m, k0, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k3 = Fn26548(m, k2, dn)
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
	Fn24365(m, L, ln, g)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 23932844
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
	Fn26974(m, lu, 0, 16677, N)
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
	lI = Fn26530(m, O, 0, 127)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = Fn26530(m, O, 192, 255)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	Fn26572(m, O, 44032, 55203)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24326648
	if O == hb {
		goto cU
	}
	lR = Fn26547(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lR - 1
	lS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lT = Fn26527(m, lS)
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
	lW = Fn26549(m, lV, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lY = Fn26548(m, lX, hd)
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
	l9 = Fn27009(m, l8, dw)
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
	mt = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[85])))
	if mt <= d {
		goto c2
	}
	mx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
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
	m1 = Fn27009(m, m0, dD)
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
	m3 = Fn26850(m, b)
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
	l3 = Fn26549(m, l2, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l5 = Fn26548(m, l4, du)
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
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>10)&4194302)+uint32(_consts[87]))))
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
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(hl+int32(uint32(d)>>10)&4194302)+uint32(_consts[87]))))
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
	mu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	mv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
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
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(ho+int32(uint32(d)>>10)&4194302)+uint32(_consts[87]))))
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
	mO = Fn24369(m, aE, d, dA, 1, g)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	Fn26977(m, mQ, d, mO, g)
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
	mV = Fn26549(m, mU, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mX = Fn26548(m, mW, dB)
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
	Fn25952(m, r)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 7
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	Fn25952(m, r)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a4, ee, b, ef, bZ, a5, a6, eg, a7, b0, b1, b2, A, b3, eh, ei int32
	var ej, ek, el, em, en, eo, b4, ep, b5, b6, eq, er, b7, b8, O, es int32
	var am, b9, an, et, a8, ao, ca, eu, cb, ev, ew, ex, cc, ey, P, ap int32
	var ez, cd, Q, eA, R, aq, eB, a9, ba, ce, ar, cf, eC, eD, eE, eF int32
	var eG, cg, eH, eI, eJ, eK, eL, S, ch, eM, B, eN, ci, bb, cj, eO int32
	var ck, eP, T, eQ, cl, cm, eR, eS, cn, as, co, cp, bc, cq, bd, eT int32
	var be, C, eU, bf, cr, bg, cs, eV, bh, at, bi, ct, cu, cv, U, eW int32
	var cw, bj, eX, cx, cy, cz, cA, eY, bk, au, cB, cC, eZ, e0, e1, e2 int32
	var e3, e4, av, cD, cE, e5, cF, cG, bl, bm, V, bn, bo, bp, F, e6 int32
	var cH, e7, cI, e8, cJ, cK, e9, fa, fb, aw, G, ax, ay, az, aA, aB int32
	var aC, fc, fd, fe, aD, u, H, W, v, aE, X, aF, ff, fg, cL, fh int32
	var fi, fj, Y, I, Z, fk, fl, fm, fn, fo, cM, fp, w, cN, bq, fq int32
	var j, br, fr, cO, fs, ft, fu, aG, fv, fw, fx, cP, fy, fz, cQ, fA int32
	var bs, cR, cS, cT, t, c, e, cU, bt, fB, fC, bu, fD, k, aH, fE int32
	var cV, fF, fG, fH, aI, fI, bv, bw, fJ, aa, cW, cX, bx, cY, fK, by int32
	var l, fL, cZ, fM, fN, fO, aJ, fP, c0, bz, aK, fQ, c1, aL, c2, c3 int32
	var c4, bA, fR, n, bB, fS, c5, fT, fU, fV, aM, fW, c6, ab, fX, c7 int32
	var fY, fZ, f0, bC, c8, c9, D, bD, f1, J, da, db, bE, dc, f2, dd int32
	var i, de, f3, f4, f5, f6, f7, df, f8, f9, ga, aN, gb, dg, aO, dh int32
	var di, bF, dj, gc, dk, o, gd, dl, ge, gf, gg, aP, gh, dm, bG, bH int32
	var gi, dn, do, gj, gk, gl, gm, dp, ac, dq, dr, bI, gn, p, ds, gp int32
	var dt, gq, gr, gs, aQ, gt, du, dv, dw, x, gu, gv, bJ, gw, E, dx int32
	var h, y, K, z, gx, gy, gz, ad, dy, dz, q, bK, dA, gA, dB, gB int32
	var bL, gC, gD, dC, dD, bM, gE, aR, aS, gF, ae, dE, r, bN, dF, gG int32
	var dG, gH, bO, gI, gJ, dH, dI, bP, gK, aT, aU, gL, dJ, gM, dK, gN int32
	var dL, L, gO, dM, af, ag, dN, s, ah, bQ, dO, gP, dP, gQ, bR, gR int32
	var gS, dQ, dR, bS, gT, aV, ai, f, dS, gU, gV, bT, gW, gX, gY, dT int32
	var dU, gZ, aW, dV, aX, g0, bU, aY, dW, g1, dX, g2, g3, g4, dY, g5 int32
	var bV, aj, N, aZ, g6, dZ, ak, g7, al, a0, g8, bW, bX, d0, a1, d1 int32
	var g9, d2, ha, a2, d3, hb, d4, hc, d5, d6, hd, he, hf, bY, d7, a3 int32
	var hg, hh, hi, hj, hk, d8, hl, d9, hm, ea, eb, hn, ho, hp, g, d int32
	var hq, hr, ec, ed int32
	var hs int64
	_, _, _, _, _, _, _ = eZ, e9, fy, hd, hg, hn, hq
	a4 = 0
	ee = m.G0
	b = ee - 144
	m.G0 = b
	ef = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ef <= a4 {
		goto X
	}
	ec = a4
	ed = b
Y:
	m.G0 = ed + 144
	return ec
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(bZ)
	a5 = l1 + 6
	a6 = l1 + 16
	eg = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = l1 + 4
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if b0&bZ != 0 {
		goto Z
	}
	b1 = eg
aa:
	if b0&17 != 0 {
		goto ab
	}
	b2 = b1
ac:
	A = l2<<1 + b2
	b3 = base.B2i32(l3 < 4)
	if l3 < 4 {
		goto ad
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if eh != 120 {
		goto f
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	if ei != 110 {
		goto f
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if ej != 45 {
		goto f
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if ek != 45 {
		goto f
	}
	if l3 != 4 {
		goto ae
	}
af:
	em = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = em | 1024
	en = Fn26993(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	g = en
	d = b
b:
	hq = Fn26647(m, d+80)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	ec = g
	ed = d
	goto Y
Z:
	b1 = a5
	goto aa
ab:
	b2 = 0
	goto ac
i:
	g = 0
	d = b
	goto b
g:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ff == 45 {
		goto ag
	}
ah:
	cL = u + H<<1
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(cL-2))))
	if fh == 45 {
		goto ai
	}
aj:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = u
	I = 0
ak:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if uint32(Z) <= 127 {
		goto al
	}
	cM = Z | I
	if Z != 65533 {
		w = cM
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fp | 128
	w = cM
e:
	cN = Y + 2
	if uint32(cN) < uint32(cL) {
		Y = cN
		I = w
		goto ak
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bq&64512 != 55296 {
		goto am
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	j = fq + bq<<10 - 56613888
	br = 2
an:
	if uint32(j) <= 55295 {
		goto ao
	}
	if uint32(j) <= 65535 {
		goto ap
	}
	if 1114111 < uint32(j) {
		aG = 4756
		goto j
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>10)&4194302)+uint32(_consts[89]))))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&126+ft<<1)+uint32(_consts[90]))))
	aG = j&31 + fu<<2
j:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[90]))))
	if int32(1)<<(uint(fv&31)%32)&448 != 0 {
		goto aq
	}
	t = l3
	c = u
	e = H
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if cU&1984 == 0 {
		goto as
	}
	if X != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = cU | 1024
	hj = Fn26993(m, l0, l1, l2, t, l4, l5, l6)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	g = hj
	d = b
	goto b
E:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	if fc != 45 {
		aD = aw
		u = G
		H = ax
		W = ay
		v = az
		aE = aA
		X = aB
		aF = aC
		goto g
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if fd != 45 {
		aD = aw
		u = G
		H = ax
		W = ay
		v = az
		aE = aA
		X = aB
		aF = aC
		goto g
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fe | 32
	aD = aw
	u = G
	H = ax
	W = ay
	v = az
	aE = aA
	X = aB
	aF = aC
	goto g
f:
	aw = a5
	G = A
	ax = l3
	ay = l2
	az = l1
	aA = a6
	aB = 1
	aC = a7
	goto E
F:
	if V == 0 {
		goto at
	}
	if V < 4 {
		aD = bl
		u = bm
		H = V
		W = bn
		v = F
		aE = bo
		X = b3
		aF = bp
		goto g
	}
	aw = bl
	G = bm
	ax = V
	ay = bn
	az = F
	aA = bo
	aB = b3
	aC = bp
	goto E
ad:
	bl = a5
	bm = A
	V = l3
	bn = l2
	bo = a6
	bp = a7
	F = l1
	goto F
G:
	b4 = Fn26651(m, b+80, -1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if b4 == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	b5 = A + 8
	b6 = l3 - 4
	eq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if er&2 != 0 {
		goto av
	}
	b7 = eq
aw:
	b8 = Fn26980(m, b5, b6, b4, b7, b+76)
	a = m.M
	O = b + 80
	es = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if es == 15 {
		goto ax
	}
	P = b8
ay:
	if P < -1 {
		goto H
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if ap&16 == 0 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cd = ap & 2
	if cd != 0 {
		goto az
	}
	Q = ez
aA:
	if P == -1 {
		goto aB
	}
	if P < Q {
		goto aC
	}
	ce = Q
aD:
	ar = ce
aE:
	if ar <= 1023 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ar
	cf = ap | -32
aG:
	eC = cf & 65519
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(eC)
H:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < eD {
		goto aH
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(cg)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+44))
	eJ = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, cg, b+80, l6)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < eL {
		goto aI
	}
	if eJ != 0 {
		goto aJ
	}
aK:
	e1 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = e1 | 1024
	e2 = Fn26993(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	g = e2
	d = b
	goto b
ae:
	if uint32(l3) < 6 {
		goto G
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(A+l3<<1-2))))
	if el != 45 {
		goto G
	}
	goto af
a:
	return 0
au:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	g = l3
	d = b
	goto b
av:
	b7 = 29
	goto aw
ax:
	am = b + 80
	b9 = 0
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	if an&16 == 0 {
		goto aL
	}
	et = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if an&2 != 0 {
		goto aM
	}
	a8 = et
aN:
	if b9 < a8 {
		goto aO
	}
	ao = a8
aP:
	if ao <= 1023 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ao
	ca = an | -32
aR:
	eu = ca & 65519
	*(*uint16)(unsafe.Add(a, uint32(am)+4)) = uint16(eu)
aL:
	cb = Fn26651(m, b+80, b8)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if cb == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	if ex&2 != 0 {
		goto aT
	}
	cc = ew
aU:
	ey = Fn26980(m, b5, b6, cb, cc, b+76)
	a = m.M
	P = ey
	goto ay
aM:
	a8 = 29
	goto aN
aO:
	ao = b9
	goto aP
aQ:
	ca = an&31 | ao<<5
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	g = l3
	d = b
	goto b
aT:
	cc = 29
	goto aU
az:
	Q = 29
	goto aA
aB:
	eA = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if cd != 0 {
		goto aV
	}
	R = eA
aW:
	if Q <= 0 {
		ba = R
		goto I
	}
	aq = R
aX:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if eB == 0 {
		ba = aq
		goto I
	}
	a9 = aq + 2
	if uint32(a9) < uint32(R+Q<<1) {
		aq = a9
		goto aX
	}
	ba = a9
I:
	ar = (ba - R) >> 1
	goto aE
aV:
	R = b + 86
	goto aW
aC:
	ce = P
	goto aD
aF:
	cf = ap&31 | ar<<5
	goto aG
aH:
	eE = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = eE | 256
	eF = Fn26993(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	g = eF
	d = b
	goto b
aI:
	g = l3
	d = b
	goto b
aY:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = int32(*(*int16)(unsafe.Add(a, uint32(b)+84)))
	if av < 0 {
		goto aZ
	}
	cD = av >> 5
a0:
	cE = b + 86
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av&2 != 0 {
		goto a1
	}
	cF = e5
a2:
	if av&17 != 0 {
		goto a3
	}
	cG = cF
a4:
	bl = cE
	bm = cG
	V = cD
	bn = a4
	bo = b + 96
	bp = b + 84
	F = b + 80
	goto F
aJ:
	S = b + 12
	ch = 0
	eM = m.G0
	B = eM - 16
	m.G0 = B
	eN = int32(*(*uint16)(unsafe.Add(a, _consts[91])))
	if eN != 0 {
		goto a5
	}
	ck = ch
a6:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 24328928
	hs = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = hs
	eP = m.G0
	T = eP - 16
	m.G0 = T
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(eQ)
	*(*int32)(unsafe.Add(a, uint32(S))) = 24307284
	cl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 0 <= cl {
		goto a7
	}
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(eS)
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 0
a8:
	cn = 16
	m.G0 = T + cn
	m.G0 = B + cn
	as = b + 80
	co = int32(*(*uint16)(unsafe.Add(a, uint32(as)+4)))
	cp = 1
	bc = b + 12
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+4)))
	if cq&cp != 0 {
		cC = co & cp
		goto a9
	}
	if co&1 != 0 {
		goto ba
	}
	bd = 0
	eT = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	be = base.I32_extend16_s(cq)
	if be < bd {
		goto bb
	}
	C = be >> 5
bc:
	eU = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if be&2 != 0 {
		goto bd
	}
	bf = eU
be:
	cr = 0
	if cr < C {
		goto bf
	}
	bg = cr
bg:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(as)+4)))
	if cs&1 != 0 {
		goto bh
	}
	eV = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bh = base.I32_extend16_s(cs)
	if bh < 0 {
		goto bi
	}
	at = bh >> 5
bj:
	if bd < at {
		goto bk
	}
	bi = at
bl:
	ct = at - bi
	if C < ct {
		goto bm
	}
	cu = ct
bn:
	cv = 0
	if cv <= C {
		goto bo
	}
	U = cv
bp:
	if bf == 0 {
		goto bq
	}
	eW = *(*int32)(unsafe.Add(a, uint32(as)+16))
	cw = C & (C >> 31) << 1
	bj = bf + cw
	if bg < 0 {
		goto br
	}
	cx = bg
bs:
	if cx != U {
		goto bt
	}
	cy = 1
	if U == 0 {
		bk = cy
		goto J
	}
	if bh&2 != 0 {
		goto bu
	}
	cz = eW
bv:
	cA = bi<<1 + cz
	if cA == bj {
		bk = cy
		goto J
	}
	eY = Fn26903(m, cA, bj, U)
	a = m.M
	bk = base.B2i32(eY == 0)
J:
	au = bk
k:
	cB = base.B2i32(au != 0)
bw:
	cC = cB
a9:
	eZ = Fn26647(m, b+12)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if cC == 0 {
		goto aY
	}
	goto aK
a5:
	ci = ch
	bb = 24328930
bx:
	cj = ci + 1
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	if eO != 0 {
		ci = cj
		bb = bb + 2
		goto bx
	}
	ck = cj
	goto a6
a7:
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cm
	Fn26639(m, S, 0, T+12, cl)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cm
	goto a8
ba:
	cB = 0
	goto bw
bb:
	C = eT
	goto bc
bd:
	bf = b + 18
	goto be
bf:
	bg = C
	goto bg
bh:
	au = 0
	goto k
bi:
	at = eV
	goto bj
bk:
	bi = bd
	goto bl
bm:
	cu = C
	goto bn
bo:
	U = cu
	goto bp
bq:
	au = base.B2i32(U == 0)
	goto k
br:
	eX = Fn26892(m, bj+cw)
	a = m.M
	cx = eX
	goto bs
bt:
	au = 0
	goto k
bu:
	cz = b + 86
	goto bv
aZ:
	cD = e4
	goto a0
a1:
	cF = cE
	goto a2
a3:
	cG = 0
	goto a4
at:
	e6 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = e6 | 1
	cH = 0
	if l1 == F {
		g = cH
		d = b
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < e7 {
		g = cH
		d = b
		goto b
	}
	cI = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if cJ < cI {
		goto by
	}
	cK = cJ >> 5
bz:
	e9 = Fn26684(m, l1, l2, l3, F, cI, cK)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if fb&1 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto i
by:
	cK = e8
	goto bz
ag:
	fg = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fg | 8
	goto ah
ai:
	fi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fi | 16
	goto aj
al:
	if Z == 46 {
		goto bA
	}
	if fj&2 == 0 {
		w = I
		goto e
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[92]))))
	if 0 <= fm {
		w = I
		goto e
	}
	fn = 65533
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(fn)
	fo = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fo | 128
	w = I
	goto e
bA:
	fk = 65533
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(fk)
	fl = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fl | 512
	w = I
	goto e
am:
	j = bq
	br = 1
	goto an
ao:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&268435454)+uint32(_consts[90]))))
	aG = j&31 + fr<<2
	goto j
ap:
	if uint32(j) < 56320 {
		goto bB
	}
	cO = 0
bC:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>4)&268435454+cO)+uint32(_consts[90]))))
	aG = j&31 + fs<<2
	goto j
bB:
	cO = 640
	goto bC
aq:
	fw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = fw | 64
	fx = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(fx)
	cP = 0
	fy = Fn26644(m, v, W, br, b+12, cP, 1)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if cQ&17 != 0 {
		bs = cP
		goto K
	}
	if cQ&2 != 0 {
		bs = aD
		goto K
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	bs = fA
K:
	cR = 1
	cS = H - br + cR
	if l1 == v {
		goto bD
	}
	cT = l3
bE:
	t = cT
	c = bs + W<<(uint(cR)%32)
	e = cS
	goto ar
bD:
	cT = cS
	goto bE
h:
	d8 = 0
	hl = *(*int32)(unsafe.Add(a, uint32(l6)))
	if d8 < hl {
		g = d8
		d = b
		goto b
	}
	if l1 == v {
		goto bF
	}
	d9 = 0
	hm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if ea < d9 {
		goto bG
	}
	eb = ea >> 5
bH:
	hn = Fn26684(m, l1, l2, t, v, d9, eb)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if hp&1 == 0 {
		g = e
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	goto i
as:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bt&4 == 0 {
		bC = bt
		goto L
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+9)))
	if fB != 0 {
		goto bI
	}
bJ:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if bu&64512 != 55296 {
		goto bK
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	k = fD + bu<<10 - 56613888
	aH = 2
bL:
	if uint32(k) <= 55295 {
		goto bM
	}
	if uint32(k) <= 65535 {
		goto bN
	}
	if 1114111 < uint32(k) {
		aI = 3796
		goto l
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>10)&4194302)+uint32(_consts[93]))))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&126+fG<<1)+uint32(_consts[94]))))
	aI = k&31 + fH<<2
l:
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[94]))))
	bv = fI & 31
	bw = int32(1) << (uint(bv) % 32)
	if bw&-8196 != 0 {
		goto bO
	}
bP:
	aa = e
bQ:
	if aa <= aH {
		bz = aa
		aK = bw
		goto bR
	}
	cW = 1
	cX = aa - cW
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+cX<<(uint(cW)%32)))))
	if bx&64512 != 56320 {
		goto bS
	}
	cY = aa - 2
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(c+cY<<1))))
	by = cY
	l = bx + fK<<10 - 56613888
bT:
	if uint32(l) <= 55295 {
		goto bU
	}
	if uint32(l) <= 65535 {
		goto bV
	}
	if 1114111 < uint32(l) {
		aJ = 3796
		goto m
	}
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>10)&4194302)+uint32(_consts[93]))))
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&126+fN<<1)+uint32(_consts[94]))))
	aJ = l&31 + fO<<2
m:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[94]))))
	c0 = fP & 31
	if c0 == 17 {
		aa = by
		goto bQ
	}
	bz = by
	aK = int32(1) << (uint(c0) % 32)
bR:
	if bv == 0 {
		goto bW
	}
	if aK&-8231 == 0 {
		goto M
	}
bX:
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+10)) = uint8(fQ)
M:
	c1 = int32(int64(bw) | int64(aK))
	if aH < bz {
		goto bY
	}
	ab = c1
bZ:
	if bv == 0 {
		goto b0
	}
	if ab&-402559 != 0 {
		goto b1
	}
b2:
	c7 = 36
	if ab&c7 != c7 {
		goto N
	}
b3:
	fY = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+10)) = uint8(fY)
N:
	if ab&8226 != 0 {
		goto b4
	}
b5:
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = f0
L:
	if bC&8 == 0 {
		goto n
	}
	c8 = 8204
	if w&c8 != c8 {
		goto n
	}
	c9 = 0
	if e <= c9 {
		x = 1
		goto d
	}
	D = c9
b6:
	bD = c + D<<1
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	switch f1 - 8204 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
o:
	dv = 1
	dw = D + dv
	if dw != e {
		D = dw
		goto b6
	}
	x = dv
d:
	if x != 0 {
		goto n
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gu | 4096
n:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if gv&64 == 0 {
		goto O
	}
	if uint32(w&65535) < 183 {
		goto O
	}
	bJ = 0
	gw = m.G0
	E = gw - 16
	m.G0 = E
	if bJ < e {
		goto b9
	}
ca:
	m.G0 = E + 16
O:
	if l4 == 0 {
		goto h
	}
	if X == 0 {
		goto cb
	}
	if 128 <= uint32(w&65535) {
		goto cc
	}
	if e < 64 {
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = hi | 2
	goto h
bI:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+10)))
	if fC == 0 {
		bC = bt
		goto L
	}
	goto bJ
bK:
	k = bu
	aH = 1
	goto bL
bM:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&268435454)+uint32(_consts[94]))))
	aI = k&31 + fE<<2
	goto l
bN:
	if uint32(k) < 56320 {
		goto cd
	}
	cV = 0
ce:
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(k)>>4)&268435454+cV)+uint32(_consts[94]))))
	aI = k&31 + fF<<2
	goto l
cd:
	cV = 640
	goto ce
bO:
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+10)) = uint8(fJ)
	goto bP
bS:
	by = cX
	l = bx
	goto bT
bU:
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&268435454)+uint32(_consts[94]))))
	aJ = l&31 + fL<<2
	goto m
bV:
	if uint32(l) < 56320 {
		goto cf
	}
	cZ = 0
cg:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&268435454+cZ)+uint32(_consts[94]))))
	aJ = l&31 + fM<<2
	goto m
cf:
	cZ = 640
	goto cg
bW:
	if aK&-6 != 0 {
		goto bX
	}
	goto M
bY:
	aL = aH
	c2 = c1
ch:
	c3 = 1
	c4 = aL + c3
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c+aL<<(uint(c3)%32)))))
	if bA&64512 != 55296 {
		goto ci
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(c+c4<<1))))
	n = fR + bA<<10 - 56613888
	bB = aL + 2
cj:
	if uint32(n) <= 55295 {
		goto ck
	}
	if uint32(n) <= 65535 {
		goto cl
	}
	if 1114111 < uint32(n) {
		aM = 3796
		goto p
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[93]))))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&126+fU<<1)+uint32(_consts[94]))))
	aM = n&31 + fV<<2
p:
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[94]))))
	c6 = int32(int64(int32(1)<<(uint(fW&31)%32)) | int64(c2))
	if bB < bz {
		aL = bB
		c2 = c6
		goto ch
	}
	ab = c6
	goto bZ
ci:
	n = bA
	bB = c4
	goto cj
ck:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[94]))))
	aM = n&31 + fS<<2
	goto p
cl:
	if uint32(n) < 56320 {
		goto cm
	}
	c5 = 0
cn:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454+c5)+uint32(_consts[94]))))
	aM = n&31 + fT<<2
	goto p
cm:
	c5 = 640
	goto cn
b0:
	if ab&-394334 != 0 {
		goto b3
	}
	goto N
b1:
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+10)) = uint8(fX)
	goto b2
b4:
	fZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+9)) = uint8(fZ)
	goto b5
P:
	if dp&-2 != 2 {
		x = J
		goto d
	}
	ac = D + 1
co:
	if ac == e {
		x = J
		goto d
	}
	dq = 1
	dr = ac + dq
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac<<(uint(dq)%32)))))
	if bI&64512 != 55296 {
		goto cp
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(c+dr<<1))))
	p = gn + bI<<10 - 56613888
	ds = ac + 2
cq:
	if uint32(p) <= 55295 {
		goto cr
	}
	if uint32(p) <= 65535 {
		goto cs
	}
	if 1114111 < uint32(p) {
		aQ = 3796
		goto q
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[93]))))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&126+gr<<1)+uint32(_consts[94]))))
	aQ = p&31 + gs<<2
q:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<1)+uint32(_consts[94]))))
	du = int32(uint32(gt)>>5) & 7
	if du == 5 {
		ac = ds
		goto co
	}
	switch du - 2 {
	case 0, 2:
		goto o
	default:
		x = J
		goto d
	}
b8:
	bG = 0
	if D == bG {
		x = bG
		goto d
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(bD-2))))
	if bH&64512 == 56320 {
		goto ct
	}
	dn = bH
cu:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(do)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+40))
	gl = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, do, dn)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl != 9 {
		x = bG
		goto d
	}
	goto o
b7:
	J = 0
	if D == J {
		x = J
		goto d
	}
	da = 1
	db = D - da
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(c+db<<(uint(da)%32)))))
	if bE&64512 == 56320 {
		goto cv
	}
	dd = db
	i = bE
cw:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(de)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+40))
	f5 = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, de, i)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 9 {
		goto o
	}
	if uint32(i) <= 55295 {
		goto cx
	}
	if uint32(i) <= 65535 {
		goto cy
	}
	if 1114111 < uint32(i) {
		aN = 3796
		goto r
	}
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>10)&4194302)+uint32(_consts[93]))))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&126+f9<<1)+uint32(_consts[94]))))
	aN = i&31 + ga<<2
r:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[94]))))
	dg = int32(uint32(gb)>>5) & 7
	if dg != 5 {
		dp = dg
		goto P
	}
	aO = dd
cz:
	if aO == 0 {
		x = J
		goto d
	}
	dh = 1
	di = aO - dh
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(c+di<<(uint(dh)%32)))))
	if bF&64512 != 56320 {
		goto cA
	}
	dj = aO - 2
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c+dj<<1))))
	dk = dj
	o = bF + gc<<10 - 56613888
cB:
	if uint32(o) <= 55295 {
		goto cC
	}
	if uint32(o) <= 65535 {
		goto cD
	}
	if 1114111 < uint32(o) {
		aP = 3796
		goto s
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[93]))))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+gf<<1)+uint32(_consts[94]))))
	aP = o&31 + gg<<2
s:
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[94]))))
	dm = int32(uint32(gh)>>5) & 7
	if dm == 5 {
		aO = dk
		goto cz
	}
	dp = dm
	goto P
cv:
	dc = D - 2
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+dc<<1))))
	dd = dc
	i = bE + f2<<10 - 56613888
	goto cw
cx:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454)+uint32(_consts[94]))))
	aN = i&31 + f7<<2
	goto r
cy:
	if uint32(i) < 56320 {
		goto cE
	}
	df = 0
cF:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>4)&268435454+df)+uint32(_consts[94]))))
	aN = i&31 + f8<<2
	goto r
cE:
	df = 640
	goto cF
cA:
	dk = di
	o = bF
	goto cB
cC:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[94]))))
	aP = o&31 + gd<<2
	goto s
cD:
	if uint32(o) < 56320 {
		goto cG
	}
	dl = 0
cH:
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+dl)+uint32(_consts[94]))))
	aP = o&31 + ge<<2
	goto s
cG:
	dl = 640
	goto cH
ct:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(bD-4))))
	dn = bH + gi<<10 - 56613888
	goto cu
cp:
	p = bI
	ds = dr
	goto cq
cr:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[94]))))
	aQ = p&31 + gp<<2
	goto q
cs:
	if uint32(p) < 56320 {
		goto cI
	}
	dt = 0
cJ:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454+dt)+uint32(_consts[94]))))
	aQ = p&31 + gq<<2
	goto q
cI:
	dt = 640
	goto cJ
b9:
	dx = e - 1
	h = bJ
	y = bJ
cK:
	K = c + y<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(z) < 183 {
		f = h
		goto c
	}
	if uint32(z) <= 1785 {
		goto cL
	}
	if z != 12539 {
		f = h
		goto c
	}
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dL
	L = dL
Q:
	if e <= L {
		goto cM
	}
	dM = 1
	af = L + dM
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<(uint(dM)%32)))))
	if ag&64512 != 55296 {
		s = ag
		ah = af
		goto t
	}
	if af == e {
		s = ag
		ah = af
		goto t
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+af<<1))))
	if dN&64512 != 56320 {
		s = ag
		ah = af
		goto t
	}
	s = ag<<10 + dN - 56613888
	ah = L + 2
t:
	bQ = E + 4
	dO = -1
	if bQ == 0 {
		aV = dO
		goto u
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 0 < gP {
		aV = dO
		goto u
	}
	if 1114112 <= uint32(s) {
		goto cN
	}
	if uint32(s) <= 55295 {
		bR = int32(uint32(s)>>4)&268435454 + 24183168
		goto R
	}
	if uint32(s) < 56320 {
		goto cO
	}
	dP = 0
cP:
	if uint32(s) <= 65535 {
		bR = int32(uint32(s)>>4)&268435454 + dP + 24183168
		goto R
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>10)&4194302)+uint32(_consts[95]))))
	bR = int32(uint32(s)>>4)&126 + gQ<<1 + 24183168
R:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(gR<<3+s&31<<1)+uint32(_consts[96]))))
	dQ = *(*int32)(unsafe.Add(a, uint32(gS<<2)+uint32(_consts[97])))
	dR = dQ & 1023
	bS = dQ & 4095
	if uint32(bS) < 1024 {
		aV = dR
		goto u
	}
	if uint32(bS) < 2048 {
		goto cQ
	}
	if uint32(bS) < 3072 {
		goto cR
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(dR<<1)+uint32(_consts[98]))))
	aV = gT
u:
	ai = aV
v:
	if 22 < uint32(ai) {
		L = ah
		goto Q
	}
	if int32(1)<<(uint(ai)%32)&5373952 == 0 {
		L = ah
		goto Q
	}
	f = h
c:
	dS = y + 1
	if dS != e {
		h = f
		y = dS
		goto cK
	}
	goto ca
cL:
	if z != 885 {
		goto cS
	}
	if y < dx {
		goto cT
	}
cU:
	gF = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gF | 8192
	f = h
	goto c
cV:
	if uint32((z-1523)&65535) <= 1 {
		goto cW
	}
	if uint32(z) < 1632 {
		f = h
		goto c
	}
	if uint32(z) <= 1641 {
		goto cX
	}
	if uint32(z) < 1776 {
		f = h
		goto c
	}
	dK = 1
	if 0 <= h {
		f = dK
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gN | 16384
	f = dK
	goto c
cS:
	if z != 183 {
		goto cV
	}
	if y == 0 {
		goto w
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(K-2))))
	if gx != 108 {
		goto w
	}
	if dx <= y {
		goto w
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	if gy == 108 {
		f = h
		goto c
	}
w:
	gz = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gz | 8192
	f = h
	goto c
cT:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	if ad&64512 != 55296 {
		q = ad
		goto x
	}
	dy = y + 2
	if dy == e {
		q = ad
		goto x
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+dy<<1))))
	if dz&64512 != 56320 {
		q = ad
		goto x
	}
	q = ad<<10 + dz - 56613888
x:
	bK = E + 12
	dA = -1
	if bK == 0 {
		aR = dA
		goto y
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 0 < gA {
		aR = dA
		goto y
	}
	if 1114112 <= uint32(q) {
		goto cY
	}
	if uint32(q) <= 55295 {
		bL = int32(uint32(q)>>4)&268435454 + 24183168
		goto S
	}
	if uint32(q) < 56320 {
		goto cZ
	}
	dB = 0
c0:
	if uint32(q) <= 65535 {
		bL = int32(uint32(q)>>4)&268435454 + dB + 24183168
		goto S
	}
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[95]))))
	bL = int32(uint32(q)>>4)&126 + gB<<1 + 24183168
S:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(gC<<3+q&31<<1)+uint32(_consts[96]))))
	dC = *(*int32)(unsafe.Add(a, uint32(gD<<2)+uint32(_consts[97])))
	dD = dC & 1023
	bM = dC & 4095
	if uint32(bM) < 1024 {
		aR = dD
		goto y
	}
	if uint32(bM) < 2048 {
		goto c1
	}
	if uint32(bM) < 3072 {
		goto c2
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(dD<<1)+uint32(_consts[98]))))
	aR = gE
y:
	aS = aR
z:
	if aS == 14 {
		f = h
		goto c
	}
	goto cU
cY:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 1
	aS = -1
	goto z
cZ:
	dB = 640
	goto c0
c1:
	aS = 0
	goto z
c2:
	aS = 1
	goto z
cW:
	if y != 0 {
		goto c3
	}
c4:
	gL = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gL | 8192
	f = h
	goto c
c3:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(K-2))))
	if y == 1 {
		r = ae
		goto A
	}
	if ae&64512 != 56320 {
		r = ae
		goto A
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(K-4))))
	if dE&64512 != 55296 {
		r = ae
		goto A
	}
	r = ae + dE<<10 - 56613888
A:
	bN = E + 8
	dF = -1
	if bN == 0 {
		aT = dF
		goto B
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 0 < gG {
		aT = dF
		goto B
	}
	if 1114112 <= uint32(r) {
		goto c5
	}
	if uint32(r) <= 55295 {
		bO = int32(uint32(r)>>4)&268435454 + 24183168
		goto T
	}
	if uint32(r) < 56320 {
		goto c6
	}
	dG = 0
c7:
	if uint32(r) <= 65535 {
		bO = int32(uint32(r)>>4)&268435454 + dG + 24183168
		goto T
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>10)&4194302)+uint32(_consts[95]))))
	bO = int32(uint32(r)>>4)&126 + gH<<1 + 24183168
T:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(gI<<3+r&31<<1)+uint32(_consts[96]))))
	dH = *(*int32)(unsafe.Add(a, uint32(gJ<<2)+uint32(_consts[97])))
	dI = dH & 1023
	bP = dH & 4095
	if uint32(bP) < 1024 {
		aT = dI
		goto B
	}
	if uint32(bP) < 2048 {
		goto c8
	}
	if uint32(bP) < 3072 {
		goto c9
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(dI<<1)+uint32(_consts[98]))))
	aT = gK
B:
	aU = aT
C:
	if aU == 19 {
		f = h
		goto c
	}
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(bN))) = 1
	aU = -1
	goto C
c6:
	dG = 640
	goto c7
c8:
	aU = 0
	goto C
c9:
	aU = 1
	goto C
cX:
	dJ = -1
	if h <= 0 {
		f = dJ
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gM | 16384
	f = dJ
	goto c
cM:
	gO = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gO | 8192
	f = h
	goto c
cN:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	ai = -1
	goto v
cO:
	dP = 640
	goto cP
cQ:
	ai = 0
	goto v
cR:
	ai = 1
	goto v
cb:
	if !(t < 64) {
		gU = *(*int32)(unsafe.Add(a, uint32(l5)+4))
		*(*int32)(unsafe.Add(a, uint32(l5)+4)) = gU | 2
		g = t
		d = b
		goto b
	}
	g = t
	d = b
	goto b
cc:
	gV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(gV)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	bT = Fn26651(m, b+12, 63)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	if bT == 0 {
		goto da
	}
	*(*int64)(unsafe.Add(a, uint32(bT))) = 12666567232716920
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if gY&2 != 0 {
		goto db
	}
	dT = gX - 4
dc:
	dU = Fn26979(m, c, e, bT+8, dT, b+76)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gZ == 15 {
		goto dd
	}
	bV = dU
de:
	aj = b + 12
	N = bV + 4
	if N < -1 {
		goto U
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if aZ&16 == 0 {
		goto U
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dZ = aZ & 2
	if dZ != 0 {
		goto df
	}
	ak = g6
dg:
	if N == -1 {
		goto dh
	}
	if N < ak {
		goto di
	}
	d0 = ak
dj:
	a1 = d0
dk:
	if a1 <= 1023 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a1
	d1 = aZ | -32
dm:
	g9 = d1 & 65519
	*(*uint16)(unsafe.Add(a, uint32(aj)+4)) = uint16(g9)
U:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < d2 {
		goto dn
	}
	if 60 <= bV {
		goto do
	}
dp:
	a2 = b + 12
	d3 = 0
	hb = *(*int32)(unsafe.Add(a, uint32(l6)))
	if d3 < hb {
		bY = d3
		goto V
	}
	if a2 == l1 {
		d7 = N
		goto dq
	}
	d4 = 0
	hc = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(a2)+4)))
	if d5 < d4 {
		goto dr
	}
	d6 = d5 >> 5
ds:
	hd = Fn26684(m, l1, l2, t, a2, d4, d6)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if hf&1 == 0 {
		bY = N
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	bY = 0
V:
	d7 = bY
dq:
	a3 = d7
D:
	hg = Fn26647(m, b+12)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	g = a3
	d = b
	goto b
da:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	a3 = t
	goto D
db:
	dT = 25
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aW = b + 12
	dV = 4
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+4)))
	if aX&16 == 0 {
		goto dt
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if aX&2 != 0 {
		goto du
	}
	bU = g0
dv:
	if dV < bU {
		goto dw
	}
	aY = bU
dx:
	if aY <= 1023 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aY
	dW = aX | -32
dz:
	g1 = dW & 65519
	*(*uint16)(unsafe.Add(a, uint32(aW)+4)) = uint16(g1)
dt:
	dX = Fn26651(m, b+12, dU+4)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if dX == 0 {
		goto dA
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if g4&2 != 0 {
		goto dB
	}
	dY = g3 - 4
dC:
	g5 = Fn26979(m, c, e, dX+8, dY, b+76)
	a = m.M
	bV = g5
	goto de
du:
	bU = 29
	goto dv
dw:
	aY = dV
	goto dx
dy:
	dW = aX&31 | aY<<5
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	a3 = t
	goto D
dB:
	dY = 25
	goto dC
df:
	ak = 29
	goto dg
dh:
	g7 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dZ != 0 {
		goto dD
	}
	al = g7
dE:
	if ak <= 0 {
		bX = al
		goto W
	}
	a0 = al
dF:
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if g8 == 0 {
		bX = a0
		goto W
	}
	bW = a0 + 2
	if uint32(bW) < uint32(al+ak<<1) {
		a0 = bW
		goto dF
	}
	bX = bW
W:
	a1 = (bX - al) >> 1
	goto dk
dD:
	al = b + 18
	goto dE
di:
	d0 = N
	goto dj
dl:
	d1 = aZ&31 | a1<<5
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(l6))) = d2
	a3 = t
	goto D
do:
	ha = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ha | 2
	goto dp
dr:
	d6 = hc
	goto ds
bF:
	g = e
	d = b
	goto b
bG:
	eb = hm
	goto bH
}
func Fn27447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) {
	a := m.M
	var c3, iS, iT, iU, iV, iW, iX, iY, iZ, c4, i0, i1, i2, i3, i4, i5 int64
	var i6, i7, as, bT, bU, bV, bW, bX, bY, bZ, at, au, c5, c6, c7, c8 int64
	var c9, da, db, i8, i9, ja, jb, aH, q, jc, jd, K, cz, dc, i, dd int64
	var d, aI, je, aJ, k, aK, r, jf, an, jg, aL, aM, s, jh, ji, aN int64
	var t, jj, b0, aO, u, jk, jl, bx, aP, v, de, df, n, jm, jn, dg int64
	var dh, di, dj, dk, dl, jo, jp, by, dm, dn, do, dp, aQ, jq, jr, dq int64
	var dr, ds, dt, aR, du, dv, dw, dx, js, jt, dy, dz, dA, dB, aS, aT int64
	var dC, dD, dE, dF, ju, jv, jw, dG, dH, aU, dI, dJ, dK, dL, dM, dN int64
	var aV, jx, jy, jz, dO, dP, dQ, dR, jA, jB, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, cA, aW, b1, jC, bz, d7, jD int64
	var jE, d8, cB, jF, b2, jG, d9, ea, jH, bA, eb, jI, jJ, ec, ed, jK int64
	var bB, jL, ee, jM, ef, jN, b3, jO, jP, bC, jQ, jR, jS, b4, jT, jU int64
	var b5, jV, jW, bD, jX, jY, jZ, b6, j0, j1, eg, cC, j2, j3, j4, j5 int64
	var eh, j6, j7, j8, j9, ka, kb, kc, kd, av, b7, b8, b9, ca, cb, cc int64
	var cd, aw, ax, ei, ej, ek, el, em, en, eo, aX, w, ke, kf, L, cD int64
	var ep, j, eq, e, aY, kg, aZ, l, a0, x, kh, ao, ki, a1, a2, y int64
	var kj, kk, a3, z, kl, ce, a4, A, km, kn, bE, a5, B, er, es, o int64
	var ko, kp, et, eu, ev, ew, ex, ey, kq, kr, bF, ez, eA, eB, eC, a6 int64
	var ks, kt, eD, eE, eF, eG, a7, eH, eI, eJ, eK, ku, kv, eL, eM, eN int64
	var eO, a8, a9, eP, eQ, eR, eS, kw, kx, ky, eT, eU, ba, eV, eW, eX int64
	var eY, eZ, e0, bb, kz, kA, kB, e1, e2, e3, e4, kC, kD, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, cE, bc, cf, kE int64
	var bG, fk, kF, kG, fl, cF, kH, cg, kI, fm, fn, kJ, bH, fo, kK, kL int64
	var fp, fq, kM, bI, kN, fr, kO, fs, kP, ch, kQ, kR, bJ, kS, kT, kU int64
	var ci, kV, kW, cj, kX, kY, bK, kZ, k0, k1, ck, k2, k3, ft, cG, k4 int64
	var k5, k6, k7, k8, k9, p, bd, N, O, la, C, lb, ap, h, P, Q int64
	var lc, ld, R, S, le, lf, T, U, lg, lh, be, V, li, lj, W, fu int64
	var f, fv, c, fw, fx, fy, fz, fA, bf, D, fB, fC, bg, E, g, bh int64
	var F, X, Y, lk, ll, bL, Z, lm, ln, aa, fD, fE, fF, fG, bi, G int64
	var lo, lp, ab, ac, lq, bj, ad, ae, lr, ls, af, lt, ag, ah, lu, lv int64
	var ai, lw, lx, aj, ak, ly, lz, fH, fI, fJ, fK, lA, lB, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, fT, fU, bk, H, fV, fW, fX, fY, fZ, f0, bl int64
	var lC, lD, f1, bm, I, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, bn, bo, lE, lF, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, bp, bq, gy, gz, gA, gB, gC, gD int64
	var br, lG, lH, lI, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, bs, lJ int64
	var lK, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, cH, bt, cl, lL, bM, hb, lM, lN int64
	var hc, cI, lO, cm, cJ, lP, hd, he, lQ, bN, hf, lR, lS, hg, hh, lT int64
	var bO, lU, hi, lV, hj, lW, cn, lX, lY, bP, lZ, l5, l6, co, l7, l8 int64
	var cp, l9, ma, bQ, mb, mc, md, cq, me, mf, hk, cK, mg, mh, mi, mj int64
	var mk, b, aq, ml, hl, J, aD, mm, aE, cr, mn, cs, hm, hn, ho, ct int32
	var hp, hq, hr, hs, ht, hu, hv, hw, mo, hx, hy, cL, ay, hz, cM, hA int32
	var az, hB, cN, hC, cO, hD, hE, hF, hG, hH, cP, hI, hJ, hK, hL, hM int32
	var hN, hO, hP, cQ, cR, hQ, hR, mp, hS, aA, cS, hT, hU, mq, mr, ms int32
	var ar, aF, mt, aG, cu, mu, cv, hV, hW, hX, cw, hY, hZ, h0, mv, h1 int32
	var h2, cT, aB, h3, cU, h4, aC, h5, cV, h6, cW, h7, h8, h9, ia, ib int32
	var cX, ic, id, ie, ig, ih, ii, ij, ik, cY, cZ, il, im, mw, mx, my int32
	var in, mz, io, ip, iq, mA, c0, ir, is, al, it, bu, am, iu, mB, iv int32
	var iw, ix, iy, c1, iz, iA, iB, iC, iD, c2, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, mC, iN, iO, iP, mD, bR, bv, mE, cx, mF, mG, mH, iQ int32
	var mI, bS, bw, mJ, cy, mK, mL, mM, iR int32
	c3 = 0
	mk = m.G0
	b = mk - 560
	m.G0 = b
	aq = b + 352
	*(*int64)(unsafe.Add(a, uint32(b+424))) = c3
	*(*int64)(unsafe.Add(a, uint32(aq - -64))) = c3
	iS = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(aq))) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = iT
	iU = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = iU
	iV = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = iW
	iX = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = iX
	iY = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(aq)+48)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(aq)+56)) = iZ
	ml = m.G0
	hl = 208
	J = ml - hl
	m.G0 = J
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(J)+72)) = c4
	*(*int64)(unsafe.Add(a, uint32(J)+64)) = c4
	i0 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(J))) = i0
	i1 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = i2
	i3 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = i4
	i5 = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(J)+48)) = i6
	i7 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(J)+56)) = i7
	Fn27355(m, J, l4, 32)
	a = m.M
	Fn27357(m, J, b+288)
	a = m.M
	m.G0 = J + hl
	aD = b + 352
	Fn27355(m, aD, b+320, 32)
	a = m.M
	Fn27355(m, aD, l2, l3)
	a = m.M
	mm = m.G0
	aE = mm - 704
	m.G0 = aE
	cr = b + 432
	mn = *(*int32)(unsafe.Add(a, uint32(b+424)))
	cs = int32(uint32(mn)>>3) & 127
	hm = cr + cs
	if 112 <= uint32(cs) {
		hn = 128 - cs
		if hn != 0 {
			base.MemoryCopy(m, hm, int32(24422448), hn)
		} else {
		}
		Fn27356(m, aD, cr, aE, aE+640)
		a = m.M
		base.MemoryFill(m, cr, int32(0), int32(112))
	} else {
		ho = 112 - cs
		if ho == 0 {
		} else {
			base.MemoryCopy(m, hm, int32(24422448), ho)
		}
	}
	as = *(*int64)(unsafe.Add(a, uint32(aD - -64)))
	bT = 56
	bU = 65280
	bV = 40
	bW = 16711680
	bX = 24
	bY = 4278190080
	bZ = 8
	*(*int64)(unsafe.Add(a, uint32(b+544))) = as<<(uint(bT)%64) | as&bU<<(uint(bV)%64) | (as&bW<<(uint(bX)%64) | as&bY<<(uint(bZ)%64)) | (int64(uint64(as)>>(uint(bZ)%64))&bY | int64(uint64(as)>>(uint(bX)%64))&bW | (int64(uint64(as)>>(uint(bV)%64))&bU | int64(uint64(as)>>(uint(bT)%64))))
	at = *(*int64)(unsafe.Add(a, uint32(b+424)))
	*(*int64)(unsafe.Add(a, uint32(b+552))) = at<<(uint(bT)%64) | at&bU<<(uint(bV)%64) | (at&bW<<(uint(bX)%64) | at&bY<<(uint(bZ)%64)) | (int64(uint64(at)>>(uint(bZ)%64))&bY | int64(uint64(at)>>(uint(bX)%64))&bW | (int64(uint64(at)>>(uint(bV)%64))&bU | int64(uint64(at)>>(uint(bT)%64))))
	Fn27356(m, aD, cr, aE, aE+640)
	a = m.M
	ct = 0
	for {
		au = *(*int64)(unsafe.Add(a, uint32(aD+ct)))
		c5 = 56
		c6 = 65280
		c7 = 40
		c8 = 16711680
		c9 = 24
		da = 4278190080
		db = 8
		*(*int64)(unsafe.Add(a, uint32(b+224+ct))) = au<<(uint(c5)%64) | au&c6<<(uint(c7)%64) | (au&c8<<(uint(c9)%64) | au&da<<(uint(db)%64)) | (int64(uint64(au)>>(uint(db)%64))&da | int64(uint64(au)>>(uint(c9)%64))&c8 | (int64(uint64(au)>>(uint(c7)%64))&c6 | int64(uint64(au)>>(uint(c5)%64))))
		hp = ct + 8
		if hp != 64 {
			ct = hp
			continue
		}
		break
		break
	}
	hq = 704
	Fn27483(m, aE, hq)
	a = m.M
	Fn27483(m, aD, 208)
	a = m.M
	m.G0 = aE + hq
	hr = 32
	i8 = *(*int64)(unsafe.Add(a, uint32(l4+hr)))
	hs = 40
	i9 = *(*int64)(unsafe.Add(a, uint32(l4+hs)))
	ht = 48
	ja = *(*int64)(unsafe.Add(a, uint32(l4+ht)))
	hu = 56
	jb = *(*int64)(unsafe.Add(a, uint32(l4+hu)))
	*(*int64)(unsafe.Add(a, uint32(l0+hu))) = jb
	*(*int64)(unsafe.Add(a, uint32(l0+ht))) = ja
	*(*int64)(unsafe.Add(a, uint32(l0+hs))) = i9
	hv = l0 + hr
	*(*int64)(unsafe.Add(a, uint32(hv))) = i8
	hw = b + 224
	mo = *(*int32)(unsafe.Add(a, uint32(b+284)))
	aH = base.I64_extend_i32_u(int32(uint32(mo) >> 3))
	q = -683901
	jc = int64(*(*uint16)(unsafe.Add(a, uint32(b+266))))
	hx = b + 268
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(hx))))
	K = 16
	cz = 2031616
	dc = aH*q + (jc | jd<<(uint(K)%64)&cz)
	i = -1048576
	dd = dc - i
	d = 21
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	cL = 5
	ay = 2097151
	aI = dd>>(uint(d)%64) + base.I64_extend_i32_u(int32(uint32(hy)>>(uint(cL)%32))&ay)
	hz = b + 273
	je = int64(*(*uint32)(unsafe.Add(a, uint32(hz))))
	aJ = 7
	k = 2097151
	aK = int64(uint64(je)>>(uint(aJ)%64)) & k
	r = -997805
	cM = b + 247
	hA = *(*int32)(unsafe.Add(a, uint32(cM)))
	az = 24
	hB = b + 251
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(hB))))
	an = 8
	cN = b + 252
	jg = int64(*(*uint8)(unsafe.Add(a, uint32(cN))))
	aL = 2
	hC = *(*int32)(unsafe.Add(a, uint32(b+276)))
	cO = 4
	aM = base.I64_extend_i32_u(int32(uint32(hC)>>(uint(cO)%32)) & ay)
	s = 654183
	jh = int64(*(*uint8)(unsafe.Add(a, uint32(b+272))))
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(hz))))
	aN = int64(uint64(base.I64_extend_i32_u(int32(uint32(hy)>>(uint(az)%32)))|jh<<(uint(an)%64)|ji<<(uint(K)%64))>>(uint(aL)%64)) & k
	t = 136657
	hD = b + 281
	jj = int64(*(*uint32)(unsafe.Add(a, uint32(hD))))
	b0 = 6
	aO = int64(uint64(jj)>>(uint(b0)%64)) & k
	u = 666643
	jk = int64(*(*uint8)(unsafe.Add(a, uint32(b+280))))
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(hD))))
	bx = 1
	aP = int64(uint64(base.I64_extend_i32_u(int32(uint32(hC)>>(uint(az)%32)))|jk<<(uint(an)%64)|jl<<(uint(K)%64))>>(uint(bx)%64)) & k
	v = 470296
	de = aK*r + int64(uint64(base.I64_extend_i32_u(int32(uint32(hA)>>(uint(az)%32)))|jf<<(uint(an)%64)|jg<<(uint(K)%64))>>(uint(aL)%64))&k + aM*s + aN*t + aO*u + aP*v
	df = de - i
	n = -2097152
	hE = b + 245
	jm = int64(*(*uint16)(unsafe.Add(a, uint32(hE))))
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(cM))))
	dg = aK*v + (jm | jn<<(uint(K)%64)&cz) + aM*u + aN*s
	dh = dg - i
	di = base.I64_extend_i32_u(int32(uint32(hA)>>(uint(cL)%32))&ay) + aK*s + aM*v + aN*r + aP*u + int64(uint64(dh)>>(uint(d)%64))
	dj = di - i
	dk = aI*q + de - df&n + dj>>(uint(d)%64)
	dl = dk - i
	hF = b + 260
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	jo = int64(*(*uint8)(unsafe.Add(a, uint32(b+264))))
	jp = int64(*(*uint8)(unsafe.Add(a, uint32(b+265))))
	by = 3
	hH = 6
	dm = base.I64_extend_i32_u(int32(uint32(hG)>>(uint(hH)%32))&ay) + aH*r + aO*t + aP*q
	dn = dm - i
	do = aH*t + int64(uint64(base.I64_extend_i32_u(int32(uint32(hG)>>(uint(az)%32)))|jo<<(uint(an)%64)|jp<<(uint(K)%64))>>(uint(by)%64)) + aO*q + dn>>(uint(d)%64)
	dp = do - i
	aQ = dc - dd&n + dp>>(uint(d)%64)
	cP = b + 239
	hI = *(*int32)(unsafe.Add(a, uint32(cP)))
	hJ = b + 243
	jq = int64(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	hK = b + 244
	jr = int64(*(*uint8)(unsafe.Add(a, uint32(hK))))
	dq = base.I64_extend_i32_u(int32(uint32(hI)>>(uint(hH)%32))&ay) + aN*u
	dr = dq - i
	ds = aK*u + int64(uint64(base.I64_extend_i32_u(int32(uint32(hI)>>(uint(az)%32)))|jq<<(uint(an)%64)|jr<<(uint(K)%64))>>(uint(by)%64)) + aN*v + int64(uint64(dr)>>(uint(d)%64))
	dt = ds - i
	aR = do - dp&n
	du = dg - dh&17592183947264 + int64(uint64(dt)>>(uint(d)%64)) + aI*r + aQ*t + aR*q
	dv = du - i
	dw = di + aI*t - dj&n + aQ*q + dv>>(uint(d)%64)
	dx = dw - i
	hL = b + 255
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	js = int64(*(*uint8)(unsafe.Add(a, uint32(b+259))))
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(hF))))
	dy = base.I64_extend_i32_u(int32(uint32(hM)>>(uint(cO)%32))&ay) + aK*q + aM*t + aH*v + aO*s + aP*r
	dz = dy - i
	dA = aM*q + int64(uint64(base.I64_extend_i32_u(int32(uint32(hM)>>(uint(az)%32)))|js<<(uint(an)%64)|jt<<(uint(K)%64))>>(uint(bx)%64))&k + aH*s + aO*r + aP*t + dz>>(uint(d)%64)
	dB = dA - i
	aS = dm - dn&n + dB>>(uint(d)%64)
	aT = dA - dB&n
	dC = dq - dr&8796090925056 + aI*v + aQ*s + aR*r + aS*t + aT*q
	dD = dC - i
	dE = ds - dt&9223372036852678656 + aI*s + aQ*r + aR*t + aS*q + dD>>(uint(d)%64)
	dF = dE - i
	hN = b + 234
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = b + 238
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(hP))))
	jv = int64(*(*uint8)(unsafe.Add(a, uint32(cP))))
	jw = int64(*(*uint32)(unsafe.Add(a, uint32(cN))))
	dG = aK*t + int64(uint64(jw)>>(uint(aJ)%64))&k + aM*r + aN*q + aH*u + aO*v + aP*s + df>>(uint(d)%64)
	dH = dG - i
	aU = dy - dz&n + dH>>(uint(d)%64)
	dI = base.I64_extend_i32_u(int32(uint32(hO)>>(uint(cO)%32))&ay) + aQ*u + aR*v + aS*s + aT*r + aU*t
	dJ = dI - i
	dK = aI*u + int64(uint64(base.I64_extend_i32_u(int32(uint32(hO)>>(uint(az)%32)))|ju<<(uint(an)%64)|jv<<(uint(K)%64))>>(uint(bx)%64))&k + aQ*v + aR*s + aS*r + aT*t + aU*q + dJ>>(uint(d)%64)
	dL = dK - i
	dM = dG - dH&n + dl>>(uint(d)%64)
	dN = dM - i
	aV = dN >> (uint(d) % 64)
	cQ = b + 231
	jx = int64(*(*uint32)(unsafe.Add(a, uint32(cQ))))
	cR = b + 226
	hQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	hR = b + 230
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(hR))))
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	dO = aS*u + int64(uint64(base.I64_extend_i32_u(int32(uint32(hQ)>>(uint(az)%32)))|jy<<(uint(an)%64)|jz<<(uint(K)%64))>>(uint(aL)%64))&k + aT*v + aU*s
	dP = dO - i
	dQ = aR*u + int64(uint64(jx)>>(uint(aJ)%64))&k + aS*v + aT*s + aU*r + dP>>(uint(d)%64)
	dR = dQ - i
	jA = int64(*(*uint16)(unsafe.Add(a, uint32(hw))))
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(cR))))
	dS = aU*u + (jA | jB<<(uint(K)%64)&cz)
	dT = dS - i
	dU = base.I64_extend_i32_u(int32(uint32(hQ)>>(uint(cL)%32))&ay) + aT*u + aU*v + dT>>(uint(d)%64)
	dV = dU - i
	dW = dS - dT&n + aV*u
	dX = aV*v + dU - dV&n + dW>>(uint(d)%64)
	dY = aV*s + dO - dP&n + dV>>(uint(d)%64) + dX>>(uint(d)%64)
	dZ = dQ + aV*r - dR&n + dY>>(uint(d)%64)
	d0 = aV*t + dI - dJ&n + dR>>(uint(d)%64) + dZ>>(uint(d)%64)
	d1 = dK + aV*q - dL&n + d0>>(uint(d)%64)
	d2 = dC - dD&n + dL>>(uint(d)%64) + d1>>(uint(d)%64)
	d3 = dE - dF&n + d2>>(uint(d)%64)
	d4 = du - dv&n + dF>>(uint(d)%64) + d3>>(uint(d)%64)
	d5 = dw - dx&n + d4>>(uint(d)%64)
	d6 = dk - dl&n + dx>>(uint(d)%64) + d5>>(uint(d)%64)
	cA = d6>>(uint(d)%64) + (dM - dN&n)
	aW = cA >> (uint(d) % 64)
	b1 = aW*u + dW&k
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(b1)
	jC = int64(uint64(b1) >> (uint(an) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+225))) = uint8(jC)
	bz = aW*v + dX&k + b1>>(uint(d)%64)
	d7 = 11
	jD = int64(uint64(bz) >> (uint(d7) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(jD)
	jE = int64(uint64(bz) >> (uint(by) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+227))) = uint8(jE)
	d8 = 31
	cB = 5
	jF = int64(uint64(b1)>>(uint(K)%64))&d8 | bz<<(uint(cB)%64)
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(jF)
	b2 = aW*s + dY&k + bz>>(uint(d)%64)
	jG = int64(uint64(b2) >> (uint(b0) % 64))
	*(*uint8)(unsafe.Add(a, uint32(hR))) = uint8(jG)
	d9 = 1572864
	ea = 19
	jH = b2<<(uint(aL)%64) | int64(uint64(bz&d9)>>(uint(ea)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+229))) = uint8(jH)
	bA = aW*r + dZ&k + b2>>(uint(d)%64)
	eb = 9
	jI = int64(uint64(bA) >> (uint(eb) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+233))) = uint8(jI)
	jJ = int64(uint64(bA) >> (uint(bx) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+232))) = uint8(jJ)
	ec = 2080768
	ed = 14
	jK = bA<<(uint(aJ)%64) | int64(uint64(b2&ec)>>(uint(ed)%64))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(jK)
	bB = aW*t + d0&k + bA>>(uint(d)%64)
	jL = int64(uint64(bB) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+236))) = uint8(jL)
	ee = 4
	jM = int64(uint64(bB) >> (uint(ee) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+235))) = uint8(jM)
	ef = 17
	jN = bB<<(uint(ee)%64) | int64(uint64(bA&1966080)>>(uint(ef)%64))
	*(*uint8)(unsafe.Add(a, uint32(hN))) = uint8(jN)
	b3 = aW*q + d1&k + bB>>(uint(d)%64)
	jO = int64(uint64(b3) >> (uint(aJ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(jO)
	jP = b3<<(uint(bx)%64) | int64(uint64(bB&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+237))) = uint8(jP)
	bC = d2&k + b3>>(uint(d)%64)
	jQ = int64(uint64(bC) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b+241))) = uint8(jQ)
	jR = int64(uint64(bC) >> (uint(aL) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+240))) = uint8(jR)
	jS = bC<<(uint(b0)%64) | int64(uint64(b3&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(jS)
	b4 = d3&k + bC>>(uint(d)%64)
	jT = int64(uint64(b4) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(hK))) = uint8(jT)
	jU = int64(uint64(b4) >> (uint(cB) % 64))
	*(*uint8)(unsafe.Add(a, uint32(hJ))) = uint8(jU)
	b5 = d4&k + b4>>(uint(d)%64)
	*(*uint8)(unsafe.Add(a, uint32(hE))) = uint8(b5)
	jV = b4<<(uint(by)%64) | int64(uint64(bC&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b+242))) = uint8(jV)
	jW = int64(uint64(b5) >> (uint(an) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+246))) = uint8(jW)
	bD = d5&k + b5>>(uint(d)%64)
	jX = int64(uint64(bD) >> (uint(d7) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+249))) = uint8(jX)
	jY = int64(uint64(bD) >> (uint(by) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+248))) = uint8(jY)
	jZ = int64(uint64(b5)>>(uint(K)%64))&d8 | bD<<(uint(cB)%64)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(jZ)
	b6 = d6&k + bD>>(uint(d)%64)
	j0 = int64(uint64(b6) >> (uint(b0) % 64))
	*(*uint8)(unsafe.Add(a, uint32(hB))) = uint8(j0)
	j1 = b6<<(uint(aL)%64) | int64(uint64(bD&d9)>>(uint(ea)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+250))) = uint8(j1)
	eg = b6 >> (uint(d) % 64)
	cC = eg + cA&k
	j2 = int64(uint64(cC) >> (uint(ef) % 64))
	*(*uint8)(unsafe.Add(a, uint32(hL))) = uint8(j2)
	j3 = int64(uint64(cC) >> (uint(eb) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+254))) = uint8(j3)
	j4 = cC<<(uint(aJ)%64) | int64(uint64(b6&ec)>>(uint(ed)%64))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(j4)
	j5 = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(eg)+base.I32_wrap_i64(cA)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b+253))) = uint8(j5)
	Fn27428(m, b, b+224)
	a = m.M
	mp = m.G0
	hS = 176
	aA = mp - hS
	m.G0 = aA
	cS = aA + 96
	Fn27414(m, cS, b+80)
	a = m.M
	hT = aA + 48
	Fn27416(m, hT, b, cS)
	a = m.M
	Fn27416(m, aA, b+40, cS)
	a = m.M
	Fn27413(m, l0, aA)
	a = m.M
	Fn27413(m, aA+144, hT)
	a = m.M
	hU = l0 + 31
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+144)))
	ms = mq ^ mr<<7
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(ms)
	m.G0 = aA + hS
	ar = b + 352
	eh = 0
	*(*int64)(unsafe.Add(a, uint32(b+424))) = eh
	*(*int64)(unsafe.Add(a, uint32(ar - -64))) = eh
	j6 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(ar))) = j6
	j7 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = j7
	j8 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = j8
	j9 = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = j9
	ka = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(ar)+32)) = ka
	kb = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(ar)+40)) = kb
	kc = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(ar)+48)) = kc
	kd = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(ar)+56)) = kd
	aF = b + 352
	Fn27355(m, aF, l0, 64)
	a = m.M
	Fn27355(m, aF, l2, l3)
	a = m.M
	mt = m.G0
	aG = mt - 704
	m.G0 = aG
	cu = b + 432
	mu = *(*int32)(unsafe.Add(a, uint32(b+424)))
	cv = int32(uint32(mu)>>3) & 127
	hV = cu + cv
	if 112 <= uint32(cv) {
		hW = 128 - cv
		if hW != 0 {
			base.MemoryCopy(m, hV, int32(24422448), hW)
		} else {
		}
		Fn27356(m, aF, cu, aG, aG+640)
		a = m.M
		base.MemoryFill(m, cu, int32(0), int32(112))
	} else {
		hX = 112 - cv
		if hX == 0 {
		} else {
			base.MemoryCopy(m, hV, int32(24422448), hX)
		}
	}
	av = *(*int64)(unsafe.Add(a, uint32(aF - -64)))
	b7 = 56
	b8 = 65280
	b9 = 40
	ca = 16711680
	cb = 24
	cc = 4278190080
	cd = 8
	*(*int64)(unsafe.Add(a, uint32(b+544))) = av<<(uint(b7)%64) | av&b8<<(uint(b9)%64) | (av&ca<<(uint(cb)%64) | av&cc<<(uint(cd)%64)) | (int64(uint64(av)>>(uint(cd)%64))&cc | int64(uint64(av)>>(uint(cb)%64))&ca | (int64(uint64(av)>>(uint(b9)%64))&b8 | int64(uint64(av)>>(uint(b7)%64))))
	aw = *(*int64)(unsafe.Add(a, uint32(b+424)))
	*(*int64)(unsafe.Add(a, uint32(b+552))) = aw<<(uint(b7)%64) | aw&b8<<(uint(b9)%64) | (aw&ca<<(uint(cb)%64) | aw&cc<<(uint(cd)%64)) | (int64(uint64(aw)>>(uint(cd)%64))&cc | int64(uint64(aw)>>(uint(cb)%64))&ca | (int64(uint64(aw)>>(uint(b9)%64))&b8 | int64(uint64(aw)>>(uint(b7)%64))))
	Fn27356(m, aF, cu, aG, aG+640)
	a = m.M
	cw = 0
	for {
		ax = *(*int64)(unsafe.Add(a, uint32(aF+cw)))
		ei = 56
		ej = 65280
		ek = 40
		el = 16711680
		em = 24
		en = 4278190080
		eo = 8
		*(*int64)(unsafe.Add(a, uint32(b+160+cw))) = ax<<(uint(ei)%64) | ax&ej<<(uint(ek)%64) | (ax&el<<(uint(em)%64) | ax&en<<(uint(eo)%64)) | (int64(uint64(ax)>>(uint(eo)%64))&en | int64(uint64(ax)>>(uint(em)%64))&el | (int64(uint64(ax)>>(uint(ek)%64))&ej | int64(uint64(ax)>>(uint(ei)%64))))
		hY = cw + 8
		if hY != 64 {
			cw = hY
			continue
		}
		break
		break
	}
	hZ = 704
	Fn27483(m, aG, hZ)
	a = m.M
	Fn27483(m, aF, 208)
	a = m.M
	m.G0 = aG + hZ
	h0 = b + 160
	mv = *(*int32)(unsafe.Add(a, uint32(b+220)))
	aX = base.I64_extend_i32_u(int32(uint32(mv) >> 3))
	w = -683901
	ke = int64(*(*uint16)(unsafe.Add(a, uint32(b+202))))
	h1 = b + 204
	kf = int64(*(*uint8)(unsafe.Add(a, uint32(h1))))
	L = 16
	cD = 2031616
	ep = aX*w + (ke | kf<<(uint(L)%64)&cD)
	j = -1048576
	eq = ep - j
	e = 21
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	cT = 5
	aB = 2097151
	aY = eq>>(uint(e)%64) + base.I64_extend_i32_u(int32(uint32(h2)>>(uint(cT)%32))&aB)
	h3 = b + 209
	kg = int64(*(*uint32)(unsafe.Add(a, uint32(h3))))
	aZ = 7
	l = 2097151
	a0 = int64(uint64(kg)>>(uint(aZ)%64)) & l
	x = -997805
	cU = b + 183
	h4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	aC = 24
	h5 = b + 187
	kh = int64(*(*uint8)(unsafe.Add(a, uint32(h5))))
	ao = 8
	cV = b + 188
	ki = int64(*(*uint8)(unsafe.Add(a, uint32(cV))))
	a1 = 2
	h6 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	cW = 4
	a2 = base.I64_extend_i32_u(int32(uint32(h6)>>(uint(cW)%32)) & aB)
	y = 654183
	kj = int64(*(*uint8)(unsafe.Add(a, uint32(b+208))))
	kk = int64(*(*uint8)(unsafe.Add(a, uint32(h3))))
	a3 = int64(uint64(base.I64_extend_i32_u(int32(uint32(h2)>>(uint(aC)%32)))|kj<<(uint(ao)%64)|kk<<(uint(L)%64))>>(uint(a1)%64)) & l
	z = 136657
	h7 = b + 217
	kl = int64(*(*uint32)(unsafe.Add(a, uint32(h7))))
	ce = 6
	a4 = int64(uint64(kl)>>(uint(ce)%64)) & l
	A = 666643
	km = int64(*(*uint8)(unsafe.Add(a, uint32(b+216))))
	kn = int64(*(*uint8)(unsafe.Add(a, uint32(h7))))
	bE = 1
	a5 = int64(uint64(base.I64_extend_i32_u(int32(uint32(h6)>>(uint(aC)%32)))|km<<(uint(ao)%64)|kn<<(uint(L)%64))>>(uint(bE)%64)) & l
	B = 470296
	er = a0*x + int64(uint64(base.I64_extend_i32_u(int32(uint32(h4)>>(uint(aC)%32)))|kh<<(uint(ao)%64)|ki<<(uint(L)%64))>>(uint(a1)%64))&l + a2*y + a3*z + a4*A + a5*B
	es = er - j
	o = -2097152
	h8 = b + 181
	ko = int64(*(*uint16)(unsafe.Add(a, uint32(h8))))
	kp = int64(*(*uint8)(unsafe.Add(a, uint32(cU))))
	et = a0*B + (ko | kp<<(uint(L)%64)&cD) + a2*A + a3*y
	eu = et - j
	ev = base.I64_extend_i32_u(int32(uint32(h4)>>(uint(cT)%32))&aB) + a0*y + a2*B + a3*x + a5*A + int64(uint64(eu)>>(uint(e)%64))
	ew = ev - j
	ex = aY*w + er - es&o + ew>>(uint(e)%64)
	ey = ex - j
	h9 = b + 196
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	kq = int64(*(*uint8)(unsafe.Add(a, uint32(b+200))))
	kr = int64(*(*uint8)(unsafe.Add(a, uint32(b+201))))
	bF = 3
	ib = 6
	ez = base.I64_extend_i32_u(int32(uint32(ia)>>(uint(ib)%32))&aB) + aX*x + a4*z + a5*w
	eA = ez - j
	eB = aX*z + int64(uint64(base.I64_extend_i32_u(int32(uint32(ia)>>(uint(aC)%32)))|kq<<(uint(ao)%64)|kr<<(uint(L)%64))>>(uint(bF)%64)) + a4*w + eA>>(uint(e)%64)
	eC = eB - j
	a6 = ep - eq&o + eC>>(uint(e)%64)
	cX = b + 175
	ic = *(*int32)(unsafe.Add(a, uint32(cX)))
	id = b + 179
	ks = int64(*(*uint8)(unsafe.Add(a, uint32(id))))
	ie = b + 180
	kt = int64(*(*uint8)(unsafe.Add(a, uint32(ie))))
	eD = base.I64_extend_i32_u(int32(uint32(ic)>>(uint(ib)%32))&aB) + a3*A
	eE = eD - j
	eF = a0*A + int64(uint64(base.I64_extend_i32_u(int32(uint32(ic)>>(uint(aC)%32)))|ks<<(uint(ao)%64)|kt<<(uint(L)%64))>>(uint(bF)%64)) + a3*B + int64(uint64(eE)>>(uint(e)%64))
	eG = eF - j
	a7 = eB - eC&o
	eH = et - eu&17592183947264 + int64(uint64(eG)>>(uint(e)%64)) + aY*x + a6*z + a7*w
	eI = eH - j
	eJ = ev + aY*z - ew&o + a6*w + eI>>(uint(e)%64)
	eK = eJ - j
	ig = b + 191
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ku = int64(*(*uint8)(unsafe.Add(a, uint32(b+195))))
	kv = int64(*(*uint8)(unsafe.Add(a, uint32(h9))))
	eL = base.I64_extend_i32_u(int32(uint32(ih)>>(uint(cW)%32))&aB) + a0*w + a2*z + aX*B + a4*y + a5*x
	eM = eL - j
	eN = a2*w + int64(uint64(base.I64_extend_i32_u(int32(uint32(ih)>>(uint(aC)%32)))|ku<<(uint(ao)%64)|kv<<(uint(L)%64))>>(uint(bE)%64))&l + aX*y + a4*x + a5*z + eM>>(uint(e)%64)
	eO = eN - j
	a8 = ez - eA&o + eO>>(uint(e)%64)
	a9 = eN - eO&o
	eP = eD - eE&8796090925056 + aY*B + a6*y + a7*x + a8*z + a9*w
	eQ = eP - j
	eR = eF - eG&9223372036852678656 + aY*y + a6*x + a7*z + a8*w + eQ>>(uint(e)%64)
	eS = eR - j
	ii = b + 170
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = b + 174
	kw = int64(*(*uint8)(unsafe.Add(a, uint32(ik))))
	kx = int64(*(*uint8)(unsafe.Add(a, uint32(cX))))
	ky = int64(*(*uint32)(unsafe.Add(a, uint32(cV))))
	eT = a0*z + int64(uint64(ky)>>(uint(aZ)%64))&l + a2*x + a3*w + aX*A + a4*B + a5*y + es>>(uint(e)%64)
	eU = eT - j
	ba = eL - eM&o + eU>>(uint(e)%64)
	eV = base.I64_extend_i32_u(int32(uint32(ij)>>(uint(cW)%32))&aB) + a6*A + a7*B + a8*y + a9*x + ba*z
	eW = eV - j
	eX = aY*A + int64(uint64(base.I64_extend_i32_u(int32(uint32(ij)>>(uint(aC)%32)))|kw<<(uint(ao)%64)|kx<<(uint(L)%64))>>(uint(bE)%64))&l + a6*B + a7*y + a8*x + a9*z + ba*w + eW>>(uint(e)%64)
	eY = eX - j
	eZ = eT - eU&o + ey>>(uint(e)%64)
	e0 = eZ - j
	bb = e0 >> (uint(e) % 64)
	cY = b + 167
	kz = int64(*(*uint32)(unsafe.Add(a, uint32(cY))))
	cZ = b + 162
	il = *(*int32)(unsafe.Add(a, uint32(cZ)))
	im = b + 166
	kA = int64(*(*uint8)(unsafe.Add(a, uint32(im))))
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(cY))))
	e1 = a8*A + int64(uint64(base.I64_extend_i32_u(int32(uint32(il)>>(uint(aC)%32)))|kA<<(uint(ao)%64)|kB<<(uint(L)%64))>>(uint(a1)%64))&l + a9*B + ba*y
	e2 = e1 - j
	e3 = a7*A + int64(uint64(kz)>>(uint(aZ)%64))&l + a8*B + a9*y + ba*x + e2>>(uint(e)%64)
	e4 = e3 - j
	kC = int64(*(*uint16)(unsafe.Add(a, uint32(h0))))
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	e5 = ba*A + (kC | kD<<(uint(L)%64)&cD)
	e6 = e5 - j
	e7 = base.I64_extend_i32_u(int32(uint32(il)>>(uint(cT)%32))&aB) + a9*A + ba*B + e6>>(uint(e)%64)
	e8 = e7 - j
	e9 = e5 - e6&o + bb*A
	fa = bb*B + e7 - e8&o + e9>>(uint(e)%64)
	fb = bb*y + e1 - e2&o + e8>>(uint(e)%64) + fa>>(uint(e)%64)
	fc = e3 + bb*x - e4&o + fb>>(uint(e)%64)
	fd = bb*z + eV - eW&o + e4>>(uint(e)%64) + fc>>(uint(e)%64)
	fe = eX + bb*w - eY&o + fd>>(uint(e)%64)
	ff = eP - eQ&o + eY>>(uint(e)%64) + fe>>(uint(e)%64)
	fg = eR - eS&o + ff>>(uint(e)%64)
	fh = eH - eI&o + eS>>(uint(e)%64) + fg>>(uint(e)%64)
	fi = eJ - eK&o + fh>>(uint(e)%64)
	fj = ex - ey&o + eK>>(uint(e)%64) + fi>>(uint(e)%64)
	cE = fj>>(uint(e)%64) + (eZ - e0&o)
	bc = cE >> (uint(e) % 64)
	cf = bc*A + e9&l
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(cf)
	kE = int64(uint64(cf) >> (uint(ao) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+161))) = uint8(kE)
	bG = bc*B + fa&l + cf>>(uint(e)%64)
	fk = 11
	kF = int64(uint64(bG) >> (uint(fk) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+164))) = uint8(kF)
	kG = int64(uint64(bG) >> (uint(bF) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+163))) = uint8(kG)
	fl = 31
	cF = 5
	kH = int64(uint64(cf)>>(uint(L)%64))&fl | bG<<(uint(cF)%64)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(kH)
	cg = bc*y + fb&l + bG>>(uint(e)%64)
	kI = int64(uint64(cg) >> (uint(ce) % 64))
	*(*uint8)(unsafe.Add(a, uint32(im))) = uint8(kI)
	fm = 1572864
	fn = 19
	kJ = cg<<(uint(a1)%64) | int64(uint64(bG&fm)>>(uint(fn)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+165))) = uint8(kJ)
	bH = bc*x + fc&l + cg>>(uint(e)%64)
	fo = 9
	kK = int64(uint64(bH) >> (uint(fo) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+169))) = uint8(kK)
	kL = int64(uint64(bH) >> (uint(bE) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+168))) = uint8(kL)
	fp = 2080768
	fq = 14
	kM = bH<<(uint(aZ)%64) | int64(uint64(cg&fp)>>(uint(fq)%64))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(kM)
	bI = bc*z + fd&l + bH>>(uint(e)%64)
	kN = int64(uint64(bI) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+172))) = uint8(kN)
	fr = 4
	kO = int64(uint64(bI) >> (uint(fr) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+171))) = uint8(kO)
	fs = 17
	kP = bI<<(uint(fr)%64) | int64(uint64(bH&1966080)>>(uint(fs)%64))
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(kP)
	ch = bc*w + fe&l + bI>>(uint(e)%64)
	kQ = int64(uint64(ch) >> (uint(aZ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(kQ)
	kR = ch<<(uint(bE)%64) | int64(uint64(bI&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+173))) = uint8(kR)
	bJ = ff&l + ch>>(uint(e)%64)
	kS = int64(uint64(bJ) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(b+177))) = uint8(kS)
	kT = int64(uint64(bJ) >> (uint(a1) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+176))) = uint8(kT)
	kU = bJ<<(uint(ce)%64) | int64(uint64(ch&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(kU)
	ci = fg&l + bJ>>(uint(e)%64)
	kV = int64(uint64(ci) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(ie))) = uint8(kV)
	kW = int64(uint64(ci) >> (uint(cF) % 64))
	*(*uint8)(unsafe.Add(a, uint32(id))) = uint8(kW)
	cj = fh&l + ci>>(uint(e)%64)
	*(*uint8)(unsafe.Add(a, uint32(h8))) = uint8(cj)
	kX = ci<<(uint(bF)%64) | int64(uint64(bJ&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(b+178))) = uint8(kX)
	kY = int64(uint64(cj) >> (uint(ao) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+182))) = uint8(kY)
	bK = fi&l + cj>>(uint(e)%64)
	kZ = int64(uint64(bK) >> (uint(fk) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+185))) = uint8(kZ)
	k0 = int64(uint64(bK) >> (uint(bF) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+184))) = uint8(k0)
	k1 = int64(uint64(cj)>>(uint(L)%64))&fl | bK<<(uint(cF)%64)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(k1)
	ck = fj&l + bK>>(uint(e)%64)
	k2 = int64(uint64(ck) >> (uint(ce) % 64))
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(k2)
	k3 = ck<<(uint(a1)%64) | int64(uint64(bK&fm)>>(uint(fn)%64))
	*(*uint8)(unsafe.Add(a, uint32(b+186))) = uint8(k3)
	ft = ck >> (uint(e) % 64)
	cG = ft + cE&l
	k4 = int64(uint64(cG) >> (uint(fs) % 64))
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(k4)
	k5 = int64(uint64(cG) >> (uint(fo) % 64))
	*(*uint8)(unsafe.Add(a, uint32(b+190))) = uint8(k5)
	k6 = cG<<(uint(aZ)%64) | int64(uint64(ck&fp)>>(uint(fq)%64))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(k6)
	k7 = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(ft)+base.I32_wrap_i64(cE)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(b+189))) = uint8(k7)
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	mx = mw & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(mx)
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b)+319)))
	in = 63
	mz = my&in | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(mz)
	io = b + 288
	k8 = int64(*(*uint16)(unsafe.Add(a, uint32(b+309))))
	ip = b + 311
	k9 = int64(*(*uint8)(unsafe.Add(a, uint32(ip))))
	p = 16
	bd = 2031616
	N = k8 | k9<<(uint(p)%64)&bd
	iq = b + 188
	mA = *(*int32)(unsafe.Add(a, uint32(iq)))
	c0 = 7
	O = base.I64_extend_i32_u(int32(uint32(mA) >> (uint(c0) % 32)))
	ir = b + 183
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	al = 24
	la = int64(*(*uint8)(unsafe.Add(a, uint32(b+187))))
	C = 8
	lb = int64(*(*uint8)(unsafe.Add(a, uint32(iq))))
	ap = 2
	h = 2097151
	P = int64(uint64(base.I64_extend_i32_u(int32(uint32(is)>>(uint(al)%32)))|la<<(uint(C)%64)|lb<<(uint(p)%64))>>(uint(ap)%64)) & h
	it = *(*int32)(unsafe.Add(a, uint32(ip)))
	bu = 5
	am = 2097151
	Q = base.I64_extend_i32_u(int32(uint32(it)>>(uint(bu)%32)) & am)
	lc = int64(*(*uint16)(unsafe.Add(a, uint32(b+181))))
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(ir))))
	R = lc | ld<<(uint(p)%64)&bd
	iu = b + 316
	mB = *(*int32)(unsafe.Add(a, uint32(iu)))
	S = base.I64_extend_i32_u(int32(uint32(mB) >> (uint(c0) % 32)))
	le = int64(*(*uint8)(unsafe.Add(a, uint32(b+315))))
	lf = int64(*(*uint8)(unsafe.Add(a, uint32(iu))))
	T = int64(uint64(base.I64_extend_i32_u(int32(uint32(it)>>(uint(al)%32)))|le<<(uint(C)%64)|lf<<(uint(p)%64))>>(uint(ap)%64)) & h
	U = base.I64_extend_i32_u(int32(uint32(is)>>(uint(bu)%32)) & am)
	iv = b + 303
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	lg = int64(*(*uint8)(unsafe.Add(a, uint32(b+307))))
	lh = int64(*(*uint8)(unsafe.Add(a, uint32(b+308))))
	be = 3
	V = int64(uint64(base.I64_extend_i32_u(int32(uint32(iw)>>(uint(al)%32)))|lg<<(uint(C)%64)|lh<<(uint(p)%64)) >> (uint(be) % 64))
	ix = b + 175
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	li = int64(*(*uint8)(unsafe.Add(a, uint32(b+179))))
	lj = int64(*(*uint8)(unsafe.Add(a, uint32(b+180))))
	W = int64(uint64(base.I64_extend_i32_u(int32(uint32(iy)>>(uint(al)%32)))|li<<(uint(C)%64)|lj<<(uint(p)%64)) >> (uint(be) % 64))
	fu = Q*U + V*O + N*P + W*S + R*T
	f = -1048576
	fv = fu - f
	c = 21
	fw = N*O + P*Q + R*S + T*U + int64(uint64(fv)>>(uint(c)%64))
	fx = fw - f
	fy = S*U + O*Q + P*T
	fz = fy - f
	fA = 562949951324160
	bf = int64(uint64(fx)>>(uint(c)%64)) + (fy - fz&fA)
	D = 470296
	fB = O*T + P*S + int64(uint64(fz)>>(uint(c)%64))
	fC = fB - f
	bg = fB - fC&fA
	E = 666643
	g = -2097152
	bh = fw - fx&g
	F = 654183
	c1 = 6
	X = base.I64_extend_i32_u(int32(uint32(iw)>>(uint(c1)%32)) & am)
	Y = base.I64_extend_i32_u(int32(uint32(iy)>>(uint(c1)%32)) & am)
	iz = *(*int32)(unsafe.Add(a, uint32(b+298)))
	lk = int64(*(*uint8)(unsafe.Add(a, uint32(b+302))))
	ll = int64(*(*uint8)(unsafe.Add(a, uint32(iv))))
	bL = 1
	Z = int64(uint64(base.I64_extend_i32_u(int32(uint32(iz)>>(uint(al)%32)))|lk<<(uint(C)%64)|ll<<(uint(p)%64))>>(uint(bL)%64)) & h
	iA = *(*int32)(unsafe.Add(a, uint32(b+170)))
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(b+174))))
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(ix))))
	aa = int64(uint64(base.I64_extend_i32_u(int32(uint32(iA)>>(uint(al)%32)))|lm<<(uint(C)%64)|ln<<(uint(p)%64))>>(uint(bL)%64)) & h
	fD = Z*O + P*X + U*V + Q*W + N*R + aa*S + T*Y
	fE = fD - f
	fF = P*V + X*O + Q*R + N*U + S*Y + T*W + int64(uint64(fE)>>(uint(c)%64))
	fG = fF - f
	bi = fu - fv&g + int64(uint64(fG)>>(uint(c)%64))
	G = -997805
	lo = int64(*(*uint16)(unsafe.Add(a, uint32(io))))
	iB = b + 290
	lp = int64(*(*uint8)(unsafe.Add(a, uint32(iB))))
	ab = lo | lp<<(uint(p)%64)&bd
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	ac = base.I64_extend_i32_u(int32(uint32(iC)>>(uint(bu)%32)) & am)
	iD = b + 295
	lq = int64(*(*uint32)(unsafe.Add(a, uint32(iD))))
	bj = 7
	ad = int64(uint64(lq)>>(uint(bj)%64)) & h
	c2 = 4
	ae = base.I64_extend_i32_u(int32(uint32(iz)>>(uint(c2)%32)) & am)
	lr = int64(*(*uint8)(unsafe.Add(a, uint32(b+294))))
	ls = int64(*(*uint8)(unsafe.Add(a, uint32(iD))))
	af = int64(uint64(base.I64_extend_i32_u(int32(uint32(iC)>>(uint(al)%32)))|lr<<(uint(C)%64)|ls<<(uint(p)%64))>>(uint(ap)%64)) & h
	iE = b + 167
	lt = int64(*(*uint32)(unsafe.Add(a, uint32(iE))))
	ag = int64(uint64(lt)>>(uint(bj)%64)) & h
	ah = base.I64_extend_i32_u(int32(uint32(iA)>>(uint(c2)%32)) & am)
	iF = b + 162
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	lu = int64(*(*uint8)(unsafe.Add(a, uint32(b+166))))
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(iE))))
	ai = int64(uint64(base.I64_extend_i32_u(int32(uint32(iG)>>(uint(al)%32)))|lu<<(uint(C)%64)|lv<<(uint(p)%64))>>(uint(ap)%64)) & h
	lw = int64(*(*uint16)(unsafe.Add(a, uint32(b+160))))
	lx = int64(*(*uint8)(unsafe.Add(a, uint32(iF))))
	aj = lw | lx<<(uint(p)%64)&bd
	ak = base.I64_extend_i32_u(int32(uint32(iG)>>(uint(bu)%32)) & am)
	iH = b + 247
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	ly = int64(*(*uint16)(unsafe.Add(a, uint32(b+245))))
	lz = int64(*(*uint8)(unsafe.Add(a, uint32(iH))))
	fH = ly + (R*ab + W*ac + aa*ad + ae*ah + Y*af + X*ai + Z*ag + V*ak + N*aj) + lz<<(uint(p)%64)&bd
	fI = fH - f
	fJ = ab*U + R*ac + ad*Y + aa*ae + af*W + X*ag + Z*ah + V*ai + aj*Q + N*ak + base.I64_extend_i32_u(int32(uint32(iI)>>(uint(bu)%32))&am) + int64(uint64(fI)>>(uint(c)%64))
	fK = fJ - f
	iJ = b + 239
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	lA = int64(*(*uint8)(unsafe.Add(a, uint32(b+243))))
	lB = int64(*(*uint8)(unsafe.Add(a, uint32(b+244))))
	fL = base.I64_extend_i32_u(int32(uint32(iK)>>(uint(c1)%32))&am) + (Y*ab + aa*ac + ad*ag + ae*ai + af*ah + X*aj + Z*ak)
	fM = fL - f
	fN = W*ab + Y*ac + ad*ah + ae*ag + aa*af + X*ak + Z*ai + V*aj + int64(uint64(base.I64_extend_i32_u(int32(uint32(iK)>>(uint(al)%32)))|lA<<(uint(C)%64)|lB<<(uint(p)%64))>>(uint(be)%64)) + int64(uint64(fM)>>(uint(c)%64))
	fO = fN - f
	fP = bh*D + bf*E + bi*F + int64(uint64(fO)>>(uint(c)%64)) + fH - fI&g
	fQ = fP - f
	fR = bf*D + bg*E + bh*F + bi*G + fJ - fK&g + fQ>>(uint(c)%64)
	fS = fR - f
	fT = O * S
	fU = fT - f
	bk = int64(uint64(fU) >> (uint(c) % 64))
	H = -683901
	fV = P*ae + O*ad + R*X + Z*U + V*W + Q*aa + N*Y + S*ag + T*ah
	fW = fV - f
	fX = U*X + O*ae + P*Z + R*V + Q*Y + N*W + S*ah + T*aa + int64(uint64(fW)>>(uint(c)%64))
	fY = fX - f
	fZ = fD + bk*H - fE&g + int64(uint64(fY)>>(uint(c)%64))
	f0 = fZ - f
	bl = fF - fG&g + f0>>(uint(c)%64)
	lC = int64(*(*uint8)(unsafe.Add(a, uint32(b+251))))
	iL = b + 252
	lD = int64(*(*uint8)(unsafe.Add(a, uint32(iL))))
	f1 = P*ab + U*ac + W*ad + Y*ae + R*af + X*ah + Z*aa + V*ag + Q*ak + N*ai + T*aj + int64(uint64(base.I64_extend_i32_u(int32(uint32(iI)>>(uint(al)%32)))|lC<<(uint(C)%64)|lD<<(uint(p)%64))>>(uint(ap)%64))&h
	bm = fT - fU&2251799811588096 + int64(uint64(fC)>>(uint(c)%64))
	I = 136657
	f2 = f1 - f
	f3 = f1 + (bg*D + bm*E + bf*F + bh*G + bi*I + int64(uint64(fK)>>(uint(c)%64))) - f2&g
	f4 = f3 - f
	f5 = fS>>(uint(c)%64) + bl*H + f3 - f4&g
	f6 = U*ad + O*ac + R*ae + P*af + X*Y + Z*W + aa*V + Q*ag + N*ah + S*ak + T*ai
	f7 = f6 - f
	f8 = U*ae + P*ad + O*af + X*W + Z*R + Y*V + Q*ah + N*aa + S*ai + T*ag + int64(uint64(f7)>>(uint(c)%64))
	f9 = f8 - f
	ga = fV + bk*G + bm*I + bg*H - fW&g + int64(uint64(f9)>>(uint(c)%64))
	gb = ga - f
	gc = bm*H + bk*I + fX - fY&g + gb>>(uint(c)%64)
	gd = gc - f
	bn = fZ - f0&g + gd>>(uint(c)%64)
	bo = gc - gd&g
	iM = *(*int32)(unsafe.Add(a, uint32(b+234)))
	lE = int64(*(*uint8)(unsafe.Add(a, uint32(b+238))))
	lF = int64(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	ge = base.I64_extend_i32_u(int32(uint32(iM)>>(uint(c2)%32))&am) + (ab*ah + ac*ag + ad*ak + ae*aj + af*ai)
	gf = ge - f
	gg = aa*ab + ac*ah + ad*ai + ae*ak + af*ag + Z*aj + int64(uint64(base.I64_extend_i32_u(int32(uint32(iM)>>(uint(al)%32)))|lE<<(uint(C)%64)|lF<<(uint(p)%64))>>(uint(bL)%64))&h + int64(uint64(gf)>>(uint(c)%64))
	gh = gg - f
	gi = fL + bi*E - fM&g + int64(uint64(gh)>>(uint(c)%64))
	gj = gi - f
	gk = bi*D + bh*E + fN + gj>>(uint(c)%64) - fO&g
	gl = gk - f
	gm = bn*I + bl*G + bo*H + gl>>(uint(c)%64) + fP - fQ&g
	gn = gm - f
	gp = bn*H + bl*I + fR - fS&g + gn>>(uint(c)%64)
	gq = gp - f
	gr = f5 - f
	mC = *(*int32)(unsafe.Add(a, uint32(iL)))
	gs = base.I64_extend_i32_u(int32(uint32(mC)>>(uint(c0)%32))) + (O*ab + P*ac + R*ad + W*ae + U*af + X*aa + Z*Y + V*ah + Q*ai + N*ag + S*aj + T*ak) + int64(uint64(f2)>>(uint(c)%64))
	gt = gs - f
	gu = bm*F + bk*D + bg*G + f6 + bf*I + bh*H - f7&g + int64(uint64(gt)>>(uint(c)%64))
	gv = gu - f
	gw = bm*G + bk*F + bg*I + bf*H + f8 - f9&g + gv>>(uint(c)%64)
	gx = gw - f
	bp = ga - gb&g + gx>>(uint(c)%64)
	bq = gw - gx&g
	gy = gi + bl*D - gj&g + bn*F + bo*G + bp*I + bq*H
	gz = gy - f
	gA = bn*G + bl*F + bo*I + gk - gl&g + bp*H + gz>>(uint(c)%64)
	gB = gA - f
	gC = bm*D + bk*E + bg*F + bf*G + bh*I + bi*H + gs - gt&g + f4>>(uint(c)%64)
	gD = gC - f
	br = gu - gv&g + gD>>(uint(c)%64)
	iN = b + 231
	lG = int64(*(*uint32)(unsafe.Add(a, uint32(iN))))
	iO = b + 226
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	lH = int64(*(*uint8)(unsafe.Add(a, uint32(b+230))))
	lI = int64(*(*uint8)(unsafe.Add(a, uint32(iN))))
	gE = ab*ai + ac*ak + af*aj + int64(uint64(base.I64_extend_i32_u(int32(uint32(iP)>>(uint(al)%32)))|lH<<(uint(C)%64)|lI<<(uint(p)%64))>>(uint(ap)%64))&h
	gF = gE - f
	gG = ab*ag + ac*ai + ad*aj + af*ak + int64(uint64(lG)>>(uint(bj)%64))&h + int64(uint64(gF)>>(uint(c)%64))
	gH = gG - f
	gI = ge - gf&g + int64(uint64(gH)>>(uint(c)%64)) + bn*E + bo*D + br*I + bp*F + bq*G
	gJ = gI - f
	gK = bl*E + gg - gh&g + bn*D + bo*F + br*H + bp*G + bq*I + gJ>>(uint(c)%64)
	gL = gK - f
	gM = gC - gD&g + gr>>(uint(c)%64)
	gN = gM - f
	bs = gN >> (uint(c) % 64)
	lJ = int64(*(*uint16)(unsafe.Add(a, uint32(b+224))))
	lK = int64(*(*uint8)(unsafe.Add(a, uint32(iO))))
	gO = ab*aj + (lJ | lK<<(uint(p)%64)&bd)
	gP = gO - f
	gQ = base.I64_extend_i32_u(int32(uint32(iP)>>(uint(bu)%32))&am) + (ab*ak + ac*aj) + int64(uint64(gP)>>(uint(c)%64))
	gR = gQ - f
	gS = gE + int64(uint64(gR)>>(uint(c)%64)) - gF&g + br*F + bp*E + bq*D
	gT = gS - f
	gU = gG - gH&g + bo*E + br*G + bp*D + bq*F + gT>>(uint(c)%64)
	gV = gU - f
	gW = gO - gP&17592183947264 + br*E
	gX = gW - f
	gY = gQ - gR&g + br*D + bq*E + gX>>(uint(c)%64)
	gZ = gY - f
	g0 = gW - gX&g + bs*E
	g1 = gY + bs*D - gZ&g + g0>>(uint(c)%64)
	g2 = gS + bs*F - gT&g + gZ>>(uint(c)%64) + g1>>(uint(c)%64)
	g3 = gU + bs*G - gV&g + g2>>(uint(c)%64)
	g4 = gI + bs*I - gJ&g + gV>>(uint(c)%64) + g3>>(uint(c)%64)
	g5 = gK + bs*H - gL&g + g4>>(uint(c)%64)
	g6 = gy - gz&g + gL>>(uint(c)%64) + g5>>(uint(c)%64)
	g7 = gA - gB&g + g6>>(uint(c)%64)
	g8 = gm - gn&g + gB>>(uint(c)%64) + g7>>(uint(c)%64)
	g9 = gp - gq&g + g8>>(uint(c)%64)
	ha = f5 + gq>>(uint(c)%64) - gr&g + g9>>(uint(c)%64)
	cH = ha>>(uint(c)%64) + (gM - gN&g)
	bt = cH >> (uint(c) % 64)
	cl = bt*E + g0&h
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(cl)
	lL = int64(uint64(cl) >> (uint(C) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(lL)
	bM = bt*D + g1&h + cl>>(uint(c)%64)
	hb = 11
	lM = int64(uint64(bM) >> (uint(hb) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+36))) = uint8(lM)
	lN = int64(uint64(bM) >> (uint(be) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(lN)
	hc = 31
	cI = 5
	lO = int64(uint64(cl)>>(uint(p)%64))&hc | bM<<(uint(cI)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0+34))) = uint8(lO)
	cm = bt*F + g2&h + bM>>(uint(c)%64)
	cJ = 6
	lP = int64(uint64(cm) >> (uint(cJ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+38))) = uint8(lP)
	hd = 1572864
	he = 19
	lQ = cm<<(uint(ap)%64) | int64(uint64(bM&hd)>>(uint(he)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0+37))) = uint8(lQ)
	bN = bt*G + g3&h + cm>>(uint(c)%64)
	hf = 9
	lR = int64(uint64(bN) >> (uint(hf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+41))) = uint8(lR)
	lS = int64(uint64(bN) >> (uint(bL) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+40))) = uint8(lS)
	hg = 2080768
	hh = 14
	lT = bN<<(uint(bj)%64) | int64(uint64(cm&hg)>>(uint(hh)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0+39))) = uint8(lT)
	bO = bt*I + g4&h + bN>>(uint(c)%64)
	lU = int64(uint64(bO) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0+44))) = uint8(lU)
	hi = 4
	lV = int64(uint64(bO) >> (uint(hi) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+43))) = uint8(lV)
	hj = 17
	lW = bO<<(uint(hi)%64) | int64(uint64(bN&1966080)>>(uint(hj)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0+42))) = uint8(lW)
	cn = bt*H + g5&h + bO>>(uint(c)%64)
	lX = int64(uint64(cn) >> (uint(bj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+46))) = uint8(lX)
	lY = cn<<(uint(bL)%64) | int64(uint64(bO&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0+45))) = uint8(lY)
	bP = g6&h + cn>>(uint(c)%64)
	lZ = int64(uint64(bP) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(l0+49))) = uint8(lZ)
	l5 = int64(uint64(bP) >> (uint(ap) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+48))) = uint8(l5)
	l6 = bP<<(uint(cJ)%64) | int64(uint64(cn&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(l0+47))) = uint8(l6)
	co = g7&h + bP>>(uint(c)%64)
	l7 = int64(uint64(co) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(l7)
	l8 = int64(uint64(co) >> (uint(cI) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+51))) = uint8(l8)
	cp = g8&h + co>>(uint(c)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0+53))) = uint8(cp)
	l9 = co<<(uint(be)%64) | int64(uint64(bP&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(l0+50))) = uint8(l9)
	ma = int64(uint64(cp) >> (uint(C) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+54))) = uint8(ma)
	bQ = g9&h + cp>>(uint(c)%64)
	mb = int64(uint64(bQ) >> (uint(hb) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+57))) = uint8(mb)
	mc = int64(uint64(bQ) >> (uint(be) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+56))) = uint8(mc)
	md = int64(uint64(cp)>>(uint(p)%64))&hc | bQ<<(uint(cI)%64)
	*(*uint8)(unsafe.Add(a, uint32(l0+55))) = uint8(md)
	cq = ha&h + bQ>>(uint(c)%64)
	me = int64(uint64(cq) >> (uint(cJ) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+59))) = uint8(me)
	mf = cq<<(uint(ap)%64) | int64(uint64(bQ&hd)>>(uint(he)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0+58))) = uint8(mf)
	hk = cq >> (uint(c) % 64)
	cK = hk + cH&h
	mg = int64(uint64(cK) >> (uint(hj) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+in))) = uint8(mg)
	mh = int64(uint64(cK) >> (uint(hf) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0+62))) = uint8(mh)
	mi = cK<<(uint(bj)%64) | int64(uint64(cq&hg)>>(uint(hh)%64))
	*(*uint8)(unsafe.Add(a, uint32(l0+60))) = uint8(mi)
	mj = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(hk)+base.I32_wrap_i64(cH)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(l0+61))) = uint8(mj)
	mD = m.G0
	bR = mD - 16
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = io
	bv = 0
	for {
		mE = *(*int32)(unsafe.Add(a, uint32(bR)+12))
		cx = 0
		*(*uint8)(unsafe.Add(a, uint32(mE+bv))) = uint8(cx)
		mF = *(*int32)(unsafe.Add(a, uint32(bR)+12))
		*(*uint8)(unsafe.Add(a, uint32(mF+bv+1))) = uint8(cx)
		mG = *(*int32)(unsafe.Add(a, uint32(bR)+12))
		*(*uint8)(unsafe.Add(a, uint32(mG+bv+2))) = uint8(cx)
		mH = *(*int32)(unsafe.Add(a, uint32(bR)+12))
		*(*uint8)(unsafe.Add(a, uint32(mH+bv+3))) = uint8(cx)
		iQ = bv + 4
		if 64 != iQ {
			bv = iQ
			continue
		}
		break
		break
	}
	mI = m.G0
	bS = mI - 16
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = b + 224
	bw = 0
	for {
		mJ = *(*int32)(unsafe.Add(a, uint32(bS)+12))
		cy = 0
		*(*uint8)(unsafe.Add(a, uint32(mJ+bw))) = uint8(cy)
		mK = *(*int32)(unsafe.Add(a, uint32(bS)+12))
		*(*uint8)(unsafe.Add(a, uint32(mK+bw+1))) = uint8(cy)
		mL = *(*int32)(unsafe.Add(a, uint32(bS)+12))
		*(*uint8)(unsafe.Add(a, uint32(mL+bw+2))) = uint8(cy)
		mM = *(*int32)(unsafe.Add(a, uint32(bS)+12))
		*(*uint8)(unsafe.Add(a, uint32(mM+bw+3))) = uint8(cy)
		iR = bw + 4
		if 64 != iR {
			bw = iR
			continue
		}
		break
		break
	}
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l1))) = 64
	} else {
	}
	m.G0 = b + 560
	return
}
func Fn27811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, fb, h, fc, t, ax, b0, b1, b2, b3, b4, b5, b6, ay, X, b7 int32
	var az, b8, b9, ca, N, f, i, p, g, s, e, j, B, G, cb, O int32
	var aA, aB, aC, cc, cd, ce, fd, cf, cg, ch, aD, aE, ci, cj, ck, cl int32
	var Y, cm, aF, cn, Z, co, cp, aG, cq, C, fe, cr, aa, ff, fg, fh int32
	var fi, ab, cs, ct, cu, aH, fj, cv, cw, fk, cx, cy, cz, fl, fm, cA int32
	var cB, fn, P, fo, cC, cD, aI, cE, cF, cG, cH, fp, fq, fr, ac, fs int32
	var aJ, cI, cJ, cK, cL, Q, cM, cN, cO, cP, aK, cQ, cR, cS, aL, aM int32
	var cT, cU, cV, v, cW, ft, cX, cY, cZ, ad, fu, aN, c0, c1, fv, c2 int32
	var c3, c4, R, ae, c5, af, aO, c6, c7, aP, fw, c8, aQ, fx, c9, fy int32
	var aR, da, w, db, ag, dc, S, dd, aS, aT, de, ah, aU, ai, aV, df int32
	var dg, dh, di, fz, fA, aW, fB, aX, fC, dj, fD, aY, aZ, dk, dl, a0 int32
	var fE, dm, a1, dn, do, fF, dp, fG, T, dq, a2, dr, fH, aj, D, a3 int32
	var ds, a4, a5, dt, a6, du, ak, al, dv, dw, dx, a7, dy, a8, dz, dA int32
	var fI, fJ, a9, dB, dC, dD, ba, dE, bb, bc, dF, fK, dG, dH, fL, dI int32
	var fM, bd, fN, be, dJ, E, dK, fO, dL, fP, dM, dN, am, an, dO, dP int32
	var dQ, bf, dR, bg, dS, dT, fQ, fR, bh, dU, dV, dW, bi, dX, fS, b int32
	var d, dY, dZ, d0, bj, r, d1, d2, d3, fT, fU, fV, d4, d5, fW, fX int32
	var fY, bk, bl, fZ, f0, f1, f2, H, d6, I, bm, q, d7, d8, d9, f3 int32
	var f4, f5, ea, eb, f6, f7, f8, bn, bo, f9, ga, gb, gc, J, ec, bp int32
	var ao, bq, ed, ee, ap, br, bs, ef, eg, gd, bt, bu, bv, eh, ei, bw int32
	var ej, u, ek, bx, el, em, ge, gf, en, eo, ep, by, bz, eq, er, aq int32
	var gg, bA, es, bB, et, eu, bC, ev, ar, ew, bD, ex, gh, ey, gi, ez int32
	var x, gj, gk, gl, gm, bE, gn, gp, eA, eB, eC, as, bF, bG, eD, eE int32
	var gq, bH, bI, bJ, eF, eG, bK, eH, U, eI, F, gr, bL, gs, eJ, gt int32
	var K, gu, gv, bM, bN, bO, eK, bP, gw, eL, eM, at, eN, bQ, eO, gx int32
	var eP, gy, eQ, gz, bR, eR, V, eS, au, gA, eT, gB, gC, eU, y, bS int32
	var av, eV, gD, bT, eW, gE, eX, eY, gF, eZ, gG, bU, bV, L, bW, bX int32
	var e0, gH, e1, e2, gI, e3, gJ, bY, e4, e5, z, A, e6, e7, e8, c int32
	var k, n, l, o, bZ, e9, fa, aw int32
	_, _, _, _, _ = fo, fs, gd, gg, gq
	W = 0
	fb = m.G0
	h = fb - 48
	m.G0 = h
	if l0&1 != 0 {
		goto J
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = l0
	ax = fc
K:
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[107]))
	if b0 == 0 {
		goto L
	}
	b2 = b0
M:
	if l1 == 0 {
		aw = W
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b3 == 0 {
		aw = W
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b4 == 0 {
		aw = W
		goto l
	}
	b5 = int32(uint32(ax) >> 16)
	b6 = 24459585
	ay = 1
	X = int32(uint32(ax)>>(uint(ay)%32)) & 32767
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[108]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[108]))))
	*(*int32)(unsafe.Add(a, _consts[107])) = 24459552
	b8 = 2
	b9 = b7 << (uint(b8) % 32)
	ca = 0
	N = az << (uint(b8) % 32)
	f = b3
	i = b4
	p = az
	g = W
	s = b7
N:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = base.I32_extend8_s(e)
	B = s & 255
	switch B - 192 {
	case 0, 3:
		goto O
	case 1, 2, 4, 5:
		goto P
	case 6:
		goto Q
	case 7:
		goto R
	case 8:
		goto S
	default:
	case 10, 12:
		goto T
	case 11:
		goto U
	case 16:
		goto V
	case 17:
		goto W
	case 18:
		goto X
	case 24:
		goto n
	case 25:
		goto Y
	case 26:
		goto Z
	case 32:
		goto aa
	case 40:
		goto ab
	}
	bb = 1
	if j == 0 {
		goto ac
	}
	if uint32(e) < uint32(b9) {
		b = e
		d = bb
		goto b
	}
	bc = e - b9
	dF = b5 + b6 + bc + int32(uint32(bc)>>2)
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+1)))
	dG = bc << 1 & 6
	dH = fK << (uint(8-dG) % 32) & 1020
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	dI = dH | int32(uint32(fL)>>(uint(dG)%32))
	if 256 <= uint32(dH) {
		goto ad
	}
	bd = dI
ae:
	if bd != 0 {
		b = bd
		d = bb
		goto b
	}
d:
	c = 25
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = c
	fa = -1
af:
	*(*int32)(unsafe.Add(a, _consts[107])) = b2
	aw = fa
l:
	m.G0 = h + 48
	return aw
J:
	t = 0
	ax = l0
	goto K
L:
	b1 = 25709480
	*(*int32)(unsafe.Add(a, _consts[107])) = b1
	b2 = b1
	goto M
c:
	bZ = i - k
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ
	e9 = k + f
	*(*int32)(unsafe.Add(a, uint32(l1))) = e9
	if bZ != 0 {
		f = e9
		i = bZ
		p = n
		g = l
		s = o
		goto N
	}
	fa = l
	goto af
j:
	k = 3
	n = p
	l = g
	o = 210
	goto c
e:
	c = 1
	goto a
b:
	switch p - 192 {
	case 0, 3:
		bR = p
		goto o
	case 1, 2, 4, 5, 10:
		K = p
		goto p
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	default:
	case 11:
		goto aj
	case 12:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 18:
		goto an
	}
ao:
	eU = 1
ap:
	y = b
	bS = eU
	av = g
q:
	if bS == 0 {
		goto aq
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gD == 0 {
		goto e
	}
	if uint32(y) <= 255 {
		goto ar
	}
as:
	if uint32(p) <= 63 {
		goto at
	}
au:
	bS = 0
	goto q
r:
	be = e - 129
	if 125 < uint32(be) {
		goto d
	}
	dJ = 28
	if i == 1 {
		c = dJ
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if base.B2i32(B == 218)&base.B2i32(uint32(E) <= 160) != 0 {
		goto d
	}
	if E != 127 {
		goto av
	}
aw:
	if uint32((E-58)&255) < 246 {
		goto d
	}
	if B != 216 {
		goto d
	}
	if uint32(i) < 4 {
		c = dJ
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	dL = fO - 129
	if 126 < uint32(dL) {
		goto d
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	dM = fP - 48
	if 9 < uint32(dM) {
		c = 25
		goto a
	}
	dN = 10
	am = 0
	an = (be*dN+E)*1260 + dL*dN + dM - 60352
ax:
	dO = an - am
	dP = 0
	dQ = dP
	bf = 24464672
	dR = dP
ay:
	bg = 0
	dS = dQ
az:
	dT = bg + bf
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(dT+2))))
	bh = dS + base.B2i32(uint32(fQ-am) <= uint32(dO)) + base.B2i32(uint32(fR-am) <= uint32(dO))
	dU = bg + 4
	if dU != 380 {
		bg = dU
		dS = bh
		goto az
	}
	dV = dR + 1
	if dV != 126 {
		dQ = bh
		bf = bf + 380
		dR = dV
		goto ay
	}
	dW = an + 1
	bi = bh + an
	if uint32(dW) <= uint32(bi) {
		am = dW
		an = bi
		goto ax
	}
	b = bi
	d = 4
	goto b
aA:
	fN = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b = fN
	d = C
	goto b
ab:
	if 0 <= j {
		goto aB
	}
	if i == 1 {
		goto aC
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	a3 = e - 161
	if uint32(a3) <= 92 {
		goto aD
	}
aE:
	a4 = 25
	a5 = e - 129
	if 69 < uint32(a5) {
		c = a4
		goto a
	}
	if base.B2i32(a5 == 69)&base.B2i32(82 < uint32(D)) != 0 {
		c = a4
		goto a
	}
	dt = D - 65
	if uint32(dt) < 26 {
		a6 = dt
		goto s
	}
	if uint32((D-97)&255) <= 25 {
		goto aF
	}
	if 125 < uint32((D+127)&255) {
		c = a4
		goto a
	}
	a6 = D - 77
s:
	if uint32(j) < 4294967201 {
		goto aG
	}
	du = a3*84 + 5696
aH:
	ak = 44032
	al = du + a6 + 44032
aI:
	dv = al - ak
	dw = 0
	dx = dw
	a7 = 24566656
	dy = dw
aJ:
	a8 = 0
	dz = dx
aK:
	dA = a8 + a7
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(dA+2))))
	a9 = dz + base.B2i32(uint32(fI-ak) <= uint32(dv)) + base.B2i32(uint32(fJ-ak) <= uint32(dv))
	dB = a8 + 4
	if dB != 188 {
		a8 = dB
		dz = a9
		goto aK
	}
	dC = dy + 1
	if dC != 93 {
		dx = a9
		a7 = a7 + 188
		dy = dC
		goto aJ
	}
	dD = al + 1
	ba = a9 + al
	if uint32(dD) <= uint32(ba) {
		ak = dD
		al = ba
		goto aI
	}
	b = ba
	d = 2
	goto b
aa:
	if 0 <= j {
		goto aL
	}
	if i == 1 {
		goto aM
	}
	R = 25
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((ae-127)&255) < 34 {
		c = R
		goto a
	}
	c5 = ae + -64
	if 190 < uint32(c5) {
		c = R
		goto a
	}
	if 126 < uint32(ae) {
		goto aN
	}
	af = c5
aO:
	aO = e - 161
	if 89 <= uint32(aO) {
		goto aP
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(aO*314+af<<1)+uint32(_consts[109]))))
	if aO != 39 {
		aj = a2
		goto t
	}
	dr = af - 58
	if 8 < uint32(dr) {
		aj = a2
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(dr<<2)+uint32(_consts[110])))
	aj = fH | a2
t:
	if aj == 0 {
		c = R
		goto a
	}
	b = aj
	d = 2
	goto b
n:
	if j < 0 {
		goto r
	}
	b = e
	d = 1
	goto b
Y:
	if j != -128 {
		goto n
	}
	b = 8364
	d = 1
	goto b
Z:
	if 0 <= j {
		goto aQ
	}
	if uint32(j) < 4294967201 {
		goto d
	}
	goto r
X:
	v = 25
	if j < 0 {
		c = v
		goto a
	}
	if j == 27 {
		goto aR
	}
	ad = 1
	fu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	switch fu - ad {
	case 0:
		goto aS
	case 1, 2:
		goto aT
	case 3:
		goto aU
	default:
		b = e
		d = ad
		goto b
	}
V:
	if 0 <= j {
		goto aV
	}
	if i == 1 {
		goto aW
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if j == -114 {
		goto aX
	}
	aM = 25
	cT = e - 161
	if 83 < uint32(cT) {
		c = aM
		goto a
	}
	cU = aL - 161
	if 93 < uint32(cU) {
		c = aM
		goto a
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(cT*188+cU<<1)+uint32(_consts[111]))))
	if cV == 0 {
		c = aM
		goto a
	}
	b = cV
	d = 2
	goto b
W:
	cL = 1
	if 0 <= j {
		b = e
		d = cL
		goto b
	}
	if uint32((j+95)&255) <= 62 {
		goto aY
	}
	if i == 1 {
		goto aZ
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	cM = e - 129
	if 31 <= uint32(cM) {
		goto a0
	}
	cN = cM
a1:
	cO = cN << 1
	if uint32((Q+-64)&255) <= 94 {
		goto a2
	}
	cP = Q - 159
	if 93 < uint32(cP) {
		goto d
	}
	aK = cO | 1
	cQ = cP
a3:
	cR = 25
	if 83 < uint32(aK) {
		c = cR
		goto a
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aK*188+cQ<<1)+uint32(_consts[111]))))
	if cS == 0 {
		c = cR
		goto a
	}
	b = cS
	d = 2
	goto b
U:
	cH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cH != 0 {
		k = 0
		n = p
		l = g
		o = cH
		goto c
	}
	if uint32(i) < 4 {
		goto a4
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ac = fp | (fq<<16 | e<<24 | fr<<8)
	fs = base.B2i32(ac == -131072)
	if ac == -131072 {
		goto a5
	}
	aJ = 192
a6:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aJ
	cI = 4
	if ac == 65279 {
		goto a7
	}
	cJ = 0
a8:
	if ac == -131072 {
		goto a9
	}
	cK = cJ
ba:
	k = cK
	n = p
	l = g
	o = aJ
	goto c
T:
	cB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cB != 0 {
		k = 0
		n = p
		l = g
		o = cB
		goto c
	}
	if i == 1 {
		goto bb
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	P = fn | e<<8
	fo = base.B2i32(P == 65534)
	if P == 65534 {
		goto bc
	}
	cC = 196
bd:
	if P == 65534 {
		goto be
	}
	cD = 194
bf:
	if B == 204 {
		goto bg
	}
	aI = cD
bh:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aI
	cE = 2
	if P == 65279 {
		goto bi
	}
	cF = 0
bj:
	if P == 65534 {
		goto bk
	}
	cG = cF
bl:
	k = cG
	n = p
	l = g
	o = aI
	goto c
P:
	ct = 28
	if i == 1 {
		c = ct
		goto a
	}
	cu = 1
	aH = B & cu
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f+aH))))
	cv = fj << 8
	cw = aH ^ cu
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f+cw))))
	cx = cv | fk
	cy = cv & 64512
	if cy != 55296 {
		goto bm
	}
	if B&254 == 196 {
		goto d
	}
	if uint32(i) < 4 {
		c = ct
		goto a
	}
	cz = f + 2
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aH))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cz+cw))))
	cA = fl<<8 | fm - 56320
	if 1023 < uint32(cA) {
		c = 25
		goto a
	}
	b = cx<<10 + cA - 56557568
	d = 4
	goto b
u:
	cs = 25
	if 1114111 < uint32(ab) {
		c = cs
		goto a
	}
	if ab&-2048 == 55296 {
		c = cs
		goto a
	}
	b = ab
	d = 4
	goto b
O:
	if uint32(i) < 4 {
		goto bn
	}
	cr = 3
	aa = B & cr
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f+(aa^1)))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aa+f))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f+(aa^2)))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f+(aa^cr)))))
	ab = ff<<16 | fg<<24 | fh<<8 | fi
	goto u
Q:
	if uint32(i) < 4 {
		goto bo
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = fe
	goto u
R:
	if j < 0 {
		goto d
	}
	b = e
	d = 1
	goto b
S:
	if 0 <= j {
		goto bp
	}
	G = h + 36
	cb = h + 40
	if cb != 0 {
		goto bq
	}
	O = 25709952
br:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	if f == 0 {
		goto bs
	}
	if i == 0 {
		aG = -2
		goto v
	}
	if aA != 0 {
		goto bt
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aC = base.I32_extend8_s(aB)
	if 0 <= aC {
		goto bu
	}
	cc = *(*int32)(unsafe.Add(a, _consts[107]))
	if cc != 0 {
		goto bv
	}
	cd = 25709480
	*(*int32)(unsafe.Add(a, _consts[107])) = cd
	ce = cd
bw:
	fd = *(*int32)(unsafe.Add(a, uint32(ce)))
	if fd == 0 {
		goto bx
	}
	cf = aB - 194
	if 50 < uint32(cf) {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[112])))
	ch = i - 1
	if ch == 0 {
		cq = cg
		goto w
	}
	aD = f + 1
	aE = cg
	ci = ch
by:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	ck = int32(uint32(cj) >> 3)
	if 7 < uint32(ck-16|(aE>>26+ck)) {
		goto m
	}
	cl = 1
	Y = ci - cl
	cm = aE
	aF = aD + cl
	cn = cj
bz:
	Z = cn&255 - 128 | cm<<6
	if 0 <= Z {
		goto bA
	}
	if Y == 0 {
		cq = Z
		goto w
	}
	co = 1
	cp = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if cp < -64 {
		Y = Y - co
		cm = Z
		aF = aF + co
		cn = cp
		goto bz
	}
m:
	*(*int32)(unsafe.Add(a, _consts[7])) = 25
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	aG = -1
v:
	C = aG
g:
	switch C + 2 {
	case 0:
		c = 28
		goto a
	case 1:
		goto d
	default:
		goto aA
	}
bp:
	b = e
	d = 1
	goto b
bq:
	O = cb
	goto br
w:
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	C = -2
	goto g
bs:
	if aA != 0 {
		goto m
	}
	C = 0
	goto g
bt:
	aD = f
	aE = aA
	ci = i
	goto by
bu:
	if G != 0 {
		goto bB
	}
bC:
	C = base.B2i32(aC != 0)
	goto g
bB:
	*(*int32)(unsafe.Add(a, uint32(G))) = aB
	goto bC
bv:
	ce = cc
	goto bw
bx:
	if G == 0 {
		aG = 1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aC & 57343
	C = 1
	goto g
bA:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	if G != 0 {
		goto bD
	}
bE:
	C = i - Y
	goto g
bD:
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	goto bE
bo:
	c = 28
	goto a
bn:
	c = 28
	goto a
bm:
	if cy == 56320 {
		c = 25
		goto a
	}
	b = cx
	d = 2
	goto b
bb:
	c = 28
	goto a
bc:
	cC = 197
	goto bd
be:
	cD = 193
	goto bf
bg:
	aI = cC
	goto bh
bi:
	cF = cE
	goto bj
bk:
	cG = cE
	goto bl
a4:
	c = 28
	goto a
a5:
	aJ = 195
	goto a6
a7:
	cJ = cI
	goto a8
a9:
	cK = cI
	goto ba
aY:
	b = e + 65216
	d = cL
	goto b
aZ:
	c = 28
	goto a
a0:
	if e&240 != 224 {
		goto d
	}
	cN = e - 193
	goto a1
a2:
	if Q == 127 {
		goto d
	}
	aK = cO
	cQ = Q + base.I32_extend8_s(Q)>>7 + -64
	goto a3
aV:
	b = e
	d = 1
	goto b
aW:
	c = 28
	goto a
aX:
	if uint32((aL+32)&255) < 193 {
		goto d
	}
	b = aL + 65216
	d = 2
	goto b
aR:
	if uint32(i) < 3 {
		goto bF
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch cW - 36 {
	case 0, 4:
		goto bG
	default:
		c = v
		goto a
	}
bF:
	c = 28
	goto a
bG:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cW == 36 {
		goto bH
	}
	cX = 0
bI:
	cY = ft + cX
	switch cY - 66 {
	case 0:
		goto bJ
	case 1, 2, 3, 4, 5, 6:
		c = v
		goto a
	case 7:
		goto bK
	case 8:
		goto bL
	default:
	}
	switch cY - 192 {
	case 0:
		goto bM
	default:
		c = v
		goto a
	case 2:
	}
	cZ = 3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cZ
	k = cZ
	n = p
	l = g
	o = 210
	goto c
bM:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	goto j
bK:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 4
	goto j
bL:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	goto j
bJ:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	goto j
bH:
	cX = 128
	goto bI
aU:
	if uint32((j-96)&255) < 31 {
		c = v
		goto a
	}
	if uint32((j-33)&255) < 94 {
		goto bN
	}
	c4 = e
bO:
	b = c4
	d = ad
	goto b
aT:
	if i == 1 {
		goto bP
	}
	c1 = e - 33
	if 83 < uint32(c1) {
		c = v
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	c2 = fv - 33
	if 93 < uint32(c2) {
		c = v
		goto a
	}
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c1*188+c2<<1)+uint32(_consts[111]))))
	if c3 == 0 {
		c = v
		goto a
	}
	b = c3
	d = 2
	goto b
aS:
	if j == 92 {
		goto bQ
	}
	aN = e
bR:
	if aN == 126 {
		goto bS
	}
	c0 = aN
bT:
	b = c0
	d = ad
	goto b
bQ:
	aN = 165
	goto bR
bS:
	c0 = 8254
	goto bT
bP:
	c = 28
	goto a
bN:
	c4 = e + 65344
	goto bO
aQ:
	b = e
	d = 1
	goto b
aL:
	b = e
	d = 1
	goto b
aM:
	c = 28
	goto a
aN:
	af = ae - 98
	goto aO
aP:
	c6 = e - 135
	if 119 < uint32(c6) {
		c = R
		goto a
	}
	if uint32(j) < 4294967201 {
		goto bU
	}
	c7 = e - 224
bV:
	aP = af + c7*157
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aP)>>3)&536870910)+uint32(_consts[113]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[114]))))
	aQ = int32(uint32(fw)>>(uint(aP&15)%32))<<17&131072 | c8
	if aQ&196352 == 56320 {
		goto bW
	}
	if aQ == 0 {
		c = R
		goto a
	}
	b = aQ
	d = 2
	goto b
bU:
	c7 = c6
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 28
	fx = 9160702
	c9 = 24459584
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if fy != 0 {
		goto bX
	}
	aR = c9
bY:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	w = c9
	db = 117
bZ:
	if da == 0 {
		dg = w
		goto x
	}
	ag = da
	dc = db
	S = aR
	dd = w
y:
	aS = ag | 32
	if 244 < uint32((ag-59)&255) {
		ah = S
		aU = aS
		goto z
	}
	if 228 < uint32((aS-124)&255) {
		ah = S
		aU = aS
		goto z
	}
	aT = S + 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if de != 0 {
		ag = de
		S = aT
		goto y
	}
	ah = aT
	aU = 32
z:
	if aU&255 != dc {
		goto A
	}
	ai = dd + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if aV == 0 {
		dg = ai
		goto x
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if df != 0 {
		ag = aV
		dc = df
		S = ah + 1
		dd = ai
		goto y
	}
	dh = aV
	di = ai
b0:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if dh != fz {
		goto A
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if fA != 0 {
		goto b1
	}
	dj = w
b2:
	dn = dj - 24459583
b3:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c8&255 + 8388690
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 8
	do = 16
	fF = Fn27811(m, dn<<(uint(do)%32)|(X<<(uint(ay)%32)|ay), h+20, h+do, h+24, h+12)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(l4)))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	T = fG - (h + 28)
	if uint32(dp) < uint32(T) {
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T != 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(l4))) = dp - T
	*(*int32)(unsafe.Add(a, uint32(l3))) = T + dq
	k = 2
	n = p
	l = g + base.B2i32(fF != 0)
	o = 224
	goto c
bX:
	aR = fx
	goto bY
b6:
	dn = -1
	goto b3
A:
	fD = Fn27955(m, w)
	a = m.M
	aY = fD + w
	aZ = aY + 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if dk == 0 {
		goto b7
	}
	dm = aZ
	a1 = dk
b8:
	if a1 != 0 {
		w = dm
		db = a1
		goto bZ
	}
	goto b6
x:
	dh = 0
	di = dg
	goto b0
b1:
	aW = w
b9:
	fB = Fn27955(m, aW)
	a = m.M
	aX = fB + aW + 1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if fC != 0 {
		aW = aX
		goto b9
	}
	dj = aX
	goto b2
b7:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aY+2))))
	if 128 < uint32(dl) {
		goto ca
	}
	a0 = aZ + dl*-5 + 322
cb:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	dm = a0
	a1 = fE
	goto b8
ca:
	a0 = aY + 3
	goto cb
b4:
	base.MemoryCopy(m, dq, h+28, T)
	goto b5
aB:
	b = e
	d = 1
	goto b
aC:
	c = 28
	goto a
cc:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(a3*188+ds<<1)+uint32(_consts[116]))))
	if dE == 0 {
		goto d
	}
	b = dE
	d = 2
	goto b
aD:
	ds = D - 161
	if uint32(ds) < 94 {
		goto cc
	}
	goto aE
aF:
	a6 = D - 71
	goto s
aG:
	du = a5 * 178
	goto aH
ac:
	b = 0
	d = bb
	goto b
ad:
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(dI<<1)+uint32(_consts[117]))))
	bd = fM
	goto ae
cd:
	if base.I32_extend8_s(E) < 0 {
		goto ce
	}
	dX = dK
cf:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(be*380+dX<<1)+uint32(_consts[118]))))
	b = fS
	d = 2
	goto b
av:
	dK = E + -64
	if uint32(dK) < 191 {
		goto cd
	}
	goto aw
ce:
	dX = E - 65
	goto cf
f:
	e6 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e6 == 0 {
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(z)
	e8 = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = e6 - e8
	*(*int32)(unsafe.Add(a, uint32(l3))) = e7 + e8
	k = d
	n = p
	l = A
	o = s
	goto c
k:
	eU = 0
	goto ap
o:
	eR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(eR) < 4 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	eS = 3
	au = bR & eS
	gA = int32(uint32(b) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(V+au))) = uint8(gA)
	eT = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = eR - eT
	*(*int32)(unsafe.Add(a, uint32(l3))) = V + eT
	*(*uint8)(unsafe.Add(a, uint32(V+(au^eS)))) = uint8(b)
	gB = int32(uint32(b) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(V+(au^2)))) = uint8(gB)
	gC = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(V+(au^1)))) = uint8(gC)
	k = d
	n = bR
	l = g
	o = s
	goto c
aj:
	bR = 192
	goto o
p:
	gu = base.B2i32(65535 < uint32(b))
	if gu == 0 {
		goto cg
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if K&254 != 196 {
		goto ch
	}
	bN = bM
ci:
	if uint32(bN) < 2 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	eK = K & 1
	if 65535 < uint32(b) {
		goto cj
	}
	bP = b
ck:
	gw = int32(uint32(bP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bO+eK))) = uint8(gw)
	eL = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = bN - eL
	*(*int32)(unsafe.Add(a, uint32(l3))) = bO + eL
	*(*uint8)(unsafe.Add(a, uint32(bO+(eK^1)))) = uint8(bP)
	k = d
	n = K
	l = g
	o = s
	goto c
ak:
	K = 196
	goto p
an:
	if uint32(b) < 128 {
		z = b
		A = g
		goto f
	}
	if uint32(b-65377) < 63 {
		goto B
	}
	if b == 8254 {
		goto B
	}
	if b != 165 {
		goto cl
	}
B:
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(ez) < 7 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	gj = 10267
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(gj)
	if b != 8254 {
		goto cm
	}
	gl = 74
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(gl)
	bE = 126
C:
	gn = 10267
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(gn)
	*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(bE)
	gp = 66
	*(*uint8)(unsafe.Add(a, uint32(x)+6)) = uint8(gp)
	eA = 7
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + eA
	*(*int32)(unsafe.Add(a, uint32(l4))) = ez - eA
	k = d
	n = 210
	l = g
	o = s
	goto c
al:
	if uint32(b) < 128 {
		z = b
		A = g
		goto f
	}
	if uint32(b-65377) <= 62 {
		ar = b - 61760
		goto D
	}
	if b == 28711 {
		ar = 17005
		goto D
	}
	ep = 3439
	by = 6879
	bz = ep
	eq = 0
	er = ep
	aq = 28711
cn:
	if by == 1 {
		goto k
	}
	gg = base.B2i32(uint32(b) < uint32(aq))
	if uint32(b) < uint32(aq) {
		goto co
	}
	bA = by - bz
cp:
	es = int32(uint32(bA) >> 1)
	if uint32(b) < uint32(aq) {
		goto cq
	}
	bB = er
cr:
	et = es + bB
	eu = 1
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(et<<(uint(eu)%32))+uint32(_consts[119]))))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bC)>>8)*188+bC&255<<(uint(eu)%32))+uint32(_consts[111]))))
	if b != ev {
		by = bA
		bz = es
		eq = bB
		er = et
		aq = ev
		goto cn
	}
	ar = bC + 8481
D:
	ew = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(ew) < 2 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	ex = 128
	gh = ar ^ ex
	*(*uint8)(unsafe.Add(a, uint32(bD)+1)) = uint8(gh)
	ey = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = ew - ey
	gi = int32(uint32(ar)>>8) ^ ex
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(gi)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bD + ey
	k = d
	n = 208
	l = g
	o = s
	goto c
am:
	if uint32(b) < 128 {
		z = b
		A = g
		goto f
	}
	if b != 8254 {
		goto cs
	}
	z = 126
	A = g + 1
	goto f
ah:
	if uint32(b) < 128 {
		goto ao
	}
	goto k
ai:
	bj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(bj) <= 3 {
		goto ct
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q == 0 {
		goto cu
	}
	if q != 0 {
		goto cv
	}
	ec = 1
cw:
	bp = ec
cx:
	if 4 < uint32(bp) {
		goto d
	}
	ao = bp
	bq = q
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bj - ao
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + bq
	k = d
	n = 200
	l = g
	o = s
	goto c
ag:
	dY = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(dY) < 4 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = b
	d0 = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = dY - d0
	*(*int32)(unsafe.Add(a, uint32(l3))) = dZ + d0
	k = d
	n = 198
	l = g
	o = s
	goto c
ct:
	r = h + 28
	if r == 0 {
		goto cy
	}
	if r != 0 {
		goto cz
	}
	d6 = 1
cA:
	I = d6
cB:
	if uint32(bj) < uint32(I) {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if I == 0 {
		ao = I
		bq = bm
		goto E
	}
	base.MemoryCopy(m, bm, h+28, I)
	ao = I
	bq = bm
	goto E
cy:
	I = 0
	goto cB
cz:
	if uint32(b) <= 127 {
		goto cC
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[107]))
	if d1 != 0 {
		goto cD
	}
	d2 = 25709480
	*(*int32)(unsafe.Add(a, _consts[107])) = d2
	d3 = d2
cE:
	fT = *(*int32)(unsafe.Add(a, uint32(d3)))
	if fT == 0 {
		goto cF
	}
	if uint32(b) <= 2047 {
		goto cG
	}
	if base.B2i32(b&-8192 != 57344)&base.B2i32(55296 <= uint32(b)) == 0 {
		goto cH
	}
	if uint32(b-65536) <= 1048575 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 25
cJ:
	H = -1
h:
	d6 = H
	goto cA
cC:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(b)
	H = 1
	goto h
cD:
	d3 = d1
	goto cE
cF:
	if b&-128 == 57216 {
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(b)
		H = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 25
	goto cJ
cG:
	fU = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(fU)
	fV = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(fV)
	H = 2
	goto h
cH:
	d4 = 63
	d5 = 128
	fW = b&d4 | d5
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(fW)
	fX = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(fX)
	fY = int32(uint32(b)>>6)&d4 | d5
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(fY)
	H = 3
	goto h
cI:
	bk = 63
	bl = 128
	fZ = b&bk | bl
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(fZ)
	f0 = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(f0)
	f1 = int32(uint32(b)>>6)&bk | bl
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(f1)
	f2 = int32(uint32(b)>>12)&bk | bl
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(f2)
	H = 4
	goto h
cu:
	bp = 0
	goto cx
cv:
	if uint32(b) <= 127 {
		goto cK
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[107]))
	if d7 != 0 {
		goto cL
	}
	d8 = 25709480
	*(*int32)(unsafe.Add(a, _consts[107])) = d8
	d9 = d8
cM:
	f3 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if f3 == 0 {
		goto cN
	}
	if uint32(b) <= 2047 {
		goto cO
	}
	if base.B2i32(b&-8192 != 57344)&base.B2i32(55296 <= uint32(b)) == 0 {
		goto cP
	}
	if uint32(b-65536) <= 1048575 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 25
cR:
	J = -1
i:
	ec = J
	goto cw
cK:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(b)
	J = 1
	goto i
cL:
	d9 = d7
	goto cM
cN:
	if b&-128 == 57216 {
		*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(b)
		J = 1
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 25
	goto cR
cO:
	f4 = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(f4)
	f5 = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(f5)
	J = 2
	goto i
cP:
	ea = 63
	eb = 128
	f6 = b&ea | eb
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(f6)
	f7 = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(f7)
	f8 = int32(uint32(b)>>6)&ea | eb
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(f8)
	J = 3
	goto i
cQ:
	bn = 63
	bo = 128
	f9 = b&bn | bo
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(f9)
	ga = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ga)
	gb = int32(uint32(b)>>6)&bn | bo
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(gb)
	gc = int32(uint32(b)>>12)&bn | bo
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(gc)
	J = 4
	goto i
cS:
	if uint32(b-65377) <= 62 {
		goto cT
	}
	ed = 28711
	if b == ed {
		u = 17005
		goto F
	}
	ee = 3439
	ap = ed
	br = 6879
	bs = ee
	ef = ee
	eg = 0
cU:
	if br == 1 {
		u = 0
		goto F
	}
	gd = base.B2i32(uint32(b) < uint32(ap))
	if uint32(b) < uint32(ap) {
		goto cV
	}
	bt = ef
cW:
	if uint32(b) < uint32(ap) {
		goto cX
	}
	bu = br - bs
cY:
	bv = 1
	eh = int32(uint32(bu) >> (uint(bv) % 32))
	ei = bt + eh
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(ei<<(uint(bv)%32))+uint32(_consts[119]))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bw)>>8)*188+bw&255<<(uint(bv)%32))+uint32(_consts[111]))))
	if b != ej {
		ap = ej
		br = bu
		bs = eh
		ef = ei
		eg = bt
		goto cU
	}
	u = bw + 8481
F:
	if u == 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(ek) < 2 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	el = 1
	if uint32(u) < 24320 {
		goto cZ
	}
	em = 176
c0:
	ge = int32(uint32(int32(uint32(u)>>8)+el)>>(uint(el)%32)) + em
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(ge)
	if u&256 != 0 {
		goto c1
	}
	en = u + 126
c2:
	*(*uint8)(unsafe.Add(a, uint32(bx)+1)) = uint8(en)
	eo = 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = bx + eo
	*(*int32)(unsafe.Add(a, uint32(l4))) = ek - eo
	k = d
	n = 209
	l = g
	o = s
	goto c
cs:
	if b != 165 {
		goto cS
	}
	z = 92
	A = g + 1
	goto f
cT:
	z = b - 65216
	A = g
	goto f
cV:
	bt = eg
	goto cW
cX:
	bu = bs
	goto cY
cZ:
	em = 112
	goto c0
c1:
	gf = base.I32_div_u_s(u&255, int32(96))
	en = u + gf + 31
	goto c2
co:
	bA = bz
	goto cp
cq:
	bB = eq
	goto cr
cl:
	eB = 28711
	if b == eB {
		U = 17005
		goto G
	}
	eC = 3439
	as = eB
	bF = 6879
	bG = eC
	eD = eC
	eE = 0
c3:
	if bF == 1 {
		U = 0
		goto G
	}
	gq = base.B2i32(uint32(b) < uint32(as))
	if uint32(b) < uint32(as) {
		goto c4
	}
	bH = eD
c5:
	if uint32(b) < uint32(as) {
		goto c6
	}
	bI = bF - bG
c7:
	bJ = 1
	eF = int32(uint32(bI) >> (uint(bJ) % 32))
	eG = bH + eF
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(eG<<(uint(bJ)%32))+uint32(_consts[119]))))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bK)>>8)*188+bK&255<<(uint(bJ)%32))+uint32(_consts[111]))))
	if b != eH {
		as = eH
		bF = bI
		bG = eF
		eD = eG
		eE = bH
		goto c3
	}
	U = bK + 8481
G:
	if U == 0 {
		goto k
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(eI) < 8 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	gr = 10267
	*(*uint16)(unsafe.Add(a, uint32(F)+5)) = uint16(gr)
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(U)
	bL = 8
	gs = int32(uint32(U) >> (uint(bL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(F)+3)) = uint8(gs)
	eJ = 66
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(eJ)
	gt = 9243
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gt)
	*(*uint8)(unsafe.Add(a, uint32(F)+7)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(l4))) = eI - bL
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + bL
	k = d
	n = 210
	l = g
	o = s
	goto c
c8:
	gm = 73
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(gm)
	bE = b + -64
	goto C
cm:
	if b != 165 {
		goto c8
	}
	gk = 74
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(gk)
	bE = 92
	goto C
c4:
	bH = eE
	goto c5
c6:
	bI = bG
	goto c7
ch:
	if uint32(bM) < 4 {
		goto e
	}
	eM = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = bM - eM
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = at + eM
	eN = 1
	bQ = K & eN
	eO = b - 65536
	gx = int32(uint32(eO)>>18) | 216
	*(*uint8)(unsafe.Add(a, uint32(at+bQ))) = uint8(gx)
	eP = bQ ^ eN
	gy = int32(uint32(eO) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(at+eP))) = uint8(gy)
	eQ = at + 2
	gz = int32(uint32(b)>>8)&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(eQ+bQ))) = uint8(gz)
	*(*uint8)(unsafe.Add(a, uint32(eQ+eP))) = uint8(b)
	k = d
	n = K
	l = g
	o = s
	goto c
cg:
	gv = *(*int32)(unsafe.Add(a, uint32(l4)))
	bN = gv
	goto ci
cj:
	bP = 65533
	goto ck
aq:
	eV = 1
	y = 42
	bS = eV
	av = av + eV
	goto q
ar:
	if uint32(y) < uint32(N) {
		bU = y
		goto H
	}
	bT = y - N
	eW = X + b6 + bT + int32(uint32(bT)>>2)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+1)))
	eX = bT << 1 & 6
	eY = gE << (uint(8-eX) % 32) & 1020
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	eZ = eY | int32(uint32(gF)>>(uint(eX)%32))
	if uint32(eY) < 256 {
		bU = eZ
		goto H
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(eZ<<1)+uint32(_consts[117]))))
	bU = gG
H:
	if y == bU {
		z = y
		A = av
		goto f
	}
	goto as
at:
	bV = p << 2 & 252
	L = bV
	bW = ca - N + bV
	bX = ca - az<<3 + bV<<1
c9:
	if uint32(L) < uint32(N) {
		bY = L
		goto I
	}
	e0 = L + (X - N) + int32(uint32(bW)>>2)
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[120]))))
	e1 = bX & 6
	e2 = gH << (uint(8-e1) % 32) & 1020
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[121]))))
	e3 = e2 | int32(uint32(gI)>>(uint(e1)%32))
	if uint32(e2) < 256 {
		bY = e3
		goto I
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(e3<<1)+uint32(_consts[117]))))
	bY = gJ
I:
	if y == bY {
		goto da
	}
	e4 = 1
	e5 = L + e4
	if e5 != 256 {
		L = e5
		bW = bW + e4
		bX = bX + 2
		goto c9
	}
	goto au
da:
	z = L
	A = av
	goto f
}
