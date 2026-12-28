//go:build !arm64 && !amd64

package p57

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p56"
	"unsafe"
)

func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bj, df, e, bk, bl, N, bm, X, av, k, ae, bn, dg, dh, di, af int32
	var dj, dk, aw, bo, s, O, bp, ax, ay, dl, bq, ag, dm, dn, az, do int32
	var dp, dq, Y, dr, ds, dt, br, du, dv, dw, dx, dy, dz, dA, bs, dB int32
	var bt, bu, dC, Z, bv, dD, bw, dE, dF, bx, dG, dH, d, dI, B, aA int32
	var by, bz, P, bA, bB, bC, E, bD, bE, bF, bG, aa, j, bH, p, aB int32
	var v, dJ, dK, ah, dL, dM, bI, dN, dO, aC, bJ, dP, bK, dQ, bL, dR int32
	var bM, I, J, ai, l, aD, w, dS, dT, aj, dU, dV, bN, dW, dX, aE int32
	var bO, dY, bP, dZ, bQ, d0, bR, t, G, d1, d2, d3, d4, aF, bS, d5 int32
	var d6, bT, Q, bU, bV, bW, bX, bY, bZ, b0, b1, d7, d8, H, d9, b2 int32
	var b3, ea, eb, b4, b5, ab, ec, ed, o, n, q, ee, b6, ef, eg, b7 int32
	var aG, aH, aI, aJ, eh, b8, aK, ei, b9, ej, ca, ek, cb, el, aL, ak int32
	var aM, al, cc, em, cd, en, ce, eo, ep, cf, eq, aN, ac, am, an, er int32
	var ao, es, cg, et, eu, ch, ev, ew, ci, ex, ey, cj, ez, eA, ck, aO int32
	var cl, eB, eC, ad, eD, cm, eE, eF, eG, cn, eH, co, eI, eJ, eK, eL int32
	var cp, eM, eN, eO, eP, cq, cr, aP, aQ, eQ, eR, eS, cs, aR, aS, eT int32
	var eU, eV, aT, eW, ct, aU, aV, eX, aW, eY, eZ, e0, e1, aX, e2, cu int32
	var aY, aZ, e3, a0, e4, e5, e6, e7, a1, e8, cv, e9, fa, cw, a2, fb int32
	var cx, a3, a4, K, cy, a5, cz, fc, b, a6, x, fd, cA, a7, cB, fe int32
	var cC, a8, cD, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, cE int32
	var a9, fr, fs, C, ft, R, fu, cF, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, cG, fE, fF, fG, fH, fI, ba, cH, fJ, fK, fL, ap, g, cI, cJ int32
	var fM, fN, bb, cK, cL, cM, cN, cO, cP, f, F, cQ, y, fO, fP, aq int32
	var fQ, fR, cR, fS, fT, bc, cS, fU, cT, fV, cU, cV, fW, S, T, cW int32
	var z, fX, fY, ar, fZ, f0, cX, f1, f2, bd, cY, f3, cZ, f4, c0, c1 int32
	var f5, U, i, c2, A, f6, f7, as, f8, f9, c3, ga, gb, be, c4, gc int32
	var c5, gd, c6, ge, c7, L, V, r, gf, gg, u, gh, c8, gi, gj, gk int32
	var gl, gm, gn, gp, bf, gq, gr, gs, gt, c9, bg, da, gu, gv, gw, db int32
	var gx, at, dc, gy, W, bh, gz, bi, gA, dd, gB, gC, au, h, de, gD int32
	var D, c int32
	bj = 0
	df = m.G0
	e = df - 32
	m.G0 = e
	bk = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bk - 1
	if bk < 2 {
		goto Z
	}
	bl = 12
	N = l4 + bl
	bm = 8
	X = l4 + bm
	av = e | bm
	k = l0
	ae = bj
e:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bn - 118 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		s = k
		O = bn
	}
ad:
	bp = O - 121
	if 31 < uint32(bp) {
		goto I
	}
	ax = int32(1) << (uint(bp) % 32)
	if ax&86016 == 0 {
		goto ae
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bs = 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[0]))))
	bt = s + dB
	bu = s + dz<<8 + dA
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dC != 120 {
		k = bt
		ae = bs
		goto e
	}
	Z = bu
	bv = bt
af:
	dD = Fn588(m, bv, l1, l2, l3, l4, l5, l6)
	a = m.M
	if dD == 0 {
		goto ag
	}
	bw = Z + 3
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	bx = dE + (Z + dF<<8)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dG == 120 {
		Z = bx
		bv = bw
		goto af
	}
	k = bw
	ae = bs
	goto e
a:
	m.G0 = e + 32
	return c
Z:
	c = bj
	goto a
ah:
	c = 1
	goto a
ac:
	af = k
ai:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	aw = dj + (af + dk<<8)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bo == 120 {
		af = aw
		goto ai
	}
	s = aw
	O = bo
	goto ad
ab:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	k = dh + (k + di<<8)
	goto e
aa:
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	k = k + dg
	goto e
I:
	if O == 0 {
		goto aj
	}
	d = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	aA = s + 1
	if 64 < uint32((B-33)&255) {
		aa = B
		j = aA
		goto r
	}
	if 84 < uint32(B) {
		P = 85
		goto x
	}
	if 71 < uint32(B) {
		P = 72
		goto x
	}
	if 58 < uint32(B) {
		P = 59
		goto x
	}
	by = 46
	if uint32(B) < uint32(by) {
		goto ak
	}
	bz = by
al:
	P = bz
x:
	bA = B - P + 33
	bB = bA & 255
	bC = bB - 39
	if 6 < uint32(bC) {
		E = aA
		goto J
	}
	if int32(1)<<(uint(bC)%32)&71 == 0 {
		E = aA
		goto J
	}
	E = s + 3
J:
	bD = bB - 35
	if uint32(bD) <= 6 {
		goto am
	}
an:
	bE = base.B2i32(bA&255 != 43)
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bE
	bF = 29
	switch P - 46 {
	case 0:
		ai = bF
		l = E
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		aa = B
		j = E
		goto r
	case 13:
		goto ap
	case 26:
		goto aq
	case 39:
		goto ar
	default:
	}
	if P != 33 {
		aa = B
		j = E
		goto r
	}
	bH = bF
as:
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	p = E
at:
	aB = p + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if l1 == 0 {
		I = v
		J = aB
		goto i
	}
	if uint32(v) < 192 {
		I = v
		J = aB
		goto i
	}
	if v&32 == 0 {
		goto au
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ah = dK & 63
	if v&16 == 0 {
		goto av
	}
	if v&8 == 0 {
		goto aw
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	aC = 63
	bJ = dO & aC
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	bK = dP & aC
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	bL = dQ & aC
	if v&4 == 0 {
		goto ax
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	bM = 6
	I = dR&63 | (v<<30&1073741824 | ah<<24 | bL<<18 | bK<<12 | bJ<<(uint(bM)%32))
	J = p + bM
i:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	o = J
h:
	if o == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n == 29 {
		a3 = X
		a4 = e
		K = av
		cy = e | bl
		goto K
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 29 {
		a3 = av
		a4 = l4
		K = X
		cy = N
		goto K
	}
	ee = base.B2i32(n == 110)
	if n == 110 {
		goto y
	}
	if q == 110 {
		goto y
	}
	if l1 != 0 {
		goto L
	}
	if n == 111 {
		goto y
	}
	if q != 111 {
		goto L
	}
y:
	if ee == 0 {
		goto ay
	}
az:
	ef = *(*int32)(unsafe.Add(a, uint32(X)))
	aG = av
	aH = q
	aI = l5 - ef
	aJ = o
aA:
	switch aH - 6 {
	case 0:
		goto aB
	case 1:
		b9 = d
		goto M
	case 2:
		goto aC
	case 3:
		ca = d
		goto N
	case 4:
		goto aD
	case 5:
		cb = d
		goto O
	default:
	}
	switch aH - 110 {
	case 0, 1:
		goto aE
	case 2:
		goto aF
	default:
		c = d
		goto a
	}
ae:
	if ax&9 == 0 {
		goto aG
	}
	Y = 0
	dr = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if dr == Y {
		c = Y
		goto a
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	br = s - (ds | dt<<8)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	switch du - 127 {
	case 0, 1, 6:
		goto aH
	case 2, 3:
		goto aI
	case 4, 5:
		c = Y
		goto a
	case 7:
		goto aJ
	default:
	case 10, 11, 15, 16:
		goto aK
	}
P:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[0]))))
	k = s + dy
	goto e
aG:
	if ax&-1073741824 == 0 {
		goto I
	}
	ay = 0
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bq = dl - 133
	if 4 < uint32(bq) {
		c = ay
		goto a
	}
	if int32(1)<<(uint(bq)%32)&21 == 0 {
		c = ay
		goto a
	}
	ag = s + 1
aL:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	az = dm + (ag + dn<<8)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if do == 120 {
		ag = az
		goto aL
	}
	dp = Fn588(m, az+3, l1, l2, l3, l4, l5, l6)
	a = m.M
	if dp == 0 {
		c = ay
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[0]))))
	k = s + dq
	goto e
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	if dx != 0 {
		c = Y
		goto a
	}
	goto P
aI:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br)+3)))
	c = base.B2i32(ae == 0) & base.B2i32(dw != 126)
	goto a
aH:
	c = base.B2i32(ae == 0)
	goto a
aJ:
	dv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(dv-29) < 2 {
		goto P
	}
	c = Y
	goto a
ag:
	c = 0
	goto a
aj:
	dH = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	c = base.B2i32(dH != 0)
	goto a
aM:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ed
	o = bV
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab - j
	o = ab
	goto h
aN:
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b5
	ab = H + b5
	goto t
Q:
	o = b4
	goto h
aO:
	b4 = 0
	goto Q
R:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	b2 = d9 - 98
	if 11 < uint32(b2) {
		ab = H
		goto t
	}
	b3 = int32(1) << (uint(b2) % 32)
	if b3&1331 != 0 {
		goto aN
	}
	if b3&524 != 0 {
		goto aP
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = base.B2i32(ea|eb == 0)
	ab = H + 5
	goto t
aQ:
	H = j + 32
	goto R
aR:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	H = d7 + (j + d8<<8) - 1
	goto R
aS:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bS != 10 {
		goto aT
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bT = 2
	Q = d6 << (uint(bT) % 32)
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bU
	bV = j + bT
	if bU == -1 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bW
	if bW == -1 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bX
	if bX == -1 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bY
	if bY == -1 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bZ
	if bZ == -1 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b0
	if b0 != -1 {
		goto aM
	}
l:
	if aa == 16 {
		goto aU
	}
	b1 = 31
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	o = bV
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	aD = l + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if l1 == 0 {
		t = w
		G = aD
		goto j
	}
	if uint32(w) < 192 {
		t = w
		G = aD
		goto j
	}
	if w&32 == 0 {
		goto aW
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aj = dT & 63
	if w&16 == 0 {
		goto aX
	}
	if w&8 == 0 {
		goto aY
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	aE = 63
	bO = dX & aE
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	bP = dY & aE
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	bQ = dZ & aE
	if w&4 == 0 {
		goto aZ
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	bR = 6
	t = d0&63 | (w<<30&1073741824 | aj<<24 | bQ<<18 | bP<<12 | bO<<(uint(bR)%32))
	G = l + bR
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	if 128 <= uint32(t) {
		goto a0
	}
a1:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(dI+t))))
	aF = d1
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF
	if aF == t {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	o = G
	goto h
a4:
	ai = 29
	l = j
	goto s
ap:
	bH = 31
	goto as
r:
	switch aa - 6 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		b4 = j
		goto Q
	default:
		goto aO
	case 9, 10:
		goto aS
	case 23, 25:
		p = j
		goto at
	case 24:
		goto a4
	case 26:
		ai = 31
		l = j
		goto s
	case 104, 105:
		goto aQ
	case 106:
		goto aR
	}
ak:
	bz = 33
	goto al
am:
	if int32(1)<<(uint(bD)%32)&67 != 0 {
		bE = 0
		goto ao
	}
	goto an
ar:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	aa = bG
	j = E + 1
	goto r
aq:
	ai = 31
	l = E
	goto s
au:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	I = v<<6&1984 | dJ&63
	J = p + 2
	goto i
av:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	I = dL&63 | (v<<12&61440 | ah<<6)
	J = p + 3
	goto i
aw:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	bI = 63
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	I = dM&bI | (v<<18&1835008 | ah<<12 | dN&bI<<6)
	J = p + 4
	goto i
ax:
	I = v<<24&50331648 | ah<<18 | bL<<12 | bK<<6 | bJ
	J = p + 5
	goto i
aW:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	t = w<<6&1984 | dS&63
	G = l + 2
	goto j
aX:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	t = dU&63 | (w<<12&61440 | aj<<6)
	G = l + 3
	goto j
aY:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	bN = 63
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	t = dV&bN | (w<<18&1835008 | aj<<12 | dW&bN<<6)
	G = l + 4
	goto j
aZ:
	t = w<<24&50331648 | aj<<18 | bQ<<12 | bP<<6 | bO
	G = l + 5
	goto j
S:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(t)>>6)&33554430)+uint32(_consts[8]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2<<8+9812320+t&127<<1))))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3*12)+uint32(_consts[9])))
	aF = d4 + t
	goto a2
a0:
	if l1|l2 != 0 {
		goto S
	}
	if 255 < uint32(t) {
		goto S
	}
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	o = G
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bS
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d5
	o = j + 2
	goto h
aU:
	b1 = 29
	goto aV
aP:
	ab = H + 1
	goto t
u:
	goto ah
g:
	if D == 3 {
		k = o
		goto e
	}
	goto u
K:
	if e == a4 {
		goto a5
	}
	a5 = l5
a6:
	cz = K + 4
	fc = *(*int32)(unsafe.Add(a, uint32(a3)))
	b = fc
	a6 = a3
a7:
	x = *(*int32)(unsafe.Add(a, uint32(a4)))
	switch x - 6 {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	default:
		c = d
		goto a
	case 9, 10:
		goto be
	case 11, 15:
		goto bf
	case 12:
		goto bg
	case 13:
		goto bh
	case 14:
		goto bi
	case 17, 19:
		goto bj
	case 18:
		goto b
	case 23:
		goto bk
	case 25:
		goto bl
	case 104:
		goto bm
	case 105:
		goto bn
	case 106:
		goto bo
	}
L:
	if uint32(n-15) <= 1 {
		goto bp
	}
	if 16 < uint32(n-6) {
		c = d
		goto a
	}
	if 20 < uint32(q-6) {
		c = d
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(n*21+q)+uint32(_consts[10]))))
	if e9 == 0 {
		c = d
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fa != 0 {
		goto bq
	}
	cw = 1
br:
	D = cw
	goto g
bs:
	eg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l4 == e {
		goto bt
	}
	b7 = l5
bu:
	aG = X
	aH = n
	aI = o - eg
	aJ = b7
	goto aA
ay:
	b6 = 0
	if base.B2i32(l1 == b6)&base.B2i32(n == 111) == b6 {
		goto bs
	}
	goto az
bt:
	b7 = o
	goto bu
T:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ez != 0 {
		k = o
		goto e
	}
	goto u
z:
	ac = 0
	am = ac
bv:
	an = am + aN
	er = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = am + aI
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if er&es != 0 {
		c = ac
		goto a
	}
	cg = 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(an+cg))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ao+cg))))
	if et&eu != 0 {
		c = ac
		goto a
	}
	ch = 2
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(an+ch))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ch))))
	if ev&ew != 0 {
		c = ac
		goto a
	}
	ci = 3
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(an+ci))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ci))))
	if ex&ey != 0 {
		c = ac
		goto a
	}
	cj = am + 4
	if cj != 32 {
		am = cj
		goto bv
	}
	goto T
aE:
	eq = *(*int32)(unsafe.Add(a, uint32(aG)))
	aN = aJ - eq
	goto z
A:
	if aL == 0 {
		aN = ak
		goto z
	}
	aM = 0
	al = aM
bw:
	cc = al + aI
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	cd = al + ak
	en = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if em&(en^-1) != 0 {
		c = aM
		goto a
	}
	ce = 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cc+ce))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(cd+ce))))
	if eo&(ep^-1) != 0 {
		c = aM
		goto a
	}
	cf = al + 2
	if cf != 32 {
		al = cf
		goto bw
	}
	goto T
O:
	el = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aL = cb
	ak = el + 160
	goto A
aD:
	cb = 1
	goto O
N:
	ek = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aL = ca
	ak = ek
	goto A
aC:
	ca = 1
	goto N
M:
	ej = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aL = b9
	ak = ej - -64
	goto A
aB:
	b9 = 1
	goto M
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	b8 = aJ - eh
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
	if aK&4 != 0 {
		c = d
		goto a
	}
	if aK&2 != 0 {
		aN = b8 + 3
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ei != 0 {
		k = o
		goto e
	}
	c = (aK ^ -1) & 1
	goto a
B:
	if a2 != cl {
		c = d
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fb != 0 {
		goto bx
	}
	cx = 1
by:
	D = cx
	goto g
bp:
	if q == 24 {
		goto bz
	}
	if 1 < uint32(q-15) {
		c = d
		goto a
	}
	ck = 16
	aO = base.B2i32(q == ck)
	cl = base.B2i32(n == ck)
	eB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(eB+eC*14)+uint32(_consts[11]))))
	switch ad - 1 {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2:
		goto bC
	case 3:
		goto bD
	case 4:
		goto bE
	case 5, 6, 7:
		goto bF
	case 8, 9, 10:
		goto bG
	case 11, 12, 13:
		goto bH
	case 14, 15, 16:
		goto bI
	default:
		c = d
		goto a
	}
bz:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eA != 0 {
		k = o
		goto e
	}
	goto u
bI:
	if n != 16 {
		c = d
		goto a
	}
	aY = 0
	aZ = ad<<2 + 9756786
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ-60))))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3*30+a0)+uint32(_consts[12]))))
	if e4 == aY {
		a1 = aY
		goto C
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ-59))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5*30+a0)+uint32(_consts[12]))))
	if e6 == 0 {
		a1 = aY
		goto C
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ-57))))
	if a0 != e7 {
		a1 = 1
		goto C
	}
	c = d
	goto a
bH:
	if q != 16 {
		c = d
		goto a
	}
	aU = 0
	aV = ad<<2 + 9756786
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aV-48))))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX*30+aW)+uint32(_consts[12]))))
	if eY == aU {
		aX = aU
		goto D
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV-47))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ*30+aW)+uint32(_consts[12]))))
	if e0 == 0 {
		aX = aU
		goto D
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV-45))))
	if aW != e1 {
		aX = 1
		goto D
	}
	c = d
	goto a
bG:
	if n != 16 {
		c = d
		goto a
	}
	cs = 0
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = ad<<2 + 9756786
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aS-36))))
	if aR == eT {
		aT = cs
		goto E
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aS-35))))
	if aR == eU {
		aT = cs
		goto E
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aS-34))))
	if aR != eV {
		aT = 1
		goto E
	}
	c = d
	goto a
bF:
	if q != 16 {
		c = d
		goto a
	}
	cr = 0
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = ad<<2 + 9756786
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ-24))))
	if aP == eQ {
		a2 = cr
		goto B
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ-23))))
	if aP == eR {
		a2 = cr
		goto B
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ-22))))
	if aP != eS {
		a2 = 1
		goto B
	}
	c = d
	goto a
bE:
	if n != 16 {
		c = d
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(N)))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eM+eN*30)+uint32(_consts[12]))))
	if eO != base.B2i32(n == q) {
		c = d
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eP != 0 {
		goto bJ
	}
	cq = 1
bK:
	D = cq
	goto g
bD:
	if q != 16 {
		c = d
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eI+eJ*30)+uint32(_consts[12]))))
	if eK != base.B2i32(n == q) {
		c = d
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eL != 0 {
		goto bL
	}
	cp = 1
bM:
	D = cp
	goto g
bC:
	if n == q {
		c = d
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eH != 0 {
		goto bN
	}
	co = 1
bO:
	D = co
	goto g
bB:
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.B2i32(n == q)^base.B2i32(eE == eF) == 0 {
		c = d
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eG != 0 {
		goto bP
	}
	cn = 1
bQ:
	D = cn
	goto g
bA:
	if n != 16 {
		c = d
		goto a
	}
	if aO == 0 {
		c = d
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eD != 0 {
		goto bR
	}
	cm = 1
bS:
	D = cm
	goto g
bR:
	cm = 3
	goto bS
bP:
	cn = 3
	goto bQ
bN:
	co = 3
	goto bO
bL:
	cp = 3
	goto bM
bJ:
	cq = 3
	goto bK
E:
	if aT != aO {
		c = d
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eW != 0 {
		goto bT
	}
	ct = 1
bU:
	D = ct
	goto g
bT:
	ct = 3
	goto bU
D:
	if aX != cl {
		c = d
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if e2 != 0 {
		goto bV
	}
	cu = 1
bW:
	D = cu
	goto g
bV:
	cu = 3
	goto bW
C:
	if a1 != aO {
		c = d
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if e8 != 0 {
		goto bX
	}
	cv = 1
bY:
	D = cv
	goto g
bX:
	cv = 3
	goto bY
bq:
	cw = 3
	goto br
bx:
	cx = 3
	goto by
a5:
	a5 = o
	goto a6
bZ:
	gD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gD != 0 {
		k = o
		goto e
	}
	goto u
b:
	de = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if de != -1 {
		b = de
		a6 = a6 + 4
		goto a7
	}
	goto bZ
bo:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	ap = a5 - fL + 2
	g = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cI = g & 1
	if 255 < uint32(b) {
		goto F
	}
	cJ = g & 2
	if g&4 == 0 {
		goto b0
	}
	if cJ == 0 {
		goto F
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(b)>>3))+1)))
	if int32(uint32(fN)>>(uint(b&7)%32))&1 == 0 {
		goto F
	}
	au = (g ^ -1) & 1
G:
	h = au
d:
	if h != 0 {
		c = d
		goto a
	}
	goto b
U:
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(a5-fJ+int32(uint32(b)>>3)))))
	if int32(uint32(fK)>>(uint(b&7)%32))&1 == 0 {
		goto b
	}
	c = d
	goto a
bm:
	if 255 < uint32(b) {
		goto b
	}
	goto U
bn:
	if uint32(b) <= 255 {
		goto U
	}
	c = d
	goto a
be:
	cE = base.I32_div_s(b, int32(128))
	a9 = 1
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(cE<<(uint(a9)%32))+uint32(_consts[8]))))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(fr<<8+9812320+(b-cE<<7)<<(uint(a9)%32)))))
	C = fs * 12
	ft = base.B2i32(x == 15)
	R = *(*int32)(unsafe.Add(a, uint32(cy)))
	fu = *(*int32)(unsafe.Add(a, uint32(K)))
	switch fu - a9 {
	case 0:
		goto b1
	case 1:
		goto b2
	case 2:
		goto b3
	case 3:
		goto b4
	case 4:
		goto b5
	case 5:
		goto b6
	case 6, 7:
		goto b7
	case 8:
		goto b8
	case 9:
		goto b9
	default:
		c = d
		goto a
	}
bj:
	if uint32(b-10) < 4 {
		c = d
		goto a
	}
	if uint32(b-8232) < 2 {
		c = d
		goto a
	}
	if b != 133 {
		goto b
	}
	c = d
	goto a
bi:
	if uint32(b-10) < 4 {
		goto b
	}
	if uint32(b-8232) < 2 {
		goto b
	}
	if b == 133 {
		goto b
	}
	c = d
	goto a
bf:
	if uint32(b-10) < 4 {
		c = d
		goto a
	}
	if uint32(b-8232) < 2 {
		c = d
		goto a
	}
	if b != 133 {
		goto b
	}
	c = d
	goto a
bg:
	if b <= 6157 {
		goto ca
	}
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 47, 95:
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		c = d
		goto a
	default:
	}
	if b == 6158 {
		goto b
	}
	if b == 12288 {
		goto b
	}
	c = d
	goto a
bh:
	if b <= 6157 {
		goto cb
	}
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 47, 95:
		c = d
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if b == 6158 {
		c = d
		goto a
	}
	if b != 12288 {
		goto b
	}
	c = d
	goto a
bc:
	if 255 < uint32(b) {
		c = d
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp+b))))
	if fq&16 != 0 {
		goto b
	}
	c = d
	goto a
bd:
	if 254 < uint32(b) {
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+b))))
	if fo&16 == 0 {
		goto b
	}
	c = d
	goto a
ba:
	if 255 < uint32(b) {
		c = d
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+b))))
	if fm&1 != 0 {
		goto b
	}
	c = d
	goto a
bb:
	if 255 < uint32(b) {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj+b))))
	if fk&1 == 0 {
		goto b
	}
	c = d
	goto a
a8:
	if 255 < uint32(b) {
		c = d
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh+b))))
	if fi&8 != 0 {
		goto b
	}
	c = d
	goto a
a9:
	if 255 < uint32(b) {
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+b))))
	if fg&8 == 0 {
		goto b
	}
	c = d
	goto a
bl:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	cC = fe
	a8 = cz
cc:
	if b != cC {
		goto cd
	}
	if b != -1 {
		goto b
	}
	c = d
	goto a
bk:
	fd = *(*int32)(unsafe.Add(a, uint32(K)))
	cA = fd
	a7 = cz
ce:
	if b == cA {
		c = d
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cB != -1 {
		cA = cB
		a7 = a7 + 4
		goto ce
	}
	goto b
cd:
	cD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cD != -1 {
		cC = cD
		a8 = a8 + 4
		goto cc
	}
	c = d
	goto a
cb:
	if b <= 159 {
		goto cf
	}
	if b == 160 {
		c = d
		goto a
	}
	if b != 5760 {
		goto b
	}
	c = d
	goto a
cf:
	if b == 9 {
		c = d
		goto a
	}
	if b != 32 {
		goto b
	}
	c = d
	goto a
ca:
	if b <= 159 {
		goto cg
	}
	if b == 160 {
		goto b
	}
	if b == 5760 {
		goto b
	}
	c = d
	goto a
cg:
	if b == 9 {
		goto b
	}
	if b == 32 {
		goto b
	}
	c = d
	goto a
f:
	if x == 15 {
		goto b
	}
	c = d
	goto a
b9:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[13]))))
	ba = fI<<2 + 9774896
ch:
	cH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(b) < uint32(cH) {
		goto ci
	}
	if b != cH {
		ba = ba + 4
		goto ch
	}
	goto f
b8:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))))
	fH = *(*int32)(unsafe.Add(a, uint32(fG<<2)+uint32(_consts[15])))
	switch fH - 1 {
	case 0, 2:
		goto f
	default:
	}
	if base.B2i32(x == 15)^base.B2i32(b != 95) != 0 {
		goto b
	}
	c = d
	goto a
b7:
	if b <= 6157 {
		goto cj
	}
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		goto f
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto v
	default:
	}
	if b == 6158 {
		goto f
	}
	if b == 12288 {
		goto f
	}
v:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))))
	fF = *(*int32)(unsafe.Add(a, uint32(fE<<2)+uint32(_consts[15])))
	if base.B2i32(x == 15)^base.B2i32(fF != 6) != 0 {
		goto b
	}
	c = d
	goto a
b6:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))))
	fD = *(*int32)(unsafe.Add(a, uint32(fC<<2)+uint32(_consts[15])))
	if base.B2i32(x == 15)^base.B2i32(fD&-3 != 1) != 0 {
		goto b
	}
	c = d
	goto a
b5:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))))
	if R == fz {
		goto f
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(C)+uint32(_consts[17]))))
	fB = *(*int32)(unsafe.Add(a, uint32(fA&1023<<2+9775632+int32(uint32(R)>>3)&536870908)))
	if (int32(uint32(fB)>>(uint(R)%32))^base.B2i32(x == 15)^-1)&1 != 0 {
		goto b
	}
	c = d
	goto a
b4:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[16]))))
	if base.B2i32(x == 15)^base.B2i32(R != fy) != 0 {
		goto b
	}
	c = d
	goto a
b3:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))))
	if base.B2i32(x == 15)^base.B2i32(R != fx) != 0 {
		goto b
	}
	c = d
	goto a
b2:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))))
	fw = *(*int32)(unsafe.Add(a, uint32(fv<<2)+uint32(_consts[15])))
	if base.B2i32(x == 15)^base.B2i32(R != fw) != 0 {
		goto b
	}
	c = d
	goto a
b1:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[14]))))
	switch cF - 5 {
	case 0, 4:
		goto f
	default:
	}
	if base.B2i32(x == 15)^base.B2i32(cF != 8) != 0 {
		goto b
	}
	c = d
	goto a
cj:
	if b <= 132 {
		goto ck
	}
	if b == 133 {
		goto f
	}
	if b == 160 {
		goto f
	}
	if b != 5760 {
		goto v
	}
	goto f
ck:
	cG = b - 9
	if 23 < uint32(cG) {
		goto v
	}
	if int32(1)<<(uint(cG)%32)&8388639 == 0 {
		goto v
	}
	goto f
ci:
	if ft == 0 {
		goto b
	}
	c = d
	goto a
F:
	bb = -6
	cK = -10
	cL = base.B2i32(uint32(b-8298) < 4294967292)
	cM = base.I32_div_s(b, int32(128))
	cN = 1
	if g&2 != 0 {
		goto cl
	}
	cO = cN
cm:
	cP = b - 9
	f = ap + cO
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch F {
	case 0:
		au = cI
		goto G
	case 1:
		goto cn
	case 2:
		goto co
	default:
	}
	r = base.B2i32(F == 3)
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<(uint(cN)%32))+uint32(_consts[8]))))
	gg = int32(*(*uint16)(unsafe.Add(a, uint32((b-cM<<7)<<1+9812320+gf<<8))))
	u = gg * 12
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	switch gh {
	case 0:
		goto cp
	case 1:
		goto cq
	case 2:
		goto cr
	case 3:
		goto cs
	case 4:
		goto ct
	case 5:
		goto cu
	case 6:
		goto cv
	case 7, 8:
		goto cw
	case 9:
		goto cx
	default:
		au = 0
		goto G
	case 11:
		goto cy
	case 12:
		goto cz
	case 13:
		goto cA
	case 14:
		goto cB
	case 15:
		goto cC
	case 16:
		goto cD
	case 17:
		goto cE
	}
b0:
	if cJ == 0 {
		au = cI
		goto G
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(b)>>3))+1)))
	h = int32(uint32(fM)>>(uint(b&7)%32)) & 1
	goto d
cl:
	cO = 33
	goto cm
cF:
	h = (g ^ -1) & 1
	goto d
co:
	cW = f + 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(z) < 192 {
		U = z
		i = cW
		goto m
	}
	if z&32 == 0 {
		goto cG
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	ar = fY & 63
	if z&16 == 0 {
		goto cH
	}
	if z&8 == 0 {
		goto cI
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	bd = 63
	cY = f2 & bd
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cZ = f3 & bd
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	c0 = f4 & bd
	if z&4 == 0 {
		goto cJ
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	U = f5&63 | (z<<30&1073741824 | ar<<24 | c0<<18 | cZ<<12 | cY<<6)
	i = f + 7
m:
	c2 = i + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(A) < 192 {
		L = c2
		V = A
		goto n
	}
	if A&32 == 0 {
		goto cK
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	as = f7 & 63
	if A&16 == 0 {
		goto cL
	}
	if A&8 == 0 {
		goto cM
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	be = 63
	c4 = gb & be
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	c5 = gc & be
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	c6 = gd & be
	if A&4 == 0 {
		goto cN
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	c7 = 6
	L = i + c7
	V = ge&63 | (A<<30&1073741824 | as<<24 | c6<<18 | c5<<12 | c4<<(uint(c7)%32))
n:
	if uint32(b) < uint32(U) {
		f = L
		goto w
	}
	if uint32(V) < uint32(b) {
		f = L
		goto w
	}
	h = (g ^ -1) & 1
	goto d
cn:
	cQ = f + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32(y) < 192 {
		S = y
		T = cQ
		goto o
	}
	if y&32 == 0 {
		goto cO
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	aq = fP & 63
	if y&16 == 0 {
		goto cP
	}
	if y&8 == 0 {
		goto cQ
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	bc = 63
	cS = fT & bc
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cT = fU & bc
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	cU = fV & bc
	if y&4 == 0 {
		goto cR
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	S = fW&63 | (y<<30&1073741824 | aq<<24 | cU<<18 | cT<<12 | cS<<6)
	T = f + 7
o:
	if b != S {
		f = T
		goto w
	}
	h = (g ^ -1) & 1
	goto d
cO:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	S = y<<6&1984 | fO&63
	T = f + 3
	goto o
cP:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	S = fQ&63 | (y<<12&61440 | aq<<6)
	T = f + 4
	goto o
cQ:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cR = 63
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	S = fR&cR | (y<<18&1835008 | aq<<12 | fS&cR<<6)
	T = f + 5
	goto o
cR:
	cV = 6
	S = y<<24&50331648 | aq<<18 | cU<<12 | cT<<(uint(cV)%32) | cS
	T = f + cV
	goto o
cG:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	U = z<<6&1984 | fX&63
	i = f + 3
	goto m
cH:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	U = fZ&63 | (z<<12&61440 | ar<<6)
	i = f + 4
	goto m
cI:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	cX = 63
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	U = f0&cX | (z<<18&1835008 | ar<<12 | f1&cX<<6)
	i = f + 5
	goto m
cJ:
	c1 = 6
	U = z<<24&50331648 | ar<<18 | c0<<12 | cZ<<(uint(c1)%32) | cY
	i = f + c1
	goto m
cK:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	L = i + 2
	V = A<<6&1984 | f6&63
	goto n
cL:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	L = i + 3
	V = f8&63 | (A<<12&61440 | as<<6)
	goto n
cM:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	c3 = 63
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	L = i + 4
	V = f9&c3 | (A<<18&1835008 | as<<12 | ga&c3<<6)
	goto n
cN:
	L = i + 5
	V = A<<24&50331648 | as<<18 | c6<<12 | c5<<6 | c4
	goto n
V:
	goto cF
c:
	f = f + 3
	goto w
p:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	gC = *(*int32)(unsafe.Add(a, uint32(gB<<2)+uint32(_consts[15])))
	if r == base.B2i32(gC != 6) {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cS:
	if r^base.B2i32(c8 != 8) != 0 {
		goto V
	}
	goto c
cE:
	if r == base.B2i32(uint32(b-65319) < uint32(bb))&base.B2i32(uint32(b-65351) < uint32(bb))&(base.B2i32(uint32(b-58) < uint32(cK))&base.B2i32(uint32(b&-33-71) < uint32(bb))&base.B2i32(uint32(b-65306) < uint32(cK))) {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cD:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	dd = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[15])))
	if base.B2i32(dd != 4)&(base.B2i32(127 < uint32(b))|base.B2i32(dd != 5)) == r {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cC:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	if 253 < uint32((bh-29)&255) {
		bi = 0
		goto W
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[15])))
	if gz != 0 {
		bi = 1
		goto W
	}
	bi = base.B2i32(bh == 1) & (cL & base.B2i32(b != 1564))
W:
	if bi != r {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cB:
	at = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	gy = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[15])))
	switch gy {
	case 0:
		goto cT
	default:
	case 6:
		W = at
		goto q
	}
	W = 1
q:
	if W != r {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cA:
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw&4095<<2+9776400+int32(uint32(db)>>3)&28)))
	if (r^int32(uint32(gx)>>(uint(db)%32)))&1 != 0 {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cz:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))))
	if r == base.B2i32(gu != int32(uint32(gv)>>11)) {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cy:
	if base.B2i32(159 < uint32(b)) == 0 {
		goto cU
	}
	if r == base.B2i32(b&-2048 == 55296) {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cx:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	da = *(*int32)(unsafe.Add(a, uint32(bg<<2)+uint32(_consts[15])))
	if da == 1 {
		goto H
	}
	if bg == 12 {
		goto H
	}
	if da == 3 {
		goto H
	}
	if r^base.B2i32(bg != 16) != 0 {
		goto X
	}
	goto c
cw:
	if base.B2i32(6157 < b) == 0 {
		goto cV
	}
	switch b + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		goto k
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto p
	default:
	}
	if b == 12288 {
		goto k
	}
	if b != 6158 {
		goto p
	}
k:
	if F != 3 {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cv:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	c9 = *(*int32)(unsafe.Add(a, uint32(gt<<2)+uint32(_consts[15])))
	if c9 != 1 {
		goto cW
	}
	if F != 3 {
		goto c
	}
cX:
	h = (g ^ -1) & 1
	goto d
cu:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))))
	if bf != gq {
		goto cY
	}
	if F != 3 {
		goto c
	}
cZ:
	h = (g ^ -1) & 1
	goto d
ct:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))))
	if r == base.B2i32(gn != gp) {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cs:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	if r == base.B2i32(gl != gm) {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cr:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	gj = *(*int32)(unsafe.Add(a, uint32(gi<<2)+uint32(_consts[15])))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if r == base.B2i32(gj != gk) {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
cq:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))))
	switch c8 - 5 {
	case 0, 4:
		goto c0
	default:
		goto cS
	}
cp:
	if F != 3 {
		goto c
	}
	h = (g ^ -1) & 1
	goto d
c0:
	if F != 3 {
		goto c
	}
	goto V
cY:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))))
	gs = *(*int32)(unsafe.Add(a, uint32(gr&1023<<2+9775632+int32(uint32(bf)>>3)&28)))
	if (r^int32(uint32(gs)>>(uint(bf)%32)))&1 == 0 {
		goto cZ
	}
	goto c
cW:
	if r^base.B2i32(c9 != 3) != 0 {
		goto cX
	}
	goto c
cV:
	if base.B2i32(132 < b) == 0 {
		goto c1
	}
	if b == 133 {
		goto k
	}
	if b == 160 {
		goto k
	}
	if base.B2i32(b == 5760) == 0 {
		goto p
	}
	goto k
c1:
	if 23 < uint32(cP) {
		goto p
	}
	if int32(1)<<(uint(cP)%32)&8388639 != 0 {
		goto k
	}
	goto p
X:
	h = (g ^ -1) & 1
	goto d
H:
	if F != 3 {
		goto c
	}
	goto X
cU:
	if b == 36 {
		goto Y
	}
	if b == 64 {
		goto Y
	}
	if r^base.B2i32(b != 96) == 0 {
		goto c
	}
c2:
	h = (g ^ -1) & 1
	goto d
Y:
	if F != 3 {
		goto c
	}
	goto c2
cT:
	if dc&255 != 1 {
		W = at
		goto q
	}
	if b == 1564 {
		W = at
		goto q
	}
	if b == 6158 {
		W = at
		goto q
	}
	W = cL
	goto q
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, aR, b, L, ao, T, C, U, V, p, u, W, D, X, Y, ap int32
	var Z, aS, aT, aU, aV, aq, ar, as, at, aa, au, av, N, aW, q, v int32
	var s, w, t, aw, x, ax, aX, y, n, A, aY, aZ, a0, ay, ab, ac int32
	var a1, a2, a3, z, O, E, a4, a5, a6, P, az, F, ad, a7, G, a8 int32
	var a9, ba, bb, bc, bd, H, be, I, bf, aA, bg, Q, aB, bh, bi, aC int32
	var aD, d, c, e, f, g, h, J, i, K, R, ae, aE, bj, af, bk int32
	var bl, bm, S, bn, bo, ag, bp, bq, aF, ah, ai, br, bs, bt, bu, bv int32
	var aG, bw, j, k, bx, l, aH, by, bz, o, aj, bA, aI, bB, aJ, bC int32
	var bD, bE, bF, bG, aK, bH, bI, B, bJ, bK, bL, bM, bN, aL, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aM, aN, ak, aO, aP int32
	var b1, al, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var aQ, ce, cf, am, cg int64
	var an, ch, ci float64
	_ = bh
	r = 0
	aR = m.G0
	b = aR - 256
	m.G0 = b
	L = r
	ao = -1
	T = r
	C = r
	U = r
	V = r
	p = r
	u = r
	W = r
	D = r
	X = r
	Y = r
	ap = r
j:
	if ao == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = U
	Z = 1
	aS = W & Z
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(aS)
	aT = X & Z
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(aT)
	aU = Y & Z
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aq == 0 {
		goto l
	}
	at = 0
	if l4 != 0 {
		goto m
	}
	aa = at
n:
	au = 0
	av = base.B2i32(l4 != au)
	N = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if N == au {
		q = aa
		v = at
		s = av
		w = 1
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
	q = aa
	v = N
	s = av
	w = 0
f:
	t = l1 + q
	aw = 0
	x = base.B2i32(t == aw)
	if t != 0 {
		goto o
	}
	y = D
	n = 0
p:
	if s != 0 {
		goto q
	}
	z = aw
r:
	if l1 != 0 {
		goto s
	}
t:
	bh = 25636280
	bi = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = b + 16
	aC = b + 16
	aD = b + 12
	if aD == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	d = n
	c = z
	e = t
	f = q
	g = v
	h = bi
	J = x
	i = y
	K = s
	R = w
	ae = 0
v:
	if ae == 0 {
		goto w
	}
	j = p
x:
	*(*int32)(unsafe.Add(a, _consts[19])) = h
	k = R & 1
	if k == 0 {
		goto y
	}
z:
	l = K & 1
	if l != 0 {
		goto A
	}
B:
	o = J & 1
	if o == 0 {
		goto C
	}
D:
	aJ = 0
	if base.B2i32(l2 != aJ)&K == aJ {
		goto E
	}
	if c == 0 {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bS == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn11796(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
d:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if bX != 0 {
		goto F
	}
G:
	if ae == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn11853(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.G0 = b + 256
	return
a:
	b0 = int32(m.ExcTag)
	cg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b0 == 0 {
		goto I
	}
	m.ExcPending = 1
J:
	return
k:
	d = L
	c = C
	e = T
	f = U
	g = V
	h = u
	J = W
	i = D
	K = X
	R = Y
	ae = ap
	goto v
l:
	ar = 0
	if l4 != 0 {
		goto K
	}
	as = ar
L:
	q = as
	v = ar
	s = base.B2i32(l4 != 0)
	w = 1
	goto f
K:
	as = 2
	goto L
m:
	aa = 2
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	ax = Fn9488(m, t, 16, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	y = ax
	n = ax
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	A = Fn20015(m, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aZ != 0 {
		goto M
	}
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	ab = ay
N:
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ab&65280 != 0 {
		goto O
	}
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a3
	z = A
	goto r
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ab = a0
	goto N
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
	goto P
s:
	O = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	E = l2 + O<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+16)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5&63)+uint32(_consts[20]))))
	P = n + q<<4 + O<<4
	az = 1
	switch a6 - az {
	case 0:
		goto R
	case 1:
		goto S
	default:
	case 4:
		Q = az
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	bb = Fn19985(m, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	H = Fn19986(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	I = Fn9485(m, H&-8+24)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	aA = I + 16
	if H != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(P))) = I
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(H+aA))) = uint8(bg)
	Q = 262
e:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = Q
	aB = O + 1
	if aB != l1 {
		O = aB
		goto Q
	}
	goto t
S:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	ch = Fn19988(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(P))) = ch
	Q = 5
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(w)
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = 0
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(F)+16)))
	if ad&36 != 0 {
		goto V
	}
	if ad&8 != 0 {
		goto W
	}
	if ad&18 == 0 {
		am = aQ
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if a7 == 0 {
		am = aQ
		goto h
	}
	cf = Fn19868(m, F)
	a = m.M
	am = cf
h:
	G = base.I32_wrap_i64(am)
c:
	*(*int32)(unsafe.Add(a, uint32(P))) = G
	Q = 4
	goto e
V:
	ce = *(*int64)(unsafe.Add(a, uint32(F)))
	G = base.I32_wrap_i64(ce)
	goto c
W:
	an = *(*float64)(unsafe.Add(a, uint32(F)))
	if base.F64_lt(an, float64(-9.223372036854775e+18)) != 0 {
		goto X
	}
	if base.F64_gt(an, float64(9.223372036854775e+18)) != 0 {
		goto Y
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(an))
	goto c
X:
	G = 0
	goto c
Y:
	G = -1
	goto c
T:
	base.MemoryCopy(m, aA, bb, H)
	goto U
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+6)))
	if bj&4 != 0 {
		goto Z
	}
	aF = aE
	ah = p
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	ai = 1
	br = J & ai
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(br)
	bs = K & ai
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(bs)
	bt = R & ai
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = 0
	Fn10032(m, aF, bu, bv, b+192, e, d, aG, aG)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	j = ah
	goto x
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	af = 1
	bk = J & af
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(bk)
	bl = K & af
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(bl)
	bm = R & af
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(bm)
	S = Fn9469(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, S, bo, int32(156))
	ag = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if bp&64 == 0 {
		goto ab
	}
ac:
	aF = S
	ah = S
	goto aa
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
	goto ac
y:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bx - 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	aH = J & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn11796(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	Fn11796(m, d+16)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto B
C:
	if uint32(f) < uint32(e) {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn9438(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto D
ad:
	aj = f
af:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	Fn11796(m, d+aj<<4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aI = aj + 1
	if aI != e {
		aj = aI
		goto af
	}
	goto ae
E:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	switch bC {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	B = Fn11641(m, b+192)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn20003(m, l3, B+16, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bM&64 != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = bN - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn9438(m, B)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
b:
	if c == 0 {
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bQ == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn11796(m, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto d
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn20000(m, l3)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	aK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bH = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn20003(m, l3, aK+16, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	ci = *(*float64)(unsafe.Add(a, uint32(b)+192))
	Fn19999(m, l3, ci)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn20002(m, l3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	bD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn20001(m, l3, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+247)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+255)) = uint8(k)
	Fn11796(m, b+192)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto G
I:
	aM = int32(cg)
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = b + 12
	aP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aP == 0 {
		goto i
	}
	if aO == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b1 == aO {
		goto al
	}
	al = 0
am:
	if al != 0 {
		goto an
	}
	Fn12098(m, ak, aN)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	al = aP
	goto am
an:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+255)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+247)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+235)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	L = b9
	ao = al
	T = b6
	C = ca
	U = b3
	V = b5
	p = cc
	u = cb
	W = b7
	D = b8
	X = b4
	Y = b2
	ap = aN
	goto j
}
func Fn3099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dv, dw, bk, dx, C, bl, bm, D, I, bn, bo, bp, aA, J, bq, br int32
	var aB, aC, K, bs, bt, bu, aD, L, bv, bw, aE, N, bx, by, E, dy int32
	var dz, O, dA, bz, bA, bB, dB, bC, bD, aF, aG, bE, bF, dC, bG, bH int32
	var bI, P, n, dD, aH, bJ, dE, k, dF, c, f, F, Q, u, bK, aI int32
	var bL, R, dG, bM, bN, dH, bO, S, bP, aJ, bQ, T, dI, bR, aK, dJ int32
	var dK, dL, v, bS, aL, aM, bT, U, dM, bU, bV, dN, w, bW, aN, aO int32
	var bX, V, dO, bY, bZ, dP, r, dQ, dR, b0, dS, dT, dU, dV, x, b1 int32
	var aP, aQ, b2, W, dW, b3, b4, dX, aR, b5, G, dY, dZ, d0, b6, b7 int32
	var aS, d1, d2, b8, q, o, aT, b9, ca, X, cb, aU, cc, cd, s, ce int32
	var Y, cf, cg, ch, ci, aV, aW, aX, e, Z, cj, y, ck, aY, cl, aa int32
	var d3, cm, cn, d4, co, ab, cp, aZ, cq, ac, d5, cr, a0, d6, d7, d8 int32
	var a1, ad, ae, a2, af, cs, a3, ct, ag, d9, cu, cv, ea, cw, ah, cx int32
	var a4, cy, ai, eb, cz, a5, ec, ed, ee, cA, cB, z, cC, a6, a7, cD int32
	var aj, ef, cE, cF, eg, eh, ei, ej, ek, ak, el, A, t, a8, al, B int32
	var cG, a9, ba, cH, am, em, cI, cJ, en, eo, ep, an, bb, cK, bc, cL int32
	var ao, eq, cM, cN, er, bd, es, d, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, p int32
	var db, dc, dd, de, be, df, dg, dh, ap, et, di, aq, eu, dj, ar, ev int32
	var dk, as, ew, dl, at, ex, bf, H, ey, g, h, dm, dn, b, l, ez int32
	var eA, eB, do, eC, au, av, eD, dp, bg, aw, eE, dq, dr, bh, ax, eF int32
	var ds, bi, ay, eG, dt, bj, az, eH, du, i, j int32
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if dv != 1 {
		goto g
	}
	if uint32(l3) < uint32(l2+3) {
		goto g
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if dw != 43 {
		goto g
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if bk != 63 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 13
	C = 1
	bl = l2 + 2
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[21]))))
	if D == 255 {
		cP = bl
		cQ = C
		cR = bm
		cS = 0
		goto o
	}
	I = l2 + 3
	if uint32(l3) <= uint32(I) {
		b = I
		l = D
		goto f
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[21]))))
	if bo == 255 {
		goto A
	}
	bp = 4
	aA = D<<(uint(bp)%32) | bo
	J = l2 + bp
	if uint32(l3) <= uint32(J) {
		goto B
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[21]))))
	if br == 255 {
		goto C
	}
	aC = aA<<4 | br
	K = l2 + 5
	if uint32(l3) <= uint32(K) {
		goto D
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[21]))))
	if bt == 255 {
		goto E
	}
	aD = aC<<4 | bt
	L = l2 + 6
	if uint32(l3) <= uint32(L) {
		goto F
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[21]))))
	if bw == 255 {
		goto G
	}
	aE = aD<<4 | bw
	N = l2 + 7
	if uint32(l3) <= uint32(N) {
		goto H
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[21]))))
	if by == 255 {
		cT = N
		cU = C
		cV = bx
		cW = aE
		cX = 0
		goto p
	}
	b = l2 + 8
	l = aE<<4 | by
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l
	if uint32(l3) < uint32(b+2) {
		goto I
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ez != 45 {
		goto J
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[21]))))
	if eB == 255 {
		goto K
	}
	do = b + 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+uint32(_consts[21]))))
	if au == 255 {
		goto L
	}
	av = b + 2
	if uint32(l3) <= uint32(av) {
		i = au
		j = av
		goto e
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[21]))))
	if dp == 255 {
		i = au
		j = av
		goto e
	}
	bg = au<<4 | dp
	aw = b + 3
	if uint32(l3) <= uint32(aw) {
		i = bg
		j = aw
		goto e
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[21]))))
	if dq == 255 {
		i = bg
		j = aw
		goto e
	}
	dr = 4
	bh = bg<<(uint(dr)%32) | dq
	ax = b + dr
	if uint32(l3) <= uint32(ax) {
		i = bh
		j = ax
		goto e
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+uint32(_consts[21]))))
	if ds == 255 {
		i = bh
		j = ax
		goto e
	}
	bi = bh<<4 | ds
	ay = b + 5
	if uint32(l3) <= uint32(ay) {
		i = bi
		j = ay
		goto e
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[21]))))
	if dt == 255 {
		i = bi
		j = ay
		goto e
	}
	bj = bi<<4 | dt
	az = b + 6
	if uint32(l3) <= uint32(az) {
		i = bj
		j = az
		goto e
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[21]))))
	if du == 255 {
		i = bj
		j = az
		goto e
	}
	i = bj<<4 | du
	j = b + 7
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	return j
q:
	if de != 63 {
		goto M
	}
	dh = 4
	ap = p + 1
	if uint32(l3) <= uint32(ap) {
		g = dh
		h = ap
		goto d
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if base.B2i32(et == 63)&db == 0 {
		g = dh
		h = ap
		goto d
	}
	di = 8
	aq = p + 2
	if uint32(l3) <= uint32(aq) {
		g = di
		h = aq
		goto d
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(dc == 0)|base.B2i32(eu != 63) != 0 {
		g = di
		h = aq
		goto d
	}
	dj = 12
	ar = p + 3
	if uint32(l3) <= uint32(ar) {
		g = dj
		h = ar
		goto d
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if base.B2i32(df == 0)|base.B2i32(ev != 63) != 0 {
		g = dj
		h = ar
		goto d
	}
	dk = 16
	as = p + 4
	if uint32(l3) <= uint32(as) {
		g = dk
		h = as
		goto d
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if base.B2i32(dg == 0)|base.B2i32(ew != 63) != 0 {
		g = dk
		h = as
		goto d
	}
	dl = 20
	at = p + 5
	if uint32(l3) <= uint32(at) {
		g = dl
		h = at
		goto d
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.B2i32(dd == 0)|base.B2i32(ex != 63) != 0 {
		g = dl
		h = at
		goto d
	}
	bf = 24
	H = p + 6
	if uint32(l3) <= uint32(H) {
		g = bf
		h = H
		goto d
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ey != 63 {
		g = bf
		h = H
		goto d
	}
	if D == 255 {
		g = bf
		h = H
		goto d
	}
	g = 28
	h = p + 7
d:
	dm = be << (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dm
	dn = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(int64(dm) | int64(int32(int64(dn<<(uint(g)%32))^int64(dn))))
	return h
r:
	p = c4
	db = c5
	dc = c6
	dd = c7
	de = c8
	be = c9
	df = da
	dg = 1
	goto q
s:
	c4 = cY
	c5 = cZ
	c6 = c3
	c7 = c0
	c8 = c1
	c9 = c2
	da = 1
	goto r
p:
	cY = cT
	cZ = cX
	c0 = cU
	c1 = cV
	c2 = cW
	c3 = 1
	goto s
o:
	cT = cP
	cU = cQ
	cV = cR
	cW = cS
	cX = 1
	goto p
g:
	E = Fn3083(m, l0, l1, l2, l3)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	if uint32(l3) <= uint32(E) {
		goto i
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if dz != 40 {
		goto i
	}
	O = E + 1
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dA != 3 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[22]))))
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[22]))))
	bD = base.B2i32(bB == bC)
	if bA == 0 {
		P = bD
		goto j
	}
	if bB != bC {
		P = bD
		goto j
	}
	aF = bz + 1
	aG = 20858865
N:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[22]))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[22]))))
	bH = base.B2i32(bF == bG)
	if bE == 0 {
		P = bH
		goto j
	}
	bI = 1
	if bF == bG {
		aF = aF + bI
		aG = aG + bI
		goto N
	}
	P = bH
j:
	if P == 0 {
		goto t
	}
	if uint32(l3) <= uint32(O) {
		goto k
	}
	n = O
O:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aH = dD - 9
	if uint32(aH) <= 30 {
		goto P
	}
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bJ
	dE = m.G0
	k = dE - 16
	m.G0 = k
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	if uint32(l3) <= uint32(n) {
		goto R
	}
	c = n
	f = n
S:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if F < 0 {
		goto u
	}
	switch F&255 - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 32, 34, 35, 36, 37, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125:
		goto u
	case 8, 9, 11, 12, 31:
		goto T
	case 10, 33, 38, 39, 126:
		goto l
	case 40:
		goto U
	case 91:
		goto V
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = f - c
	if 0 < u {
		goto W
	}
	S = Q
X:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bP-S) <= 3 {
		goto Y
	}
	aK = S
Z:
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(aK)+2)) = uint8(dJ)
	dK = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dL + 3
	cA = f + 1
aa:
	cB = f + 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cB
	A = cA
	t = cB
h:
	if uint32(t) < uint32(l3) {
		c = A
		f = t
		goto S
	}
	a8 = A
	al = t
ab:
	B = al - a8
	if 0 < B {
		goto ac
	}
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3114(m, eo, al, 3)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	an = al
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 7
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(cK) <= uint32(bb) {
		goto ae
	}
	cN = bb
af:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(er)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bd
	es = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = es - bd
	d = an
b:
	m.G0 = k + 16
	return d
y:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[21]))))
	if dx == 255 {
		goto g
	}
	goto z
A:
	cP = I
	cQ = 0
	cR = bn
	cS = D
	goto o
B:
	b = J
	l = aA
	goto f
C:
	aB = 1
	p = J
	db = aB
	dc = aB
	dd = C
	de = bq
	be = aA
	df = aB
	dg = 0
	goto q
D:
	b = K
	l = aC
	goto f
E:
	bu = 1
	c4 = K
	c5 = bu
	c6 = bu
	c7 = C
	c8 = bs
	c9 = aC
	da = 0
	goto r
F:
	b = L
	l = aD
	goto f
G:
	cY = L
	cZ = 1
	c0 = C
	c1 = bv
	c2 = aD
	c3 = 0
	goto s
H:
	b = N
	l = aE
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	return O
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 1
	return E
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	return O
ag:
	cO = n + 1
	if cO != l3 {
		n = cO
		goto O
	}
	goto k
P:
	if int32(1)<<(uint(aH)%32)&8388635 != 0 {
		goto ag
	}
	if int32(1)<<(uint(aH)%32)&1107296256 != 0 {
		goto k
	}
	goto Q
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
R:
	a8 = n
	al = n
	goto ab
n:
	ak = Fn3081(m, l0, r, l3)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	if ak != 0 {
		A = ak
		t = ak
		goto h
	}
	d = 0
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	d = 0
	goto b
l:
	z = f - c
	if 0 < z {
		goto at
	}
au:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3114(m, eh, f, 5)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = Fn3104(m, l0, l1, f, l3)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	d = ej
	goto b
u:
	if F < 0 {
		goto av
	}
	if uint32(F) < 9 {
		goto l
	}
	if uint32((F-14)&255) < 18 {
		goto l
	}
	cA = c
	goto aa
T:
	x = f - c
	if 0 < x {
		goto aw
	}
ax:
	aR = f + 1
	if uint32(l3) <= uint32(aR) {
		goto ay
	}
	b5 = f ^ -1 + l3
	G = aR
az:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch dY - 9 {
	case 0, 1, 3, 4, 23:
		goto aA
	default:
	case 32:
		goto aB
	}
	dZ = Fn3104(m, l0, l1, G, l3)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = dZ
	goto b
V:
	w = f - c
	if 0 < w {
		goto aC
	}
aD:
	r = f + 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	if uint32(l3) <= uint32(r) {
		goto aE
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 13 < uint32(b0) {
		goto n
	}
	if int32(1)<<(uint(b0)%32)&13312 == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3114(m, dS, r, 6)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = Fn3104(m, l0, l1, r, l3)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	d = dU
	goto b
U:
	v = f - c
	if 0 < v {
		goto aF
	}
aG:
	an = f + 1
	goto m
W:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bK-Q) <= uint32(u) {
		goto aH
	}
	bN = Q
aI:
	if u != 0 {
		goto aJ
	}
aK:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bO = dH + u
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bO
	S = bO
	goto X
aH:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = u + (bK - aI) + 1024
	R = Fn3530(m, aI, bL)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if R == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R + bL
	bM = R + (Q - aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bM
	bN = bM
	goto aI
aJ:
	base.MemoryCopy(m, bN, c, u)
	goto aK
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bQ = bP - aJ + 1027
	T = Fn3530(m, aJ, bQ)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if T == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = T + bQ
	bR = T + (S - aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bR
	aK = bR
	goto Z
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bS-aL) <= uint32(v) {
		goto aL
	}
	bV = aL
aM:
	if v != 0 {
		goto aN
	}
aO:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dN + v
	goto aG
aL:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bT = v + (bS - aM) + 1024
	U = Fn3530(m, aM, bT)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if U == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = U + bT
	bU = U + (aL - aM)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bU
	bV = bU
	goto aM
aN:
	base.MemoryCopy(m, bV, c, v)
	goto aO
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bW-aN) <= uint32(w) {
		goto aP
	}
	bZ = aN
aQ:
	if w != 0 {
		goto aR
	}
aS:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dP + w
	goto aD
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bX = w + (bW - aO) + 1024
	V = Fn3530(m, aO, bX)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if V == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = V + bX
	bY = V + (aN - aO)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bY
	bZ = bY
	goto aQ
aR:
	base.MemoryCopy(m, bZ, c, w)
	goto aS
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3114(m, dQ, r, 6)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto n
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b1-aP) <= uint32(x) {
		goto aT
	}
	b4 = aP
aU:
	if x != 0 {
		goto aV
	}
aW:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dX + x
	goto ax
aT:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b2 = x + (b1 - aQ) + 1024
	W = Fn3530(m, aQ, b2)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if W == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W + b2
	b3 = W + (aP - aQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b3
	b4 = b3
	goto aU
aV:
	base.MemoryCopy(m, b4, c, x)
	goto aW
v:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3114(m, d1, aS, 3)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	an = aS
	goto m
ay:
	aS = aR
	goto v
aX:
	aS = l3
	goto v
aA:
	b6 = 1
	b7 = b5 - b6
	if b7 != 0 {
		b5 = b7
		G = G + b6
		goto az
	}
	goto aX
aB:
	an = G + 1
	goto m
av:
	b8 = k + 12
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(o) <= 223 {
		goto aY
	}
	if uint32(o) <= 239 {
		goto aZ
	}
	s = 2097151
	if 244 < uint32(o) {
		e = s
		goto c
	}
	ce = q + 3
	if uint32(l3) <= uint32(ce) {
		e = s
		goto c
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(q)+1)))
	switch o - 240 {
	case 0:
		goto a0
	default:
	case 4:
		goto a1
	}
	if -65 < Y {
		e = s
		goto c
	}
w:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(q)+2)))
	if -65 < cf {
		e = s
		goto c
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	if -65 < cg {
		e = s
		goto c
	}
	ch = 6
	ci = 63
	aV = cg
	aW = 4
	aX = (o<<(uint(ch)%32)&448|Y&ci)<<12 | cf&ci<<(uint(ch)%32)
x:
	*(*int32)(unsafe.Add(a, uint32(b8))) = aW + q
	e = aX | aV&63
c:
	if e == 2097151 {
		goto a2
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if e&2095104 != 55296 {
		A = c
		t = ad
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a2 = ad - c
	if 4 <= a2 {
		goto a3
	}
	ah = ae
a4:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(cx-ah) <= 3 {
		goto a5
	}
	a5 = ah
a6:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(a5)+2)) = uint8(ec)
	ed = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(ed)
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ee + 3
	A = ad
	t = ad
	goto h
aY:
	aT = 2097151
	if uint32(o) < 194 {
		e = aT
		goto c
	}
	b9 = q + 1
	if uint32(l3) <= uint32(b9) {
		e = aT
		goto c
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	if -65 < ca {
		e = aT
		goto c
	}
	aV = ca
	aW = 2
	aX = o << 6 & 1984
	goto x
aZ:
	X = 2097151
	cb = q + 2
	if uint32(l3) <= uint32(cb) {
		e = X
		goto c
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(q)+1)))
	if o == 224 {
		goto a7
	}
	if -65 < aU {
		e = X
		goto c
	}
a8:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	if -65 < cc {
		e = X
		goto c
	}
	cd = 6
	aV = cc
	aW = 3
	aX = (o<<(uint(cd)%32)&960 | aU&63) << (uint(cd) % 32)
	goto x
a7:
	if 224 <= uint32((aU - -64)&255) {
		goto a8
	}
	e = X
	goto c
a1:
	if Y <= -113 {
		goto w
	}
	e = s
	goto c
a0:
	if 208 <= uint32((Y - -64)&255) {
		goto w
	}
	e = s
	goto c
a2:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	y = cj - c
	if 0 < y {
		goto a9
	}
	ab = Z
ba:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(cp-ab) <= 3 {
		goto bb
	}
	a0 = ab
bc:
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(a0)+2)) = uint8(d6)
	d7 = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(d7)
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d8 + 3
	a1 = cj + 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a1
	A = a1
	t = a1
	goto h
a9:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(ck-Z) <= uint32(y) {
		goto bd
	}
	cn = Z
be:
	if y != 0 {
		goto bf
	}
bg:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	co = d4 + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = co
	ab = co
	goto ba
bd:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cl = y + (ck - aY) + 1024
	aa = Fn3530(m, aY, cl)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if aa == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aa + cl
	cm = aa + (Z - aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cm
	cn = cm
	goto be
bf:
	base.MemoryCopy(m, cn, c, y)
	goto bg
bb:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cq = cp - aZ + 1027
	ac = Fn3530(m, aZ, cq)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if ac == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ac + cq
	cr = ac + (ab - aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	a0 = cr
	goto bc
a3:
	af = a2 - 3
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(cs-ae) <= uint32(af) {
		goto bh
	}
	cv = ae
bi:
	if af != 0 {
		goto bj
	}
bk:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cw = ea + af
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	ah = cw
	goto a4
bh:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ct = a2 + (cs - a3) + 1021
	ag = Fn3530(m, a3, ct)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if ag == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ag + ct
	cu = ag + (ae - a3)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cu
	cv = cu
	goto bi
bj:
	base.MemoryCopy(m, cv, c, af)
	goto bk
a5:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cy = cx - a4 + 1027
	ai = Fn3530(m, a4, cy)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ai == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai + cy
	cz = ai + (ah - a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cz
	a5 = cz
	goto a6
at:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(cC-a6) <= uint32(z) {
		goto bl
	}
	cF = a6
bm:
	if z != 0 {
		goto bn
	}
bo:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eg + z
	goto au
bl:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cD = z + (cC - a7) + 1024
	aj = Fn3530(m, a7, cD)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if aj == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj + cD
	cE = aj + (a6 - a7)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cE
	cF = cE
	goto bm
bn:
	base.MemoryCopy(m, cF, c, z)
	goto bo
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(cG-a9) <= uint32(B) {
		goto bp
	}
	cJ = a9
bq:
	if B != 0 {
		goto br
	}
bs:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = en + B
	goto ad
bp:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cH = B + (cG - ba) + 1024
	am = Fn3530(m, ba, cH)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if am == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = am + cH
	cI = am + (a9 - ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cI
	cJ = cI
	goto bq
br:
	base.MemoryCopy(m, cJ, a8, B)
	goto bs
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cL = cK - bc + 1024
	ao = Fn3530(m, bc, cL)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ao == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ao + cL
	cM = ao + (bb - bc)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cM
	cN = cM
	goto af
M:
	b = p
	l = be
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	return b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	return b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	return b
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	return do
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bO, bP, S, T, bQ, bR, U, bS, V, W, bT, X, bU, Y, bV, Z int32
	var bW, aa, bX, h, ab, bY, bZ, b0, b1, b2, ac, i, ad, b3, b4, b5 int32
	var b6, b7, ae, af, b8, ag, b9, j, ah, ca, cb, cc, cd, ce, ai, t int32
	var cf, aj, ak, al, cg, am, ch, an, ci, ao, cj, ap, ck, A, aq, ar int32
	var as, cl, B, at, au, av, C, D, cm, aw, E, ax, ay, az, F, aA int32
	var b, aB, cn, co, aC, cp, aD, aE, G, cq, aF, aG, aH, cr, cs, aI int32
	var aJ, ct, cu, aK, aL, cv, aM, aN, aO, cw, aP, aQ, cx, cy, aR, aS int32
	var cz, aT, cA, cB, k, aU, aV, cC, aW, cD, d, l, cE, cF, cG, c int32
	var cH, cI, cJ, cK, aX, aY, H, aZ, cL, u, I, cM, cN, cO, cP, cQ int32
	var cR, cS, f, v, a0, cT, cU, cV, a1, cW, a2, cX, a3, a4, w, cY int32
	var cZ, a5, J, K, c0, a6, L, a7, a8, a9, ba, bb, c1, bc, bd, N int32
	var g, n, c2, be, c3, c4, c5, c6, c7, bf, c8, bg, o, bh, c9, da int32
	var db, dc, dd, bi, bj, O, bk, bl, bm, P, x, p, de, bn, df, dg int32
	var dh, di, dj, bo, bp, dk, Q, bq, br, bs, bt, y, bu, R, bv, bw int32
	var bx, by, dl, bz, dm, q, bA, dn, do, dp, dq, dr, bB, r, bC, ds int32
	var dt, du, dv, dw, bD, bE, dx, bF, dy, s, bG, dz, dA, dB, dC, dD int32
	var bH, z, dE, bI, bJ, bK, dF, bL, dG, bM, dH, bN, dI, dJ int32
	var e int64
	_ = cP
	bO = m.G0
	m.G0 = bO - 32
	bP = m.G0
	if bP < 0 {
		goto B
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(T) <= uint32(bQ) {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bR != 0 {
		goto C
	}
D:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if A != 0 {
		goto E
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	au = B - at
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if av == 0 {
		goto f
	}
	if B != at {
		goto G
	}
	C = 0
H:
	D = C
I:
	Fn4187(m, D, l1, l2, l3)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aw = D + 16
	if uint32(aw) < uint32(C+av<<4) {
		D = aw
		goto I
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if E != 0 {
		goto J
	}
	F = 0
K:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aA != 0 {
		goto L
	}
M:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	a8 = L - a7
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = 31
	bb = a9 << 18 >> (uint(ba) % 32) & -20
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = 20
	bd = c1*bc + a9<<17>>(uint(ba)%32)&bc
	if bd <= bb {
		goto g
	}
	if L != a7 {
		goto N
	}
	N = 0
O:
	g = N + bb
P:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(c2) < uint32(n) {
		goto Q
	}
R:
	Fn4191(m, g+4, l1, l2, l3)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bg = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	if o != 0 {
		goto S
	}
T:
	bj = g + 20
	if uint32(bj) < uint32(N+bd) {
		g = bj
		goto P
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bl = O - bk
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bm <= 0 {
		goto h
	}
	if O != bk {
		goto U
	}
	P = 0
V:
	x = P
W:
	p = *(*int32)(unsafe.Add(a, uint32(x)))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(de) < uint32(p) {
		goto X
	}
Y:
	bp = x + 4
	if uint32(bp) < uint32(P+bm<<2) {
		x = bp
		goto W
	}
h:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if dk != 0 {
		goto Z
	}
aa:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto ab
	}
ac:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if r != 0 {
		goto ad
	}
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bE != 0 {
		goto af
	}
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bF != 0 {
		goto ah
	}
ai:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s != 0 {
		goto aj
	}
ak:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(z) <= uint32(dE) {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bJ = z - bI
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bJ
	if z != bI {
		goto al
	}
	bK = 0
am:
	Fn4178(m, bK, l1, l2, l3, 3171)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
i:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bL != 0 {
		goto an
	}
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bM != 0 {
		goto ap
	}
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bN == 0 {
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bN - dI
c:
	dJ = m.G0
	m.G0 = dJ + 32
	return
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	U = Fn11325(m, 25543944, base.I32_rotl(T, int32(29)))
	a = m.M
	if U == 0 {
		goto ar
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bS
as:
	if V != 0 {
		goto at
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn4231(m, ap, ap)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto D
ar:
	V = 0
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = -1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if W != 0 {
		goto au
	}
av:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if X != 0 {
		goto aw
	}
ax:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if Y != 0 {
		goto ay
	}
az:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 0 {
		goto aA
	}
aB:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aa != 0 {
		goto aC
	}
aD:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto aE
	}
aF:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i != 0 {
		goto aG
	}
aH:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if af != 0 {
		goto aI
	}
aJ:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag != 0 {
		goto aK
	}
aL:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto aM
	}
aN:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(t) <= uint32(cf) {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ak = t - aj
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ak
	if t != aj {
		goto aO
	}
	al = 0
aP:
	Fn4178(m, al, l1, l2, l3, 3171)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if am != 0 {
		goto aQ
	}
aR:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an != 0 {
		goto aS
	}
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ao == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ao - cj
	goto c
au:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = W - bT
	goto av
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = X - bU
	goto ax
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Y - bV
	goto az
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z - bW
	goto aB
aC:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aa - bX
	goto aD
aE:
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	bY = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	if uint32(h) < uint32(bY) {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)+132))
	if uint32(bZ) <= uint32(h) {
		goto k
	}
	b0 = Fn4176(m, h, l2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ac = b0
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	goto aF
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ac = h - b2
	goto aU
a:
	return
aG:
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	b3 = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if uint32(i) < uint32(b3) {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)+132))
	if uint32(b4) <= uint32(i) {
		goto l
	}
	b5 = Fn4176(m, i, l2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ae = b5
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ae
	goto aH
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ae = i - b7
	goto aV
aI:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = af - b8
	goto aJ
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag - b9
	goto aL
aM:
	ah = *(*int32)(unsafe.Add(a, _consts[26]))
	ca = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if uint32(j) < uint32(ca) {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ah)+132))
	if uint32(cb) <= uint32(j) {
		goto m
	}
	cc = Fn4176(m, j, l2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ai = cc
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ai
	goto aN
m:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ai = j - ce
	goto aW
aO:
	al = l3 + ak
	goto aP
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = am - ch
	goto aR
aS:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an - ci
	goto aT
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ar = A - aq
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ar
	if A != aq {
		goto aX
	}
	as = 0
aY:
	Fn4178(m, as, l1, l2, l3, 3173)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto F
aX:
	as = l3 + ar
	goto aY
G:
	C = l3 + au
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ay = E - ax
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ay
	if E != ax {
		goto aZ
	}
	az = 0
a0:
	F = az
	goto K
aZ:
	az = l3 + ay
	goto a0
L:
	b = F
a1:
	aB = b + 24
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if cn != 137 {
		goto d
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if co != 210 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aC != 0 {
		goto a2
	}
	aD = 0
a3:
	aE = aD + l3
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(G) <= uint32(cq) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aG = G - aF
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	if G != aF {
		goto a4
	}
	aH = 0
a5:
	Fn4178(m, aH, l1, l2, l3, 3171)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
d:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b+25))))
	if cs != 1 {
		goto n
	}
	aI = b + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ - ct
n:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b+26))))
	if cu != 1 {
		goto o
	}
	aK = b + 8
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL - cv
o:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	switch aM - 125 {
	case 0, 26, 27, 44, 73, 78, 83:
		goto p
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 41, 42, 43, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 74, 75, 76, 77, 79, 80, 81, 82, 84, 85, 86:
		goto b
	case 37:
		goto q
	case 87:
		goto a6
	default:
	}
	switch aM - 42 {
	case 0:
		goto q
	case 1, 2, 4, 5, 35:
		goto p
	default:
	case 65:
		goto a7
	}
b:
	cB = m.G0
	k = cB - 16
	m.G0 = k
	aU = *(*int32)(unsafe.Add(a, _consts[27]))
	if aU != 0 {
		goto a8
	}
	aV = Fn27977(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[27])) = aV
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cC != 0 {
		goto a9
	}
	aW = 0
ba:
	Fn11252(m, aV, aW, 0, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cE&128 != 0 {
		goto bb
	}
	if l == 8 {
		goto bc
	}
	cJ = Fn9485(m, l<<5)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aX = cJ
bd:
	aY = 0 - l<<1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	H = l << 3
	aZ = aX + H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	if H != 0 {
		goto be
	}
r:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cL == 0 {
		goto s
	}
	u = 0
	I = 0
bf:
	cM = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	cN = *(*int32)(unsafe.Add(a, _consts[27]))
	cO = *(*int32)(unsafe.Add(a, uint32(cM+I)))
	cP = Fn11296(m, cN, cO, k)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if cR == 0 {
		goto s
	}
	if uint32(u) < 3484 {
		u = u + 1
		I = I + 4
		goto bf
	}
s:
	cS = *(*int32)(unsafe.Add(a, _consts[27]))
	f = cS
bg:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	a0 = 0
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if cT&4 != 0 {
		goto bh
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+(cX|v)<<2)))
	if a3 == -1 {
		J = a0
		goto e
	}
	a4 = a3
bi:
	w = a4 + a2
	cY = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cY != v {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if cZ != 0 {
		goto t
	}
	K = w
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	m.G0 = k + 16
	a6 = b + 28
	if uint32(a6) < uint32(F+aA*28) {
		b = a6
		goto a1
	}
	goto M
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	aD = aC - cp
	goto a3
a4:
	aH = l3 + aG
	goto a5
a6:
	aT = b + 16
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cA | 2
	goto b
a7:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if cy&1 != 0 {
		goto b
	}
	aR = b + 8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS - cz
	goto b
p:
	aP = b + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ - cx
	goto b
q:
	aN = b + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO - cw
	goto b
a8:
	f = aU
	goto bg
a9:
	aW = 3485
	goto ba
bb:
	cF = Fn9436(m, l<<5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aX = cF
	goto bd
bc:
	c = Fn9472(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -16
	cI = 16
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(cI)
	e = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c - -64
	goto r
be:
	base.MemoryFill(m, aZ+aY<<2, int32(255), H)
	goto r
e:
	K = J
	goto u
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(v) < uint32(cU) {
		goto bj
	}
bk:
	K = 0
	goto u
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = cV + v<<4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+8)))
	if cW != 0 {
		J = a1
		goto e
	}
	goto bk
bl:
	J = a0
	goto e
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a5 != -1 {
		a4 = a5
		goto bi
	}
	goto bl
N:
	N = l3 + a8
	goto O
Q:
	be = *(*int32)(unsafe.Add(a, _consts[26]))
	c3 = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if uint32(n) < uint32(c3) {
		goto v
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(be)+132))
	if uint32(c4) <= uint32(n) {
		goto v
	}
	c5 = Fn4176(m, n, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bf = c5
bm:
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	goto R
v:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bf = n - c7
	goto bm
S:
	bh = *(*int32)(unsafe.Add(a, _consts[26]))
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if uint32(o) < uint32(c9) {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, uint32(bh)+132))
	if uint32(da) <= uint32(o) {
		goto w
	}
	db = Fn4176(m, o, l2)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bi = db
bn:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	goto T
w:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bi = o - dd
	goto bn
U:
	P = l3 + bl
	goto V
X:
	bn = *(*int32)(unsafe.Add(a, _consts[26]))
	df = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if uint32(p) < uint32(df) {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+132))
	if uint32(dg) <= uint32(p) {
		goto x
	}
	dh = Fn4176(m, p, l2)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bo = dh
bo:
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	goto Y
x:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bo = p - dj
	goto bo
Z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if Q != 0 {
		goto bp
	}
	bt = 0
bq:
	y = bt
	bu = 0
br:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if R != 0 {
		goto bs
	}
	by = 0
bt:
	Fn4180(m, by, l1, l2, l3)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bz = bu + 1
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(bz) < uint32(dm) {
		y = y + 4
		bu = bz
		goto br
	}
	goto aa
bp:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	br = Q - bq
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = br
	if bq != Q {
		goto bu
	}
	bs = 0
bv:
	bt = bs
	goto bq
bu:
	bs = l3 + br
	goto bv
bs:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bw = R - bv
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if R != bv {
		goto bw
	}
	bx = 0
bx:
	by = bx
	goto bt
bw:
	bx = l3 + bw
	goto bx
ab:
	bA = *(*int32)(unsafe.Add(a, _consts[26]))
	dn = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if uint32(q) < uint32(dn) {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(bA)+132))
	if uint32(do) <= uint32(q) {
		goto y
	}
	dp = Fn4176(m, q, l2)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bB = dp
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	goto ac
y:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bB = q - dr
	goto by
ad:
	bC = *(*int32)(unsafe.Add(a, _consts[26]))
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if uint32(r) < uint32(ds) {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bC)+132))
	if uint32(dt) <= uint32(r) {
		goto z
	}
	du = Fn4176(m, r, l2)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bD = du
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bD
	goto ae
z:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bD = r - dw
	goto bz
af:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bE - dx
	goto ag
ah:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bF - dy
	goto ai
aj:
	bG = *(*int32)(unsafe.Add(a, _consts[26]))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if uint32(s) < uint32(dz) {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+132))
	if uint32(dA) <= uint32(s) {
		goto A
	}
	dB = Fn4176(m, s, l2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bH = dB
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bH
	goto ak
A:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	bH = s - dD
	goto bA
al:
	bK = l3 + bJ
	goto am
an:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bL - dG
	goto ao
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bM - dH
	goto aq
}
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, d, n, o, p, q, r, c, s, e, f, g, t, h int32
	var u, v, i, w, j, x int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch k - 6 {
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
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j - x
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(h) <= uint32(u) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	i = h - v
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	Fn4192(m, l3+i+8, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(c) <= uint32(s) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	f = c - e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if e != c {
		goto h
	}
	g = 0
i:
	Fn4178(m, g, l1, l2, l3, 3173)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(b) <= uint32(l) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if uint32(b) < uint32(n) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(o) <= uint32(b) {
		goto c
	}
	p = Fn4176(m, b, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b - r
	return
b:
	return
h:
	g = l3 + f
	goto i
}
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, P, p, b, e, q, f, k, r, g, Q, s, t, u, R, S int32
	var h, v, w, x, T, l, U, V, W, c, y, X, Y, Z, aa, ab int32
	var z, d, A, ac, ad, ae, af, ag, B, n, ah, C, D, o, E, F int32
	var G, i, H, j, ai, I, J, K, aj, L, N, ak, al int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto i
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if p&65534 == 64 {
		goto j
	}
	b = l0
	e = p
k:
	if e&128 != 0 {
		goto l
	}
	w = e & 65535
	if w != 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	W = V | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(W)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(n) <= uint32(ah) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	D = n - C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	o = l3 + D
	if n != C {
		goto r
	}
	E = 0
s:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if F&65534 == 64 {
		N = o
		goto d
	}
	b = E
	e = F
	goto k
i:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G0
	m.G0 = al + 32
	return
d:
	Fn4187(m, N+8, l1, l2, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
j:
	N = l0
	goto d
b:
	goto c
t:
	G = int32(uint32(e)>>8) & 255
	if G == 0 {
		goto b
	}
	i = b + 8
	H = G
u:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(j) <= uint32(ai) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	J = j - I
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if j != I {
		goto v
	}
	K = 0
w:
	Fn4192(m, K, l1, l2, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	L = H - 1
	if L != 0 {
		i = i + 4
		H = L
		goto u
	}
	goto b
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto b
	}
	f = b + 12
	k = q
	r = 0
x:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		h = k
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(g) <= uint32(Q) {
		h = k
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	t = g - s
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if g != s {
		goto y
	}
	u = 0
z:
	Fn4192(m, u, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = S
f:
	v = r + 1
	if uint32(v) < uint32(h) {
		f = f + 4
		k = h
		r = v
		goto x
	}
	goto b
y:
	u = l3 + t
	goto z
a:
	return
m:
	if w != 66 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto A
	}
	l = 0
B:
	Fn4180(m, l+l3, l1, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	goto c
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	l = x - T
	goto B
n:
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	X = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if uint32(c) < uint32(X) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+132))
	if uint32(Y) <= uint32(c) {
		goto g
	}
	Z = Fn4176(m, c, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = Z
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	goto o
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	z = c - ab
	goto C
p:
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if uint32(d) < uint32(ac) {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)+132))
	if uint32(ad) <= uint32(d) {
		goto h
	}
	ae = Fn4176(m, d, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = ae
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	goto q
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	B = d - ag
	goto D
r:
	E = o
	goto s
v:
	K = l3 + J
	goto w
}
func Fn6546(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dH, B, dI, dJ, dK, dL, dM, dN, dO, dP, d, dQ, a6, dR, c, a7 int32
	var J, n, bG, bH, bI, bJ, bK, bL, bM, P, dS, bN, dT, bO, dU, bP int32
	var dV, bQ, dW, bR, dX, bS, dY, bT, bU, dZ, bV, aa, a8, Q, K, d0 int32
	var d1, b, bW, R, e, i, L, f, g, h, C, D, E, bX, bY, bZ int32
	var b0, b1, b2, ab, ac, W, X, a9, aU, b3, ba, b4, bb, b5, b6, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, b7, b8, bc, b9, ca, cb, bd, cc, cd, ce, be, cf, bf int32
	var cg, ch, bg, bh, o, p, ad, bi, em, ci, en, bj, ae, eo, bk, ep int32
	var aV, eq, af, cj, er, es, et, ag, eu, ck, ev, cl, ew, ah, cm, ex int32
	var ey, ez, ai, eA, eB, eC, aj, eD, eE, eF, ak, eG, eH, eI, al, eJ int32
	var eK, eL, aW, eM, eN, eO, eP, cn, eQ, q, bl, aX, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, co, e3, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, bm, bn, r, s, am, bo, e4, cC, e5 int32
	var bp, an, e6, bq, e7, aY, e8, ao, cD, e9, fa, fb, ap, fc, cE, fd int32
	var cF, fe, aq, cG, ff, fg, fh, ar, fi, fj, fk, as, fl, fm, fn, at int32
	var fo, fp, fq, au, fr, fs, ft, aZ, fu, fv, fw, fx, cH, fy, t, br int32
	var a0, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, cI, fL, u int32
	var bs, cJ, bt, cK, bu, cL, bv, cM, bw, F, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, j, cV, cW, cX, cY, bx, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, by, k, l, av, bz, fM, fN, bA, aw, fO, bB, fP, a1 int32
	var fQ, ax, da, fR, fS, fT, ay, fU, db, fV, fW, az, fX, fY, fZ, aA int32
	var f0, f1, f2, aB, f3, f4, f5, aC, f6, f7, f8, aD, f9, ga, gb, a2 int32
	var gc, gd, ge, gf, a3, gg, gh, gi, gj, gk, gl, dc, dd, bC, bD, de int32
	var df int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, G int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, H int64
	var aE, v, w, N, x, S, aF, Y, y, aG, aH, a4, z, T, aI, O int64
	var A, I, aJ, aK, aL, aM, Z, aN, aO, aP, dg, U, dh, V, di, aQ int64
	var dj, aR, dk, dl, aS, gR, bE, a5, dm, dn, do, dp, dq, dr, ds, gS int64
	var bF, dt, du, aT, gT, dv, dw, gU, dx, dy, dz, gV, dA, dB, dC, gW int64
	var gX, dD, dE, gY, dF, dG, gZ, g0 int64
	_ = gi
	dH = m.G0
	B = dH - 16
	m.G0 = B
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = B + 8
	*(*int32)(unsafe.Add(a, uint32(B))) = B + 12
	dJ = Fn9560(m, dI, 8580241, B)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == -1 {
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if dN != 32 {
		goto f
	}
	d = Fn9463(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dR = m.G0
	c = dR - 256
	m.G0 = c
	a7 = -1
	J = 0
	n = J
	bG = J
	bH = J
	bI = J
	bJ = J
	bK = J
	bL = J
	bM = J
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(a6+n))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))))
	bN = bG | (P ^ dS)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[32]))))
	bO = bM | (P ^ dT)
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[33]))))
	bP = bL | (P ^ dU)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))))
	bQ = bK | (P ^ dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))))
	bR = bJ | (P ^ dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(n+24423952 - -64))))
	bS = bI | (P ^ dX)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))))
	bT = bH | (P ^ dY)
	bU = n + 1
	if bU != 31 {
		n = bU
		bG = bN
		bH = bT
		bI = bS
		bJ = bR
		bK = bQ
		bL = bP
		bM = bO
		goto g
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(a6+31))))
	bV = 127
	aa = dZ & bV
	a8 = aa ^ bV
	Q = 255
	K = 1
	if int32(uint32((bO|a8)&Q-K|((a8|bP)&Q-K|((a8|bQ)&Q-K|((bR|(aa^122))&Q-K|((bS|(aa^5))&Q-K|((aa|bT)&Q-K|((aa|bN)&Q-K)))))))>>8)&K != 0 {
		a3 = a7
		goto b
	}
	d0 = Fn27419(m, c+96, a6)
	a = m.M
	if d0 != 0 {
		a3 = a7
		goto b
	}
	d1 = m.G0
	b = d1 - 2048
	m.G0 = b
	bW = b + 640
	R = c + 96
	Fn27421(m, bW, R)
	a = m.M
	gm = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(c+136)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(c+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(c+152)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(R - -64)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(c+168)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(c+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gx
	dd = 200
	gy = *(*int64)(unsafe.Add(a, uint32(c+dd)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(c+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(c+184)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(c+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gB
	e = b + 480
	i = b + 320
	Fn27424(m, e, i)
	a = m.M
	L = b + 160
	f = b + 600
	Fn27416(m, L, e, f)
	a = m.M
	g = b + 520
	h = b + 560
	Fn27416(m, b+dd, g, h)
	a = m.M
	Fn27416(m, b+240, h, f)
	a = m.M
	Fn27416(m, b+280, e, g)
	a = m.M
	Fn27417(m, e, L, bW)
	a = m.M
	Fn27416(m, i, e, f)
	a = m.M
	C = b + 360
	Fn27416(m, C, g, h)
	a = m.M
	D = b + 400
	Fn27416(m, D, h, f)
	a = m.M
	E = b + 440
	Fn27416(m, E, e, g)
	a = m.M
	bX = b + 800
	Fn27421(m, bX, i)
	a = m.M
	Fn27417(m, e, L, bX)
	a = m.M
	Fn27416(m, i, e, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, e, g)
	a = m.M
	bY = b + 960
	Fn27421(m, bY, i)
	a = m.M
	Fn27417(m, e, L, bY)
	a = m.M
	Fn27416(m, i, e, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, e, g)
	a = m.M
	bZ = b + 1120
	Fn27421(m, bZ, i)
	a = m.M
	Fn27417(m, e, L, bZ)
	a = m.M
	Fn27416(m, i, e, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, e, g)
	a = m.M
	b0 = b + 1280
	Fn27421(m, b0, i)
	a = m.M
	Fn27417(m, e, L, b0)
	a = m.M
	Fn27416(m, i, e, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, e, g)
	a = m.M
	b1 = b + 1440
	Fn27421(m, b1, i)
	a = m.M
	Fn27417(m, e, L, b1)
	a = m.M
	Fn27416(m, i, e, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, e, g)
	a = m.M
	b2 = b + 1600
	Fn27421(m, b2, i)
	a = m.M
	Fn27417(m, e, L, b2)
	a = m.M
	Fn27416(m, i, e, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, e, g)
	a = m.M
	Fn27421(m, b+1760, i)
	a = m.M
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 4294967296
	base.MemoryFill(m, b+84, int32(0), int32(76))
	ab = b + 2008
	ac = b + 1968
	W = b + 80
	X = b + 40
	a9 = 252
h:
	gC = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(ac))) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(X)+32))
	*(*int64)(unsafe.Add(a, uint32(ac)+32)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(W)+32))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = gQ
	aU = int32(*(*int8)(unsafe.Add(a, uint32(a9)+uint32(_consts[37]))))
	Fn27424(m, b+480, b+1928)
	a = m.M
	if 0 < aU {
		goto i
	}
	if 0 <= aU {
		goto d
	}
	b4 = b + 320
	bb = b + 480
	Fn27416(m, b4, bb, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, bb, g)
	a = m.M
	Fn27423(m, bb, b4, b+640+int32(uint32((0-aU)&254)>>1)*160)
	a = m.M
d:
	b5 = b + 480
	Fn27416(m, b, b5, f)
	a = m.M
	Fn27416(m, X, g, h)
	a = m.M
	Fn27416(m, W, h, f)
	a = m.M
	Fn27416(m, b+120, b5, g)
	a = m.M
	b6 = a9 - 1
	if b6 != -1 {
		a9 = b6
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+76))
	el = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ek - el
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ei - ej
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eg - eh
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ee - ef
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ec - ed
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ea - eb
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = d8 - d9
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = d6 - d7
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = d4 - d5
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d2 - d3
	b7 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bc = 24
	b9 = *(*int32)(unsafe.Add(a, uint32(b+bc)))
	ca = 20
	cb = *(*int32)(unsafe.Add(a, uint32(b+ca)))
	bd = 16
	cc = *(*int32)(unsafe.Add(a, uint32(b+bd)))
	cd = 12
	ce = *(*int32)(unsafe.Add(a, uint32(b+cd)))
	be = 8
	cf = *(*int32)(unsafe.Add(a, uint32(b+be)))
	bf = 4
	cg = *(*int32)(unsafe.Add(a, uint32(b+bf)))
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bh = 19
	o = 25
	p = 26
	ad = ((b7+(b8+(b9+(cb+(cc+(ce+(cf+(cg+(ch+int32(uint32(bg*bh+16777216)>>(uint(o)%32)))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32))>>(uint(o)%32))>>(uint(p)%32)+bg)>>(uint(o)%32)*bh + ch
	*(*uint8)(unsafe.Add(a, uint32(b+480))) = uint8(ad)
	bi = 2
	em = int32(uint32(ad) >> (uint(bd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+482))) = uint8(em)
	ci = 1
	en = int32(uint32(ad) >> (uint(be) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(en)
	bj = 5
	ae = cg + ad>>(uint(p)%32)
	eo = int32(uint32(ae) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+485))) = uint8(eo)
	bk = 6
	ep = int32(uint32(ae) >> (uint(bk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+484))) = uint8(ep)
	aV = 3
	eq = int32(uint32(ad)>>(uint(bc)%32))&aV | ae<<(uint(bi)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(eq)
	af = cf + ae>>(uint(o)%32)
	cj = 13
	er = int32(uint32(af) >> (uint(cj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+488))) = uint8(er)
	es = int32(uint32(af) >> (uint(bj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+487))) = uint8(es)
	et = af<<(uint(aV)%32) | int32(uint32(ae&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+486))) = uint8(et)
	ag = ce + af>>(uint(p)%32)
	eu = int32(uint32(ag) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+491))) = uint8(eu)
	ck = 10
	ev = int32(uint32(ag) >> (uint(aV) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+490))) = uint8(ev)
	cl = 21
	ew = ag<<(uint(bj)%32) | int32(uint32(af&65011712)>>(uint(cl)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+489))) = uint8(ew)
	ah = cc + ag>>(uint(o)%32)
	cm = 18
	ex = int32(uint32(ah) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+495))) = uint8(ex)
	ey = int32(uint32(ah) >> (uint(ck) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+494))) = uint8(ey)
	ez = int32(uint32(ah) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+493))) = uint8(ez)
	ai = cb + ah>>(uint(p)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+496))) = uint8(ai)
	eA = ah<<(uint(bk)%32) | int32(uint32(ag&33030144)>>(uint(bh)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+492))) = uint8(eA)
	eB = int32(uint32(ai) >> (uint(bd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+498))) = uint8(eB)
	eC = int32(uint32(ai) >> (uint(be) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+497))) = uint8(eC)
	aj = b9 + ai>>(uint(o)%32)
	eD = int32(uint32(aj) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+501))) = uint8(eD)
	eE = int32(uint32(aj) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+500))) = uint8(eE)
	eF = int32(uint32(ai)>>(uint(bc)%32))&ci | aj<<(uint(ci)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+499))) = uint8(eF)
	ak = b8 + aj>>(uint(p)%32)
	eG = int32(uint32(ak) >> (uint(cj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+504))) = uint8(eG)
	eH = int32(uint32(ak) >> (uint(bj) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+503))) = uint8(eH)
	eI = ak<<(uint(aV)%32) | int32(uint32(aj&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+502))) = uint8(eI)
	al = b7 + ak>>(uint(o)%32)
	eJ = int32(uint32(al) >> (uint(cd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+507))) = uint8(eJ)
	eK = int32(uint32(al) >> (uint(bf) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+506))) = uint8(eK)
	eL = al<<(uint(bf)%32) | int32(uint32(ak&31457280)>>(uint(cl)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+505))) = uint8(eL)
	aW = bg + al>>(uint(p)%32)
	eM = int32(uint32(aW) >> (uint(ck) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+510))) = uint8(eM)
	eN = int32(uint32(aW) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+509))) = uint8(eN)
	eO = int32(uint32(aW&33292288) >> (uint(cm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+511))) = uint8(eO)
	eP = aW<<(uint(bk)%32) | int32(uint32(al&66060288)>>(uint(ca)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+508))) = uint8(eP)
	cn = 0
	eQ = m.G0
	q = eQ - 16
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(cn)
	bl = cn
j:
	aX = b + 480 + bl
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	eT = eR | eS
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(eT)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aX+1))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	eW = eU | eV
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(eW)
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aX+2))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	eZ = eX | eY
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+3))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	e2 = e0 | e1
	*(*uint8)(unsafe.Add(a, uint32(q)+15)) = uint8(e2)
	co = bl + 4
	if 32 != co {
		bl = co
		goto j
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	cp = *(*int32)(unsafe.Add(a, uint32(b+672)))
	cq = *(*int32)(unsafe.Add(a, uint32(b+668)))
	cr = 24
	cs = *(*int32)(unsafe.Add(a, uint32(b+664)))
	ct = *(*int32)(unsafe.Add(a, uint32(b+660)))
	cu = 16
	cv = *(*int32)(unsafe.Add(a, uint32(b+656)))
	cw = *(*int32)(unsafe.Add(a, uint32(b+652)))
	cx = 8
	cy = *(*int32)(unsafe.Add(a, uint32(b+648)))
	cz = 4
	cA = *(*int32)(unsafe.Add(a, uint32(b+644)))
	cB = *(*int32)(unsafe.Add(a, uint32(b+640)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+676)))
	bn = 19
	r = 25
	s = 26
	am = ((cp+(cq+(cs+(ct+(cv+(cw+(cy+(cA+(cB+int32(uint32(bm*bn+16777216)>>(uint(r)%32)))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32))>>(uint(r)%32))>>(uint(s)%32)+bm)>>(uint(r)%32)*bn + cB
	*(*uint8)(unsafe.Add(a, uint32(b+480))) = uint8(am)
	bo = 2
	e4 = int32(uint32(am) >> (uint(cu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+482))) = uint8(e4)
	cC = 1
	e5 = int32(uint32(am) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(e5)
	bp = 5
	an = cA + am>>(uint(s)%32)
	e6 = int32(uint32(an) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b+485))) = uint8(e6)
	bq = 6
	e7 = int32(uint32(an) >> (uint(bq) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+484))) = uint8(e7)
	aY = 3
	e8 = int32(uint32(am)>>(uint(cr)%32))&aY | an<<(uint(bo)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(e8)
	ao = cy + an>>(uint(r)%32)
	cD = 13
	e9 = int32(uint32(ao) >> (uint(cD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+488))) = uint8(e9)
	fa = int32(uint32(ao) >> (uint(bp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+487))) = uint8(fa)
	fb = ao<<(uint(aY)%32) | int32(uint32(an&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b+486))) = uint8(fb)
	ap = cw + ao>>(uint(s)%32)
	fc = int32(uint32(ap) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b+491))) = uint8(fc)
	cE = 10
	fd = int32(uint32(ap) >> (uint(aY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+490))) = uint8(fd)
	cF = 21
	fe = ap<<(uint(bp)%32) | int32(uint32(ao&65011712)>>(uint(cF)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+489))) = uint8(fe)
	aq = cv + ap>>(uint(r)%32)
	cG = 18
	ff = int32(uint32(aq) >> (uint(cG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+495))) = uint8(ff)
	fg = int32(uint32(aq) >> (uint(cE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+494))) = uint8(fg)
	fh = int32(uint32(aq) >> (uint(bo) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+493))) = uint8(fh)
	ar = ct + aq>>(uint(s)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+496))) = uint8(ar)
	fi = aq<<(uint(bq)%32) | int32(uint32(ap&33030144)>>(uint(bn)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+492))) = uint8(fi)
	fj = int32(uint32(ar) >> (uint(cu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+498))) = uint8(fj)
	fk = int32(uint32(ar) >> (uint(cx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+497))) = uint8(fk)
	as = cs + ar>>(uint(r)%32)
	fl = int32(uint32(as) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b+501))) = uint8(fl)
	fm = int32(uint32(as) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b+500))) = uint8(fm)
	fn = int32(uint32(ar)>>(uint(cr)%32))&cC | as<<(uint(cC)%32)
	*(*uint8)(unsafe.Add(a, uint32(b+499))) = uint8(fn)
	at = cq + as>>(uint(s)%32)
	fo = int32(uint32(at) >> (uint(cD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+504))) = uint8(fo)
	fp = int32(uint32(at) >> (uint(bp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+503))) = uint8(fp)
	fq = at<<(uint(aY)%32) | int32(uint32(as&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b+502))) = uint8(fq)
	au = cp + at>>(uint(r)%32)
	fr = int32(uint32(au) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b+507))) = uint8(fr)
	fs = int32(uint32(au) >> (uint(cz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+506))) = uint8(fs)
	ft = au<<(uint(cz)%32) | int32(uint32(at&31457280)>>(uint(cF)%32))
	*(*uint8)(unsafe.Add(a, uint32(b+505))) = uint8(ft)
	aZ = bm + au>>(uint(s)%32)
	fu = int32(uint32(aZ) >> (uint(cE) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+510))) = uint8(fu)
	fv = int32(uint32(aZ) >> (uint(bo) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+509))) = uint8(fv)
	fw = int32(uint32(aZ&33292288) >> (uint(cG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b+511))) = uint8(fw)
	fx = aZ<<(uint(bq)%32) | int32(uint32(au&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b+508))) = uint8(fx)
	cH = 0
	fy = m.G0
	t = fy - 16
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(cH)
	br = cH
k:
	a0 = b + 480 + br
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	fB = fz | fA
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(fB)
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(a0+1))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	fE = fC | fD
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(fE)
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(a0+2))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	fH = fF | fG
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(fH)
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(a0+3))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	fK = fI | fJ
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(fK)
	cI = br + 4
	if 32 != cI {
		br = cI
		goto k
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	m.G0 = b + 2048
	if int32(uint32(e3-1)>>31)&int32(uint32(fL-1)>>31) == 0 {
		a3 = a7
		goto b
	}
	u = 0
	bs = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u - bs
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u - cJ
	bt = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u - bt
	cK = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u - cK
	bu = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u - bu
	cL = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u - cL
	bv = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u - bv
	cM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u - cM
	bw = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u - bw
	F = 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c))) = F - cN
	Fn27414(m, c, c)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = base.I64_extend_i32_s(cO)
	aE = base.I64_extend_i32_s(bu << (uint(F) % 32))
	v = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	w = base.I64_extend_i32_s(cK)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = base.I64_extend_i32_s(cP)
	x = base.I64_extend_i32_s(cL)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = base.I64_extend_i32_s(cQ)
	aF = base.I64_extend_i32_s(bv << (uint(F) % 32))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = base.I64_extend_i32_s(cR)
	y = base.I64_extend_i32_s(cM)
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = base.I64_extend_i32_s(cS)
	aH = base.I64_extend_i32_s(bw << (uint(F) % 32))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = base.I64_extend_i32_s(cT)
	z = base.I64_extend_i32_s(cN + F)
	cU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = 19
	T = base.I64_extend_i32_s(cU * j)
	aI = base.I64_extend_i32_s(bs << (uint(F) % 32))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = base.I64_extend_i32_s(cV * j)
	A = base.I64_extend_i32_s(cJ)
	cW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = base.I64_extend_i32_s(cW * j)
	aJ = base.I64_extend_i32_s(bt << (uint(F) % 32))
	aK = base.I64_extend_i32_s(bu)
	aL = base.I64_extend_i32_s(bv)
	aM = base.I64_extend_i32_s(bw)
	Z = base.I64_extend_i32_s(cT * j)
	aN = base.I64_extend_i32_s(bs)
	aO = base.I64_extend_i32_s(bt)
	aP = base.I64_extend_i32_s(cS * j)
	dg = H*aF + v*x + y*N + S*aH + z*Y + aP*aI + A*Z + T*aJ + O*w + I*aE
	U = 33554432
	dh = dg + U
	V = 26
	di = x*H + v*aK + N*aL + y*S + Y*aM + z*aG + Z*aN + A*T + O*aO + I*w + dh>>(uint(V)%64)
	aQ = 16777216
	dj = di + aQ
	aR = 25
	dk = H*aE + v*w + N*x + S*aF + Y*y + aG*aH + a4*z + T*aI + O*A + I*aJ + dj>>(uint(aR)%64)
	dl = dk + U
	aS = 4227858432
	gR = dk - dl&aS
	*(*uint32)(unsafe.Add(a, uint32(c)+72)) = uint32(gR)
	bE = base.I64_extend_i32_s(cQ * j)
	a5 = base.I64_extend_i32_s(cR * j)
	dm = base.I64_extend_i32_s(cP * j)
	dn = base.I64_extend_i32_s(cO*j)*aI + v*z + A*dm + bE*aJ + w*a5 + aE*aP + x*Z + T*aF + O*y + I*aH
	do = dn + U
	dp = z*H + v*aM + dm*aN + A*bE + a5*aO + w*aP + Z*aK + x*T + O*aL + I*y + do>>(uint(V)%64)
	dq = dp + aQ
	dr = H*aH + v*y + z*N + bE*aI + a5*A + aJ*aP + w*Z + T*aE + O*x + I*aF + dq>>(uint(aR)%64)
	ds = dr + U
	gS = dr - ds&aS
	*(*uint32)(unsafe.Add(a, uint32(c)+56)) = uint32(gS)
	bF = base.I64_extend_i32_s(cU)
	dt = w*H + v*aO + N*aK + x*S + Y*aL + y*aG + aM*a4 + bF*z + O*aN + I*A + dl>>(uint(V)%64)
	du = dt + aQ
	aT = 4261412864
	gT = dt - du&aT
	*(*uint32)(unsafe.Add(a, uint32(c)+76)) = uint32(gT)
	dv = y*H + v*aL + N*aM + z*S + a5*aN + A*aP + Z*aO + w*T + O*aK + I*x + ds>>(uint(V)%64)
	dw = dv + aQ
	gU = dv - dw&aT
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(gU)
	dx = base.I64_extend_i32_s(cV)
	dy = H*aJ + v*A + w*N + S*aE + x*Y + aF*aG + y*a4 + bF*aH + dx*z + I*aI + du>>(uint(aR)%64)
	dz = dy + U
	gV = dy - dz&aS
	*(*uint32)(unsafe.Add(a, uint32(c)+80)) = uint32(gV)
	dA = -67108864
	dB = dg - dh&dA + dw>>(uint(aR)%64)
	dC = dB + U
	gW = di - dj&aT + int64(uint64(dC)>>(uint(V)%64))
	*(*uint32)(unsafe.Add(a, uint32(c)+68)) = uint32(gW)
	gX = dB - dC&aS
	*(*uint32)(unsafe.Add(a, uint32(c)+64)) = uint32(gX)
	dD = A*H + v*aN + N*aO + w*S + Y*aK + x*aG + aL*a4 + y*bF + dx*aM + base.I64_extend_i32_s(cW)*z + dz>>(uint(V)%64)
	dE = dD + aQ
	gY = dD - dE&aT
	*(*uint32)(unsafe.Add(a, uint32(c)+84)) = uint32(gY)
	dF = dn - do&dA + dE>>(uint(aR)%64)*19
	dG = dF + U
	gZ = dp - dq&aT + int64(uint64(dG)>>(uint(V)%64))
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(gZ)
	g0 = dF - dG&aS
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(g0)
	cX = *(*int32)(unsafe.Add(a, uint32(c+80)))
	cY = *(*int32)(unsafe.Add(a, uint32(c+76)))
	bx = 24
	cZ = *(*int32)(unsafe.Add(a, uint32(c+72)))
	c0 = 20
	c1 = *(*int32)(unsafe.Add(a, uint32(c+68)))
	c2 = 16
	c3 = *(*int32)(unsafe.Add(a, uint32(c+64)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c+60)))
	c5 = 8
	c6 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	c7 = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(c+52)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	by = *(*int32)(unsafe.Add(a, uint32(c+84)))
	k = 25
	l = 26
	av = ((cX+(cY+(cZ+(c1+(c3+(c4+(c6+(c8+(c9+int32(uint32(by*j+16777216)>>(uint(k)%32)))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32)+by)>>(uint(k)%32)*j + c9
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(av)
	bz = 2
	bC = 18
	fM = int32(uint32(av) >> (uint(c2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+bC))) = uint8(fM)
	fN = int32(uint32(av) >> (uint(c5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+17))) = uint8(fN)
	bA = 5
	bD = 21
	aw = c8 + av>>(uint(l)%32)
	fO = int32(uint32(aw) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(d+bD))) = uint8(fO)
	bB = 6
	fP = int32(uint32(aw) >> (uint(bB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+c0))) = uint8(fP)
	a1 = 3
	fQ = int32(uint32(av)>>(uint(bx)%32))&a1 | aw<<(uint(bz)%32)
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(fQ)
	ax = c6 + aw>>(uint(k)%32)
	da = 13
	fR = int32(uint32(ax) >> (uint(da) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+bx))) = uint8(fR)
	de = 23
	fS = int32(uint32(ax) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+de))) = uint8(fS)
	df = 22
	fT = ax<<(uint(a1)%32) | int32(uint32(aw&29360128)>>(uint(df)%32))
	*(*uint8)(unsafe.Add(a, uint32(d+df))) = uint8(fT)
	ay = c4 + ax>>(uint(l)%32)
	fU = int32(uint32(ay) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(d+27))) = uint8(fU)
	db = 10
	fV = int32(uint32(ay) >> (uint(a1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(fV)
	fW = ay<<(uint(bA)%32) | int32(uint32(ax&65011712)>>(uint(bD)%32))
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(fW)
	az = c3 + ay>>(uint(k)%32)
	fX = int32(uint32(az) >> (uint(bC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+31))) = uint8(fX)
	fY = int32(uint32(az) >> (uint(db) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+30))) = uint8(fY)
	fZ = int32(uint32(az) >> (uint(bz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+29))) = uint8(fZ)
	aA = c1 + az>>(uint(l)%32)
	*(*uint8)(unsafe.Add(a, uint32(d+32))) = uint8(aA)
	f0 = az<<(uint(bB)%32) | int32(uint32(ay&33030144)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(f0)
	f1 = int32(uint32(aA) >> (uint(c2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+34))) = uint8(f1)
	f2 = int32(uint32(aA) >> (uint(c5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+33))) = uint8(f2)
	aB = cZ + aA>>(uint(k)%32)
	f3 = int32(uint32(aB) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(d+37))) = uint8(f3)
	f4 = int32(uint32(aB) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(d+36))) = uint8(f4)
	f5 = int32(uint32(aA)>>(uint(bx)%32))&F | aB<<(uint(F)%32)
	*(*uint8)(unsafe.Add(a, uint32(d+35))) = uint8(f5)
	aC = cY + aB>>(uint(l)%32)
	f6 = int32(uint32(aC) >> (uint(da) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+40))) = uint8(f6)
	f7 = int32(uint32(aC) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+39))) = uint8(f7)
	f8 = aC<<(uint(a1)%32) | int32(uint32(aB&58720256)>>(uint(de)%32))
	*(*uint8)(unsafe.Add(a, uint32(d+38))) = uint8(f8)
	aD = cX + aC>>(uint(k)%32)
	f9 = int32(uint32(aD) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(d+43))) = uint8(f9)
	ga = int32(uint32(aD) >> (uint(c7) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+42))) = uint8(ga)
	gb = aD<<(uint(c7)%32) | int32(uint32(aC&31457280)>>(uint(bD)%32))
	*(*uint8)(unsafe.Add(a, uint32(d+41))) = uint8(gb)
	a2 = by + aD>>(uint(l)%32)
	gc = int32(uint32(a2) >> (uint(db) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+46))) = uint8(gc)
	gd = int32(uint32(a2) >> (uint(bz) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+45))) = uint8(gd)
	ge = int32(uint32(a2&33292288) >> (uint(bC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+47))) = uint8(ge)
	gf = a2<<(uint(bB)%32) | int32(uint32(aD&66060288)>>(uint(c0)%32))
	*(*uint8)(unsafe.Add(a, uint32(d+44))) = uint8(gf)
	a3 = u
b:
	m.G0 = c + 256
	if a3 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	gk = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(gk)
	gl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gl&64 != 0 {
		goto m
	}
	dc = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dc
c:
	m.G0 = B + 16
	return
a:
	return
e:
	dL = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn6476(m, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto c
f:
	dO = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9536(m, dO, 1, 8747713, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto c
i:
	b3 = b + 320
	ba = b + 480
	Fn27416(m, b3, ba, f)
	a = m.M
	Fn27416(m, C, g, h)
	a = m.M
	Fn27416(m, D, h, f)
	a = m.M
	Fn27416(m, E, ba, g)
	a = m.M
	Fn27417(m, ba, b3, b+640+int32(uint32(aU&254)>>1)*160)
	a = m.M
	goto d
l:
	Fn9438(m, d)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, _consts[38]))
	gi = Fn9980(m, gh, 8924789, 0)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto c
m:
	dc = 6
	goto n
}
func Fn9360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, dq, o, B, dr, aG, ac, K, C, aH, ad, aI, aJ, ae, t, ds int32
	var aK, b, aL, aM, aN, aO, aP, e, L, i, f, u, af, h, aQ, aR int32
	var aS, aT, aU, aV, dt, aW, aX, aY, ag, aZ, a0, a1, a2, a3, a4, du int32
	var dv, dw, dx, a5, a6, a7, s, a8, dy, dz, ah, ai, dA, a9, aj, ba int32
	var N, O, dB, bb, dC, dD, bc, ak, bd, al, P, dE, dF, k, dG, be int32
	var dH, bf, dI, dJ, dK, bg, bh, bi, bj, Q, v, dL, dM, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, dN, dO, bt, bu, bv, bw, bx, dP, by, bz int32
	var dQ, dR, bA, bB, bC, bD, bE, bF, dS, dT, dU, bG, bH, bI, bJ, bK int32
	var dV, dW, bL, bM, bN, bO, bP, bQ, dX, dY, bR, bS, bT, bU, bV, bW int32
	var dZ, d0, d1, d2, bX, am, bY, d3, d4, an, R, bZ, d5, d6, d7, b0 int32
	var b1, ao, b2, b3, d8, d9, b4, b5, b6, b7, b8, b9, ca, ea, eb, ec int32
	var ed, ee, cb, cc, c, d, cd, ap, aq, ef, D, E, S, eg, eh, ce int32
	var w, cf, ei, cg, ch, ci, cj, ck, cl, ar, cm, cn, co, as, cp, cq int32
	var cr, at, cs, ej, ct, au, x, F, cu, av, cv, cw, aw, y, ek, cx int32
	var j, cy, ax, el, G, T, U, em, cz, en, cA, p, V, ay, eo, W int32
	var cB, cC, ep, l, g, az, cD, eq, z, cE, cF, n, cG, cH, er, es int32
	var et, eu, ev, ew, ex, cI, ey, ez, eA, eB, cJ, cK, eC, eD, cL, eE int32
	var eF, cM, eG, eH, eI, cN, eJ, eK, eL, cO, eM, eN, eO, eP, cP, X int32
	var eQ, cQ, H, eR, cR, aA, Y, I, cS, aB, cT, cU, aC, A, eS, cV int32
	var J, cW, cX, cY, eT, eU, Z, aa, cZ, eV, eW, eX, eY, eZ, aD, c0 int32
	var c1, c2, e0, e1, e2, e3, e4, c3, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, c4, q, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, r, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, aE int64
	var dp, aF int64
	_, _ = dr, dy
	ab = 0
	dq = m.G0
	o = dq - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = l2 & 1090519040
	B = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	dr = base.B2i32(uint32(B) < 1073741824)
	if uint32(B) < 1073741824 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(o))) = 4
	Fn11865(m, 1, 9228332, o)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 4
	Fn11865(m, 1, 9228332, o+32)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 56
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = au
	Fn11865(m, 1, 9228332, o+16)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if uint32(B) < 1073741824 {
		goto p
	}
	aG = 1073741824
q:
	ac = aG << 2
	K = (ac + 4) & -8
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(K) <= uint32(aH-ad) {
		goto r
	}
	aI = K + 16
	aJ = aH - C
	if uint32(aJ) < uint32(aI) {
		goto s
	}
	ae = aJ
t:
	t = Fn9485(m, ae)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + ae
	aK = t + 16
	*(*int32)(unsafe.Add(a, uint32(t))) = aK + K
	b = aK
u:
	if ac != 0 {
		goto v
	}
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = b
	aM = 0
	aN = base.B2i32(aL == aM)
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aO == aM {
		goto x
	}
	aP = l2 & 1073741824
	e = aN
	L = aO
	i = 0
	f = ab
y:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	af = i * 28
	h = u + af
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	switch aQ - 42 {
	case 0:
		goto z
	case 1, 2, 4, 5, 109, 110, 127, 156, 161, 166:
		goto A
	default:
		c = e
		d = f
	case 18, 88, 89:
		goto B
	case 19, 27:
		goto C
	case 20, 69, 119, 159:
		goto D
	case 21, 22:
		goto E
	case 28:
		goto F
	case 31:
		goto G
	case 32, 38, 41, 44, 47, 50, 53, 72:
		goto H
	case 35, 83:
		goto I
	case 36, 84:
		goto J
	case 59:
		goto K
	case 60, 61:
		goto L
	case 65:
		goto M
	case 66, 155:
		goto N
	case 85:
		goto O
	case 87:
		goto P
	case 97, 118, 124:
		ag = f
		goto h
	case 120:
		goto Q
	case 121:
		goto R
	case 130:
		goto S
	case 145, 146, 153:
		goto T
	}
a:
	cd = i + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(cd) < uint32(ap) {
		e = c
		L = ap
		i = cd
		f = d
		goto y
	}
	aq = 0
	if l2&33554432 == aq {
		D = c
		E = aq
		S = d
		goto e
	}
	if ap == 0 {
		D = c
		E = aq
		S = d
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)))
	D = c
	E = base.B2i32(1 < uint32(ef))
	S = d
e:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if eg != 0 {
		goto U
	}
	ct = D
V:
	au = ct + E
	*(*int32)(unsafe.Add(a, uint32(l3))) = au
	do = base.I64_extend_i32_u(au) * 56
	if base.I32_wrap_i64(int64(uint64(do)>>32)) != 0 {
		goto o
	}
	x = base.I32_wrap_i64(do)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, uint32(F)+4))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(x) <= uint32(cu-av) {
		goto W
	}
	cv = x + 16
	cw = cu - F
	if uint32(cw) < uint32(cv) {
		goto X
	}
	aw = cw
Y:
	y = Fn9485(m, aw)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aw + y
	cx = y + 16
	*(*int32)(unsafe.Add(a, uint32(y))) = cx + x
	j = cx
Z:
	if x != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	if E != 0 {
		goto ac
	}
	ax = -1
ad:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if el == 0 {
		goto ae
	}
	G = ax
	T = 0
	U = b
af:
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if em != 0 {
		goto ag
	}
	V = G
ah:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	ay = T + 1
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(ay) < uint32(eo) {
		G = V
		T = ay
		U = U + 4
		goto af
	}
	W = V
	cB = ay
ai:
	cC = j + W*56
	ep = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = cB - ep
	if 0 <= W {
		goto aj
	}
ak:
	e6 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = e6 | S
	Fn9358(m, l1, l3, 0)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto c
	}
	m.G0 = o + 48
	return
p:
	aG = B
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = K + ad
	b = ad
	goto u
s:
	ae = aI
	goto t
c:
	return
v:
	base.MemoryFill(m, b, int32(0), ac)
	goto w
x:
	D = aN
	E = ab
	S = ab
	goto e
i:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if ed == 197 {
		goto al
	}
am:
	cb = b + i<<2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc + 1
	c = e + base.B2i32(cc == 0)
	d = f | 32
	goto a
F:
	ec = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ec != 2 {
		c = e
		d = f
		goto a
	}
	goto i
O:
	eb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if eb != 1 {
		goto i
	}
	c = e
	d = f
	goto a
L:
	c = e
	d = f | 1024
	goto a
K:
	c = e
	d = f | 2048
	goto a
S:
	c = e
	d = f | 4
	goto a
H:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ca&4 != 0 {
		goto an
	}
	if ca&10 == 0 {
		c = e
		d = f
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = e
	d = f | base.B2i32(ea == 0)
	goto a
T:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if dZ&2 != 0 {
		goto ao
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = d1 + d2<<4
ap:
	am = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if bY != 0 {
		goto aq
	}
	b3 = e
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d9 = base.I32_div_s(d8+af, int32(7))
	b4 = b + d9
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5 + b6
	b7 = b + i<<2 + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8 + b6
	b9 = 0
	c = base.B2i32(b8 == b9) + (b3 + base.B2i32(b5 == b9))
	d = f
	goto a
I:
	dX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dY = base.I32_div_s(dX-u, int32(7))
	bR = b + dY
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS + bT
	bU = b + i<<2 + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV + bT
	bW = 0
	c = base.B2i32(bV == bW) + (e + base.B2i32(bS == bW))
	d = f
	goto a
J:
	dV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dW = base.I32_div_s(dV+i*28, int32(7))
	bL = b + dW
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM + bN
	bO = b + i<<2 + 4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP + bN
	bQ = 0
	c = base.B2i32(bP == bQ) + (e + base.B2i32(bM == bQ))
	d = f
	goto a
M:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if dS&1 == 0 {
		goto as
	}
	bI = e
at:
	bJ = b + i<<2 + 4
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK + 1
	c = bI + base.B2i32(bK == 0)
	d = f
	goto a
A:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dR = base.I32_div_s(dQ-u, int32(7))
	bA = b + dR
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB + bC
	bD = b + i<<2 + 4
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE + bC
	bF = 0
	c = base.B2i32(bE == bF) + (e + base.B2i32(bB == bF))
	d = f
	goto a
z:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dO = base.I32_div_s(dN-u, int32(7))
	bt = b + dO
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu + bv
	bw = e + base.B2i32(bu == 0)
	bx = i + bv
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(dP) <= uint32(bx) {
		c = bw
		d = f
		goto a
	}
	by = b + bx<<2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz + 1
	c = bw + base.B2i32(bz == 0)
	d = f
	goto a
R:
	bq = i + 1
	if uint32(L) <= uint32(bq) {
		c = e
		d = f
		goto a
	}
	br = b + bq<<2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs + 1
	c = e + base.B2i32(bs == 0)
	d = f
	goto a
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dM = base.I32_div_s(dL-u, int32(7))
	bk = b + dM
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl + bm
	bn = b + i<<2 + 4
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo + bm
	bp = 0
	c = base.B2i32(bo == bp) + (e + base.B2i32(bl == bp))
	d = f
	goto a
C:
	a4 = *(*int32)(unsafe.Add(a, _consts[39]))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if du&2 != 0 {
		goto au
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = dw + dx<<4
av:
	if aQ == 69 {
		goto aw
	}
	a6 = 0
ax:
	a7 = a5 + a6
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a8 == 0 {
		goto ay
	}
	ah = a8
az:
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai+(dA|ah)<<2)))
	if a9 == -1 {
		goto aA
	}
	aj = a9 + ai
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if ba == s {
		al = aj
		goto j
	}
	N = aj
	O = ba
aB:
	dB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dB != ah {
		goto f
	}
	if O == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bb != dC {
		goto f
	}
	dD = Fn27942(m, O+16, s+16, bb)
	a = m.M
	if dD == 0 {
		al = N
		goto j
	}
f:
	bc = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bc == -1 {
		goto aC
	}
	ak = bc + ai
	bd = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bd != s {
		N = ak
		O = bd
		goto aB
	}
	al = ak
j:
	P = al
k:
	if P == 0 {
		c = e
		d = f
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(P)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if dF != 1 {
		c = e
		d = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	dG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch dG - 7 {
	case 0:
		goto aD
	default:
		Q = 0
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 9:
		goto aH
	}
g:
	v = Q
d:
	c = e
	d = v | f
	goto a
P:
	c = e
	d = f | 2
	goto a
B:
	a1 = f | 2
	if aP == 0 {
		c = e
		d = a1
		goto a
	}
	a2 = b + i<<2 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 + 1
	c = e + base.B2i32(a3 == 0)
	d = a1
	goto a
h:
	if aP == 0 {
		c = e
		d = ag
		goto a
	}
	aZ = b + i<<2 + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 + 1
	c = e + base.B2i32(a0 == 0)
	d = ag
	goto a
G:
	ag = f | 1
	goto h
N:
	dt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if dt == 1 {
		c = e
		d = f
		goto a
	}
	aW = i + 1
	if uint32(L) <= uint32(aW) {
		c = e
		d = f
		goto a
	}
	aX = b + aW<<2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY + 1
	c = e + base.B2i32(aY == 0)
	d = f
	goto a
D:
	aT = i + 1
	if uint32(L) <= uint32(aT) {
		c = e
		d = f
		goto a
	}
	aU = b + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + 1
	c = e + base.B2i32(aV == 0)
	d = f
	goto a
E:
	if l2&16777216 == 0 {
		c = e
		d = f
		goto a
	}
	aR = b + i<<2 + 4
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS + 1
	c = e + base.B2i32(aS == 0)
	d = f
	goto a
au:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = dv
	goto av
aw:
	a6 = 32
	goto ax
ay:
	dy = Fn11765(m, s)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ah = dz
	goto az
aA:
	P = 0
	goto k
aC:
	P = 0
	goto k
l:
	v = 0
	goto d
aI:
	c4 = 7382928537225225588
	q = *(*int64)(unsafe.Add(a, uint32(k)+16))
	c5 = 56
	c6 = 65280
	c7 = 40
	c8 = 16711680
	c9 = 24
	da = 4278190080
	db = 8
	dc = q<<(uint(c5)%64) | q&c6<<(uint(c7)%64) | (q&c8<<(uint(c9)%64) | q&da<<(uint(db)%64)) | (int64(uint64(q)>>(uint(db)%64))&da | int64(uint64(q)>>(uint(c9)%64))&c8 | (int64(uint64(q)>>(uint(c7)%64))&c6 | int64(uint64(q)>>(uint(c5)%64))))
	if dc == c4 {
		goto aJ
	}
	dm = dc
	dn = c4
aK:
	if uint64(dm) < uint64(dn) {
		goto aL
	}
	bh = 1
aM:
	bi = bh
aN:
	if bi != 0 {
		goto aO
	}
	bj = 4
aP:
	Q = bj
	goto g
aF:
	fh = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(k+24))))
	if fh^8387223540435154278|(fi^1735549279) == 0 {
		goto aQ
	}
	bg = 0
aR:
	v = bg
	goto d
aG:
	ff = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fg = *(*int64)(unsafe.Add(a, uint32(k+21)))
	if ff^7887331678378423654|(fg^8315740999501313390) != 0 {
		goto aI
	}
	v = 4
	goto d
aE:
	fd = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fe = *(*int64)(unsafe.Add(a, uint32(k+19)))
	v = base.B2i32(fd^7162263159186809444|(fe^7310597164893758815) == 0)
	goto d
aH:
	fb = *(*int64)(unsafe.Add(a, uint32(k)+16))
	fc = *(*int64)(unsafe.Add(a, uint32(k+24)))
	if fb^7594869303379518823|(fc^8318818622741177710) != 0 {
		goto l
	}
	v = 1
	goto d
aD:
	be = 1
	dH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bf = k + 19
	dI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dH^1920235621|(dI^1952670066) == 0 {
		Q = be
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dJ^1886220131|(dK^1952670064) == 0 {
		Q = be
		goto g
	}
	goto l
aQ:
	bg = 4
	goto aR
aJ:
	dd = 7450489111559956339
	r = *(*int64)(unsafe.Add(a, uint32(k+21)))
	de = 56
	df = 65280
	dg = 40
	dh = 16711680
	di = 24
	dj = 4278190080
	dk = 8
	dl = r<<(uint(de)%64) | r&df<<(uint(dg)%64) | (r&dh<<(uint(di)%64) | r&dj<<(uint(dk)%64)) | (int64(uint64(r)>>(uint(dk)%64))&dj | int64(uint64(r)>>(uint(di)%64))&dh | (int64(uint64(r)>>(uint(dg)%64))&df | int64(uint64(r)>>(uint(de)%64))))
	if dl == dd {
		bi = 0
		goto aN
	}
	dm = dl
	dn = dd
	goto aK
aL:
	bh = -1
	goto aM
aO:
	bj = 0
	goto aP
as:
	dT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dU = base.I32_div_s(dT-u, int32(7))
	bG = b + dU
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH + 1
	bI = e + base.B2i32(bH == 0)
	goto at
ao:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = d0
	goto ap
aq:
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	an = e
	R = d4
	bZ = bY
aS:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if d5 != 0 {
		goto aT
	}
	ao = an
aU:
	b2 = bZ - 1
	if b2 != 0 {
		an = ao
		R = R + (d3<<1&8 ^ 24)
		bZ = b2
		goto aS
	}
	b3 = ao
	goto ar
aT:
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	d7 = base.I32_div_s(d6+af, int32(7))
	b0 = b + d7
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 + 1
	ao = an + base.B2i32(b1 == 0)
	goto aU
an:
	c = e
	d = f | 1
	goto a
al:
	ee = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if ee == 1 {
		c = e
		d = f
		goto a
	}
	goto am
U:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ce = D
	w = eh
	cf = 0
aV:
	ei = *(*int32)(unsafe.Add(a, uint32(w)))
	cg = b + ei<<2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch + 1
	ci = ce + base.B2i32(ch == 0)
	cj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cj != 0 {
		goto aW
	}
	ar = ci
aX:
	cm = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cm != 0 {
		goto aY
	}
	as = ar
aZ:
	cp = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cp != 0 {
		goto a0
	}
	at = as
a1:
	cs = cf + 1
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if uint32(cs) < uint32(ej) {
		ce = at
		w = w + 16
		cf = cs
		goto aV
	}
	ct = at
	goto V
aW:
	ck = b + cj<<2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl + 1
	ar = ci + base.B2i32(cl == 0)
	goto aX
aY:
	cn = b + cm<<2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co + 1
	as = ar + base.B2i32(co == 0)
	goto aZ
a0:
	cq = b + cp<<2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr + 1
	at = as + base.B2i32(cr == 0)
	goto a1
W:
	*(*int32)(unsafe.Add(a, uint32(F))) = x + av
	j = av
	goto Z
X:
	aw = cv
	goto Y
aa:
	base.MemoryFill(m, j, int32(0), x)
	goto ab
ac:
	aE = -1
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aE
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cy
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = dp
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = aE
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 48
	ax = cy
	goto ad
ae:
	W = ax
	cB = 0
	goto ai
ag:
	if 0 <= G {
		goto a2
	}
a3:
	cA = G + 1
	p = j + cA*56
	aF = -1
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aF
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(p))) = p + 48
	V = cA
	goto ah
a2:
	cz = j + G*56
	en = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = T - en
	goto a3
aj:
	l = 0
a4:
	g = j + l*56
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if az == 0 {
		goto a5
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = 28
	n = z + cE*cF + az*cF
	cG = n - 4
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	switch cH - 42 {
	case 0:
		goto a6
	case 1, 2, 4, 5, 109, 110, 127, 156, 161, 166:
		goto a7
	default:
	case 20, 66, 69, 119, 121, 155, 159:
		goto b
	case 35, 83:
		goto a8
	case 36, 84:
		goto a9
	case 65:
		goto ba
	case 120:
		goto bb
	case 145, 146, 153:
		goto bc
	}
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c3
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = l + c3
b:
	if W != l {
		l = l + 1
		goto a4
	}
	goto ak
a5:
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cD
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = l + cD
	goto b
bc:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if eM&2 != 0 {
		goto bd
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	eP = *(*int32)(unsafe.Add(a, uint32(n-20)))
	cP = eO + eP<<4
be:
	X = *(*int32)(unsafe.Add(a, uint32(cP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if cH == 195 {
		goto bf
	}
	cQ = 2
bg:
	H = eQ + cQ
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	eR = base.B2i32(uint32(H) < 1073741824)
	if eR == 0 {
		goto n
	}
	if uint32(H) < 1073741824 {
		goto bh
	}
	cR = 1073741824
bi:
	aA = cR << 2
	Y = (aA + 4) & -8
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	cS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(Y) <= uint32(cS-aB) {
		goto bj
	}
	cT = Y + 16
	cU = cS - I
	if uint32(cU) < uint32(cT) {
		goto bk
	}
	aC = cU
bl:
	A = Fn9485(m, aC)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = A + aC
	cV = A + 16
	*(*int32)(unsafe.Add(a, uint32(A))) = cV + Y
	J = cV
bm:
	cW = 0
	if aA != 0 {
		goto bn
	}
bo:
	cX = n - 28
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	cY = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if cY != 0 {
		goto bp
	}
	c1 = cW
bq:
	c2 = J + c1<<2
	e0 = *(*int32)(unsafe.Add(a, uint32(n-12)))
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	e2 = base.I32_div_s(cX+e0-e1, int32(7))
	e3 = *(*int32)(unsafe.Add(a, uint32(b+e2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = e3
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if e4 == 195 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c2+4))) = l + 1
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
	eJ = *(*int32)(unsafe.Add(a, uint32(n-24)))
	eK = base.I32_div_s(eJ-z, int32(7))
	eL = *(*int32)(unsafe.Add(a, uint32(b+eK)))
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = eL
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
	eG = *(*int32)(unsafe.Add(a, uint32(n-20)))
	eH = base.I32_div_s(eG-z, int32(7))
	eI = *(*int32)(unsafe.Add(a, uint32(b+eH)))
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(cN))) = eI
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
	eD = *(*int32)(unsafe.Add(a, uint32(n-12)))
	cL = 28
	eE = base.I32_div_s(eD+(az+cE)*cL-cL, int32(7))
	eF = *(*int32)(unsafe.Add(a, uint32(b+eE)))
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = eF
	goto b
ba:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(n-12))))
	if ey&1 == 0 {
		goto br
	}
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cK
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = l + cK
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
	ev = *(*int32)(unsafe.Add(a, uint32(n-20)))
	ew = base.I32_div_s(ev-z, int32(7))
	ex = *(*int32)(unsafe.Add(a, uint32(b+ew)))
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ex
	goto b
a6:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	es = *(*int32)(unsafe.Add(a, uint32(n-24)))
	et = base.I32_div_s(es-z, int32(7))
	eu = *(*int32)(unsafe.Add(a, uint32(b+et)))
	*(*int32)(unsafe.Add(a, uint32(er))) = eu
	goto b
br:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
	ez = *(*int32)(unsafe.Add(a, uint32(n-20)))
	eA = base.I32_div_s(ez-z, int32(7))
	eB = *(*int32)(unsafe.Add(a, uint32(b+eA)))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = l + 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eB
	goto b
bd:
	eN = *(*int32)(unsafe.Add(a, uint32(n-20)))
	cP = eN
	goto be
bf:
	cQ = 1
	goto bg
bh:
	cR = H
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(I))) = aB + Y
	J = aB
	goto bm
bk:
	aC = cT
	goto bl
bn:
	base.MemoryFill(m, J, int32(0), aA)
	goto bo
bp:
	eT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = eU
	aa = cW
	cZ = cY
bs:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(Z+8))))
	if eV != 0 {
		goto bt
	}
	aD = aa
bu:
	c0 = cZ - 1
	if c0 != 0 {
		Z = eT<<1&8 ^ 24 + Z
		aa = aD
		cZ = c0
		goto bs
	}
	c1 = aD
	goto bq
bt:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)))
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	eY = base.I32_div_s(cX+eW-eX, int32(7))
	eZ = *(*int32)(unsafe.Add(a, uint32(b+eY)))
	*(*int32)(unsafe.Add(a, uint32(J+aa<<2))) = eZ
	aD = aa + 1
	goto bu
}
func Fn11489(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, f, p, q, r, g, s, h, t, i, j, c, u, v int32
	var k, d, e, w, x, l int32
	_ = o
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if n&64 != 0 {
		goto e
	}
	l = l0
f:
	return l
e:
	o = 25636660
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if p&4 != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	i = *(*int32)(unsafe.Add(a, uint32(h+(t|b)<<2)))
	if i == -1 {
		d = f
		goto a
	}
	j = i
h:
	c = j + h
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != b {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto b
	}
	e = c
c:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	l = x
	goto f
a:
	e = d
	goto c
g:
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(b) < uint32(q) {
		goto i
	}
j:
	e = 0
	goto c
i:
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	g = r + b<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 0 {
		d = g
		goto a
	}
	goto j
d:
	d = f
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != -1 {
		j = k
		goto h
	}
	goto d
	goto d
}
func Fn13949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, cs, b, ct, n, aO, cu, cv, aP, cw, aQ, aR, cx, cy, cz, o int32
	var cA, cB, cC, aS, cD, cE, cF, aT, cG, z, cH, cI, aU, cJ, R, cK int32
	var S, cL, aV, cM, cN, aW, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, T, cZ, aX, c0, c1, c2, c3, U, aY, c4, c5, c6, c7, aZ, c8 int32
	var V, c9, da, db, a0, dc, dd, de, df, dg, a1, dh, p, di, dj, dk int32
	var a2, dl, a3, a4, dm, dn, do, dp, a5, dq, dr, W, ds, dt, i, du int32
	var dv, dw, dx, dy, a6, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, a7, dM, dN, dO, a8, X, Y, l, dP, dQ, dR, K, dS, dT int32
	var dU, a9, dV, dW, ba, dX, Z, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var bb, aa, d7, d8, bc, d9, A, ea, eb, ec, bd, ed, be, ee, ef, eg int32
	var eh, ei, ej, ek, el, ab, bf, em, en, eo, bg, ep, eq, er, w, es int32
	var et, eu, bh, ev, B, ew, j, bi, ex, ey, ez, eA, eB, C, h, eC int32
	var bj, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, bk, bl int32
	var eQ, eR, eS, eT, ac, eU, eV, bm, eW, eX, eY, bn, bo, eZ, e0, d int32
	var e, f, e1, e2, bp, e3, e4, e5, e6, e7, q, e8, k, e9, ad, fa int32
	var fb, bq, fc, ae, fd, fe, ff, fg, br, fh, D, r, fi, fj, fk, bs int32
	var fl, fm, fn, fo, fp, fq, bt, fr, bu, fs, ft, fu, af, fv, fw, fx int32
	var g, fy, fz, fA, ag, fB, fC, fD, fE, fF, bv, fG, fH, fI, fJ, fK int32
	var bw, fL, bx, fM, fN, fO, fP, by, fQ, fR, fS, fT, fU, bz, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, bA, f4, x, E, F, G, f5, f6, f7 int32
	var ah, f8, H, bB, bC, bD, y, ai, aj, ak, f9, bE, ga, al, L, bF int32
	var bG, bH, am, bI, bJ, an, ao, bK, bL, ap, aq, bM, ar, as, bN, at int32
	var au, bO, bP, bQ, bR, bS, bT, bU, bV, gb, av, bW, bX, aw, bY, ax int32
	var ay, bZ, az, aA, b0, aB, aC, b1, b2, aD, gc, gd, ge, N, b3, b4 int32
	var aE, aF, b5, b6, b7, gf, b8, aG, I, aH, b9, ca, gg, gh, cb, cc int32
	var cd, ce, cf, gi, gj, gk, gl, cg, gm, gn, aI, aJ, gp, gq, ch, gr int32
	var ci, gs, gt, cj, gu, aK, aL, gv, gw, ck, gx, gy, gz, gA, cl, aM int32
	var aN, gB, gC, cm, gD, cn, gE, gF, gG, co, cp, t, u, v, gH, gI int32
	var cq, gJ, cr, gK, gL, J, O, P, Q, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, s int32
	c = 0
	cs = m.G0
	b = cs - 784
	m.G0 = b
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	n = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if n&456 != 0 {
		goto w
	}
x:
	if n&65 != 0 {
		goto y
	}
	if n&258 != 0 {
		goto z
	}
	if n&132 != 0 {
		goto A
	}
	if n&16 != 0 {
		goto B
	}
	if n&512 != 0 {
		goto C
	}
	if n&32 != 0 {
		goto D
	}
	if n&8 != 0 {
		goto E
	}
	Fn14959(m)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4039, 8845708)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	cj = 0
	Fn13931(m, l0, 80, 786691, cj, cj)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
b:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	Fn15843(m, gQ, gR, 8975438, 4045)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+700)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	Fn15843(m, gT, gU, 8975438, 4049)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+708)) = 0
	s = 0
d:
	m.G0 = b + 784
	return s
g:
	Fn15844(m, b, J)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	Fn15844(m, b+512, 257)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	Fn15843(m, P, J, 8975438, 3527)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	Fn15843(m, Q, O, 8975438, 3528)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto b
l:
	J = 0
	O = c
	P = c
	Q = c
	goto g
w:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1972))
	if aO == 0 {
		goto F
	}
	aQ = 512
	aR = b + aQ
	base.MemoryFill(m, aR, int32(0), int32(257))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+656))
	o = m.T0[aO].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, cx, cz, aR, 256, b, aQ)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if 513 <= uint32(o) {
		goto G
	}
	if o == 0 {
		goto H
	}
	z = Fn27955(m, b+512)
	a = m.M
	if 257 <= uint32(z) {
		goto I
	}
	R = Fn15855(m, b, o, 8975438, 3502)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	S = Fn15852(m, b+512, 8975438, 3503)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if S != 0 {
		goto J
	}
	aV = 0
K:
	if aV == 0 {
		goto L
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	Fn15841(m, cP, 8975438, 3509)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+708)) = R
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+660))
	Fn15841(m, cS, 8975438, 3513)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(cU)+660)) = S
	cV = Fn15885(m, l1, b+512, z, 2)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto M
	}
	Fn14959(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3518, 8835418)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	T = 0
	Fn13931(m, l0, 80, 786691, T, T)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aX = T
N:
	J = o
	O = z
	P = aX
	Q = 0
	goto g
F:
	Fn14959(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3476, 8835418)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aP = 0
	Fn13931(m, l0, 80, 224, aP, aP)
	a = m.M
	cw = m.ExcPending
	if cw == 0 {
		goto l
	}
a:
	return 0
G:
	Fn14959(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3488, 8835418)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aS = 0
	Fn13931(m, l0, 40, 786691, aS, aS)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	J = 512
	O = c
	P = c
	Q = c
	goto g
H:
	Fn14959(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3492, 8835418)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aT = 0
	Fn13931(m, l0, 40, 223, aT, aT)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto l
M:
	Fn15844(m, b, o)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn15844(m, b+512, 257)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn15843(m, 0, o, 8975438, 3527)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn15843(m, 0, z, 8975438, 3528)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto x
I:
	Fn14959(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3498, 8835418)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aU = 0
	Fn13931(m, l0, 80, 786691, aU, aU)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aX = c
	goto N
J:
	aV = R
	goto K
L:
	Fn14959(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3505, 8835418)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aW = 0
	Fn13931(m, l0, 80, 524303, aW, aW)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	J = o
	O = z
	P = R
	Q = S
	goto g
m:
	Fn15843(m, p, 48, 8975438, 3616)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	Fn15645(m, cr)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto b
e:
	Fn14959(m)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	Fn14960(m, 8975438, v, 8999521)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cq = 0
	Fn13931(m, l0, 80, u, cq, cq)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	cr = t
	goto m
n:
	t = 0
	u = co
	v = cp
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	c4 = *(*int32)(unsafe.Add(a, uint32(aY)+668))
	if c4 != 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)+672))
	if c5 != 0 {
		goto o
	}
	Fn14959(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3551, 8999521)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aZ = 0
	Fn13931(m, l0, 80, 786691, aZ, aZ)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
o:
	V = Fn13977(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if V == 0 {
		goto O
	}
	dd = Fn15612(m, V, 9132780)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto P
	}
	p = Fn15838(m, 48, 8975438, 3566)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if p == 0 {
		goto Q
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2036)))
	a4 = 8
	dm = a3<<(uint(a4)%32) | int32(uint32(a3)>>(uint(a4)%32))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	do = Fn16293(m, dn, p+2, 46, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do <= 0 {
		goto R
	}
	a5 = 786691
	dq = Fn15871(m, l1, 2)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto S
	}
	W = 3588
	ds = *(*int32)(unsafe.Add(a, uint32(U)))
	dt = *(*int32)(unsafe.Add(a, uint32(U)+672))
	i = Fn15646(m, ds, V, dt)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if i == 0 {
		goto T
	}
	dv = Fn14979(m, i)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv <= 0 {
		goto U
	}
	dx = Fn14984(m, i, 0, b+512, p, 48)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx <= 0 {
		goto V
	}
	a6 = 3593
	dz = *(*int32)(unsafe.Add(a, uint32(b)+512))
	dA = Fn15867(m, l1, dz, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		goto W
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	dD = Fn14984(m, i, dC, b+512, p, 48)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD <= 0 {
		goto X
	}
	Fn15645(m, i)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = Fn15872(m, l1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		goto Y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if uint32(dJ) <= 7 {
		goto Z
	}
	dN = Fn13536(m, 9132780, l0, dI, 8, p, 48)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a8 = dN
aa:
	if a8 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = p
	s = 1
	goto d
O:
	Fn14959(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3556, 8999521)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a0 = 0
	Fn13931(m, l0, 80, 786691, a0, a0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto b
P:
	Fn14959(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3561, 8999521)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	a1 = 0
	Fn13931(m, l0, 80, 786691, a1, a1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto b
Q:
	Fn14959(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3568, 8999521)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a2 = 0
	Fn13931(m, l0, 80, 524303, a2, a2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
R:
	co = 524324
	cp = 3575
	goto n
S:
	co = a5
	cp = 3581
	goto n
T:
	t = i
	u = 524294
	v = W
	goto e
U:
	t = i
	u = 524294
	v = W
	goto e
V:
	t = i
	u = 524294
	v = W
	goto e
W:
	t = i
	u = 119
	v = a6
	goto e
X:
	t = i
	u = 119
	v = a6
	goto e
Y:
	t = 0
	u = a5
	v = 3601
	goto e
Z:
	Fn14959(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn14960(m, 8987124, 7312, 8845811)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	a7 = 0
	Fn13931(m, l0, 80, 786691, a7, a7)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	a8 = 0
	goto aa
ab:
	cr = 0
	goto m
p:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+512))
	Fn15841(m, gE, 8975438, 3680)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn15598(m, cn)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto b
j:
	Fn14959(m)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	Fn14960(m, 8975438, aN, 8842371)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	cm = 0
	Fn13931(m, l0, 80, 786691, cm, cm)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	cn = aM
	goto p
q:
	aM = 0
	aN = cl
	goto j
z:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if Y == X {
		goto ac
	}
	l = Fn13385(m, l0, Y)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if l == 0 {
		goto ad
	}
	dQ = Fn13389(m, l0, l, Y, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		cn = l
		goto p
	}
	K = Fn15619(m, l, b+512)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if K == 0 {
		goto ae
	}
	ba = Fn15623(m, l)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if ba == K {
		goto r
	}
	Z = ba - K
	dY = Fn15869(m, l1, Z, b, 2)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto af
	}
	if Z == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryFill(m, d0, int32(0), Z)
r:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	d2 = Fn15885(m, l1, d1, K, 2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto ag
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+512))
	Fn15841(m, d4, 8975438, 3680)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn15598(m, l)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	s = 1
	goto d
ac:
	cl = 3633
	goto q
ad:
	cl = 3639
	goto q
ae:
	Fn14959(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3653, 8842371)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	a9 = 0
	Fn13931(m, l0, 80, 786691, a9, a9)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn15598(m, l)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto b
af:
	aM = l
	aN = 3667
	goto j
ag:
	aM = l
	aN = 3674
	goto j
s:
	gy = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, gy, 8975438, 3724)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	Fn15598(m, A)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b
k:
	Fn14959(m)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	Fn14960(m, 8975438, aL, 8842296)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	ck = 0
	Fn13931(m, l0, 80, aK, ck, ck)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto s
A:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if aa == bb {
		goto ah
	}
	A = Fn13385(m, l0, aa)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if A == 0 {
		goto ai
	}
	eb = Fn13389(m, l0, A, aa, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		goto s
	}
	bd = Fn15619(m, A, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if bd == 0 {
		goto aj
	}
	be = 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)))
	ef = Fn15885(m, l1, ee, bd, be)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == 0 {
		goto ak
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, eh, 8975438, 3724)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	Fn15598(m, A)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	s = be
	goto d
ah:
	Fn14959(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3694, 8842296)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bc = 0
	Fn13931(m, l0, 80, 786691, bc, bc)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
ai:
	aK = 524308
	aL = 3700
	goto k
aj:
	aK = 524304
	aL = 3713
	goto k
ak:
	aK = 786691
	aL = 3718
	goto k
B:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = Fn13977(m, l0)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if bf == 0 {
		goto al
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	er = *(*int32)(unsafe.Add(a, uint32(ab)+672))
	w = Fn15646(m, eq, bf, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if w == 0 {
		goto am
	}
	B = Fn15838(m, 32, 8975438, 3771)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if B == 0 {
		goto an
	}
	j = 786691
	bi = 3781
	ex = Fn14979(m, w)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex <= 0 {
		d = bi
		e = j
		f = c
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ab)))
	eA = Fn16293(m, ez, B, 32, 0)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA <= 0 {
		d = bi
		e = j
		f = c
		goto c
	}
	C = 3798
	h = Fn15015(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if h == 0 {
		goto ao
	}
	if el&128 != 0 {
		goto ap
	}
	bj = 809
aq:
	eD = Fn16069(m, bj)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = Fn15505(m, eD)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = Fn15021(m, h, eF)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH <= 0 {
		goto ar
	}
	eJ = Fn15023(m, h, l0+260, 32)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ <= 0 {
		goto as
	}
	eL = Fn15023(m, h, l0+228, 32)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL <= 0 {
		goto at
	}
	eN = Fn15025(m, h, b+512, b+776)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN <= 0 {
		goto au
	}
	Fn15016(m, h)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bk = 512
	bl = 8
	eQ = Fn15658(m, w, -1, bk, bl, bl, b+bk)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ <= 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = 255
	eS = Fn14984(m, w, b, b+780, B, 32)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if eS <= 0 {
		goto aw
	}
	ac = 3822
	eU = Fn15882(m, l1, 48, 1)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		d = ac
		e = j
		f = c
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if 128 <= uint32(bm) {
		goto ax
	}
	bn = bm
ay:
	bo = 1
	eZ = Fn15885(m, l1, b, bn, bo)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ != 0 {
		goto az
	}
	d = ac
	e = j
	f = c
c:
	Fn14959(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn14960(m, 8975438, d, 8439052)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bp = 0
	Fn13931(m, l0, 80, e, bp, bp)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Fn15645(m, w)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	Fn15843(m, B, 32, 8975438, 3833)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	Fn15016(m, f)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto b
al:
	Fn14959(m)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3752, 8439052)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bg = 0
	Fn13931(m, l0, 40, 330, bg, bg)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto b
am:
	Fn14959(m)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3760, 8439052)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bh = 0
	Fn13931(m, l0, 80, 524294, bh, bh)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto b
az:
	Fn15645(m, w)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = B
	s = bo
	goto d
an:
	d = 3773
	e = 524303
	f = c
	goto c
ao:
	d = C
	e = j
	f = h
	goto c
ap:
	bj = 982
	goto aq
ar:
	d = C
	e = j
	f = h
	goto c
as:
	d = C
	e = j
	f = h
	goto c
at:
	d = C
	e = j
	f = h
	goto c
au:
	d = C
	e = j
	f = h
	goto c
av:
	d = 3806
	e = 274
	f = c
	goto c
aw:
	d = 3815
	e = 274
	f = c
	goto c
ax:
	eW = Fn15882(m, l1, 129, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		d = ac
		e = j
		f = c
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+780))
	bn = eY
	goto ay
C:
	q = 0
	e8 = m.G0
	k = e8 - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	ad = *(*int32)(unsafe.Add(a, uint32(e9)+24))
	if ad&12582912 == q {
		goto aA
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fd = Fn13959(m, l0, k+16)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd == 0 {
		goto aB
	}
	D = 32
	r = Fn15838(m, D, 8975438, 3905)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if r == 0 {
		goto aC
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ae)))
	fn = Fn16293(m, fm, r, 32, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if fn <= 0 {
		goto aD
	}
	bu = Fn13977(m, l0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if bu == 0 {
		goto aE
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	fx = *(*int32)(unsafe.Add(a, uint32(ae)+672))
	g = Fn15646(m, fw, bu, fx)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if g == 0 {
		goto aF
	}
	fC = Fn14979(m, g)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC <= 0 {
		goto aG
	}
	fH = Fn15658(m, g, -1, 512, 8, 32, k+16)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH <= 0 {
		goto aH
	}
	if ad&4194304 != 0 {
		goto aI
	}
	bx = ad << 8 >> 31 & 1013
aJ:
	fM = Fn15658(m, g, -1, 512, 12, bx, 0)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM <= 0 {
		goto aK
	}
	fR = Fn14984(m, g, 0, k+8, r, 32)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if fR <= 0 {
		goto aL
	}
	fW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fX = Fn15867(m, l1, fW, k+12)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX != 0 {
		goto aM
	}
aN:
	Fn14959(m)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3958, 9163198)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	bA = 0
	Fn13931(m, l0, 80, 524294, bA, bA)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	x = g
f:
	E = D
	F = x
	G = r
h:
	Fn15645(m, F)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	Fn15843(m, G, E, 8975438, 3970)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ah = 0
t:
	m.G0 = k + 48
	if ah == 0 {
		goto b
	}
	s = 1
	goto d
aA:
	Fn14959(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3894, 9163198)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bq = 0
	Fn13931(m, l0, 80, 786691, bq, bq)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ah = q
	goto t
aO:
	Fn15645(m, g)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = r
	ah = 1
	goto t
aB:
	Fn14959(m)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3899, 9163198)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	br = 0
	Fn13931(m, l0, 80, 786691, br, br)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	E = q
	F = q
	G = q
	goto h
aC:
	Fn14959(m)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3907, 9163198)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bs = 0
	Fn13931(m, l0, 80, 524303, bs, bs)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	E = D
	F = q
	G = 0
	goto h
aD:
	Fn14959(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3912, 9163198)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	bt = 0
	Fn13931(m, l0, 80, 786691, bt, bt)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	x = q
	goto f
aE:
	Fn14959(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3919, 9163198)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	af = 0
	Fn13931(m, l0, 40, 330, af, af)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	x = af
	goto f
aF:
	Fn14959(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3927, 9163198)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	ag = 0
	Fn13931(m, l0, 80, 524294, ag, ag)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	x = ag
	goto f
aG:
	Fn14959(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3932, 9163198)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bv = 0
	Fn13931(m, l0, 80, 786691, bv, bv)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	x = g
	goto f
aH:
	Fn14959(m)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3940, 9163198)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bw = 0
	Fn13931(m, l0, 80, 274, bw, bw)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	E = D
	F = g
	G = r
	goto h
aI:
	bx = 1188
	goto aJ
aK:
	Fn14959(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3947, 9163198)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	by = 0
	Fn13931(m, l0, 80, 274, by, by)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	x = g
	goto f
aL:
	Fn14959(m)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	Fn14960(m, 8975438, 3952, 9163198)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bz = 0
	Fn13931(m, l0, 80, 524294, bz, bz)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	E = D
	F = g
	G = r
	goto h
aM:
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f0 = Fn14984(m, g, fZ, k+8, r, 32)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if 0 < f0 {
		goto aO
	}
	goto aN
D:
	f8 = m.G0
	H = f8 - 16
	m.G0 = H
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bB
	bC = 786691
	bD = 3986
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	if y == bB {
		aI = bC
		aJ = bD
		goto u
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ak = aj - 1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if f9&4 != 0 {
		goto aP
	}
	if aj == 0 {
		goto aQ
	}
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	av = *(*int32)(unsafe.Add(a, uint32(gb+ak<<2)))
	bW = 0
	bX = 16
	aw = int32(uint32(av) >> (uint(bX) % 32))
	if aw != 0 {
		goto aR
	}
	bY = bW
aS:
	if aw != 0 {
		goto aT
	}
	ax = av
aU:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto aV
	}
	bZ = 0
aW:
	if ay != 0 {
		goto aX
	}
	az = ax
aY:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto aZ
	}
	b0 = 0
a0:
	if aA != 0 {
		goto a1
	}
	aB = az
a2:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto a3
	}
	b1 = 0
a4:
	if aC != 0 {
		goto a5
	}
	b2 = aB
a6:
	aD = ak<<5 | base.B2i32(av != bW) | bY | bZ | b0 | b1 + base.B2i32(1 < uint32(b2))
v:
	gc = base.I32_div_s(aD+7, int32(8))
	gd = Fn15869(m, l1, gc, H+12, 2)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd == 0 {
		aI = bC
		aJ = bD
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	b4 = 0
	aE = Fn14336(m, N)
	a = m.M
	aF = base.I32_div_s(aE+7, int32(8))
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if b5 == b4 {
		goto a7
	}
	if uint32(aE+14) < 15 {
		goto i
	}
	b6 = 1
	b7 = 0
	gf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b8 = 2
	aG = b7 - gf<<(uint(b8)%32)
	I = b7
	aH = aF
	b9 = b4
a8:
	ca = 31
	gg = *(*int32)(unsafe.Add(a, uint32(N)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+I&-4)))
	cb = 255
	cc = aG >> (uint(ca) % 32) & int32(uint32(gh)>>(uint(I<<3)%32)) & cb
	cd = cc + b9
	*(*uint8)(unsafe.Add(a, uint32(aH+(b3-b6)))) = uint8(cd)
	ce = 1
	cf = aH - ce
	if cf != 0 {
		aG = aG + ce
		I = int32(uint32(I+(b6-b5<<(uint(b8)%32)))>>(uint(ca)%32)) + I
		aH = cf
		b9 = base.B2i32(uint32(cd&cb) < uint32(cc))
		goto a8
	}
i:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+772))
	Fn15841(m, gj, 8975438, 3991)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	cg = Fn15852(m, gl, 8975438, 3992)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(gn)+772)) = cg
	if cg != 0 {
		ci = 1
		goto a9
	}
	aI = 524303
	aJ = 3994
u:
	Fn14959(m)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	Fn14960(m, 8975438, aJ, 8625493)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	ch = 0
	Fn13931(m, l0, 80, aI, ch, ch)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	ci = 0
a9:
	m.G0 = H + 16
	if ci == 0 {
		goto b
	}
	s = 1
	goto d
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < bE {
		goto ba
	}
	bU = ai
bb:
	if aj != 0 {
		goto bc
	}
	bV = 0
bd:
	aD = bV
	goto v
ba:
	ga = *(*int32)(unsafe.Add(a, uint32(y)))
	al = ga
	L = ak
	bF = ai
	bG = bE
	bH = ai
be:
	if L != 0 {
		goto bf
	}
	am = -1
bg:
	bI = 0
	bJ = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(bJ) % 32))
	if ao != 0 {
		goto bh
	}
	bK = bI
bi:
	bL = 0
	if ao != 0 {
		goto bj
	}
	ap = an
bk:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto bl
	}
	bM = bL
bm:
	if aq != 0 {
		goto bn
	}
	ar = ap
bo:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto bp
	}
	bN = 0
bq:
	if as != 0 {
		goto br
	}
	at = ar
bs:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto bt
	}
	bO = 0
bu:
	if au != 0 {
		goto bv
	}
	bP = at
bw:
	if L != 0 {
		goto bx
	}
	bQ = bK | base.B2i32(an != bL) | bM | bN | bO + base.B2i32(1 < uint32(bP))
by:
	bR = (am^-1)&32 + bF + bQ
	bS = 1
	bT = bG - bS
	if bT != 0 {
		al = al + 4
		L = L - bS
		bF = bR
		bG = bT
		bH = am
		goto be
	}
	bU = bR
	goto bb
bf:
	am = bH
	goto bg
bh:
	bK = bJ
	goto bi
bj:
	ap = ao
	goto bk
bl:
	bM = 8
	goto bm
bn:
	ar = aq
	goto bo
bp:
	bN = 4
	goto bq
br:
	at = as
	goto bs
bt:
	bO = 2
	goto bu
bv:
	bP = au
	goto bw
bx:
	bQ = bI
	goto by
bc:
	bV = bU
	goto bd
aQ:
	aD = 0
	goto v
aR:
	bY = bX
	goto aS
aT:
	ax = aw
	goto aU
aV:
	bZ = 8
	goto aW
aX:
	az = ay
	goto aY
aZ:
	b0 = 4
	goto a0
a1:
	aB = aA
	goto a2
a3:
	b1 = 2
	goto a4
a5:
	b2 = aC
	goto a6
a7:
	if uint32(aE+14) < 15 {
		goto i
	}
	if aF == 0 {
		goto i
	}
	base.MemoryFill(m, b3, int32(0), aF)
	goto i
E:
	s = 1
	goto d
}
func Fn14110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var j, aX, b, S, aY, aZ, T, a0, a1, a2, U, a3, g, V, d, a4 int32
	var a5, W, a6, y, a7, X, Y, a8, a9, Z, ba, bb, bc, bd, be, bf int32
	var bg, aa, bh, bi, s, bj, bk, bl, bm, ab, bn, bo, z, bp, ac, bq int32
	var br, bs, ad, bt, ae, bu, bv, af, bw, bx, by, bz, bA, bB, bC, ag int32
	var bD, bE, bF, bG, bH, bI, A, bJ, bK, ah, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, ai, bU, bV, aj, bW, ak, al, am, bX, bY, bZ, an, b0 int32
	var b1, b2, b3, b4, ao, b5, b6, b7, ap, b8, b9, ca, cb, cc, cd, aq int32
	var ce, cf, cg, ar, ch, as, t, ci, cj, B, ck, cl, cm, cn, at, au int32
	var av, aw, C, e, k, l, co, h, cp, cq, cr, ax, n, cs, ct, ay int32
	var cu, cv, cw, az, cx, cy, cz, aA, cA, cB, cC, cD, D, aB, E, cE int32
	var aC, cF, cG, aD, cH, cI, aE, cJ, cK, o, u, v, cL, F, cM, cN int32
	var cO, cP, aF, cQ, G, H, I, J, aG, cR, aH, K, cS, p, cT, cU int32
	var cV, cW, aI, cX, cY, cZ, c0, aJ, c1, aK, c2, q, w, aL, L, c3 int32
	var c4, r, c5, c6, aM, aN, N, c7, i, aO, c8, c9, da, db, dc, aP int32
	var dd, de, aQ, df, f, O, dg, dh, aR, aS, di, dj, P, aT, Q, x int32
	var dk, dl, dm, aU, dn, do, dp, dq, dr, ds, dt, du, aV, dv, dw, dx int32
	var dy, aW, dz, R, dA, dB, dC, dD, dE, c int32
	_ = bW
	j = 0
	aX = m.G0
	b = aX - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if l3 != 0 {
		goto s
	}
	S = j
t:
	if S == 0 {
		goto u
	}
	if l2 <= 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if g != 0 {
		goto w
	}
x:
	d = 0
y:
	if 30 <= l8 {
		goto z
	}
	y = l8 + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	switch a7 {
	case 0:
		goto A
	case 1, 6:
		goto B
	case 2:
		goto C
	default:
		c = j
	case 4:
		goto D
	case 5:
		goto E
	}
c:
	m.G0 = b + 48
	return c
s:
	S = l0
	goto t
u:
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8986523, 208, 8733191)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 13, 786690, T, T)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		c = j
		goto c
	}
a:
	return 0
v:
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8986523, 212, 8733191)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 13, 224, U, U)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	c = j
	goto c
w:
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if V != 0 {
		d = V
		goto y
	}
	goto x
l:
	c = 0
	goto c
b:
	dD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(b))) = 9155176
	Fn14957(m, 2, b)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto l
z:
	Fn14959(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn14960(m, 8986523, 222, 8733191)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 13, 201, W, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
h:
	dA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9155174
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9155241
	Fn14957(m, 4, b+16)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto l
F:
	Fn14128(m, aR, f)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Fn14960(m, 8986523, 338, 8733191)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aW = 0
	Fn14961(m, 13, 524554, aW, aW)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	R = f
	goto h
d:
	Fn14959(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn14960(m, 8986523, 507, 8733191)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aV = 0
	Fn14961(m, 13, 100, aV, aV)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
f:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aQ <= 0 {
		goto G
	}
	df = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = df
	O = 0
H:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = dg + dh
	aS = Fn14113(m, aR, b+40, l2, f, 1, l7, y, l9, l10)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if aS != -1 {
		goto I
	}
	P = O + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if P < aT {
		f = f + 20
		O = P
		goto H
	}
	Q = aT
	x = P
m:
	if Q == x {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(do+dp))) = x
	if d != 0 {
		goto K
	}
n:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ds
	c = 1
	goto c
L:
	Fn14959(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn14960(m, 8986523, 471, 8733191)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aP = 0
	Fn14961(m, 13, 148, aP, aP)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
o:
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if J < cR {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = c2 - aK
	w = 1
	if l0 == 0 {
		i = w
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL == 0 {
		i = w
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if L == 0 {
		i = w
		goto e
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if c3&2 == 0 {
		i = w
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	r = aL + c4
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn15841(m, c5, 8980729, 172)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aM = 0
	if q <= aM {
		goto O
	}
	N = Fn15838(m, q, 8980729, 177)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N == 0 {
		i = aM
		goto e
	}
	if q != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q
	i = 1
e:
	aO = i
R:
	if aO == 0 {
		goto d
	}
	if d != 0 {
		goto S
	}
T:
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l1))) = da
	c = 1
	goto c
i:
	if ao&base.B2i32(G != 0) != 0 {
		goto L
	}
	J = H
	aG = I
	goto o
g:
	Fn14959(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn14960(m, 8986523, 466, 8733191)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aF = 0
	Fn14961(m, 13, 137, aF, aF)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cL == 0 {
		G = o
		H = u
		I = v
		goto i
	}
	if o < 2 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cM != 0 {
		goto g
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if cN != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F + 2
	G = 1
	H = u
	I = v
	goto i
U:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = cK
	u = 0
	v = ar
	goto j
V:
	Fn14959(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn14960(m, 8986523, 270, 8733191)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aE = 0
	Fn14961(m, 13, 139, aE, aE)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
B:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	aj = 0
	bW = base.B2i32(l4 == -1)
	if l4 == -1 {
		goto W
	}
	ak = l4
X:
	if l4 == -1 {
		goto Y
	}
	al = l5
Z:
	am = Fn14115(m, b+44, aj, aj, b+32, b+39, b+40, l2, ak, al, l6, l7)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	switch am + 1 {
	case 0:
		c = am
		goto c
	case 1:
		goto aa
	default:
	}
	if g == 0 {
		goto p
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if b1&4 == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2 + (l2 - b3)
	ao = 0
ab:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if b5 == 0 {
		goto ac
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b9 != 0 {
		goto q
	}
	ca = Fn14136(m, l0, l3, l9, l10)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto q
	}
	Fn14959(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn14960(m, 8986523, 393, 8733191)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 13, 524554, aq, aq)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
C:
	if l4 != -1 {
		goto ad
	}
	if d != 0 {
		goto ae
	}
af:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bG != 0 {
		goto ag
	}
	bQ = Fn14136(m, l0, l3, l9, l10)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn14960(m, 8986523, 314, 8733191)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 13, 524554, ai, ai)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
D:
	af = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if af != 0 {
		goto ah
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = bz
	goto c
E:
	if l4 != -1 {
		goto ai
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bi
	s = 0
	bj = Fn14115(m, s, b+32, b+39, s, s, b+40, l2, -1, s, 1, l7)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto aj
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if bo != 0 {
		goto ak
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(z) <= 30 {
		goto al
	}
	ac = 0
am:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ac&bq == 0 {
		goto an
	}
	ae = 0
	bu = Fn14114(m, l0, l1, l2, l3, z, ae, ae, l7)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = bu
	goto c
A:
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X != 0 {
		goto ao
	}
	bd = Fn14114(m, l0, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = bd
	goto c
ao:
	Y = 0
	if base.B2i32(l6 == Y)&base.B2i32(l4 == -1) == Y {
		goto ap
	}
	bb = Fn14113(m, l0, l1, l2, X, 0, l7, y, l9, l10)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = bb
	goto c
ap:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8986523, 237, 8733191)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 13, 170, Z, Z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
ai:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8986523, 252, 8733191)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 13, 230, aa, aa)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
aj:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8986523, 261, 8733191)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 13, 524554, ab, ab)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
ak:
	if l6 == 0 {
		goto V
	}
	c = -1
	goto c
al:
	bp = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[44])))
	ac = bp
	goto am
an:
	if l6 != 0 {
		goto aq
	}
	Fn14959(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn14960(m, 8986523, 279, 8733191)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 13, 140, ad, ad)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
aq:
	c = -1
	goto c
ah:
	bw = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, l7, l9, l10)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c = bw
	goto c
ad:
	Fn14959(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn14960(m, 8986523, 298, 8733191)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 13, 230, ag, ag)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
ae:
	bE = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, l3, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto d
	}
	goto af
ag:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(bH+bI)))
	if A < 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bJ <= A {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ah = bK + A*20
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	Fn14128(m, bL+bM, ah)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(bO+bP))) = -1
	goto f
aa:
	Fn14959(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn14960(m, 8986523, 375, 8733191)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	an = 0
	Fn14961(m, 13, 524554, an, an)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
W:
	ak = 16
	goto X
Y:
	al = 0
	goto Z
p:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	ao = base.B2i32(b4 == 0)
	goto ab
ac:
	Fn14959(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn14960(m, 8986523, 387, 8733191)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 13, 149, ap, ap)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
q:
	if d != 0 {
		goto ar
	}
as:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if ch <= 0 {
		goto U
	}
	as = 0
	t = ar
at:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ci&3 == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn14167(m, cj, t, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if B == 0 {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Fn14128(m, cl+cm, B)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
r:
	at = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if at < au {
		as = at
		t = t + 20
		goto at
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = 0
	if au <= C {
		o = aw
		u = C
		v = av
		goto j
	}
	e = aw
	k = C
	l = av
au:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn14167(m, co, l, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = cq + cr
	if e != 0 {
		goto av
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cF == aC {
		J = k
		aG = l
		goto o
	}
	goto g
ar:
	cf = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, l3, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto d
	}
	goto as
aw:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(cG)
	aD = e + n - ay
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	G = aD
	H = k
	I = l
	goto i
av:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e < 2 {
		goto k
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cs != 0 {
		goto k
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if ct != 0 {
		goto k
	}
	ay = n + 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cu != 0 {
		goto aw
	}
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8986523, 427, 8733191)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	az = 0
	Fn14961(m, 13, 159, az, az)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
k:
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cy-1 != k {
		goto ax
	}
	aA = 0
ay:
	cA = Fn14113(m, ax, b+40, e, h, aA, l7, y, l9, l10)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	switch cA + 1 {
	case 0:
		goto az
	case 1:
		R = h
		goto h
	default:
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	D = e + n - cD
aA:
	aB = l + 20
	E = k + 1
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if E < cE {
		e = D
		k = E
		l = aB
		goto au
	}
	o = D
	u = E
	v = aB
	goto j
az:
	Fn14128(m, ax, h)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	D = e
	goto aA
ax:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = cz & 1
	goto ay
M:
	aH = J
	K = aG
aB:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn14167(m, cS, K, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cU&1 == 0 {
		goto aC
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn14128(m, cY+cZ, p)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aJ = aH + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aJ < c1 {
		aH = aJ
		K = K + 20
		goto aB
	}
	goto N
aC:
	Fn14959(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14960(m, 8986523, 491, 8733191)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aI = 0
	Fn14961(m, 13, 121, aI, aI)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	R = p
	goto h
O:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	aO = aN
	goto R
P:
	base.MemoryCopy(m, N, aK, q)
	goto Q
S:
	c8 = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, l3, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto d
	}
	goto T
G:
	Q = aQ
	x = 0
	goto m
I:
	if aS <= 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Q = dj
	x = O
	goto m
J:
	if l6 != 0 {
		goto aD
	}
	Fn14959(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn14960(m, 8986523, 350, 8733191)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aU = 0
	Fn14961(m, 13, 143, aU, aU)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
aD:
	Fn14130(m, l0, l3)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	c = -1
	goto c
K:
	dq = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, 5, l0, l3, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto d
	}
	goto n
	goto n
}
func Fn14113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var u, b, v, l, n, o, w, p, x, y, z, q, A, B, d, r int32
	var C, g, h, D, E, e, f, F, G, i, H, I, J, s, j, k int32
	var K, L, t, N, c int32
	u = m.G0
	b = u - 16
	m.G0 = b
	if l0 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l&16 != 0 {
		goto g
	}
	I = Fn14116(m, l0, l1, l2, l3, l4, l5, l6, l7, l8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = I
b:
	m.G0 = b + 16
	return c
f:
	c = 0
	goto b
c:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8986523, j, 8733129)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 13, k, t, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	c = 1
	goto b
g:
	n = 524554
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p = Fn14115(m, b+12, o, o, b+7, b+6, b+8, l2, w, l&192, l4, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch p + 1 {
	case 0:
		c = p
		goto b
	case 1:
		j = 551
		k = n
		goto c
	default:
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if y == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = Fn14116(m, l0, b+8, q, l3, 0, l5, l6, l7, l8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = z - d + q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if C != 0 {
		goto j
	}
	if r == 0 {
		s = d
		goto e
	}
	e = 579
	f = 119
d:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8986523, e, 8733129)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, f, i, i)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = i
		goto b
	}
a:
	return 0
h:
	j = 556
	k = 120
	goto c
i:
	j = 563
	k = n
	goto c
j:
	g = 137
	h = 571
	if r < 2 {
		e = h
		f = g
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 0 {
		e = h
		f = g
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 0 {
		e = h
		f = g
		goto d
	}
	s = d + 2
	goto e
}
func Fn14116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var L, b, N, f, e, v, j, O, w, x, y, k, P, d, g, Q int32
	var R, z, l, n, A, S, T, U, o, V, W, X, Y, Z, B, aa int32
	var C, D, h, i, ab, ac, ad, ae, af, p, ag, ah, ai, aj, E, ak int32
	var al, am, an, q, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, r, aB, aC, aD, aE, aF, aG, F, aH, aI, aJ, s, aK, aL, aM int32
	var G, aN, aO, H, aP, aQ, I, aR, aS, aT, t, aU, J, aV, aW, aX int32
	var K, aY, aZ, a0, a1, u, a2, c int32
	L = m.G0
	b = L - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f&4096 != 0 {
		goto g
	}
	e = l0
h:
	v = f & 192
	if f&6 != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	H = m.T0[aO].(func(*base.Module) int32)(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if f&8 != 0 {
		goto j
	}
	J = Fn14110(m, e, b+20, l2, H, -1, 0, l4, l5, l6, l7, l8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	switch J + 1 {
	case 0:
		c = J
		goto b
	case 1:
		goto k
	default:
	}
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ
	c = 1
b:
	m.G0 = b + 32
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	e = b + 24
	goto h
l:
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8986523, 658, 8733167)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 13, 524303, u, u)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = u
	goto b
i:
	j = 0
	if f&8 != 0 {
		goto m
	}
	if f&2 != 0 {
		goto n
	}
	w = 16
o:
	x = 0
	y = w
p:
	k = Fn14115(m, b+28, j, j, b+19, j, b+20, l2, y, x, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	switch k + 1 {
	case 0:
		c = k
		goto b
	case 1:
		goto q
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	z = R
t:
	if 0 < z {
		goto e
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	C = aa
v:
	if C == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < D {
		goto w
	}
x:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if aH == 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8986523, 694, 8733167)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 13, 137, s, s)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = s
	goto b
q:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8986523, 639, 8733167)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 13, 524554, G, G)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = k
	goto b
m:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	x = v
	y = O
	goto p
n:
	w = 17
	goto o
a:
	return 0
r:
	g = Fn16444(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	C = g
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9401
	goto z
s:
	z = -1
	goto t
e:
	l = 0
	if d == l {
		o = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		o = l
		goto f
	}
	A = n - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(S != 0) | base.B2i32(n < 3)
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+A<<2)))
	o = U
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	V = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	W = m.T0[V].(func(*base.Module) int32)(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14130(m, b+12, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	B = Z
B:
	if 0 < B {
		goto e
	}
	goto u
A:
	B = -1
	goto B
w:
	h = D
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h == 1 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ab != 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if ad != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8986523, 669, 8733167)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 13, 159, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = p
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ai = m.T0[ah].(func(*base.Module) int32)(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	ak = Fn14110(m, b+12, b+20, h, ai, -1, E, E, l5, l6, l7, l8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak <= 0 {
		goto D
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = Fn16457(m, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto E
	}
	F = i + h - au
	if 0 < F {
		h = F
		goto C
	}
	goto x
D:
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8986523, 681, 8733167)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 13, 524554, q, q)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ar = m.T0[aq].(func(*base.Module) int32)(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14126(m, ap, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = q
	goto b
E:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8986523, 688, 8733167)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 13, 524303, r, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aE = m.T0[aD].(func(*base.Module) int32)(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14126(m, aC, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = r
	goto b
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = Fn14110(m, e, b+20, l2, H, aQ, v, l4, l5, l6, l7, l8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	switch I + 1 {
	case 0:
		c = I
		goto b
	case 1:
	default:
		goto c
	}
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8986523, 703, 8733167)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 13, 524554, t, t)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = t
	goto b
k:
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8986523, 712, 8733167)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 13, 524554, K, K)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn17388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, aT, w, aU, c7, D, c8, E, aj, c9, da, F, x, db, dc, ak int32
	var dd, de, y, df, dg, al, dh, di, z, dj, dk, am, dl, dm, A, an int32
	var aV, aW, G, ao, ap, aq, aX, aY, ar, aZ, a0, H, a1, as, a2, at int32
	var au, a3, a4, av, I, k, e, dn, l, n, do, o, dp, p, dq, J int32
	var dr, ds, dt, du, a5, a6, a7, K, dv, dw, dx, dy, a8, L, a9, N int32
	var dz, dA, dB, dC, ba, bb, O, dD, dE, dF, dG, bc, P, dH, dI, dJ int32
	var dK, bd, be, u, Q, dL, dM, dN, dO, bf, v, R, dP, dQ, dR, dS int32
	var bg, B, C, c, bh, d, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, q, bL, r, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, aw, bZ, b0, b1, b2, ax, S, b3, b4, b5, b6, ay, T int32
	var b7, b8, az, b9, ca, aA, cb, U, V, j, dT, W, f, dU, X, dV int32
	var Y, dW, aB, cc, Z, dX, dY, dZ, d0, cd, ce, aC, aa, aD, cf, ab int32
	var cg, g, ch, ci, cj, ck, ac, d1, d2, d3, d4, cl, ad, d5, d6, d7 int32
	var d8, cm, aE, aF, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, s int32
	var t, h, cy, i, cz, cA, cB, aG, cC, cD, cE, aH, cF, cG, cH, aI int32
	var cI, cJ, aJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aK, cT, aL, cU int32
	var aM, cV, aN, aO, ae, aP, af, aQ, ag, aR, ah, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, ai, d9, ea, c5, eb, aS, ec, c6 int32
	b = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = l2 << 3
	aU = -1
	if l1 == 0 {
		ai = aU
		goto a
	}
	if b == 0 {
		ai = aU
		goto a
	}
	if w == 128 {
		goto b
	}
	if w == 256 {
		goto b
	}
	if w != 192 {
		ai = -2
		goto a
	}
b:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	D = 16
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	E = 24
	aj = c7<<(uint(D)%32) | c8<<(uint(E)%32)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	F = 8
	x = aj | (c9 | da<<(uint(F)%32))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = db<<(uint(D)%32) | dc<<(uint(E)%32)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	y = ak | (dd | de<<(uint(F)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	al = df<<(uint(D)%32) | dg<<(uint(E)%32)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	z = al | (dh | di<<(uint(F)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	am = dj<<(uint(D)%32) | dk<<(uint(E)%32)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	A = am | (dl | dm<<(uint(F)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if w != 128 {
		goto d
	}
	au = y
	a3 = A
	a4 = z
	av = x
e:
	I = au ^ 1003262091
	k = 6
	e = 1020
	dn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(k)%32))&e)+uint32(_consts[45])))
	l = 255
	n = 2
	do = *(*int32)(unsafe.Add(a, uint32(I&l<<(uint(n)%32))+uint32(_consts[46])))
	o = 14
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(o)%32))&e)+uint32(_consts[47])))
	p = 22
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(p)%32))&e)+uint32(_consts[48])))
	J = av ^ -1600231809
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(k)%32))&e)+uint32(_consts[47])))
	ds = *(*int32)(unsafe.Add(a, uint32(J&l<<(uint(n)%32))+uint32(_consts[45])))
	dt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(o)%32))&e)+uint32(_consts[48])))
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(p)%32))&e)+uint32(_consts[46])))
	a5 = dr ^ ds ^ dt ^ du
	a6 = dn ^ do ^ dp ^ dq ^ a5
	a7 = a6 ^ a4
	K = a7 ^ -1233459112
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(k)%32))&e)+uint32(_consts[47])))
	dw = *(*int32)(unsafe.Add(a, uint32(K&l<<(uint(n)%32))+uint32(_consts[45])))
	dx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(o)%32))&e)+uint32(_consts[48])))
	dy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(p)%32))&e)+uint32(_consts[46])))
	a8 = dv ^ dw ^ dx ^ dy
	L = 24
	a9 = base.I32_rotl(a5, L) ^ a3 ^ a6
	N = a9 ^ 1286239154
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(k)%32))&e)+uint32(_consts[45])))
	dA = *(*int32)(unsafe.Add(a, uint32(N&l<<(uint(n)%32))+uint32(_consts[46])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(o)%32))&e)+uint32(_consts[47])))
	dC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(p)%32))&e)+uint32(_consts[48])))
	ba = dz ^ dA ^ dB ^ dC ^ a8
	bb = y ^ base.I32_rotl(a8, L) ^ au ^ ba
	O = bb ^ -380665154
	dD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(k)%32))&e)+uint32(_consts[45])))
	dE = *(*int32)(unsafe.Add(a, uint32(O&l<<(uint(n)%32))+uint32(_consts[46])))
	dF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(o)%32))&e)+uint32(_consts[47])))
	dG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(p)%32))&e)+uint32(_consts[48])))
	bc = av ^ x ^ ba
	P = bc ^ -957401297
	dH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(k)%32))&e)+uint32(_consts[47])))
	dI = *(*int32)(unsafe.Add(a, uint32(P&l<<(uint(n)%32))+uint32(_consts[45])))
	dJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(o)%32))&e)+uint32(_consts[48])))
	dK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(p)%32))&e)+uint32(_consts[46])))
	bd = dH ^ dI ^ dJ ^ dK
	be = dD ^ dE ^ dF ^ dG ^ bd
	u = a7 ^ z ^ be
	Q = u ^ 1426019237
	dL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(k)%32))&e)+uint32(_consts[47])))
	dM = *(*int32)(unsafe.Add(a, uint32(Q&l<<(uint(n)%32))+uint32(_consts[45])))
	dN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(o)%32))&e)+uint32(_consts[48])))
	dO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(p)%32))&e)+uint32(_consts[46])))
	bf = dL ^ dM ^ dN ^ dO
	v = A ^ base.I32_rotl(bd, L) ^ a9 ^ be
	R = v ^ -237801700
	dP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(k)%32))&e)+uint32(_consts[45])))
	dQ = *(*int32)(unsafe.Add(a, uint32(R&l<<(uint(n)%32))+uint32(_consts[46])))
	dR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(o)%32))&e)+uint32(_consts[47])))
	dS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>(uint(p)%32))&e)+uint32(_consts[48])))
	bg = dP ^ dQ ^ dR ^ dS ^ bf
	B = base.I32_rotl(bf, L) ^ bb ^ bg
	C = bg ^ bc
	if w == 128 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cb = aA ^ B
	U = cb ^ -563598051
	V = 6
	j = 1020
	dT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(V)%32))&j)+uint32(_consts[45])))
	W = 255
	f = 2
	dU = *(*int32)(unsafe.Add(a, uint32(U&W<<(uint(f)%32))+uint32(_consts[46])))
	X = 14
	dV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(X)%32))&j)+uint32(_consts[47])))
	Y = 22
	dW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(U)>>(uint(Y)%32))&j)+uint32(_consts[48])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cc = aB ^ C
	Z = cc ^ 283453434
	dX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(V)%32))&j)+uint32(_consts[47])))
	dY = *(*int32)(unsafe.Add(a, uint32(Z&W<<(uint(f)%32))+uint32(_consts[45])))
	dZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(X)%32))&j)+uint32(_consts[48])))
	d0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(Y)%32))&j)+uint32(_consts[46])))
	cd = dX ^ dY ^ dZ ^ d0
	ce = dT ^ dU ^ dV ^ dW ^ cd
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = ce ^ (aC ^ u)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cf = 24
	ab = aD ^ (v ^ base.I32_rotl(cd, cf)) ^ ce
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	cg = int32(uint32(ab) >> (uint(f) % 32))
	g = 30
	ch = cg | aa<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	ci = int32(uint32(ch) >> (uint(f) % 32))
	cj = int32(uint32(aa) >> (uint(f) % 32))
	ck = ci | cj<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	ac = aa ^ -1336506174
	d1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(V)%32))&j)+uint32(_consts[47])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ac&W<<(uint(f)%32))+uint32(_consts[45])))
	d3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(X)%32))&j)+uint32(_consts[48])))
	d4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ac)>>(uint(Y)%32))&j)+uint32(_consts[46])))
	cl = d1 ^ d2 ^ d3 ^ d4
	ad = ab ^ -1276722691
	d5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(V)%32))&j)+uint32(_consts[45])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad&W<<(uint(f)%32))+uint32(_consts[46])))
	d7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(X)%32))&j)+uint32(_consts[47])))
	d8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>(uint(Y)%32))&j)+uint32(_consts[48])))
	cm = cl ^ (d5 ^ d6 ^ d7 ^ d8)
	aE = base.I32_rotl(cl, cf) ^ cb ^ cm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	aF = cm ^ cc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	cn = int32(uint32(aF) >> (uint(f) % 32))
	co = ab<<(uint(g)%32) | cn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co
	cp = aE<<(uint(g)%32) | cj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = int32(uint32(aE) >> (uint(f) % 32))
	cr = cq | aF<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	cs = int32(uint32(cr) >> (uint(f) % 32))
	ct = cn<<(uint(g)%32) | cs
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	cu = int32(uint32(co) >> (uint(f) % 32))
	cv = cu | cg<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	cw = int32(uint32(cp) >> (uint(f) % 32))
	cx = cq<<(uint(g)%32) | cw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	s = 19
	t = 13
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cw<<(uint(s)%32) | int32(uint32(ck)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cs<<(uint(s)%32) | int32(uint32(cx)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cu<<(uint(s)%32) | int32(uint32(ct)>>(uint(t)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ci<<(uint(s)%32) | int32(uint32(cv)>>(uint(t)%32))
	h = 15
	cy = aC << (uint(h) % 32)
	i = 17
	cz = int32(uint32(cy) >> (uint(i) % 32))
	cA = aA << (uint(h) % 32)
	cB = cA | int32(uint32(aC)>>(uint(i)%32))
	aG = cz | cB<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aG
	cC = int32(uint32(cA) >> (uint(i) % 32))
	cD = aB << (uint(h) % 32)
	cE = cD | int32(uint32(aA)>>(uint(i)%32))
	aH = cC | cE<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aH
	cF = int32(uint32(cD) >> (uint(i) % 32))
	cG = aD << (uint(h) % 32)
	cH = cG | int32(uint32(aB)>>(uint(i)%32))
	aI = cF | cH<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aI
	cI = cy | int32(uint32(aD)>>(uint(i)%32))
	cJ = int32(uint32(cG) >> (uint(i) % 32))
	aJ = cI<<(uint(h)%32) | cJ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cF<<(uint(g)%32) | int32(uint32(aH)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cJ<<(uint(g)%32) | int32(uint32(aI)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cz<<(uint(g)%32) | int32(uint32(aJ)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cC<<(uint(g)%32) | int32(uint32(aG)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cE
	cK = int32(uint32(B) >> (uint(i) % 32))
	cL = cK | C<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = int32(uint32(u) >> (uint(i) % 32))
	cN = B<<(uint(h)%32) | cM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	cO = int32(uint32(v) >> (uint(i) % 32))
	cP = cO | u<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	cQ = int32(uint32(C) >> (uint(i) % 32))
	cR = cQ | v<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	cS = int32(uint32(cN) >> (uint(f) % 32))
	aK = cK<<(uint(g)%32) | cS
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	cT = int32(uint32(cP) >> (uint(f) % 32))
	aL = cT | cM<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	cU = int32(uint32(cR) >> (uint(f) % 32))
	aM = cO<<(uint(g)%32) | cU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	cV = int32(uint32(cL) >> (uint(f) % 32))
	aN = cV | cQ<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cT<<(uint(i)%32) | int32(uint32(aM)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU<<(uint(i)%32) | int32(uint32(aN)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cV<<(uint(i)%32) | int32(uint32(aK)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cS<<(uint(i)%32) | int32(uint32(aL)>>(uint(h)%32))
	aO = y << (uint(t) % 32)
	ae = aO | int32(uint32(al)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	aP = x << (uint(t) % 32)
	af = aP | int32(uint32(ak)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = af
	aQ = A << (uint(t) % 32)
	ag = aQ | int32(uint32(aj)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	aR = z << (uint(t) % 32)
	ah = aR | int32(uint32(am)>>(uint(s)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af<<(uint(h)%32) | int32(uint32(aO)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag<<(uint(h)%32) | int32(uint32(aP)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah<<(uint(h)%32) | int32(uint32(aQ)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae<<(uint(h)%32) | int32(uint32(aR)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	cW = ah<<(uint(f)%32) | int32(uint32(aQ)>>(uint(g)%32))
	cX = 252
	cY = 244
	cZ = 248
	c0 = ae<<(uint(f)%32) | int32(uint32(aR)>>(uint(g)%32))
	c1 = af<<(uint(f)%32) | int32(uint32(aO)>>(uint(g)%32))
	c2 = 4
	c3 = ag<<(uint(f)%32) | int32(uint32(aP)>>(uint(g)%32))
	c4 = 240
g:
	*(*int32)(unsafe.Add(a, uint32(c4+b))) = c3
	*(*int32)(unsafe.Add(a, uint32(b+cY))) = c1
	*(*int32)(unsafe.Add(a, uint32(b+cZ))) = c0
	*(*int32)(unsafe.Add(a, uint32(b+cX))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c2
	ai = 0
a:
	if ai < 0 {
		goto h
	}
	if aT == 2 {
		goto i
	}
	aS = 0
j:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	c6 = 0
	if base.B2i32(ec&2 == c6)&base.B2i32(4294967293 < uint32(aT-3)) == c6 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 11185
	return 1
d:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = 16
	aW = -16711936
	G = 8
	ao = int32(uint32((an^base.I32_rotr(an, aV))&aW)>>(uint(G)%32)) ^ base.I32_rotr(an, G)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = int32(uint32((ap^base.I32_rotr(ap, aV))&aW)>>(uint(G)%32)) ^ base.I32_rotr(ap, G)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	if w == 192 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aZ = 16
	a0 = -16711936
	H = 8
	a1 = int32(uint32((ar^base.I32_rotr(ar, aZ))&a0)>>(uint(H)%32)) ^ base.I32_rotr(ar, H)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a2 = a1
	at = int32(uint32((as^base.I32_rotr(as, aZ))&a0)>>(uint(H)%32)) ^ base.I32_rotr(as, H)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	au = aq ^ y
	a3 = at ^ A
	a4 = a2 ^ z
	av = ao ^ x
	goto e
l:
	aX = -1
	aY = ao ^ aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	a2 = aY
	at = aq ^ aX
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	c = 15
	bh = v << (uint(c) % 32)
	d = 17
	bi = bh | int32(uint32(C)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	bj = u << (uint(c) % 32)
	bk = bj | int32(uint32(v)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = B << (uint(c) % 32)
	bm = bl | int32(uint32(u)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	bn = C << (uint(c) % 32)
	bo = bn | int32(uint32(B)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = bi << (uint(c) % 32)
	bq = bp | int32(uint32(bn)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	br = bk << (uint(c) % 32)
	bs = br | int32(uint32(bh)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = bm << (uint(c) % 32)
	bu = bt | int32(uint32(bj)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bv = bo << (uint(c) % 32)
	bw = bv | int32(uint32(bl)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	bx = bu << (uint(c) % 32)
	by = bx | int32(uint32(br)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	bz = bw << (uint(c) % 32)
	bA = bz | int32(uint32(bt)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = bq << (uint(c) % 32)
	bC = (bB | int32(uint32(bv)>>(uint(d)%32))) << (uint(c) % 32)
	bD = bC | int32(uint32(bz)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bD
	bE = bs << (uint(c) % 32)
	bF = (bE | int32(uint32(bp)>>(uint(d)%32))) << (uint(c) % 32)
	bG = bF | int32(uint32(bB)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = by << (uint(c) % 32)
	bI = bH | int32(uint32(bE)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	bJ = bA << (uint(c) % 32)
	bK = bJ | int32(uint32(bx)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	q = 2
	bL = bK << (uint(q) % 32)
	r = 30
	bM = bL | int32(uint32(bH)>>(uint(r)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	bN = bD << (uint(q) % 32)
	bO = bN | int32(uint32(bJ)>>(uint(r)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	bP = bG << (uint(q) % 32)
	bQ = bP | int32(uint32(bC)>>(uint(r)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bQ
	bR = bI << (uint(q) % 32)
	bS = bR | int32(uint32(bF)>>(uint(r)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bM<<(uint(d)%32) | int32(uint32(bR)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bO<<(uint(d)%32) | int32(uint32(bL)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bQ<<(uint(d)%32) | int32(uint32(bN)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS<<(uint(d)%32) | int32(uint32(bP)>>(uint(c)%32))
	bT = int32(uint32(al) >> (uint(d) % 32))
	bU = bT | y<<(uint(c)%32)
	bV = int32(uint32(bU) >> (uint(q) % 32))
	bW = int32(uint32(am) >> (uint(d) % 32))
	bX = bW | z<<(uint(c)%32)
	bY = int32(uint32(bX) >> (uint(q) % 32))
	aw = bY | bT<<(uint(r)%32)
	bZ = int32(uint32(aw) >> (uint(c) % 32))
	b0 = bV<<(uint(d)%32) | bZ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b0
	b1 = int32(uint32(ak) >> (uint(d) % 32))
	b2 = b1 | x<<(uint(c)%32)
	ax = int32(uint32(b2) >> (uint(q) % 32))
	S = b1<<(uint(r)%32) | bV
	b3 = int32(uint32(S) >> (uint(c) % 32))
	b4 = ax<<(uint(d)%32) | b3
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	b5 = int32(uint32(aj) >> (uint(d) % 32))
	b6 = b5 | A<<(uint(c)%32)
	ay = int32(uint32(b6) >> (uint(q) % 32))
	T = b5<<(uint(r)%32) | ax
	b7 = int32(uint32(T) >> (uint(c) % 32))
	b8 = ay<<(uint(d)%32) | b7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	az = bW<<(uint(r)%32) | ay
	b9 = int32(uint32(az) >> (uint(c) % 32))
	ca = b9 | bY<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax<<(uint(c)%32) | int32(uint32(S)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay<<(uint(c)%32) | int32(uint32(T)>>(uint(d)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b2
	cW = bZ<<(uint(d)%32) | int32(uint32(ca)>>(uint(c)%32))
	cX = 188
	cY = 180
	cZ = 184
	c0 = b3<<(uint(d)%32) | int32(uint32(b0)>>(uint(c)%32))
	c1 = b7<<(uint(d)%32) | int32(uint32(b4)>>(uint(c)%32))
	c2 = 3
	c3 = b9<<(uint(d)%32) | int32(uint32(b8)>>(uint(c)%32))
	c4 = 176
	goto g
h:
	Fn14959(m)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto c
	}
	Fn14960(m, 8973660, 30, 8405489)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto c
	}
	c5 = 0
	Fn14961(m, 57, 101, c5, c5)
	a = m.M
	eb = m.ExcPending
	if eb == 0 {
		return 0
	}
c:
	return 0
i:
	aS = 11186
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 11184
	return 1
}
func Fn20102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aq, d3, b, d4, b4, d5, b5, b6, d6, d7, b7, d8, d9, ea, b8, eb int32
	var ec, aT, ed, ee, ef, eg, P, Q, eh, ei, aU, aV, f, b9, ej, ek int32
	var aW, ca, cb, el, cc, em, n, en, R, cd, ar, ce, S, as, cf, aX int32
	var cg, eo, ch, ep, eq, at, er, es, et, ci, cj, eu, ck, ev, ew, ex int32
	var ey, aY, y, au, r, cl, ez, T, eA, cm, eB, eC, U, av, cn, co int32
	var h, eD, cp, aw, aZ, g, eE, eF, cq, a0, ax, eG, cr, a1, cs, k int32
	var ay, ct, cu, a2, eH, a3, cv, eI, z, cw, o, V, cx, A, eJ, eK int32
	var cy, eL, eM, eN, cz, eO, cA, a4, a5, a6, cB, cC, cD, cE, W, a7 int32
	var cF, a8, a9, az, cG, X, D, cH, cI, cJ, aA, ba, E, F, aB, bb int32
	var bc, cK, eP, cL, eQ, eR, eS, cM, cN, Y, cO, Z, cP, bd, cQ, eT int32
	var cR, eU, eV, aa, cS, cT, aC, cU, cV, be, aD, bf, bg, cW, cX, cY int32
	var cZ, c0, c1, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bh, c2, c3 int32
	var c4, ab, aE, aF, G, c5, ac, ad, c6, bi, bj, H, I, aG, bk, bl int32
	var c7, e6, c8, e7, e8, e9, c9, da, ae, db, af, dc, bm, dd, fa, de int32
	var fb, fc, ag, df, dg, bn, dh, bo, di, dj, dk, aH, c, ah, B, J int32
	var ai, aj, e, i, ak, s, fd, dl, fe, ff, bp, fg, fh, fi, fj, fk int32
	var fl, aI, dm, fm, fn, dn, fo, do, fp, fq, fr, fs, dp, ft, fu, dq int32
	var fv, dr, fw, ds, dt, fx, fy, fz, du, dv, dw, fA, bq, al, aJ, dx int32
	var K, br, dy, fB, fC, bs, dz, dA, bt, fD, bu, t, u, fE, fF, dB int32
	var dC, fG, fH, dD, fI, dE, fJ, fK, dF, fL, dG, v, dH, dI, fM, fN int32
	var fO, fP, fQ, fR, dJ, fS, fT, dK, fU, dL, fV, fW, dM, fX, L, fY int32
	var dN, fZ, f0, f1, f2, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, aK, bN, bO, bP, dO, j, aL, aM, bQ int32
	var am, aN, aO, an, N, C, bR, f3, f4, f5, f6, dP, dQ, f7, f8, bS int32
	var f9, ga, gb, gc, gd, dR, ge, gf, gg, gh, bT, gi, dS, dT, gj, gk int32
	var gl, gm, p, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, aP, aQ, bU int32
	var bV, ao, aR, aS, ap, bW, bX, bY, bZ, b0, b1, gy, gz, gA, gB, d int32
	var w, l, q, x, gC, gD, gE, dU, gF, gG, gH, gI, b2, gJ, gK, dV int32
	var dW, gL, gM, gN, gO, gP, dX, dY, dZ, d0 int32
	var gQ, gR, b3, d1, d2, gS, gT, O int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ej, ex, e0, e2, fr, fy, fN, f1, gl, gs, gu, gH, gN
	aq = 0
	d3 = m.G0
	b = d3 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	if d4 == aq {
		goto G
	}
	dZ = 8
	d0 = b
H:
	m.G0 = d0 + 160
	return dZ
G:
	b4 = -1
	if l2 == b4 {
		goto I
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if d5 == 0 {
		goto J
	}
K:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(d9)
	if l2 == 0 {
		goto L
	}
M:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if ea != 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(b8)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	aT = m.T0[ec].(func(*base.Module, int32, int32, int32, int32) int32)(m, b8, 0, 1, 10)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if l3 == 0 {
		goto m
	}
	if aT != 5 {
		goto m
	}
	ee = m.T0[l3].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee != 0 {
		goto M
	}
	P = 0
	Q = aq
e:
	eh = Fn20191(m, l0, b+28)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	aU = Q
	aV = eh
	f = P
N:
	if aV != 0 {
		d = l0
		w = l2
		l = aV
		q = b
		x = f
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b9 != 0 {
		goto O
	}
P:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aW == 0 {
		goto n
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+66)))
	if (ca<<16|ca)&130560 == l6 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 71911
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	cb = 11
	Fn19851(m, cb, 9005116, b+16)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	d = l0
	w = l2
	l = cb
	q = b
	x = f
b:
	gC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if gC != 0 {
		goto Q
	}
R:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if gD != 0 {
		goto S
	}
T:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	if gJ != 0 {
		goto U
	}
V:
	if l != 0 {
		goto W
	}
	dX = 5
X:
	if w == x {
		goto Y
	}
	dY = dX
Z:
	dZ = dY
	d0 = q
	goto H
I:
	P = b4
	Q = l3
	goto e
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+56))
	b7 = m.T0[d7].(func(*base.Module, int32, int32, int32, int32) int32)(m, b5, b6, b6, 10)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if b7 != 0 {
		d = l0
		w = l2
		l = b7
		q = b
		x = l2
		goto b
	}
	goto K
a:
	return 0
L:
	P = 0
	Q = l3
	goto e
l:
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(eg)
	P = l2
	Q = l3
	goto e
m:
	switch aT {
	case 0:
		goto l
	default:
		aU = l3
		aV = aT
		f = l2
		goto N
	case 5:
		P = 0
		Q = aq
		goto e
	}
O:
	ej = m.T0[b9].(func(*base.Module, int32) int32)(m, 660)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto P
n:
	if f == -1 {
		goto aa
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+66)))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if uint32(aW) <= uint32(en) {
		goto ab
	}
	R = (cc<<16 | cc) & 130560
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ar = aU
	ce = 0
	S = 1
	as = aW
ac:
	cf = n + 100 + S<<2
	aX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(as) <= uint32(aX) {
		aY = ce
		goto g
	}
	cg = S + 3
ad:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eo != 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ch)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+56))
	at = m.T0[eq].(func(*base.Module, int32, int32, int32, int32) int32)(m, ch, cg, 1, 10)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if ar == 0 {
		goto p
	}
	if at != 5 {
		goto p
	}
	es = m.T0[ar].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != 0 {
		goto ad
	}
	y = 0
	au = 5
	r = aX
q:
	cl = S + 1
	if cl != 5 {
		ar = y
		ce = au
		S = cl
		as = r
		goto ac
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if uint32(r) <= uint32(ez) {
		bG = l0
		bH = l2
		bI = y
		bJ = l4
		bK = 0
		bL = l8
		bM = l9
		aK = au
		bN = b
		bO = f
		bP = n
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+96))
	cm = 7
	eB = Fn19861(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != 0 {
		d = l0
		w = l2
		l = cm
		q = b
		x = f
		goto b
	}
	U = int32(uint32(T+33) >> 12)
	av = U*20 + T<<1 + 28
	cn = 4096
	if uint32(cn) <= uint32(T) {
		goto ae
	}
	co = T
af:
	h = Fn19863(m, base.I64_extend_i32_u(av)+base.I64_extend_i32_u(co<<1))
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if h == 0 {
		d = l0
		w = l2
		l = cm
		q = b
		x = f
		goto b
	}
	if av != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U + 1
	cp = int32(uint32(eA+34) >> 12)
	if uint32(cp) <= uint32(U) {
		goto ai
	}
	c = l0
	ah = l2
	B = y
	J = l4
	ai = l8
	aj = l9
	e = b
	i = h
	ak = f
	s = n
r:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if fd != 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(dl)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+56))
	bp = m.T0[ff].(func(*base.Module, int32, int32, int32, int32) int32)(m, dl, 3, 1, 10)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if B == 0 {
		goto t
	}
	if bp != 5 {
		goto t
	}
	fh = m.T0[B].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh != 0 {
		goto r
	}
	j = c
	aL = ah
	aM = B
	bQ = J
	am = i
	aN = ai
	aO = aj
	an = 0
	N = e
	C = ak
	bR = s
u:
	if C == 0 {
		p = an
		goto c
	}
	if an != 0 {
		p = an
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bR)+96))
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if uint32(f3) < uint32(f4) {
		goto aj
	}
	if C < 2 {
		goto ak
	}
	Fn19883(m, 4, N+48)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
al:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if f6 != 0 {
		goto v
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dQ = 4
	f7 = *(*int32)(unsafe.Add(a, uint32(dP)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+56))
	bS = m.T0[f8].(func(*base.Module, int32, int32, int32, int32) int32)(m, dP, dQ, dQ, 10)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if aM == 0 {
		goto w
	}
	if bS != 5 {
		goto w
	}
	ga = m.T0[aM].(func(*base.Module, int32) int32)(m, bQ)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga != 0 {
		goto al
	}
	p = 5
c:
	if am == 0 {
		aP = j
		aQ = aL
		bU = aN
		bV = aO
		ao = p
		aR = N
		aS = C
		goto x
	}
	gn = *(*int32)(unsafe.Add(a, _consts[50]))
	if gn != 0 {
		goto am
	}
an:
	gw = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[gw].(func(*base.Module, int32))(m, am)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	aP = j
	aQ = aL
	bU = aN
	bV = aO
	ao = p
	aR = N
	aS = C
x:
	switch ao {
	case 0, 5:
		ap = aP
		bW = aQ
		bX = bU
		bY = bV
		bZ = ao
		b0 = aR
		b1 = aS
	default:
		d = aP
		w = aQ
		l = ao
		q = aR
		x = aS
		goto b
	}
ao:
	if bX != 0 {
		goto ap
	}
aq:
	if bY == 0 {
		d = ap
		w = bW
		l = bZ
		q = b0
		x = b1
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+96))
	*(*int32)(unsafe.Add(a, uint32(bY))) = gB
	d = ap
	w = bW
	l = bZ
	q = b0
	x = b1
	goto b
aa:
	ap = l0
	bW = l2
	bX = l8
	bY = l9
	bZ = 0
	b0 = b
	b1 = f
	goto ao
ab:
	j = l0
	aL = l2
	aM = aU
	bQ = l4
	am = 0
	aN = l8
	aO = l9
	an = 0
	N = b
	C = f
	bR = n
	goto u
g:
	y = ar
	au = aY
	r = as
	goto q
o:
	if S != 1 {
		goto ar
	}
	ci = as
as:
	*(*int32)(unsafe.Add(a, uint32(cf))) = ci
	cj = 0
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if eu != 0 {
		aY = cj
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ck)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+56))
	ex = m.T0[ew].(func(*base.Module, int32, int32, int32, int32) int32)(m, ck, cg, 1, 9)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aY = cj
	goto g
p:
	switch at {
	case 0:
		goto o
	default:
		aP = l0
		aQ = l2
		bU = l8
		bV = l9
		ao = at
		aR = b
		aS = f
		goto x
	case 5:
		y = 0
		au = at
		r = aX
		goto q
	}
ar:
	ci = -1
	goto as
h:
	if aK != 5 {
		goto at
	}
	dO = 0
au:
	j = bG
	aL = bH
	aM = bI
	bQ = bJ
	am = bK
	aN = bL
	aO = bM
	an = dO
	N = bN
	C = bO
	bR = bP
	goto u
ae:
	co = cn
	goto af
ag:
	base.MemoryFill(m, h, int32(0), av)
	goto ah
ai:
	aw = av + h
	aZ = h + 8
	g = cp
av:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eE <= g {
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(eF+g<<2)))
	if cq == 0 {
		goto y
	}
	if g != 0 {
		goto aw
	}
	a0 = 136
ax:
	cs = a0
	k = cq + a0
ay:
	if g != 0 {
		goto az
	}
	ay = 0
aA:
	ct = 1
	cu = ay | ct
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cu
	a2 = ay << (uint(ct) % 32)
	eH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = eH * 20
	cv = a2 + (aZ + a3)
	eI = base.B2i32(g == U)
	if g == U {
		goto aB
	}
	z = int32(uint32(16384-cs) >> 2)
aC:
	if z <= 0 {
		goto aD
	}
	cw = z & 7
	if 8 <= uint32(z) {
		goto aE
	}
	a4 = 0
aF:
	a5 = aZ + (a2 + a3 + a4<<1)
	a6 = a4
	cB = cw
aG:
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(a6)
	cC = 1
	cD = cB - cC
	if cD != 0 {
		a5 = a5 + 2
		a6 = a6 + cC
		cB = cD
		goto aG
	}
aH:
	cE = 0
	base.MemoryFill(m, b+48, cE, int32(104))
	W = cE
aI:
	a7 = 1
	cF = cv + W<<(uint(a7)%32)
	if W&a7 == 0 {
		goto aJ
	}
	a8 = 0
	a9 = cF
	az = 1
aK:
	cG = b + 48 + a8<<3
	X = *(*int32)(unsafe.Add(a, uint32(cG)))
	D = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cH = 0
	cI = base.B2i32(cH < az)
	if cI == cH {
		goto aL
	}
aM:
	aA = 0
	ba = base.B2i32(aA < X)
	E = aA
	F = aA
	aB = aw
	bb = aA
	bc = cI
z:
	if ba&1 == 0 {
		goto A
	}
	if bc&1 != 0 {
		goto aN
	}
aO:
	cM = 1
	Y = F
	cO = D + E<<(uint(cM)%32)
	Z = E + cM
aP:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cP)
	bd = bb + 1
	cQ = aB + 2
	if X <= Z {
		goto aQ
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(D+Z<<1))))
	cR = 2
	eU = *(*int32)(unsafe.Add(a, uint32(k+eT<<(uint(cR)%32))))
	eV = *(*int32)(unsafe.Add(a, uint32(k+cP<<(uint(cR)%32))))
	aa = Z + base.B2i32(eU == eV)
aR:
	cS = base.B2i32(aa < X)
	cT = base.B2i32(Y < az)
	if Y < az {
		ba = cS
		E = aa
		F = Y
		aB = cQ
		bb = bd
		bc = cT
		goto z
	}
	if aa < X {
		ba = cS
		E = aa
		F = Y
		aB = cQ
		bb = bd
		bc = cT
		goto z
	}
	aC = bd
aS:
	cU = aC << 1
	if cU != 0 {
		goto aT
	}
aU:
	cV = 1
	be = a8 + cV
	if int32(uint32(W)>>(uint(be)%32))&cV != 0 {
		a8 = be
		a9 = D
		az = aC
		goto aK
	}
	aD = aC
	bf = D
	bg = be
aV:
	cW = b + 48 + bg<<3
	*(*int32)(unsafe.Add(a, uint32(cW))) = aD
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bf
	cX = W + 1
	if cX != z {
		W = cX
		goto aI
	}
	cY = bg + 1
	if 13 <= uint32(cY) {
		dk = aD
		goto aW
	}
	c2 = aD
	c3 = bf
	c4 = cY
aX:
	ab = c2
	aE = c3
	aF = c4
aY:
	if int32(uint32(z)>>(uint(aF)%32))&1 != 0 {
		goto aZ
	}
	bo = ab
	di = aE
a0:
	dj = aF + 1
	if dj != 13 {
		ab = bo
		aE = di
		aF = dj
		goto aY
	}
	dk = bo
aW:
	aH = aZ + g*20
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cv
	if eI == 0 {
		g = g + 1
		goto av
	}
	c = l0
	ah = l2
	B = y
	J = l4
	ai = l8
	aj = l9
	e = b
	i = h
	ak = f
	s = n
	goto r
aD:
	bh = 0
	base.MemoryFill(m, b+48, bh, int32(104))
	c2 = bh
	c3 = bh
	c4 = 1
	goto aX
B:
	eW = *(*int32)(unsafe.Add(a, _consts[50]))
	if eW != 0 {
		goto a1
	}
a2:
	e4 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[e4].(func(*base.Module, int32))(m, h)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	bG = l0
	bH = l2
	bI = y
	bJ = l4
	bK = 0
	bL = l8
	bM = l9
	aK = c1
	bN = b
	bO = f
	bP = n
	goto h
a3:
	cZ = 1
	if uint32(ax) <= uint32(cZ) {
		goto a4
	}
	c0 = ax
a5:
	c1 = c0
	goto B
y:
	ax = Fn20188(m, l0, g, b+36)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cr == 0 {
		goto a3
	}
	if ax != 0 {
		c1 = ax
		goto B
	}
	if g != 0 {
		goto a6
	}
	a1 = 136
a7:
	cs = a1
	k = cr + a1
	goto ay
aw:
	a0 = 0
	goto ax
a6:
	a1 = 0
	goto a7
az:
	ay = g<<12 - 34
	goto aA
aB:
	z = T - ay
	goto aC
aE:
	o = h + (a2 + a3)
	V = 7
a8:
	*(*uint16)(unsafe.Add(a, uint32(o+22))) = uint16(V)
	cx = 8
	A = V - 7
	*(*uint16)(unsafe.Add(a, uint32(o+cx))) = uint16(A)
	eJ = A + 6
	*(*uint16)(unsafe.Add(a, uint32(o+20))) = uint16(eJ)
	eK = A + 5
	*(*uint16)(unsafe.Add(a, uint32(o+18))) = uint16(eK)
	cy = o + 16
	eL = A + 4
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(eL)
	eM = A + 3
	*(*uint16)(unsafe.Add(a, uint32(o+14))) = uint16(eM)
	eN = A + 2
	*(*uint16)(unsafe.Add(a, uint32(o+12))) = uint16(eN)
	cz = 1
	eO = A + cz
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(eO)
	cA = V + cx
	if V+cz != z&2147483640 {
		o = cy
		V = cA
		goto a8
	}
	if cw == 0 {
		goto aH
	}
	a4 = cA - 7
	goto aF
aJ:
	aD = a7
	bf = cF
	bg = 0
	goto aV
aL:
	cJ = 0
	if X <= cJ {
		aC = cJ
		goto aS
	}
	goto aM
A:
	cN = 1
	Y = F + cN
	cO = a9 + F<<(uint(cN)%32)
	Z = E
	goto aP
aN:
	cK = 1
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(D+E<<(uint(cK)%32)))))
	cL = 2
	eQ = *(*int32)(unsafe.Add(a, uint32(k+eP<<(uint(cL)%32))))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(a9+F<<(uint(cK)%32)))))
	eS = *(*int32)(unsafe.Add(a, uint32(k+eR<<(uint(cL)%32))))
	if uint32(eS) <= uint32(eQ) {
		goto A
	}
	goto aO
aQ:
	aa = Z
	goto aR
aT:
	base.MemoryCopy(m, D, aw, cU)
	goto aU
a4:
	c0 = cZ
	goto a5
a1:
	eX = *(*int32)(unsafe.Add(a, _consts[52]))
	eY = m.T0[eX].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = 25702016
	e1 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = e1 - eY
	e2 = 25702052
	e3 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = e3 - 1
	goto a2
aZ:
	G = 0
	c5 = b + 48 + aF<<3
	ac = *(*int32)(unsafe.Add(a, uint32(c5)))
	ad = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	c6 = base.B2i32(G < ab)
	if base.B2i32(c6 == G)&base.B2i32(ac <= G) == G {
		goto a9
	}
	bn = G
ba:
	dh = bn << 1
	if dh != 0 {
		goto bb
	}
bc:
	bo = bn
	di = ad
	goto a0
a9:
	bi = 0
	bj = base.B2i32(bi < ac)
	H = bi
	I = bi
	aG = aw
	bk = G
	bl = c6
C:
	if bj&1 == 0 {
		goto D
	}
	if bl&1 != 0 {
		goto bd
	}
be:
	c9 = 1
	ae = I
	db = ad + H<<(uint(c9)%32)
	af = H + c9
bf:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(db))))
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(dc)
	bm = bk + 1
	dd = aG + 2
	if ac <= af {
		goto bg
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(ad+af<<1))))
	de = 2
	fb = *(*int32)(unsafe.Add(a, uint32(k+fa<<(uint(de)%32))))
	fc = *(*int32)(unsafe.Add(a, uint32(k+dc<<(uint(de)%32))))
	ag = af + base.B2i32(fb == fc)
bh:
	df = base.B2i32(ag < ac)
	dg = base.B2i32(ae < ab)
	if ae < ab {
		bj = df
		H = ag
		I = ae
		aG = dd
		bk = bm
		bl = dg
		goto C
	}
	if ag < ac {
		bj = df
		H = ag
		I = ae
		aG = dd
		bk = bm
		bl = dg
		goto C
	}
	bn = bm
	goto ba
D:
	da = 1
	ae = I + da
	db = aE + I<<(uint(da)%32)
	af = H
	goto bf
bd:
	c7 = 1
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(ad+H<<(uint(c7)%32)))))
	c8 = 2
	e7 = *(*int32)(unsafe.Add(a, uint32(k+e6<<(uint(c8)%32))))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(aE+I<<(uint(c7)%32)))))
	e9 = *(*int32)(unsafe.Add(a, uint32(k+e8<<(uint(c8)%32))))
	if uint32(e9) <= uint32(e7) {
		goto D
	}
	goto be
bg:
	ag = af
	goto bh
bb:
	base.MemoryCopy(m, ad, aw, dh)
	goto bc
i:
	bG = bv
	bH = bw
	bI = bx
	bJ = by
	bK = bD
	bL = bz
	bM = bA
	aK = bB
	bN = bC
	bO = bE
	bP = bF
	goto h
s:
	fj = *(*int32)(unsafe.Add(a, uint32(s)+96))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	gQ = *(*int64)(unsafe.Add(a, uint32(fl)+32))
	gR = *(*int64)(unsafe.Add(a, uint32(c)+84))
	if gQ != gR {
		L = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s)+128)) = r
	aI = int32(uint32(l5)>>2) & 3
	if aI != 0 {
		goto bi
	}
bj:
	b3 = base.I64_extend_i32_u(R)
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = b3 * base.I64_extend_i32_u(cd)
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(do)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+40))
	fr = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, do, 39, 0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(dp)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+24))
	dq = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, dp, e+32)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if dq != 0 {
		v = dq
		goto d
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+48))
	if d2 <= d1 {
		goto E
	}
	gS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+68)))
	if d1+gS*b3+65536 < d2 {
		goto bk
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt == 0 {
		goto E
	}
	fx = *(*int32)(unsafe.Add(a, uint32(dt)+40))
	fy = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, ds, 5, e+48)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
E:
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < du {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
bn:
	v = 0
d:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if dI != 0 {
		goto bo
	}
bp:
	if v != 0 {
		L = v
		goto f
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+16))
	if r != fR {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+72)))
	fS = *(*int32)(unsafe.Add(a, uint32(dJ)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+16))
	dK = m.T0[fT].(func(*base.Module, int32, int64) int32)(m, dJ, gT*base.I64_extend_i32_u(R))
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if dK != 0 {
		L = dK
		goto f
	}
	if aI == 0 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(dL)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	dM = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, dL, aI)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if dM != 0 {
		L = dM
		goto f
	}
F:
	*(*int32)(unsafe.Add(a, uint32(s)+96)) = r
	L = 0
f:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if fY != 0 {
		bv = c
		bw = ah
		bx = B
		by = J
		bz = ai
		bA = aj
		bB = L
		bC = e
		bD = i
		bE = ak
		bF = s
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(dN)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+56))
	f1 = m.T0[f0].(func(*base.Module, int32, int32, int32, int32) int32)(m, dN, 3, 1, 9)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	bv = c
	bw = ah
	bx = B
	by = J
	bz = ai
	bA = aj
	bB = L
	bC = e
	bD = i
	bE = ak
	bF = s
	goto i
t:
	if bp != 0 {
		bv = c
		bw = ah
		bx = B
		by = J
		bz = ai
		bA = aj
		bB = bp
		bC = e
		bD = i
		bE = ak
		bF = s
		goto i
	}
	goto s
bi:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(dm)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+20))
	dn = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, dm, aI)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if dn != 0 {
		v = dn
		goto d
	}
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 69811
	*(*int32)(unsafe.Add(a, uint32(e))) = 8645452
	dr = 11
	Fn19851(m, dr, 9005116, e)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	v = dr
	goto d
bl:
	dv = du
	dw = 0
bq:
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = dv
	al = -1
	aJ = dw
br:
	dx = bq - 1
	K = i + 8 + dx*20
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if dy <= br {
		t = al
		u = aJ
		goto j
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bs = fB + br<<1
	dz = br
bs:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	bt = *(*int32)(unsafe.Add(a, uint32(fC+dA<<2)))
	if uint32(fA) < uint32(bt) {
		goto bt
	}
	bu = dz + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != dy {
		bs = bs + 2
		dz = bu
		goto bs
	}
	t = al
	u = aJ
j:
	if 1 < bq {
		bq = dx
		al = t
		aJ = u
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t == -1 {
		goto bn
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	if fE != 0 {
		goto bu
	}
	if uint32(u) <= uint32(fj) {
		goto k
	}
	if uint32(r) < uint32(u) {
		goto k
	}
	if uint32(cd) < uint32(t) {
		goto k
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(dC)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	dD = m.T0[fH].(func(*base.Module, int32, int32, int32, int64) int32)(m, dC, l7, R, base.I64_extend_i32_u(u-1)*base.I64_extend_i32_u(R|24)+56)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if dD != 0 {
		v = dD
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dE)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	dF = m.T0[fK].(func(*base.Module, int32, int32, int32, int64) int32)(m, dE, l7, R, base.I64_extend_i32_u(t-1)*b3)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if dF != 0 {
		v = dF
		goto d
	}
k:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 < dG {
		dv = dG
		dw = u
		goto bq
	}
	goto bm
bt:
	if uint32(al) <= uint32(bt) {
		t = al
		u = aJ
		goto j
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K)+16))
	t = bt
	u = fD + dA
	goto j
bu:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if fF != 0 {
		goto bv
	}
	dB = 9
bw:
	v = dB
	goto d
bv:
	dB = 7
	goto bw
bo:
	fM = *(*int32)(unsafe.Add(a, uint32(dI)+40))
	fN = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, dH, 37, 0)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto bp
at:
	dO = aK
	goto au
aj:
	p = 5
	goto c
ak:
	p = 0
	goto c
v:
	if C == 3 {
		goto bx
	}
	bT = 0
by:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+43)))
	if gi != 0 {
		p = bT
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dT = 4
	gj = *(*int32)(unsafe.Add(a, uint32(dS)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+56))
	gl = m.T0[gk].(func(*base.Module, int32, int32, int32, int32) int32)(m, dS, dT, dT, 9)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	p = bT
	goto c
w:
	if bS != 0 {
		p = bS
		goto c
	}
	goto v
bx:
	gc = *(*int32)(unsafe.Add(a, uint32(N)+48))
	Fn20205(m, j, gc)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(dR)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+16))
	gg = m.T0[gf].(func(*base.Module, int32, int64) int32)(m, dR, 0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bT = gg
	goto by
am:
	gp = *(*int32)(unsafe.Add(a, _consts[52]))
	gq = m.T0[gp].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	gs = 25702016
	gt = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = gt - gq
	gu = 25702052
	gv = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = gv - 1
	goto an
ap:
	gy = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	*(*int32)(unsafe.Add(a, uint32(bX))) = gy
	goto aq
Q:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = O
	goto R
S:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if gE == 0 {
		goto bz
	}
bA:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = b2
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b2)
	goto T
bz:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(dU)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+56))
	gH = m.T0[gG].(func(*base.Module, int32, int32, int32, int32) int32)(m, dU, 0, 1, 9)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto bA
U:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if gK == 0 {
		goto bB
	}
bC:
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+45)) = uint8(gP)
	goto V
bB:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = 1
	gL = *(*int32)(unsafe.Add(a, uint32(dV)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+56))
	gN = m.T0[gM].(func(*base.Module, int32, int32, int32, int32) int32)(m, dV, dW, dW, 9)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto bC
W:
	dX = l
	goto X
Y:
	dY = l
	goto Z
}
func Fn20904(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cA, b, x, Y, Z, cB, cC, cD, cE, p, cF, cG, G, cH, cI, cJ int32
	var e, cK, cL, aa, ab, cM, cN, ac, ad, y, ae, cO, cP, cQ, af, ag int32
	var cR, ah, ai, cS, aj, cT, cU, cV, cW, cX, ak, al, cY, j, cZ, c0 int32
	var c1, am, c2, an, ao, c3, ap, H, aq, ar, as, at, au, c4, c5, c6 int32
	var c7, c8, I, c9, av, aw, da, ax, J, ay, K, az, c, d, aA, aB int32
	var aC, D, aD, db, dc, dd, k, o, de, df, dg, dh, di, dj, aE, dk int32
	var aF, aG, dl, aH, aI, aJ, aK, aL, aM, dm, dn, do, dp, aN, dq, L int32
	var aO, N, aP, aQ, dr, ds, aR, f, dt, du, aS, aT, dv, dw, aU, aV int32
	var z, aW, dx, dy, dz, aX, aY, dA, aZ, a0, dB, a1, dC, dD, dE, dF int32
	var dG, a2, a3, dH, dI, dJ, dK, dL, dM, dN, O, E, a4, dO, P, dP int32
	var dQ, dR, Q, dS, dT, dU, dV, dW, dX, dY, dZ, d0, a5, a6, d1, a7 int32
	var a8, a9, ba, bb, bc, R, d2, bd, d3, be, g, d4, d5, bf, bg, d6 int32
	var d7, bh, bi, A, bj, d8, d9, ea, bk, bl, eb, bm, bn, ec, bo, ed int32
	var ee, ef, eg, eh, bp, bq, ei, S, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, q, br, eu, bs, bt, ev, bu, bv, bw, bx, by, ew, bz int32
	var bA, bB, bC, ex, ey, ez, eA, h, eB, eC, bD, bE, eD, eE, bF, bG int32
	var B, bH, eF, eG, eH, bI, bJ, eI, bK, bL, eJ, bM, eK, eL, eM, eN int32
	var eO, bN, bO, eP, eQ, eR, eS, bP, i, eT, eU, bQ, bR, eV, eW, bS int32
	var bT, C, bU, eX, eY, eZ, bV, bW, e0, bX, bY, e1, bZ, e2, e3, e4 int32
	var e5, e6, b0, b1, e7, T, e8, e9, fa, fb, fc, b2, fd, b3, b4, b5 int32
	var U, fe, ff, b6, fg, l, n, fh, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, b7, fz, b8, b9, F, ca, fA int32
	var fB, fC, fD int32
	var r, cb, cc, cd, s, ce, fE, fF, fG, cf, fH, cg, ch, fI, fJ, fK int64
	var fL, fM, fN, t, ci, cj, fO, fP, fQ, fR, fS, ck, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, u, cl, cm, cn, f5, co, f6, f7 int64
	var f8, f9, cp, ga, V, W, cq, X, gb, gc, v, cr, cs, gd, ge, gf int64
	var gg, gh, gi, gj, gk, w, ct, cu, gl, cv, gm, cw, gn, gp, gq, gr int64
	var gs, cx, cy, cz, gt, gu, gv, gw, gx, gy float64
	_, _ = fs, fu
	cA = m.G0
	b = cA - 480
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x == 0 {
		goto c
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	Z = 514
	if Y&Z != Z {
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if cB != 1 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	p = cC
p:
	if p == 0 {
		goto c
	}
	cF = Fn20897(m, l0, l1-1, l2+4, b+384)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto c
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+380)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cJ
	e = b + 384
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if cK != 0 {
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	if cL == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ab-10000) < 4294952583 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = ab
	ad = cM
	y = cN
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if ae&1 == 0 {
		goto t
	}
r:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	cO = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(cO)
u:
	j = b + 384
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+41)))
	if cZ != 0 {
		goto m
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if c0 == 0 {
		goto v
	}
	cd = *(*int64)(unsafe.Add(a, uint32(j)))
	if 464269060800000 <= uint64(cd) {
		goto w
	}
	ce = base.I64_div_u_s(cd+43200000, int64(86400000))
	am = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ce), float64(32044.75)), float64(36524.25)))
	c2 = base.I32_div_s(am+48, int32(-4))
	an = base.I32_wrap_i64(ce) + am + c2 + 1498
	ao = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(an), float64(-122.1)), float64(365.25)))
	c3 = base.I32_div_u_s(ao&32767*36525, int32(100))
	ap = an - c3
	H = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(ap), float64(30.6001)))
	if H < 14 {
		goto x
	}
	aq = -13
y:
	ar = aq + H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ap - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(H), float64(30.6001)))
	if 2 < ar {
		goto z
	}
	as = -4715
A:
	at = as + ao
	au = 8
B:
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+41)) = uint8(c4)
	*(*int32)(unsafe.Add(a, uint32(j+au))) = at
m:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+42)))
	if c5 == 0 {
		goto C
	}
D:
	ax = b + 477
	J = b + 452
	ay = b + 429
	K = b + 404
	az = 0
	c = az
	d = az
b:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+p))))
	if aA != 37 {
		goto E
	}
	if uint32(c) <= uint32(d) {
		goto k
	}
	aB = p + d
	aC = *(*int32)(unsafe.Add(a, uint32(b)+376))
	D = c - d
	aD = aC + D
	db = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(db) <= uint32(aD) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aD
	if D == 0 {
		goto k
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+364))
	base.MemoryCopy(m, dd+aC, aB, D)
k:
	k = c + 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(p+(c+1)))))
	switch o - 37 {
	case 0:
		goto G
	default:
	case 33:
		goto H
	case 34, 66:
		goto I
	case 35, 70:
		goto J
	case 36, 71:
		goto K
	case 37:
		goto L
	case 40:
		goto M
	case 43, 75:
		goto N
	case 45:
		goto O
	case 46:
		goto P
	case 47:
		goto Q
	case 48:
		goto R
	case 49:
		goto S
	case 50:
		goto T
	case 52:
		goto U
	case 63, 64:
		goto V
	case 65:
		goto W
	case 69:
		goto X
	case 72:
		goto Y
	case 78:
		goto Z
	case 80, 82:
		goto aa
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+381)))
	if fg&4 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if n == 0 {
		goto n
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)+356))
	if uint32(fh) <= uint32(l) {
		goto o
	}
	fi = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if uint32(fi) <= uint32(l) {
		goto ab
	}
	fk = *(*int32)(unsafe.Add(a, uint32(n)+352))
	if uint32(l) < uint32(fk) {
		goto o
	}
	fl = *(*int32)(unsafe.Add(a, uint32(n)+336))
	*(*int32)(unsafe.Add(a, uint32(l))) = fl
	*(*int32)(unsafe.Add(a, uint32(n)+336)) = l
c:
	m.G0 = b + 480
	return
l:
	if Y&1 != 0 {
		goto c
	}
	cD = Fn19870(m, x, 1)
	a = m.M
	cE = m.ExcPending
	if cE == 0 {
		p = cD
		goto p
	}
a:
	return
e:
	goto u
t:
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(cP)
	cQ = base.B2i32(y < 3)
	if y < 3 {
		goto ac
	}
	af = y
ad:
	ag = 306001
	cR = base.I32_div_s(af*ag+ag, int32(10000))
	ah = ac - cQ
	ai = 100
	cS = base.I32_div_u_s(ah*36525+172251900, ai)
	aj = (ah + 4800) & 65535
	cT = base.I32_div_u_s(aj, ai)
	cU = base.I32_div_u_s(aj, int32(400))
	cb = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(ad+cR+cS-cT+cU+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cb
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+42)))
	if cV == 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gs = *(*float64)(unsafe.Add(a, uint32(e)+32))
	cc = base.I64_extend_i32_s(cW*60000+cX*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gs, float64(1000)), float64(0.5))) + cb)
	*(*int64)(unsafe.Add(a, uint32(e))) = cc
	ak = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ak == 0 {
		goto e
	}
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+41)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = al
	cY = ae&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(e)+44)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(e))) = cc - base.I64_extend_i32_s(ak*60000)
	goto e
q:
	aa = 1
	ac = 2000
	ad = aa
	y = aa
	goto s
ac:
	af = y + 12
	goto ad
v:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294969296
	at = 1
	au = 16
	goto B
w:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(j))) = s
	c1 = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(c1)
	goto m
x:
	aq = -1
	goto y
z:
	as = -4716
	goto A
C:
	Fn20898(m, j)
	a = m.M
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	c8 = c7 & 254
	*(*uint8)(unsafe.Add(a, uint32(j)+44)) = uint8(c8)
	fE = *(*int64)(unsafe.Add(a, uint32(j)))
	fF = base.I64_rem_s(fE+43200000, int64(86400000))
	I = base.I32_wrap_i64(fF)
	c9 = base.I32_div_s(I, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c9
	av = 60000
	aw = base.I32_div_s(I, av)
	da = base.I32_rem_s(base.I32_extend16_s(aw), int32(60))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = da
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_div(base.F64_convert_i32_s(I-aw*av), float64(1000))
	goto D
ae:
	if uint32(c) <= uint32(d) {
		goto f
	}
	b8 = p + d
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	F = c - d
	ca = b9 + F
	fA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if uint32(fA) <= uint32(ca) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ca
	if F == 0 {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+364))
	base.MemoryCopy(m, fC+b9, b8, F)
f:
	Fn20790(m, l0, b+360)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto c
E:
	if aA == 0 {
		goto ae
	}
	c = c + 1
	goto b
F:
	Fn19867(m, b+360, aB, D)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto k
d:
	c = c + 2
	d = k
	goto b
V:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(b))) = fy
	if o == 100 {
		goto ag
	}
	b7 = 8949402
ah:
	Fn19872(m, b+360, b7, b)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto d
G:
	gq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+368)))
	gr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	if uint64(gq) <= uint64(gr+1) {
		goto ai
	}
	b3 = 1
aj:
	b4 = b3 + 1
ak:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b5 + U
	fe = *(*int32)(unsafe.Add(a, uint32(b)+364))
	ff = 37
	*(*uint8)(unsafe.Add(a, uint32(b5+fe))) = uint8(ff)
	b6 = b4 - U
	if uint32(U) < uint32(b6) {
		b4 = b6
		goto ak
	}
	goto d
U:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fb
	Fn19872(m, b+360, 8948821, b+304)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
T:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gk
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(eS)
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bP
	i = b + 432
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if eT != 0 {
		goto g
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if eU == 0 {
		goto al
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(bR-10000) < 4294952583 {
		goto am
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = bR
	bT = eV
	C = eW
an:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if bU&1 == 0 {
		goto ao
	}
am:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(i))) = w
	eX = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(eX)
ap:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	cv = gl + 43200000
	gm = *(*int64)(unsafe.Add(a, uint32(b)+432))
	cw = 86400000
	gn = base.I64_div_s(cv-gm, cw)
	gp = base.I64_div_s(cv, cw)
	T = 7
	e8 = base.I32_rem_s(base.I32_wrap_i64(gp), T)
	e9 = base.I32_div_s(base.I32_wrap_i64(gn)-e8+T, T)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e9
	Fn19872(m, b+360, 8949377, b+288)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
S:
	em = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = em
	f8 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f9
	en = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = en
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(eo)
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(ep)
	cp = *(*int64)(unsafe.Add(a, uint32(b)+384))
	ga = base.I64_div_s(cp+43200000, int64(86400000))
	eq = base.I32_rem_s(base.I32_wrap_i64(ga), int32(7))
	V = cp + base.I64_extend_i32_s((3-eq)*86400000)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(b)+426)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if et == 0 {
		goto aq
	}
	if 464269060800000 <= uint64(V) {
		goto ar
	}
	cq = base.I64_div_u_s(V+43200000, int64(86400000))
	br = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(cq), float64(32044.75)), float64(36524.25)))
	eu = base.I32_div_s(br+48, int32(-4))
	bs = base.I32_wrap_i64(cq) + br + eu + 1498
	bt = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(bs), float64(-122.1)), float64(365.25)))
	ev = base.I32_div_u_s(bt&32767*36525, int32(100))
	bu = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(bs-ev), float64(30.6001)))
	if bu < 14 {
		goto as
	}
	bv = -13
at:
	if 2 < bv+bu {
		goto au
	}
	bw = -4715
av:
	bx = bw + bt
	by = b + 352
aw:
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	ew = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bz = er
	bA = es
	X = V
	bB = ew
	bC = 1
ax:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(J))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = gc
	ex = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ex
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+318)))
	*(*uint8)(unsafe.Add(a, uint32(ax)+2)) = uint8(ez)
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bB
	*(*uint8)(unsafe.Add(a, uint32(b)+476)) = uint8(bz)
	*(*uint16)(unsafe.Add(a, uint32(b)+474)) = uint16(bA)
	*(*uint8)(unsafe.Add(a, uint32(b)+473)) = uint8(bC)
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(eA)
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	h = b + 432
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if eB != 0 {
		goto h
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+41)))
	if eC == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(bE-10000) < 4294952583 {
		goto az
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bF = bE
	bG = eD
	B = eE
aA:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if bH&1 == 0 {
		goto aB
	}
az:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(h))) = v
	eF = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(eF)
aC:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	ge = base.I64_div_s(X-gd+43200000, int64(86400000))
	eQ = base.I32_div_s(base.I32_wrap_i64(ge), int32(7))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eQ + 1
	Fn19872(m, b+360, 8949377, b+272)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
R:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f4
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(d3)
	be = 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = be
	g = b + 432
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if d4 != 0 {
		goto i
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+41)))
	if d5 == 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(bg-10000) < 4294952583 {
		goto aE
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = bg
	bi = d6
	A = d7
aF:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if bj&1 == 0 {
		goto aG
	}
aE:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(g))) = u
	d8 = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(d8)
aH:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	co = 86400000
	f6 = base.I64_div_s(cn-f5+43200000, co)
	f7 = base.I64_div_s(cn+129600000, co)
	S = 7
	ej = base.I32_rem_s(base.I32_wrap_i64(f7), S)
	ek = base.I32_div_s(base.I32_wrap_i64(f6)-ej+S, S)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ek
	Fn19872(m, b+360, 8949377, b+256)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
aa:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+384))
	fW = base.I64_div_s(fV+129600000, int64(86400000))
	a5 = base.I32_rem_s(base.I32_wrap_i64(fW), int32(7))
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+368)))
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+376)))
	if uint64(fX) <= uint64(fY+1) {
		goto aI
	}
	a7 = 1
aJ:
	a8 = a5 + 48
	if a5 != 0 {
		goto aK
	}
	a9 = 55
aL:
	if o == 117 {
		goto aM
	}
	ba = a8
aN:
	bb = a7 + 1
aO:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+376))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bc + R
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	*(*uint8)(unsafe.Add(a, uint32(bc+d2))) = uint8(ba)
	bd = bb - R
	if uint32(R) < uint32(bd) {
		bb = bd
		goto aO
	}
	goto d
Q:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fU
	gv = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = base.I32_trunc_sat_f64_s(gv)
	Fn19872(m, b+360, 8949306, b+240)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
P:
	gu = *(*float64)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = base.I32_trunc_sat_f64_s(gu)
	Fn19872(m, b+360, 8949377, b+224)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
Z:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+384))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	if dW&4 != 0 {
		goto aP
	}
	fT = base.I64_div_s(ck, int64(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fT - 210866760000
	Fn19872(m, b+360, 8886096, b+192)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
O:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fS
	Fn19872(m, b+360, 8949311, b+176)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
N:
	O = *(*int32)(unsafe.Add(a, uint32(b)+376))
	E = O + 2
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if 12 <= dO {
		goto aQ
	}
	if o == 112 {
		goto aR
	}
	Q = 8701420
aS:
	if uint32(a4) <= uint32(E) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = E
	dT = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(dT+O))) = uint16(dU)
	c = c + 2
	d = k
	goto b
M:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	Fn19872(m, b+360, 8949377, b+160)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
Y:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dK
	Fn19872(m, b+360, 8949377, b+144)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
L:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_div(base.F64_convert_i64_s(fR), float64(8.64e+07))
	Fn19872(m, b+360, 8767500, b+128)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
X:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fN
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(ds)
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aR
	f = b + 432
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if dt != 0 {
		goto j
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if du == 0 {
		goto aU
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aT-10000) < 4294952583 {
		goto aV
	}
	dv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = aT
	aV = dv
	z = dw
aW:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if aW&1 == 0 {
		goto aX
	}
aV:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(f))) = t
	dx = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(dx)
aY:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	fP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	fQ = base.I64_div_s(fO-fP+43200000, int64(86400000))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = base.I32_wrap_i64(fQ) + 1
	Fn19872(m, b+360, 8949048, b+112)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
K:
	L = *(*int32)(unsafe.Add(a, uint32(b)+404))
	aO = 12
	if aO < L {
		goto aZ
	}
	N = L
a0:
	if N != 0 {
		goto a1
	}
	aP = 12
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	if o == 73 {
		goto a3
	}
	aQ = 8949402
a4:
	Fn19872(m, b+360, aQ, b+96)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
J:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	if o == 72 {
		goto a5
	}
	aN = 8949402
a6:
	Fn19872(m, b+360, aN, b+80)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
I:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dh
	cf = *(*int64)(unsafe.Add(a, uint32(b)+384))
	fH = base.I64_div_s(cf+43200000, int64(86400000))
	di = base.I32_rem_s(base.I32_wrap_i64(fH), int32(7))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if dj == 0 {
		goto a7
	}
	cg = cf + base.I64_extend_i32_s((3-di)*86400000)
	if 464269060800000 <= uint64(cg) {
		goto a8
	}
	ch = base.I64_div_u_s(cg+43200000, int64(86400000))
	aE = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(ch), float64(32044.75)), float64(36524.25)))
	dk = base.I32_div_s(aE+48, int32(-4))
	aF = base.I32_wrap_i64(ch) + aE + dk + 1498
	aG = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(aF), float64(-122.1)), float64(365.25)))
	dl = base.I32_div_u_s(aG&32767*36525, int32(100))
	aH = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aF-dl), float64(30.6001)))
	if aH < 14 {
		goto a9
	}
	aI = -13
ba:
	if 2 < aI+aH {
		goto bb
	}
	aJ = -4715
bc:
	aK = aJ + aG
	aL = b + 432
bd:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
be:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if o == 103 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn19872(m, b+360, 8948821, b - -64)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
H:
	df = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = df
	fG = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = fG
	Fn19872(m, b+360, 8949367, b+32)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
W:
	cx = float64(59.999)
	cy = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(cy, cx) != 0 {
		goto bg
	}
	cz = cy
bh:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = cz
	Fn19872(m, b+360, 8771853, b+16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
bg:
	cz = cx
	goto bh
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 2000
	aK = 1
	aL = b + 320
	goto bd
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 0
	goto be
a9:
	aI = -1
	goto ba
bb:
	aJ = -4716
	goto bc
bf:
	dm = base.I32_rem_s(aM, int32(100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	Fn19872(m, b+360, 8949377, b+48)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
a5:
	aN = 8949377
	goto a6
aZ:
	N = L - aO
	goto a0
a1:
	aP = N
	goto a2
a3:
	aQ = 8949377
	goto a4
j:
	goto aY
aX:
	dy = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(dy)
	dz = base.B2i32(z < 3)
	if z < 3 {
		goto bi
	}
	aX = z
bj:
	aY = 306001
	dA = base.I32_div_s(aX*aY+aY, int32(10000))
	aZ = aU - dz
	a0 = 100
	dB = base.I32_div_u_s(aZ*36525+172251900, a0)
	a1 = (aZ + 4800) & 65535
	dC = base.I32_div_u_s(a1, a0)
	dD = base.I32_div_u_s(a1, int32(400))
	ci = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(aV+dA+dB-dC+dD+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ci
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+42)))
	if dE == 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gt = *(*float64)(unsafe.Add(a, uint32(f)+32))
	cj = base.I64_extend_i32_s(dF*60000+dG*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gt, float64(1000)), float64(0.5))) + ci)
	*(*int64)(unsafe.Add(a, uint32(f))) = cj
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if a2 == 0 {
		goto j
	}
	a3 = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+41)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = a3
	dH = aW&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(f))) = cj - base.I64_extend_i32_s(a2*60000)
	goto j
aU:
	aS = 1
	aU = 2000
	aV = aS
	z = aS
	goto aW
bi:
	aX = z + 12
	goto bj
aQ:
	if o == 112 {
		goto bk
	}
	P = 8694015
bl:
	if uint32(a4) <= uint32(E) {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = E
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(dQ+O))) = uint16(dR)
	c = c + 2
	d = k
	goto b
bk:
	P = 9076237
	goto bl
bm:
	Fn19867(m, b+360, P, 2)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
aR:
	Q = 9078029
	goto aS
aT:
	Fn19867(m, b+360, Q, 2)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_div(base.F64_convert_i64_s(ck-210866760000000), float64(1000))
	Fn19872(m, b+360, 8771860, b+208)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	c = c + 2
	d = k
	goto b
aI:
	a6 = Fn19871(m, b+360, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if a6 <= 0 {
		goto d
	}
	a7 = a6
	goto aJ
aK:
	a9 = a8
	goto aL
aM:
	ba = a9
	goto aN
i:
	goto aH
aG:
	d9 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(d9)
	ea = base.B2i32(A < 3)
	if A < 3 {
		goto bn
	}
	bk = A
bo:
	bl = 306001
	eb = base.I32_div_s(bk*bl+bl, int32(10000))
	bm = bh - ea
	bn = 100
	ec = base.I32_div_u_s(bm*36525+172251900, bn)
	bo = (bm + 4800) & 65535
	ed = base.I32_div_u_s(bo, bn)
	ee = base.I32_div_u_s(bo, int32(400))
	cl = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bi+eb+ec-ed+ee+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cl
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(g)+42)))
	if ef == 0 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(g)+20))
	gw = *(*float64)(unsafe.Add(a, uint32(g)+32))
	cm = base.I64_extend_i32_s(eg*60000+eh*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gw, float64(1000)), float64(0.5))) + cl)
	*(*int64)(unsafe.Add(a, uint32(g))) = cm
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bp == 0 {
		goto i
	}
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+41)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bq
	ei = bj&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(ei)
	*(*int64)(unsafe.Add(a, uint32(g))) = cm - base.I64_extend_i32_s(bp*60000)
	goto i
aD:
	bf = 1
	bh = 2000
	bi = bf
	A = bf
	goto aF
bn:
	bk = A + 12
	goto bo
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = 2000
	bx = 1
	by = b + 344
	goto aw
ar:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = q
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
	*(*uint16)(unsafe.Add(a, uint32(b)+316)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(q)
	bz = 2
	bA = q
	X = W
	bB = q
	bC = q
	goto ax
as:
	bv = -1
	goto at
au:
	bw = -4716
	goto av
h:
	goto aC
aB:
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(eG)
	eH = base.B2i32(B < 3)
	if B < 3 {
		goto bp
	}
	bI = B
bq:
	bJ = 306001
	eI = base.I32_div_s(bI*bJ+bJ, int32(10000))
	bK = bF - eH
	bL = 100
	eJ = base.I32_div_u_s(bK*36525+172251900, bL)
	bM = (bK + 4800) & 65535
	eK = base.I32_div_u_s(bM, bL)
	eL = base.I32_div_u_s(bM, int32(400))
	cr = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bG+eI+eJ-eK+eL+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cr
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+42)))
	if eM == 0 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	eO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gx = *(*float64)(unsafe.Add(a, uint32(h)+32))
	cs = base.I64_extend_i32_s(eN*60000+eO*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gx, float64(1000)), float64(0.5))) + cr)
	*(*int64)(unsafe.Add(a, uint32(h))) = cs
	bN = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bN == 0 {
		goto h
	}
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+41)) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bO
	eP = bH&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(h)+44)) = uint8(eP)
	*(*int64)(unsafe.Add(a, uint32(h))) = cs - base.I64_extend_i32_s(bN*60000)
	goto h
ay:
	bD = 1
	bF = 2000
	bG = bD
	B = bD
	goto aA
bp:
	bI = B + 12
	goto bq
g:
	goto ap
ao:
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+40)) = uint8(eY)
	eZ = base.B2i32(C < 3)
	if C < 3 {
		goto br
	}
	bV = C
bs:
	bW = 306001
	e0 = base.I32_div_s(bV*bW+bW, int32(10000))
	bX = bS - eZ
	bY = 100
	e1 = base.I32_div_u_s(bX*36525+172251900, bY)
	bZ = (bX + 4800) & 65535
	e2 = base.I32_div_u_s(bZ, bY)
	e3 = base.I32_div_u_s(bZ, int32(400))
	ct = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(bT+e0+e1-e2+e3+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ct
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+42)))
	if e4 == 0 {
		goto g
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gy = *(*float64)(unsafe.Add(a, uint32(i)+32))
	cu = base.I64_extend_i32_s(e5*60000+e6*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(gy, float64(1000)), float64(0.5))) + ct)
	*(*int64)(unsafe.Add(a, uint32(i))) = cu
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if b0 == 0 {
		goto g
	}
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+41)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = b1
	e7 = bU&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(i)+44)) = uint8(e7)
	*(*int64)(unsafe.Add(a, uint32(i))) = cu - base.I64_extend_i32_s(b0*60000)
	goto g
al:
	bQ = 1
	bS = 2000
	bT = bQ
	C = bQ
	goto an
br:
	bV = C + 12
	goto bs
ai:
	b2 = Fn19871(m, b+360, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if b2 <= 0 {
		goto d
	}
	b3 = b2
	goto aj
n:
	fo = *(*int32)(unsafe.Add(a, _consts[50]))
	if fo != 0 {
		goto bt
	}
bu:
	fw = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fw].(func(*base.Module, int32))(m, l)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto c
o:
	fm = *(*int32)(unsafe.Add(a, uint32(n)+528))
	if fm == 0 {
		goto n
	}
	Fn19856(m, n, l)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto c
ab:
	fj = *(*int32)(unsafe.Add(a, uint32(n)+344))
	*(*int32)(unsafe.Add(a, uint32(l))) = fj
	*(*int32)(unsafe.Add(a, uint32(n)+344)) = l
	goto c
bt:
	fp = *(*int32)(unsafe.Add(a, _consts[52]))
	fq = m.T0[fp].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = 25702016
	ft = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = ft - fq
	fu = 25702052
	fv = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fv - 1
	goto bu
ag:
	b7 = 8949377
	goto ah
af:
	Fn19867(m, b+360, b8, F)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn20964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, cC, b, bj, cD, cE, cF, cG, bk, cH, z, aO, cI, cJ, bl, W int32
	var cK, cL, cM, cN, an, X, bm, bn, cO, cP, cQ, cR, Y, bo, Z, bp int32
	var bq, cS, cT, cU, cV, aa, br, ab, bs, bt, cW, cX, cY, cZ, ac, ao int32
	var f, ap, c0, c1, bu, ad, c2, c3, c4, c5, c6, ae, c7, j, aq, c8 int32
	var c9, bv, af, da, db, dc, dd, de, c, ar, df, dg, bw, ag, dh, di int32
	var dj, dk, bx, dl, A, as, dm, dn, by, ah, do, dp, dq, dr, g, bz int32
	var ds, at, dt, du, dv, bA, dw, dx, dy, dz, au, s, aP, aQ, bB, bC int32
	var h, t, u, av, aw, dA, bD, dB, dC, bE, dD, dE, dF, dG, dH, dI int32
	var bF, dJ, dK, bG, dL, dM, aR, L, N, B, dN, aS, dO, dP, dQ, dR int32
	var bH, bI, bJ, bK, bL, l, dS, d, dT, aT, dU, aU, dV, ax, C, ai int32
	var O, dW, ay, dX, dY, az, bM, bN, dZ, d0, d1, d2, d3, bO, bP, D int32
	var E, F, d4, aj, aA, ak, aB, d5, bQ, aV, bR, bS, bT, bU, d6, P int32
	var Q, G, aC, aW, bV, bW, bX, bY, aD, aX, aY, d7, bZ, aZ, a0, d8 int32
	var aE, d9, b0, a1, ea, a2, eb, ec, aF, R, ed, aG, ee, ef, b1, b2 int32
	var b3, eg, eh, ei, ej, ek, b4, H, el, S, aH, em, b5, b6, b7, en int32
	var n, o, p, q, b8, eo, v, w, x, I, b9, a3, T, aI, ep, ca int32
	var eq, er, es, et, eu, r, y, k, ev, a4, ew, ex, aJ, al, ey, ez int32
	var cb, eA, cc, aK, cd, ce, aL, cf, eB, cg, eC, eD, eE, a5, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, eO, ch, ci, eP, cj, eQ, a6, eR, aM int32
	var ck, am, eS, cl, eT, eU, eV, eW, eX, eY, eZ, e0, U, e1, a7, e2 int32
	var e3, cm, e4, e5, e6, e7, e8, aN, cn, co, cp, e9, cq, fa, cr, fb int32
	var cs, fc, ct, fd, fe, cu, ff, cv, i, fg, cw, fh, fi, fj, cx, a8 int32
	var fk, V, fl, a9, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, ba, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP int32
	var cy, fQ, fR, J, fS, fT, bb, fU, fV, bc, fW, fX, bd, fY, cz, fZ int64
	var K, cA, cB int64
	var be, bf, bg, bh, bi float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cN, c5, dd, dk, dr, ej, fq, fs, fA, fC, fK, fM
	e = 0
	cy = 0
	cC = m.G0
	b = cC - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	if l3 != 5 {
		goto J
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = m.T0[cG].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.MemoryFill(m, b+124, int32(0), int32(68))
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	if aO&36 != 0 {
		goto K
	}
	if aO&8 != 0 {
		goto L
	}
	if aO&18 == 0 {
		J = cy
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if cI == 0 {
		J = cy
		goto c
	}
	cJ = m.G0
	bl = 16
	W = cJ - bl
	m.G0 = W
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	cN = Fn20042(m, cK, W+8, cL, cM)
	a = m.M
	fR = *(*int64)(unsafe.Add(a, uint32(W)+8))
	m.G0 = W + bl
	J = fR
c:
	an = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if X == an {
		Y = an
		goto m
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(X)+16)))
	bn = 514
	if bm&bn != bn {
		goto t
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+18)))
	if cO != 1 {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = cP
m:
	if Y != 0 {
		goto M
	}
	bo = 9355702
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if Z == 0 {
		aa = an
		goto n
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+16)))
	bq = 514
	if bp&bq != bq {
		goto u
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+18)))
	if cS != 1 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = cT
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	if aa != 0 {
		goto O
	}
	br = 9355702
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if ab == 0 {
		ac = e
		goto o
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+16)))
	bt = 514
	if bs&bt != bt {
		goto v
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+18)))
	if cW != 1 {
		goto v
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = cX
o:
	ao = base.I32_wrap_i64(J)
	f = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if ap&36 != 0 {
		goto Q
	}
	if ap&8 != 0 {
		goto R
	}
	if ap&18 == 0 {
		c = f
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c0 == 0 {
		c = f
		goto b
	}
	c1 = m.G0
	bu = 16
	ad = c1 - bu
	m.G0 = ad
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	c5 = Fn20042(m, c2, ad+8, c3, c4)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	m.G0 = ad + bu
	c6 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ae = c6
	bb = fT
w:
	if bb <= 0 {
		c = ae
		goto b
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+16)))
	j = ae
	aq = c7
S:
	if aq&36 != 0 {
		goto T
	}
	if aq&8 != 0 {
		goto U
	}
	if aq&18 == 0 {
		c = j
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c8 == 0 {
		c = j
		goto b
	}
	c9 = m.G0
	bv = 16
	af = c9 - bv
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(j)+8))
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	dd = Fn20042(m, da, af+8, db, dc)
	a = m.M
	fV = *(*int64)(unsafe.Add(a, uint32(af)+8))
	m.G0 = af + bv
	bc = fV
x:
	if 63 < bc {
		goto V
	}
	de = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	c = de
b:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if ar&36 != 0 {
		goto W
	}
	if ar&8 != 0 {
		goto X
	}
	if ar&18 == 0 {
		g = e
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if df == 0 {
		g = e
		goto d
	}
	dg = m.G0
	bw = 16
	ag = dg - bw
	m.G0 = ag
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	dk = Fn20042(m, dh, ag+8, di, dj)
	a = m.M
	fX = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	m.G0 = ag + bw
	bd = fX
y:
	if bd <= 0 {
		g = e
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bx)+16)))
	A = bx
	as = dl
Y:
	if as&36 != 0 {
		goto Z
	}
	if as&8 != 0 {
		goto aa
	}
	cz = 0
	if as&18 == 0 {
		K = cz
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dm == 0 {
		K = cz
		goto e
	}
	dn = m.G0
	by = 16
	ah = dn - by
	m.G0 = ah
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	dr = Fn20042(m, do, ah+8, dp, dq)
	a = m.M
	fZ = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	m.G0 = ah + by
	K = fZ
e:
	g = base.I32_wrap_i64(K)
d:
	bz = 7
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = m.T0[ds].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn19861(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto ab
	}
	bA = Fn19863(m, base.I64_extend_i32_s(at))
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bA == 0 {
		au = bz
		s = e
		aP = 1
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, l1, b+120)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	au = dy
	s = bA
	aP = 0
z:
	if 0 < ao {
		goto ac
	}
	aQ = 0
ad:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	if bB < bk {
		goto ae
	}
	a3 = au
	T = aQ
	aI = e
af:
	if a3 != 0 {
		r = a3
		y = T
		k = aI
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ca = m.T0[ep].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, T, b+140, b+144)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ca|er != 0 {
		r = ca
		y = T
		k = aI
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	et = m.T0[es].(func(*base.Module, int32, int32, int32) int32)(m, l1, T, b+116)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	r = et
	y = T
	k = aI
f:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ev == 0 {
		i = r
		goto g
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	if r == a4 {
		goto ag
	}
	aJ = r
ah:
	if ac != 0 {
		goto ai
	}
	al = 9355702
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g + k - 1
	if k <= 0 {
		aK = aJ
		goto A
	}
	if aJ != 0 {
		aK = aJ
		goto A
	}
	ey = Fn27955(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	ez = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ez
	cb = Fn19881(m, 8557544, b+48)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cb
	if cb != 0 {
		goto ak
	}
	cc = 7
al:
	aK = cc
A:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cd < 0 {
		am = aK
		goto p
	}
	ce = cd
	aL = aK
am:
	if k <= ce {
		am = aL
		goto p
	}
	if aL != 0 {
		am = aL
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if eB <= cf {
		goto an
	}
	cg = cf
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+36))
	a5 = m.T0[eE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, eC, cg, b+204, b+200, b+196)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if a5 != 0 {
		aM = a5
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eG != eH {
		goto C
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+28))
	eN = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, eJ, eK)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ch = eI + eN - 1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if eP < 0 {
		goto ap
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cj < ci {
		aM = a5
		goto B
	}
	if ch <= cj {
		goto C
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
C:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a6 = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	eR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a6 < eR {
		cg = a6
		goto ao
	}
	aM = 0
B:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if 0 <= ck {
		ce = ck
		aL = aM
		goto am
	}
	am = aM
p:
	if am != 0 {
		U = am
		goto D
	}
an:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cl = m.T0[eS].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, y, b+192, b+92)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if cl != 0 {
		U = cl
		goto D
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	eZ = m.T0[eY].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, eU, eV, eW, eX, b+124, 14155)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	U = eZ
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if e1 == 0 {
		goto q
	}
	if U != 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a7 == 0 {
		goto q
	}
	e2 = Fn27955(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3
	cm = Fn19881(m, 8557544, b+32)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cm
	if cm != 0 {
		goto ar
	}
	i = 7
g:
	if i == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = i
	fi = *(*int32)(unsafe.Add(a, uint32(l2)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi)+16)))
	if fj&1 == 0 {
		goto E
	}
	switch i - 100 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	if i == 516 {
		V = 9086583
		goto j
	}
	cx = 8589549
	a8 = i & 255
	if 28 < uint32(a8) {
		V = cx
		goto j
	}
	if int32(1)<<(uint(a8)%32)&21037060 != 0 {
		V = cx
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a8<<2)+uint32(_consts[55])))
	V = fk
j:
	Fn19995(m, l2, V, -1, 1, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a9 != 0 {
		goto av
	}
aw:
	if aP == 0 {
		goto ax
	}
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba == 0 {
		goto F
	}
	fG = *(*int32)(unsafe.Add(a, _consts[50]))
	if fG != 0 {
		goto az
	}
aA:
	fO = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fO].(func(*base.Module, int32))(m, ba)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
F:
	m.G0 = b + 208
	return
J:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bj
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cE = Fn19921(m, cD, 9251501, -1, bj, -1)
	a = m.M
	cF = m.ExcPending
	if cF == 0 {
		goto F
	}
a:
	return
K:
	fQ = *(*int64)(unsafe.Add(a, uint32(z)))
	J = fQ
	goto c
L:
	be = *(*float64)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(be, float64(-9.223372036854775e+18)) != 0 {
		goto aB
	}
	if base.F64_gt(be, float64(9.223372036854775e+18)) != 0 {
		goto aC
	}
	J = base.I64_trunc_sat_f64_s(be)
	goto c
aB:
	J = int64(-9223372036854775807 - 1)
	goto c
aC:
	J = 9223372036854775807
	goto c
t:
	if bm&1 != 0 {
		Y = 0
		goto m
	}
	cQ = Fn19870(m, X, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Y = cQ
	goto m
M:
	bo = Y
	goto N
u:
	if bp&1 != 0 {
		aa = an
		goto n
	}
	cU = Fn19870(m, Z, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aa = cU
	goto n
O:
	br = aa
	goto P
v:
	if bs&1 != 0 {
		ac = e
		goto o
	}
	cY = Fn19870(m, ab, 1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ac = cY
	goto o
Q:
	fS = *(*int64)(unsafe.Add(a, uint32(f)))
	ae = f
	bb = fS
	goto w
R:
	bf = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(bf, float64(-9.223372036854775e+18)) != 0 {
		c = f
		goto b
	}
	if base.F64_gt(bf, float64(9.223372036854775e+18)) != 0 {
		j = f
		aq = ap
		goto S
	}
	ae = f
	bb = base.I64_trunc_sat_f64_s(bf)
	goto w
T:
	fU = *(*int64)(unsafe.Add(a, uint32(j)))
	bc = fU
	goto x
U:
	bg = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(bg, float64(-9.223372036854775e+18)) != 0 {
		c = j
		goto b
	}
	if base.F64_gt(bg, float64(9.223372036854775e+18)) == 0 {
		bc = base.I64_trunc_sat_f64_s(bg)
		goto x
	}
	g = 64
	goto d
V:
	g = 64
	goto d
W:
	fW = *(*int64)(unsafe.Add(a, uint32(c)))
	bd = fW
	goto y
X:
	bh = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(bh, float64(-9.223372036854775e+18)) != 0 {
		g = e
		goto d
	}
	if base.F64_gt(bh, float64(9.223372036854775e+18)) != 0 {
		A = c
		as = ar
		goto Y
	}
	bd = base.I64_trunc_sat_f64_s(bh)
	goto y
Z:
	fY = *(*int64)(unsafe.Add(a, uint32(A)))
	K = fY
	goto e
aa:
	bi = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(bi, float64(-9.223372036854775e+18)) != 0 {
		goto aD
	}
	if base.F64_gt(bi, float64(9.223372036854775e+18)) != 0 {
		goto aE
	}
	K = base.I64_trunc_sat_f64_s(bi)
	goto e
aD:
	K = int64(-9223372036854775807 - 1)
	goto e
aE:
	K = 9223372036854775807
	goto e
ab:
	au = bz
	s = e
	aP = 1
	goto z
ac:
	aQ = ao
	goto ad
ae:
	bC = au
	h = 0
	t = aQ
	u = e
	av = e
aF:
	if base.B2i32(h != ao)&base.B2i32(0 <= ao) != 0 {
		v = bC
		w = t
		x = u
		I = av
		goto h
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bD = m.T0[dA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, h, b+112, b+84)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if bD != 0 {
		r = bD
		y = t
		k = u
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bE = m.T0[dC].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, h, b+92, b+88)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bE != 0 {
		r = bE
		y = t
		k = u
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bF = m.T0[dI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, dE, dF, dG, dH, b+96, 14154)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if bF != 0 {
		r = bF
		y = t
		k = u
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bG = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, l1, h, b+80)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if bG != 0 {
		r = bG
		y = t
		k = u
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dM <= 0 {
		goto aG
	}
	aR = 0
	L = t
	N = u
	B = av
aH:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = m.T0[dN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, aR, b+76, b+72, b+68)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dP != h {
		n = aS
		o = L
		p = N
		q = B
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dR < dQ {
		goto aI
	}
	if aS != 0 {
		v = aS
		w = L
		x = N
		I = B
		goto h
	}
	bH = 0
	bI = base.B2i32(at == bH)
	if bI == bH {
		goto aJ
	}
aK:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = b - -64
	l = 0
	dS = m.G0
	d = dS - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	cB = base.I64_extend_i32_s(g)
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aU = -1
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if dV <= 0 {
		aj = aU
		aA = l
		ak = aT
		aB = l
		goto r
	}
	if aT != 0 {
		aj = aU
		aA = l
		ak = aT
		aB = l
		goto r
	}
	ax = 1
	C = aU
	ai = l
	O = l
aL:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, ax-1, d+12, d+8, d+4)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if ay != 0 {
		D = C
		E = ai
		F = O
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dY != h {
		D = C
		E = ai
		F = O
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az < bK {
		D = C
		E = ai
		F = O
		goto k
	}
	if cB+base.I64_extend_i32_s(bK) <= base.I64_extend_i32_s(az) {
		D = C
		E = ai
		F = O
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = s + bM
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d2 = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, l1, bM)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if C < 0 {
		goto aM
	}
	bO = C
aN:
	if dZ != 0 {
		goto aO
	}
	bP = 1000
aP:
	D = bO
	E = d2 + az
	F = bP + O
k:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d4 <= ax {
		aj = D
		aA = E
		ak = ay
		aB = F
		goto r
	}
	if ay == 0 {
		ax = ax + 1
		C = D
		ai = E
		O = F
		goto aL
	}
	aj = D
	aA = E
	ak = ay
	aB = F
r:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = aB
	if bL != 0 {
		goto aQ
	}
aR:
	m.G0 = d + 16
	if ak != 0 {
		v = ak
		w = L
		x = N
		I = B
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B < bU {
		goto aS
	}
	P = L
	Q = N
	G = B
aT:
	aC = 0
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == aC {
		n = aC
		o = P
		p = Q
		q = G
		goto i
	}
	if bT <= g {
		n = aC
		o = P
		p = Q
		q = G
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bX = 1
	if aW <= bX {
		goto aU
	}
	bY = aW
aV:
	aD = bY - 1
	if aD == 0 {
		aZ = aD
		goto G
	}
	aX = bW + 4
	aY = 0
aW:
	d7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if d7 <= bV {
		goto aX
	}
	aZ = aY
G:
	a0 = aZ << 2
	d8 = *(*int32)(unsafe.Add(a, uint32(bW+a0)))
	if bV <= d8 {
		n = aC
		o = P
		p = Q
		q = G
		goto i
	}
	aE = 0
	if bI == aE {
		goto aY
	}
aZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(d9+a0)))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a1
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, l1, b+192)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ec <= 0 {
		S = a2
		aH = aE
		goto s
	}
	if a2 != 0 {
		S = a2
		aH = aE
		goto s
	}
	aF = 1
	R = aE
a0:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aG = m.T0[ed].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, aF-1, b+204, b+200, b+196)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if aG != 0 {
		H = R
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ef != h {
		H = R
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b1 < b0 {
		H = R
		goto l
	}
	if base.I64_extend_i32_s(b0)+base.I64_extend_i32_s(g) <= base.I64_extend_i32_s(b1) {
		H = R
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	b3 = s + b2
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(eh)
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ej = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, l1, b2)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if eg != 0 {
		goto a1
	}
	b4 = 1000
a2:
	H = b4 + R
l:
	if aG != 0 {
		S = aG
		aH = H
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aF < el {
		aF = aF + 1
		R = H
		goto a0
	}
	S = aG
	aH = H
s:
	if S != 0 {
		n = S
		o = P
		p = Q
		q = G
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(em+a0)))
	if b5 != 0 {
		goto a3
	}
	b6 = 120
a4:
	b7 = b6 + aH
	if b7 <= G {
		n = S
		o = P
		p = Q
		q = G
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = en
	n = 0
	o = h
	p = b5
	q = b7
i:
	if n != 0 {
		v = n
		w = o
		x = p
		I = q
		goto h
	}
	b8 = aR + 1
	eo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b8 < eo {
		aR = b8
		L = o
		N = p
		B = q
		goto aH
	}
	v = n
	w = o
	x = p
	I = q
h:
	b9 = h + 1
	if b9 != bk {
		bC = v
		h = b9
		t = w
		u = x
		av = I
		goto aF
	}
	a3 = v
	T = w
	aI = x
	goto af
aG:
	v = 0
	w = t
	x = u
	I = av
	goto h
aI:
	v = 267
	w = L
	x = N
	I = B
	goto h
aJ:
	base.MemoryFill(m, s, int32(0), at)
	goto aK
aM:
	bO = az
	goto aN
aO:
	bP = 1
	goto aP
aQ:
	d5 = base.I32_div_s(aj+g-aA, int32(-2))
	bQ = d5 + aj
	if base.I64_extend_i32_s(bJ) < base.I64_extend_i32_s(bQ)+cB {
		goto a5
	}
	aV = bQ
a6:
	bR = 0
	if bR < aV {
		goto a7
	}
	bS = bR
a8:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bS
	goto aR
a5:
	aV = bJ - g
	goto a6
a7:
	bS = aV
	goto a8
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = h
	Q = d6
	G = bU
	goto aT
aU:
	bY = bX
	goto aV
aX:
	bZ = aY + 1
	if bZ != aD {
		aX = aX + 4
		aY = bZ
		goto aW
	}
	aZ = aD
	goto G
aY:
	base.MemoryFill(m, s, int32(0), at)
	goto aZ
a1:
	b4 = 1
	goto a2
a3:
	b6 = 100
	goto a4
ag:
	ew = Fn21180(m, l0, l1, y, b+148)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aJ = ew
	goto ah
ai:
	al = ac
	goto aj
ak:
	cc = 0
	goto al
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	goto aq
H:
	fd = Fn27955(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	fe = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	cu = Fn19881(m, 8557544, b)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cu
	if cu != 0 {
		goto a9
	}
	cv = 7
ba:
	i = cv
	goto g
I:
	if aN != 0 {
		i = aN
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cn == 0 {
		i = aN
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cp = cn + co
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cq = e9 - co
	if cq < 0 {
		goto bb
	}
	cr = cq
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cp
	cs = Fn19881(m, 8557544, b+16)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cs
	if cs != 0 {
		goto bd
	}
	ct = 7
be:
	i = ct
	goto g
ar:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e7 < e8-1 {
		goto H
	}
	aN = 0
	goto I
q:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e6-1 <= e5 {
		aN = U
		goto I
	}
	if U != 0 {
		i = U
		goto g
	}
	goto H
bb:
	fa = Fn27955(m, cp)
	a = m.M
	cr = fa
	goto bc
bd:
	ct = 0
	goto be
a9:
	cv = 0
	goto ba
as:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cw = -1
	Fn19995(m, l2, fg, cw, 1, cw)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto E
au:
	V = 8838729
	goto j
at:
	V = 8838418
	goto j
av:
	fm = *(*int32)(unsafe.Add(a, _consts[50]))
	if fm != 0 {
		goto bf
	}
bg:
	fu = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fu].(func(*base.Module, int32))(m, a9)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto aw
bf:
	fn = *(*int32)(unsafe.Add(a, _consts[52]))
	fo = m.T0[fn].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = 25702016
	fr = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fr - fo
	fs = 25702052
	ft = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = ft - 1
	goto bg
ax:
	fw = *(*int32)(unsafe.Add(a, _consts[50]))
	if fw != 0 {
		goto bh
	}
bi:
	fE = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fE].(func(*base.Module, int32))(m, s)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto ay
bh:
	fx = *(*int32)(unsafe.Add(a, _consts[52]))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = 25702016
	fB = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fB - fy
	fC = 25702052
	fD = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fD - 1
	goto bi
az:
	fH = *(*int32)(unsafe.Add(a, _consts[52]))
	fI = m.T0[fH].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = 25702016
	fL = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fL - fI
	fM = 25702052
	fN = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fN - 1
	goto aA
}
func Fn21079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d8, b6, b7, ak, aV, d9, aW, aX, b8, ea, aY, b9, eb, ec, ca, al int32
	var aZ, D, am, ed, ee, cb, a0, a1, a2, ef, a3, a4, R, eg, a5, a6 int32
	var cc, eh, a7, cd, a8, ce, j, ei, cf, cg, ej, ek, ch, el, em, en int32
	var ci, eo, ep, cj, eq, S, ck, a9, ba, cl, er, an, cm, cn, co, g int32
	var bb, es, et, cp, eu, ev, ew, cq, ex, ey, cr, cs, ez, E, ct, eA int32
	var eB, ao, bc, cu, cv, T, bd, be, eC, eD, F, c, r, l, bf, eE int32
	var b, U, eF, eG, eH, eI, cw, eJ, eK, cx, eL, eM, bg, bh, k, cy int32
	var cz, cA, ap, cB, cC, bi, eN, cD, bj, eO, V, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, cE, e0, bk, cF, bl, s, cG, cH, cI, e1 int32
	var e2, e3, cJ, cK, cL, h, bm, aq, cM, cN, w, cO, e4, e5, e6, e7 int32
	var e8, e9, bn, W, cP, cQ, fa, cR, bo, cS, fb, cT, fc, fd, cU, fe int32
	var cV, ff, bp, cW, fg, fh, fi, ar, cX, fj, fk, fl, bq, fm, cY, cZ int32
	var fn, as, c0, fo, fp, fq, br, fr, fs, bs, t, c1, ft, fu, fv, fw int32
	var fx, c2, c3, G, fy, c4, at, c5, bt, fz, bu, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, au, c6, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, av, c7, H, fV, bv, fW, c8, fX, fY, fZ, bw, f0, f1, c9 int32
	var da, f2, aw, db, n, o, f, p, ax, f3, ay, f4, f5, bx, f6, f7 int32
	var f8, e, by, q, bz, dc, az, dd, de, I, df, bA, dg, f9, ga, gb int32
	var gc, dh, gd, ge, bB, di, dj, aA, u, gf, dk, gg, gh, gi, gj, J int32
	var bC, dl, x, dm, dn, i, gk, gl, bD, do, gm, gn, gp, aB, dp, gq int32
	var gr, gs, bE, gt, dq, dr, gu, aC, ds, gv, gw, gx, bF, gy, gz, y int32
	var dt, du, dv, K, dw, L, gA, gB, gC, gD, dx, dy, dz, aD, bG, bH int32
	var dA, bI, dB, bJ, dC, gE, bK, dD, dE, bL, bM, N, gF, gG, dF, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, dG, dH, bN, bO int32
	var aE, bP, gU, gV, dI, X, dJ, z, A, v, B, bQ, bR int32
	var aF, dK, aG, gW, dL, bS, bT, d, aH, dM, aI, dN, dO, aJ, dP, aK int64
	var aL, dQ, gX, O, aM, bU, gY, dR, gZ, bV, Y, aN, bW, g0, bX, dS int64
	var aO, dT, C, Z, bY, dU, dV, aa, dW, ab, ac, bZ, g1, dX, dY, g2 int64
	var dZ, P, b0, g3, g4, d0, aP, g5, d1, d2, b1, Q, g6, b2, d3, d4 int64
	var ad, d5, ae, b3, af, aQ, aR, aS, aT, ag, ah, ai, b4, d6, aj, aU int64
	var d7, g7, g8, b5, g9, ha int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = eT, eV, fE, fG, fP, fR, gA, gB, gC, gD, gE, gO, gQ
	d8 = m.G0
	b6 = d8 - 224
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if d9 != 0 {
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	gW = *(*int64)(unsafe.Add(a, uint32(eb)))
	dL = gW
I:
	ec = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ca = l0
	al = l1
	aZ = ec
	bS = dL
	D = b7
	am = b6
	ed = ak + 12
	ee = ak
J:
	if 0 < aZ {
		goto K
	}
	cv = ca
	T = al
	bU = bS
	bd = am
L:
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = bU
	be = *(*int32)(unsafe.Add(a, uint32(T)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+68))
	if eD != 0 {
		goto M
	}
	F = T
	c = bd
	r = 0
	l = be
	bf = be + 12
N:
	eE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eE <= r {
		goto O
	}
	b = *(*int32)(unsafe.Add(a, uint32(bf+r<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U <= 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if uint32(U) < 5 {
		bg = cw
		bh = U
		k = c + 32
		goto l
	}
	eJ = Fn19861(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != 0 {
		goto m
	}
	cx = Fn19863(m, base.I64_extend_i32_u(U*24))
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if cx == 0 {
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bg = cw
	bh = eM
	k = cx
l:
	cy = bh * 24
	if cy != 0 {
		goto Q
	}
R:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < cz {
		goto S
	}
	cL = cz
T:
	h = b + 4
	bm = cL
n:
	gZ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	aq = bm
	bV = gZ
U:
	if 0 < aq {
		goto V
	}
	cP = aq
	C = bV
W:
	if C&2147483647 != 0 {
		goto X
	}
	cQ = 0
Y:
	if cQ == 0 {
		goto Z
	}
	bs = cP
aa:
	if bs <= 0 {
		bm = bs
		goto n
	}
	t = k
	c1 = 0
ab:
	ft = *(*int32)(unsafe.Add(a, uint32(t)))
	fu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	fv = Fn21091(m, ft, fu, t+8, t+16)
	a = m.M
	if fv != 0 {
		goto ac
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(t+13))))
	if fx != 0 {
		goto c
	}
	c2 = c1 + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c2 < c3 {
		t = t + 24
		c1 = c2
		goto ab
	}
	bm = c3
	goto n
H:
	aW = aV + 20
	aX = 0
	aF = 0
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+16)))
	if ea != 0 {
		aY = aX
		aG = aF
		goto o
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b8)))
	if aX != 0 {
		goto ae
	}
af:
	aY = 1
	aG = dK
o:
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if b9 != 0 {
		aW = b9
		aX = aY
		aF = aG
		goto ad
	}
	dL = aG
	goto I
ae:
	if b7 == base.B2i32(dK < aF) {
		aY = 1
		aG = aF
		goto o
	}
	goto af
i:
	m.G0 = bR + 224
	return bQ
b:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = base.B2i32(A|v == 0)
	bQ = v
	bR = B
	goto i
M:
	dH = 0
	bN = *(*int32)(unsafe.Add(a, uint32(be)+12))
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dH
	bO = bN + 20
	aE = dH
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+16)))
	if gU != 0 {
		X = aE
		goto j
	}
	ha = *(*int64)(unsafe.Add(a, uint32(bP)))
	if ha != bU {
		X = aE
		goto j
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if gV <= 0 {
		X = aE
		goto j
	}
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = dI
	X = dI
j:
	dJ = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if dJ != 0 {
		bO = dJ
		aE = X
		goto ag
	}
	z = T
	A = X
	v = 0
	B = bd
	goto b
d:
	ax = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if p != f3 {
		z = n
		A = ax
		v = o
		B = f
		goto b
	}
	if p == 1 {
		goto ah
	}
	if 5 <= p {
		goto ai
	}
	base.MemoryFill(m, f+32, int32(0), int32(192))
	if o != 0 {
		z = n
		A = ax
		v = o
		B = f
		goto b
	}
	e = f + 32
	by = p
p:
	if 0 < by {
		goto aj
	}
q:
	ge = *(*int32)(unsafe.Add(a, uint32(l)+8))
	g2 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bB = ge
	dZ = g2
ak:
	if bB <= 0 {
		goto r
	}
	di = bB
	dj = 1
	aA = 0
	P = dZ
al:
	u = e + aA*48
	b0 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(bf+aA<<2)))
	g3 = int64(*(*int32)(unsafe.Add(a, uint32(gf)+16)))
	g4 = int64(*(*int32)(unsafe.Add(a, uint32(l))))
	d0 = P - (g3 + g4)
	if base.B2i32(b0 <= P)&base.B2i32(d0 <= b0) == 0 {
		goto am
	}
	J = di
	bC = dj
	b1 = P
an:
	dl = aA + 1
	if dl < J {
		di = J
		dj = bC
		aA = dl
		P = b1
		goto al
	}
	if bC == 0 {
		bB = J
		dZ = b1
		goto ak
	}
	if J <= 0 {
		goto r
	}
	x = e + 32
	dm = J
	dn = 0
ao:
	Q = *(*int64)(unsafe.Add(a, uint32(x-16)))
	i = *(*int32)(unsafe.Add(a, uint32(x+8)))
	gk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if gk != 0 {
		goto ap
	}
aq:
	b2 = *(*int64)(unsafe.Add(a, uint32(x)))
	if b2 <= Q {
		goto ar
	}
as:
	gz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	y = gz
at:
	dt = dn + 1
	if dt < y {
		x = x + 48
		dm = y
		dn = dt
		goto ao
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if y <= 0 {
		goto au
	}
	du = y & 3
	dv = 0
	if uint32(y) < 4 {
		goto av
	}
	K = dv
	dw = 0
	L = e + 168
	af = b3
aw:
	aQ = *(*int64)(unsafe.Add(a, uint32(L)))
	aR = *(*int64)(unsafe.Add(a, uint32(L-48)))
	aS = *(*int64)(unsafe.Add(a, uint32(L-96)))
	aT = *(*int64)(unsafe.Add(a, uint32(L-144)))
	gA = base.B2i32(aT < af)
	if aT < af {
		goto ax
	}
	ag = af
ay:
	gB = base.B2i32(aS < ag)
	if aS < ag {
		goto az
	}
	ah = ag
aA:
	gC = base.B2i32(aR < ah)
	if aR < ah {
		goto aB
	}
	ai = ah
aC:
	gD = base.B2i32(aQ < ai)
	if aQ < ai {
		goto aD
	}
	b4 = ai
aE:
	if aT < af {
		goto aF
	}
	dx = dw
aG:
	if aS < ag {
		goto aH
	}
	dy = dx
aI:
	if aR < ah {
		goto aJ
	}
	dz = dy
aK:
	if aQ < ai {
		goto aL
	}
	aD = dz
aM:
	bG = K + 4
	if bG != y&2147483644 {
		K = bG
		dw = aD
		L = L + 192
		af = b4
		goto aw
	}
	if du == 0 {
		bL = aD
		goto aN
	}
	bH = bG
	dA = aD
	d6 = b4
aO:
	bI = bH
	dB = dA
	bJ = e + 24 + bH*48
	aj = d6
	dC = du
aP:
	aU = *(*int64)(unsafe.Add(a, uint32(bJ)))
	gE = base.B2i32(aU < aj)
	if aU < aj {
		goto aQ
	}
	d7 = aj
aR:
	if aU < aj {
		goto aS
	}
	bK = dB
aT:
	dD = 1
	dE = dC - dD
	if dE != 0 {
		bI = bI + dD
		dB = bK
		bJ = bJ + 48
		aj = d7
		dC = dE
		goto aP
	}
	bL = bK
aN:
	g7 = *(*int64)(unsafe.Add(a, uint32(e+bL*48)+24))
	bM = bL
	b5 = g7
s:
	N = e + bM*48
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = b5
	gF = *(*int32)(unsafe.Add(a, uint32(N)))
	gG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dF = N + 24
	gH = Fn21091(m, gF, gG, N+8, dF)
	a = m.M
	if gH != 0 {
		goto aU
	}
aV:
	g9 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if g9 != 4611686018427387904 {
		goto q
	}
aW:
	gI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	if f+32 != e {
		goto aX
	}
aY:
	dG = 0
	z = n
	A = base.B2i32(dG < gJ)
	v = dG
	B = f
	goto b
t:
	n = F
	o = 7
	f = c
	p = r + 1
	goto d
m:
	n = F
	o = 7
	f = c
	p = r
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 1
	bQ = cs
	bR = am
	goto i
K:
	cb = aZ
	bT = bS
	a0 = 1
	a1 = 0
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(ed+a1<<2)))
	ef = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if 0 < ef {
		goto a0
	}
	ao = cb
	aM = bT
	bc = a0
a1:
	cu = a1 + 1
	if cu < ao {
		cb = ao
		bT = aM
		a0 = bc
		a1 = cu
		goto aZ
	}
	if bc == 0 {
		aZ = ao
		bS = aM
		goto J
	}
	cv = ca
	T = al
	bU = aM
	bd = am
	goto L
a0:
	d = bT
	a3 = a0
	a4 = 0
a2:
	R = a2 + 20 + a4*24
	eg = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if eg != 0 {
		goto a3
	}
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aL = *(*int64)(unsafe.Add(a, uint32(g)))
	if aL == d {
		O = d
		E = a3
		goto f
	}
	bb = 0
	if base.B2i32(D == bb)&base.B2i32(aL < d) != 0 {
		goto v
	}
	if base.B2i32(D != 0)&base.B2i32(d < aL) != 0 {
		goto v
	}
	O = aL
	E = bb
f:
	ct = a4 + 1
	eA = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if ct < eA {
		d = O
		a3 = E
		a4 = ct
		goto a2
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	ao = eB
	aM = O
	bc = E
	goto a1
a3:
	a5 = R
	a6 = 0
	aH = 0
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+16)))
	if eh != 0 {
		a7 = a6
		aI = aH
		goto w
	}
	dM = *(*int64)(unsafe.Add(a, uint32(cc)))
	if a6 != 0 {
		goto a5
	}
a6:
	a7 = 1
	aI = dM
w:
	cd = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if cd != 0 {
		a5 = cd
		a6 = a7
		aH = aI
		goto a4
	}
	if d == aI {
		O = d
		E = a3
		goto f
	}
	a8 = R
a7:
	ce = 0
	j = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ei != 0 {
		S = ce
		goto x
	}
	cf = 0
	dN = *(*int64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(D == cf)&base.B2i32(dN < d) == cf {
		goto a8
	}
a9:
	ej = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if ej == 0 {
		goto ba
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)+28))
y:
	Fn21077(m, ch, j, 1, d)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(ch)+44))
	if em != 0 {
		goto g
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if en != 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)+56))
	eo = *(*int32)(unsafe.Add(a, uint32(j)+72))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo)+4)))
	dO = *(*int64)(unsafe.Add(a, uint32(j+ep*104)+168))
	if base.B2i32(ci == 0)&base.B2i32(d <= dO) != 0 {
		goto g
	}
	if ci == 0 {
		goto y
	}
	if d < dO {
		goto y
	}
g:
	cj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(cj)+44))
	*(*int32)(unsafe.Add(a, uint32(cj)+44)) = 0
	S = eq
x:
	if S == 0 {
		goto bb
	}
bc:
	if S == 0 {
		goto bd
	}
	co = S
be:
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = 1
	bQ = co
	bR = am
	goto i
a5:
	if D == base.B2i32(dM < aH) {
		a7 = 1
		aI = aH
		goto w
	}
	goto a6
a8:
	cg = 0
	if base.B2i32(D != cg)&base.B2i32(d < dN) == cg {
		S = ce
		goto x
	}
	goto a9
ba:
	Fn21076(m, j, d)
	a = m.M
	ek = m.ExcPending
	if ek == 0 {
		goto g
	}
a:
	return 0
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if ck != 0 {
		a8 = ck
		goto a7
	}
	goto bc
bd:
	a9 = R
	ba = 0
	aJ = 0
bf:
	cl = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+16)))
	if er != 0 {
		an = ba
		aK = aJ
		goto z
	}
	dP = *(*int64)(unsafe.Add(a, uint32(cl)))
	if ba != 0 {
		goto bg
	}
bh:
	an = 1
	aK = dP
z:
	cm = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if cm != 0 {
		a9 = cm
		ba = an
		aJ = aK
		goto bf
	}
	cn = 0
	if an != 0 {
		O = aK
		E = cn
		goto f
	}
	co = cn
	goto be
bg:
	if D == base.B2i32(dP < aJ) {
		an = 1
		aK = aJ
		goto z
	}
	goto bh
v:
	es = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if es == 0 {
		goto bi
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)+28))
A:
	Fn21077(m, cp, g, 1, d)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	if ev != 0 {
		goto h
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ew != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ex = *(*int32)(unsafe.Add(a, uint32(g)+72))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex)+4)))
	dQ = *(*int64)(unsafe.Add(a, uint32(g+ey*104)+168))
	if base.B2i32(cq == 0)&base.B2i32(d <= dQ) != 0 {
		goto h
	}
	if cq == 0 {
		goto A
	}
	if d < dQ {
		goto A
	}
h:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	*(*int32)(unsafe.Add(a, uint32(cr)+44)) = 0
	if cs != 0 {
		goto u
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ez != 0 {
		goto u
	}
	gX = *(*int64)(unsafe.Add(a, uint32(g)))
	O = gX
	E = bb
	goto f
bi:
	Fn21076(m, g, d)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto h
bj:
	n = F
	o = aw
	f = c
	p = db
	goto d
O:
	n = F
	o = 0
	f = c
	p = r
	goto d
k:
	db = r + 1
	if aw == 0 {
		r = db
		goto N
	}
	goto bj
bk:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if H == av {
		aw = av
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(H) <= uint32(bv) {
		goto bl
	}
	if bv != 0 {
		goto bm
	}
	c8 = 64
bn:
	ac = base.I64_extend_i32_s(c8)
bo:
	if uint64(ac) < uint64(base.I64_extend_i32_u(H)) {
		ac = ac << 1
		goto bo
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fY = Fn19861(m)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY != 0 {
		goto t
	}
	bw = Fn19865(m, fX, ac)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if bw == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(ac)
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c9 = bw
	da = f1
bp:
	if H != 0 {
		goto bq
	}
br:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2 + H
	aw = av
	goto k
P:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eF != 0 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eG != 0 {
		goto B
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if eH == 0 {
		goto bk
	}
B:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	bg = eI
	bh = U
	k = c + 32
	goto l
Q:
	base.MemoryFill(m, k, int32(0), cy)
	goto R
e:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < c4 {
		goto bs
	}
bt:
	if c+32 != k {
		goto bu
	}
bv:
	if 0 < fy {
		aw = G
		goto k
	}
	n = F
	o = G
	f = c
	p = r
	goto d
c:
	G = 0
	goto e
S:
	cA = 0
	ap = cA
	cB = cA
bw:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cC
	bi = ap + b
	eN = *(*int32)(unsafe.Add(a, uint32(bi+40)))
	if eN != 0 {
		goto bx
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bi+36)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	bk = e0
	cF = cE + 12
	bl = 0
by:
	s = ap + k
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = s + 16
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(cH))) = dR
	cI = s + 8
	*(*int64)(unsafe.Add(a, uint32(cI))) = dR
	*(*int32)(unsafe.Add(a, uint32(s+4))) = cG
	e1 = Fn21091(m, bk, cG, cI, cH)
	a = m.M
	if e1 != 0 {
		goto bz
	}
	*(*uint8)(unsafe.Add(a, uint32(s+12))) = uint8(bl)
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(s+13))))
	if e3 != 0 {
		goto c
	}
	cJ = cB + 1
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cJ < cK {
		ap = ap + 24
		cB = cJ
		goto bw
	}
	cL = cK
	goto T
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cD = 20
	gY = *(*int64)(unsafe.Add(a, uint32(F)+24))
	bj = Fn21005(m, bi+cD, gY, c, c+16, c+cD)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bj == 0 {
		eZ = *(*int32)(unsafe.Add(a, uint32(c)))
		bk = V
		cF = c + 20
		bl = base.B2i32(V == eZ)
		goto by
	}
	if V == 0 {
		G = bj
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, _consts[50]))
	if eP != 0 {
		goto bA
	}
bB:
	eX = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[eX].(func(*base.Module, int32))(m, V)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	G = bj
	goto e
bA:
	eQ = *(*int32)(unsafe.Add(a, _consts[52]))
	eR = m.T0[eQ].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = 25702016
	eU = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = eU - eR
	eV = 25702052
	eW = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = eW - 1
	goto bB
bz:
	*(*uint8)(unsafe.Add(a, uint32(s+12))) = uint8(bl)
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(s+13))) = uint8(e2)
	goto c
V:
	cM = 1
	cN = aq
	Y = 0
	aN = bV
bC:
	bW = Y + aN
	w = k + base.I32_wrap_i64(Y)*24
	g0 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if bW != g0 {
		goto bD
	}
	bn = cM
	W = cN
	aO = aN
bE:
	dT = Y + 1
	if dT < base.I64_extend_i32_s(W) {
		cM = bn
		cN = W
		Y = dT
		aN = aO
		goto bC
	}
	if bn == 0 {
		aq = W
		bV = aO
		goto U
	}
	cP = W
	C = aO
	goto W
bD:
	cO = w + 16
bF:
	bX = *(*int64)(unsafe.Add(a, uint32(cO)))
	if bX < bW {
		goto bG
	}
	if bW < bX {
		goto bH
	}
	dS = aN
bI:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = 0
	W = e9
	aO = dS
	goto bE
bG:
	e4 = *(*int32)(unsafe.Add(a, uint32(w)))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e6 = Fn21091(m, e4, e5, w+8, cO)
	a = m.M
	if e6 != 0 {
		goto bJ
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+13)))
	if e8 == 0 {
		goto bF
	}
	goto c
bJ:
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+13)) = uint8(e7)
	goto c
bH:
	dS = bX - Y
	goto bI
X:
	cQ = bg & 255
	goto Y
Z:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cR = fa + 15
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bo) < uint32(cR) {
		goto bK
	}
bL:
	cV = c + 24
	bY = *(*int64)(unsafe.Add(a, uint32(cV)))
	if bY <= C {
		goto bM
	}
bN:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = fs
	goto aa
bK:
	if bo != 0 {
		goto bO
	}
	cS = 64
bP:
	Z = base.I64_extend_i32_s(cS)
bQ:
	if uint64(Z) < uint64(base.I64_extend_i32_u(cR)) {
		Z = Z << 1
		goto bQ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	cT = 7
	fc = Fn19861(m)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 0 {
		G = cT
		goto e
	}
	cU = Fn19865(m, fb, Z)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if cU == 0 {
		G = cT
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(Z)
	goto bL
bO:
	cS = bo
	goto bP
bM:
	dU = 9223372032559808512
	dV = C & dU
	if dV == bY&dU {
		goto bR
	}
	bp = 1
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cW + bp
	fg = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(cW+fg))) = uint8(bp)
	fh = *(*int32)(unsafe.Add(a, uint32(h)))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = fh + fi
	aa = C >> 32
	if uint64(aa) <= 127 {
		goto bS
	}
	if uint64(aa) <= 16383 {
		goto bT
	}
	fl = Fn20280(m, ar, aa)
	a = m.M
	bq = fl
C:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = fm + bq
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cY
	cZ = cY
	dW = dV
bU:
	fn = *(*int32)(unsafe.Add(a, uint32(h)))
	as = fn + cZ
	ab = C - dW + 2
	if uint64(ab) <= 127 {
		goto bV
	}
	if uint64(ab) <= 16383 {
		goto bW
	}
	fq = Fn20280(m, as, ab)
	a = m.M
	br = fq
D:
	*(*int64)(unsafe.Add(a, uint32(cV))) = C
	fr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fr + br
	goto bN
bR:
	ff = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = ff
	dW = bY
	goto bU
bS:
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aa)
	bq = bp
	goto C
bT:
	cX = base.I32_wrap_i64(aa)
	fj = cX & 127
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(fj)
	fk = int32(uint32(cX)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(fk)
	bq = 2
	goto C
bV:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ab)
	br = 1
	goto D
bW:
	c0 = base.I32_wrap_i64(ab)
	fo = c0 & 127
	*(*uint8)(unsafe.Add(a, uint32(as)+1)) = uint8(fo)
	fp = int32(uint32(c0)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(fp)
	br = 2
	goto D
ac:
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(t+13))) = uint8(fw)
	goto c
bs:
	at = k
	c5 = 0
	bt = c4
bX:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(at+12))))
	if fz == 0 {
		au = bt
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if bu == 0 {
		au = bt
		goto E
	}
	fA = *(*int32)(unsafe.Add(a, _consts[50]))
	if fA != 0 {
		goto bY
	}
bZ:
	fI = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fI].(func(*base.Module, int32))(m, bu)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = fK
E:
	c6 = c5 + 1
	if c6 < au {
		at = at + 24
		c5 = c6
		bt = au
		goto bX
	}
	goto bt
bY:
	fB = *(*int32)(unsafe.Add(a, _consts[52]))
	fC = m.T0[fB].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = 25702016
	fF = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fF - fC
	fG = 25702052
	fH = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fH - 1
	goto bZ
bu:
	fL = *(*int32)(unsafe.Add(a, _consts[50]))
	if fL != 0 {
		goto b0
	}
b1:
	fT = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fT].(func(*base.Module, int32))(m, k)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto bv
b0:
	fM = *(*int32)(unsafe.Add(a, _consts[52]))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = 25702016
	fQ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fQ - fN
	fR = 25702052
	fS = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fS - 1
	goto b1
bl:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c9 = fW
	da = 0
	goto bp
bm:
	c8 = bv
	goto bn
bq:
	base.MemoryCopy(m, c9+da, fV, H)
	goto br
ah:
	z = n
	A = 1
	v = o
	B = f
	goto b
ai:
	if o != 0 {
		z = n
		A = ax
		v = o
		B = f
		goto b
	}
	ay = p * 48
	f4 = Fn19861(m)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		goto b2
	}
b3:
	if ay != 0 {
		z = n
		A = ax
		v = 7
		B = f
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = 0
	by = f7
	goto p
b4:
	if ay != 0 {
		goto b5
	}
b6:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = bx
	by = f8
	goto p
b2:
	bx = Fn19863(m, base.I64_extend_i32_u(ay))
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if bx != 0 {
		goto b4
	}
	goto b3
b5:
	base.MemoryFill(m, bx, int32(0), ay)
	goto b6
aj:
	q = e
	bz = bf
	dc = 0
b7:
	az = *(*int32)(unsafe.Add(a, uint32(bz)))
	dd = *(*int32)(unsafe.Add(a, uint32(az)+4))
	de = *(*int32)(unsafe.Add(a, uint32(az)+8))
	I = q + 24
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = bZ
	df = q + 16
	*(*int64)(unsafe.Add(a, uint32(df))) = bZ
	bA = q + 8
	*(*int64)(unsafe.Add(a, uint32(bA))) = bZ
	dg = q + 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = de
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	f9 = Fn21091(m, dd, de, bA, I)
	a = m.M
	if f9 == 0 {
		goto b8
	}
	dX = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(I))) = dX
	dY = dX
b9:
	*(*int64)(unsafe.Add(a, uint32(df))) = dY
	ga = *(*int32)(unsafe.Add(a, uint32(q)))
	gb = *(*int32)(unsafe.Add(a, uint32(dg)))
	gc = Fn21091(m, ga, gb, bA, I)
	a = m.M
	if gc != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q+40))) = az + 4
	dh = dc + 1
	gd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dh < gd {
		q = q + 48
		bz = bz + 4
		dc = dh
		goto b7
	}
	goto q
b8:
	g1 = *(*int64)(unsafe.Add(a, uint32(I)))
	dY = g1
	goto b9
ca:
	*(*int64)(unsafe.Add(a, uint32(I))) = 4611686018427387904
	goto cb
r:
	g8 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	bM = 0
	b5 = g8
	goto s
am:
	dk = u + 24
	aP = b0
cc:
	if aP < d0 {
		goto cd
	}
	if P < aP {
		goto ce
	}
	d2 = P
cf:
	gj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	J = gj
	bC = 0
	b1 = d2
	goto an
cd:
	g5 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = g5
	gg = *(*int32)(unsafe.Add(a, uint32(u)))
	gh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gi = Fn21091(m, gg, gh, u+8, dk)
	a = m.M
	if gi != 0 {
		goto cg
	}
ch:
	d1 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if d1 != 4611686018427387904 {
		aP = d1
		goto cc
	}
	goto aW
cg:
	*(*int64)(unsafe.Add(a, uint32(dk))) = 4611686018427387904
	goto ch
ce:
	d2 = aP
	goto cf
ap:
	g6 = *(*int64)(unsafe.Add(a, uint32(x)))
	if Q == g6 {
		y = dm
		goto at
	}
	goto aq
ar:
	d3 = 9223372032559808512
	d4 = Q & d3
	if d4 == b2&d3 {
		goto ci
	}
	bD = 1
	do = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = do + bD
	gm = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(do+gm))) = uint8(bD)
	gn = *(*int32)(unsafe.Add(a, uint32(i)))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = gn + gp
	ad = Q >> 32
	if uint64(ad) <= 127 {
		goto cj
	}
	if uint64(ad) <= 16383 {
		goto ck
	}
	gs = Fn20280(m, aB, ad)
	a = m.M
	bE = gs
F:
	gt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dq = gt + bE
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dq
	dr = dq
	d5 = d4
cl:
	gu = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = gu + dr
	ae = Q - d5 + 2
	if uint64(ae) <= 127 {
		goto cm
	}
	if uint64(ae) <= 16383 {
		goto cn
	}
	gx = Fn20280(m, aC, ae)
	a = m.M
	bF = gx
G:
	*(*int64)(unsafe.Add(a, uint32(x))) = Q
	gy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gy + bF
	goto as
ci:
	gl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = gl
	d5 = b2
	goto cl
cj:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(ad)
	bE = bD
	goto F
ck:
	dp = base.I32_wrap_i64(ad)
	gq = dp & 127
	*(*uint8)(unsafe.Add(a, uint32(aB)+1)) = uint8(gq)
	gr = int32(uint32(dp)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(gr)
	bE = 2
	goto F
cm:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(ae)
	bF = 1
	goto G
cn:
	ds = base.I32_wrap_i64(ae)
	gv = ds & 127
	*(*uint8)(unsafe.Add(a, uint32(aC)+1)) = uint8(gv)
	gw = int32(uint32(ds)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(gw)
	bF = 2
	goto G
au:
	bM = 0
	b5 = b3
	goto s
av:
	bH = dv
	dA = 0
	d6 = b3
	goto aO
ax:
	ag = aT
	goto ay
az:
	ah = aS
	goto aA
aB:
	ai = aR
	goto aC
aD:
	b4 = aQ
	goto aE
aF:
	dx = K
	goto aG
aH:
	dy = K + 1
	goto aI
aJ:
	dz = K + 2
	goto aK
aL:
	aD = K + 3
	goto aM
aQ:
	d7 = aU
	goto aR
aS:
	bK = bI
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(dF))) = 4611686018427387904
	goto aV
aX:
	gK = *(*int32)(unsafe.Add(a, _consts[50]))
	if gK != 0 {
		goto co
	}
cp:
	gS = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[gS].(func(*base.Module, int32))(m, e)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto aY
co:
	gL = *(*int32)(unsafe.Add(a, _consts[52]))
	gM = m.T0[gL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = 25702016
	gP = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = gP - gM
	gQ = 25702052
	gR = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = gR - 1
	goto cp
}
func Fn21265(m *base.Module, l0 int32) int32 {
	a := m.M
	var c7, c, c8, c9, da, db, q, dc, dd, aa, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, r, ab, aO, do, dp, dq, dr, ds, dt, du, f, ac int32
	var dv, aP, dw, ad, dx, dy, dz, dA, dB, aQ, aR, dC, aS, dD, aT, dE int32
	var aU, aV, dF, g, ae, dG, aW, dH, af, dI, dJ, dK, dL, dM, d, dN int32
	var aX, dO, aY, dP, t, dQ, dR, aZ, a0, a1, dS, dT, a2, dU, dV, dW int32
	var a3, a4, dX, a5, a6, a7, a8, dY, dZ, d0, d1, d2, a9, ba, bb, d3 int32
	var ag, d4, G, bc, bd, be, d5, d6, d7, d8, d9, ea, bf, eb, bg, bh int32
	var bi, ah, bj, ec, bk, ed, bl, ee, bm, ef, eg, eh, ai, bn, ei, bo int32
	var ej, ek, bp, el, bq, br, em, aj, en, bs, eo, ep, eq, b, H, u int32
	var er, bt, i, bu, ak, al, es, et, bv, I, eu, ev, ew, J, ex, ey int32
	var am, bw, v, K, L, ez, bx, eA, by, eB, eC, N, an, bz, bA, eD int32
	var w, eE, eF, bB, ao, eG, ap, eH, bC, bD, eI, aq, ar, bE, eJ, O int32
	var bF, eK, eL, A, eM, s, as, bG, at, B, h, P, bH, bI, bJ, j int32
	var au, bK, av, bL, bM, C, bN, Q, bO, aw, bP, bQ, ax, R, bR, bS int32
	var bT, bU, bV, bW, eN, bX, k, bY, l, S, ay, n, o, az, bZ, aA int32
	var b0, b1, D, b2, T, b3, aB, b4, b5, aC, U, b6, b7, b8, b9, ca int32
	var cb, eO, cc, p, cd, eP, eQ, ce, eR, aD, eS, cf, cg, x, ch, E int32
	var ci, eT, eU, aE, eV, aF, cj, V, ck, eW, eX, cl, eY, cm, eZ, cn int32
	var e0, e1, y, e2, aG, co, e3, W, e4, e5, e6, cp, cq, e7, cr, cs int32
	var ct, aH, cu, cv, e8, aI, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, aJ, cw, cx, aK, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, cy int32
	var cz, fu, fv, fw, cA, cB, fx, cC, cD, cE, fy, fz, fA, fB, fC, cF int32
	var cG, fD, cH, fE, cI, cJ, fF, cK, fG, cL, fH, fI, cM, fJ, cN, fK int32
	var F, cO, cP, cQ, X, z, cR, cS, fL, fM, fN, fO, aL, aM, cT, cU int32
	var aN, cV, cW, fP, cX, cY, cZ, fQ, e int32
	var Y, fR, fS, c0, fT, c1, Z, fU, fV, c2, fW, fX, fY, c3, fZ, f0 int64
	var f1, c4, f2, f3, c5, f4, f5, f6, f7, f8, c6, f9 int64
	_, _, _, _, _, _, _, _ = di, dk, er, eQ, fd, ff, fo, fq
	c7 = m.G0
	c = c7 - 80
	m.G0 = c
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(da+db<<4)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	if aa != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = 0
	r = l0 + 1316
	ab = l0 + 16
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	if aO < 0 {
		goto s
	}
	d = ab + aO*40
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dN == 0 {
		goto t
	}
u:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aX < dO {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bh == 0 {
		goto j
	}
	bi = bh
w:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ah <= bj {
		goto x
	}
j:
	Fn21267(m, d)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	*(*int32)(unsafe.Add(a, uint32(l0)+1296)) = bk - 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ed == 0 {
		goto g
	}
	if 0 < bk {
		goto g
	}
	e = 0
b:
	m.G0 = c + 80
	return e
q:
	de = *(*int32)(unsafe.Add(a, _consts[50]))
	if de != 0 {
		goto y
	}
z:
	dm = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[dm].(func(*base.Module, int32))(m, aa)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto r
y:
	df = *(*int32)(unsafe.Add(a, _consts[52]))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	dh = m.ExcPending
	if dh == 0 {
		di = 25702016
		dj = *(*int32)(unsafe.Add(a, _consts[53]))
		*(*int32)(unsafe.Add(a, _consts[53])) = dj - dg
		dk = 25702052
		dl = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, _consts[54])) = dl - 1
		goto z
	}
a:
	return 0
k:
	if aj != 0 {
		e = aj
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	bs = 0
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = Fn19927(m, eo, bs)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1304)) = ep
	b = ab + en*40
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1300)) = H
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	er = base.B2i32(H == 1)
	if H == 1 {
		goto A
	}
	bt = 0
B:
	i = u + bt
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bu)
	switch bu - 2 {
	case 0, 3:
		goto C
	default:
	case 8, 11:
		ak = 8
		al = bs
		goto l
	}
e:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cs == cr {
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < ct {
		goto D
	}
	aK = cs
E:
	fk = *(*int32)(unsafe.Add(a, _consts[50]))
	if fk != 0 {
		goto F
	}
G:
	fs = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fs].(func(*base.Module, int32))(m, aK)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
m:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cy
h:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(fv+fw<<4)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE != 0 {
		goto H
	}
	cF = cB
	cG = cC
I:
	f2 = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	f3 = int64(*(*int32)(unsafe.Add(a, uint32(cF)+36)))
	c5 = f2 + f3
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = c5
	*(*int64)(unsafe.Add(a, uint32(l0)+1344)) = c5 * base.I64_extend_i32_u(cG-1)
J:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	cH = (fD - 2) & 255
	if uint32(cH) <= 11 {
		goto K
	}
	cI = 8903299
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+1312)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+1320))
	*(*int32)(unsafe.Add(a, uint32(l0)+1320)) = cJ + fF
	f7 = *(*int64)(unsafe.Add(a, uint32(l0)+1328))
	f8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1328)) = f7 + f8
	cK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+1324))
	if fG < cK {
		goto M
	}
N:
	cL = 0
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if fH == cL {
		goto O
	}
	F = cJ
	cO = cL
P:
	if F <= 0 {
		goto Q
	}
	cP = F & 3
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = 0
	if 4 <= uint32(F) {
		goto R
	}
	cT = X
	cU = X
S:
	aN = cQ + cU*24
	cV = cT
	cW = cP
T:
	fP = *(*int32)(unsafe.Add(a, uint32(aN)))
	cX = fP + cV
	cY = cW - 1
	if cY != 0 {
		aN = aN + 24
		cV = cX
		cW = cY
		goto T
	}
	cZ = cX
U:
	c6 = base.I64_extend_i32_s(cZ)
V:
	f9 = *(*int64)(unsafe.Add(a, uint32(l0)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = c6 + f9
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if fQ != 0 {
		goto g
	}
	e = cO
	goto b
s:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = Y
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dp = Fn19905(m, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 100 {
		goto W
	}
	dF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dF)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	fT = *(*int64)(unsafe.Add(a, uint32(g)+136))
	if 0 < fT {
		goto Y
	}
Z:
	aW = Fn19915(m, g)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = af
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+151)) = uint8(dI)
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = c1
	dJ = 65282
	*(*uint16)(unsafe.Add(a, uint32(g)+148)) = uint16(dJ)
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = c1
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = af
	if aW == af {
		goto aa
	}
ab:
	dL = Fn19916(m, ae, aW)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	e = dL
	goto b
W:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = Fn19906(m, dr, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(dd)+28))
	if dt == 0 {
		goto ac
	}
	aQ = base.I32_wrap_i64(fR)
	aR = Fn21266(m, q, aQ, ab)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aQ
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dD == aS {
		goto ad
	}
	aV = aR
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+1316)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1296)) = 0
	aj = aV
	goto k
ac:
	du = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(du)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto af
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	fS = *(*int64)(unsafe.Add(a, uint32(f)+136))
	if 0 < fS {
		goto ag
	}
ah:
	aP = Fn19915(m, f)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ad
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+151)) = uint8(dx)
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = c0
	dy = 65282
	*(*uint16)(unsafe.Add(a, uint32(f)+148)) = uint16(dy)
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = c0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ad
	if aP == ad {
		goto ai
	}
aj:
	dA = Fn19916(m, ac, aP)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	e = dA
	goto b
af:
	e = 0
	goto b
ag:
	Fn19914(m, ac, f)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto ah
ai:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if dz == 0 {
		e = 0
		goto b
	}
	goto aj
ad:
	aT = Fn19881(m, 9215187, 0)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aT
	if aT != 0 {
		goto ak
	}
	aU = 7
al:
	aV = aU
	goto ae
ak:
	aU = aR
	goto al
X:
	e = 0
	goto b
Y:
	Fn19914(m, ae, g)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto Z
aa:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if dK == 0 {
		e = 0
		goto b
	}
	goto ab
t:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 0
	goto u
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	*(*int32)(unsafe.Add(a, uint32(l0)+1296)) = bl + 1
	if 31 <= bl {
		goto am
	}
	if ah != bj {
		goto an
	}
	ai = bi
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ai
	bn = Fn21266(m, q, ai, d+40)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bo
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
	*(*int32)(unsafe.Add(a, uint32(l0)+1316)) = ej + 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ek == bo {
		goto ap
	}
	br = bn
aq:
	em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = em + 1
	aj = br
	goto k
v:
	aY = aX
ar:
	dP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = dP + aY*24
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(t)+20))
	aZ = dQ
	a0 = dR
as:
	if a0 < aZ {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bb != 0 {
		bi = bb
		goto w
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag < d4 {
		aY = ag
		goto ar
	}
	goto j
au:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = Fn19927(m, d6, 0)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1304)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0)+1312)) = 8424416
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+G<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1300)) = ea
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_rotl(f0, int64(32))
	bf = Fn19881(m, 8421488, c+16)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = bf
	if bf != 0 {
		goto av
	}
	bg = 7
aw:
	e = bg
	goto b
n:
	c3 = *(*int64)(unsafe.Add(a, uint32(l0)+1336))
	G = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if G < bc-1 {
		goto ax
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = c3 + base.I64_extend_i32_s(bd)
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0)+1328)) = fZ + base.I64_extend_i32_s(a5-bd-4)
ay:
	be = G + 1
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = be
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if d5 != 0 {
		aZ = bc
		a0 = be
		goto as
	}
	goto au
az:
	fW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+1344)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	fY = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = fX + fY
	goto n
at:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
	*(*int32)(unsafe.Add(a, uint32(l0)+1316)) = dT + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(dV+dW<<4)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(dX)+64))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		goto aA
	}
	a9 = a4
	ba = a6
aB:
	fU = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	fV = int64(*(*int32)(unsafe.Add(a, uint32(a9)+36)))
	c2 = fU + fV
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0)+1344)) = c2 * base.I64_extend_i32_u(ba-1)
	goto n
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(a8)+40))
	dZ = m.T0[dY].(func(*base.Module, int32, int32, int32) int32)(m, a7, 230440, c - -64)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto az
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	d2 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	a9 = d2
	ba = d1
	goto aB
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = c3 + base.I64_extend_i32_s(a5-4)
	goto ay
av:
	bg = 0
	goto aw
am:
	Fn21263(m, l0)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 232435
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8645452
	bm = 11
	Fn19851(m, bm, 9005116, c+32)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	e = bm
	goto b
an:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+ah*24)+4))
	ai = eh
	goto ao
ap:
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = base.I64_rotl(f1, int64(32))
	bp = Fn19881(m, 9212220, c+48)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bp
	if bp != 0 {
		goto aC
	}
	bq = 7
aD:
	br = bq
	goto aq
aC:
	bq = bn
	goto aD
A:
	bt = 100
	goto B
l:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bv = 8
	I = es | et<<(uint(bv)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if H == 1 {
		goto aE
	}
	J = ak
aF:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(am)+36))
	v = ex | ey<<8
	K = eu + (ev | ew<<(uint(bv)%32) - (J + I<<1))
o:
	if v != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	if al != 0 {
		goto aH
	}
	bA = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	if I == 0 {
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = eD
	w = *(*int32)(unsafe.Add(a, uint32(am)+40))
	eE = Fn19861(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE != 0 {
		goto aJ
	}
	bB = 24
	ao = Fn19863(m, base.I64_extend_i32_u(I*bB+bB))
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = 7
	if ao == 0 {
		e = ap
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bC = 24
	bD = eH*bC + bC
	if bD != 0 {
		goto aK
	}
aL:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eI <= 0 {
		goto h
	}
	aq = 5
	ar = w - 4
	bE = w - 12
	eJ = base.I32_div_s(bE<<6, int32(255))
	O = 0
aM:
	bF = u + J + O<<1
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	A = eK<<8 | eL
	if uint32(A) < uint32(J) {
		goto e
	}
	if bw <= A {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = eM + O*24
	if al != 0 {
		goto aN
	}
	at = A
aO:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B == 5 {
		goto f
	}
	h = at + u
	P = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= P {
		goto aP
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	bI = bH & 255
	if 0 <= bH {
		goto aQ
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= bJ {
		goto aR
	}
	j = c - -64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bK = base.I32_extend8_s(au)
	if 0 <= bK {
		goto aS
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if 0 <= av {
		goto aT
	}
	bL = av & 255
	bM = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	C = (bM&127 | au<<14) & 2080895
	if 0 <= bM {
		goto aU
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	Q = (bN&127 | bL<<14) & 2080895
	if 0 <= bN {
		goto aV
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	aw = bO | C<<14
	bP = base.I32_extend8_s(bO)
	if 0 <= bP {
		goto aW
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	ax = bQ&255 | Q<<14
	R = Q | C<<7
	if 0 <= bQ {
		goto aX
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	bS = bR&255 | aw<<14
	if 0 <= bR {
		goto aY
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	bV = bU&255 | ax<<14
	bW = bS & 2080895
	if 0 <= bU {
		goto aZ
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bX = 15
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bV<<8&532709120|(eN|bW<<(uint(bX)%32))) | base.I64_extend_i32_u(int32(uint32(bP)>>3)&bX|R<<4)<<32
	k = 9
c:
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if 4294967296 <= uint64(c4) {
		goto a0
	}
	bY = base.I32_wrap_i64(c4)
a1:
	l = bY
	S = k
i:
	ay = at + S
	if B == 13 {
		goto a2
	}
	cd = ay
a3:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(eP) < uint32(l) {
		goto a4
	}
a5:
	eQ = base.B2i32(B == 13)
	if B == 13 {
		goto a6
	}
	ce = bE << (uint(aq) % 32)
a7:
	eR = base.I32_div_s(ce, int32(255))
	aD = eR - 23
	eS = base.I32_rem_s(l-aD, ar)
	cf = aD + eS
	if B == 13 {
		goto a8
	}
	cg = eJ - 23
a9:
	if cg < cf {
		goto ba
	}
	x = cf
bb:
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	if uint32(l) <= uint32(x) {
		goto f
	}
	ch = l - x
	E = base.I32_div_u_s(w-aq+ch, ar)
	if l < 0 {
		goto e
	}
	ci = x + cd
	if w < ci+4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ch - (E-1)*ar
	eT = Fn19861(m)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto bc
	}
	aE = Fn19863(m, base.I64_extend_i32_u(E<<2))
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aE
	if aE == 0 {
		e = ap
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ci+u)))
	cj = 8
	*(*int32)(unsafe.Add(a, uint32(aE))) = int32(uint32((aF^base.I32_rotr(aF, int32(16)))&-16711936)>>(uint(cj)%32)) ^ base.I32_rotr(aF, cj)
	if E < 2 {
		goto f
	}
	V = 4
	ck = 1
bd:
	eW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(eW+V-4)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cl
	eY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cm)+220))
	cn = m.T0[eZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, cm, eX, c - -64, cl)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if cn == 0 {
		goto be
	}
	e = cn
	goto b
C:
	ak = 12
	al = 1
	goto l
aE:
	J = ak + 100
	goto aF
aG:
	if bw <= v {
		goto e
	}
	L = v + u
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	bx = 8
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	by = ez<<(uint(bx)%32) | eA + K
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = eB | eC<<(uint(bx)%32)
	if uint32(v+4) <= uint32(N) {
		v = N
		K = by
		goto o
	}
	if N == 0 {
		v = N
		K = by
		goto o
	}
	goto e
aH:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = 8
	bA = int32(uint32((an^base.I32_rotr(an, int32(16)))&-16711936)>>(uint(bz)%32)) ^ base.I32_rotr(an, bz)
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	e = 7
	goto b
aK:
	base.MemoryFill(m, ao, int32(0), bD)
	goto aL
aN:
	as = *(*int32)(unsafe.Add(a, uint32(A+u)))
	bG = 8
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = int32(uint32((as^base.I32_rotr(as, int32(16)))&-16711936)>>(uint(bG)%32)) ^ base.I32_rotr(as, bG)
	at = A + 4
	goto aO
f:
	cq = O + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cq < e7 {
		O = cq
		goto aM
	}
	goto h
aP:
	l = P
	S = 1
	goto i
aQ:
	l = P&127<<7 | bI
	S = 2
	goto i
aR:
	l = bI<<7&16256 | P&127<<14 | bJ
	S = 3
	goto i
aS:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(au)
	k = 1
	goto c
aT:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(av)&255 | base.I64_extend_i32_u(bK)&127<<7
	k = 2
	goto c
aU:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(C | bL<<7&16256)
	k = 3
	goto c
aV:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(Q | C<<7)
	k = 4
	goto c
aW:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(aw|Q<<7) | base.I64_extend_i32_u(int32(uint32(C)>>18))<<32
	k = 5
	goto c
aX:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(ax|aw<<7&266354560) | base.I64_extend_i32_u(int32(uint32(R)>>18))<<32
	k = 6
	goto c
aY:
	bT = 7
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bS&-266354561|ax<<(uint(bT)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(R)>>11))<<32
	k = bT
	goto c
aZ:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bV&-266354561|bW<<7) | base.I64_extend_i32_u(int32(uint32(R)>>4))<<32
	k = 8
	goto c
a0:
	bY = -1
	goto a1
a2:
	n = ay + u
	o = c - -64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bZ = base.I32_extend8_s(az)
	if 0 <= bZ {
		goto bf
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	if 0 <= aA {
		goto bg
	}
	b0 = aA & 255
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	D = (b1&127 | az<<14) & 2080895
	if 0 <= b1 {
		goto bh
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	T = (b2&127 | b0<<14) & 2080895
	if 0 <= b2 {
		goto bi
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	aB = b3 | D<<14
	b4 = base.I32_extend8_s(b3)
	if 0 <= b4 {
		goto bj
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(n)+5)))
	aC = b5&255 | T<<14
	U = T | D<<7
	if 0 <= b5 {
		goto bk
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(n)+6)))
	b7 = b6&255 | aB<<14
	if 0 <= b6 {
		goto bl
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(n)+7)))
	ca = b9&255 | aC<<14
	cb = b7 & 2080895
	if 0 <= b9 {
		goto bm
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	cc = 15
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(ca<<8&532709120|(eO|cb<<(uint(cc)%32))) | base.I64_extend_i32_u(int32(uint32(b4)>>3)&cc|U<<4)<<32
	p = 9
d:
	cd = p + ay
	goto a3
bf:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(az)
	p = 1
	goto d
bg:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aA)&255 | base.I64_extend_i32_u(bZ)&127<<7
	p = 2
	goto d
bh:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(D | b0<<7&16256)
	p = 3
	goto d
bi:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(T | D<<7)
	p = 4
	goto d
bj:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aB|T<<7) | base.I64_extend_i32_u(int32(uint32(D)>>18))<<32
	p = 5
	goto d
bk:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aC|aB<<7&266354560) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	p = 6
	goto d
bl:
	b8 = 7
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(b7&-266354561|aC<<(uint(b8)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(U)>>11))<<32
	p = b8
	goto d
bm:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(ca&-266354561|cb<<7) | base.I64_extend_i32_u(int32(uint32(U)>>4))<<32
	p = 8
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	goto a5
a6:
	ce = w<<(uint(aq)%32) - 384
	goto a7
a8:
	cg = w - 35
	goto a9
ba:
	x = aD
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	e = ap
	goto b
p:
	cp = ck + 1
	if cp < E {
		V = V + 4
		ck = cp
		goto bd
	}
	goto f
bn:
	Fn19910(m, y)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto p
be:
	e1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	e2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(e2)))
	co = 8
	*(*int32)(unsafe.Add(a, uint32(e1+V))) = int32(uint32((aG^base.I32_rotr(aG, int32(16)))&-16711936)>>(uint(co)%32)) ^ base.I32_rotr(aG, co)
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if e3&32 == 0 {
		goto bn
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(W)+144))
	*(*int32)(unsafe.Add(a, uint32(W)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	*(*int32)(unsafe.Add(a, uint32(W)+128)) = e5 - 1
	goto p
D:
	aH = 12
	cu = 0
	cv = ct
bo:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e8+aH)))
	if aI != 0 {
		goto bp
	}
	aJ = cv
bq:
	cw = cu + 1
	if cw < aJ {
		aH = aH + 24
		cu = cw
		cv = aJ
		goto bo
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cx == 0 {
		goto m
	}
	aK = cx
	goto E
bp:
	e9 = *(*int32)(unsafe.Add(a, _consts[50]))
	if e9 != 0 {
		goto br
	}
bs:
	fh = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[fh].(func(*base.Module, int32))(m, aI)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = fj
	goto bq
br:
	fa = *(*int32)(unsafe.Add(a, _consts[52]))
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = 25702016
	fe = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fe - fb
	ff = 25702052
	fg = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fg - 1
	goto bs
F:
	fl = *(*int32)(unsafe.Add(a, _consts[52]))
	fm = m.T0[fl].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = 25702016
	fp = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = fp - fm
	fq = 25702052
	fr = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = fr - 1
	goto G
bt:
	f4 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+1344)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	f6 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = f5 + f6
	goto J
H:
	fy = *(*int32)(unsafe.Add(a, uint32(cE)+40))
	fz = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, cD, 230440, c - -64)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz == 0 {
		goto bt
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+1300))
	cF = fB
	cG = fC
	goto I
K:
	fE = *(*int32)(unsafe.Add(a, uint32(cH<<2)+uint32(_consts[56])))
	cI = fE
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1324)) = cK
	goto N
O:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	cM = Fn19881(m, 8580213, c)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = cM
	if cM != 0 {
		goto bu
	}
	cN = 7
bv:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = fK
	cO = cN
	goto P
bu:
	cN = 0
	goto bv
Q:
	c6 = 0
	goto V
R:
	z = cQ
	cR = X
	cS = X
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(z+72)))
	fM = *(*int32)(unsafe.Add(a, uint32(z+48)))
	fN = *(*int32)(unsafe.Add(a, uint32(z+24)))
	fO = *(*int32)(unsafe.Add(a, uint32(z)))
	aL = fL + (fM + (fN + (fO + cR)))
	aM = cS + 4
	if F&2147483644 != aM {
		z = z + 96
		cR = aL
		cS = aM
		goto bw
	}
	if cP == 0 {
		cZ = aL
		goto U
	}
	cT = aL
	cU = aM
	goto S
}
func Fn22555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, eZ, b, j, cD, e0, e1, a1, e2, e3, e4, e5, e6, e7, a2, cE int32
	var cF, e8, e9, fa, y, ak, al, fb, fc, K, c, cG, cH, fd, fe, ff int32
	var a3, q, am, an, ao, fg, L, N, k, ap, cI, cJ, cK, aq, cL, a4 int32
	var cM, fh, a5, cN, O, a6, a7, cO, cP, a8, l, g, z, p, cQ, cR int32
	var A, a9, cS, ba, cT, fi, bb, cU, cV, fj, bc, bd, cW, be, bf, bg int32
	var cX, fk, fl, fm, P, Q, cY, cZ, c0, ar, c1, bh, c2, fn, c3, R int32
	var bi, bj, bk, c4, c5, bl, S, as, at, au, bm, c6, c7, c8, c9, av int32
	var aw, ax, ay, bn, fo, fp, da, fq, db, fr, bo, r, az, aA, dc, dd int32
	var de, df, aB, dg, bp, dh, fs, bq, di, T, br, bs, dj, dk, bt, h int32
	var e, B, n, dl, dm, C, bu, dn, bv, do, ft, bw, dp, dq, fu, bx int32
	var by, dr, bz, bA, bB, ds, fv, fw, fx, D, bC, dt, aC, du, dv, dw int32
	var aD, dx, bD, dy, fy, dz, U, bE, bF, bG, dA, dB, bH, dC, dD, dE int32
	var dF, V, W, X, Y, dG, bI, s, aE, aF, bJ, dH, dI, dJ, aG, dK int32
	var bK, dL, fz, bL, dM, Z, bM, bN, dN, dO, bO, i, f, E, o, dP int32
	var dQ, F, bP, dR, bQ, dS, fA, bR, dT, dU, fB, bS, bT, dV, bU, bV int32
	var bW, dW, fC, fD, fE, G, bX, dX, aH, dY, dZ, d0, d1, aI, d2, bY int32
	var d3, fF, d4, aa, bZ, b0, b1, d5, d6, b2, ab, aJ, aK, aL, fG, b3 int32
	var b4, d7, d8, d9, fH, b5, b6, b7, b8, b9, t, u, v, w, ea, d int32
	var aM, eb, ec, aN, ca, aO, fI, ac, ad, aP, ed, fJ, fK, ee, cb, aQ int32
	var aR, cc, ef, cd, eg, eh, ei, ej, fL, fM, fN, x, aS, ae, fO, fP int32
	var fQ, fR, ek, ce, cf, el, em, en, eo, cg, ch, ep, fS, fT, eq, fU int32
	var er, fV, aT, ci, es, fW, fX, et, cj, aU, aV, ck, eu, cl, ev, ew int32
	var ex, ey, fY, fZ, f0, cm, af, H, ez, aW, f1, f2, f3, f4, eA, eB int32
	var cn, co, eC, aX, cp, cq, f5, f6, eD, cr, aY, aZ, cs, eE, ct, eF int32
	var eG, eH, eI, f7, f8, f9, cu, ag, I, eJ, J, ga, gb, gc, gd, eK int32
	var cv, eL, ge, cw, cx, eM, eN, eO, gf, cy, cz, cA, ah, ai, eP, gg int32
	var gh, gi, gj, eQ, eR, eS, cB, eT, eU, eV, cC, eW, eX, eY, gk, gl int32
	var a0 int32
	var gm, gn, gp, gq, gr, gs, gt, gu int64
	aj = 0
	eZ = m.G0
	b = eZ - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if cD == aj {
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if e0 != 0 {
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	e3 = base.I32_div_s(e1, int32(8))
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = e2 + e3
	e4 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		a0 = aj
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < e7 {
		goto v
	}
w:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if fa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ak) < uint32(al<<9) {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if fb != 0 {
		goto o
	}
	fc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if fc != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if cD != 0 {
		d = c
		aM = K
		goto g
	}
	gm = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gn
	cG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < al {
		goto x
	}
	eV = cH
	cC = K
	eW = cG
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = K + ak - cC
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eV
	eX = c + 28
	gt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(eX))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = gu
f:
	eY = 1
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if gk == 0 {
		a0 = eY
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = gl - 1
	a0 = eY
e:
	m.G0 = b + 48
	return a0
a:
	return 0
v:
	a2 = j + 28
	cE = 0
z:
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	cF = cE + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if cF < e8 {
		a2 = a2 + 4
		cE = cF
		goto z
	}
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	gp = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gq
	eb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 0 < al {
		goto A
	}
	eQ = eb
	eR = ec
	eS = aM
	cB = y
	eT = ak
B:
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(cB))) = eS
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eQ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eR
	eU = d + 28
	gr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(eU))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(eU)+8)) = gs
	goto f
x:
	a3 = cH
	q = K
	am = cG
	an = aj
	ao = aj
C:
	if l1 != 0 {
		goto D
	}
	L = 0
E:
	N = ao << 2
	k = *(*int32)(unsafe.Add(a, uint32(c+120+N)))
	ap = *(*int32)(unsafe.Add(a, uint32(N+(c+80))))
	if 16 < am {
		goto F
	}
	cI = a3 << 8
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cK = cI | cJ
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cJ != 255 {
		goto G
	}
	if aq == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aq
	cL = cI
	a4 = q
	cM = aq
I:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = fh
	cN = cL
	O = a4
	a6 = cM
J:
	a7 = am + 16
	cO = cN << 8
	cP = cO | a5
	if a5 != 255 {
		goto K
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if a8 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = a8
	l = cO
	g = O
	z = a7
	p = a8
h:
	cQ = 8
	cR = *(*int32)(unsafe.Add(a, uint32(ap+int32(uint32(l)>>(uint(z-cQ)%32))&255<<2)+148))
	A = cR >> (uint(cQ) % 32)
	a9 = z - A
	if A < 9 {
		goto M
	}
	cS = -1
	ba = int32(int64(cS<<(uint(A)%32))^int64(cS)) & int32(uint32(l)>>(uint(a9)%32))
	cT = ap + A<<2
	fi = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fi < ba {
		goto N
	}
	bf = A
	bg = a9
	cX = ba
O:
	if 16 < bf {
		av = l
		aw = g
		ax = bg
		ay = p
		bn = 0
		goto p
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ap)+144))
	fl = *(*int32)(unsafe.Add(a, uint32(ap+bf<<2)+72))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fk+(fl+cX)&255)+17)))
	P = bg
	Q = fm
P:
	if Q == 0 {
		av = l
		aw = g
		ax = P
		ay = p
		bn = 0
		goto p
	}
	if 16 < P {
		S = l
		as = g
		at = P
		au = p
		goto i
	}
	cY = l << 8
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c0 = cY | cZ
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cZ != 255 {
		goto Q
	}
	if ar == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ar
	c1 = cY
	bh = g
	c2 = ar
S:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	c3 = c1
	R = bh
	bi = fn
	bj = c2
T:
	bk = P + 16
	c4 = c3 << 8
	c5 = c4 | bi
	if bi != 255 {
		goto U
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if bl == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = bl
	S = c4
	as = R
	at = bk
	au = bl
i:
	bm = -1
	c6 = bm << (uint(Q) % 32)
	c7 = at - Q
	c8 = int32(int64(c6)^int64(bm)) & int32(uint32(S)>>(uint(c7)%32))
	c9 = 1
	av = S
	aw = as
	ax = c7
	ay = au
	bn = int32(int64(c8)+int64(bm<<(uint(Q-c9)%32)))>>31&int32(int64(c6)+int64(c9)) + c8
p:
	fo = *(*int32)(unsafe.Add(a, uint32(N+(c+160))))
	if fo != 0 {
		goto W
	}
X:
	fr = *(*int32)(unsafe.Add(a, uint32(N+(c+200))))
	if fr == 0 {
		goto q
	}
	if L != 0 {
		goto Y
	}
q:
	bo = av
	r = aw
	az = ax
	aA = ay
	dc = 1
Z:
	if 16 < az {
		goto aa
	}
	dd = bo << 8
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	df = dd | de
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if de != 255 {
		goto ab
	}
	if aB == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aB
	dg = dd
	bp = r
	dh = aB
ad:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = fs
	di = dg
	T = bp
	br = dh
ae:
	bs = az + 16
	dj = di << 8
	dk = dj | bq
	if bq != 255 {
		goto af
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if bt == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = bt
	h = dj
	e = T
	B = bs
	n = bt
j:
	dl = 8
	dm = *(*int32)(unsafe.Add(a, uint32(k+148+int32(uint32(h)>>(uint(B-dl)%32))&255<<2)))
	C = dm >> (uint(dl) % 32)
	bu = B - C
	if C < 9 {
		goto ah
	}
	dn = -1
	bv = int32(int64(dn<<(uint(C)%32))^int64(dn)) & int32(uint32(h)>>(uint(bu)%32))
	do = C << 2
	ft = *(*int32)(unsafe.Add(a, uint32(k+do)))
	if ft < bv {
		goto ai
	}
	bA = C
	bB = bu
	ds = bv
aj:
	if 16 < bA {
		t = h
		u = e
		v = bB
		w = n
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+144))
	fw = *(*int32)(unsafe.Add(a, uint32(k+72+bA<<2)))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fv+(fw+ds)&255)+17)))
	D = bB
	bC = fx
ak:
	dt = int32(uint32(bC) >> 4)
	aC = bC & 15
	if aC != 0 {
		goto al
	}
	if dt != 15 {
		t = h
		u = e
		v = D
		w = n
		goto c
	}
	V = h
	W = e
	X = D
	Y = n
k:
	dG = dt + dc + 1
	if dG < 64 {
		bo = V
		r = W
		az = X
		aA = Y
		dc = dG
		goto Z
	}
	t = V
	u = W
	v = X
	w = Y
c:
	ea = ao + 1
	if ea != al {
		a3 = t
		q = u
		am = v
		an = w
		ao = ea
		goto C
	}
	if w == 0 {
		eV = t
		cC = u
		eW = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = 0
	d = c
	aM = K
	goto g
o:
	fd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if fd != 0 {
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	d = ff
	aM = fe
	goto g
D:
	fg = *(*int32)(unsafe.Add(a, uint32(l1+ao<<2)))
	L = fg
	goto E
F:
	l = a3
	g = q
	z = am
	p = an
	goto h
G:
	a5 = aq
	cN = cK
	O = q + 1
	a6 = an
	goto J
H:
	cL = cK
	a4 = q + 2
	cM = an
	goto I
K:
	l = cP
	g = O + 1
	z = a7
	p = a6
	goto h
L:
	l = cP
	g = O + 2
	z = a7
	p = a6
	goto h
M:
	P = a9
	Q = cR & 255
	goto P
N:
	bb = cT + 4
	cU = ba
	cV = 0 - A
am:
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = 1
	bd = cV - bc
	cW = bd + z
	be = int32(uint32(l)>>(uint(cW)%32))&bc | cU<<(uint(bc)%32)
	if fj < be {
		bb = bb + 4
		cU = be
		cV = bd
		goto am
	}
	bf = 0 - bd
	bg = cW
	cX = be
	goto O
Q:
	c3 = c0
	R = g + 1
	bi = ar
	bj = p
	goto T
R:
	c1 = c0
	bh = g + 2
	c2 = p
	goto S
U:
	S = c5
	as = R + 1
	at = bk
	au = bj
	goto i
V:
	S = c5
	as = R + 2
	at = bk
	au = bj
	goto i
Y:
	bI = av
	s = aw
	aE = ax
	aF = ay
	bJ = 1
an:
	if 16 < aE {
		goto ao
	}
	dH = bI << 8
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dJ = dH | dI
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if dI != 255 {
		goto ap
	}
	if aG == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aG
	dK = dH
	bK = s
	dL = aG
ar:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = fz
	dM = dK
	Z = bK
	bM = dL
as:
	bN = aE + 16
	dN = dM << 8
	dO = dN | bL
	if bL != 255 {
		goto at
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if bO == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = bO
	i = dN
	f = Z
	E = bN
	o = bO
l:
	dP = 8
	dQ = *(*int32)(unsafe.Add(a, uint32(k+148+int32(uint32(i)>>(uint(E-dP)%32))&255<<2)))
	F = dQ >> (uint(dP) % 32)
	bP = E - F
	if F < 9 {
		goto av
	}
	dR = -1
	bQ = int32(int64(dR<<(uint(F)%32))^int64(dR)) & int32(uint32(i)>>(uint(bP)%32))
	dS = F << 2
	fA = *(*int32)(unsafe.Add(a, uint32(k+dS)))
	if fA < bQ {
		goto aw
	}
	bV = F
	bW = bP
	dW = bQ
ax:
	if 16 < bV {
		t = i
		u = f
		v = bW
		w = o
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(k)+144))
	fD = *(*int32)(unsafe.Add(a, uint32(k+72+bV<<2)))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fC+(fD+dW)&255)+17)))
	G = bW
	bX = fE
ay:
	dX = int32(uint32(bX) >> 4)
	aH = bX & 15
	if aH != 0 {
		goto az
	}
	if dX != 15 {
		t = i
		u = f
		v = G
		w = o
		goto c
	}
	b5 = bJ + 15
	b6 = i
	b7 = f
	b8 = G
	b9 = o
aA:
	if b5 < 63 {
		bI = b6
		s = b7
		aE = b8
		aF = b9
		bJ = b5 + 1
		goto an
	}
	t = b6
	u = b7
	v = b8
	w = b9
	goto c
W:
	fp = *(*int32)(unsafe.Add(a, uint32(N+(l0+360))))
	da = b + 24 + fp<<2
	fq = *(*int32)(unsafe.Add(a, uint32(da)))
	db = fq + bn
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if L == 0 {
		goto q
	}
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(db)
	goto X
aa:
	h = bo
	e = r
	B = az
	n = aA
	goto j
ab:
	bq = aB
	di = df
	T = r + 1
	br = aA
	goto ae
ac:
	dg = df
	bp = r + 2
	dh = aA
	goto ad
af:
	h = dk
	e = T + 1
	B = bs
	n = br
	goto j
ag:
	h = dk
	e = T + 2
	B = bs
	n = br
	goto j
ah:
	D = bu
	bC = dm & 255
	goto ak
ai:
	bw = do + (k + 4)
	dp = bv
	dq = 0 - C
aB:
	fu = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = 1
	by = dq - bx
	dr = by + B
	bz = int32(uint32(h)>>(uint(dr)%32))&bx | dp<<(uint(bx)%32)
	if fu < bz {
		bw = bw + 4
		dp = bz
		dq = by
		goto aB
	}
	bA = 0 - by
	bB = dr
	ds = bz
	goto aj
al:
	if D <= 16 {
		goto aC
	}
	dC = h
	dD = e
	dE = D
	dF = n
aD:
	V = dC
	W = dD
	X = dE - aC
	Y = dF
	goto k
aC:
	du = h << 8
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dw = du | dv
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if dv != 255 {
		goto aE
	}
	if aD == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aD
	dx = du
	bD = e
	dy = aD
aG:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	dz = dx
	U = bD
	bE = fy
	bF = dy
aH:
	bG = D + 16
	dA = dz << 8
	dB = dA | bE
	if bE != 255 {
		goto aI
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if bH == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = bH
	dC = dA
	dD = U
	dE = bG
	dF = bH
	goto aD
aE:
	dz = dw
	U = e + 1
	bE = aD
	bF = n
	goto aH
aF:
	dx = dw
	bD = e + 2
	dy = n
	goto aG
aI:
	V = dB
	W = U + 1
	X = bG - aC
	Y = bF
	goto k
aJ:
	V = dB
	W = U + 2
	X = bG - aC
	Y = bF
	goto k
ao:
	i = bI
	f = s
	E = aE
	o = aF
	goto l
ap:
	bL = aG
	dM = dJ
	Z = s + 1
	bM = aF
	goto as
aq:
	dK = dJ
	bK = s + 2
	dL = aF
	goto ar
at:
	i = dO
	f = Z + 1
	E = bN
	o = bM
	goto l
au:
	i = dO
	f = Z + 2
	E = bN
	o = bM
	goto l
av:
	G = bP
	bX = dQ & 255
	goto ay
aw:
	bR = dS + (k + 4)
	dT = bQ
	dU = 0 - F
aK:
	fB = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = 1
	bT = dU - bS
	dV = bT + E
	bU = int32(uint32(i)>>(uint(dV)%32))&bS | dT<<(uint(bS)%32)
	if fB < bU {
		bR = bR + 4
		dT = bU
		dU = bT
		goto aK
	}
	bV = 0 - bT
	bW = dV
	dW = bU
	goto ax
az:
	dY = dX + bJ
	if 16 < G {
		ab = i
		aJ = f
		aK = G
		aL = o
		goto m
	}
	dZ = i << 8
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d1 = dZ | d0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if d0 != 255 {
		goto aL
	}
	if aI == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aI
	d2 = dZ
	bY = f
	d3 = aI
aN:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	d4 = d2
	aa = bY
	bZ = fF
	b0 = d3
aO:
	b1 = G + 16
	d5 = d4 << 8
	d6 = d5 | bZ
	if bZ != 255 {
		goto aP
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if b2 == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = b2
	ab = d5
	aJ = aa
	aK = b1
	aL = b2
m:
	fG = *(*int32)(unsafe.Add(a, uint32(dY<<2)+uint32(_consts[57])))
	b3 = 1
	b4 = -1
	d7 = b4 << (uint(aH) % 32)
	d8 = aK - aH
	d9 = int32(int64(d7)^int64(b4)) & int32(uint32(ab)>>(uint(d8)%32))
	fH = int32(int64(d9)+int64(b4<<(uint(aH-b3)%32)))>>31&int32(int64(d7)|int64(b3)) + d9
	*(*uint16)(unsafe.Add(a, uint32(L+fG<<(uint(b3)%32)))) = uint16(fH)
	b5 = dY
	b6 = ab
	b7 = aJ
	b8 = d8
	b9 = aL
	goto aA
aL:
	d4 = d1
	aa = f + 1
	bZ = aI
	b0 = o
	goto aO
aM:
	d2 = d1
	bY = f + 2
	d3 = o
	goto aN
aP:
	ab = d6
	aJ = aa + 1
	aK = b1
	aL = b0
	goto m
aQ:
	ab = d6
	aJ = aa + 2
	aK = b1
	aL = b0
	goto m
b:
	a0 = 0
	goto e
A:
	aN = eb
	ca = ec
	aO = 0
aR:
	if l1 != 0 {
		goto aS
	}
	ac = 0
aT:
	ad = aO << 2
	aP = *(*int32)(unsafe.Add(a, uint32(d+120+ad)))
	ed = *(*int32)(unsafe.Add(a, uint32(ad+(d+80))))
	if aN <= 7 {
		goto aU
	}
	aQ = aN
	aR = ca
aV:
	cc = 8
	ef = *(*int32)(unsafe.Add(a, uint32(ed+int32(uint32(aR)>>(uint(aQ-cc)%32))&255<<2)+148))
	cd = ef >> (uint(cc) % 32)
	if cc < cd {
		eg = aQ
		eh = aR
		ei = cd
		goto r
	}
	x = ef & 255
	aS = aR
	ae = aQ - cd
aW:
	if x != 0 {
		goto aX
	}
	cg = ae
	ch = aS
	ep = 0
aY:
	fS = *(*int32)(unsafe.Add(a, uint32(ad+(d+160))))
	if fS != 0 {
		goto aZ
	}
a0:
	fV = *(*int32)(unsafe.Add(a, uint32(ad+(d+200))))
	if fV == 0 {
		goto s
	}
	if ac != 0 {
		goto a1
	}
s:
	aT = cg
	ci = ch
	es = 1
a2:
	if aT <= 7 {
		goto a3
	}
	aU = aT
	aV = ci
a4:
	ck = 8
	eu = *(*int32)(unsafe.Add(a, uint32(aP+148+int32(uint32(aV)>>(uint(aU-ck)%32))&255<<2)))
	cl = eu >> (uint(ck) % 32)
	if ck < cl {
		ev = aU
		ew = aV
		ex = cl
		goto t
	}
	cm = eu & 255
	af = aV
	H = aU - cl
a5:
	ez = int32(uint32(cm) >> 4)
	aW = cm & 15
	if aW != 0 {
		goto a6
	}
	if ez != 15 {
		ah = H
		ai = af
		goto n
	}
	cn = H
	co = af
a7:
	eC = ez + es + 1
	if eC < 64 {
		aT = cn
		ci = co
		es = eC
		goto a2
	}
	ah = cn
	ai = co
n:
	eP = aO + 1
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if eP < gg {
		aN = ah
		ca = ai
		aO = eP
		goto aR
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eQ = ah
	eR = ai
	eS = gj
	cB = gh
	eT = gi
	goto B
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(l1+aO<<2)))
	ac = fI
	goto aT
r:
	ej = Fn22554(m, b+24, eh, eg, ed, ei)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if ej < 0 {
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = ej
	aS = fM
	ae = fN
	goto aW
aU:
	fJ = Fn22553(m, b+24, ca, aN, 0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cb < 8 {
		eg = cb
		eh = ee
		ei = 1
		goto r
	}
	aQ = cb
	aR = ee
	goto aV
aX:
	if ae < x {
		goto a8
	}
	ek = ae
	ce = aS
a9:
	cf = -1
	el = cf << (uint(x) % 32)
	em = ek - x
	en = int32(int64(el)^int64(cf)) & int32(uint32(ce)>>(uint(em)%32))
	eo = 1
	cg = em
	ch = ce
	ep = int32(int64(en)+int64(cf<<(uint(x-eo)%32)))>>31&int32(int64(el)+int64(eo)) + en
	goto aY
a8:
	fO = Fn22553(m, b+24, aS, ae, x)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	if fO == 0 {
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ek = fQ
	ce = fR
	goto a9
a1:
	aX = cg
	cp = ch
	cq = 1
ba:
	if aX <= 7 {
		goto bb
	}
	aY = aX
	aZ = cp
bc:
	cs = 8
	eE = *(*int32)(unsafe.Add(a, uint32(aP+148+int32(uint32(aZ)>>(uint(aY-cs)%32))&255<<2)))
	ct = eE >> (uint(cs) % 32)
	if cs < ct {
		eF = aY
		eG = aZ
		eH = ct
		goto u
	}
	cu = eE & 255
	ag = aZ
	I = aY - ct
bd:
	eJ = int32(uint32(cu) >> 4)
	J = cu & 15
	if J != 0 {
		goto be
	}
	if eJ != 15 {
		ah = I
		ai = ag
		goto n
	}
	cy = I
	cz = ag
	cA = cq + 15
bf:
	if cA < 63 {
		aX = cy
		cp = cz
		cq = cA + 1
		goto ba
	}
	ah = cy
	ai = cz
	goto n
aZ:
	fT = *(*int32)(unsafe.Add(a, uint32(ad+(l0+360))))
	eq = b + 8 + fT<<2
	fU = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = fU + ep
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	if ac == 0 {
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(er)
	goto a0
t:
	ey = Fn22554(m, b+24, ew, ev, aP, ex)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if ey < 0 {
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cm = ey
	af = fZ
	H = f0
	goto a5
a3:
	fW = Fn22553(m, b+24, ci, aT, 0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cj < 8 {
		ev = cj
		ew = et
		ex = 1
		goto t
	}
	aU = cj
	aV = et
	goto a4
a6:
	if H < aW {
		goto bg
	}
	eA = H
	eB = af
bh:
	cn = eA - aW
	co = eB
	goto a7
bg:
	f1 = Fn22553(m, b+24, af, H, aW)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 == 0 {
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eA = f3
	eB = f4
	goto bh
u:
	eI = Fn22554(m, b+24, eG, eF, aP, eH)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if eI < 0 {
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cu = eI
	ag = f8
	I = f9
	goto bd
bb:
	f5 = Fn22553(m, b+24, cp, aX, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cr < 8 {
		eF = cr
		eG = eD
		eH = 1
		goto u
	}
	aY = cr
	aZ = eD
	goto bc
be:
	if I < J {
		goto bi
	}
	eK = I
	cv = ag
bj:
	eL = eJ + cq
	ge = *(*int32)(unsafe.Add(a, uint32(eL<<2)+uint32(_consts[57])))
	cw = 1
	cx = -1
	eM = cx << (uint(J) % 32)
	eN = eK - J
	eO = int32(int64(eM)^int64(cx)) & int32(uint32(cv)>>(uint(eN)%32))
	gf = int32(int64(eO)+int64(cx<<(uint(J-cw)%32)))>>31&int32(int64(eM)|int64(cw)) + eO
	*(*uint16)(unsafe.Add(a, uint32(ac+ge<<(uint(cw)%32)))) = uint16(gf)
	cy = eN
	cz = cv
	cA = eL
	goto bf
bi:
	ga = Fn22553(m, b+24, ag, I, J)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eK = gc
	cv = gd
	goto bj
}
func Fn23643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var aj, bp, c, ak, bq, al, br, e, f, bs, bt, am, bu, bv, bw, an int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b int32
	var b2, w, ao, b3, b4, b5, b6, b7, I, ap, b8, J, aq, ar, b9, ca int32
	var as, cb, cc, cd, at, au, K, av, aw, ce, ax, cf, cg, L, ay, ch int32
	var ci, cj, r, ck, g, h, az, cl, cm, cn, aA, co, cp, cq, i, j int32
	var aB, cr, cs, ct, aC, cu, cv, cw, cx, cy, cz, cA, N, aD, cB, cC int32
	var O, cD, cE, cF, cG, cH, cI, P, aE, Q, cJ, R, cK, aF, aG, cL int32
	var cM, x, aH, cN, q, S, y, cO, l, cP, aI, cQ, cR, cS, z, aJ int32
	var cT, cU, n, cV, aK, cW, cX, cY, A, aL, cZ, s, T, U, o, c0 int32
	var aM, c1, c2, c3, B, aN, c4, aO, V, aP, aQ, p, c5, aR, c6, c7 int32
	var c8, C, aS, c9, aT, W, D, X, k, E, da, Y, db, dc, dd, de int32
	var u, Z, aU, df, aV, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, aW, aX, dy, aa, dz, dA, d, dB, aY int32
	var dC, dD, F, aZ, t, ab, ac, G, dE, a0, dF, dG, a1, a2, dH, dI int32
	var dJ, a3, a4, dK, dL, dM, dN, dO, dP, dQ, v, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, a5, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, a6, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, a7, a8, ad, a9, ba, fy, bb, fz, fA, ae int32
	var bc, fB, fC, fD, fE, fF, bd, be, af, bf, bg, fG, bh, fH, fI, ag int32
	var bi, fJ, fK, fL, fM, fN, bj, bk, ah, bl, bm, fO, bn, fP, fQ, ai int32
	var bo, fR, fS, fT int32
	var H, fU, fV, fW, fX, fY, fZ, f0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bB, bD, bF, bH, bJ, bL, bN, bP, bR, bT, bV, bX, bZ, b9, cp, cv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cz, di, dl, dn, dp, dr, dt, dv, dF, dK, dU, dX, dZ, d1, d3, d5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d7, d9, eb, ed, ef, em, eo, eq, es, eu, ew, ey, eA, eC, eE, eG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eI, eK, eM, eO, eQ, eS, eU, eW, eY, e0, e2, e4, e6, e8, fa, fc
	_, _, _, _, _, _ = fe, fg, fi, fk, fm, fo
	aj = 0
	bp = m.G0
	c = bp - 832
	m.G0 = c
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if ak == -1 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[58])))
	al = bq
t:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if br != 0 {
		goto u
	}
	b1 = m.G0
	b = b1 - 2592
	m.G0 = b
	b2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < b2 {
		goto b
	}
	if l6 == 0 {
		goto v
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = H
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2580)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+2544)) = uint8(w)
	ao = 8
	*(*int32)(unsafe.Add(a, uint32(b)+2540)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2536)) = b + 2548
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2516)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+2480)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = b + 2484
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = H
	fU = Fn23616(m, l1, l7)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if fU != 0 {
		goto w
	}
x:
	Fn23611(m, b+1568, l1, l7)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if b6 <= 0 {
		goto y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+1620))
	Fn24872(m, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+1572))
	if 0 < a7 {
		goto z
	}
A:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1584)))
	if fB == 0 {
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	Fn25407(m, fC)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
c:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+2516))
	Fn24872(m, fE)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+2468))
	if 0 < bd {
		goto B
	}
C:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2480)))
	if fJ != 0 {
		goto D
	}
E:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+2580))
	Fn24872(m, fM)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+2532))
	if 0 < bj {
		goto F
	}
G:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2544)))
	if fR == 0 {
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	Fn25407(m, fS)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
b:
	m.G0 = b + 2592
	*(*int32)(unsafe.Add(a, uint32(l6)+780)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+776)) = l4
H:
	m.G0 = c + 832
	return
s:
	al = 9355702
	goto t
u:
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+772)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+708)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+644)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+580)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+516)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+452)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+388)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+324)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+260)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+196)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(e)
	f = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+768)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	Fn23644(m, l0, l1, l2, l3, c - -64, l7)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn23645(m, l0, l1, c - -64, l7)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	am = c + 704
	bu = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < bu {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+780)) = l5
	*(*int32)(unsafe.Add(a, uint32(l6)+776)) = l4
	Fn23646(m, l6, c - -64, 43, l7)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+708)))
	if bw&1 != 0 {
		goto j
	}
	an = Fn26640(m, c, am)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l7)))
	bz = Fn23647(m, an, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+784)) = bz
	bB = Fn26647(m, an)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
j:
	bD = Fn26647(m, c+768)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn26647(m, am)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26647(m, c+640)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn26647(m, c+576)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn26647(m, c+512)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn26647(m, c+448)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn26647(m, c+384)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = Fn26647(m, c+320)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26647(m, c+256)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn26647(m, c+192)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn26647(m, c+128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn26647(m, c - -64)
	a = m.M
	b0 = m.ExcPending
	if b0 == 0 {
		goto H
	}
a:
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
	goto b
w:
	fV = Fn23616(m, l1, l7)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fV
	goto x
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+1572))
	if 0 < b7 {
		goto I
	}
J:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+1620))
	Fn24872(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+1572))
	if 0 < at {
		goto K
	}
L:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1584)))
	if ch != 0 {
		goto M
	}
N:
	r = Fn23651(m, b+2344, l0, 8800989, 8602683)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2276)) = uint16(g)
	h = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+2212)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+2208)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+2148)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+2084)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+2080)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+2020)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+2016)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+1956)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1952)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+1892)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+1828)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1824)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+1764)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1760)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+1700)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1696)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+1636)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+1572)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+1568)) = h
	az = Fn25528(m, b+1532, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cn != 0 {
		goto O
	}
	aA = cm
P:
	Fn23652(m, b+2528, az, l2, aA, b+1568, l7)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn25523(m, az)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+1460)) = uint16(i)
	j = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1396)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1332)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1268)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1264)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1204)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1140)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1136)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1076)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+1012)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+948)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+884)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+820)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = j
	*(*uint16)(unsafe.Add(a, uint32(b)+756)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = j
	aB = Fn25528(m, b+716, l0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)+64))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if ct != 0 {
		goto Q
	}
	aC = cs
R:
	Fn23652(m, b+2464, aB, l2, aC, b+752, l7)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn25523(m, aB)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+656)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = 24307284
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1332)))
	if cy&1 == 0 {
		goto S
	}
	N = b + 580
	aD = 8602683
	*(*int32)(unsafe.Add(a, uint32(N))) = aD
	cB = Fn27955(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cB
	fW = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fW
	Fn23653(m, b+588, b+8, l0, l2, l7)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 24307284
	Fn25954(m, b+512, b+588, O, O, l7)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cE {
		goto T
	}
	Fn23654(m, b+448, b+752, 1, l7)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24307284
	Fn25954(m, b+380, b+448, 0, 1, l7)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < cI {
		goto U
	}
	P = b + 380
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(P)+8)))
	Q = base.I32_extend16_s(aE)
	if aE&17 != 0 {
		R = 0
		goto k
	}
	if Q&2 != 0 {
		R = b + 390
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = cJ
k:
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if Q < 0 {
		goto V
	}
	aF = Q >> 5
W:
	aG = 0
	Fn25959(m, b+316, R, aF, aG, aG)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	x = int32(*(*int16)(unsafe.Add(a, uint32(b)+320)))
	if x < 0 {
		goto X
	}
	aH = x >> 5
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
	if x&17 != 0 {
		q = 0
		goto l
	}
	if x&2 != 0 {
		q = b + 322
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+332))
	q = cN
l:
	S = 0
	y = b + 312
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if cO <= S {
		X = q
		goto m
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(l) <= 55295 {
		goto Z
	}
	if uint32(l) <= 65535 {
		goto aa
	}
	if 1114111 < uint32(l) {
		z = 4756
		goto d
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>10)&4194302)+uint32(_consts[59]))))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&126+cR<<1)+uint32(_consts[60]))))
	z = l&31 + cS<<2
d:
	aJ = 1
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(z<<(uint(aJ)%32))+uint32(_consts[60]))))
	if int32(base.Ui32(int32(28672))>>(uint(cT)%32))&aJ == 0 {
		goto ab
	}
ac:
	s = *(*int32)(unsafe.Add(a, uint32(y)))
	if s <= 0 {
		W = s
		D = S
		goto n
	}
	T = q
	U = S
ad:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(o) <= 55295 {
		goto ae
	}
	if uint32(o) <= 65535 {
		goto af
	}
	if 1114111 < uint32(o) {
		B = 4756
		goto e
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[59]))))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+c2<<1)+uint32(_consts[60]))))
	B = o&31 + c3<<2
e:
	aN = 1
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(aN)%32))+uint32(_consts[60]))))
	if int32(base.Ui32(int32(28672))>>(uint(c4)%32))&aN == 0 {
		goto ag
	}
	aT = U + 1
	if s != aT {
		T = T + 2
		U = aT
		goto ad
	}
	W = s
	D = s
n:
	*(*int32)(unsafe.Add(a, uint32(y))) = W - D
	X = q + D<<1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = X
	k = b + 248
	E = *(*int32)(unsafe.Add(a, uint32(b)+312))
	da = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24307284
	Y = *(*int32)(unsafe.Add(a, uint32(b+244)))
	if Y == 0 {
		goto ah
	}
	if E < -1 {
		goto o
	}
	if 1&base.B2i32(E == -1) != 0 {
		goto o
	}
	if E != -1 {
		u = E
		Z = 8
		goto ai
	}
	dd = Fn26892(m, Y)
	a = m.M
	de = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	u = dd
	Z = de
ai:
	if u <= 1023 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	aU = Z | -32
ak:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u + 0
p:
	df = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df
	aV = Fn23655(m, b+180, 23909790)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn25957(m, b+512, aV, k, b+652, l7)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn26647(m, aV)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l7)))
	dl = Fn26647(m, k)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = Fn26647(m, b+316)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = Fn25953(m, b+380)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = Fn26647(m, b+448)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn25953(m, b+512)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = Fn26647(m, b+588)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if 0 < dk {
		goto f
	}
al:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+660))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(b)+656)))
	if aW < 0 {
		goto am
	}
	aX = aW >> 5
an:
	if aX == 0 {
		goto ao
	}
	aa = Fn26640(m, b+116, b+652)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = m.G0
	d = dA - 384
	m.G0 = d
	dB = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+324)) = uint16(dB)
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 24307284
	aY = 1
	Fn25954(m, d+316, aa, aY, aY, l7)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dD {
		goto q
	}
	F = d + 92
	aZ = d + 28
	t = l6 + 76
	ab = b + 1568
	ac = aj
ap:
	G = Fn26640(m, d+252, ab)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+256)))
	if a0&1 == 0 {
		a2 = a0
		goto r
	}
	dF = Fn26653(m, G, b+1888)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+256)))
	if a1&1 == 0 {
		a2 = a1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 5
g:
	eb = Fn26647(m, G)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
q:
	ed = Fn25953(m, d+316)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.G0 = d + 384
	ef = Fn26647(m, aa)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
aq:
	a6 = Fn25528(m, b+16, l0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn23656(m, b+52, a6, 8602683, b+1568, b+752, l7)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l7)))
	ek = Fn23647(m, b+52, ej)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+784)) = ek
	em = Fn26647(m, b+52)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn25523(m, a6)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
f:
	eC = Fn26647(m, b+652)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = Fn26647(m, b+1456)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = Fn26647(m, b+1392)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = Fn26647(m, b+1328)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = Fn26647(m, b+1264)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = Fn26647(m, b+1200)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = Fn26647(m, b+1136)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = Fn26647(m, b+1072)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = Fn26647(m, b+1008)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = Fn26647(m, b+944)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = Fn26647(m, b+880)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	eY = Fn26647(m, b+816)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = Fn26647(m, b+752)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = Fn26647(m, b+2272)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = Fn26647(m, b+2208)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = Fn26647(m, b+2144)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = Fn26647(m, b+2080)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = Fn26647(m, b+2016)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	fc = Fn26647(m, b+1952)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = Fn26647(m, b+1888)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = Fn26647(m, b+1824)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = Fn26647(m, b+1760)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = Fn26647(m, b+1696)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = Fn26647(m, b+1632)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = Fn26647(m, b+1568)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+72)))
	if fq != 0 {
		goto ar
	}
as:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if ft == 0 {
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Fn25407(m, fu)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto c
I:
	I = 0
	ap = aj
at:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	J = *(*int32)(unsafe.Add(a, uint32(b8+I)))
	aq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aq <= 0 {
		goto au
	}
	ar = b + 2528
av:
	b9 = Fn23600(m, ar, J, l7)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	as = ap + 1
	cb = *(*int32)(unsafe.Add(a, uint32(b)+1572))
	if as < cb {
		I = I + 4
		ap = as
		goto at
	}
	goto J
au:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0 - aq
	ar = b + 2464
	goto av
K:
	au = 0
	K = au
	av = at
	aw = au
aw:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	ax = *(*int32)(unsafe.Add(a, uint32(ce+K)))
	if ax != 0 {
		goto ax
	}
	L = av
ay:
	ay = aw + 1
	if ay < L {
		K = K + 4
		av = L
		aw = ay
		goto aw
	}
	goto L
ax:
	Fn24872(m, ax)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+1572))
	L = cg
	goto ay
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	Fn25407(m, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto N
O:
	aA = l3
	goto P
Q:
	aC = l3
	goto R
U:
	eu = Fn25953(m, b+380)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn26647(m, b+448)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = Fn25953(m, b+512)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn26647(m, b+588)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto f
T:
	eq = Fn25953(m, b+512)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = Fn26647(m, b+588)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto f
S:
	cz = Fn26653(m, b+652, b+1328)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto al
V:
	aF = cK
	goto W
X:
	aH = cM
	goto Y
Z:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&268435454)+uint32(_consts[60]))))
	z = l&31 + cP<<2
	goto d
aa:
	if uint32(l) < 56320 {
		goto az
	}
	aI = 0
aA:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l)>>4)&268435454+aI)+uint32(_consts[60]))))
	z = l&31 + cQ<<2
	goto d
az:
	aI = 640
	goto aA
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(q+cU<<1-2))))
	if uint32(n) <= 55295 {
		goto aB
	}
	if uint32(n) <= 65535 {
		goto aC
	}
	if 1114111 < uint32(n) {
		A = 4756
		goto h
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>10)&4194302)+uint32(_consts[59]))))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&126+cX<<1)+uint32(_consts[60]))))
	A = n&31 + cY<<2
h:
	aL = 1
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(aL)%32))+uint32(_consts[60]))))
	if int32(base.Ui32(int32(28672))>>(uint(cZ)%32))&aL == 0 {
		X = q
		goto m
	}
	goto ac
aB:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454)+uint32(_consts[60]))))
	A = n&31 + cV<<2
	goto h
aC:
	if uint32(n) < 56320 {
		goto aD
	}
	aK = 0
aE:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>4)&268435454+aK)+uint32(_consts[60]))))
	A = n&31 + cW<<2
	goto h
aD:
	aK = 640
	goto aE
ae:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[60]))))
	B = o&31 + c0<<2
	goto e
af:
	if uint32(o) < 56320 {
		goto aF
	}
	aM = 0
aG:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+aM)+uint32(_consts[60]))))
	B = o&31 + c1<<2
	goto e
aF:
	aM = 640
	goto aG
ag:
	aO = 1
	V = s<<(uint(aO)%32) + q - 2
	aP = s + aO
aH:
	aQ = aP - 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if uint32(p) <= 55295 {
		goto aI
	}
	if uint32(p) <= 65535 {
		goto aJ
	}
	if 1114111 < uint32(p) {
		C = 4756
		goto i
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>10)&4194302)+uint32(_consts[59]))))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&126+c7<<1)+uint32(_consts[60]))))
	C = p&31 + c8<<2
i:
	aS = 1
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(aS)%32))+uint32(_consts[60]))))
	if int32(base.Ui32(int32(28672))>>(uint(c9)%32))&aS != 0 {
		V = V - 2
		aP = aQ
		goto aH
	}
	W = aQ
	D = U
	goto n
aI:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454)+uint32(_consts[60]))))
	C = p&31 + c5<<2
	goto i
aJ:
	if uint32(p) < 56320 {
		goto aK
	}
	aR = 0
aL:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>4)&268435454+aR)+uint32(_consts[60]))))
	C = p&31 + c6<<2
	goto i
aK:
	aR = 640
	goto aL
ah:
	db = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(db)
	goto p
o:
	dc = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(dc)
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	goto p
aj:
	aU = Z&31 | u<<5
	goto ak
am:
	aX = dx
	goto an
ao:
	Fn23646(m, l6, b+1568, 43, l7)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aq
aM:
	d7 = Fn25953(m, d+120)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = Fn26647(m, d+188)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto g
aN:
	d5 = Fn26647(m, d+188)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto g
r:
	dH = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dH {
		goto g
	}
	dI = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+192)) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 24307284
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+260))
	a3 = base.I32_extend16_s(a2)
	if a3 < 0 {
		goto aO
	}
	a4 = a3 >> 5
aP:
	if a4 == 0 {
		goto aQ
	}
	Fn25955(m, d+316, G, d+188, l7)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dN {
		goto aN
	}
aR:
	dO = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+128)) = uint16(dO)
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 24307284
	Fn25954(m, d+120, d+188, 0, 1, l7)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dQ {
		goto aM
	}
	v = d + 12
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(v))) = l6 + 4
	dR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dR
	fX = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fX
	dS = Fn23714(m, d+24, d+120, 43, d)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = Fn26655(m, t+-64, aZ)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = 23910712
	dW = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = dW
	fY = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(t))) = f0
	dX = Fn26647(m, aZ)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = Fn25953(m, d+120)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = Fn26647(m, d+188)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = Fn26647(m, G)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	a5 = ac + 1
	if a5 != 8 {
		t = t + 96
		ab = ab - -64
		ac = a5
		goto ap
	}
	goto q
aO:
	a4 = dJ
	goto aP
aQ:
	dK = Fn26653(m, d+188, aa)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto aR
ar:
	fr = *(*int32)(unsafe.Add(a, uint32(r)+64))
	Fn25407(m, fr)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto as
z:
	a8 = 0
	ad = a8
	a9 = a8
	ba = a7
aS:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	bb = *(*int32)(unsafe.Add(a, uint32(fy+ad)))
	if bb != 0 {
		goto aT
	}
	ae = ba
aU:
	bc = a9 + 1
	if bc < ae {
		ad = ad + 4
		a9 = bc
		ba = ae
		goto aS
	}
	goto A
aT:
	Fn24872(m, bb)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+1572))
	ae = fA
	goto aU
B:
	be = 0
	af = be
	bf = be
	bg = bd
aV:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	bh = *(*int32)(unsafe.Add(a, uint32(fG+af)))
	if bh != 0 {
		goto aW
	}
	ag = bg
aX:
	bi = bf + 1
	if bi < ag {
		af = af + 4
		bf = bi
		bg = ag
		goto aV
	}
	goto C
aW:
	Fn24872(m, bh)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+2468))
	ag = fI
	goto aX
D:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	Fn25407(m, fK)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto E
F:
	bk = 0
	ah = bk
	bl = bk
	bm = bj
aY:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	bn = *(*int32)(unsafe.Add(a, uint32(fO+ah)))
	if bn != 0 {
		goto aZ
	}
	ai = bm
a0:
	bo = bl + 1
	if bo < ai {
		ah = ah + 4
		bl = bo
		bm = ai
		goto aY
	}
	goto G
aZ:
	Fn24872(m, bn)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+2532))
	ai = fQ
	goto a0
}
func Fn24778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, dc, w, dd, l, de, df, dg, dh, di, aU, dj, dk, dl, dm, dn int32
	var do, dp, dq, aV, aW, aX, h, dr, x, ds, e, dt, du, dv, aY, aa int32
	var dw, ab, dx, dy, aZ, E, dz, ac, dA, a0, dB, dC, p, a1, ad, dD int32
	var c, dE, dF, dG, dH, f, dI, ae, dJ, F, a2, a3, dK, g, dL, af int32
	var dM, G, a4, a5, dN, dO, dP, a6, a7, a8, a9, ba, dQ, ag, dR, dS int32
	var bb, dT, dU, ah, bc, dV, dW, dX, bd, dY, be, bf, dZ, d0, bg, bh int32
	var d1, d2, ai, bi, d3, d4, d5, bj, d6, bk, bl, d7, d8, d9, bm, ea int32
	var bn, eb, ec, aj, ed, ee, ef, ak, eg, eh, ei, ej, ek, el, em, d int32
	var en, eo, ep, eq, er, es, et, al, eu, ev, am, ew, ex, an, ey, ez int32
	var H, I, eA, b, J, ao, ap, eB, bo, eC, eD, bp, bq, aq, eE, eF int32
	var br, bs, ar, eG, bt, eH, eI, as, eJ, eK, bu, eL, eM, eN, eO, eP int32
	var bv, eQ, eR, eS, eT, bw, eU, eV, eW, eX, eY, bx, eZ, q, r, at int32
	var by, au, e0, bz, K, e1, bA, av, e2, bB, L, aw, bC, e3, ax, bD int32
	var bE, bF, ay, bG, N, e4, bH, bI, O, bJ, e5, e6, e7, bK, e8, bL int32
	var bM, e9, fa, fb, fc, fd, bN, fe, bO, bP, ff, fg, fh, az, fi, fj int32
	var bQ, fk, bR, bS, fl, fm, fn, aA, fo, fp, bT, fq, bU, bV, fr, fs int32
	var ft, fu, fv, bW, fw, bX, bY, fx, fy, fz, fA, fB, bZ, fC, b0, b1 int32
	var fD, fE, fF, aB, fG, fH, b2, fI, b3, b4, fJ, fK, fL, aC, fM, fN int32
	var b5, fO, b6, b7, fP, fQ, fR, fS, fT, b8, fU, fV, fW, fX, fY, b9 int32
	var fZ, ca, cb, f0, f1, cc, cd, ce, cf, s, f2, f3, f4, f5, cg, f6 int32
	var f7, f8, ch, P, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, aD, gp, gq, gr, aE, gs, gt, gu, gv, gw, gx, gy, ci int32
	var gz, gA, aF, gB, cj, aG, ck, gC, gD, cl, cm, cn, co, gE, gF, gG int32
	var t, gH, gI, gJ, gK, gL, gM, cp, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, aH, g4, cq, g5, j, g6, aI int32
	var g7, Q, cr, cs, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, R int32
	var hj, hk, i, hl, hm, ct, cu, cv, aJ, cw, cx, cy, aK, cz, aL, cA int32
	var aM, cB, cC, n, u, S, cD, cE, cF, aN, cG, cH, aO, T, cI, aP int32
	var U, V, aQ, cJ, cK, cL, cM, cN, hn, o, ho, hp, cO, y, hq, hr int32
	var hs, ht, cP, z, A, hu, hv, hw, hx, hy, hz, hA, cQ, B, hB, k int32
	var hC, cR, hD, cS, C, hE, cT, cU, cV, cW, cX, hF, cY, W, aR, hG int32
	var cZ, X, aS, c0, hH, hI, hJ, c1, c2, c3, c4, c5, hK, c6, Y, aT int32
	var hL, c7, Z, hM, hN, hO, hP, hQ, hR, hS, D int32
	var c8, hT, hU, hV, hW, hX, c9, hY, hZ, h0, da, h1, h2, h3, db, h4 int64
	var h5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = du, dZ, d7, eo, eq, es, eM, eO, eV, eX, e9, ff, fl, fr, fx, fD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = fJ, fP, fV, fX, gf, gh, gj, g9, hf, hh, hq, hB, hC, hE
	v = 0
	dc = m.G0
	w = dc - 16
	m.G0 = w
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v < dd {
		D = v
		goto b
	}
	l = Fn25405(m, 8)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if l == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 23939448
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dg {
		goto c
	}
	Fn26494(m, 25705012)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if di == 0 {
		goto J
	}
K:
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < do {
		goto o
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch dp {
	case 0:
		aX = 9355702
		goto p
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = w + 16
	return D
a:
	return 0
I:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < df {
		D = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	D = v
	goto b
c:
	hQ = *(*int32)(unsafe.Add(a, uint32(l)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	m.T0[hR].(func(*base.Module, int32))(m, l)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	D = v
	goto b
o:
	hP = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27779(m, hP)
	a = m.M
	goto c
J:
	aU = Fn26366(m, 15808, 15809, 0, l1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = aU
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dk {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 16950
	dl = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = 16956
	dm = 1
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(dm)
	Fn24923(m, 17, 16957)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto K
q:
	dr = *(*int32)(unsafe.Add(a, _consts[63]))
	x = Fn26376(m, dr, h)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if x == 0 {
		goto N
	}
	hz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = hz + 1
	hA = m.G0
	cQ = 16
	B = hA - cQ
	m.G0 = B
	hB = Fn27704(m, B)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(B)))
	h0 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	m.G0 = B + cQ
	da = 1000
	h1 = base.I64_div_s(h0, da)
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = base.F64_convert_i64_s(hZ*da + h1)
	k = x
g:
	hC = 25704976
	cR = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cR + 1
	if 99 <= cR {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27779(m, hO)
	a = m.M
	if k == 0 {
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	D = l
	goto b
p:
	h = aX
	goto q
L:
	aX = l0 + 19
	goto p
M:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if aV != 0 {
		goto P
	}
	aW = 9355702
Q:
	h = aW
	goto q
P:
	aW = aV
	goto Q
N:
	e = Fn25405(m, 240)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if e != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	k = 0
	goto g
h:
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	m.T0[hv].(func(*base.Module, int32))(m, e)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if z != 0 {
		goto S
	}
T:
	if A == 0 {
		goto U
	}
	Fn25407(m, A)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	k = 0
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	z = cP
	A = 0
	goto h
R:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23939352
	du = Fn25528(m, e+4, l0)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	aa = e + 56
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(aY)
	dw = 34
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(dw)
	*(*int32)(unsafe.Add(a, uint32(aa))) = 24307284
	ab = e + 124
	dx = 0
	*(*uint16)(unsafe.Add(a, uint32(ab)+6)) = uint16(dx)
	dy = 34
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(ab))) = 24307284
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = aZ
	E = e + 192
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dz <= aZ {
		goto V
	}
W:
	p = e + 200
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = c8
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = c8
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 16951
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23939836
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = ad
	*(*uint8)(unsafe.Add(a, uint32(e)+232)) = uint8(ad)
	dD = m.G0
	c = dD - 336
	m.G0 = c
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad < dE {
		goto j
	}
	dF = Fn24802(m, l0, l1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dF
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dH {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 23939360
	f = c + 272
	dI = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	ae = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if ae == 0 {
		goto X
	}
	F = Fn26892(m, ae)
	a = m.M
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if F <= 1023 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	a3 = a2 | -32
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F + 1
aa:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 23939376
	g = c + 204
	dL = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	af = *(*int32)(unsafe.Add(a, uint32(c+200)))
	if af == 0 {
		goto ab
	}
	G = Fn26892(m, af)
	a = m.M
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if G <= 1023 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	a5 = a4 | -32
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = af
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G + 1
ae:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch dO {
	case 0:
		a8 = 9355702
		goto t
	case 1:
		goto af
	case 2:
		goto ag
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ac = Fn25405(m, 4008)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if ac == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
	a0 = 16953
	dB = Fn26366(m, 16952, a0, a0, l1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dB
ai:
	goto W
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto ai
j:
	m.G0 = c + 336
	R = 0
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R < hj {
		z = R
		A = R
		goto h
	}
	hk = Fn27955(m, h)
	a = m.M
	i = Fn25405(m, hk+1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if i == 0 {
		cP = R
		goto s
	}
	if (h^i)&3 != 0 {
		goto aj
	}
	if h&3 == 0 {
		n = h
		u = i
		goto i
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ct)
	if ct == 0 {
		goto d
	}
	cu = 1
	cv = i + cu
	aJ = h + cu
	if aJ&3 == 0 {
		goto ak
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(cw)
	if cw == 0 {
		goto d
	}
	cx = 2
	cy = i + cx
	aK = h + cx
	if aK&3 == 0 {
		goto al
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(cz)
	if cz == 0 {
		goto d
	}
	aL = 3
	cA = i + aL
	aM = h + aL
	if aM&aL == 0 {
		goto am
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(cB)
	if cB == 0 {
		goto d
	}
	cC = 4
	n = h + cC
	u = i + cC
i:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	cD = -2139062144
	if (16843008-S|S)&cD != cD {
		aP = n
		U = S
		V = u
		goto u
	}
	cE = n
	cF = S
	aN = u
an:
	*(*int32)(unsafe.Add(a, uint32(aN))) = cF
	cG = 4
	cH = aN + cG
	aO = cE + cG
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	cI = -2139062144
	if (16843008-T|T)&cI == cI {
		cE = aO
		cF = T
		aN = cH
		goto an
	}
	aP = aO
	U = T
	V = cH
u:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(U)
	if U&255 == 0 {
		goto d
	}
	aQ = aP + 1
	cJ = V
ao:
	cK = 1
	cL = cJ + cK
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	if cM != 0 {
		aQ = aQ + cK
		cJ = cL
		goto ao
	}
d:
	cN = 0
	hn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cN < hn {
		z = i
		A = cN
		goto h
	}
	o = Fn25405(m, 16)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if o == 0 {
		cP = i
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	hp = m.G0
	cO = 16
	y = hp - cO
	m.G0 = y
	hq = Fn27704(m, y)
	a = m.M
	hW = *(*int64)(unsafe.Add(a, uint32(y)))
	hX = *(*int64)(unsafe.Add(a, uint32(y)+8))
	m.G0 = y + cO
	c9 = 1000
	hY = base.I64_div_s(hX, c9)
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = base.F64_convert_i64_s(hW*c9 + hY)
	hr = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn26378(m, hr, i, o, l1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ht {
		z = i
		A = o
		goto h
	}
	k = o
	goto g
X:
	dJ = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dJ)
	goto aa
Y:
	a3 = a2&31 | F<<5
	goto Z
ab:
	dM = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(dM)
	goto ae
ac:
	a5 = a4&31 | G<<5
	goto ad
v:
	ba = Fn26784(m, 8816862, a9, c+196)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ag = Fn26786(m, ba, 23939396, ba, c+196)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < dS {
		goto k
	}
	bb = Fn26785(m, ag, 23939408, 0, c+196)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < dU {
		goto w
	}
	ah = 0
ap:
	bc = ah + 2
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bb+ah))))
	if dV != 0 {
		ah = bc
		goto ap
	}
	if (bc-2)>>1 <= 0 {
		goto w
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dW&1 != 0 {
		goto aq
	}
ar:
	bd = 0
	dY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if be < bd {
		goto as
	}
	bf = be >> 5
at:
	dZ = Fn26644(m, f, bd, bf, bb, 0, -1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
w:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = bg
	bh = Fn26785(m, ag, 23939421, bg, c+196)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < d2 {
		goto k
	}
	ai = 0
au:
	bi = ai + 2
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bh+ai))))
	if d3 != 0 {
		ai = bi
		goto au
	}
	if (bi-2)>>1 <= 0 {
		goto k
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if d4&1 != 0 {
		goto av
	}
aw:
	bj = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if bk < bj {
		goto ax
	}
	bl = bk >> 5
ay:
	d7 = Fn26644(m, g, bj, bl, bh, 0, -1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
k:
	Fn26767(m, ag)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bm = 1
	Fn25954(m, e+52, f, bm, bm, l1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bn = 2
	Fn25954(m, e+120, g, bn, bn, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ec {
		goto az
	}
	d = Fn25405(m, 608)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if d != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	gl = Fn26366(m, 16952, 16953, 0, l1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = gl
	gn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gn {
		goto aC
	}
	ci = Fn26366(m, 16954, 16955, 0, l1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ci
	gA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gA <= 0 {
		goto aD
	}
aE:
	Fn24768(m, e)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
e:
	hf = Fn26647(m, g)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = Fn26647(m, f)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto j
t:
	a9 = a8
	goto v
af:
	a8 = l0 + 19
	goto t
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if a6 != 0 {
		goto aF
	}
	a7 = 9355702
aG:
	a9 = a7
	goto v
aF:
	a7 = a6
	goto aG
aq:
	dX = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dX)
	goto ar
as:
	bf = dY
	goto at
av:
	d5 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(d5)
	goto aw
ax:
	bl = d6
	goto ay
az:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aj != 0 {
		goto aH
	}
aI:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ak != 0 {
		goto aJ
	}
aK:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn26371(m, ej)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Fn26371(m, el)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto e
aH:
	ed = *(*int32)(unsafe.Add(a, uint32(aj)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	m.T0[ee].(func(*base.Module, int32))(m, aj)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto aI
aJ:
	eg = *(*int32)(unsafe.Add(a, uint32(ak)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	m.T0[eh].(func(*base.Module, int32))(m, ak)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto aK
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23950032
	eo = Fn25525(m, d+4)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 8764595
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	eq = Fn25528(m, d+48, l0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 8672729
	es = Fn25528(m, d+88, l0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	al = d + 128
	eu = 0
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(eu)
	ev = 34
	*(*uint16)(unsafe.Add(a, uint32(al)+4)) = uint16(ev)
	*(*int32)(unsafe.Add(a, uint32(al))) = 24307284
	am = d + 196
	ew = 0
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(ew)
	ex = 34
	*(*uint16)(unsafe.Add(a, uint32(am)+4)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(am))) = 24307284
	an = d + 264
	ey = 0
	*(*uint16)(unsafe.Add(a, uint32(an)+6)) = uint16(ey)
	ez = 34
	*(*uint16)(unsafe.Add(a, uint32(an)+4)) = uint16(ez)
	*(*int32)(unsafe.Add(a, uint32(an))) = 24307284
	*(*int64)(unsafe.Add(a, uint32(d)+592)) = 3298534883840
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+532)) = uint16(H)
	I = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+528)) = I
	*(*uint16)(unsafe.Add(a, uint32(d)+468)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = I
	*(*uint16)(unsafe.Add(a, uint32(d)+404)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = I
	*(*uint16)(unsafe.Add(a, uint32(d)+340)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = 256
	eA = m.G0
	b = eA - 272
	m.G0 = b
	J = d + 4
	ao = d + 48
	ap = Fn25541(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bo = 9355702
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	switch eC {
	case 0:
		aq = bo
		goto l
	case 1:
		goto aL
	case 2:
		goto aM
	default:
	}
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if eG == 0 {
		goto aP
	}
	bt = ao
aQ:
	Fn25530(m, J, bt)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+212)) = uint16(eI)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 24307284
	as = d + 44
	Fn25495(m, as, 8642133, 0, 8587445, b+208)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+212)))
	if eK&1 != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bv = 2
	Fn25954(m, d+124, b+208, bv, bv, b+140)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(eR)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 24307284
	Fn25495(m, as, 8642133, 0, 8642125, b+144)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if eT&1 != 0 {
		goto aT
	}
aU:
	bx = 2
	Fn25954(m, d+192, b+144, bx, bx, b+140)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	q = d + 400
	r = d + 336
	at = b + 144
	by = 65288
	au = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(b)+148)))
	if bz < au {
		goto aV
	}
	K = bz >> 5
aW:
	e1 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(at)+4)))
	if bA&2 != 0 {
		goto aX
	}
	av = e1
aY:
	e2 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	bB = base.I32_extend16_s(bA)
	if bB < 0 {
		goto aZ
	}
	L = bB >> 5
a0:
	if au < L {
		goto a1
	}
	aw = L
a2:
	bC = 0
	e3 = m.G0
	ax = e3 - 16
	m.G0 = ax
	*(*uint16)(unsafe.Add(a, uint32(ax)+14)) = uint16(by)
	bD = L - aw
	if K < bD {
		goto a3
	}
	bE = bD
a4:
	bF = 0
	if bF <= K {
		goto a5
	}
	ay = bF
a6:
	if ay <= 0 {
		O = bC
		goto x
	}
	bG = ay << 1
	N = av + aw<<1
a7:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if by == e4 {
		goto a8
	}
	bH = 2
	bI = bG - bH
	if bI != 0 {
		bG = bI
		N = N + bH
		goto a7
	}
	O = bC
x:
	m.G0 = ax + 16
	if O != 0 {
		goto a9
	}
	bJ = -1
ba:
	if 0 <= bJ {
		goto bb
	}
	ft = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(ft)
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if fu&1 != 0 {
		goto bc
	}
bd:
	bW = 0
	fw = *(*int32)(unsafe.Add(a, uint32(d)+344))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(d)+340)))
	if bX < bW {
		goto be
	}
	bY = bX >> 5
bf:
	fx = Fn26644(m, r, bW, bY, b+76, 0, 1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = 91
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(fz)
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if fA&1 != 0 {
		goto bg
	}
bh:
	bZ = 0
	fC = *(*int32)(unsafe.Add(a, uint32(d)+408))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(d)+404)))
	if b0 < bZ {
		goto bi
	}
	b1 = b0 >> 5
bj:
	fD = Fn26644(m, q, bZ, b1, b+76, 0, 1)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = 41
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(fF)
	aB = d + 464
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if fG&1 != 0 {
		goto bk
	}
bl:
	b2 = 0
	fI = *(*int32)(unsafe.Add(a, uint32(d)+472))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(d)+468)))
	if b3 < b2 {
		goto bm
	}
	b4 = b3 >> 5
bn:
	fJ = Fn26644(m, aB, b2, b4, b+76, 0, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = 93
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(fL)
	aC = d + 528
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if fM&1 != 0 {
		goto bo
	}
bp:
	b5 = 0
	fO = *(*int32)(unsafe.Add(a, uint32(d)+536))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(d)+532)))
	if b6 < b5 {
		goto bq
	}
	b7 = b6 >> 5
br:
	fP = Fn26644(m, aC, b5, b7, b+76, 0, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
bs:
	fR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 24307284
	Fn25494(m, as, 8642133, 0, 8642203, b+76)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if fT&1 != 0 {
		goto bt
	}
bu:
	b9 = 2
	Fn25954(m, d+260, b+76, b9, b9, b+140)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+604)) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(d)+600)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if uint32(cb-259) <= 1 {
		goto bv
	}
	ch = cb
bw:
	if ch != 258 {
		goto f
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	P = Fn25339(m, J, b+140)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = P
	ga = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ga <= 0 {
		goto f
	}
	if P != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = 0
f:
	gf = Fn26647(m, b+76)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = Fn26647(m, b+144)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = Fn26647(m, b+208)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	m.G0 = b + 272
	goto aB
m:
	eG = Fn27948(m, aq, ar)
	a = m.M
	goto aO
bA:
	ar = d + 67
	goto m
l:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	switch eE {
	case 0:
		ar = bo
		goto m
	case 1:
		goto bA
	case 2:
		goto bB
	default:
		goto aN
	}
aL:
	aq = ap + 19
	goto l
aM:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if bp != 0 {
		goto bC
	}
	bq = 9355702
bD:
	aq = bq
	goto l
bC:
	bq = bp
	goto bD
bB:
	eF = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	br = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if br != 0 {
		goto bE
	}
	bs = 9355702
bF:
	ar = bs
	goto m
bE:
	bs = br
	goto bF
aP:
	bt = d + 88
	goto aQ
aR:
	bu = Fn26638(m, b+144, 8388999, -1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = Fn26655(m, b+208, bu)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = Fn26647(m, bu)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aS
aT:
	bw = Fn26638(m, b+76, 9226331, -1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn26655(m, b+144, bw)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn26647(m, bw)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto aU
aV:
	K = e0
	goto aW
aX:
	av = b + 150
	goto aY
aZ:
	L = e2
	goto a0
a1:
	aw = au
	goto a2
a3:
	bE = K
	goto a4
a5:
	ay = bE
	goto a6
a8:
	O = N
	goto x
a9:
	bJ = (O - av) >> 1
	goto ba
bb:
	e5 = 65288
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(e5)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if e6&1 != 0 {
		goto bG
	}
bH:
	bK = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+344))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(d)+340)))
	if bL < bK {
		goto bI
	}
	bM = bL >> 5
bJ:
	e9 = Fn26644(m, r, bK, bM, b+76, 0, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = 65339
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(fb)
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if fc&1 != 0 {
		goto bK
	}
bL:
	bN = 0
	fe = *(*int32)(unsafe.Add(a, uint32(d)+408))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(d)+404)))
	if bO < bN {
		goto bM
	}
	bP = bO >> 5
bN:
	ff = Fn26644(m, q, bN, bP, b+76, 0, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 65289
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(fh)
	az = d + 464
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if fi&1 != 0 {
		goto bO
	}
bP:
	bQ = 0
	fk = *(*int32)(unsafe.Add(a, uint32(d)+472))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(d)+468)))
	if bR < bQ {
		goto bQ
	}
	bS = bR >> 5
bR:
	fl = Fn26644(m, az, bQ, bS, b+76, 0, 1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = 65341
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(fn)
	aA = d + 528
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if fo&1 != 0 {
		goto bS
	}
bT:
	bT = 0
	fq = *(*int32)(unsafe.Add(a, uint32(d)+536))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(d)+532)))
	if bU < bT {
		goto bU
	}
	bV = bU >> 5
bV:
	fr = Fn26644(m, aA, bT, bV, b+76, 0, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto bs
bG:
	e7 = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(e7)
	goto bH
bI:
	bM = e8
	goto bJ
bK:
	fd = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fd)
	goto bL
bM:
	bP = fe
	goto bN
bO:
	fj = 2
	*(*uint16)(unsafe.Add(a, uint32(az)+4)) = uint16(fj)
	goto bP
bQ:
	bS = fk
	goto bR
bS:
	fp = 2
	*(*uint16)(unsafe.Add(a, uint32(aA)+4)) = uint16(fp)
	goto bT
bU:
	bV = fq
	goto bV
bc:
	fv = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(fv)
	goto bd
be:
	bY = fw
	goto bf
bg:
	fB = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(fB)
	goto bh
bi:
	b1 = fC
	goto bj
bk:
	fH = 2
	*(*uint16)(unsafe.Add(a, uint32(aB)+4)) = uint16(fH)
	goto bl
bm:
	b4 = fI
	goto bn
bo:
	fN = 2
	*(*uint16)(unsafe.Add(a, uint32(aC)+4)) = uint16(fN)
	goto bp
bq:
	b7 = fO
	goto br
bt:
	b8 = Fn26638(m, b+12, 8388991, -1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = Fn26655(m, b+76, b8)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = Fn26647(m, b8)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bu
y:
	Fn26767(m, s)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto f
bW:
	if s == 0 {
		goto f
	}
	goto y
bX:
	if s != 0 {
		goto y
	}
	goto f
bv:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	switch f0 {
	case 0:
		ce = 9355702
		goto z
	case 1:
		goto bY
	case 2:
		goto bZ
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	s = Fn26784(m, 0, cf, b+140)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < f3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	f4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f4)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23950192
	Fn26790(m, s, 8528023, b+12, b+140)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cg == 2 {
		goto b0
	}
	if 0 < cg {
		goto bW
	}
b1:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s != 0 {
		goto b2
	}
b3:
	if f6&1 != 0 {
		goto bx
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	ch = f8
	goto bw
z:
	cf = ce
	goto A
bY:
	ce = d + 23
	goto z
bZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	if cc != 0 {
		goto b4
	}
	cd = 9355702
b5:
	cf = cd
	goto A
b4:
	cd = cc
	goto b5
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto b1
b2:
	Fn26767(m, s)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto b3
by:
	gb = *(*int32)(unsafe.Add(a, uint32(P)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	m.T0[gc].(func(*base.Module, int32))(m, P)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto bz
aC:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aD != 0 {
		goto b6
	}
b7:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aE != 0 {
		goto b8
	}
b9:
	gv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn26371(m, gv)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(e)+48))
	Fn26371(m, gx)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto e
b6:
	gp = *(*int32)(unsafe.Add(a, uint32(aD)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	m.T0[gq].(func(*base.Module, int32))(m, aD)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto b7
b8:
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	m.T0[gt].(func(*base.Module, int32))(m, aE)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto b9
n:
	aH = Fn24702(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cq = Fn25324(m, aH)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if cq != 0 {
		goto ca
	}
cb:
	hc = *(*int32)(unsafe.Add(a, uint32(aH)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	m.T0[hd].(func(*base.Module, int32))(m, aH)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto e
aD:
	*(*int32)(unsafe.Add(a, uint32(ci)+16)) = 16950
	aF = e + 4
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	switch gB {
	case 0:
		cj = 9355702
		goto B
	case 1:
		goto cc
	case 2:
		goto cd
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ck = Fn27955(m, aG)
	a = m.M
	if ck == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aG
	hV = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hV
	Fn24767(m, e+236, c+32)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+236))
	if g2 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto aE
B:
	aG = cj
	goto C
cc:
	cj = e + 18
	goto B
cd:
	aG = e + 27
	goto C
ce:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	switch gC {
	case 0:
		cn = 9355702
		goto D
	case 1:
		goto cf
	case 2:
		goto cg
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn25569(m, c+52, co, l1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = gG
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = c + 149
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(t)
	hT = *(*int64)(unsafe.Add(a, uint32(c)+132))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hT
	Fn26434(m, c+24, t, t, c+140, t, t, l1)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gI <= 0 {
		goto ch
	}
ci:
	Fn24768(m, e)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if gP != 0 {
		goto cj
	}
ck:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if gS == 0 {
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn25407(m, gT)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto e
D:
	co = cn
	goto E
cf:
	cn = e + 23
	goto D
cg:
	gD = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	if cl != 0 {
		goto cl
	}
	cm = 9355702
cm:
	co = cm
	goto E
cl:
	cm = cl
	goto cm
cn:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if gV != 0 {
		goto co
	}
cp:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if gY == 0 {
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn25407(m, gZ)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto n
ch:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = gK
	hU = *(*int64)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hU
	Fn24767(m, e+236, c+16)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+236))
	cp = 0
	gN = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if base.B2i32(gM == cp)^base.B2i32(gN != cp) != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto ci
cj:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn25407(m, gQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto ck
co:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn25407(m, gW)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto cp
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	j = c + 52
	g6 = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(g6)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	aI = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aI == 0 {
		goto cq
	}
	Q = Fn26892(m, aI)
	a = m.M
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if Q <= 1023 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	cs = cr | -32
cs:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aI
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q + 1
ct:
	Fn24769(m, e, j)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = Fn26647(m, j)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hb
	goto cb
cq:
	g7 = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(g7)
	goto ct
cr:
	cs = cr&31 | Q<<5
	goto cs
aj:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aP = h
	U = hm
	V = i
	goto u
ak:
	n = aJ
	u = cv
	goto i
al:
	n = aK
	u = cy
	goto i
am:
	n = aM
	u = cA
	goto i
S:
	Fn25407(m, z)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto T
U:
	k = 0
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = -1
	hD = m.G0
	cS = 16
	C = hD - cS
	m.G0 = C
	hE = Fn27704(m, C)
	a = m.M
	h2 = *(*int64)(unsafe.Add(a, uint32(C)))
	h3 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	m.G0 = C + cS
	db = 1000
	h4 = base.I64_div_s(h3, db)
	cT = *(*int32)(unsafe.Add(a, _consts[63]))
	cU = w + 12
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = cV + 1
	cX = *(*int32)(unsafe.Add(a, uint32(cT)+28))
	if cX <= cW {
		goto cu
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cT)))
	cY = 12
	W = hF + cV*cY + cY
	aR = cW
cv:
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 0 <= hG {
		goto cw
	}
	cZ = aR + 1
	if cZ < cX {
		W = W + 12
		aR = cZ
		goto cv
	}
	X = 0
F:
	if X != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	hN = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27779(m, hN)
	a = m.M
	if k != 0 {
		goto r
	}
	goto c
cu:
	X = 0
	goto F
cw:
	*(*int32)(unsafe.Add(a, uint32(cU))) = aR
	X = W
	goto F
cx:
	aS = X
cy:
	c0 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if 0 < hH {
		goto G
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(c0)+8))
	if base.F64_gt(base.F64_sub(base.F64_convert_i64_s(h2*db+h4), h5), float64(180000)) == 0 {
		goto G
	}
	hI = *(*int32)(unsafe.Add(a, _consts[63]))
	Fn26387(m, hI, aS)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
G:
	c1 = *(*int32)(unsafe.Add(a, _consts[63]))
	c2 = w + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = c3 + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c1)+28))
	if c5 <= c4 {
		goto cz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c1)))
	c6 = 12
	Y = hK + c3*c6 + c6
	aT = c4
cA:
	hL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 <= hL {
		goto cB
	}
	c7 = aT + 1
	if c7 < c5 {
		Y = Y + 12
		aT = c7
		goto cA
	}
	Z = 0
H:
	if Z != 0 {
		aS = Z
		goto cy
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	hM = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn27779(m, hM)
	a = m.M
	if k != 0 {
		goto r
	}
	goto c
cz:
	Z = 0
	goto H
cB:
	*(*int32)(unsafe.Add(a, uint32(c2))) = aT
	Z = Y
	goto H
}
func Fn27377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, j6, b, j7, j8, j, bm, bn, ax, cF, cG, j9, cH, bo, cI, cJ int32
	var ay, ka, cK, cL, cM, cN, bp, c, kb, s, bq, kc, kd, cO, ke, br int32
	var bs, y, cP, cQ, cR, d, k, kf, cS, kg, cT, kh, cU, cV, ki, cW int32
	var kj, bt, kk, cX, kl, km, cY, kn, ko, t, bu, kp, kq, cZ, kr, bv int32
	var bw, z, c0, c1, c2, e, l, ks, c3, kt, c4, ku, c5, c6, kv, c7 int32
	var kw, bx, kx, c8, ky, kz, c9, kA, kB, u, by, kC, kD, da, kE, bz int32
	var bA, A, db, dc, dd, f, n, kF, de, kG, df, kH, dg, dh, kI, di int32
	var kJ, bB, kK, dj, kL, kM, dk, kN, kO, v, bC, kP, kQ, dl, kR, bD int32
	var bE, B, dm, dn, do, g, o, kS, dp, kT, dq, kU, dr, ds, kV, dt int32
	var kW, bF, kX, du, kY, kZ, dv, k0, k1, w, bG, k2, k3, dw, k4, bH int32
	var bI, C, dx, dy, dz, h, p, k5, dA, k6, dB, k7, dC, dD, k8, dE int32
	var k9, bJ, la, dF, lb, lc, dG, ld, le, x, bK, lf, lg, dH, lh, bL int32
	var bM, D, dI, dJ, dK, i, q, li, dL, lj, dM, lk, dN, dO, ll, dP int32
	var lm, bN, ln, dQ, lo, lp, dR, E, dS, az, bO, dT, lq, F, dU, dV int32
	var lr, ls, dW, dX, dY, lt, lu, lv, bP, dZ, d0, G, d1, aA, bQ, d2 int32
	var lw, H, d3, d4, lx, ly, d5, d6, d7, lz, lA, lB, bR, d8, d9, I int32
	var ea, aB, bS, eb, lC, J, ec, ed, lD, lE, ee, ef, eg, lF, lG, lH int32
	var bT, eh, ei, K, ej, aC, bU, ek, lI, L, el, em, lJ, lK, en, eo int32
	var ep, lL, lM, lN, bV, eq, er, N, es, aD, bW, et, lO, O, eu, ev int32
	var lP, lQ, ew, ex, ey, lR, lS, lT, bX, ez, eA, P, eB, aE, bY, eC int32
	var lU, Q, eD, eE, lV, lW, eF, eG, eH, lX, lY, lZ, bZ, eI, eJ, aF int32
	var l3, R, aG, aH, eK, eL, aI, l4, l5, l6, eM, eN, l7, l8, l9, eO int32
	var eP, ma, mb, mc, eQ, eR, md, me, mf, eS, aJ, aK, eT, eU, aL, mg int32
	var mh, mi, eV, eW, mj, mk, ml, eX, eY, mm, mn, mo, eZ, e0, mp, mq int32
	var mr, e1, b0, b1, e2, e3, e4, e5, ms, e6, e7, mt, e8, b2, b3, e9 int32
	var fa, aM, fb, fc, mu, fd, fe, mv, ff, aN, mw, S, aO, aP, fg, fh int32
	var aQ, mx, my, mz, fi, fj, mA, mB, mC, fk, fl, mD, mE, mF, fm, fn int32
	var mG, mH, mI, fo, aR, aS, fp, fq, aT, mJ, mK, mL, fr, fs, mM, mN int32
	var mO, ft, fu, mP, mQ, mR, fv, fw, mS, mT, mU, fx, b4, b5, fy, fz int32
	var fA, fB, mV, fC, fD, mW, fE, b6, fF, fG, fH, fI, fJ, aU, fK, fL int32
	var mX, fM, fN, mY, fO, aV, mZ, T, aW, aX, fP, fQ, aY, m0, m1, m2 int32
	var fR, fS, m3, m4, m5, fT, fU, m6, m7, m8, fV, fW, m9, na, nb, fX int32
	var aZ, a0, fY, fZ, a1, nc, nd, ne, f0, f1, nf, ng, nh, f2, f3, ni int32
	var nj, nk, f4, f5, nl, nm, nn, f6, b7, b8, f7, f8, f9, ga, no, gb int32
	var gc, np, gd, b9, ge, gf, gg, gh, a2, gi, gj, nq, gk, gl, nr, gm int32
	var a3, a4, gn, gp, a5, ns, nt, nu, gq, gr, nv, nw, nx, gs, gt, ny int32
	var nz, nA, gu, gv, nB, nC, nD, gw, a6, a7, gx, gy, a8, nE, nF, nG int32
	var gz, gA, nH, nI, nJ, gB, gC, nK, nL, nM, gD, gE, nN, nO, nP, gF int32
	var a9, ba, gG, gH, bb, nQ, nR, nS, gI, gJ, nT, nU, nV, gK, gL, nW int32
	var nX, nY, gM, gN, nZ, n0, n1, gO, ca, cb, gP, gQ, gR, gS, n2, gT int32
	var gU, n3, gV, cc, gW, gX, gY, gZ, g0, g1, g2, n4, g3, g4, n5, g5 int32
	var cd, g6, g7, g8, g9, ha, hb, n6, hc, hd, n7, he, ce, al, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, cf, bc int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, cg, bd, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, ch, ci, h3, h4, h5, h6, n8, h7, h8, n9, h9, cj int32
	var ia, ib, ic, id, ie, ig, ih, oa, ii, ij, ob, ik, ck, il, im, in int32
	var io, ip, iq, oc, ir, is, od, it, cl, am, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, cm, be, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, cn, bf, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var co, U, V, ji, an, jj, jk, oe, jl, jm, of, cp, og, oh, jn, cq int32
	var W, X, jo, jp, jq, ao, oi, jr, js, oj, cr, ok, ol, jt, cs, Y int32
	var Z, ju, jv, jw, ap, om, jx, jy, on, ct, oo, op, jz, cu, aa, ab int32
	var jA, aq, jB, jC, oq, jD, jE, or, cv, os, ot, jF, cw, ac, ad, jG int32
	var jH, jI, ar, ou, jJ, jK, ov, cx, ow, ox, jL, cy, ae, af, jM, jN int32
	var jO, as, oy, jP, jQ, oz, cz, oA, oB, jR, oC, at, ag, oD, bg, oE int32
	var oF, oG, jS, oH, au, ah, oI, bh, oJ, oK, oL, jT, oM, av, ai, oN int32
	var bi, oO, oP, oQ, jU, oR, aj, ak, oS, bj, oT, oU, oV, cA, cB, jV int32
	var oW, oX, jW, jX, cC, oY, r, cD, bk, jY, jZ, oZ, j0, cE, j1, j2 int32
	var bl, o0, j3, j4, j5 int32
	var o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg int64
	var ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw int64
	var px, py, pz, pA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kc, kd, ke, kp, kq, kr, kC, kD, kE, kP, kQ, kR, k2, k3, k4, lf
	_, _ = lg, lh
	aw = 0
	j6 = m.G0
	b = j6 - 9328
	m.G0 = b
	j7 = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(j7)
	o1 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o4
	j8 = m.G0
	j = j8 - 256
	m.G0 = j
	Fn2143(m, j)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(j)+236)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(j)+232)) = 64
	*(*int64)(unsafe.Add(a, uint32(j)+224)) = 309237645312
	bm = base.I32_wrap_i64(int64(33))
	if bm != 0 {
		bn = aw
		ax = aw
		for {
			cF = *(*int32)(unsafe.Add(a, uint32(j)+228))
			if cF == bn {
				Fn27368(m, j)
				a = m.M
				cG = 0
				*(*int32)(unsafe.Add(a, uint32(j)+224)) = cG
				j9 = *(*int32)(unsafe.Add(a, uint32(j)+228))
				cH = j9
				bo = cG
			} else {
				cH = cF
				bo = bn
			}
			cI = cH - bo
			cJ = bm - ax
			if uint32(cI) < uint32(cJ) {
				ay = cI
			} else {
				ay = cJ
			}
			Fn27369(m, j, b+ax, bo, ay)
			a = m.M
			ka = *(*int32)(unsafe.Add(a, uint32(j)+224))
			cK = ka + ay
			*(*int32)(unsafe.Add(a, uint32(j)+224)) = cK
			cL = ay + ax
			if uint32(cL) < uint32(bm) {
				bn = cK
				ax = cL
				continue
			}
			break
			break
		}
	} else {
	}
	Fn27374(m, j, b+48)
	a = m.M
	cM = 256
	Fn27483(m, j, cM)
	a = m.M
	m.G0 = j + cM
	cN = 48
	bp = 0
	Fn27378(m, b+4720, b+cN, bp)
	a = m.M
	c = b + 80
	kb = m.G0
	s = kb - 432
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+32)) = uint8(bp)
	o5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(s))) = o8
	bq = s + cN
	kc = Fn27466(m, bq)
	a = m.M
	kd = Fn27469(m, bq, s, 33)
	a = m.M
	cO = s + 304
	ke = Fn27470(m, bq, cO, 128)
	a = m.M
	br = cO
	bs = bp
	for {
		y = b + 112 + bs
		cP = 14
		cQ = *(*int32)(unsafe.Add(a, uint32(br)))
		cR = 1431655765
		d = int32(uint32(cQ)>>1)&cR + cQ&cR
		k = 3
		kf = int32(uint32(d)>>28)&k - int32(uint32(d)>>30)
		*(*uint16)(unsafe.Add(a, uint32(y+cP))) = uint16(kf)
		cS = 12
		kg = int32(uint32(d)>>24)&k - int32(uint32(d)>>26)&k
		*(*uint16)(unsafe.Add(a, uint32(y+cS))) = uint16(kg)
		cT = 10
		kh = int32(uint32(d)>>20)&k - int32(uint32(d)>>22)&k
		*(*uint16)(unsafe.Add(a, uint32(y+cT))) = uint16(kh)
		cU = 8
		cV = 16
		ki = int32(uint32(d)>>(uint(cV)%32))&k - int32(uint32(d)>>18)&k
		*(*uint16)(unsafe.Add(a, uint32(y+cU))) = uint16(ki)
		cW = 6
		kj = int32(uint32(d)>>(uint(cS)%32))&k - int32(uint32(d)>>(uint(cP)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(y+cW))) = uint16(kj)
		bt = 4
		kk = int32(uint32(d)>>(uint(cU)%32))&k - int32(uint32(d)>>(uint(cT)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(y+bt))) = uint16(kk)
		cX = 2
		kl = int32(uint32(d)>>(uint(bt)%32))&k - int32(uint32(d)>>(uint(cW)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(y+cX))) = uint16(kl)
		km = d&k - int32(uint32(d)>>(uint(cX)%32))&k
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(km)
		cY = bs + cV
		if cY != 512 {
			br = br + bt
			bs = cY
			continue
		}
		break
		break
	}
	Fn27483(m, s+48, 256)
	a = m.M
	Fn27483(m, s+304, 128)
	a = m.M
	m.G0 = s + 432
	kn = 1
	ko = m.G0
	t = ko - 432
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+32)) = uint8(kn)
	o9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(t))) = pc
	bu = t + 48
	kp = Fn27466(m, bu)
	a = m.M
	kq = Fn27469(m, bu, t, 33)
	a = m.M
	cZ = t + 304
	kr = Fn27470(m, bu, cZ, 128)
	a = m.M
	bv = cZ
	bw = 0
	for {
		z = b + 624 + bw
		c0 = 14
		c1 = *(*int32)(unsafe.Add(a, uint32(bv)))
		c2 = 1431655765
		e = int32(uint32(c1)>>1)&c2 + c1&c2
		l = 3
		ks = int32(uint32(e)>>28)&l - int32(uint32(e)>>30)
		*(*uint16)(unsafe.Add(a, uint32(z+c0))) = uint16(ks)
		c3 = 12
		kt = int32(uint32(e)>>24)&l - int32(uint32(e)>>26)&l
		*(*uint16)(unsafe.Add(a, uint32(z+c3))) = uint16(kt)
		c4 = 10
		ku = int32(uint32(e)>>20)&l - int32(uint32(e)>>22)&l
		*(*uint16)(unsafe.Add(a, uint32(z+c4))) = uint16(ku)
		c5 = 8
		c6 = 16
		kv = int32(uint32(e)>>(uint(c6)%32))&l - int32(uint32(e)>>18)&l
		*(*uint16)(unsafe.Add(a, uint32(z+c5))) = uint16(kv)
		c7 = 6
		kw = int32(uint32(e)>>(uint(c3)%32))&l - int32(uint32(e)>>(uint(c0)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(z+c7))) = uint16(kw)
		bx = 4
		kx = int32(uint32(e)>>(uint(c5)%32))&l - int32(uint32(e)>>(uint(c4)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(z+bx))) = uint16(kx)
		c8 = 2
		ky = int32(uint32(e)>>(uint(bx)%32))&l - int32(uint32(e)>>(uint(c7)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(z+c8))) = uint16(ky)
		kz = e&l - int32(uint32(e)>>(uint(c8)%32))&l
		*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(kz)
		c9 = bw + c6
		if c9 != 512 {
			bv = bv + bx
			bw = c9
			continue
		}
		break
		break
	}
	Fn27483(m, t+48, 256)
	a = m.M
	Fn27483(m, t+304, 128)
	a = m.M
	m.G0 = t + 432
	kA = 2
	kB = m.G0
	u = kB - 432
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(kA)
	pd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u))) = pg
	by = u + 48
	kC = Fn27466(m, by)
	a = m.M
	kD = Fn27469(m, by, u, 33)
	a = m.M
	da = u + 304
	kE = Fn27470(m, by, da, 128)
	a = m.M
	bz = da
	bA = 0
	for {
		A = b + 1136 + bA
		db = 14
		dc = *(*int32)(unsafe.Add(a, uint32(bz)))
		dd = 1431655765
		f = int32(uint32(dc)>>1)&dd + dc&dd
		n = 3
		kF = int32(uint32(f)>>28)&n - int32(uint32(f)>>30)
		*(*uint16)(unsafe.Add(a, uint32(A+db))) = uint16(kF)
		de = 12
		kG = int32(uint32(f)>>24)&n - int32(uint32(f)>>26)&n
		*(*uint16)(unsafe.Add(a, uint32(A+de))) = uint16(kG)
		df = 10
		kH = int32(uint32(f)>>20)&n - int32(uint32(f)>>22)&n
		*(*uint16)(unsafe.Add(a, uint32(A+df))) = uint16(kH)
		dg = 8
		dh = 16
		kI = int32(uint32(f)>>(uint(dh)%32))&n - int32(uint32(f)>>18)&n
		*(*uint16)(unsafe.Add(a, uint32(A+dg))) = uint16(kI)
		di = 6
		kJ = int32(uint32(f)>>(uint(de)%32))&n - int32(uint32(f)>>(uint(db)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(A+di))) = uint16(kJ)
		bB = 4
		kK = int32(uint32(f)>>(uint(dg)%32))&n - int32(uint32(f)>>(uint(df)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(A+bB))) = uint16(kK)
		dj = 2
		kL = int32(uint32(f)>>(uint(bB)%32))&n - int32(uint32(f)>>(uint(di)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(A+dj))) = uint16(kL)
		kM = f&n - int32(uint32(f)>>(uint(dj)%32))&n
		*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(kM)
		dk = bA + dh
		if dk != 512 {
			bz = bz + bB
			bA = dk
			continue
		}
		break
		break
	}
	Fn27483(m, u+48, 256)
	a = m.M
	Fn27483(m, u+304, 128)
	a = m.M
	m.G0 = u + 432
	kN = 3
	kO = m.G0
	v = kO - 432
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+32)) = uint8(kN)
	ph = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(v))) = pk
	bC = v + 48
	kP = Fn27466(m, bC)
	a = m.M
	kQ = Fn27469(m, bC, v, 33)
	a = m.M
	dl = v + 304
	kR = Fn27470(m, bC, dl, 128)
	a = m.M
	bD = dl
	bE = 0
	for {
		B = b + 3184 + bE
		dm = 14
		dn = *(*int32)(unsafe.Add(a, uint32(bD)))
		do = 1431655765
		g = int32(uint32(dn)>>1)&do + dn&do
		o = 3
		kS = int32(uint32(g)>>28)&o - int32(uint32(g)>>30)
		*(*uint16)(unsafe.Add(a, uint32(B+dm))) = uint16(kS)
		dp = 12
		kT = int32(uint32(g)>>24)&o - int32(uint32(g)>>26)&o
		*(*uint16)(unsafe.Add(a, uint32(B+dp))) = uint16(kT)
		dq = 10
		kU = int32(uint32(g)>>20)&o - int32(uint32(g)>>22)&o
		*(*uint16)(unsafe.Add(a, uint32(B+dq))) = uint16(kU)
		dr = 8
		ds = 16
		kV = int32(uint32(g)>>(uint(ds)%32))&o - int32(uint32(g)>>18)&o
		*(*uint16)(unsafe.Add(a, uint32(B+dr))) = uint16(kV)
		dt = 6
		kW = int32(uint32(g)>>(uint(dp)%32))&o - int32(uint32(g)>>(uint(dm)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(B+dt))) = uint16(kW)
		bF = 4
		kX = int32(uint32(g)>>(uint(dr)%32))&o - int32(uint32(g)>>(uint(dq)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(B+bF))) = uint16(kX)
		du = 2
		kY = int32(uint32(g)>>(uint(bF)%32))&o - int32(uint32(g)>>(uint(dt)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(B+du))) = uint16(kY)
		kZ = g&o - int32(uint32(g)>>(uint(du)%32))&o
		*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(kZ)
		dv = bE + ds
		if dv != 512 {
			bD = bD + bF
			bE = dv
			continue
		}
		break
		break
	}
	Fn27483(m, v+48, 256)
	a = m.M
	Fn27483(m, v+304, 128)
	a = m.M
	m.G0 = v + 432
	k0 = 4
	k1 = m.G0
	w = k1 - 432
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(k0)
	pl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(w))) = po
	bG = w + 48
	k2 = Fn27466(m, bG)
	a = m.M
	k3 = Fn27469(m, bG, w, 33)
	a = m.M
	dw = w + 304
	k4 = Fn27470(m, bG, dw, 128)
	a = m.M
	bH = dw
	bI = 0
	for {
		C = b + 3696 + bI
		dx = 14
		dy = *(*int32)(unsafe.Add(a, uint32(bH)))
		dz = 1431655765
		h = int32(uint32(dy)>>1)&dz + dy&dz
		p = 3
		k5 = int32(uint32(h)>>28)&p - int32(uint32(h)>>30)
		*(*uint16)(unsafe.Add(a, uint32(C+dx))) = uint16(k5)
		dA = 12
		k6 = int32(uint32(h)>>24)&p - int32(uint32(h)>>26)&p
		*(*uint16)(unsafe.Add(a, uint32(C+dA))) = uint16(k6)
		dB = 10
		k7 = int32(uint32(h)>>20)&p - int32(uint32(h)>>22)&p
		*(*uint16)(unsafe.Add(a, uint32(C+dB))) = uint16(k7)
		dC = 8
		dD = 16
		k8 = int32(uint32(h)>>(uint(dD)%32))&p - int32(uint32(h)>>18)&p
		*(*uint16)(unsafe.Add(a, uint32(C+dC))) = uint16(k8)
		dE = 6
		k9 = int32(uint32(h)>>(uint(dA)%32))&p - int32(uint32(h)>>(uint(dx)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(C+dE))) = uint16(k9)
		bJ = 4
		la = int32(uint32(h)>>(uint(dC)%32))&p - int32(uint32(h)>>(uint(dB)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(C+bJ))) = uint16(la)
		dF = 2
		lb = int32(uint32(h)>>(uint(bJ)%32))&p - int32(uint32(h)>>(uint(dE)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(C+dF))) = uint16(lb)
		lc = h&p - int32(uint32(h)>>(uint(dF)%32))&p
		*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(lc)
		dG = bI + dD
		if dG != 512 {
			bH = bH + bJ
			bI = dG
			continue
		}
		break
		break
	}
	Fn27483(m, w+48, 256)
	a = m.M
	Fn27483(m, w+304, 128)
	a = m.M
	m.G0 = w + 432
	ld = 5
	le = m.G0
	x = le - 432
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+32)) = uint8(ld)
	pp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(x))) = ps
	bK = x + 48
	lf = Fn27466(m, bK)
	a = m.M
	lg = Fn27469(m, bK, x, 33)
	a = m.M
	dH = x + 304
	lh = Fn27470(m, bK, dH, 128)
	a = m.M
	bL = dH
	bM = 0
	for {
		D = b + 4208 + bM
		dI = 14
		dJ = *(*int32)(unsafe.Add(a, uint32(bL)))
		dK = 1431655765
		i = int32(uint32(dJ)>>1)&dK + dJ&dK
		q = 3
		li = int32(uint32(i)>>28)&q - int32(uint32(i)>>30)
		*(*uint16)(unsafe.Add(a, uint32(D+dI))) = uint16(li)
		dL = 12
		lj = int32(uint32(i)>>24)&q - int32(uint32(i)>>26)&q
		*(*uint16)(unsafe.Add(a, uint32(D+dL))) = uint16(lj)
		dM = 10
		lk = int32(uint32(i)>>20)&q - int32(uint32(i)>>22)&q
		*(*uint16)(unsafe.Add(a, uint32(D+dM))) = uint16(lk)
		dN = 8
		dO = 16
		ll = int32(uint32(i)>>(uint(dO)%32))&q - int32(uint32(i)>>18)&q
		*(*uint16)(unsafe.Add(a, uint32(D+dN))) = uint16(ll)
		dP = 6
		lm = int32(uint32(i)>>(uint(dL)%32))&q - int32(uint32(i)>>(uint(dI)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(D+dP))) = uint16(lm)
		bN = 4
		ln = int32(uint32(i)>>(uint(dN)%32))&q - int32(uint32(i)>>(uint(dM)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(D+bN))) = uint16(ln)
		dQ = 2
		lo = int32(uint32(i)>>(uint(bN)%32))&q - int32(uint32(i)>>(uint(dP)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(D+dQ))) = uint16(lo)
		lp = i&q - int32(uint32(i)>>(uint(dQ)%32))&q
		*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(lp)
		dR = bM + dO
		if dR != 512 {
			bL = bL + bN
			bM = dR
			continue
		}
		break
		break
	}
	Fn27483(m, x+48, 256)
	a = m.M
	Fn27483(m, x+304, 128)
	a = m.M
	m.G0 = x + 432
	E = 128
	dS = 1
	for {
		az = 0
		bO = dS
		for {
			dT = 1
			lq = int32(*(*int16)(unsafe.Add(a, uint32(bO<<(uint(dT)%32))+uint32(_consts[65]))))
			F = b + 112 + az<<(uint(dT)%32)
			dU = az
			for {
				dV = F + E<<1
				lr = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
				ls = int32(*(*int16)(unsafe.Add(a, uint32(dV))))
				dW = ls * lq
				dX = 16
				dY = int32(uint32(dW*-218038272>>(uint(dX)%32)*-3329+dW) >> (uint(dX) % 32))
				lt = lr - dY
				*(*uint16)(unsafe.Add(a, uint32(dV))) = uint16(lt)
				lu = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
				lv = lu + dY
				*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(lv)
				bP = dU + 1
				if uint32(bP) < uint32(E+az) {
					F = F + 2
					dU = bP
					continue
				}
				break
				break
			}
			dZ = bO + 1
			d0 = E + bP
			if uint32(d0) < 256 {
				az = d0
				bO = dZ
				continue
			}
			break
			break
		}
		if 3 < uint32(E) {
			E = int32(uint32(E) >> 1)
			dS = dZ
			continue
		}
		break
		break
	}
	G = 128
	d1 = 1
	for {
		aA = 0
		bQ = d1
		for {
			d2 = 1
			lw = int32(*(*int16)(unsafe.Add(a, uint32(bQ<<(uint(d2)%32))+uint32(_consts[65]))))
			H = b + 624 + aA<<(uint(d2)%32)
			d3 = aA
			for {
				d4 = H + G<<1
				lx = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
				ly = int32(*(*int16)(unsafe.Add(a, uint32(d4))))
				d5 = ly * lw
				d6 = 16
				d7 = int32(uint32(d5*-218038272>>(uint(d6)%32)*-3329+d5) >> (uint(d6) % 32))
				lz = lx - d7
				*(*uint16)(unsafe.Add(a, uint32(d4))) = uint16(lz)
				lA = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
				lB = lA + d7
				*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(lB)
				bR = d3 + 1
				if uint32(bR) < uint32(G+aA) {
					H = H + 2
					d3 = bR
					continue
				}
				break
				break
			}
			d8 = bQ + 1
			d9 = G + bR
			if uint32(d9) < 256 {
				aA = d9
				bQ = d8
				continue
			}
			break
			break
		}
		if 3 < uint32(G) {
			G = int32(uint32(G) >> 1)
			d1 = d8
			continue
		}
		break
		break
	}
	I = 128
	ea = 1
	for {
		aB = 0
		bS = ea
		for {
			eb = 1
			lC = int32(*(*int16)(unsafe.Add(a, uint32(bS<<(uint(eb)%32))+uint32(_consts[65]))))
			J = b + 1136 + aB<<(uint(eb)%32)
			ec = aB
			for {
				ed = J + I<<1
				lD = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
				lE = int32(*(*int16)(unsafe.Add(a, uint32(ed))))
				ee = lE * lC
				ef = 16
				eg = int32(uint32(ee*-218038272>>(uint(ef)%32)*-3329+ee) >> (uint(ef) % 32))
				lF = lD - eg
				*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(lF)
				lG = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
				lH = lG + eg
				*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(lH)
				bT = ec + 1
				if uint32(bT) < uint32(I+aB) {
					J = J + 2
					ec = bT
					continue
				}
				break
				break
			}
			eh = bS + 1
			ei = I + bT
			if uint32(ei) < 256 {
				aB = ei
				bS = eh
				continue
			}
			break
			break
		}
		if 3 < uint32(I) {
			I = int32(uint32(I) >> 1)
			ea = eh
			continue
		}
		break
		break
	}
	K = 128
	ej = 1
	for {
		aC = 0
		bU = ej
		for {
			ek = 1
			lI = int32(*(*int16)(unsafe.Add(a, uint32(bU<<(uint(ek)%32))+uint32(_consts[65]))))
			L = b + 3184 + aC<<(uint(ek)%32)
			el = aC
			for {
				em = L + K<<1
				lJ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
				lK = int32(*(*int16)(unsafe.Add(a, uint32(em))))
				en = lK * lI
				eo = 16
				ep = int32(uint32(en*-218038272>>(uint(eo)%32)*-3329+en) >> (uint(eo) % 32))
				lL = lJ - ep
				*(*uint16)(unsafe.Add(a, uint32(em))) = uint16(lL)
				lM = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
				lN = lM + ep
				*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(lN)
				bV = el + 1
				if uint32(bV) < uint32(K+aC) {
					L = L + 2
					el = bV
					continue
				}
				break
				break
			}
			eq = bU + 1
			er = K + bV
			if uint32(er) < 256 {
				aC = er
				bU = eq
				continue
			}
			break
			break
		}
		if 3 < uint32(K) {
			K = int32(uint32(K) >> 1)
			ej = eq
			continue
		}
		break
		break
	}
	N = 128
	es = 1
	for {
		aD = 0
		bW = es
		for {
			et = 1
			lO = int32(*(*int16)(unsafe.Add(a, uint32(bW<<(uint(et)%32))+uint32(_consts[65]))))
			O = b + 3696 + aD<<(uint(et)%32)
			eu = aD
			for {
				ev = O + N<<1
				lP = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
				lQ = int32(*(*int16)(unsafe.Add(a, uint32(ev))))
				ew = lQ * lO
				ex = 16
				ey = int32(uint32(ew*-218038272>>(uint(ex)%32)*-3329+ew) >> (uint(ex) % 32))
				lR = lP - ey
				*(*uint16)(unsafe.Add(a, uint32(ev))) = uint16(lR)
				lS = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
				lT = lS + ey
				*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(lT)
				bX = eu + 1
				if uint32(bX) < uint32(N+aD) {
					O = O + 2
					eu = bX
					continue
				}
				break
				break
			}
			ez = bW + 1
			eA = N + bX
			if uint32(eA) < 256 {
				aD = eA
				bW = ez
				continue
			}
			break
			break
		}
		if 3 < uint32(N) {
			N = int32(uint32(N) >> 1)
			es = ez
			continue
		}
		break
		break
	}
	P = 128
	eB = 1
	for {
		aE = 0
		bY = eB
		for {
			eC = 1
			lU = int32(*(*int16)(unsafe.Add(a, uint32(bY<<(uint(eC)%32))+uint32(_consts[65]))))
			Q = b + 4208 + aE<<(uint(eC)%32)
			eD = aE
			for {
				eE = Q + P<<1
				lV = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
				lW = int32(*(*int16)(unsafe.Add(a, uint32(eE))))
				eF = lW * lU
				eG = 16
				eH = int32(uint32(eF*-218038272>>(uint(eG)%32)*-3329+eF) >> (uint(eG) % 32))
				lX = lV - eH
				*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(lX)
				lY = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
				lZ = lY + eH
				*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(lZ)
				bZ = eD + 1
				if uint32(bZ) < uint32(P+aE) {
					Q = Q + 2
					eD = bZ
					continue
				}
				break
				break
			}
			eI = bY + 1
			eJ = P + bZ
			if uint32(eJ) < 256 {
				aE = eJ
				bY = eI
				continue
			}
			break
			break
		}
		if 3 < uint32(P) {
			P = int32(uint32(P) >> 1)
			eB = eI
			continue
		}
		break
		break
	}
	aF = b + 1648
	l3 = m.G0
	R = l3 - 512
	m.G0 = R
	Fn27386(m, aF, b+4720, b+112)
	a = m.M
	Fn27386(m, R, b+5232, b+624)
	a = m.M
	aG = -512
	for {
		aH = aF + aG
		eK = 512
		eL = aH + eK
		aI = aG + R
		l4 = int32(*(*uint16)(unsafe.Add(a, uint32(aI+eK))))
		l5 = int32(*(*uint16)(unsafe.Add(a, uint32(eL))))
		l6 = l4 + l5
		*(*uint16)(unsafe.Add(a, uint32(eL))) = uint16(l6)
		eM = 514
		eN = aH + eM
		l7 = int32(*(*uint16)(unsafe.Add(a, uint32(aI+eM))))
		l8 = int32(*(*uint16)(unsafe.Add(a, uint32(eN))))
		l9 = l7 + l8
		*(*uint16)(unsafe.Add(a, uint32(eN))) = uint16(l9)
		eO = 516
		eP = aH + eO
		ma = int32(*(*uint16)(unsafe.Add(a, uint32(aI+eO))))
		mb = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
		mc = ma + mb
		*(*uint16)(unsafe.Add(a, uint32(eP))) = uint16(mc)
		eQ = 518
		eR = aH + eQ
		md = int32(*(*uint16)(unsafe.Add(a, uint32(aI+eQ))))
		me = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
		mf = md + me
		*(*uint16)(unsafe.Add(a, uint32(eR))) = uint16(mf)
		eS = aG + 8
		if eS != 0 {
			aG = eS
			continue
		}
		break
		break
	}
	Fn27386(m, R, b+5744, b+1136)
	a = m.M
	aJ = -512
	for {
		aK = aF + aJ
		eT = 512
		eU = aK + eT
		aL = aJ + R
		mg = int32(*(*uint16)(unsafe.Add(a, uint32(aL+eT))))
		mh = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
		mi = mg + mh
		*(*uint16)(unsafe.Add(a, uint32(eU))) = uint16(mi)
		eV = 514
		eW = aK + eV
		mj = int32(*(*uint16)(unsafe.Add(a, uint32(aL+eV))))
		mk = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
		ml = mj + mk
		*(*uint16)(unsafe.Add(a, uint32(eW))) = uint16(ml)
		eX = 516
		eY = aK + eX
		mm = int32(*(*uint16)(unsafe.Add(a, uint32(aL+eX))))
		mn = int32(*(*uint16)(unsafe.Add(a, uint32(eY))))
		mo = mm + mn
		*(*uint16)(unsafe.Add(a, uint32(eY))) = uint16(mo)
		eZ = 518
		e0 = aK + eZ
		mp = int32(*(*uint16)(unsafe.Add(a, uint32(aL+eZ))))
		mq = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
		mr = mp + mq
		*(*uint16)(unsafe.Add(a, uint32(e0))) = uint16(mr)
		e1 = aJ + 8
		if e1 != 0 {
			aJ = e1
			continue
		}
		break
		break
	}
	b0 = 0
	for {
		b1 = aF + b0
		e2 = int32(*(*int16)(unsafe.Add(a, uint32(b1))))
		e3 = 20159
		e4 = 26
		e5 = -3329
		ms = e2*e3>>(uint(e4)%32)*e5 + e2
		*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(ms)
		e6 = b1 + 2
		e7 = int32(*(*int16)(unsafe.Add(a, uint32(e6))))
		mt = e7*e3>>(uint(e4)%32)*e5 + e7
		*(*uint16)(unsafe.Add(a, uint32(e6))) = uint16(mt)
		e8 = b0 + 4
		if e8 != 512 {
			b0 = e8
			continue
		}
		break
		break
	}
	m.G0 = R + 512
	b2 = aw
	for {
		b3 = b + 1648 + b2
		e9 = int32(*(*int16)(unsafe.Add(a, uint32(b3))))
		fa = 1346961408
		aM = 16
		fb = -3329
		fc = 1353
		mu = int32(uint32(e9*fa>>(uint(aM)%32)*fb+e9*fc) >> (uint(aM) % 32))
		*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(mu)
		fd = b3 + 2
		fe = int32(*(*int16)(unsafe.Add(a, uint32(fd))))
		mv = int32(uint32(fe*fa>>(uint(aM)%32)*fb+fe*fc) >> (uint(aM) % 32))
		*(*uint16)(unsafe.Add(a, uint32(fd))) = uint16(mv)
		ff = b2 + 4
		if ff != 512 {
			b2 = ff
			continue
		}
		break
		break
	}
	aN = b + 2160
	mw = m.G0
	S = mw - 512
	m.G0 = S
	Fn27386(m, aN, b+6256, b+112)
	a = m.M
	Fn27386(m, S, b+6768, b+624)
	a = m.M
	aO = -512
	for {
		aP = aN + aO
		fg = 512
		fh = aP + fg
		aQ = aO + S
		mx = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+fg))))
		my = int32(*(*uint16)(unsafe.Add(a, uint32(fh))))
		mz = mx + my
		*(*uint16)(unsafe.Add(a, uint32(fh))) = uint16(mz)
		fi = 514
		fj = aP + fi
		mA = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+fi))))
		mB = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
		mC = mA + mB
		*(*uint16)(unsafe.Add(a, uint32(fj))) = uint16(mC)
		fk = 516
		fl = aP + fk
		mD = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+fk))))
		mE = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
		mF = mD + mE
		*(*uint16)(unsafe.Add(a, uint32(fl))) = uint16(mF)
		fm = 518
		fn = aP + fm
		mG = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+fm))))
		mH = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
		mI = mG + mH
		*(*uint16)(unsafe.Add(a, uint32(fn))) = uint16(mI)
		fo = aO + 8
		if fo != 0 {
			aO = fo
			continue
		}
		break
		break
	}
	Fn27386(m, S, b+7280, b+1136)
	a = m.M
	aR = -512
	for {
		aS = aN + aR
		fp = 512
		fq = aS + fp
		aT = aR + S
		mJ = int32(*(*uint16)(unsafe.Add(a, uint32(aT+fp))))
		mK = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
		mL = mJ + mK
		*(*uint16)(unsafe.Add(a, uint32(fq))) = uint16(mL)
		fr = 514
		fs = aS + fr
		mM = int32(*(*uint16)(unsafe.Add(a, uint32(aT+fr))))
		mN = int32(*(*uint16)(unsafe.Add(a, uint32(fs))))
		mO = mM + mN
		*(*uint16)(unsafe.Add(a, uint32(fs))) = uint16(mO)
		ft = 516
		fu = aS + ft
		mP = int32(*(*uint16)(unsafe.Add(a, uint32(aT+ft))))
		mQ = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
		mR = mP + mQ
		*(*uint16)(unsafe.Add(a, uint32(fu))) = uint16(mR)
		fv = 518
		fw = aS + fv
		mS = int32(*(*uint16)(unsafe.Add(a, uint32(aT+fv))))
		mT = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
		mU = mS + mT
		*(*uint16)(unsafe.Add(a, uint32(fw))) = uint16(mU)
		fx = aR + 8
		if fx != 0 {
			aR = fx
			continue
		}
		break
		break
	}
	b4 = 0
	for {
		b5 = aN + b4
		fy = int32(*(*int16)(unsafe.Add(a, uint32(b5))))
		fz = 20159
		fA = 26
		fB = -3329
		mV = fy*fz>>(uint(fA)%32)*fB + fy
		*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(mV)
		fC = b5 + 2
		fD = int32(*(*int16)(unsafe.Add(a, uint32(fC))))
		mW = fD*fz>>(uint(fA)%32)*fB + fD
		*(*uint16)(unsafe.Add(a, uint32(fC))) = uint16(mW)
		fE = b4 + 4
		if fE != 512 {
			b4 = fE
			continue
		}
		break
		break
	}
	m.G0 = S + 512
	b6 = 0
	for {
		fF = b + 1648 + b6
		fG = 512
		fH = fF + fG
		fI = int32(*(*int16)(unsafe.Add(a, uint32(fH))))
		fJ = 1346961408
		aU = 16
		fK = -3329
		fL = 1353
		mX = int32(uint32(fI*fJ>>(uint(aU)%32)*fK+fI*fL) >> (uint(aU) % 32))
		*(*uint16)(unsafe.Add(a, uint32(fH))) = uint16(mX)
		fM = fF + 514
		fN = int32(*(*int16)(unsafe.Add(a, uint32(fM))))
		mY = int32(uint32(fN*fJ>>(uint(aU)%32)*fK+fN*fL) >> (uint(aU) % 32))
		*(*uint16)(unsafe.Add(a, uint32(fM))) = uint16(mY)
		fO = b6 + 4
		if fO != fG {
			b6 = fO
			continue
		}
		break
		break
	}
	aV = b + 2672
	mZ = m.G0
	T = mZ - 512
	m.G0 = T
	Fn27386(m, aV, b+7792, b+112)
	a = m.M
	Fn27386(m, T, b+8304, b+624)
	a = m.M
	aW = -512
	for {
		aX = aV + aW
		fP = 512
		fQ = aX + fP
		aY = aW + T
		m0 = int32(*(*uint16)(unsafe.Add(a, uint32(aY+fP))))
		m1 = int32(*(*uint16)(unsafe.Add(a, uint32(fQ))))
		m2 = m0 + m1
		*(*uint16)(unsafe.Add(a, uint32(fQ))) = uint16(m2)
		fR = 514
		fS = aX + fR
		m3 = int32(*(*uint16)(unsafe.Add(a, uint32(aY+fR))))
		m4 = int32(*(*uint16)(unsafe.Add(a, uint32(fS))))
		m5 = m3 + m4
		*(*uint16)(unsafe.Add(a, uint32(fS))) = uint16(m5)
		fT = 516
		fU = aX + fT
		m6 = int32(*(*uint16)(unsafe.Add(a, uint32(aY+fT))))
		m7 = int32(*(*uint16)(unsafe.Add(a, uint32(fU))))
		m8 = m6 + m7
		*(*uint16)(unsafe.Add(a, uint32(fU))) = uint16(m8)
		fV = 518
		fW = aX + fV
		m9 = int32(*(*uint16)(unsafe.Add(a, uint32(aY+fV))))
		na = int32(*(*uint16)(unsafe.Add(a, uint32(fW))))
		nb = m9 + na
		*(*uint16)(unsafe.Add(a, uint32(fW))) = uint16(nb)
		fX = aW + 8
		if fX != 0 {
			aW = fX
			continue
		}
		break
		break
	}
	Fn27386(m, T, b+8816, b+1136)
	a = m.M
	aZ = -512
	for {
		a0 = aV + aZ
		fY = 512
		fZ = a0 + fY
		a1 = aZ + T
		nc = int32(*(*uint16)(unsafe.Add(a, uint32(a1+fY))))
		nd = int32(*(*uint16)(unsafe.Add(a, uint32(fZ))))
		ne = nc + nd
		*(*uint16)(unsafe.Add(a, uint32(fZ))) = uint16(ne)
		f0 = 514
		f1 = a0 + f0
		nf = int32(*(*uint16)(unsafe.Add(a, uint32(a1+f0))))
		ng = int32(*(*uint16)(unsafe.Add(a, uint32(f1))))
		nh = nf + ng
		*(*uint16)(unsafe.Add(a, uint32(f1))) = uint16(nh)
		f2 = 516
		f3 = a0 + f2
		ni = int32(*(*uint16)(unsafe.Add(a, uint32(a1+f2))))
		nj = int32(*(*uint16)(unsafe.Add(a, uint32(f3))))
		nk = ni + nj
		*(*uint16)(unsafe.Add(a, uint32(f3))) = uint16(nk)
		f4 = 518
		f5 = a0 + f4
		nl = int32(*(*uint16)(unsafe.Add(a, uint32(a1+f4))))
		nm = int32(*(*uint16)(unsafe.Add(a, uint32(f5))))
		nn = nl + nm
		*(*uint16)(unsafe.Add(a, uint32(f5))) = uint16(nn)
		f6 = aZ + 8
		if f6 != 0 {
			aZ = f6
			continue
		}
		break
		break
	}
	b7 = 0
	for {
		b8 = aV + b7
		f7 = int32(*(*int16)(unsafe.Add(a, uint32(b8))))
		f8 = 20159
		f9 = 26
		ga = -3329
		no = f7*f8>>(uint(f9)%32)*ga + f7
		*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(no)
		gb = b8 + 2
		gc = int32(*(*int16)(unsafe.Add(a, uint32(gb))))
		np = gc*f8>>(uint(f9)%32)*ga + gc
		*(*uint16)(unsafe.Add(a, uint32(gb))) = uint16(np)
		gd = b7 + 4
		if gd != 512 {
			b7 = gd
			continue
		}
		break
		break
	}
	m.G0 = T + 512
	b9 = 0
	for {
		ge = b + 1648 + b9
		gf = ge + 1024
		gg = int32(*(*int16)(unsafe.Add(a, uint32(gf))))
		gh = 1346961408
		a2 = 16
		gi = -3329
		gj = 1353
		nq = int32(uint32(gg*gh>>(uint(a2)%32)*gi+gg*gj) >> (uint(a2) % 32))
		*(*uint16)(unsafe.Add(a, uint32(gf))) = uint16(nq)
		gk = ge + 1026
		gl = int32(*(*int16)(unsafe.Add(a, uint32(gk))))
		nr = int32(uint32(gl*gh>>(uint(a2)%32)*gi+gl*gj) >> (uint(a2) % 32))
		*(*uint16)(unsafe.Add(a, uint32(gk))) = uint16(nr)
		gm = b9 + 4
		if gm != 512 {
			b9 = gm
			continue
		}
		break
		break
	}
	a3 = -512
	for {
		a4 = b + 1648 + a3
		gn = 512
		gp = a4 + gn
		a5 = b + 3184 + a3
		ns = int32(*(*uint16)(unsafe.Add(a, uint32(a5+gn))))
		nt = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
		nu = ns + nt
		*(*uint16)(unsafe.Add(a, uint32(gp))) = uint16(nu)
		gq = 514
		gr = a4 + gq
		nv = int32(*(*uint16)(unsafe.Add(a, uint32(a5+gq))))
		nw = int32(*(*uint16)(unsafe.Add(a, uint32(gr))))
		nx = nv + nw
		*(*uint16)(unsafe.Add(a, uint32(gr))) = uint16(nx)
		gs = 516
		gt = a4 + gs
		ny = int32(*(*uint16)(unsafe.Add(a, uint32(a5+gs))))
		nz = int32(*(*uint16)(unsafe.Add(a, uint32(gt))))
		nA = ny + nz
		*(*uint16)(unsafe.Add(a, uint32(gt))) = uint16(nA)
		gu = 518
		gv = a4 + gu
		nB = int32(*(*uint16)(unsafe.Add(a, uint32(a5+gu))))
		nC = int32(*(*uint16)(unsafe.Add(a, uint32(gv))))
		nD = nB + nC
		*(*uint16)(unsafe.Add(a, uint32(gv))) = uint16(nD)
		gw = a3 + 8
		if gw != 0 {
			a3 = gw
			continue
		}
		break
		break
	}
	a6 = -512
	for {
		a7 = b + 1648 + a6
		gx = 1024
		gy = a7 + gx
		a8 = b + 3184 + a6
		nE = int32(*(*uint16)(unsafe.Add(a, uint32(a8+gx))))
		nF = int32(*(*uint16)(unsafe.Add(a, uint32(gy))))
		nG = nE + nF
		*(*uint16)(unsafe.Add(a, uint32(gy))) = uint16(nG)
		gz = 1026
		gA = a7 + gz
		nH = int32(*(*uint16)(unsafe.Add(a, uint32(a8+gz))))
		nI = int32(*(*uint16)(unsafe.Add(a, uint32(gA))))
		nJ = nH + nI
		*(*uint16)(unsafe.Add(a, uint32(gA))) = uint16(nJ)
		gB = 1028
		gC = a7 + gB
		nK = int32(*(*uint16)(unsafe.Add(a, uint32(a8+gB))))
		nL = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
		nM = nK + nL
		*(*uint16)(unsafe.Add(a, uint32(gC))) = uint16(nM)
		gD = 1030
		gE = a7 + gD
		nN = int32(*(*uint16)(unsafe.Add(a, uint32(a8+gD))))
		nO = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
		nP = nN + nO
		*(*uint16)(unsafe.Add(a, uint32(gE))) = uint16(nP)
		gF = a6 + 8
		if gF != 0 {
			a6 = gF
			continue
		}
		break
		break
	}
	a9 = -512
	for {
		ba = b + 1648 + a9
		gG = 1536
		gH = ba + gG
		bb = b + 3184 + a9
		nQ = int32(*(*uint16)(unsafe.Add(a, uint32(bb+gG))))
		nR = int32(*(*uint16)(unsafe.Add(a, uint32(gH))))
		nS = nQ + nR
		*(*uint16)(unsafe.Add(a, uint32(gH))) = uint16(nS)
		gI = 1538
		gJ = ba + gI
		nT = int32(*(*uint16)(unsafe.Add(a, uint32(bb+gI))))
		nU = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
		nV = nT + nU
		*(*uint16)(unsafe.Add(a, uint32(gJ))) = uint16(nV)
		gK = 1540
		gL = ba + gK
		nW = int32(*(*uint16)(unsafe.Add(a, uint32(bb+gK))))
		nX = int32(*(*uint16)(unsafe.Add(a, uint32(gL))))
		nY = nW + nX
		*(*uint16)(unsafe.Add(a, uint32(gL))) = uint16(nY)
		gM = 1542
		gN = ba + gM
		nZ = int32(*(*uint16)(unsafe.Add(a, uint32(bb+gM))))
		n0 = int32(*(*uint16)(unsafe.Add(a, uint32(gN))))
		n1 = nZ + n0
		*(*uint16)(unsafe.Add(a, uint32(gN))) = uint16(n1)
		gO = a9 + 8
		if gO != 0 {
			a9 = gO
			continue
		}
		break
		break
	}
	ca = 0
	for {
		cb = b + 1648 + ca
		gP = int32(*(*int16)(unsafe.Add(a, uint32(cb))))
		gQ = 20159
		gR = 26
		gS = -3329
		n2 = gP*gQ>>(uint(gR)%32)*gS + gP
		*(*uint16)(unsafe.Add(a, uint32(cb))) = uint16(n2)
		gT = cb + 2
		gU = int32(*(*int16)(unsafe.Add(a, uint32(gT))))
		n3 = gU*gQ>>(uint(gR)%32)*gS + gU
		*(*uint16)(unsafe.Add(a, uint32(gT))) = uint16(n3)
		gV = ca + 4
		if gV != 512 {
			ca = gV
			continue
		}
		break
		break
	}
	cc = 0
	for {
		gW = b + 1648 + cc
		gX = 512
		gY = gW + gX
		gZ = int32(*(*int16)(unsafe.Add(a, uint32(gY))))
		g0 = 20159
		g1 = 26
		g2 = -3329
		n4 = gZ*g0>>(uint(g1)%32)*g2 + gZ
		*(*uint16)(unsafe.Add(a, uint32(gY))) = uint16(n4)
		g3 = gW + 514
		g4 = int32(*(*int16)(unsafe.Add(a, uint32(g3))))
		n5 = g4*g0>>(uint(g1)%32)*g2 + g4
		*(*uint16)(unsafe.Add(a, uint32(g3))) = uint16(n5)
		g5 = cc + 4
		if g5 != gX {
			cc = g5
			continue
		}
		break
		break
	}
	cd = 0
	for {
		g6 = b + 1648 + cd
		g7 = g6 + 1024
		g8 = int32(*(*int16)(unsafe.Add(a, uint32(g7))))
		g9 = 20159
		ha = 26
		hb = -3329
		n6 = g8*g9>>(uint(ha)%32)*hb + g8
		*(*uint16)(unsafe.Add(a, uint32(g7))) = uint16(n6)
		hc = g6 + 1026
		hd = int32(*(*int16)(unsafe.Add(a, uint32(hc))))
		n7 = hd*g9>>(uint(ha)%32)*hb + hd
		*(*uint16)(unsafe.Add(a, uint32(hc))) = uint16(n7)
		he = cd + 4
		if he != 512 {
			cd = he
			continue
		}
		break
		break
	}
	ce = 0
	for {
		al = b + 1648 + ce
		hf = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
		hg = hf - 3329
		if base.I32_extend16_s(hg) < 0 {
			hh = hf
		} else {
			hh = hg
		}
		*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(hh)
		hi = al + 2
		hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
		hk = hj - 3329
		if base.I32_extend16_s(hk) < 0 {
			hl = hj
		} else {
			hl = hk
		}
		*(*uint16)(unsafe.Add(a, uint32(hi))) = uint16(hl)
		hm = al + 4
		hn = int32(*(*uint16)(unsafe.Add(a, uint32(hm))))
		ho = hn - 3329
		if base.I32_extend16_s(ho) < 0 {
			hp = hn
		} else {
			hp = ho
		}
		*(*uint16)(unsafe.Add(a, uint32(hm))) = uint16(hp)
		hq = al + 6
		hr = int32(*(*uint16)(unsafe.Add(a, uint32(hq))))
		hs = hr - 3329
		if base.I32_extend16_s(hs) < 0 {
			ht = hr
		} else {
			ht = hs
		}
		*(*uint16)(unsafe.Add(a, uint32(hq))) = uint16(ht)
		hu = ce + 8
		if hu != 512 {
			ce = hu
			continue
		}
		break
		break
	}
	cf = 0
	for {
		bc = b + 1648 + cf
		hv = bc + 512
		hw = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
		hx = hw - 3329
		if base.I32_extend16_s(hx) < 0 {
			hy = hw
		} else {
			hy = hx
		}
		*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(hy)
		hz = bc + 514
		hA = int32(*(*uint16)(unsafe.Add(a, uint32(hz))))
		hB = hA - 3329
		if base.I32_extend16_s(hB) < 0 {
			hC = hA
		} else {
			hC = hB
		}
		*(*uint16)(unsafe.Add(a, uint32(hz))) = uint16(hC)
		hD = bc + 516
		hE = int32(*(*uint16)(unsafe.Add(a, uint32(hD))))
		hF = hE - 3329
		if base.I32_extend16_s(hF) < 0 {
			hG = hE
		} else {
			hG = hF
		}
		*(*uint16)(unsafe.Add(a, uint32(hD))) = uint16(hG)
		hH = bc + 518
		hI = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
		hJ = hI - 3329
		if base.I32_extend16_s(hJ) < 0 {
			hK = hI
		} else {
			hK = hJ
		}
		*(*uint16)(unsafe.Add(a, uint32(hH))) = uint16(hK)
		hL = cf + 8
		if hL != 512 {
			cf = hL
			continue
		}
		break
		break
	}
	cg = 0
	for {
		bd = b + 1648 + cg
		hM = bd + 1024
		hN = int32(*(*uint16)(unsafe.Add(a, uint32(hM))))
		hO = hN - 3329
		if base.I32_extend16_s(hO) < 0 {
			hP = hN
		} else {
			hP = hO
		}
		*(*uint16)(unsafe.Add(a, uint32(hM))) = uint16(hP)
		hQ = bd + 1026
		hR = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
		hS = hR - 3329
		if base.I32_extend16_s(hS) < 0 {
			hT = hR
		} else {
			hT = hS
		}
		*(*uint16)(unsafe.Add(a, uint32(hQ))) = uint16(hT)
		hU = bd + 1028
		hV = int32(*(*uint16)(unsafe.Add(a, uint32(hU))))
		hW = hV - 3329
		if base.I32_extend16_s(hW) < 0 {
			hX = hV
		} else {
			hX = hW
		}
		*(*uint16)(unsafe.Add(a, uint32(hU))) = uint16(hX)
		hY = bd + 1030
		hZ = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
		h0 = hZ - 3329
		if base.I32_extend16_s(h0) < 0 {
			h1 = hZ
		} else {
			h1 = h0
		}
		*(*uint16)(unsafe.Add(a, uint32(hY))) = uint16(h1)
		h2 = cg + 8
		if h2 != 512 {
			cg = h2
			continue
		}
		break
		break
	}
	ch = 0
	for {
		ci = b + 112 + ch
		h3 = int32(*(*int16)(unsafe.Add(a, uint32(ci))))
		h4 = 20159
		h5 = 26
		h6 = -3329
		n8 = h3*h4>>(uint(h5)%32)*h6 + h3
		*(*uint16)(unsafe.Add(a, uint32(ci))) = uint16(n8)
		h7 = ci + 2
		h8 = int32(*(*int16)(unsafe.Add(a, uint32(h7))))
		n9 = h8*h4>>(uint(h5)%32)*h6 + h8
		*(*uint16)(unsafe.Add(a, uint32(h7))) = uint16(n9)
		h9 = ch + 4
		if h9 != 512 {
			ch = h9
			continue
		}
		break
		break
	}
	cj = 0
	for {
		ia = b + 112 + cj
		ib = 512
		ic = ia + ib
		id = int32(*(*int16)(unsafe.Add(a, uint32(ic))))
		ie = 20159
		ig = 26
		ih = -3329
		oa = id*ie>>(uint(ig)%32)*ih + id
		*(*uint16)(unsafe.Add(a, uint32(ic))) = uint16(oa)
		ii = ia + 514
		ij = int32(*(*int16)(unsafe.Add(a, uint32(ii))))
		ob = ij*ie>>(uint(ig)%32)*ih + ij
		*(*uint16)(unsafe.Add(a, uint32(ii))) = uint16(ob)
		ik = cj + 4
		if ik != ib {
			cj = ik
			continue
		}
		break
		break
	}
	ck = 0
	for {
		il = b + 112 + ck
		im = il + 1024
		in = int32(*(*int16)(unsafe.Add(a, uint32(im))))
		io = 20159
		ip = 26
		iq = -3329
		oc = in*io>>(uint(ip)%32)*iq + in
		*(*uint16)(unsafe.Add(a, uint32(im))) = uint16(oc)
		ir = il + 1026
		is = int32(*(*int16)(unsafe.Add(a, uint32(ir))))
		od = is*io>>(uint(ip)%32)*iq + is
		*(*uint16)(unsafe.Add(a, uint32(ir))) = uint16(od)
		it = ck + 4
		if it != 512 {
			ck = it
			continue
		}
		break
		break
	}
	cl = 0
	for {
		am = b + 112 + cl
		iu = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
		iv = iu - 3329
		if base.I32_extend16_s(iv) < 0 {
			iw = iu
		} else {
			iw = iv
		}
		*(*uint16)(unsafe.Add(a, uint32(am))) = uint16(iw)
		ix = am + 2
		iy = int32(*(*uint16)(unsafe.Add(a, uint32(ix))))
		iz = iy - 3329
		if base.I32_extend16_s(iz) < 0 {
			iA = iy
		} else {
			iA = iz
		}
		*(*uint16)(unsafe.Add(a, uint32(ix))) = uint16(iA)
		iB = am + 4
		iC = int32(*(*uint16)(unsafe.Add(a, uint32(iB))))
		iD = iC - 3329
		if base.I32_extend16_s(iD) < 0 {
			iE = iC
		} else {
			iE = iD
		}
		*(*uint16)(unsafe.Add(a, uint32(iB))) = uint16(iE)
		iF = am + 6
		iG = int32(*(*uint16)(unsafe.Add(a, uint32(iF))))
		iH = iG - 3329
		if base.I32_extend16_s(iH) < 0 {
			iI = iG
		} else {
			iI = iH
		}
		*(*uint16)(unsafe.Add(a, uint32(iF))) = uint16(iI)
		iJ = cl + 8
		if iJ != 512 {
			cl = iJ
			continue
		}
		break
		break
	}
	cm = 0
	for {
		be = b + 112 + cm
		iK = be + 512
		iL = int32(*(*uint16)(unsafe.Add(a, uint32(iK))))
		iM = iL - 3329
		if base.I32_extend16_s(iM) < 0 {
			iN = iL
		} else {
			iN = iM
		}
		*(*uint16)(unsafe.Add(a, uint32(iK))) = uint16(iN)
		iO = be + 514
		iP = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
		iQ = iP - 3329
		if base.I32_extend16_s(iQ) < 0 {
			iR = iP
		} else {
			iR = iQ
		}
		*(*uint16)(unsafe.Add(a, uint32(iO))) = uint16(iR)
		iS = be + 516
		iT = int32(*(*uint16)(unsafe.Add(a, uint32(iS))))
		iU = iT - 3329
		if base.I32_extend16_s(iU) < 0 {
			iV = iT
		} else {
			iV = iU
		}
		*(*uint16)(unsafe.Add(a, uint32(iS))) = uint16(iV)
		iW = be + 518
		iX = int32(*(*uint16)(unsafe.Add(a, uint32(iW))))
		iY = iX - 3329
		if base.I32_extend16_s(iY) < 0 {
			iZ = iX
		} else {
			iZ = iY
		}
		*(*uint16)(unsafe.Add(a, uint32(iW))) = uint16(iZ)
		i0 = cm + 8
		if i0 != 512 {
			cm = i0
			continue
		}
		break
		break
	}
	cn = 0
	for {
		bf = b + 112 + cn
		i1 = bf + 1024
		i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i1))))
		i3 = i2 - 3329
		if base.I32_extend16_s(i3) < 0 {
			i4 = i2
		} else {
			i4 = i3
		}
		*(*uint16)(unsafe.Add(a, uint32(i1))) = uint16(i4)
		i5 = bf + 1026
		i6 = int32(*(*uint16)(unsafe.Add(a, uint32(i5))))
		i7 = i6 - 3329
		if base.I32_extend16_s(i7) < 0 {
			i8 = i6
		} else {
			i8 = i7
		}
		*(*uint16)(unsafe.Add(a, uint32(i5))) = uint16(i8)
		i9 = bf + 1028
		ja = int32(*(*uint16)(unsafe.Add(a, uint32(i9))))
		jb = ja - 3329
		if base.I32_extend16_s(jb) < 0 {
			jc = ja
		} else {
			jc = jb
		}
		*(*uint16)(unsafe.Add(a, uint32(i9))) = uint16(jc)
		jd = bf + 1030
		je = int32(*(*uint16)(unsafe.Add(a, uint32(jd))))
		jf = je - 3329
		if base.I32_extend16_s(jf) < 0 {
			jg = je
		} else {
			jg = jf
		}
		*(*uint16)(unsafe.Add(a, uint32(jd))) = uint16(jg)
		jh = cn + 8
		if jh != 512 {
			cn = jh
			continue
		}
		break
		break
	}
	co = -384
	U = b + 112
	for {
		V = l1 + co
		ji = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
		*(*uint8)(unsafe.Add(a, uint32(V+384))) = uint8(ji)
		an = 4
		jj = int32(*(*uint16)(unsafe.Add(a, uint32(U+an))))
		*(*uint8)(unsafe.Add(a, uint32(V+387))) = uint8(jj)
		jk = int32(*(*uint16)(unsafe.Add(a, uint32(U+2))))
		oe = int32(uint32(jk) >> (uint(an) % 32))
		*(*uint8)(unsafe.Add(a, uint32(V+386))) = uint8(oe)
		jl = 6
		jm = int32(*(*uint16)(unsafe.Add(a, uint32(U+jl))))
		of = int32(uint32(jm) >> (uint(an) % 32))
		*(*uint8)(unsafe.Add(a, uint32(V+389))) = uint8(of)
		cp = 8
		og = jk<<(uint(an)%32) | int32(uint32(ji)>>(uint(cp)%32))
		*(*uint8)(unsafe.Add(a, uint32(V+385))) = uint8(og)
		oh = jm<<(uint(an)%32) | int32(uint32(jj)>>(uint(cp)%32))
		*(*uint8)(unsafe.Add(a, uint32(V+388))) = uint8(oh)
		jn = co + jl
		if jn != 0 {
			co = jn
			U = U + cp
			continue
		}
		break
		break
	}
	cq = -384
	W = b + 630
	for {
		X = l1 + cq
		jo = 6
		jp = int32(*(*uint16)(unsafe.Add(a, uint32(W-jo))))
		*(*uint8)(unsafe.Add(a, uint32(X+768))) = uint8(jp)
		jq = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
		ao = 4
		oi = int32(uint32(jq) >> (uint(ao) % 32))
		*(*uint8)(unsafe.Add(a, uint32(X+773))) = uint8(oi)
		jr = int32(*(*uint16)(unsafe.Add(a, uint32(W-2))))
		*(*uint8)(unsafe.Add(a, uint32(X+771))) = uint8(jr)
		js = int32(*(*uint16)(unsafe.Add(a, uint32(W-ao))))
		oj = int32(uint32(js) >> (uint(ao) % 32))
		*(*uint8)(unsafe.Add(a, uint32(X+770))) = uint8(oj)
		cr = 8
		ok = js<<(uint(ao)%32) | int32(uint32(jp)>>(uint(cr)%32))
		*(*uint8)(unsafe.Add(a, uint32(X+769))) = uint8(ok)
		ol = jq<<(uint(ao)%32) | int32(uint32(jr)>>(uint(cr)%32))
		*(*uint8)(unsafe.Add(a, uint32(X+772))) = uint8(ol)
		jt = cq + jo
		if jt != 0 {
			cq = jt
			W = W + cr
			continue
		}
		break
		break
	}
	cs = -384
	Y = b + 1142
	for {
		Z = l1 + cs
		ju = 6
		jv = int32(*(*uint16)(unsafe.Add(a, uint32(Y-ju))))
		*(*uint8)(unsafe.Add(a, uint32(Z+1152))) = uint8(jv)
		jw = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
		ap = 4
		om = int32(uint32(jw) >> (uint(ap) % 32))
		*(*uint8)(unsafe.Add(a, uint32(Z+1157))) = uint8(om)
		jx = int32(*(*uint16)(unsafe.Add(a, uint32(Y-2))))
		*(*uint8)(unsafe.Add(a, uint32(Z+1155))) = uint8(jx)
		jy = int32(*(*uint16)(unsafe.Add(a, uint32(Y-ap))))
		on = int32(uint32(jy) >> (uint(ap) % 32))
		*(*uint8)(unsafe.Add(a, uint32(Z+1154))) = uint8(on)
		ct = 8
		oo = jy<<(uint(ap)%32) | int32(uint32(jv)>>(uint(ct)%32))
		*(*uint8)(unsafe.Add(a, uint32(Z+1153))) = uint8(oo)
		op = jw<<(uint(ap)%32) | int32(uint32(jx)>>(uint(ct)%32))
		*(*uint8)(unsafe.Add(a, uint32(Z+1156))) = uint8(op)
		jz = cs + ju
		if jz != 0 {
			cs = jz
			Y = Y + ct
			continue
		}
		break
		break
	}
	cu = -384
	aa = b + 1648
	for {
		ab = l0 + cu
		jA = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
		*(*uint8)(unsafe.Add(a, uint32(ab+384))) = uint8(jA)
		aq = 4
		jB = int32(*(*uint16)(unsafe.Add(a, uint32(aa+aq))))
		*(*uint8)(unsafe.Add(a, uint32(ab+387))) = uint8(jB)
		jC = int32(*(*uint16)(unsafe.Add(a, uint32(aa+2))))
		oq = int32(uint32(jC) >> (uint(aq) % 32))
		*(*uint8)(unsafe.Add(a, uint32(ab+386))) = uint8(oq)
		jD = 6
		jE = int32(*(*uint16)(unsafe.Add(a, uint32(aa+jD))))
		or = int32(uint32(jE) >> (uint(aq) % 32))
		*(*uint8)(unsafe.Add(a, uint32(ab+389))) = uint8(or)
		cv = 8
		os = jC<<(uint(aq)%32) | int32(uint32(jA)>>(uint(cv)%32))
		*(*uint8)(unsafe.Add(a, uint32(ab+385))) = uint8(os)
		ot = jE<<(uint(aq)%32) | int32(uint32(jB)>>(uint(cv)%32))
		*(*uint8)(unsafe.Add(a, uint32(ab+388))) = uint8(ot)
		jF = cu + jD
		if jF != 0 {
			cu = jF
			aa = aa + cv
			continue
		}
		break
		break
	}
	cw = -384
	ac = b + 2166
	for {
		ad = l0 + cw
		jG = 6
		jH = int32(*(*uint16)(unsafe.Add(a, uint32(ac-jG))))
		*(*uint8)(unsafe.Add(a, uint32(ad+768))) = uint8(jH)
		jI = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
		ar = 4
		ou = int32(uint32(jI) >> (uint(ar) % 32))
		*(*uint8)(unsafe.Add(a, uint32(ad+773))) = uint8(ou)
		jJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac-2))))
		*(*uint8)(unsafe.Add(a, uint32(ad+771))) = uint8(jJ)
		jK = int32(*(*uint16)(unsafe.Add(a, uint32(ac-ar))))
		ov = int32(uint32(jK) >> (uint(ar) % 32))
		*(*uint8)(unsafe.Add(a, uint32(ad+770))) = uint8(ov)
		cx = 8
		ow = jK<<(uint(ar)%32) | int32(uint32(jH)>>(uint(cx)%32))
		*(*uint8)(unsafe.Add(a, uint32(ad+769))) = uint8(ow)
		ox = jI<<(uint(ar)%32) | int32(uint32(jJ)>>(uint(cx)%32))
		*(*uint8)(unsafe.Add(a, uint32(ad+772))) = uint8(ox)
		jL = cw + jG
		if jL != 0 {
			cw = jL
			ac = ac + cx
			continue
		}
		break
		break
	}
	cy = -384
	ae = b + 2678
	for {
		af = l0 + cy
		jM = 6
		jN = int32(*(*uint16)(unsafe.Add(a, uint32(ae-jM))))
		*(*uint8)(unsafe.Add(a, uint32(af+1152))) = uint8(jN)
		jO = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
		as = 4
		oy = int32(uint32(jO) >> (uint(as) % 32))
		*(*uint8)(unsafe.Add(a, uint32(af+1157))) = uint8(oy)
		jP = int32(*(*uint16)(unsafe.Add(a, uint32(ae-2))))
		*(*uint8)(unsafe.Add(a, uint32(af+1155))) = uint8(jP)
		jQ = int32(*(*uint16)(unsafe.Add(a, uint32(ae-as))))
		oz = int32(uint32(jQ) >> (uint(as) % 32))
		*(*uint8)(unsafe.Add(a, uint32(af+1154))) = uint8(oz)
		cz = 8
		oA = jQ<<(uint(as)%32) | int32(uint32(jN)>>(uint(cz)%32))
		*(*uint8)(unsafe.Add(a, uint32(af+1153))) = uint8(oA)
		oB = jO<<(uint(as)%32) | int32(uint32(jP)>>(uint(cz)%32))
		*(*uint8)(unsafe.Add(a, uint32(af+1156))) = uint8(oB)
		jR = cy + jM
		if jR != 0 {
			cy = jR
			ae = ae + cz
			continue
		}
		break
		break
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0+1176))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0+1168))) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0+1160))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0+1152))) = pw
	oC = m.G0
	at = oC - 16
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = b + 48
	ag = 0
	for {
		oD = *(*int32)(unsafe.Add(a, uint32(at)+12))
		bg = 0
		*(*uint8)(unsafe.Add(a, uint32(oD+ag))) = uint8(bg)
		oE = *(*int32)(unsafe.Add(a, uint32(at)+12))
		*(*uint8)(unsafe.Add(a, uint32(oE+ag+1))) = uint8(bg)
		oF = *(*int32)(unsafe.Add(a, uint32(at)+12))
		*(*uint8)(unsafe.Add(a, uint32(oF+ag+2))) = uint8(bg)
		oG = *(*int32)(unsafe.Add(a, uint32(at)+12))
		*(*uint8)(unsafe.Add(a, uint32(oG+ag+3))) = uint8(bg)
		jS = ag + 4
		if 64 != jS {
			ag = jS
			continue
		}
		break
		break
	}
	oH = m.G0
	au = oH - 16
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b + 112
	ah = 0
	for {
		oI = *(*int32)(unsafe.Add(a, uint32(au)+12))
		bh = 0
		*(*uint8)(unsafe.Add(a, uint32(oI+ah))) = uint8(bh)
		oJ = *(*int32)(unsafe.Add(a, uint32(au)+12))
		*(*uint8)(unsafe.Add(a, uint32(oJ+ah+1))) = uint8(bh)
		oK = *(*int32)(unsafe.Add(a, uint32(au)+12))
		*(*uint8)(unsafe.Add(a, uint32(oK+ah+2))) = uint8(bh)
		oL = *(*int32)(unsafe.Add(a, uint32(au)+12))
		*(*uint8)(unsafe.Add(a, uint32(oL+ah+3))) = uint8(bh)
		jT = ah + 4
		if 1536 != jT {
			ah = jT
			continue
		}
		break
		break
	}
	oM = m.G0
	av = oM - 16
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b + 3184
	ai = 0
	for {
		oN = *(*int32)(unsafe.Add(a, uint32(av)+12))
		bi = 0
		*(*uint8)(unsafe.Add(a, uint32(oN+ai))) = uint8(bi)
		oO = *(*int32)(unsafe.Add(a, uint32(av)+12))
		*(*uint8)(unsafe.Add(a, uint32(oO+ai+1))) = uint8(bi)
		oP = *(*int32)(unsafe.Add(a, uint32(av)+12))
		*(*uint8)(unsafe.Add(a, uint32(oP+ai+2))) = uint8(bi)
		oQ = *(*int32)(unsafe.Add(a, uint32(av)+12))
		*(*uint8)(unsafe.Add(a, uint32(oQ+ai+3))) = uint8(bi)
		jU = ai + 4
		if 1536 != jU {
			ai = jU
			continue
		}
		break
		break
	}
	oR = m.G0
	aj = oR - 16
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b
	ak = 0
	for {
		oS = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		bj = 0
		*(*uint8)(unsafe.Add(a, uint32(oS+ak))) = uint8(bj)
		oT = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		*(*uint8)(unsafe.Add(a, uint32(oT+ak+1))) = uint8(bj)
		oU = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		*(*uint8)(unsafe.Add(a, uint32(oU+ak+2))) = uint8(bj)
		oV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		*(*uint8)(unsafe.Add(a, uint32(oV+ak+3))) = uint8(bj)
		cA = ak + 4
		if 32 != cA {
			ak = cA
			continue
		}
		break
		break
	}
	cB = cA
	jV = 1
	for {
		oW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
		oX = 0
		*(*uint8)(unsafe.Add(a, uint32(oW+cB))) = uint8(oX)
		jW = 1
		jX = jV - jW
		if jX != 0 {
			cB = cB + jW
			jV = jX
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, l1+1152, l0, int32(1184))
	cC = 0
	oY = m.G0
	r = oY - 256
	m.G0 = r
	Fn2143(m, r)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(r)+236)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(r)+232)) = 32
	*(*int64)(unsafe.Add(a, uint32(r)+224)) = 584115552256
	cD = cC
	bk = cC
	for {
		jY = *(*int32)(unsafe.Add(a, uint32(r)+228))
		if jY == cD {
			Fn27368(m, r)
			a = m.M
			jZ = 0
			*(*int32)(unsafe.Add(a, uint32(r)+224)) = jZ
			oZ = *(*int32)(unsafe.Add(a, uint32(r)+228))
			j0 = oZ
			cE = jZ
		} else {
			j0 = jY
			cE = cD
		}
		j1 = j0 - cE
		j2 = 1184 - bk
		if uint32(j1) < uint32(j2) {
			bl = j1
		} else {
			bl = j2
		}
		Fn27369(m, r, l0+bk, cE, bl)
		a = m.M
		o0 = *(*int32)(unsafe.Add(a, uint32(r)+224))
		j3 = o0 + bl
		*(*int32)(unsafe.Add(a, uint32(r)+224)) = j3
		j4 = bl + bk
		if uint32(j4) < 1184 {
			cD = j3
			bk = j4
			continue
		}
		break
		break
	}
	Fn27374(m, r, l1+2336)
	a = m.M
	j5 = 256
	Fn27483(m, r, j5)
	a = m.M
	m.G0 = r + j5
	px = *(*int64)(unsafe.Add(a, uint32(l2+56)))
	*(*int64)(unsafe.Add(a, uint32(l1+2392))) = px
	py = *(*int64)(unsafe.Add(a, uint32(l2+48)))
	*(*int64)(unsafe.Add(a, uint32(l1+2384))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l2+40)))
	*(*int64)(unsafe.Add(a, uint32(l1+2376))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l2+32)))
	*(*int64)(unsafe.Add(a, uint32(l1+2368))) = pA
	m.G0 = b + 9328
	return 0
}
